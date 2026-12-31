// Copyright 2025 The go-ethereum Authors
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

package crypto

import (
	"sync"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/crypto/keccak"
)

// NewKeccakState creates a new KeccakState
func NewKeccakState() KeccakState {
	return keccak.NewLegacyKeccak256().(KeccakState)
}

// NewKeccak512State creates the hasher used for state commitments and storage.
func NewKeccak512State() KeccakState {
	return keccak.NewLegacyKeccak512().(KeccakState)
}

// HashData512 hashes data with a Keccak-512 state, resetting it before use.
func HashData512(kh KeccakState, data []byte) (h common.Hash512) {
	kh.Reset()
	kh.Write(data)
	kh.Read(h[:])
	return h
}

var hasherPool = sync.Pool{
	New: func() any {
		return keccak.NewLegacyKeccak256().(KeccakState)
	},
}

var hasherPool512 = sync.Pool{
	New: func() any {
		return keccak.NewLegacyKeccak512().(KeccakState)
	},
}

// Keccak256 calculates and returns the Keccak256 hash of the input data.
func Keccak256(data ...[]byte) []byte {
	b := make([]byte, 32)
	d := hasherPool.Get().(KeccakState)
	d.Reset()
	for _, b := range data {
		d.Write(b)
	}
	d.Read(b)
	hasherPool.Put(d)
	return b
}

// Keccak256Hash calculates and returns the Keccak256 hash of the input data,
// converting it to an internal Hash data structure.
func Keccak256Hash(data ...[]byte) (h common.Hash) {
	d := hasherPool.Get().(KeccakState)
	d.Reset()
	for _, b := range data {
		d.Write(b)
	}
	d.Read(h[:])
	hasherPool.Put(d)
	return h
}

// Keccak512 calculates and returns the Keccak512 hash of the input data.
func Keccak512(data ...[]byte) []byte {
	if len(data) == 1 && len(data[0]) <= keccakCacheMaxInput {
		h := cachedKeccak512(data[0])
		return h[:]
	}
	b := make([]byte, 64)
	d := hasherPool512.Get().(KeccakState)
	d.Reset()
	for _, b := range data {
		d.Write(b)
	}
	d.Read(b)
	hasherPool512.Put(d)
	return b
}

// Keccak512Hash calculates and returns the Keccak512 hash of the input data,
// converting it to an internal Hash data structure.
func Keccak512Hash(data ...[]byte) (h common.Hash512) {
	if len(data) == 1 && len(data[0]) <= keccakCacheMaxInput {
		return cachedKeccak512(data[0])
	}
	d := hasherPool512.Get().(KeccakState)
	d.Reset()
	for _, b := range data {
		d.Write(b)
	}
	d.Read(h[:])
	hasherPool512.Put(d)
	return h
}
