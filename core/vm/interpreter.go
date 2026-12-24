// Copyright 2014 The go-ethereum Authors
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

package vm

import (
	"github.com/holiman/uint256"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/math"
	"github.com/theQRL/go-qrl/common/uint512"
	"github.com/theQRL/go-qrl/core/tracing"
)

// Config are the configuration options for the Interpreter
type Config struct {
	Tracer                  *tracing.Hooks
	NoBaseFee               bool  // Forces the EIP-1559 baseFee to 0 (needed for 0 price calls)
	EnablePreimageRecording bool  // Enables recording of SHA3/keccak preimages
	ExtraQips               []int // Additional QIPS that are to be enabled
}

// ScopeContext contains the things that are per-call, such as stack and memory,
// but not transients like pc and gas
type ScopeContext struct {
	Memory   *Memory
	Stack    *Stack
	Contract *Contract
}

// MemoryData returns the underlying memory slice. Callers must not modify the contents
// of the returned data.
func (ctx *ScopeContext) MemoryData() []byte {
	if ctx.Memory == nil {
		return nil
	}
	return ctx.Memory.Data()
}

// MemoryData returns the stack data. Callers must not modify the contents
// of the returned data.
func (ctx *ScopeContext) StackData() []uint512.Int {
	if ctx.Stack == nil {
		return nil
	}
	return ctx.Stack.Data()
}

// Caller returns the current caller.
func (ctx *ScopeContext) Caller() common.Address {
	return ctx.Contract.Caller()
}

// Address returns the address where this scope of execution is taking place.
func (ctx *ScopeContext) Address() common.Address {
	return ctx.Contract.Address()
}

// CallValue returns the value supplied with this call.
func (ctx *ScopeContext) CallValue() *uint256.Int {
	return ctx.Contract.Value()
}

// CallInput returns the input/calldata with this call. Callers must not modify
// the contents of the returned data.
func (ctx *ScopeContext) CallInput() []byte {
	return ctx.Contract.Input
}

// ContractCode returns the code of the contract being executed.
func (ctx *ScopeContext) ContractCode() []byte {
	return ctx.Contract.Code
}

// opcodeContext wraps the execution scope with the refund snapshot for tracer hooks.
type opcodeContext struct {
	*ScopeContext
	refund uint64
}

func newOpcodeContext(sc *ScopeContext) *opcodeContext {
	return &opcodeContext{ScopeContext: sc}
}

func (ctx *opcodeContext) setRefund(refund uint64) {
	ctx.refund = refund
}

func (ctx *opcodeContext) RefundBeforeOpcode() uint64 {
	return ctx.refund
}

// Run loops and evaluates the contract's code with the given input data and returns
// the return byte-slice and an error if one occurred.
//
// It's important to note that any errors returned by the interpreter should be
// considered a revert-and-consume-all-gas operation except for
// ErrExecutionReverted which means revert-and-keep-gas-left.
func (qrvm *QRVM) Run(contract *Contract, input []byte, readOnly bool) (ret []byte, err error) {
	// Increment the call depth which is restricted to 1024
	qrvm.depth++
	defer func() { qrvm.depth-- }()

	// Make sure the readOnly is only set if we aren't in readOnly yet.
	// This also makes sure that the readOnly flag isn't removed for child calls.
	if readOnly && !qrvm.readOnly {
		qrvm.readOnly = true
		defer func() { qrvm.readOnly = false }()
	}

	// Reset the previous call's return data. It's unimportant to preserve the old buffer
	// as every returning call will return new data anyway.
	qrvm.returnData = nil

	// Don't bother with the execution if there's no code.
	if len(contract.Code) == 0 {
		return nil, nil
	}
	contract.Input = input

	mem := NewMemory()  // bound memory
	stack := newstack() // local stack
	scope := &ScopeContext{
		Memory:   mem,
		Stack:    stack,
		Contract: contract,
	}
	defer func() {
		returnStack(stack)
		mem.Free()
	}()

	// The generated fast path resolves its gas and handlers at generate time, so it
	// cannot see table changes made by ExtraQips. Those configs run the table
	// loop, as do tracing and the differential test via forceTableLoop.
	if qrvm.forceTableLoop || len(qrvm.Config.ExtraQips) > 0 || qrvm.Config.Tracer != nil {
		return qrvm.execTraced(scope)
	}
	return qrvm.execUntraced(scope)
}

// execTraced is the old table-walking interpreter loop. It dispatches every
// opcode through the operation table and emits the tracing hooks exactly as
// before. It stays hand-written so trace output does not change.
//
// The differential test also runs this loop without a tracer and compares it
// against the generated execUntraced, which keeps the two from drifting
// apart.
func (qrvm *QRVM) execTraced(scope *ScopeContext) (ret []byte, err error) {
	var (
		op          OpCode     // current opcode
		jumpTable   *JumpTable = qrvm.table
		mem                    = scope.Memory
		stack                  = scope.Stack
		contract               = scope.Contract
		callContext            = scope
		// For optimisation reason we're using uint64 as the program counter.
		// It's theoretically possible to go above 2^64. The YP defines the PC
		// to be uint256. Practically much less so feasible.
		pc   = uint64(0) // program counter
		cost uint64
		// copies used by tracer
		pcCopy  uint64 // needed for the deferred QRVMLogger
		gasCopy uint64 // for QRVMLogger to log gas remaining before execution
		logged  bool   // deferred QRVMLogger should ignore already logged steps
		res     []byte // result of the opcode execution function
		debug   = qrvm.Config.Tracer != nil

		// The opcode context being provided to tracer
		traceContext = newOpcodeContext(callContext)
	)
	if debug {
		defer func() { // this deferred method handles exit-with-error
			if err == nil {
				return
			}
			if !logged && qrvm.Config.Tracer.OnOpcode != nil {
				qrvm.Config.Tracer.OnOpcode(pcCopy, byte(op), gasCopy, cost, traceContext, qrvm.returnData, qrvm.depth, VMErrorFromErr(err))
			}
			if logged && qrvm.Config.Tracer.OnFault != nil {
				qrvm.Config.Tracer.OnFault(pcCopy, byte(op), gasCopy, cost, traceContext, qrvm.depth, VMErrorFromErr(err))
			}
		}()
	}
	// The Interpreter main run loop (contextual). This loop runs until either an
	// explicit STOP or RETURN is executed, an error occurred during the execution
	// of one of the operations or until the done flag is set by the parent context.
	_ = jumpTable[0] // nil-check the jumpTable out of the loop
	for {
		if debug {
			// Capture pre-execution values for tracing.
			logged, pcCopy, gasCopy = false, pc, contract.Gas
			if qrvm.Config.Tracer.OnOpcode != nil {
				traceContext.setRefund(qrvm.StateDB.GetRefund())
			}
		}
		// Get the operation from the jump table and validate the stack to ensure there are
		// enough stack items available to perform the operation.
		op = contract.GetOp(pc)
		operation := jumpTable[op]
		cost = operation.constantGas // For tracing
		// Validate stack
		if sLen := stack.len(); sLen < operation.minStack {
			return nil, &ErrStackUnderflow{stackLen: sLen, required: operation.minStack}
		} else if sLen > operation.maxStack {
			return nil, &ErrStackOverflow{stackLen: sLen, limit: operation.maxStack}
		}
		if !contract.UseGas(cost, qrvm.Config.Tracer, tracing.GasChangeIgnored) {
			return nil, ErrOutOfGas
		}

		// All ops with a dynamic memory usage also has a dynamic gas cost. Size the
		// memory and charge dynamic gas here.
		var memorySize uint64
		var dynamicCost uint64
		memorySize, dynamicCost, err = contract.meterDynamicGas(operation, qrvm, stack, mem)
		// cost is explicitly set so that the capture state defer method can get the proper cost
		cost += dynamicCost // for tracing
		if err != nil {
			return nil, err
		}

		// Do tracing before potential memory expansion
		if debug {
			if qrvm.Config.Tracer.OnGasChange != nil {
				qrvm.Config.Tracer.OnGasChange(gasCopy, gasCopy-cost, tracing.GasChangeCallOpCode)
			}
			if qrvm.Config.Tracer.OnOpcode != nil {
				qrvm.Config.Tracer.OnOpcode(pc, byte(op), gasCopy, cost, traceContext, qrvm.returnData, qrvm.depth, VMErrorFromErr(err))
				logged = true
			}
		}
		if memorySize > 0 {
			mem.Resize(memorySize)
		}

		// execute the operation
		res, err = operation.execute(&pc, qrvm, callContext)
		if err != nil {
			break
		}
		pc++
	}

	if err == errStopToken {
		err = nil // clear stop token error
	}

	return res, err
}

// computeMemorySize runs an operation's memorySize function and word-aligns the
// result, guarding overflow. The traced loop and the default case call it, and the
// direct-call ops splice its body with memFn bound to the opcode's own function.
func computeMemorySize(memFn memorySizeFunc, stack *Stack) (uint64, error) {
	memSize, overflow := memFn(stack)
	if overflow {
		return 0, ErrGasUintOverflow
	}
	// memory is expanded in VM words. Gas is also calculated in words.
	size, overflow := math.SafeMul(toWordSize(memSize), uint64(WordBytes))
	if overflow {
		return 0, ErrGasUintOverflow
	}
	return size, nil
}

// chargeDynamicGas runs an operation's dynamicGas function, treats a computation
// failure as out of gas, and charges the cost. It returns the cost so the traced
// loop can report it. The traced loop and the default case call it, and the
// direct-call ops splice its body with dynFn bound to the opcode's own function.
func (contract *Contract) chargeDynamicGas(dynFn gasFunc, qrvm *QRVM, stack *Stack, mem *Memory, memorySize uint64) (uint64, error) {
	dynamicCost, gerr := dynFn(qrvm, contract, stack, mem, memorySize)
	if gerr != nil || !contract.UseGas(dynamicCost, qrvm.Config.Tracer, tracing.GasChangeIgnored) {
		return dynamicCost, ErrOutOfGas
	}
	return dynamicCost, nil
}

// meterDynamicGas sizes the memory an operation needs and charges its dynamic
// gas, returning the size to expand to and the charged cost (which the traced
// loop reports). The caller expands the memory afterward. computeMemorySize and
// chargeDynamicGas do the work, guarded here for the generic table paths. The
// direct-call ops splice those two by name and skip the guards.
func (contract *Contract) meterDynamicGas(operation *operation, qrvm *QRVM, stack *Stack, mem *Memory) (memorySize uint64, dynamicCost uint64, err error) {
	if operation.dynamicGas != nil {
		if operation.memorySize != nil {
			if memorySize, err = computeMemorySize(operation.memorySize, stack); err != nil {
				return memorySize, dynamicCost, err
			}
		}
		if dynamicCost, err = contract.chargeDynamicGas(operation.dynamicGas, qrvm, stack, mem, memorySize); err != nil {
			return memorySize, dynamicCost, err
		}
	}
	return memorySize, dynamicCost, nil
}
