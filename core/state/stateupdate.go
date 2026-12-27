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
	"maps"
	"sync"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/rlp"
	"github.com/theQRL/go-qrl/trie/trienode"
)

// ContractCode represents contract bytecode mutation along with its
// associated metadata.
type ContractCode struct {
	Hash common.Hash512 // Hash is the cryptographic hash of the current contract code.
	Blob []byte         // Blob is the binary representation of the current contract code.
}

// AccountDelete represents a deletion operation for a QRL account.
type AccountDelete struct {
	Address        common.Address                           // Address uniquely identifies the account.
	Origin         *types.StateAccount                      // Origin is the account state prior to deletion (never be null).
	Storages       map[common.Hash512]common.StorageValue64 // Storages contains mutated storage slots.
	StoragesOrigin map[common.Hash512]common.StorageValue64 // StoragesOrigin holds original values of mutated slots; keys are hashes of raw storage slot keys.
}

// AccountUpdate represents an update operation for a QRL account.
type AccountUpdate struct {
	Address  common.Address                           // Address uniquely identifies the account.
	Data     *types.StateAccount                      // Data is the updated account state; nil indicates deletion.
	Origin   *types.StateAccount                      // Origin is the previous account state; nil indicates non-existence.
	Code     *ContractCode                            // Code contains updated contract code; nil if unchanged.
	Storages map[common.Hash512]common.StorageValue64 // Storages contains updated storage slots.

	// StoragesOriginByKey and StoragesOriginByHash both record original values
	// of mutated storage slots:
	// - StoragesOriginByKey uses raw storage slot keys.
	// - StoragesOriginByHash uses hashed storage slot keys.
	StoragesOriginByKey  map[common.Hash512]common.StorageValue64
	StoragesOriginByHash map[common.Hash512]common.StorageValue64
}

// StorageKeyEncoding specifies the encoding scheme of a storage key.
type StorageKeyEncoding int

const (
	// StorageKeyHashed represents a hashed key (e.g. Keccak512).
	StorageKeyHashed StorageKeyEncoding = iota

	// StorageKeyPlain represents a raw (unhashed) key.
	StorageKeyPlain
)

// StateUpdate represents the difference between two states resulting from state
// execution. It contains information about mutated contract codes, accounts,
// and storage slots, along with their original values.
type StateUpdate struct {
	OriginRoot common.Hash512 // Hash of the state before applying mutation
	Root       common.Hash512 // Hash of the state after applying mutation

	// Accounts contains mutated accounts, keyed by address hash.
	Accounts map[common.Hash512]*types.StateAccount

	// Storages contains mutated storage slots, keyed by address
	// hash and storage slot key hash.
	Storages map[common.Hash512]map[common.Hash512]common.StorageValue64

	// AccountsOrigin holds the original values of mutated accounts, keyed by address.
	AccountsOrigin map[common.Address]*types.StateAccount

	// StoragesOrigin holds the original values of mutated storage slots.
	// The key format depends on StorageKeyType:
	// - if StorageKeyType is plain:  keyed by account address and plain storage slot key.
	// - if StorageKeyType is hashed: keyed by account address and storage slot key hash.
	StoragesOrigin map[common.Address]map[common.Hash512]common.StorageValue64
	StorageKeyType StorageKeyEncoding

	Codes map[common.Address]*ContractCode // Codes contains the set of dirty codes
	Nodes *trienode.MergedNodeSet          // Aggregated dirty nodes caused by state changes
}

// Empty returns a flag indicating the state transition is empty or not.
func (sc *StateUpdate) Empty() bool {
	return sc.OriginRoot == sc.Root
}

// NewStateUpdate constructs a state update object by identifying the differences
// between two states through state execution. It combines the specified account
// deletions and account updates to create a complete state update.
func NewStateUpdate(typ StorageKeyEncoding, originRoot common.Hash512, root common.Hash512, deletes map[common.Hash512]*AccountDelete, updates map[common.Hash512]*AccountUpdate, nodes *trienode.MergedNodeSet) *StateUpdate {
	var (
		accounts       = make(map[common.Hash512]*types.StateAccount)
		accountsOrigin = make(map[common.Address]*types.StateAccount)
		storages       = make(map[common.Hash512]map[common.Hash512]common.StorageValue64)
		storagesOrigin = make(map[common.Address]map[common.Hash512]common.StorageValue64)
		codes          = make(map[common.Address]*ContractCode)
	)
	// Since some accounts might be deleted and recreated within the same
	// block, deletions must be aggregated first.
	for addrHash, op := range deletes {
		addr := op.Address
		accounts[addrHash] = nil
		accountsOrigin[addr] = op.Origin

		if len(op.Storages) > 0 {
			storages[addrHash] = op.Storages
		}
		if len(op.StoragesOrigin) > 0 {
			storagesOrigin[addr] = op.StoragesOrigin
		}
	}
	// Aggregate account updates then.
	for addrHash, op := range updates {
		// Aggregate dirty contract codes if they are available.
		addr := op.Address
		if op.Code != nil {
			codes[addr] = op.Code
		}
		accounts[addrHash] = op.Data

		// Aggregate the account original value. If the account is already
		// present in the aggregated AccountsOrigin set, skip it.
		if _, found := accountsOrigin[addr]; !found {
			accountsOrigin[addr] = op.Origin
		}
		// Aggregate the storage mutation list. If a slot in op.storages is
		// already present in aggregated storages set, the value will be
		// overwritten.
		if len(op.Storages) > 0 {
			if _, exist := storages[addrHash]; !exist {
				storages[addrHash] = op.Storages
			} else {
				maps.Copy(storages[addrHash], op.Storages)
			}
		}
		// Aggregate the storage original values. If the slot is already present
		// in aggregated StoragesOrigin set, skip it.
		storageOriginSet := op.StoragesOriginByHash
		if typ == StorageKeyPlain {
			storageOriginSet = op.StoragesOriginByKey
		}
		if len(storageOriginSet) > 0 {
			origin, exist := storagesOrigin[addr]
			if !exist {
				storagesOrigin[addr] = storageOriginSet
			} else {
				for key, slot := range storageOriginSet {
					if _, found := origin[key]; !found {
						origin[key] = slot
					}
				}
			}
		}
	}
	return &StateUpdate{
		OriginRoot:     types.TrieRootHash(originRoot),
		Root:           types.TrieRootHash(root),
		Accounts:       accounts,
		AccountsOrigin: accountsOrigin,
		Storages:       storages,
		StoragesOrigin: storagesOrigin,
		StorageKeyType: typ,
		Codes:          codes,
		Nodes:          nodes,
	}
}

// encodeSlot encodes the storage slot value by trimming all leading zeros
// and then RLP-encoding the result.
func encodeSlot(value common.StorageValue64) []byte {
	if value == (common.StorageValue64{}) {
		return nil
	}
	// The trimmed value is between 1 and 64 bytes, so its RLP is a short string,
	// or a long string with a single length byte. Writing it directly saves a trip
	// through the encoder, which this is called a few thousand times per block.
	trimmed := common.TrimLeftZeroes(value[:])
	if len(trimmed) == 1 && trimmed[0] < 0x80 {
		return []byte{trimmed[0]}
	}
	if len(trimmed) > 55 {
		blob := make([]byte, 2+len(trimmed))
		blob[0], blob[1] = 0xb8, byte(len(trimmed))
		copy(blob[2:], trimmed)
		return blob
	}
	blob := make([]byte, 1+len(trimmed))
	blob[0] = 0x80 + byte(len(trimmed))
	copy(blob[1:], trimmed)
	return blob
}

// encodeAccounts encodes the given accounts into their slim RLP form, reusing a
// single encoder across all of them.
func encodeAccounts[K comparable](src map[K]*types.StateAccount) map[K][]byte {
	out := make(map[K][]byte, len(src))
	if len(src) == 0 {
		return out
	}
	buf := rlp.NewEncoderBuffer(nil)
	defer buf.Flush()

	for key, account := range src {
		if account == nil {
			out[key] = nil
			continue
		}
		out[key] = types.SlimAccountRLPInto(&buf, *account)
	}
	return out
}

// encodeStorages encodes the given storage slots into their trie form.
func encodeStorages[K comparable](src map[K]map[common.Hash512]common.StorageValue64) map[K]map[common.Hash512][]byte {
	out := make(map[K]map[common.Hash512][]byte, len(src))
	for key, slots := range src {
		subset := make(map[common.Hash512][]byte, len(slots))
		for slot, value := range slots {
			subset[slot] = encodeSlot(value)
		}
		out[key] = subset
	}
	return out
}

// EncodeMPTState encodes all state mutations alongside their original value
// into the Merkle-Patricia-Trie representation.
//
// It transforms account and storage updates into their corresponding MPT-encoded
// key-value mappings, using the same encoding rules as the QRL state trie.
func (sc *StateUpdate) EncodeMPTState() (map[common.Hash512][]byte, map[common.Address][]byte, map[common.Hash512]map[common.Hash512][]byte, map[common.Address]map[common.Hash512][]byte) {
	return sc.encodeState()
}

// encodeState encodes the state mutations alongside their original values, with
// the four sets encoded concurrently.
func (sc *StateUpdate) encodeState() (map[common.Hash512][]byte, map[common.Address][]byte, map[common.Hash512]map[common.Hash512][]byte, map[common.Address]map[common.Hash512][]byte) {
	var (
		wg             sync.WaitGroup
		accounts       map[common.Hash512][]byte
		accountsOrigin map[common.Address][]byte
		storages       map[common.Hash512]map[common.Hash512][]byte
	)
	wg.Add(3)
	go func() {
		defer wg.Done()
		accounts = encodeAccounts(sc.Accounts)
	}()
	go func() {
		defer wg.Done()
		accountsOrigin = encodeAccounts(sc.AccountsOrigin)
	}()
	go func() {
		defer wg.Done()
		storages = encodeStorages(sc.Storages)
	}()
	storagesOrigin := encodeStorages(sc.StoragesOrigin)
	wg.Wait()
	return accounts, accountsOrigin, storages, storagesOrigin
}
