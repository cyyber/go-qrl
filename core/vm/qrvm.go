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
	"math/big"
	"sync/atomic"

	"github.com/holiman/uint256"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/uint512"
	"github.com/theQRL/go-qrl/core/tracing"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/crypto"
	"github.com/theQRL/go-qrl/log"
	"github.com/theQRL/go-qrl/params"
)

type (
	// CanTransferFunc is the signature of a transfer guard function
	CanTransferFunc func(StateDB, common.Address, *uint256.Int) bool
	// TransferFunc is the signature of a transfer function
	TransferFunc func(StateDB, common.Address, common.Address, *uint256.Int)
	// GetHashFunc returns the n'th block hash in the blockchain
	// and is used by the BLOCKHASH QRVM op code.
	GetHashFunc func(uint64) common.Hash512
)

func (qrvm *QRVM) precompile(addr common.Address) (PrecompiledContract, bool) {
	precompiles := PrecompiledContractsZond
	p, ok := precompiles[addr]
	return p, ok
}

// BlockContext provides the QRVM with auxiliary information. Once provided
// it shouldn't be modified.
type BlockContext struct {
	// CanTransfer returns whether the account contains
	// sufficient quanta to transfer the value
	CanTransfer CanTransferFunc
	// Transfer transfers quanta from one account to the other
	Transfer TransferFunc
	// GetHash returns the hash corresponding to n
	GetHash GetHashFunc

	// Block information
	Coinbase    common.Address  // Provides information for COINBASE
	GasLimit    uint64          // Provides information for GASLIMIT
	BlockNumber *big.Int        // Provides information for NUMBER
	Time        uint64          // Provides information for TIME
	BaseFee     *big.Int        // Provides information for BASEFEE (0 if vm runs with NoBaseFee flag and 0 gas price)
	Random      *common.Hash512 // Provides information for PREVRANDAO
}

// TxContext provides the QRVM with information about a transaction.
// All fields can change between transactions.
type TxContext struct {
	// Message information
	Origin   common.Address // Provides information for ORIGIN
	GasPrice *big.Int       // Provides information for GASPRICE (and is used to zero the basefee if NoBaseFee is set)
}

// QRVM is the Quantum Resistant Virtual Machine base object and
// provides the necessary tools to run a contract on the given state
// with the provided context. It should be noted that any error
// generated through any of the calls should be considered a
// revert-state-and-consume-all-gas operation, no checks on
// specific errors should ever be performed. The interpreter makes
// sure that any errors generated are to be considered faulty code.
//
// The QRVM should never be reused and is not thread safe.
type QRVM struct {
	// Context provides auxiliary blockchain related information
	Context BlockContext
	TxContext

	// StateDB gives access to the underlying state
	StateDB StateDB

	// table holds the opcode specific handlers
	table *JumpTable

	// depth is the current call stack
	depth int

	// chainConfig contains information about the current chain
	chainConfig *params.ChainConfig

	// virtual machine configuration options used to initialise the qrvm
	Config Config

	// abort is used to abort the QRVM calling operations
	abort atomic.Bool

	// callGasTemp holds the gas available for the current call. This is needed because the
	// available gas is calculated in gasCall* according to the 63/64 rule and later
	// applied in opCall*.
	callGasTemp uint64

	// jumpDests is the aggregated result of JUMPDEST analysis made through
	// the life cycle of QRVM.
	jumpDests map[common.Hash512]bitvec

	hasher       crypto.KeccakState // Keccak256 hasher instance shared across opcodes
	hasherBuf    common.Hash        // Keccak256 hasher result array shared across opcodes
	hasher512    crypto.KeccakState // Keccak512 hasher for full-width storage slot derivation
	hasherBuf512 common.Hash512

	readOnly   bool   // Whether to throw on stateful modifications
	returnData []byte // Last CALL's return data for subsequent reuse

	// forceTableLoop is a test-only switch. The differential test sets it so
	// that Run uses the table loop (execTraced) for the whole call tree, which
	// lets the test compare it against the generated dispatch.
	forceTableLoop bool
}

// NewQRVM constructs a QRVM instance with the supplied block context, state
// database and several configs. It meant to be used throughout the entire
// state transition of a block, with the transaction context switched as
// needed by calling qrvm.SetTxContext.
func NewQRVM(blockCtx BlockContext, statedb StateDB, chainConfig *params.ChainConfig, config Config) *QRVM {
	qrvm := &QRVM{
		Context:     blockCtx,
		StateDB:     statedb,
		Config:      config,
		chainConfig: chainConfig,
		jumpDests:   make(map[common.Hash512]bitvec),
	}

	qrvm.table = &zondInstructionSet
	var extraQips []int
	if len(qrvm.Config.ExtraQips) > 0 {
		// Deep-copy jumptable to prevent modification of opcodes in other tables
		qrvm.table = copyJumpTable(qrvm.table)
	}
	for _, qip := range qrvm.Config.ExtraQips {
		if err := EnableQIP(qip, qrvm.table); err != nil {
			// Disable it, so caller can check if it's activated or not
			log.Error("QIP activation failed", "qip", qip, "error", err)
		} else {
			extraQips = append(extraQips, qip)
		}
	}
	qrvm.Config.ExtraQips = extraQips
	return qrvm
}

// SetTxContext resets the QRVM with a new transaction context.
// This is not threadsafe and should only be done very cautiously.
func (qrvm *QRVM) SetTxContext(txCtx TxContext) {
	qrvm.TxContext = txCtx
}

// Cancel cancels any running QRVM operation. This may be called concurrently and
// it's safe to be called multiple times.
func (qrvm *QRVM) Cancel() {
	qrvm.abort.Store(true)
}

// Cancelled returns true if Cancel has been called
func (qrvm *QRVM) Cancelled() bool {
	return qrvm.abort.Load()
}

// SetBlockContext updates the block context of the QRVM.
func (qrvm *QRVM) SetBlockContext(blockCtx BlockContext) {
	qrvm.Context = blockCtx
}

// Call executes the contract associated with the addr with the given input as
// parameters. It also handles any necessary value transfer required and takes
// the necessary steps to create accounts and reverses the state in case of an
// execution error or failed value transfer.
func (qrvm *QRVM) Call(caller common.Address, addr common.Address, input []byte, gas uint64, value *uint256.Int) (ret []byte, leftOverGas uint64, err error) {
	// Capture the tracer start/end events in debug mode
	if qrvm.Config.Tracer != nil {
		qrvm.captureBegin(qrvm.depth, CALL, caller, addr, input, gas, value.ToBig())
		defer func(startGas uint64) {
			qrvm.captureEnd(qrvm.depth, startGas, leftOverGas, ret, err)
		}(gas)
	}
	// Fail if we're trying to execute above the call depth limit
	if qrvm.depth > int(params.CallCreateDepth) {
		return nil, gas, ErrDepth
	}
	// Fail if we're trying to transfer more than the available balance
	if value.Sign() != 0 && !qrvm.Context.CanTransfer(qrvm.StateDB, caller, value) {
		return nil, gas, ErrInsufficientBalance
	}
	snapshot := qrvm.StateDB.Snapshot()
	p, isPrecompile := qrvm.precompile(addr)

	if !qrvm.StateDB.Exist(addr) {
		if !isPrecompile && value.Sign() == 0 {
			// Calling a non-existing account, don't do anything.
			return nil, gas, nil
		}
		qrvm.StateDB.CreateAccount(addr)
	}
	qrvm.Context.Transfer(qrvm.StateDB, caller, addr, value)

	if isPrecompile {
		ret, gas, err = RunPrecompiledContract(p, input, gas, qrvm.Config.Tracer)
	} else {
		// Initialise a new contract and set the code that is to be used by the QRVM.
		code := qrvm.StateDB.GetCode(addr)
		if len(code) == 0 {
			ret, err = nil, nil // gas is unchanged
		} else {
			// The contract is a scoped environment for this execution context only.
			contract := NewContract(caller, addr, value, gas, qrvm.jumpDests)
			contract.SetCallCode(qrvm.StateDB.GetCodeHash(addr), code)
			ret, err = qrvm.Run(contract, input, false)
			gas = contract.Gas
		}
	}
	// When an error was returned by the QRVM or when setting the creation code
	// above we revert to the snapshot and consume any gas remaining. This also
	// counts for code storage gas errors.
	if err != nil {
		qrvm.StateDB.RevertToSnapshot(snapshot)
		if err != ErrExecutionReverted {
			if qrvm.Config.Tracer != nil && qrvm.Config.Tracer.OnGasChange != nil {
				qrvm.Config.Tracer.OnGasChange(gas, 0, tracing.GasChangeCallFailedExecution)
			}

			gas = 0
		}
		// TODO: consider clearing up unused snapshots:
		//} else {
		//	qrvm.StateDB.DiscardSnapshot(snapshot)
	}
	return ret, gas, err
}

// DelegateCall executes the contract associated with the addr with the given input
// as parameters. It reverses the state in case of an execution error.
//
// DelegateCall differs from CallCode in the sense that it executes the given address'
// code with the caller as context and the caller is set to the caller of the caller.
func (qrvm *QRVM) DelegateCall(originCaller common.Address, caller common.Address, addr common.Address, input []byte, gas uint64, value *uint256.Int) (ret []byte, leftOverGas uint64, err error) {
	// Invoke tracer hooks that signal entering/exiting a call frame
	if qrvm.Config.Tracer != nil {
		// DELEGATECALL inherits value from parent call
		qrvm.captureBegin(qrvm.depth, DELEGATECALL, caller, addr, input, gas, value.ToBig())
		defer func(startGas uint64) {
			qrvm.captureEnd(qrvm.depth, startGas, leftOverGas, ret, err)
		}(gas)
	}
	// Fail if we're trying to execute above the call depth limit
	if qrvm.depth > int(params.CallCreateDepth) {
		return nil, gas, ErrDepth
	}
	var snapshot = qrvm.StateDB.Snapshot()

	// It is allowed to call precompiles, even via delegatecall
	if p, isPrecompile := qrvm.precompile(addr); isPrecompile {
		ret, gas, err = RunPrecompiledContract(p, input, gas, qrvm.Config.Tracer)
	} else {
		// Initialise a new contract and make initialise the delegate values
		//
		// Note: The value refers to the original value from the parent call.
		contract := NewContract(originCaller, caller, value, gas, qrvm.jumpDests)
		contract.SetCallCode(qrvm.StateDB.GetCodeHash(addr), qrvm.StateDB.GetCode(addr))
		ret, err = qrvm.Run(contract, input, false)
		gas = contract.Gas
	}
	if err != nil {
		qrvm.StateDB.RevertToSnapshot(snapshot)
		if err != ErrExecutionReverted {
			if qrvm.Config.Tracer != nil && qrvm.Config.Tracer.OnGasChange != nil {
				qrvm.Config.Tracer.OnGasChange(gas, 0, tracing.GasChangeCallFailedExecution)
			}
			gas = 0
		}
	}
	return ret, gas, err
}

// StaticCall executes the contract associated with the addr with the given input
// as parameters while disallowing any modifications to the state during the call.
// Opcodes that attempt to perform such modifications will result in exceptions
// instead of performing the modifications.
func (qrvm *QRVM) StaticCall(caller common.Address, addr common.Address, input []byte, gas uint64) (ret []byte, leftOverGas uint64, err error) {
	// Invoke tracer hooks that signal entering/exiting a call frame
	if qrvm.Config.Tracer != nil {
		qrvm.captureBegin(qrvm.depth, STATICCALL, caller, addr, input, gas, nil)
		defer func(startGas uint64) {
			qrvm.captureEnd(qrvm.depth, startGas, leftOverGas, ret, err)
		}(gas)
	}
	// Fail if we're trying to execute above the call depth limit
	if qrvm.depth > int(params.CallCreateDepth) {
		return nil, gas, ErrDepth
	}
	// We take a snapshot here because even a staticcall touches the callee (see
	// below), and a failed call must revert that touch with the rest of its state.
	var snapshot = qrvm.StateDB.Snapshot()

	// We do an AddBalance of zero here, just in order to trigger a touch.
	qrvm.StateDB.AddBalance(addr, new(uint256.Int), tracing.BalanceChangeTouchAccount)

	if p, isPrecompile := qrvm.precompile(addr); isPrecompile {
		ret, gas, err = RunPrecompiledContract(p, input, gas, qrvm.Config.Tracer)
	} else {
		// Initialise a new contract and set the code that is to be used by the QRVM.
		// The contract is a scoped environment for this execution context only.
		contract := NewContract(caller, addr, new(uint256.Int), gas, qrvm.jumpDests)
		contract.SetCallCode(qrvm.StateDB.GetCodeHash(addr), qrvm.StateDB.GetCode(addr))

		// When an error was returned by the QRVM or when setting the creation code
		// above we revert to the snapshot and consume any gas remaining. This also
		// counts for code storage gas errors.
		ret, err = qrvm.Run(contract, input, true)
		gas = contract.Gas
	}
	if err != nil {
		qrvm.StateDB.RevertToSnapshot(snapshot)
		if err != ErrExecutionReverted {
			if qrvm.Config.Tracer != nil && qrvm.Config.Tracer.OnGasChange != nil {
				qrvm.Config.Tracer.OnGasChange(gas, 0, tracing.GasChangeCallFailedExecution)
			}

			gas = 0
		}
	}
	return ret, gas, err
}

// create creates a new contract using code as deployment code.
func (qrvm *QRVM) create(caller common.Address, code []byte, gas uint64, value *uint256.Int, address common.Address, typ OpCode) (ret []byte, createAddress common.Address, leftOverGas uint64, err error) {
	if qrvm.Config.Tracer != nil {
		qrvm.captureBegin(qrvm.depth, typ, caller, address, code, gas, value.ToBig())
		defer func(startGas uint64) {
			qrvm.captureEnd(qrvm.depth, startGas, leftOverGas, ret, err)
		}(gas)
	}
	// Depth check execution. Fail if we're trying to execute above the
	// limit.
	if qrvm.depth > int(params.CallCreateDepth) {
		return nil, common.Address{}, gas, ErrDepth
	}
	if !qrvm.Context.CanTransfer(qrvm.StateDB, caller, value) {
		return nil, common.Address{}, gas, ErrInsufficientBalance
	}
	nonce := qrvm.StateDB.GetNonce(caller)
	if nonce+1 < nonce {
		return nil, common.Address{}, gas, ErrNonceUintOverflow
	}
	qrvm.StateDB.SetNonce(caller, nonce+1)
	// We add this to the access list _before_ taking a snapshot. Even if the creation fails,
	// the access-list change should not be rolled back
	qrvm.StateDB.AddAddressToAccessList(address)
	// Ensure there's no existing contract already at the designated address
	contractHash := qrvm.StateDB.GetCodeHash(address)
	if qrvm.StateDB.GetNonce(address) != 0 || (contractHash != (common.Hash512{}) && contractHash != types.EmptyCodeHash) {
		if qrvm.Config.Tracer != nil && qrvm.Config.Tracer.OnGasChange != nil {
			qrvm.Config.Tracer.OnGasChange(gas, 0, tracing.GasChangeCallFailedExecution)
		}

		return nil, common.Address{}, 0, ErrContractAddressCollision
	}
	// Create a new account on the state
	snapshot := qrvm.StateDB.Snapshot()
	qrvm.StateDB.CreateAccount(address)
	qrvm.StateDB.SetNonce(address, 1)
	qrvm.Context.Transfer(qrvm.StateDB, caller, address, value)

	// Initialise a new contract and set the code that is to be used by the QRVM.
	// The contract is a scoped environment for this execution context only.
	contract := NewContract(caller, address, value, gas, qrvm.jumpDests)

	// Explicitly set the code to a null hash to prevent caching of jump analysis
	// for the initialization code.
	contract.SetCallCode(common.Hash512{}, code)

	ret, err = qrvm.Run(contract, nil, false)

	// Check whether the max code size has been exceeded, assign err if the case.
	if err == nil && len(ret) > params.MaxCodeSize {
		err = ErrMaxCodeSizeExceeded
	}

	// Reject code starting with 0xEF (EIP-3541).
	if err == nil && len(ret) >= 1 && ret[0] == 0xEF {
		err = ErrInvalidCode
	}

	// if the contract creation ran successfully and no errors were returned
	// calculate the gas required to store the code. If the code could not
	// be stored due to not enough gas set an error and let it be handled
	// by the error checking condition below.
	if err == nil {
		createDataGas := uint64(len(ret)) * params.CreateDataGas
		if contract.UseGas(createDataGas, qrvm.Config.Tracer, tracing.GasChangeCallCodeStorage) {
			qrvm.StateDB.SetCode(address, ret)
		} else {
			err = ErrCodeStoreOutOfGas
		}
	}

	// When an error was returned by the QRVM or when setting the creation code
	// above we revert to the snapshot and consume any gas remaining.
	if err != nil {
		qrvm.StateDB.RevertToSnapshot(snapshot)
		if err != ErrExecutionReverted {
			contract.UseGas(contract.Gas, qrvm.Config.Tracer, tracing.GasChangeCallFailedExecution)
		}
	}

	return ret, address, contract.Gas, err
}

// Create creates a new contract using code as deployment code.
func (qrvm *QRVM) Create(caller common.Address, code []byte, gas uint64, value *uint256.Int) (ret []byte, contractAddr common.Address, leftOverGas uint64, err error) {
	contractAddr = crypto.CreateAddress(caller, qrvm.StateDB.GetNonce(caller))
	return qrvm.create(caller, code, gas, value, contractAddr, CREATE)
}

// Create2 creates a new contract using code as deployment code.
//
// CreateAddress2 derives the address from the caller, salt and Keccak-512
// digest of the init code using the QRL address domain.
func (qrvm *QRVM) Create2(caller common.Address, code []byte, gas uint64, endowment *uint256.Int, salt *uint512.Int) (ret []byte, contractAddr common.Address, leftOverGas uint64, err error) {
	contractAddr = crypto.CreateAddress2(caller, salt.Bytes64(), crypto.Keccak512Hash(code))
	return qrvm.create(caller, code, gas, endowment, contractAddr, CREATE2)
}

// ChainConfig returns the environment's chain configuration
func (qrvm *QRVM) ChainConfig() *params.ChainConfig { return qrvm.chainConfig }

func (qrvm *QRVM) captureBegin(depth int, typ OpCode, from common.Address, to common.Address, input []byte, startGas uint64, value *big.Int) {
	tracer := qrvm.Config.Tracer
	if tracer.OnEnter != nil {
		tracer.OnEnter(depth, byte(typ), from, to, input, startGas, value)
	}
	if tracer.OnGasChange != nil {
		tracer.OnGasChange(0, startGas, tracing.GasChangeCallInitialBalance)
	}
}

func (qrvm *QRVM) captureEnd(depth int, startGas uint64, leftOverGas uint64, ret []byte, err error) {
	tracer := qrvm.Config.Tracer
	if leftOverGas != 0 && tracer.OnGasChange != nil {
		tracer.OnGasChange(leftOverGas, 0, tracing.GasChangeCallLeftOverReturned)
	}
	var reverted bool
	if err != nil {
		reverted = true
	}
	if tracer.OnExit != nil {
		tracer.OnExit(depth, ret, startGas-leftOverGas, VMErrorFromErr(err), reverted)
	}
}

// GetVMContext provides context about the block being executed as well as state
// to the tracers.
func (qrvm *QRVM) GetVMContext() *tracing.VMContext {
	return &tracing.VMContext{
		Coinbase:    qrvm.Context.Coinbase,
		BlockNumber: qrvm.Context.BlockNumber,
		Time:        qrvm.Context.Time,
		Random:      qrvm.Context.Random,
		BaseFee:     qrvm.Context.BaseFee,
		StateDB:     qrvm.StateDB,
	}
}
