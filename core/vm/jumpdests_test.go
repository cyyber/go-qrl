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

package vm

import (
	"math/big"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/uint512"
	"github.com/theQRL/go-qrl/crypto"
)

// testJumpDests is a JumpDestCache counting the analyses stored in it.
type testJumpDests struct {
	mapJumpDests
	stores map[common.Hash512]int
}

func newTestJumpDests() *testJumpDests {
	return &testJumpDests{mapJumpDests: make(mapJumpDests), stores: make(map[common.Hash512]int)}
}

func (j *testJumpDests) Store(codeHash common.Hash512, vec BitVec) {
	j.stores[codeHash]++
	j.mapJumpDests.Store(codeHash, vec)
}

// jumpCode is a program that needs JUMPDEST analysis. The id makes its hash
// unique.
func jumpCode(id byte) []byte {
	return []byte{byte(PUSH1), 3, byte(JUMP), byte(JUMPDEST), byte(PUSH1), id, byte(POP), byte(STOP)}
}

// callCode is a program that calls the given account and then runs jumpCode.
func callCode(callee byte) []byte {
	code := []byte{
		byte(PUSH1), 0, byte(PUSH1), 0, byte(PUSH1), 0, byte(PUSH1), 0, byte(PUSH1), 0,
		byte(PUSH1), callee, byte(GAS), byte(CALL), byte(POP),
	}
	return append(code, byte(PUSH1), byte(len(code)+3), byte(JUMP), byte(JUMPDEST), byte(STOP))
}

// Tests that all contracts running in a QRVM share the configured analysis
// cache, and that the analysis of init code stays out of it.
func TestJumpDestCache(t *testing.T) {
	var (
		sender        = common.BytesToAddress([]byte("sender"))
		outer         = common.BytesToAddress([]byte{0xaa})
		inner         = common.BytesToAddress([]byte{0xbb})
		cache         = newTestJumpDests()
		qrvm, statedb = newCodeStoreOutOfGasTestVM(t, sender)
	)
	statedb.SetCode(outer, callCode(0xbb))
	statedb.SetCode(inner, jumpCode(1))
	qrvm.SetJumpDestCache(cache)

	for range 2 {
		if _, _, err := qrvm.Call(AccountRef(sender), outer, nil, 1_000_000, new(big.Int)); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, _, err := qrvm.Create(AccountRef(sender), jumpCode(2), 1_000_000, new(big.Int)); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := qrvm.Create2(AccountRef(sender), jumpCode(3), 1_000_000, new(big.Int), new(uint512.Int)); err != nil {
		t.Fatal(err)
	}
	if len(cache.stores) != 2 {
		t.Fatalf("wrong number of cached analyses: have %d, want 2", len(cache.stores))
	}
	for _, code := range [][]byte{callCode(0xbb), jumpCode(1)} {
		if n := cache.stores[crypto.Keccak512Hash(code)]; n != 1 {
			t.Fatalf("code %x analysed %d times, want once", code, n)
		}
	}
}

// evictingJumpDests is a shared cache that has always evicted what was stored.
type evictingJumpDests struct{ *testJumpDests }

func (j evictingJumpDests) Load(common.Hash512) (BitVec, bool) { return nil, false }

// Tests that code is analysed once per transaction even if the shared cache
// evicts it, and that the analyses aren't retained across transactions.
func TestJumpDestCacheEviction(t *testing.T) {
	var (
		sender        = common.BytesToAddress([]byte("sender"))
		contract      = common.BytesToAddress([]byte{0xaa})
		cache         = newTestJumpDests()
		qrvm, statedb = newCodeStoreOutOfGasTestVM(t, sender)
		hash          = crypto.Keccak512Hash(jumpCode(1))
	)
	statedb.SetCode(contract, jumpCode(1))
	qrvm.SetJumpDestCache(evictingJumpDests{cache})

	for tx := 1; tx <= 3; tx++ {
		qrvm.Reset(TxContext{}, statedb)
		if n := len(qrvm.jumpDests.(*layeredJumpDests).local); n != 0 {
			t.Fatalf("tx %d starts with %d analyses of the previous one", tx, n)
		}
		for range 3 {
			if _, _, err := qrvm.Call(AccountRef(sender), contract, nil, 100_000, new(big.Int)); err != nil {
				t.Fatal(err)
			}
		}
		if n := cache.stores[hash]; n != tx {
			t.Fatalf("code analysed %d times in %d transactions", n, tx)
		}
	}
	// Without a shared cache, the QRVM falls back to its own map.
	qrvm.SetJumpDestCache(nil)
	if _, _, err := qrvm.Call(AccountRef(sender), contract, nil, 100_000, new(big.Int)); err != nil {
		t.Fatal(err)
	}
	if n := cache.stores[hash]; n != 3 {
		t.Fatal("detached cache is still used")
	}
}
