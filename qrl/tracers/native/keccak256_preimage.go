package native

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

import (
	"encoding/json"
	"sync/atomic"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/core/tracing"
	"github.com/theQRL/go-qrl/core/vm"
	"github.com/theQRL/go-qrl/crypto"
	"github.com/theQRL/go-qrl/log"
	"github.com/theQRL/go-qrl/params"
	"github.com/theQRL/go-qrl/qrl/tracers"
	"github.com/theQRL/go-qrl/qrl/tracers/internal"
)

func init() {
	tracers.DefaultDirectory.Register("keccak256PreimageTracer", newKeccak256PreimageTracer, false)
}

// keccak256PreimageTracer is a native tracer that collects preimages of all KECCAK256
// and KECCAK512 operations, keyed by the word that the operation puts on the stack.
// This tracer is particularly useful for analyzing smart contract execution patterns,
// especially when debugging storage access in Solidity mappings and dynamic arrays.
type keccak256PreimageTracer struct {
	computedHashes map[common.Hash512]hexutil.Bytes
	stopErr        atomic.Pointer[error] // Reason for the interruption, populated by Stop
}

// newKeccak256PreimageTracer returns a new keccak256PreimageTracer instance.
func newKeccak256PreimageTracer(ctx *tracers.Context, cfg json.RawMessage, chainConfig *params.ChainConfig) (*tracers.Tracer, error) {
	t := &keccak256PreimageTracer{
		computedHashes: make(map[common.Hash512]hexutil.Bytes),
	}
	return &tracers.Tracer{
		Hooks: &tracing.Hooks{
			OnOpcode: t.OnOpcode,
		},
		GetResult: t.GetResult,
		Stop:      t.Stop,
	}, nil
}

func (t *keccak256PreimageTracer) OnOpcode(pc uint64, op byte, gas, cost uint64, scope tracing.OpContext, rData []byte, depth int, err error) {
	// Skip if tracing was interrupted
	if t.stopErr.Load() != nil {
		return
	}
	if op == byte(vm.KECCAK256) || op == byte(vm.KECCAK512) {
		sd := scope.StackData()
		// it turns out that sometimes the stack is empty, qrvm will fail in this case, but we should not panic here
		if len(sd) < 2 {
			return
		}

		dataOffset := internal.StackBack(sd, 0).Uint64()
		dataLength := internal.StackBack(sd, 1).Uint64()
		preimage, err := internal.GetMemoryCopyPadded(scope.MemoryData(), int64(dataOffset), int64(dataLength))
		if err != nil {
			log.Warn("keccak256PreimageTracer: failed to copy keccak preimage from memory", "err", err)
			return
		}

		hash := crypto.Keccak512Hash(preimage)
		if op == byte(vm.KECCAK256) {
			hash = common.BytesToHash512(crypto.Keccak256(preimage))
		}

		t.computedHashes[hash] = hexutil.Bytes(preimage)
	}
}

// GetResult returns the collected keccak256 preimages as a JSON object mapping hashes to preimages.
func (t *keccak256PreimageTracer) GetResult() (json.RawMessage, error) {
	msg, err := json.Marshal(t.computedHashes)
	if err != nil {
		return nil, err
	}
	if errp := t.stopErr.Load(); errp != nil {
		return msg, *errp
	}
	return msg, nil
}

// Stop terminates execution of the tracer.
func (t *keccak256PreimageTracer) Stop(err error) {
	t.stopErr.Store(&err)
}
