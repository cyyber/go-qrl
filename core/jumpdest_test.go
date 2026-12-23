// Copyright 2026 The go-ethereum Authors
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

package core

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/vm"
)

// Tests that the shard of a code hash can't be chosen through the hash, and
// that every analysis is found again in the shard it was stored in.
func TestJumpDestCacheShards(t *testing.T) {
	var (
		cache  = NewJumpDestCache().(*shardedJumpDestCache)
		hashes = make([]common.Hash512, 1024)
		used   = make(map[any]int)
	)
	for i := range hashes {
		// All hashes share their leading bytes.
		binary.BigEndian.PutUint64(hashes[i][len(hashes[i])-8:], uint64(i))
		cache.Store(hashes[i], vm.BitVec{byte(i), byte(i >> 8)})
		used[cache.bucket(hashes[i])]++
	}
	if len(used) != jumpDestBuckets {
		t.Fatalf("hashes with a common prefix use %d shards, want %d", len(used), jumpDestBuckets)
	}
	for i, hash := range hashes {
		vec, ok := cache.Load(hash)
		if !ok || !bytes.Equal(vec, vm.BitVec{byte(i), byte(i >> 8)}) {
			t.Fatalf("wrong analysis for hash %d: %x", i, vec)
		}
	}
	if _, ok := cache.Load(common.Hash512{0xff}); ok {
		t.Fatal("found an analysis that was never stored")
	}
}
