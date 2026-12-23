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
	"bytes"
	"fmt"
	"math/big"
	"math/rand"
	"reflect"
	"sync"
	"testing"

	"github.com/theQRL/go-qrl/common"
)

// cacheProbeInputs returns the inputs the cached and the uncached precompiles
// are compared on: every test vector, which is where the succeeding cases are,
// variants of each that are cut, extended or corrupted, and plain inputs of the
// lengths around the limits of the precompiles and of the cache.
func cacheProbeInputs(t *testing.T) [][]byte {
	t.Helper()

	rng := rand.New(rand.NewSource(1))
	inputs := [][]byte{nil, {}}
	for _, n := range []int{1, 31, 32, 63, 64, 65, 96, 128, 1024, 7295, 7355,
		maxCacheablePrecompileInput - 1, maxCacheablePrecompileInput, maxCacheablePrecompileInput + 1} {
		filled := make([]byte, n)
		rng.Read(filled)
		inputs = append(inputs, make([]byte, n), filled)
	}
	for _, name := range []string{"depositroot", "mldsa87_verify", "modexp", "xmss_verify"} {
		tests, err := loadJson(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, test := range tests {
			input := common.Hex2Bytes(test.Input)
			inputs = append(inputs, input, append(common.CopyBytes(input), 0), append(common.CopyBytes(input), 1))
			if len(input) > 0 {
				corrupted := common.CopyBytes(input)
				corrupted[len(corrupted)/2] ^= 1
				inputs = append(inputs, input[:len(input)-1], corrupted)
			}
		}
	}
	// Lengths beyond the limit of modexp, which is an error and not a result.
	long := make([]byte, 96)
	long[30] = 0xff
	return append(inputs, long)
}

// Tests that a precompile call has the same output, gas and error without the
// cache, when it fills the cache and when it is served from it, and that the
// cache is unaffected by callers changing their input and output buffers.
func TestPrecompileCacheEquivalence(t *testing.T) {
	inputs := cacheProbeInputs(t)
	for addr, p := range *activePrecompiledContracts() {
		cache := NewPrecompileCache()
		for i, input := range inputs {
			cost := p.RequiredGas(input)
			if cost > 1<<30 {
				continue // a block can't pay for it
			}
			for _, gas := range []uint64{0, cost - 1, cost, cost + 12345} {
				want, wantGas, wantErr := RunPrecompiledContract(p, addr, input, gas, nil)
				for round := range 3 {
					data := common.CopyBytes(input)
					have, haveGas, haveErr := RunPrecompiledContract(p, addr, data, gas, cache)
					if !reflect.DeepEqual(have, want) { // tells nil and empty apart
						t.Fatalf("%x: input %d, round %d: output %#v, want %#v", addr.Big(), i, round, have, want)
					}
					if haveGas != wantGas {
						t.Fatalf("%x: input %d, round %d: remaining gas %d, want %d", addr.Big(), i, round, haveGas, wantGas)
					}
					if haveErr != wantErr {
						t.Fatalf("%x: input %d, round %d: error %v, want %v", addr.Big(), i, round, haveErr, wantErr)
					}
					if !bytes.Equal(data, input) {
						t.Fatalf("%x: input %d, round %d: input was modified", addr.Big(), i, round)
					}
					// The buffers belong to the caller, who may reuse them.
					for j := range have {
						have[j] ^= 0xff
					}
					for j := range data {
						data[j] ^= 0xff
					}
				}
			}
		}
	}
}

// Tests which precompiles are cached. A precompile is cached unless it opts out,
// so this makes adding one a decision: its output has to be a pure function of
// its input, and it has to be much slower than hashing the input for the key.
func TestPrecompileCacheable(t *testing.T) {
	want := map[common.Address]bool{
		common.BytesToAddress([]byte{1}): false, // depositroot
		common.BytesToAddress([]byte{2}): false, // sha256hash
		common.BytesToAddress([]byte{3}): true,  // mldsa87Verify
		common.BytesToAddress([]byte{4}): false, // dataCopy
		common.BytesToAddress([]byte{5}): true,  // bigModExp
		common.BytesToAddress([]byte{6}): false, // shake256hash
		common.BytesToAddress([]byte{7}): true,  // xmssVerify
		common.BytesToAddress([]byte{8}): false, // sha512hash
	}
	set := *activePrecompiledContracts()
	if len(set) != len(want) {
		t.Fatalf("have %d precompiles, want %d", len(set), len(want))
	}
	for addr, p := range set {
		if have := cacheablePrecompile(p, nil); have != want[addr] {
			t.Errorf("precompile %x: cacheable %v, want %v", addr.Big(), have, want[addr])
		}
		if cacheablePrecompile(p, make([]byte, maxCacheablePrecompileInput+1)) {
			t.Errorf("precompile %x: oversized input is cacheable", addr.Big())
		}
	}
}

// countingPrecompile returns the number of times it ran, or an error if the
// input is empty.
type countingPrecompile struct{ runs byte }

func (p *countingPrecompile) RequiredGas([]byte) uint64 { return minCacheablePrecompileGas }
func (p *countingPrecompile) Run(input []byte) ([]byte, error) {
	p.runs++
	if len(input) == 0 {
		return nil, errModExpInputTooLong
	}
	return []byte{p.runs}, nil
}

// Tests that a result is only served to the same precompile, called with the
// same input, in the same precompile set, and that errors are not cached.
func TestPrecompileCacheKey(t *testing.T) {
	var (
		p     = new(countingPrecompile)
		cache = NewPrecompileCache()
		addrA = common.BytesToAddress([]byte{0xa})
		addrB = common.BytesToAddress([]byte{0xb})
	)
	run := func(addr common.Address, input []byte, want byte) {
		t.Helper()
		for _, c := range []*PrecompileCache{cache, cache.PrefetchView()} {
			output, gas, err := RunPrecompiledContract(p, addr, input, minCacheablePrecompileGas+9, c)
			if err != nil || gas != 9 || !bytes.Equal(output, []byte{want}) {
				t.Fatalf("output %x, gas %d, error %v, want output %x", output, gas, err, want)
			}
		}
	}
	run(addrA, []byte{1}, 1)
	run(addrA, []byte{1, 0}, 2)
	run(addrB, []byte{1}, 3)
	run(addrA, []byte{1}, 1)

	// Another set, as a fork would bring, starts without results.
	key := precompileCacheKey(addrA, []byte{1})
	if _, ok := cache.load(activePrecompiledContracts(), addrA, key); !ok {
		t.Fatal("result is missing in the active set")
	}
	fork := PrecompiledContracts{addrA: p}
	if _, ok := cache.load(&fork, addrA, key); ok {
		t.Fatal("result is served across precompile sets")
	}
	// Errors are returned again by running the precompile again.
	runs := p.runs
	for range 2 {
		if _, gas, err := RunPrecompiledContract(p, addrA, nil, minCacheablePrecompileGas+9, cache); err != errModExpInputTooLong || gas != 9 {
			t.Fatalf("gas %d, error %v", gas, err)
		}
	}
	if p.runs != runs+2 {
		t.Fatal("error was served from the cache")
	}
}

// precompileCallCode calls the given precompile with the call data, letting it
// overwrite its own input, and returns the first two words of memory followed
// by the success flag, the size of the return data and the gas left.
func precompileCallCode(op OpCode, addr byte) []byte {
	code := []byte{
		byte(CALLDATASIZE), byte(PUSH1), 0, byte(PUSH1), 0, byte(CALLDATACOPY),
		byte(PUSH1), 64, byte(PUSH1), 0, byte(CALLDATASIZE), byte(PUSH1), 0,
	}
	if op == CALL {
		code = append(code, byte(PUSH1), 0) // value
	}
	return append(code,
		byte(PUSH1), addr, byte(GAS), byte(op),
		byte(PUSH1), 128, byte(MSTORE),
		byte(RETURNDATASIZE), byte(PUSH1), 192, byte(MSTORE),
		byte(GAS), byte(PUSH2), 1, 0, byte(MSTORE),
		byte(PUSH2), 1, 64, byte(PUSH1), 0, byte(RETURN),
	)
}

// Tests that contracts calling precompiles can't observe the cache.
func TestPrecompileCacheQRVM(t *testing.T) {
	var (
		sender    = common.BytesToAddress([]byte("sender"))
		contract  = common.BytesToAddress([]byte("contract"))
		cache     = NewPrecompileCache()
		plain, _  = newCodeStoreOutOfGasTestVM(t, sender)
		cached, _ = newCodeStoreOutOfGasTestVM(t, sender)
		fixtures  = map[byte]string{1: "depositroot", 3: "mldsa87_verify", 5: "modexp", 7: "xmss_verify"}
		run       = func(qrvm *QRVM, input []byte, gas uint64) string {
			qrvm.StateDB.Prepare(sender, common.Address{}, &contract, ActivePrecompiles(), nil)
			ret, left, err := qrvm.Call(AccountRef(sender), contract, input, gas, new(big.Int))
			res := fmt.Sprintf("ret %x, gas %d, error %v", ret, left, err)
			for i := range ret {
				ret[i] ^= 0xff
			}
			return res
		}
	)
	cached.SetPrecompileCache(cache)

	for addr, name := range fixtures {
		tests, err := loadJson(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, op := range []OpCode{CALL, DELEGATECALL, STATICCALL} {
			for _, qrvm := range []*QRVM{plain, cached} {
				qrvm.StateDB.SetCode(contract, precompileCallCode(op, addr))
			}
			for _, test := range tests[:min(len(tests), 5)] {
				input := common.Hex2Bytes(test.Input)
				for _, gas := range []uint64{test.Gas / 2, 2*test.Gas + 100_000} {
					want := run(plain, input, gas)
					for range 2 {
						if have := run(cached, input, gas); have != want {
							t.Fatalf("%v of %s/%s:\nhave %s\nwant %s", op, name, test.Name, have, want)
						}
					}
				}
			}
		}
	}
	// The expensive results did come from the cache, the cheap ones are not in it.
	for addr, name := range fixtures {
		tests, _ := loadJson(name)
		address := common.BytesToAddress([]byte{addr})
		key := precompileCacheKey(address, common.Hex2Bytes(tests[0].Input))
		want := tests[0].Gas >= minCacheablePrecompileGas
		if _, ok := cache.load(activePrecompiledContracts(), address, key); ok != want {
			t.Errorf("result of %s cached: %v, want %v", name, ok, want)
		}
	}
}

// Tests the sharing between the prefetcher and block processing.
func TestPrecompileCacheConcurrent(t *testing.T) {
	var (
		cache = NewPrecompileCache()
		addr  = common.BytesToAddress([]byte{5})
		p     = (*activePrecompiledContracts())[addr]
		wg    sync.WaitGroup
	)
	tests, err := loadJson("modexp")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 4 {
		wg.Go(func() {
			view := cache
			if i%2 == 0 {
				view = cache.PrefetchView()
			}
			for _, test := range tests {
				input := common.Hex2Bytes(test.Input)
				output, _, err := RunPrecompiledContract(p, addr, input, test.Gas, view)
				if err != nil || common.Bytes2Hex(output) != test.Expected {
					t.Errorf("%s: output %x, error %v, want %s", test.Name, output, err, test.Expected)
				}
				clear(output)
			}
		})
	}
	wg.Wait()
}

// BenchmarkPrecompileCache compares running a precompile with serving it from
// the cache, and with looking it up in vain before running it. It is what the
// choice of the cached precompiles is based on.
func BenchmarkPrecompileCache(b *testing.B) {
	bench := func(name string, addr byte, input []byte) {
		address := common.BytesToAddress([]byte{addr})
		p := (*activePrecompiledContracts())[address]
		gas := p.RequiredGas(input)

		// Look up precompiles that opted out like the cached ones, to have
		// something to compare them on.
		set, key := activePrecompiledContracts(), precompileCacheKey(address, input)
		output, err := p.Run(input)
		if err != nil {
			b.Fatal(err)
		}
		cache := NewPrecompileCache()
		cache.store(set, address, key, output)

		b.Run(name+"/run", func(b *testing.B) {
			for b.Loop() {
				RunPrecompiledContract(p, address, input, gas, nil)
			}
		})
		b.Run(name+"/hit", func(b *testing.B) {
			for b.Loop() {
				p.RequiredGas(input)
				cache.load(set, address, precompileCacheKey(address, input))
			}
		})
		b.Run(name+"/miss", func(b *testing.B) {
			empty := NewPrecompileCache()
			for b.Loop() {
				p.RequiredGas(input)
				key := precompileCacheKey(address, input)
				empty.load(set, address, key)
				output, _ := p.Run(input)
				cache.store(set, address, key, output)
			}
		})
	}
	for _, f := range []struct {
		name string
		addr byte
	}{{"depositroot", 1}, {"mldsa87_verify", 3}, {"xmss_verify", 7}} {
		tests, err := loadJson(f.name)
		if err != nil {
			b.Fatal(err)
		}
		bench(f.name, f.addr, common.Hex2Bytes(tests[0].Input))
	}
	tests, err := loadJson("modexp")
	if err != nil {
		b.Fatal(err)
	}
	for _, test := range tests {
		if test.Name == "nagydani-1-square" || test.Name == "nagydani-5-pow0x10001" {
			bench("modexp-"+test.Name, 5, common.Hex2Bytes(test.Input))
		}
	}
	for _, size := range []int{64, 1024, 8192} {
		bench(fmt.Sprintf("sha256-%d", size), 2, make([]byte, size))
		bench(fmt.Sprintf("identity-%d", size), 4, make([]byte, size))
		bench(fmt.Sprintf("shake256-%d", size), 6, make([]byte, size))
		bench(fmt.Sprintf("sha512-%d", size), 8, make([]byte, size))
	}
}
