// Copyright 2022 The go-ethereum Authors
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
	"maps"

	"github.com/theQRL/go-qrl/common"
)

type transientStorageKey struct {
	addr common.Address
	key  common.Hash512
}

// transientStorage is a representation of EIP-1153 "Transient Storage".
type transientStorage map[transientStorageKey]common.StorageValue64

// newTransientStorage creates a new instance of a transientStorage.
func newTransientStorage() transientStorage {
	return make(transientStorage)
}

// Set sets the transient-storage `value` for `key` at the given `addr`.
func (t transientStorage) Set(addr common.Address, key common.Hash512, value common.StorageValue64) {
	tsKey := transientStorageKey{addr: addr, key: key}
	if value == (common.StorageValue64{}) { // this is a 'delete'
		delete(t, tsKey)
	} else {
		t[tsKey] = value
	}
}

// Get gets the transient storage for `key` at the given `addr`.
func (t transientStorage) Get(addr common.Address, key common.Hash512) common.StorageValue64 {
	tsKey := transientStorageKey{addr: addr, key: key}
	return t[tsKey]
}

// Copy does a deep copy of the transientStorage
func (t transientStorage) Copy() transientStorage {
	return maps.Clone(t)
}
