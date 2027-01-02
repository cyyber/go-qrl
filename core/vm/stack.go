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
	"sync"

	"github.com/theQRL/go-qrl/common/uint512"
)

var stackPool = sync.Pool{
	New: func() any {
		return &Stack{data: make([]uint512.Int, 0, 16)}
	},
}

// Stack is an object for basic stack operations. Items popped to the stack are
// expected to be changed and modified. stack does not take care of adding newly
// initialised objects.
type Stack struct {
	data []uint512.Int
}

func newstack() *Stack {
	return stackPool.Get().(*Stack)
}

func returnStack(s *Stack) {
	s.data = s.data[:0]
	stackPool.Put(s)
}

// Data returns the underlying uint512.Int array.
func (st *Stack) Data() []uint512.Int {
	return st.data
}

func (st *Stack) push(d *uint512.Int) {
	// NOTE push limit (1024) is checked in baseCheck
	st.data = append(st.data, *d)
}

func (st *Stack) pop() (ret uint512.Int) {
	ret = st.data[len(st.data)-1]
	st.data = st.data[:len(st.data)-1]
	return
}

func (st *Stack) len() int {
	return len(st.data)
}

// drop removes the top element without reading it.
func (st *Stack) drop() {
	st.data = st.data[:len(st.data)-1]
}

// pop1 removes the top element and returns a pointer to it. The pointer
// stays valid only until the next push or sub call.
func (st *Stack) pop1() *uint512.Int {
	n := len(st.data)
	top := &st.data[n-1]
	st.data = st.data[:n-1]
	return top
}

// pop2 removes the top two elements and returns pointers to them. The
// pointers stay valid only until the next push or sub call.
func (st *Stack) pop2() (top, second *uint512.Int) {
	n := len(st.data)
	top, second = &st.data[n-1], &st.data[n-2]
	st.data = st.data[:n-2]
	return top, second
}

// pop3 removes the top three elements and returns pointers to them. The
// pointers stay valid only until the next push or sub call.
func (st *Stack) pop3() (top, second, third *uint512.Int) {
	n := len(st.data)
	top, second, third = &st.data[n-1], &st.data[n-2], &st.data[n-3]
	st.data = st.data[:n-3]
	return top, second, third
}

// pop4 removes the top four elements and returns pointers to them. The
// pointers stay valid only until the next push or sub call.
func (st *Stack) pop4() (top, second, third, fourth *uint512.Int) {
	n := len(st.data)
	top, second, third, fourth = &st.data[n-1], &st.data[n-2], &st.data[n-3], &st.data[n-4]
	st.data = st.data[:n-4]
	return top, second, third, fourth
}

// pop1Peek1 removes the top element and returns pointers to it and to the new
// top, the usual operand and write target of a binary operation. The first
// pointer stays valid only until the next push or sub call.
func (st *Stack) pop1Peek1() (top, rest *uint512.Int) {
	n := len(st.data)
	top, rest = &st.data[n-1], &st.data[n-2]
	st.data = st.data[:n-1]
	return top, rest
}

// pop2Peek1 removes the top two elements and returns pointers to them and to
// the new top, for three operand operations. The first two pointers stay
// valid only until the next push or sub call.
func (st *Stack) pop2Peek1() (top, second, rest *uint512.Int) {
	n := len(st.data)
	top, second, rest = &st.data[n-1], &st.data[n-2], &st.data[n-3]
	st.data = st.data[:n-2]
	return top, second, rest
}

func (st *Stack) swap(n int) {
	st.data[st.len()-n], st.data[st.len()-1] = st.data[st.len()-1], st.data[st.len()-n]
}

func (st *Stack) dup(n int) {
	st.push(&st.data[st.len()-n])
}

func (st *Stack) peek() *uint512.Int {
	return &st.data[st.len()-1]
}

// Back returns the n'th item in stack
func (st *Stack) Back(n int) *uint512.Int {
	return &st.data[st.len()-n-1]
}
