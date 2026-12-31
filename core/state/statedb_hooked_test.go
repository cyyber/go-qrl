// Copyright 2024 The go-ethereum Authors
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

package state

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/holiman/uint256"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/rawdb"
	"github.com/theQRL/go-qrl/core/tracing"
	"github.com/theQRL/go-qrl/core/types"
)

// TestHooks is a basic sanity-check of all hooks
func TestHooks(t *testing.T) {
	inner, _ := New(types.EmptyRootHash, NewDatabase(rawdb.NewMemoryDatabase()), nil)
	inner.SetTxContext(common.Hash512{0x11}, 100) // For the log
	var result []string
	var wants = []string{
		"QaA000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000.balance: 0->100 (Unspecified)",
		"QaA000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000.balance: 100->50 (Transfer)",
		"QaA000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000.nonce: 0->1337",
		"QaA000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000.code:  (0x0eab42de4c3ceb9235fc91acffe746b29c29a8c366b7c60e4e67c466f36a4304c00fa9caf9d87976ba469bcbe06713b435f091ef2769fb160cdab33d3670680e) ->0x1325 (0x4fe100ad370583c7ea6e23b1c4fd65e99da9fa0c2ccad6ac4235222abae24ded852c828c1f11801c1438454ce16d74773b9018560a658886faef0532f8dddeb8)",
		"QaA000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000.storage slot 0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001: 0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000 ->0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000011",
		"QaA000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000.storage slot 0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001: 0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000011 ->0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000022",
		"log 100",
	}
	emitF := func(format string, a ...any) {
		result = append(result, fmt.Sprintf(format, a...))
	}
	sdb := NewHookedState(inner, &tracing.Hooks{
		OnBalanceChange: func(addr common.Address, prev, new *big.Int, reason tracing.BalanceChangeReason) {
			emitF("%v.balance: %v->%v (%v)", addr, prev, new, reason)
		},
		OnNonceChange: func(addr common.Address, prev, new uint64) {
			emitF("%v.nonce: %v->%v", addr, prev, new)
		},
		OnCodeChange: func(addr common.Address, prevCodeHash common.Hash512, prevCode []byte, codeHash common.Hash512, code []byte) {
			emitF("%v.code: %#x (%v) ->%#x (%v)", addr, prevCode, prevCodeHash, code, codeHash)
		},
		OnStorageChange: func(addr common.Address, slot common.Hash512, prev, new common.StorageValue64) {
			emitF("%v.storage slot %v: %v ->%v", addr, slot, prev, new)
		},
		OnLog: func(log *types.Log) {
			emitF("log %v", log.TxIndex)
		},
	})
	sdb.AddBalance(common.Address{0xaa}, uint256.NewInt(100), tracing.BalanceChangeUnspecified)
	sdb.SubBalance(common.Address{0xaa}, uint256.NewInt(50), tracing.BalanceChangeTransfer)
	sdb.SetNonce(common.Address{0xaa}, 1337, tracing.NonceChangeGenesis)
	sdb.SetCode(common.Address{0xaa}, []byte{0x13, 37}, tracing.CodeChangeUnspecified)
	sdb.SetState(common.Address{0xaa}, common.HexToHash512("0x01"), common.HexToStorageValue64("0x11"))
	sdb.SetState(common.Address{0xaa}, common.HexToHash512("0x01"), common.HexToStorageValue64("0x22"))
	sdb.SetTransientState(common.Address{0xaa}, common.HexToHash512("0x02"), common.HexToStorageValue64("0x01"))
	sdb.SetTransientState(common.Address{0xaa}, common.HexToHash512("0x02"), common.HexToStorageValue64("0x02"))
	sdb.AddLog(&types.Log{
		Address: common.Address{0xbb},
	})

	if len(result) != len(wants) {
		t.Fatalf("number of tracing events wrong, have %d want %d", len(result), len(wants))
	}

	for i, want := range wants {
		if have := result[i]; have != want {
			t.Fatalf("error event %d, have\n%v\nwant%v\n", i, have, want)
		}
	}
}

func TestHooks_OnCodeChangeV2(t *testing.T) {
	inner, _ := New(types.EmptyRootHash, NewDatabase(rawdb.NewMemoryDatabase()), nil)

	var result []string
	var wants = []string{
		"QaA000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000.code:  (0x0eab42de4c3ceb9235fc91acffe746b29c29a8c366b7c60e4e67c466f36a4304c00fa9caf9d87976ba469bcbe06713b435f091ef2769fb160cdab33d3670680e) ->0x1325 (0x4fe100ad370583c7ea6e23b1c4fd65e99da9fa0c2ccad6ac4235222abae24ded852c828c1f11801c1438454ce16d74773b9018560a658886faef0532f8dddeb8) ContractCreation",
		"QBB000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000.code:  (0x0eab42de4c3ceb9235fc91acffe746b29c29a8c366b7c60e4e67c466f36a4304c00fa9caf9d87976ba469bcbe06713b435f091ef2769fb160cdab33d3670680e) ->0x1326 (0x5434e2c9b08b3eb456be7c9b2a1f9cb6d525900faf360be843c0d8987174629bb3ebf55e7f4939fad8fcdbea03c750c48a6f6f18267a5317aa1734b63d1bed14) ContractCreation",
	}
	emitF := func(format string, a ...any) {
		result = append(result, fmt.Sprintf(format, a...))
	}
	sdb := NewHookedState(inner, &tracing.Hooks{
		OnCodeChangeV2: func(addr common.Address, prevCodeHash common.Hash512, prevCode []byte, codeHash common.Hash512, code []byte, reason tracing.CodeChangeReason) {
			emitF("%v.code: %#x (%v) ->%#x (%v) %s", addr, prevCode, prevCodeHash, code, codeHash, reason)
		},
	})
	sdb.SetCode(common.Address{0xaa}, []byte{0x13, 37}, tracing.CodeChangeContractCreation)
	sdb.SetCode(common.Address{0xbb}, []byte{0x13, 38}, tracing.CodeChangeContractCreation)

	if len(result) != len(wants) {
		t.Fatalf("number of tracing events wrong, have %d want %d", len(result), len(wants))
	}

	for i, want := range wants {
		if have := result[i]; have != want {
			t.Fatalf("error event %d, have\n%v\nwant%v\n", i, have, want)
		}
	}
}
