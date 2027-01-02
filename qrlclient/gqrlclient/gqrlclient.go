// Copyright 2021 The go-ethereum Authors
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

// Package gqrlclient provides an RPC client for gqrl-specific APIs.
package gqrlclient

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"runtime"
	"runtime/debug"
	"time"

	qrl "github.com/theQRL/go-qrl"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/p2p"
	"github.com/theQRL/go-qrl/qrl/tracers"
	"github.com/theQRL/go-qrl/rpc"
)

// Client is a wrapper around rpc.Client that implements gqrl-specific functionality.
//
// If you want to use the standardized QRL RPC functionality, use qrlclient.Client instead.
type Client struct {
	c *rpc.Client
}

// New creates a client that uses the given RPC client.
func New(c *rpc.Client) *Client {
	return &Client{c}
}

// CreateAccessList tries to create an access list for a specific transaction based on the
// current pending state of the blockchain.
func (qc *Client) CreateAccessList(ctx context.Context, msg qrl.CallMsg) (*types.AccessList, uint64, string, error) {
	type accessListResult struct {
		Accesslist *types.AccessList `json:"accessList"`
		Error      string            `json:"error,omitempty"`
		GasUsed    hexutil.Uint64    `json:"gasUsed"`
	}
	var result accessListResult
	if err := qc.c.CallContext(ctx, &result, "qrl_createAccessList", toCallArg(msg)); err != nil {
		return nil, 0, "", err
	}
	return result.Accesslist, uint64(result.GasUsed), result.Error, nil
}

// AccountResult is the result of a GetProof operation.
type AccountResult struct {
	Address      common.Address  `json:"address"`
	AccountProof []string        `json:"accountProof"`
	Balance      *big.Int        `json:"balance"`
	CodeHash     common.Hash512  `json:"codeHash"`
	Nonce        uint64          `json:"nonce"`
	StorageHash  common.Hash512  `json:"storageHash"`
	StorageProof []StorageResult `json:"storageProof"`
}

// StorageResult provides a proof for a key-value pair.
type StorageResult struct {
	Key   string   `json:"key"`
	Value *big.Int `json:"value"`
	Proof []string `json:"proof"`
}

// GetProof returns the account and storage values of the specified account including the Merkle-proof.
// The block number can be nil, in which case the value is taken from the latest known block.
func (qc *Client) GetProof(ctx context.Context, account common.Address, keys []string, blockNumber *big.Int) (*AccountResult, error) {
	type storageResult struct {
		Key   string        `json:"key"`
		Value *hexutil.U512 `json:"value"`
		Proof []string      `json:"proof"`
	}

	type accountResult struct {
		Address      common.Address  `json:"address"`
		AccountProof []string        `json:"accountProof"`
		Balance      *hexutil.Big    `json:"balance"`
		CodeHash     common.Hash512  `json:"codeHash"`
		Nonce        hexutil.Uint64  `json:"nonce"`
		StorageHash  common.Hash512  `json:"storageHash"`
		StorageProof []storageResult `json:"storageProof"`
	}

	// Avoid keys being 'null'.
	if keys == nil {
		keys = []string{}
	}

	var res accountResult
	err := qc.c.CallContext(ctx, &res, "qrl_getProof", account, keys, toBlockNumArg(blockNumber))
	if err != nil {
		return nil, err
	}
	// Turn hexutils back to normal data types
	storageResults := make([]StorageResult, 0, len(res.StorageProof))
	for _, st := range res.StorageProof {
		storageResults = append(storageResults, StorageResult{
			Key:   st.Key,
			Value: st.Value.ToInt(),
			Proof: st.Proof,
		})
	}
	result := AccountResult{
		Address:      res.Address,
		AccountProof: res.AccountProof,
		Balance:      res.Balance.ToInt(),
		Nonce:        uint64(res.Nonce),
		CodeHash:     res.CodeHash,
		StorageHash:  res.StorageHash,
		StorageProof: storageResults,
	}
	return &result, nil
}

// CallContract executes a message call transaction, which is directly executed in the VM
// of the node, but never mined into the blockchain.
//
// blockNumber selects the block height at which the call runs. It can be nil, in which
// case the code is taken from the latest known block. Note that state from very old
// blocks might not be available.
//
// overrides specifies a map of contract states that should be overwritten before executing
// the message call.
// Please use qrlclient.CallContract instead if you don't need the override functionality.
func (qc *Client) CallContract(ctx context.Context, msg qrl.CallMsg, blockNumber *big.Int, overrides *map[common.Address]OverrideAccount) ([]byte, error) {
	var hex hexutil.Bytes
	err := qc.c.CallContext(
		ctx, &hex, "qrl_call", toCallArg(msg),
		toBlockNumArg(blockNumber), overrides,
	)
	return hex, err
}

// CallContractWithBlockOverrides executes a message call transaction, which is directly executed
// in the VM  of the node, but never mined into the blockchain.
//
// blockNumber selects the block height at which the call runs. It can be nil, in which
// case the code is taken from the latest known block. Note that state from very old
// blocks might not be available.
//
// overrides specifies a map of contract states that should be overwritten before executing
// the message call.
//
// blockOverrides specifies block fields exposed to the QRVM that can be overridden for the call.
//
// Please use qrlclient.CallContract instead if you don't need the override functionality.
func (qc *Client) CallContractWithBlockOverrides(ctx context.Context, msg qrl.CallMsg, blockNumber *big.Int, overrides *map[common.Address]OverrideAccount, blockOverrides BlockOverrides) ([]byte, error) {
	var hex hexutil.Bytes
	err := qc.c.CallContext(
		ctx, &hex, "qrl_call", toCallArg(msg),
		toBlockNumArg(blockNumber), overrides, blockOverrides,
	)
	return hex, err
}

// GCStats retrieves the current garbage collection stats from a gqrl node.
func (qc *Client) GCStats(ctx context.Context) (*debug.GCStats, error) {
	var result debug.GCStats
	err := qc.c.CallContext(ctx, &result, "debug_gcStats")
	return &result, err
}

// MemStats retrieves the current memory stats from a gqrl node.
func (qc *Client) MemStats(ctx context.Context) (*runtime.MemStats, error) {
	var result runtime.MemStats
	err := qc.c.CallContext(ctx, &result, "debug_memStats")
	return &result, err
}

// SetHead sets the current head of the local chain by block number.
// Note, this is a destructive action and may severely damage your chain.
// Use with extreme caution.
func (qc *Client) SetHead(ctx context.Context, number *big.Int) error {
	return qc.c.CallContext(ctx, nil, "debug_setHead", toBlockNumArg(number))
}

// GetNodeInfo retrieves the node info of a gqrl node.
func (qc *Client) GetNodeInfo(ctx context.Context) (*p2p.NodeInfo, error) {
	var result p2p.NodeInfo
	err := qc.c.CallContext(ctx, &result, "admin_nodeInfo")
	return &result, err
}

// SubscribeFullPendingTransactions subscribes to new pending transactions.
func (qc *Client) SubscribeFullPendingTransactions(ctx context.Context, ch chan<- *types.Transaction) (*rpc.ClientSubscription, error) {
	return qc.c.QRLSubscribe(ctx, ch, "newPendingTransactions", true)
}

// SubscribePendingTransactions subscribes to new pending transaction hashes.
func (qc *Client) SubscribePendingTransactions(ctx context.Context, ch chan<- common.Hash512) (*rpc.ClientSubscription, error) {
	return qc.c.QRLSubscribe(ctx, ch, "newPendingTransactions")
}

// TraceTransaction returns the structured logs created during the execution of QRVM
// and returns them as a JSON object.
func (qc *Client) TraceTransaction(ctx context.Context, hash common.Hash512, config *tracers.TraceConfig) (any, error) {
	var result any
	err := qc.c.CallContext(ctx, &result, "debug_traceTransaction", hash.Hex(), config)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// TraceBlock returns the structured logs created during the execution of QRVM
// and returns them as a JSON object.
func (qc *Client) TraceBlock(ctx context.Context, hash common.Hash512, config *tracers.TraceConfig) (any, error) {
	var result any
	err := qc.c.CallContext(ctx, &result, "debug_traceBlockByHash", hash, config)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CallTracerConfig configures the call tracer for
// TraceTransactionWithCallTracer and TraceCallWithCallTracer.
type CallTracerConfig struct {
	// OnlyTopCall, when true, limits tracing to the main (top-level) call only.
	OnlyTopCall bool
	// WithLog, when true, includes log emissions in the trace output.
	WithLog bool
	// Timeout is the maximum duration the tracer may run.
	// Zero means the server default (5s).
	Timeout time.Duration
}

//go:generate go run github.com/fjl/gencodec -type CallLog -field-override callLogMarshaling -out gen_calllog_json.go

// CallLog represents a log emitted during a traced call.
type CallLog struct {
	Address  common.Address    `json:"address"`
	Topics   []common.LogTopic `json:"topics"`
	Data     []byte            `json:"data"`
	Index    uint              `json:"index"`
	Position uint              `json:"position"`
}

type callLogMarshaling struct {
	Data     hexutil.Bytes
	Index    hexutil.Uint
	Position hexutil.Uint
}

//go:generate go run github.com/fjl/gencodec -type CallFrame -field-override callFrameMarshaling -out gen_callframe_json.go

// CallFrame contains the result of a call tracer run.
type CallFrame struct {
	Type         string          `json:"type"`
	From         common.Address  `json:"from"`
	Gas          uint64          `json:"gas"`
	GasUsed      uint64          `json:"gasUsed"`
	To           *common.Address `json:"to,omitempty"`
	Input        []byte          `json:"input"`
	Output       []byte          `json:"output,omitempty"`
	Error        string          `json:"error,omitempty"`
	RevertReason string          `json:"revertReason,omitempty"`
	Calls        []CallFrame     `json:"calls,omitempty"`
	Logs         []CallLog       `json:"logs,omitempty"`
	Value        *big.Int        `json:"value,omitempty"`
}

type callFrameMarshaling struct {
	Gas     hexutil.Uint64
	GasUsed hexutil.Uint64
	Input   hexutil.Bytes
	Output  hexutil.Bytes
	Value   *hexutil.Big
}

// TraceTransactionWithCallTracer traces a transaction with the call tracer
// and returns a typed CallFrame. If config is nil, defaults are used.
func (qc *Client) TraceTransactionWithCallTracer(ctx context.Context, txHash common.Hash512, config *CallTracerConfig) (*CallFrame, error) {
	var result CallFrame
	err := qc.c.CallContext(ctx, &result, "debug_traceTransaction", txHash, callTracerConfig(config))
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// TraceCallWithCallTracer executes a call with the call tracer and returns
// a typed CallFrame. blockNrOrHash selects the block context for the call.
// overrides specifies state overrides (nil for none), blockOverrides specifies
// block header overrides (nil for none), and config configures the tracer
// (nil for defaults).
func (qc *Client) TraceCallWithCallTracer(ctx context.Context, msg qrl.CallMsg, blockNrOrHash rpc.BlockNumberOrHash, overrides map[common.Address]OverrideAccount, blockOverrides *BlockOverrides, config *CallTracerConfig) (*CallFrame, error) {
	var result CallFrame
	err := qc.c.CallContext(ctx, &result, "debug_traceCall", toCallArg(msg), blockNrOrHash, callTraceCallConfig(config, overrides, blockOverrides))
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// callTracerConfig converts a CallTracerConfig to the wire-format TraceConfig.
func callTracerConfig(config *CallTracerConfig) *tracers.TraceConfig {
	tracer := "callTracer"
	tc := &tracers.TraceConfig{Tracer: &tracer}
	if config != nil {
		if config.OnlyTopCall || config.WithLog {
			cfg, _ := json.Marshal(struct {
				OnlyTopCall bool `json:"onlyTopCall"`
				WithLog     bool `json:"withLog"`
			}{config.OnlyTopCall, config.WithLog})
			tc.TracerConfig = cfg
		}
		if config.Timeout != 0 {
			s := config.Timeout.String()
			tc.Timeout = &s
		}
	}
	return tc
}

// callTraceCallConfig builds the wire-format TraceCallConfig for debug_traceCall,
// bundling tracer settings with optional state and block overrides.
func callTraceCallConfig(config *CallTracerConfig, overrides map[common.Address]OverrideAccount, blockOverrides *BlockOverrides) any {
	tc := callTracerConfig(config)
	// debug_traceCall expects a single config object that includes both
	// tracer settings and any state/block overrides.
	type traceCallConfig struct {
		*tracers.TraceConfig
		StateOverrides map[common.Address]OverrideAccount `json:"stateOverrides,omitempty"`
		BlockOverrides *BlockOverrides                    `json:"blockOverrides,omitempty"`
	}
	return &traceCallConfig{
		TraceConfig:    tc,
		StateOverrides: overrides,
		BlockOverrides: blockOverrides,
	}
}

func toBlockNumArg(number *big.Int) string {
	if number == nil {
		return "latest"
	}
	if number.Sign() >= 0 {
		return hexutil.EncodeBig(number)
	}
	// It's negative.
	if number.IsInt64() {
		return rpc.BlockNumber(number.Int64()).String()
	}
	// It's negative and large, which is invalid.
	return fmt.Sprintf("<invalid %d>", number)
}

func toCallArg(msg qrl.CallMsg) any {
	arg := map[string]any{
		"from": msg.From,
		"to":   msg.To,
	}
	if len(msg.Data) > 0 {
		arg["input"] = hexutil.Bytes(msg.Data)
	}
	if msg.Value != nil {
		arg["value"] = (*hexutil.Big)(msg.Value)
	}
	if msg.Gas != 0 {
		arg["gas"] = hexutil.Uint64(msg.Gas)
	}
	if msg.GasFeeCap != nil {
		arg["maxFeePerGas"] = (*hexutil.Big)(msg.GasFeeCap)
	}
	if msg.GasTipCap != nil {
		arg["maxPriorityFeePerGas"] = (*hexutil.Big)(msg.GasTipCap)
	}
	if msg.AccessList != nil {
		arg["accessList"] = msg.AccessList
	}
	return arg
}

// OverrideAccount specifies the state of an account to be overridden.
type OverrideAccount struct {
	// Nonce sets nonce of the account. Note: the nonce override will only
	// be applied when it is set to a non-zero value.
	Nonce uint64

	// Code sets the contract code. The override will be applied
	// when the code is non-nil, i.e. setting empty code is possible
	// using an empty slice.
	Code []byte

	// Balance sets the account balance.
	Balance *big.Int

	// State sets the complete storage. The override will be applied
	// when the given map is non-nil. Using an empty map wipes the
	// entire contract storage during the call.
	State map[common.StorageKey]common.StorageValue64

	// StateDiff allows overriding individual storage slots.
	StateDiff map[common.StorageKey]common.StorageValue64
}

func (a OverrideAccount) MarshalJSON() ([]byte, error) {
	type acc struct {
		Nonce     hexutil.Uint64                              `json:"nonce,omitempty"`
		Code      string                                      `json:"code,omitempty"`
		Balance   *hexutil.Big                                `json:"balance,omitempty"`
		State     any                                         `json:"state,omitempty"`
		StateDiff map[common.StorageKey]common.StorageValue64 `json:"stateDiff,omitempty"`
	}

	output := acc{
		Nonce:     hexutil.Uint64(a.Nonce),
		Balance:   (*hexutil.Big)(a.Balance),
		StateDiff: a.StateDiff,
	}
	if a.Code != nil {
		output.Code = hexutil.Encode(a.Code)
	}
	if a.State != nil {
		output.State = a.State
	}
	return json.Marshal(output)
}

// BlockOverrides specifies the  set of header fields to override.
type BlockOverrides struct {
	// Number overrides the block number.
	Number *big.Int
	// Time overrides the block timestamp. Time is applied only when
	// it is non-zero.
	Time uint64
	// GasLimit overrides the block gas limit. GasLimit is applied only when
	// it is non-zero.
	GasLimit uint64
	// Coinbase overrides the block coinbase. Coinbase is applied only when
	// it is different from the zero address.
	Coinbase common.Address
	// Random overrides the block extra data which feeds into the RANDOM opcode.
	// Random is applied only when it is a non-zero hash.
	Random common.Hash512
	// BaseFee overrides the block base fee.
	BaseFee *big.Int
}

func (o BlockOverrides) MarshalJSON() ([]byte, error) {
	type override struct {
		Number   *hexutil.Big    `json:"number,omitempty"`
		Time     hexutil.Uint64  `json:"time,omitempty"`
		GasLimit hexutil.Uint64  `json:"gasLimit,omitempty"`
		Coinbase *common.Address `json:"coinbase,omitempty"`
		Random   *common.Hash512 `json:"random,omitempty"`
		BaseFee  *hexutil.Big    `json:"baseFee,omitempty"`
	}

	output := override{
		Number:   (*hexutil.Big)(o.Number),
		Time:     hexutil.Uint64(o.Time),
		GasLimit: hexutil.Uint64(o.GasLimit),
		BaseFee:  (*hexutil.Big)(o.BaseFee),
	}
	if o.Coinbase != (common.Address{}) {
		output.Coinbase = &o.Coinbase
	}
	if o.Random != (common.Hash512{}) {
		output.Random = &o.Random
	}
	return json.Marshal(output)
}
