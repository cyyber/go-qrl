// Copyright 2026 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package traceapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/core"
	"github.com/theQRL/go-qrl/core/rawdb"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/crypto/pqcrypto/wallet"
	"github.com/theQRL/go-qrl/internal/qrlapi"
	"github.com/theQRL/go-qrl/params"
	"github.com/theQRL/go-qrl/qrl/tracers/parity"
	"github.com/theQRL/go-qrl/rpc"
)

func newTestClient(t *testing.T, api *API) *rpc.Client {
	t.Helper()
	server := rpc.NewServer()
	t.Cleanup(server.Stop)
	if err := server.RegisterName("trace", api); err != nil {
		t.Fatal(err)
	}
	client := rpc.DialInProc(server)
	t.Cleanup(client.Close)
	return client
}

func requireErrorCode(t *testing.T, err error, code int) {
	t.Helper()
	var rpcErr rpc.Error
	if !errors.As(err, &rpcErr) || rpcErr.ErrorCode() != code {
		t.Fatalf("want RPC code %d, got %v", code, err)
	}
}

func TestBlockErrors(t *testing.T) {
	api, _ := newTestAPI(t, nil, nil)
	client := newTestClient(t, api)
	for _, method := range []string{"trace_call", "trace_callMany", "trace_block", "trace_replayBlockTransactions"} {
		t.Run(method, func(t *testing.T) {
			var args []any
			switch method {
			case "trace_call":
				args = []any{map[string]any{"to": testTarget}, Outputs{}, "0xffff"}
			case "trace_callMany":
				args = []any{CallManyArgs{}, "0xffff"}
			case "trace_replayBlockTransactions":
				args = []any{"0xffff", Outputs{}}
			default:
				args = []any{"0xffff"}
			}
			var result json.RawMessage
			requireErrorCode(t, client.Call(&result, method, args...), -32001)
		})
	}
}

func TestRawRejectionCodes(t *testing.T) {
	key, _ := wallet.RestoreFromSeedHex("010000" + strings.Repeat("0", 95) + "2")
	sender := key.GetAddress()
	api, backend := newTestAPI(t, common.FromHex("60006000fd"), types.GenesisAlloc{sender: {Balance: big.NewInt(1e18), Nonce: 1}})
	client := newTestClient(t, api)
	// Decodable transactions failing validation use the eth_sendRawTransaction
	// error groups, with -32003 for other rejections.
	for name, code := range map[string]int{"low nonce": 1, "high nonce": 2, "intrinsic gas": 800, "tip": 804, "fee": 806, "balance": 809, "chain": -32003, "signature": -32003, "gas cap": -38026} {
		t.Run(name, func(t *testing.T) {
			data := &types.DynamicFeeTx{Nonce: 1, Gas: 100000, GasFeeCap: big.NewInt(params.InitialBaseFee), GasTipCap: big.NewInt(params.InitialBaseFee), To: &testTarget}
			signer := types.NewZondSigner(backend.ChainConfig().ChainID)
			switch name {
			case "low nonce":
				data.Nonce = 0
			case "high nonce":
				data.Nonce = 2
			case "intrinsic gas":
				data.Gas = 20000
			case "balance":
				data.Value = new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil)
			case "fee":
				data.GasFeeCap, data.GasTipCap = big.NewInt(1), big.NewInt(1)
			case "tip":
				data.GasTipCap = big.NewInt(params.InitialBaseFee + 1)
			case "chain":
				signer = types.NewZondSigner(big.NewInt(999999))
			case "gas cap":
				data.Gas = backend.RPCGasCap() + 1
			}
			tx := types.MustSignNewTx(key, signer, data)
			if name == "signature" {
				tx = types.NewTx(data)
			}
			encoded, _ := tx.MarshalBinary()
			var result json.RawMessage
			requireErrorCode(t, client.Call(&result, "trace_rawTransaction", hexutil.Bytes(encoded), Outputs{"trace"}), code)
		})
	}
	var result json.RawMessage
	requireErrorCode(t, client.Call(&result, "trace_rawTransaction", "0x01", Outputs{}), -32602)
	// Valid transactions which fail inside the QRVM still return execution results.
	for _, gas := range []uint64{21000, 100000} {
		tx := types.MustSignNewTx(key, types.NewZondSigner(backend.ChainConfig().ChainID), &types.DynamicFeeTx{Nonce: 1, Gas: gas, GasFeeCap: big.NewInt(params.InitialBaseFee), GasTipCap: big.NewInt(params.InitialBaseFee), To: &testTarget})
		encoded, _ := tx.MarshalBinary()
		var result Execution
		if err := client.Call(&result, "trace_rawTransaction", hexutil.Bytes(encoded), Outputs{"trace"}); err != nil {
			t.Fatal(err)
		}
		if len(result.Trace) != 1 || result.Trace[0].Error == "" {
			t.Fatalf("missing QRVM failure: %+v", result)
		}
	}
}

func TestCallRejectionCodes(t *testing.T) {
	api, backend := newTestAPI(t, common.FromHex("00"), nil)
	client := newTestClient(t, api)
	base := big.NewInt(params.InitialBaseFee)
	unfunded := common.BytesToAddress(common.FromHex("0xcafe0009"))
	for _, tc := range []struct {
		fields map[string]any
		code   int
	}{
		{map[string]any{"maxFeePerGas": "0x1"}, -38012},
		{map[string]any{"gas": "0x5207"}, -38013},
		{map[string]any{"from": unfunded, "value": "0x1"}, -38014},
		{map[string]any{"from": unfunded, "maxFeePerGas": hexutil.EncodeBig(base)}, -38014},
		{map[string]any{"to": nil, "input": hexutil.Bytes(make([]byte, 1<<20)), "gas": hexutil.Uint64(backend.RPCGasCap())}, -38025},
		{map[string]any{"maxFeePerGas": hexutil.EncodeBig(base), "maxPriorityFeePerGas": hexutil.EncodeBig(new(big.Int).Add(base, common.Big1))}, -32602},
	} {
		args := map[string]any{"from": testSender, "to": testTarget}
		for k, v := range tc.fields {
			args[k] = v
		}
		var result json.RawMessage
		err := client.Call(&result, "trace_call", args, Outputs{})
		requireErrorCode(t, err, tc.code)
		// trace_callMany reports the same validation codes.
		err = client.Call(&result, "trace_callMany", []any{[]any{args, Outputs{}}})
		requireErrorCode(t, err, tc.code)
	}
}

func TestCallRejectionPrecedence(t *testing.T) {
	api, _ := newTestAPI(t, common.FromHex("00"), nil)
	client := newTestClient(t, api)
	unfunded := common.BytesToAddress(common.FromHex("0xcafe0009"))
	// Each call also has a fee cap below the base fee (-38012), and one lacks
	// the funds (-38014), but a call object invalid regardless of state is
	// -32602 first.
	for name, fields := range map[string]map[string]any{
		"tip above cap":             {"maxFeePerGas": "0x1", "maxPriorityFeePerGas": "0x2"},
		"tip without cap":           {"maxPriorityFeePerGas": "0x1"},
		"unfunded, tip without cap": {"from": unfunded, "value": "0x1", "maxPriorityFeePerGas": "0x1"},
	} {
		t.Run(name, func(t *testing.T) {
			args := map[string]any{"from": testSender, "to": testTarget}
			for k, v := range fields {
				args[k] = v
			}
			var result json.RawMessage
			requireErrorCode(t, client.Call(&result, "trace_call", args, Outputs{}), -32602)
			requireErrorCode(t, client.Call(&result, "trace_callMany", []any{[]any{args, Outputs{}}}), -32602)
		})
	}
}

func TestCallGasAboveCapRunsAtCap(t *testing.T) {
	api, backend := newTestAPI(t, common.FromHex("00"), nil)
	client := newTestClient(t, api)
	args := map[string]any{"from": testSender, "to": testTarget, "gas": hexutil.Uint64(backend.RPCGasCap() + 1)}
	// As in qrl_call, the unsigned call runs with the RPC gas cap.
	want := hexutil.Uint64(backend.RPCGasCap() - params.TxGas)
	var single struct {
		Trace []struct {
			Action struct {
				Gas hexutil.Uint64 `json:"gas"`
			} `json:"action"`
		} `json:"trace"`
	}
	if err := client.Call(&single, "trace_call", args, Outputs{"trace"}); err != nil {
		t.Fatal(err)
	}
	var many []struct {
		Trace []struct {
			Action struct {
				Gas hexutil.Uint64 `json:"gas"`
			} `json:"action"`
		} `json:"trace"`
	}
	if err := client.Call(&many, "trace_callMany", []any{[]any{args, Outputs{"trace"}}}); err != nil {
		t.Fatal(err)
	}
	if len(single.Trace) == 0 || single.Trace[0].Action.Gas != want || len(many) != 1 || len(many[0].Trace) == 0 || many[0].Trace[0].Action.Gas != want {
		t.Fatalf("root action gas: have %+v and %+v, want %d", single.Trace, many, want)
	}
}

// uncappedBackend serves calls without an RPC gas cap.
type uncappedBackend struct{ *testBackend }

func (uncappedBackend) RPCGasCap() uint64 { return 0 }

func TestCallOmittedGasWithoutCap(t *testing.T) {
	_, backend := newTestAPI(t, common.FromHex("00"), nil)
	client := newTestClient(t, NewAPI(uncappedBackend{backend}))
	args := map[string]any{"from": testSender, "to": testTarget}
	// As in qrl_call, omitted gas runs at the maximum when there is no cap.
	want := hexutil.Uint64(math.MaxUint64 - params.TxGas)
	var result struct {
		Trace []struct {
			Action struct {
				Gas hexutil.Uint64 `json:"gas"`
			} `json:"action"`
		} `json:"trace"`
	}
	if err := client.Call(&result, "trace_call", args, Outputs{"trace"}); err != nil {
		t.Fatal(err)
	}
	if len(result.Trace) == 0 || result.Trace[0].Action.Gas != want {
		t.Fatalf("root action gas: have %+v, want %d", result.Trace, want)
	}
}

func TestCallBlockHashAndOverrides(t *testing.T) {
	// Return NUMBER, BASEFEE and GASPRICE.
	code := common.FromHex("43600052486040523a60805260c06000f3")
	api, backend := newTestAPI(t, code, nil)
	client := newTestClient(t, api)
	genesis := backend.chain.Genesis().Hash()
	args := map[string]any{"from": testSender, "to": testTarget}
	words := func(values ...int64) []byte {
		var out []byte
		for _, v := range values {
			out = append(out, common.LeftPadBytes(big.NewInt(v).Bytes(), 64)...)
		}
		return out
	}
	// EIP-1898 block selectors, for trace_call and trace_callMany.
	for _, selector := range []any{genesis, map[string]any{"blockHash": genesis}, map[string]any{"blockHash": genesis, "requireCanonical": true}} {
		var result Execution
		if err := client.Call(&result, "trace_call", args, Outputs{}, selector); err != nil || !bytes.Equal(result.Output, words(0, 0, 0)) {
			t.Fatalf("trace_call %v: %x %v", selector, []byte(result.Output), err)
		}
		var many []Execution
		if err := client.Call(&many, "trace_callMany", []any{[]any{args, Outputs{}}}, selector); err != nil || len(many) != 1 {
			t.Fatalf("trace_callMany %v: %v %v", selector, many, err)
		}
	}
	var result json.RawMessage
	requireErrorCode(t, client.Call(&result, "trace_call", args, Outputs{}, common.Hash512{1}), -32001)
	requireErrorCode(t, client.Call(&result, "trace_callMany", []any{}, map[string]any{"blockHash": common.Hash512{1}}), -32001)

	// Null overrides are accepted.
	var plain Execution
	if err := client.Call(&plain, "trace_call", args, Outputs{}, "latest", nil, nil); err != nil || !bytes.Equal(plain.Output, words(0, 0, 0)) {
		t.Fatalf("null overrides: %x %v", []byte(plain.Output), err)
	}
	// State overrides apply before execution, and stateDiff is relative to them.
	unfunded := common.BytesToAddress(common.FromHex("0xcafe0009"))
	state := map[common.Address]any{
		testTarget: map[string]any{"code": hexutil.Bytes(common.FromHex("602a60005260406000f3")), "stateDiff": map[common.Hash512]common.StorageValue64{{}: {63: 1}}},
		unfunded:   map[string]any{"balance": "0x1"},
	}
	var overridden Execution
	transfer := map[string]any{"from": unfunded, "to": testTarget, "value": "0x1"}
	if err := client.Call(&overridden, "trace_call", transfer, Outputs{"stateDiff"}, "latest", state); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(overridden.Output, words(42)) {
		t.Fatalf("code override: %x", []byte(overridden.Output))
	}
	if diff := overridden.StateDiff[unfunded]; diff == nil || diff.Balance.(map[string]any)["*"].(map[string]any)["from"] != "0x1" {
		t.Fatalf("stateDiff must start from the overridden state: %+v", overridden.StateDiff)
	}
	var many []Execution
	if err := client.Call(&many, "trace_callMany", []any{[]any{transfer, Outputs{}}, []any{args, Outputs{}}}, "latest", state); err != nil || len(many) != 2 || !bytes.Equal(many[1].Output, words(42)) {
		t.Fatalf("callMany state override: %+v %v", many, err)
	}
	// Block overrides replace the environment, and the zero-fee rule uses the
	// overridden base fee.
	block := map[string]any{"number": "0x10", "baseFee": "0x7"}
	for fees, want := range map[string][]byte{
		`{}`:                      words(16, 0, 0),
		`{"maxFeePerGas":"0x64"}`: words(16, 7, 7),
		`{"maxFeePerGas":"0x9","maxPriorityFeePerGas":"0x9"}`:  words(16, 7, 9),
		`{"maxFeePerGas":"0x6"}`:                               nil,
		`{"maxFeePerGas":"0x0"}`:                               words(16, 0, 0),
		`{"maxPriorityFeePerGas":"0x1","maxFeePerGas":"0x64"}`: words(16, 7, 8),
	} {
		call := map[string]any{"from": testSender, "to": testTarget}
		if err := json.Unmarshal([]byte(fees), &call); err != nil {
			t.Fatal(err)
		}
		var result Execution
		err := client.Call(&result, "trace_call", call, Outputs{}, "latest", nil, block)
		if want == nil {
			requireErrorCode(t, err, -38012)
			continue
		}
		if err != nil || !bytes.Equal(result.Output, want) {
			t.Fatalf("block override %s: %x %v", fees, []byte(result.Output), err)
		}
		var many []Execution
		if err := client.Call(&many, "trace_callMany", []any{[]any{call, Outputs{}}}, "latest", nil, block); err != nil || !bytes.Equal(many[0].Output, want) {
			t.Fatalf("callMany block override %s: %v %v", fees, many, err)
		}
	}
	// Invalid overrides are invalid parameters.
	for _, params := range [][]any{
		{args, Outputs{}, "latest", map[common.Address]any{testTarget: map[string]any{"state": map[string]any{}, "stateDiff": map[string]any{}}}},
		{args, Outputs{}, "latest", nil, nil, nil},
	} {
		requireErrorCode(t, client.Call(&result, "trace_call", params...), -32602)
	}
}

func TestCallManyItemErrors(t *testing.T) {
	api, _ := newTestAPI(t, common.FromHex("00"), nil)
	client := newTestClient(t, api)
	valid := []any{map[string]any{"from": testSender, "to": testTarget}, Outputs{"trace"}}
	for _, tc := range []struct {
		invalid map[string]any
		index   int
		code    int
	}{
		{map[string]any{"from": testSender, "to": testTarget, "maxFeePerGas": "0x1"}, 1, -38012},
		{map[string]any{"from": testSender, "to": testTarget, "gas": "0x5207"}, 2, -38013},
		{map[string]any{"to": testTarget, "data": "0x01", "input": "0x02"}, 0, -32602},
	} {
		calls := []any{valid, valid, valid}
		calls[tc.index] = []any{tc.invalid, Outputs{"trace"}}
		var result json.RawMessage
		err := client.Call(&result, "trace_callMany", calls)
		requireErrorCode(t, err, tc.code)
		// One error for the request, with the zero-based item index and no
		// partial results.
		var dataErr rpc.DataError
		if !errors.As(err, &dataErr) {
			t.Fatalf("item %d: error without data: %v", tc.index, err)
		}
		if data, ok := dataErr.ErrorData().(map[string]any); !ok || data["index"] != float64(tc.index) {
			t.Fatalf("item %d: error data %v", tc.index, dataErr.ErrorData())
		}
		if result != nil {
			t.Fatalf("partial result %s", result)
		}
	}
	// Server caps are explicit client-limit errors, never truncation.
	calls := make([]any, callManyLimit+1)
	for i := range calls {
		calls[i] = valid
	}
	var result json.RawMessage
	requireErrorCode(t, client.Call(&result, "trace_callMany", calls), -38026)
}

func TestCallManyTransactionBoundaries(t *testing.T) {
	transient := common.BytesToAddress(common.FromHex("0xcafe0010")) // return TLOAD(0), then TSTORE(0, 1)
	counter := common.BytesToAddress(common.FromHex("0xcafe0011"))   // SSTORE(0, SLOAD(0) + 1)
	env := common.BytesToAddress(common.FromHex("0xcafe0012"))       // return NUMBER, TIMESTAMP
	api, _ := newTestAPI(t, nil, types.GenesisAlloc{
		transient: {Code: common.FromHex("60005c600052600160005d60406000f3")},
		counter:   {Code: common.FromHex("60005460010160005500")},
		env:       {Code: common.FromHex("436000524260405260806000f3")},
	})
	call := func(to *common.Address, data []byte, kinds ...string) CallManyEntry {
		return CallManyEntry{testCallArgs(to, data), Outputs(kinds)}
	}
	results, err := api.CallMany(context.Background(), []CallManyEntry{
		call(&transient, nil), call(&transient, nil),
		call(&counter, nil, "trace"), call(&counter, nil, "trace"),
		call(&env, nil), call(&env, nil),
	}, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Transient storage starts empty for every item.
	for _, i := range []int{0, 1} {
		if !bytes.Equal(results[i].Output, make([]byte, 64)) {
			t.Fatalf("item %d: transient storage leaked: %x", i, []byte(results[i].Output))
		}
	}
	// The second increment sees original value 1 and a cold slot, exactly like
	// a separate call on the first increment's post-state.
	slot := map[common.StorageKey]common.StorageValue64{{}: {63: 1}}
	single, err := api.Call(context.Background(), testCallArgs(&counter, nil), Outputs{"trace"}, nil, &qrlapi.StateOverride{counter: qrlapi.OverrideAccount{StateDiff: &slot}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if have, want := results[3].Trace[0].Result.(parity.CallResult).GasUsed, single.Trace[0].Result.(parity.CallResult).GasUsed; have != want {
		t.Fatalf("second increment used %d gas, want %d", have, want)
	}
	// Items share one block environment.
	if !bytes.Equal(results[4].Output, results[5].Output) {
		t.Fatalf("environment advanced: %x %x", []byte(results[4].Output), []byte(results[5].Output))
	}
}

func TestCallFields(t *testing.T) {
	api, backend := newTestAPI(t, common.FromHex("602a60005260406000f3"), nil)
	client := newTestClient(t, api)
	var baseline Execution
	args := map[string]any{"from": testSender, "to": testTarget, "chainId": hexutil.EncodeBig(backend.ChainConfig().ChainID)}
	if err := client.Call(&baseline, "trace_call", args, Outputs{}); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"futureField", "blobs", "proofs"} {
		for _, value := range []any{nil, "ignored"} {
			args[field] = value
			var result Execution
			if err := client.Call(&result, "trace_call", args, Outputs{}); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(result.Output, baseline.Output) {
				t.Fatal("unknown field changed execution")
			}
			delete(args, field)
		}
	}
	// An explicit null is an omitted member.
	var omitted Execution
	if err := client.Call(&omitted, "trace_call", map[string]any{}, Outputs{}); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"gas", "chainId"} {
		var result Execution
		if err := client.Call(&result, "trace_call", map[string]any{field: nil}, Outputs{}); err != nil {
			t.Fatalf("null %s: %v", field, err)
		}
		if !bytes.Equal(result.Output, omitted.Output) {
			t.Fatalf("null %s changed execution", field)
		}
	}
}

func TestConflictingCallFields(t *testing.T) {
	api, _ := newTestAPI(t, nil, nil)
	client := newTestClient(t, api)
	for _, fields := range []map[string]any{
		{"chainId": "0xffff"},
		{"data": "0x01", "input": "0x02"},
	} {
		fields["to"] = testTarget
		var result json.RawMessage
		requireErrorCode(t, client.Call(&result, "trace_call", fields, Outputs{}), -32602)
	}
}

func TestFilterBounds(t *testing.T) {
	config := *params.AllBeaconProtocolChanges
	key, _ := wallet.RestoreFromSeedHex("010000" + strings.Repeat("0", 95) + "4")
	backend := newTestBackend(t, 3, &core.Genesis{Config: &config, GasLimit: 20_000_000, BaseFee: big.NewInt(params.InitialBaseFee), Alloc: types.GenesisAlloc{
		key.GetAddress(): {Balance: big.NewInt(1e18)},
	}}, func(i int, block *core.BlockGen) {
		block.AddTx(types.MustSignNewTx(key, types.NewZondSigner(config.ChainID), &types.DynamicFeeTx{
			Nonce: uint64(i), Gas: params.TxGas, GasFeeCap: big.NewInt(2 * params.InitialBaseFee), GasTipCap: big.NewInt(2 * params.InitialBaseFee), To: &testTarget,
		}))
	})
	t.Cleanup(backend.teardown)
	client := newTestClient(t, NewAPI(backend))
	// Bounds beyond the head, reversed ranges (including an explicit toBlock
	// before the omitted latest start), pending and block hashes (plain or as
	// EIP-1898 objects) are invalid parameters.
	head := backend.chain.CurrentBlock().Hash()
	for _, filter := range []map[string]any{
		{"fromBlock": "0x4"}, {"toBlock": "0x4"}, {"fromBlock": "0x1", "toBlock": "0xffff"},
		{"fromBlock": "0x2", "toBlock": "0x1"}, {"toBlock": "0x2"}, {"fromBlock": "latest", "toBlock": "0x1"},
		{"fromBlock": "pending"}, {"toBlock": "pending"},
		{"fromBlock": head}, {"toBlock": map[string]any{"blockHash": head}}, {"fromBlock": map[string]any{"blockNumber": "0x3"}},
	} {
		var result json.RawMessage
		requireErrorCode(t, client.Call(&result, "trace_filter", filter), -32602)
	}
	// Omitted bounds select only the head block.
	for _, filter := range []map[string]any{{}, {"fromBlock": "latest"}, {"toBlock": "latest"}, {"fromBlock": "0x3"}} {
		var frames []map[string]any
		if err := client.Call(&frames, "trace_filter", filter); err != nil {
			t.Fatalf("%v: %v", filter, err)
		}
		if len(frames) != 1 || frames[0]["blockNumber"] != 3.0 || frames[0]["type"] != "call" {
			t.Fatalf("%v: %+v", filter, frames)
		}
	}
	var frames []map[string]any
	if err := client.Call(&frames, "trace_filter", map[string]any{"fromBlock": "0x1"}); err != nil || len(frames) != 3 {
		t.Fatalf("explicit history search: %+v %v", frames, err)
	}
	// Without a pending block, single-block selectors reject pending too;
	// genesis has no records.
	var result json.RawMessage
	requireErrorCode(t, client.Call(&result, "trace_block", "pending"), -32602)
	requireErrorCode(t, client.Call(&result, "trace_replayBlockTransactions", "pending", Outputs{}), -32602)
	for _, method := range []string{"trace_block", "trace_replayBlockTransactions"} {
		args := []any{"0x0"}
		if method != "trace_block" {
			args = append(args, Outputs{"trace"})
		}
		if err := client.Call(&result, method, args...); err != nil || string(result) != "[]" {
			t.Fatalf("%s genesis: %s %v", method, result, err)
		}
	}
}

type blockErrorBackend struct {
	Backend
	err error
}

func (b blockErrorBackend) HeaderByNumber(ctx context.Context, number rpc.BlockNumber) (*types.Header, error) {
	if number == rpc.LatestBlockNumber {
		return b.Backend.HeaderByNumber(ctx, number)
	}
	return nil, b.err
}

func (b blockErrorBackend) BlockByNumber(context.Context, rpc.BlockNumber) (*types.Block, error) {
	return nil, b.err
}

func TestBackendErrors(t *testing.T) {
	_, backend := newTestAPI(t, nil, nil)
	for _, number := range []rpc.BlockNumber{rpc.SafeBlockNumber, rpc.FinalizedBlockNumber} {
		for _, original := range []error{errors.New("database unavailable"), &rpcError{4444, "pruned history"}} {
			api := NewAPI(blockErrorBackend{backend, original})
			_, blockErr := api.Block(context.Background(), number)
			_, filterErr := api.Filter(context.Background(), FilterArgs{FromBlock: &number})
			for _, err := range []error{blockErr, filterErr} {
				if err != original {
					t.Fatalf("backend error was reclassified: %v -> %v", original, err)
				}
			}
		}
	}
}

func TestPrunedTransactionLookup(t *testing.T) {
	api, backend := newTestAPI(t, nil, nil)
	client := newTestClient(t, api)
	for _, tail := range []uint64{0, 1, 2} {
		rawdb.WriteTxIndexTail(backend.ChainDb(), tail)
		for _, method := range []string{"trace_transaction", "trace_get", "trace_replayTransaction"} {
			args := []any{common.Hash512{31: 1}}
			if method != "trace_transaction" {
				args = append(args, []string{})
			}
			var result json.RawMessage
			err := client.Call(&result, method, args...)
			if tail > 1 {
				requireErrorCode(t, err, 4444)
			} else if err != nil || string(result) != "null" {
				t.Fatalf("complete lookup: %s %v", result, err)
			}
		}
	}
}
