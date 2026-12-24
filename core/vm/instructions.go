// Copyright 2015 The go-ethereum Authors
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
	"math"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/uint512"
	"github.com/theQRL/go-qrl/core/tracing"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/crypto"
	"github.com/theQRL/go-qrl/params"
)

func opAdd(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	y.Add(&x, y)
	return nil, nil
}

func opSub(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	y.Sub(&x, y)
	return nil, nil
}

func opMul(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	y.Mul(&x, y)
	return nil, nil
}

func opDiv(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	y.Div(&x, y)
	return nil, nil
}

func opSdiv(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	y.SDiv(&x, y)
	return nil, nil
}

func opMod(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	y.Mod(&x, y)
	return nil, nil
}

func opSmod(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	y.SMod(&x, y)
	return nil, nil
}

func opExp(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	base, exponent := scope.Stack.pop(), scope.Stack.peek()
	exponent.Exp(&base, exponent)
	return nil, nil
}

func opSignExtend(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	back, num := scope.Stack.pop(), scope.Stack.peek()
	num.ExtendSign(num, &back)
	return nil, nil
}

func opNot(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x := scope.Stack.peek()
	x.Not(x)
	return nil, nil
}

func opLt(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	if x.Lt(y) {
		y.SetOne()
	} else {
		y.Clear()
	}
	return nil, nil
}

func opGt(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	if x.Gt(y) {
		y.SetOne()
	} else {
		y.Clear()
	}
	return nil, nil
}

func opSlt(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	if x.Slt(y) {
		y.SetOne()
	} else {
		y.Clear()
	}
	return nil, nil
}

func opSgt(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	if x.Sgt(y) {
		y.SetOne()
	} else {
		y.Clear()
	}
	return nil, nil
}

func opEq(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	if x.Eq(y) {
		y.SetOne()
	} else {
		y.Clear()
	}
	return nil, nil
}

func opIszero(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x := scope.Stack.peek()
	if x.IsZero() {
		x.SetOne()
	} else {
		x.Clear()
	}
	return nil, nil
}

func opAnd(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	y.And(&x, y)
	return nil, nil
}

func opOr(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	y.Or(&x, y)
	return nil, nil
}

func opXor(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y := scope.Stack.pop(), scope.Stack.peek()
	y.Xor(&x, y)
	return nil, nil
}

func opByte(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	th, val := scope.Stack.pop(), scope.Stack.peek()
	val.Byte(&th)
	return nil, nil
}

func opAddmod(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y, z := scope.Stack.pop(), scope.Stack.pop(), scope.Stack.peek()
	if z.IsZero() {
		z.Clear()
	} else {
		z.AddMod(&x, &y, z)
	}
	return nil, nil
}

func opMulmod(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x, y, z := scope.Stack.pop(), scope.Stack.pop(), scope.Stack.peek()
	z.MulMod(&x, &y, z)
	return nil, nil
}

// opSHL implements Shift Left
// The SHL instruction (shift left) pops 2 values from the stack, first arg1 and then arg2,
// and pushes on the stack arg2 shifted to the left by arg1 number of bits.
func opSHL(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	// Note, second operand is left in the stack; accumulate result into it, and no need to push it afterwards
	shift, value := scope.Stack.pop(), scope.Stack.peek()
	if shift.LtUint64(WordBits) {
		value.Lsh(value, uint(shift.Uint64()))
	} else {
		value.Clear()
	}
	return nil, nil
}

// opSHR implements Logical Shift Right
// The SHR instruction (logical shift right) pops 2 values from the stack, first arg1 and then arg2,
// and pushes on the stack arg2 shifted to the right by arg1 number of bits with zero fill.
func opSHR(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	// Note, second operand is left in the stack; accumulate result into it, and no need to push it afterwards
	shift, value := scope.Stack.pop(), scope.Stack.peek()
	if shift.LtUint64(WordBits) {
		value.Rsh(value, uint(shift.Uint64()))
	} else {
		value.Clear()
	}
	return nil, nil
}

// opSAR implements Arithmetic Shift Right
// The SAR instruction (arithmetic shift right) pops 2 values from the stack, first arg1 and then arg2,
// and pushes on the stack arg2 shifted to the right by arg1 number of bits with sign extension.
func opSAR(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	shift, value := scope.Stack.pop(), scope.Stack.peek()
	if shift.GtUint64(WordBits) {
		if value.Sign() >= 0 {
			value.Clear()
		} else {
			// Max negative shift: all bits set
			value.SetAllOne()
		}
		return nil, nil
	}
	n := uint(shift.Uint64())
	value.SRsh(value, n)
	return nil, nil
}

// opCLZ implements the CLZ opcode (https://eips.ethereum.org/EIPS/eip-7939).
// It counts the leading zero bits of the 512-bit VM word, so zero yields 512.
func opCLZ(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x := scope.Stack.peek()
	x.SetUint64(uint64(WordBits - x.BitLen()))
	return nil, nil
}

func opKeccak256(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	offset, size := scope.Stack.pop(), scope.Stack.peek()
	data := scope.Memory.GetPtr(int64(offset.Uint64()), int64(size.Uint64()))

	if qrvm.hasher == nil {
		qrvm.hasher = crypto.NewKeccakState()
	} else {
		qrvm.hasher.Reset()
	}
	qrvm.hasher.Write(data)
	qrvm.hasher.Read(qrvm.hasherBuf[:])

	if qrvm.Config.EnablePreimageRecording {
		qrvm.StateDB.AddPreimage(common.BytesToHash512(qrvm.hasherBuf[:]), data)
	}
	size.SetBytes(qrvm.hasherBuf[:])
	return nil, nil
}

// opKeccak512 derives full-width hashes for mapping slots and other VM data.
func opKeccak512(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	offset, size := scope.Stack.pop(), scope.Stack.peek()
	data := scope.Memory.GetPtr(int64(offset.Uint64()), int64(size.Uint64()))
	if qrvm.hasher512 == nil {
		qrvm.hasher512 = crypto.NewKeccak512State()
	}
	qrvm.hasherBuf512 = crypto.HashData512(qrvm.hasher512, data)
	if qrvm.Config.EnablePreimageRecording {
		qrvm.StateDB.AddPreimage(qrvm.hasherBuf512, data)
	}
	size.SetBytes(qrvm.hasherBuf512[:])
	return nil, nil
}

func opAddress(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(new(uint512.Int).SetBytes(scope.Contract.Address().Bytes()))
	return nil, nil
}

func opBalance(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	slot := scope.Stack.peek()
	address := stackToAddress(slot)
	slot.Set(uint256ToStack(qrvm.StateDB.GetBalance(address)))
	return nil, nil
}

func opOrigin(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(new(uint512.Int).SetBytes(qrvm.Origin.Bytes()))
	return nil, nil
}

func opCaller(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(new(uint512.Int).SetBytes(scope.Contract.Caller().Bytes()))
	return nil, nil
}

func opCallValue(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(uint256ToStack(scope.Contract.value))
	return nil, nil
}

func opCallDataLoad(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	x := scope.Stack.peek()
	if offset, overflow := x.Uint64WithOverflow(); !overflow {
		data := getData(scope.Contract.Input, offset, WordBytes)
		x.SetBytes(data)
	} else {
		x.Clear()
	}
	return nil, nil
}

func opCallDataSize(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(new(uint512.Int).SetUint64(uint64(len(scope.Contract.Input))))
	return nil, nil
}

func opCallDataCopy(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		memOffset  = scope.Stack.pop()
		dataOffset = scope.Stack.pop()
		length     = scope.Stack.pop()
	)
	dataOffset64, overflow := dataOffset.Uint64WithOverflow()
	if overflow {
		dataOffset64 = math.MaxUint64
	}
	// These values are checked for overflow during gas cost calculation
	memOffset64 := memOffset.Uint64()
	length64 := length.Uint64()
	scope.Memory.Set(memOffset64, length64, getData(scope.Contract.Input, dataOffset64, length64))

	return nil, nil
}

func opReturnDataSize(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(new(uint512.Int).SetUint64(uint64(len(qrvm.returnData))))
	return nil, nil
}

func opReturnDataCopy(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		memOffset  = scope.Stack.pop()
		dataOffset = scope.Stack.pop()
		length     = scope.Stack.pop()
	)

	offset64, overflow := dataOffset.Uint64WithOverflow()
	if overflow {
		return nil, ErrReturnDataOutOfBounds
	}
	// we can reuse dataOffset now (aliasing it for clarity)
	var end = dataOffset
	end.Add(&dataOffset, &length)
	end64, overflow := end.Uint64WithOverflow()
	if overflow || uint64(len(qrvm.returnData)) < end64 {
		return nil, ErrReturnDataOutOfBounds
	}
	scope.Memory.Set(memOffset.Uint64(), length.Uint64(), qrvm.returnData[offset64:end64])
	return nil, nil
}

func opExtCodeSize(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	slot := scope.Stack.peek()
	slot.SetUint64(uint64(qrvm.StateDB.GetCodeSize(stackToAddress(slot))))
	return nil, nil
}

func opCodeSize(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	l := new(uint512.Int)
	l.SetUint64(uint64(len(scope.Contract.Code)))
	scope.Stack.push(l)
	return nil, nil
}

func opCodeCopy(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		memOffset  = scope.Stack.pop()
		codeOffset = scope.Stack.pop()
		length     = scope.Stack.pop()
	)
	uint64CodeOffset, overflow := codeOffset.Uint64WithOverflow()
	if overflow {
		uint64CodeOffset = math.MaxUint64
	}
	codeCopy := getData(scope.Contract.Code, uint64CodeOffset, length.Uint64())
	scope.Memory.Set(memOffset.Uint64(), length.Uint64(), codeCopy)

	return nil, nil
}

func opExtCodeCopy(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		stack      = scope.Stack
		a          = stack.pop()
		memOffset  = stack.pop()
		codeOffset = stack.pop()
		length     = stack.pop()
	)
	uint64CodeOffset, overflow := codeOffset.Uint64WithOverflow()
	if overflow {
		uint64CodeOffset = math.MaxUint64
	}
	addr := stackToAddress(&a)
	codeCopy := getData(qrvm.StateDB.GetCode(addr), uint64CodeOffset, length.Uint64())
	scope.Memory.Set(memOffset.Uint64(), length.Uint64(), codeCopy)

	return nil, nil
}

// opExtCodeHash returns the code hash of a specified account.
// There are several cases when the function is called, while we can relay everything
// to `state.GetCodeHash` function to ensure the correctness.
//
//  1. Caller tries to get the code hash of a normal contract account, state
//     should return the relative code hash and set it as the result.
//
//  2. Caller tries to get the code hash of a non-existent account, state should
//     return common.Hash{} and zero will be set as the result.
//
//  3. Caller tries to get the code hash for an account without contract code, state
//     should return emptyCodeHash(0xc5d246...) as the result.
//
//  4. Caller tries to get the code hash of a precompiled account, the result should be
//     zero or emptyCodeHash.
//
// It is worth noting that in order to avoid unnecessary create and clean, all precompile
// accounts on mainnet have been transferred 1 planck, so the return here should be
// emptyCodeHash. If the precompile account is not transferred any amount on a private or
// customized chain, the return value will be zero.
//
//  5. Caller tries to get the code hash for an account which is marked as self-destructed
//     in the current transaction, the code hash of this account should be returned.
//
//  6. Caller tries to get the code hash for an account which is marked as deleted, this
//     account should be regarded as a non-existent account and zero should be returned.
func opExtCodeHash(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	slot := scope.Stack.peek()
	address := stackToAddress(slot)
	if qrvm.StateDB.Empty(address) {
		slot.Clear()
	} else {
		slot.SetBytes(qrvm.StateDB.GetCodeHash(address).Bytes())
	}
	return nil, nil
}

func opGasprice(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	v, _ := uint512.FromBig(qrvm.GasPrice)
	scope.Stack.push(v)
	return nil, nil
}

func opBlockhash(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	num := scope.Stack.peek()
	num64, overflow := num.Uint64WithOverflow()
	if overflow {
		num.Clear()
		return nil, nil
	}
	var upper, lower uint64
	upper = qrvm.Context.BlockNumber.Uint64()
	if upper < 257 {
		lower = 0
	} else {
		lower = upper - 256
	}
	if num64 >= lower && num64 < upper {
		num.SetBytes(qrvm.Context.GetHash(num64).Bytes())
	} else {
		num.Clear()
	}
	return nil, nil
}

func opCoinbase(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(new(uint512.Int).SetBytes(qrvm.Context.Coinbase.Bytes()))
	return nil, nil
}

func opTimestamp(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(new(uint512.Int).SetUint64(qrvm.Context.Time))
	return nil, nil
}

func opNumber(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	v, _ := uint512.FromBig(qrvm.Context.BlockNumber)
	scope.Stack.push(v)
	return nil, nil
}

func opRandom(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	v := new(uint512.Int).SetBytes(qrvm.Context.Random.Bytes())
	scope.Stack.push(v)
	return nil, nil
}

func opGasLimit(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(new(uint512.Int).SetUint64(qrvm.Context.GasLimit))
	return nil, nil
}

func opPop(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.pop()
	return nil, nil
}

func opMload(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	v := scope.Stack.peek()
	offset := int64(v.Uint64())
	v.SetBytes(scope.Memory.GetPtr(offset, WordBytes))
	return nil, nil
}

func opMstore(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	// pop value of the stack
	mStart, val := scope.Stack.pop(), scope.Stack.pop()
	scope.Memory.Set64(mStart.Uint64(), &val)
	return nil, nil
}

func opMstore8(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	off, val := scope.Stack.pop(), scope.Stack.pop()
	scope.Memory.store[off.Uint64()] = byte(val.Uint64())
	return nil, nil
}

// opMcopy implements the MCOPY opcode (https://eips.ethereum.org/EIPS/eip-5656)
func opMcopy(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		dst    = scope.Stack.pop()
		src    = scope.Stack.pop()
		length = scope.Stack.pop()
	)
	// These values are checked for overflow during memory expansion calculation
	// (the memorySize function on the opcode).
	scope.Memory.Copy(dst.Uint64(), src.Uint64(), length.Uint64())
	return nil, nil
}

func opSload(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	loc := scope.Stack.peek()
	hash := common.StorageKey(loc.Bytes64())
	val := qrvm.StateDB.GetState(scope.Contract.Address(), hash)
	loc.SetBytes(val.Bytes())
	return nil, nil
}

func opSstore(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	loc := scope.Stack.pop()
	val := scope.Stack.pop()
	qrvm.StateDB.SetState(scope.Contract.Address(), loc.Bytes64(), common.StorageValue64(val.Bytes64()))
	return nil, nil
}

// opTload implements TLOAD opcode
func opTload(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	loc := scope.Stack.peek()
	hash := common.StorageKey(loc.Bytes64())
	val := qrvm.StateDB.GetTransientState(scope.Contract.Address(), hash)
	loc.SetBytes(val.Bytes())
	return nil, nil
}

// opTstore implements TSTORE opcode
func opTstore(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	if qrvm.readOnly {
		return nil, ErrWriteProtection
	}
	loc := scope.Stack.pop()
	val := scope.Stack.pop()
	qrvm.StateDB.SetTransientState(scope.Contract.Address(), loc.Bytes64(), common.StorageValue64(val.Bytes64()))
	return nil, nil
}

func opJump(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	if qrvm.abort.Load() {
		return nil, errStopToken
	}
	pos := scope.Stack.pop()
	if !scope.Contract.validJumpdest(&pos) {
		return nil, ErrInvalidJump
	}
	*pc = pos.Uint64() - 1 // pc will be increased by the interpreter loop
	return nil, nil
}

func opJumpi(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	if qrvm.abort.Load() {
		return nil, errStopToken
	}
	pos, cond := scope.Stack.pop(), scope.Stack.pop()
	if !cond.IsZero() {
		if !scope.Contract.validJumpdest(&pos) {
			return nil, ErrInvalidJump
		}
		*pc = pos.Uint64() - 1 // pc will be increased by the interpreter loop
	}
	return nil, nil
}

func opJumpdest(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	return nil, nil
}

func opPc(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(new(uint512.Int).SetUint64(*pc))
	return nil, nil
}

func opMsize(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(new(uint512.Int).SetUint64(uint64(scope.Memory.Len())))
	return nil, nil
}

func opGas(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.push(new(uint512.Int).SetUint64(scope.Contract.Gas))
	return nil, nil
}

func opSwap1(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap1()
	return nil, nil
}

func opSwap2(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap2()
	return nil, nil
}

func opSwap3(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap3()
	return nil, nil
}

func opSwap4(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap4()
	return nil, nil
}

func opSwap5(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap5()
	return nil, nil
}

func opSwap6(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap6()
	return nil, nil
}

func opSwap7(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap7()
	return nil, nil
}

func opSwap8(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap8()
	return nil, nil
}

func opSwap9(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap9()
	return nil, nil
}

func opSwap10(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap10()
	return nil, nil
}

func opSwap11(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap11()
	return nil, nil
}

func opSwap12(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap12()
	return nil, nil
}

func opSwap13(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap13()
	return nil, nil
}

func opSwap14(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap14()
	return nil, nil
}

func opSwap15(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap15()
	return nil, nil
}

func opSwap16(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.swap16()
	return nil, nil
}

func opCreate(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	if qrvm.readOnly {
		return nil, ErrWriteProtection
	}
	var (
		value        = scope.Stack.pop()
		offset, size = scope.Stack.pop(), scope.Stack.pop()
		input        = scope.Memory.GetCopy(int64(offset.Uint64()), int64(size.Uint64()))
		gas          = scope.Contract.Gas
	)
	gas -= gas / 64
	// reuse size int for stackvalue
	stackvalue := size

	scope.Contract.UseGas(gas, qrvm.Config.Tracer, tracing.GasChangeCallContractCreation)

	var (
		res       []byte
		addr      common.Address
		returnGas = gas
		suberr    = ErrInsufficientBalance
	)
	// A value wider than 256 bits exceeds any balance.
	if v, ok := stackToUint256(&value); ok {
		res, addr, returnGas, suberr = qrvm.Create(scope.Contract.Address(), input, gas, v)
	}
	// Push item on the stack based on the returned error.
	if suberr != nil {
		stackvalue.Clear()
	} else {
		stackvalue.SetBytes(addr.Bytes())
	}
	scope.Stack.push(&stackvalue)

	scope.Contract.RefundGas(returnGas, qrvm.Config.Tracer, tracing.GasChangeCallLeftOverRefunded)

	if suberr == ErrExecutionReverted {
		qrvm.returnData = res // set REVERT data to return data buffer
		return res, nil
	}
	qrvm.returnData = nil // clear dirty return data buffer
	return nil, nil
}

func opCreate2(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	if qrvm.readOnly {
		return nil, ErrWriteProtection
	}
	var (
		endowment    = scope.Stack.pop()
		offset, size = scope.Stack.pop(), scope.Stack.pop()
		salt         = scope.Stack.pop()
		input        = scope.Memory.GetCopy(int64(offset.Uint64()), int64(size.Uint64()))
		gas          = scope.Contract.Gas
	)
	// Apply EIP150
	gas -= gas / 64
	scope.Contract.UseGas(gas, qrvm.Config.Tracer, tracing.GasChangeCallContractCreation2)
	// reuse size int for stackvalue
	stackvalue := size

	var (
		res       []byte
		addr      common.Address
		returnGas = gas
		suberr    = ErrInsufficientBalance
	)
	// A value wider than 256 bits exceeds any balance.
	if v, ok := stackToUint256(&endowment); ok {
		res, addr, returnGas, suberr = qrvm.Create2(scope.Contract.Address(), input, gas,
			v, &salt)
	}
	// Push item on the stack based on the returned error.
	if suberr != nil {
		stackvalue.Clear()
	} else {
		stackvalue.SetBytes(addr.Bytes())
	}
	scope.Stack.push(&stackvalue)

	scope.Contract.RefundGas(returnGas, qrvm.Config.Tracer, tracing.GasChangeCallLeftOverRefunded)

	if suberr == ErrExecutionReverted {
		qrvm.returnData = res // set REVERT data to return data buffer
		return res, nil
	}
	qrvm.returnData = nil // clear dirty return data buffer
	return nil, nil
}

func opCall(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	stack := scope.Stack
	// Pop gas. The actual gas in qrvm.callGasTemp.
	// We can use this as a temporary value
	temp := stack.pop()
	gas := qrvm.callGasTemp
	// Pop other call parameters.
	addr, value, inOffset, inSize, retOffset, retSize := stack.pop(), stack.pop(), stack.pop(), stack.pop(), stack.pop(), stack.pop()
	toAddr := stackToAddress(&addr)
	// Get the arguments from the memory.
	args := scope.Memory.GetPtr(int64(inOffset.Uint64()), int64(inSize.Uint64()))

	if !value.IsZero() {
		gas += params.CallStipend
	}
	var (
		ret       []byte
		returnGas = gas
		err       = ErrInsufficientBalance
	)
	// A value wider than 256 bits exceeds any balance.
	if v, ok := stackToUint256(&value); ok {
		ret, returnGas, err = qrvm.Call(scope.Contract.Address(), toAddr, args, gas, v)
	}

	if err != nil {
		temp.Clear()
	} else {
		temp.SetOne()
	}
	stack.push(&temp)
	if err == nil || err == ErrExecutionReverted {
		scope.Memory.Set(retOffset.Uint64(), retSize.Uint64(), ret)
	}

	scope.Contract.RefundGas(returnGas, qrvm.Config.Tracer, tracing.GasChangeCallLeftOverRefunded)

	qrvm.returnData = ret
	return ret, nil
}

func opDelegateCall(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	stack := scope.Stack
	// Pop gas. The actual gas is in qrvm.callGasTemp.
	// We use it as a temporary value
	temp := stack.pop()
	gas := qrvm.callGasTemp
	// Pop other call parameters.
	addr, inOffset, inSize, retOffset, retSize := stack.pop(), stack.pop(), stack.pop(), stack.pop(), stack.pop()
	toAddr := stackToAddress(&addr)
	// Get arguments from the memory.
	args := scope.Memory.GetPtr(int64(inOffset.Uint64()), int64(inSize.Uint64()))

	ret, returnGas, err := qrvm.DelegateCall(scope.Contract.Caller(), scope.Contract.Address(), toAddr, args, gas, scope.Contract.value)
	if err != nil {
		temp.Clear()
	} else {
		temp.SetOne()
	}
	stack.push(&temp)
	if err == nil || err == ErrExecutionReverted {
		scope.Memory.Set(retOffset.Uint64(), retSize.Uint64(), ret)
	}

	scope.Contract.RefundGas(returnGas, qrvm.Config.Tracer, tracing.GasChangeCallLeftOverRefunded)

	qrvm.returnData = ret
	return ret, nil
}

func opStaticCall(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	// Pop gas. The actual gas is in qrvm.callGasTemp.
	stack := scope.Stack
	// We use it as a temporary value
	temp := stack.pop()
	gas := qrvm.callGasTemp
	// Pop other call parameters.
	addr, inOffset, inSize, retOffset, retSize := stack.pop(), stack.pop(), stack.pop(), stack.pop(), stack.pop()
	toAddr := stackToAddress(&addr)
	// Get arguments from the memory.
	args := scope.Memory.GetPtr(int64(inOffset.Uint64()), int64(inSize.Uint64()))

	ret, returnGas, err := qrvm.StaticCall(scope.Contract.Address(), toAddr, args, gas)
	if err != nil {
		temp.Clear()
	} else {
		temp.SetOne()
	}
	stack.push(&temp)
	if err == nil || err == ErrExecutionReverted {
		scope.Memory.Set(retOffset.Uint64(), retSize.Uint64(), ret)
	}

	scope.Contract.RefundGas(returnGas, qrvm.Config.Tracer, tracing.GasChangeCallLeftOverRefunded)

	qrvm.returnData = ret
	return ret, nil
}

func opReturn(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	offset, size := scope.Stack.pop(), scope.Stack.pop()
	ret := scope.Memory.GetPtr(int64(offset.Uint64()), int64(size.Uint64()))

	return ret, errStopToken
}

func opRevert(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	offset, size := scope.Stack.pop(), scope.Stack.pop()
	ret := scope.Memory.GetPtr(int64(offset.Uint64()), int64(size.Uint64()))

	qrvm.returnData = ret
	return ret, ErrExecutionReverted
}

func opUndefined(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	return nil, &ErrInvalidOpCode{opcode: OpCode(scope.Contract.Code[*pc])}
}

func opStop(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	return nil, errStopToken
}

// following functions are used by the instruction jump  table

// make log instruction function
func makeLog(size int) executionFunc {
	return func(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
		if qrvm.readOnly {
			return nil, ErrWriteProtection
		}
		topics := make([]common.LogTopic, size)
		stack := scope.Stack
		mStart, mSize := stack.pop(), stack.pop()
		for i := range size {
			addr := stack.pop()
			topics[i] = common.LogTopic(addr.Bytes64())
		}

		d := scope.Memory.GetCopy(int64(mStart.Uint64()), int64(mSize.Uint64()))
		qrvm.StateDB.AddLog(&types.Log{
			Address: scope.Contract.Address(),
			Topics:  topics,
			Data:    d,
			// This is a non-consensus field, but assigned here because
			// core/state doesn't know the current block number.
			BlockNumber: qrvm.Context.BlockNumber.Uint64(),
		})

		return nil, nil
	}
}

// opPush1 is a specialized version of pushN
func opPush1(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = uint64(len(scope.Contract.Code))
		integer = new(uint512.Int)
	)
	*pc += 1
	if *pc < codeLen {
		scope.Stack.push(integer.SetUint64(uint64(scope.Contract.Code[*pc])))
	} else {
		scope.Stack.push(integer.Clear())
	}
	return nil, nil
}

// opPush2 is a specialized version of pushN
func opPush2(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = uint64(len(scope.Contract.Code))
		integer = new(uint512.Int)
	)
	if *pc+2 < codeLen {
		scope.Stack.push(integer.SetBytes2(scope.Contract.Code[*pc+1 : *pc+3]))
	} else if *pc+1 < codeLen {
		scope.Stack.push(integer.SetUint64(uint64(scope.Contract.Code[*pc+1]) << 8))
	} else {
		scope.Stack.push(integer.Clear())
	}
	*pc += 2
	return nil, nil
}

func opPush3(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+3)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 3 - len(pushData)
	if missing := 3 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 3
	return nil, nil
}

func opPush4(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+4)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 4 - len(pushData)
	if missing := 4 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 4
	return nil, nil
}

func opPush5(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+5)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 5 - len(pushData)
	if missing := 5 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 5
	return nil, nil
}

func opPush6(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+6)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 6 - len(pushData)
	if missing := 6 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 6
	return nil, nil
}

func opPush7(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+7)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 7 - len(pushData)
	if missing := 7 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 7
	return nil, nil
}

func opPush8(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+8)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 8 - len(pushData)
	if missing := 8 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 8
	return nil, nil
}

func opPush9(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+9)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 9 - len(pushData)
	if missing := 9 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 9
	return nil, nil
}

func opPush10(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+10)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 10 - len(pushData)
	if missing := 10 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 10
	return nil, nil
}

func opPush11(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+11)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 11 - len(pushData)
	if missing := 11 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 11
	return nil, nil
}

func opPush12(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+12)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 12 - len(pushData)
	if missing := 12 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 12
	return nil, nil
}

func opPush13(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+13)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 13 - len(pushData)
	if missing := 13 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 13
	return nil, nil
}

func opPush14(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+14)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 14 - len(pushData)
	if missing := 14 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 14
	return nil, nil
}

func opPush15(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+15)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 15 - len(pushData)
	if missing := 15 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 15
	return nil, nil
}

func opPush16(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+16)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 16 - len(pushData)
	if missing := 16 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 16
	return nil, nil
}

func opPush17(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+17)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 17 - len(pushData)
	if missing := 17 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 17
	return nil, nil
}

func opPush18(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+18)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 18 - len(pushData)
	if missing := 18 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 18
	return nil, nil
}

func opPush19(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+19)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 19 - len(pushData)
	if missing := 19 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 19
	return nil, nil
}

func opPush20(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+20)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 20 - len(pushData)
	if missing := 20 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 20
	return nil, nil
}

func opPush21(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+21)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 21 - len(pushData)
	if missing := 21 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 21
	return nil, nil
}

func opPush22(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+22)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 22 - len(pushData)
	if missing := 22 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 22
	return nil, nil
}

func opPush23(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+23)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 23 - len(pushData)
	if missing := 23 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 23
	return nil, nil
}

func opPush24(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+24)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 24 - len(pushData)
	if missing := 24 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 24
	return nil, nil
}

func opPush25(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+25)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 25 - len(pushData)
	if missing := 25 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 25
	return nil, nil
}

func opPush26(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+26)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 26 - len(pushData)
	if missing := 26 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 26
	return nil, nil
}

func opPush27(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+27)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 27 - len(pushData)
	if missing := 27 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 27
	return nil, nil
}

func opPush28(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+28)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 28 - len(pushData)
	if missing := 28 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 28
	return nil, nil
}

func opPush29(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+29)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 29 - len(pushData)
	if missing := 29 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 29
	return nil, nil
}

func opPush30(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+30)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 30 - len(pushData)
	if missing := 30 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 30
	return nil, nil
}

func opPush31(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+31)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 31 - len(pushData)
	if missing := 31 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 31
	return nil, nil
}

func opPush32(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+32)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 32 - len(pushData)
	if missing := 32 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 32
	return nil, nil
}

func opPush33(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+33)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 33 - len(pushData)
	if missing := 33 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 33
	return nil, nil
}

func opPush34(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+34)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 34 - len(pushData)
	if missing := 34 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 34
	return nil, nil
}

func opPush35(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+35)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 35 - len(pushData)
	if missing := 35 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 35
	return nil, nil
}

func opPush36(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+36)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 36 - len(pushData)
	if missing := 36 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 36
	return nil, nil
}

func opPush37(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+37)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 37 - len(pushData)
	if missing := 37 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 37
	return nil, nil
}

func opPush38(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+38)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 38 - len(pushData)
	if missing := 38 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 38
	return nil, nil
}

func opPush39(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+39)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 39 - len(pushData)
	if missing := 39 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 39
	return nil, nil
}

func opPush40(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+40)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 40 - len(pushData)
	if missing := 40 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 40
	return nil, nil
}

func opPush41(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+41)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 41 - len(pushData)
	if missing := 41 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 41
	return nil, nil
}

func opPush42(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+42)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 42 - len(pushData)
	if missing := 42 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 42
	return nil, nil
}

func opPush43(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+43)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 43 - len(pushData)
	if missing := 43 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 43
	return nil, nil
}

func opPush44(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+44)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 44 - len(pushData)
	if missing := 44 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 44
	return nil, nil
}

func opPush45(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+45)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 45 - len(pushData)
	if missing := 45 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 45
	return nil, nil
}

func opPush46(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+46)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 46 - len(pushData)
	if missing := 46 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 46
	return nil, nil
}

func opPush47(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+47)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 47 - len(pushData)
	if missing := 47 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 47
	return nil, nil
}

func opPush48(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+48)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 48 - len(pushData)
	if missing := 48 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 48
	return nil, nil
}

func opPush49(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+49)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 49 - len(pushData)
	if missing := 49 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 49
	return nil, nil
}

func opPush50(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+50)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 50 - len(pushData)
	if missing := 50 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 50
	return nil, nil
}

func opPush51(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+51)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 51 - len(pushData)
	if missing := 51 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 51
	return nil, nil
}

func opPush52(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+52)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 52 - len(pushData)
	if missing := 52 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 52
	return nil, nil
}

func opPush53(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+53)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 53 - len(pushData)
	if missing := 53 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 53
	return nil, nil
}

func opPush54(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+54)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 54 - len(pushData)
	if missing := 54 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 54
	return nil, nil
}

func opPush55(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+55)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 55 - len(pushData)
	if missing := 55 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 55
	return nil, nil
}

func opPush56(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+56)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 56 - len(pushData)
	if missing := 56 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 56
	return nil, nil
}

func opPush57(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+57)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 57 - len(pushData)
	if missing := 57 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 57
	return nil, nil
}

func opPush58(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+58)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 58 - len(pushData)
	if missing := 58 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 58
	return nil, nil
}

func opPush59(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+59)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 59 - len(pushData)
	if missing := 59 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 59
	return nil, nil
}

func opPush60(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+60)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 60 - len(pushData)
	if missing := 60 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 60
	return nil, nil
}

func opPush61(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+61)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 61 - len(pushData)
	if missing := 61 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 61
	return nil, nil
}

func opPush62(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+62)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 62 - len(pushData)
	if missing := 62 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 62
	return nil, nil
}

func opPush63(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+63)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 63 - len(pushData)
	if missing := 63 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 63
	return nil, nil
}

func opPush64(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	var (
		codeLen = len(scope.Contract.Code)
		start   = min(codeLen, int(*pc+1))
		end     = min(codeLen, start+64)
	)
	integer := new(uint512.Int).SetBytes(scope.Contract.Code[start:end])

	// Missing bytes: 64 - len(pushData)
	if missing := 64 - (end - start); missing > 0 {
		integer.Lsh(integer, uint(8*missing))
	}
	scope.Stack.push(integer)
	*pc += 64
	return nil, nil
}

func opDup1(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(1)
	return nil, nil
}

func opDup2(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(2)
	return nil, nil
}

func opDup3(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(3)
	return nil, nil
}

func opDup4(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(4)
	return nil, nil
}

func opDup5(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(5)
	return nil, nil
}

func opDup6(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(6)
	return nil, nil
}

func opDup7(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(7)
	return nil, nil
}

func opDup8(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(8)
	return nil, nil
}

func opDup9(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(9)
	return nil, nil
}

func opDup10(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(10)
	return nil, nil
}

func opDup11(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(11)
	return nil, nil
}

func opDup12(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(12)
	return nil, nil
}

func opDup13(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(13)
	return nil, nil
}

func opDup14(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(14)
	return nil, nil
}

func opDup15(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(15)
	return nil, nil
}

func opDup16(pc *uint64, qrvm *QRVM, scope *ScopeContext) ([]byte, error) {
	scope.Stack.dup(16)
	return nil, nil
}
