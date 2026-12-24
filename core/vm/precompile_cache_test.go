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
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/lru"
)

// probeGasLimit is a generous stand-in for the block gas limit, bounding the
// probe corpus to invocations the QRVM could actually pay to run.
const probeGasLimit = 1 << 30

// cacheProbeInputs builds inputs that stress normalization: the lengths each
// precompile cares about, either side of them, zero padded and non-zero padded
// variants, and a few random ones.
//
// Random bytes alone are not enough. They fail every signature and curve check,
// so a precompile whose failure path returns one fixed value looks consistent
// no matter how badly its inputs are merged. The corpus therefore also carries
// every input from testdata, which is where the succeeding cases live, and pads
// each of them so a valid call and its padded form can be caught colliding.
func cacheProbeInputs(t *testing.T, rng *rand.Rand) [][]byte {
	lengths := []int{0, 1, 31, 32, 63, 64, 65, 70, 71, 95, 96, 97, 127, 128, 129, 160, 161,
		255, 256, 257, 512, 1920, 4096, 7283, 7284, 7285, 7354, 7355, 7356, 8192, 8193}

	var inputs [][]byte
	for _, n := range lengths {
		inputs = append(inputs, make([]byte, n)) // all zero

		filled := make([]byte, n)
		rng.Read(filled)
		inputs = append(inputs, filled)

		// A short body followed by zeros, which normalization is allowed to
		// drop, and by non-zeros, which it is not unless unread.
		if n >= 64 {
			zeroTail := make([]byte, n)
			copy(zeroTail, filled[:32])
			inputs = append(inputs, zeroTail)

			oneTail := make([]byte, n)
			copy(oneTail, filled[:32])
			for i := 32; i < n; i++ {
				oneTail[i] = 1
			}
			inputs = append(inputs, oneTail)
		}
	}
	for _, fixture := range precompileFixtureInputs(t) {
		inputs = append(inputs, fixture)
		for _, extra := range []int{1, 64, 512} {
			padded := make([]byte, len(fixture)+extra)
			copy(padded, fixture)
			inputs = append(inputs, padded)

			nonzero := make([]byte, len(fixture)+extra)
			copy(nonzero, fixture)
			for i := len(fixture); i < len(nonzero); i++ {
				nonzero[i] = 0xff
			}
			inputs = append(inputs, nonzero)
		}
	}
	return inputs
}

// precompileFixtureInputs reads every precompile test vector on disk. These are
// the inputs that actually exercise success paths.
func precompileFixtureInputs(t *testing.T) [][]byte {
	t.Helper()

	entries, err := os.ReadDir("testdata/precompiles")
	if err != nil {
		t.Fatalf("reading precompile fixtures: %v", err)
	}
	var inputs [][]byte
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		blob, err := os.ReadFile(filepath.Join("testdata/precompiles", entry.Name()))
		if err != nil {
			t.Fatalf("reading %s: %v", entry.Name(), err)
		}
		var cases []struct{ Input string }
		if err := json.Unmarshal(blob, &cases); err != nil {
			t.Fatalf("parsing %s: %v", entry.Name(), err)
		}
		for _, c := range cases {
			if in, err := hex.DecodeString(c.Input); err == nil && len(in) <= maxCacheablePrecompileInput {
				inputs = append(inputs, in)
			}
		}
	}
	if len(inputs) == 0 {
		t.Fatal("no precompile fixtures found")
	}
	return inputs
}

// TestPrecompileCacheNormalizationSound is the load bearing test of the cache:
// two inputs that normalize to the same key are served the same entry, so they
// must run to the same result. A violation here is a consensus bug, not a
// performance one.
func TestPrecompileCacheNormalizationSound(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	inputs := cacheProbeInputs(t, rng)

	for addr, p := range *activePrecompiledContracts() {
		type outcome struct {
			input  []byte
			output []byte
			err    error
		}
		seen := make(map[string]outcome)
		for _, in := range inputs {
			// Skip what the QRVM could never reach. A random modexp header
			// declares operands nobody can pay for, and RunPrecompiledContract
			// charges before it runs, so Run never sees them.
			if p.RequiredGas(in) > probeGasLimit {
				continue
			}
			key, ok := precompileCacheKey(p, in)
			if !ok {
				continue
			}
			output, err := p.Run(in)
			prev, dup := seen[string(key)]
			if !dup {
				seen[string(key)] = outcome{in, output, err}
				continue
			}
			if !bytes.Equal(output, prev.output) || !errEqual(err, prev.err) {
				t.Errorf("%T (%x): inputs %x and %x share key %x but run differently:\n  %x / %v\n  %x / %v",
					p, addr, prev.input, in, key, prev.output, prev.err, output, err)
			}
		}
	}
}

// TestPrecompileCacheNormalizationCollapsesPadding checks the other direction
// for the precompiles that read a fixed prefix: padding must land on the entry
// the unpadded call already made, otherwise every padded call mints its own.
func TestPrecompileCacheNormalizationCollapsesPadding(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	for _, tc := range []struct {
		name  string
		p     PrecompiledContract
		read  int
		valid int
	}{
		{"depositroot", &depositroot{}, depositInputLength, depositInputLength},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := make([]byte, tc.valid)
			rng.Read(body)

			want, ok := precompileCacheKey(tc.p, body)
			if !ok {
				t.Fatal("unpadded input is not cacheable")
			}
			for _, n := range []int{tc.read + 1, maxCacheablePrecompileInput, maxCacheablePrecompileInput * 2} {
				padded := make([]byte, n)
				copy(padded, body)
				got, ok := precompileCacheKey(tc.p, padded)
				if !ok {
					t.Errorf("input padded to %d is not cacheable", n)
					continue
				}
				if !bytes.Equal(got, want) {
					t.Errorf("padding to %d changed the key: %x != %x", n, got, want)
				}
			}
		})
	}
	// modexp declares its own operand lengths, so padding past them collapses
	// too even though the read length is not a constant.
	modexp := &bigModExp{}
	header := make([]byte, modExpHeaderLength)
	header[31], header[63], header[95] = 1, 1, 1 // one byte each of base, exp, mod
	body := append(append([]byte{}, header...), 2, 3, 5)

	want, ok := precompileCacheKey(modexp, body)
	if !ok {
		t.Fatal("modexp body is not cacheable")
	}
	padded := make([]byte, 4096)
	copy(padded, body)
	got, ok := precompileCacheKey(modexp, padded)
	if !ok {
		t.Fatal("padded modexp is not cacheable")
	}
	if !bytes.Equal(got, want) {
		t.Errorf("modexp padding changed the key: %x != %x", got, want)
	}
}

// TestPrecompileCacheOptIn asserts that caching is opt in, so a new precompile
// cannot be enrolled by accident before anyone has checked that its output is a
// pure function of its input.
func TestPrecompileCacheOptIn(t *testing.T) {
	if _, ok := precompileCacheKey(&undeclaredPrecompile{}, nil); ok {
		t.Fatal("a precompile that does not implement CacheablePrecompile is cacheable")
	}
}

// TestPrecompileCacheHit runs a precompile twice through the cache and asserts
// the served result matches the computed one, gas included.
func TestPrecompileCacheHit(t *testing.T) {
	var (
		cache = NewPrecompileCache()
		addr  = common.BytesToAddress([]byte{1})
		p     = PrecompiledContractsZond[addr]
		input = make([]byte, 192)
	)
	gasCost := p.RequiredGas(input)
	key, ok := precompileCacheKey(p, input)
	if !ok {
		t.Fatalf("%T is not cacheable, pick a different fixture", p)
	}
	want, wantGas, wantErr := RunPrecompiledContract(p, addr, input, gasCost, cache)
	got, gotGas, gotErr := RunPrecompiledContract(p, addr, input, gasCost, cache)
	if !bytes.Equal(got, want) {
		t.Errorf("cached output %x, computed %x", got, want)
	}
	if gotGas != wantGas {
		t.Errorf("cached gas %v, computed %v", gotGas, wantGas)
	}
	if gotErr != wantErr {
		t.Errorf("cached error %v, computed %v", gotErr, wantErr)
	}
	// Prove the second call was served rather than recomputed, the assertions
	// above would also pass if the cache never stored anything.
	scope := precompileCacheScope{activePrecompiledContracts(), addr}
	if _, ok := cache.load(scope, key); !ok {
		t.Error("result was not stored under its key")
	}
}

// Tests that a precompile call has the same output, gas and error without the
// cache, when it fills the cache and when it is served from it, and that the
// cache is unaffected by callers changing their input and output buffers.
func TestPrecompileCacheEquivalence(t *testing.T) {
	inputs := cacheProbeInputs(t, rand.New(rand.NewSource(3)))
	for addr, p := range *activePrecompiledContracts() {
		cache := NewPrecompileCache()
		for i, input := range inputs {
			cost := p.RequiredGas(input)
			if cost > probeGasLimit {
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

// countingPrecompile returns the number of times it ran, or an error if the
// input is empty.
type countingPrecompile struct{ runs byte }

func (p *countingPrecompile) Cacheable() bool           { return true }
func (p *countingPrecompile) RequiredGas([]byte) uint64 { return 1 }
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
			output, gas, err := RunPrecompiledContract(p, addr, input, 10, c)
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
	key, _ := precompileCacheKey(p, []byte{1})
	if _, ok := cache.load(precompileCacheScope{activePrecompiledContracts(), addrA}, key); !ok {
		t.Fatal("result is missing in the active set")
	}
	fork := PrecompiledContracts{addrA: p}
	if _, ok := cache.load(precompileCacheScope{&fork, addrA}, key); ok {
		t.Fatal("result is served across precompile sets")
	}
	// Errors are returned again by running the precompile again.
	runs := p.runs
	for range 2 {
		if _, gas, err := RunPrecompiledContract(p, addrA, nil, 10, cache); err != errModExpInputTooLong || gas != 9 {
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
	// The results did come from the cache.
	for addr, name := range fixtures {
		tests, _ := loadJson(name)
		address := common.BytesToAddress([]byte{addr})
		key, _ := precompileCacheKey(allPrecompiles[address], common.Hex2Bytes(tests[0].Input))
		if _, ok := cache.load(precompileCacheScope{activePrecompiledContracts(), address}, key); !ok {
			t.Errorf("result of %s was not cached", name)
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

func errEqual(a, b error) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Error() == b.Error()
}

// undeclaredPrecompile stands in for a precompile added without a caching
// decision.
type undeclaredPrecompile struct{}

func (c *undeclaredPrecompile) RequiredGas([]byte) uint64  { return 0 }
func (c *undeclaredPrecompile) Run([]byte) ([]byte, error) { return nil, nil }

// precompileCacheSynthetic lists the precompiles with no test vectors on disk,
// benchmarked on generated inputs instead.
var precompileCacheSynthetic = []struct{ name, addr string }{
	{"SHA256", "02"}, {"ID", "04"}, {"SHAKE256", "06"}, {"SHA512", "08"},
}

// precompileCacheFixtures maps a testdata fixture to the address its precompile
// sits at in allPrecompiles.
var precompileCacheFixtures = []struct{ fixture, addr string }{
	{"depositroot", "01"}, {"mldsa87_verify", "03"}, {"modexp", "05"}, {"xmss_verify", "07"},
}

// BenchmarkPrecompileCacheHitVsRun compares serving a warm entry against just
// running the precompile, over the real test vectors. It is the evidence for
// which precompiles opt in: caching only belongs where the hit is the cheaper
// path, and for sha256 that margin is thin enough to be worth
// rechecking on the machine you care about. Run it with -count and read
// medians, the first case measured absorbs the warm-up.
func BenchmarkPrecompileCacheHitVsRun(b *testing.B) {
	set := activePrecompiledContracts()

	for _, bench := range precompileCacheFixtures {
		tests, err := loadJson(bench.fixture)
		if err != nil {
			b.Fatalf("%s: %v", bench.fixture, err)
		}
		addr := common.MustParseAddress(precompileAddress(bench.addr))
		p := allPrecompiles[addr]
		for _, tc := range tests {
			if tc.NoBenchmark {
				continue
			}
			in := common.Hex2Bytes(tc.Input)
			key, ok := precompileCacheKey(p, in)
			if !ok || p.RequiredGas(in) > probeGasLimit {
				continue
			}
			out, err := p.Run(in)
			if err != nil {
				continue // errors are never cached, there is no hit to measure
			}
			cache := NewPrecompileCache()
			scope := precompileCacheScope{set, addr}
			cache.store(scope, key, out)

			label := fmt.Sprintf("%s/%s/len=%d", bench.fixture, tc.Name, len(in))
			b.Run(label+"/hit", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					k, _ := precompileCacheKey(p, in)
					cache.load(scope, k)
				}
			})
			b.Run(label+"/run", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					p.Run(in)
				}
			})
		}
	}
}

// BenchmarkPrecompileCacheSynthetic covers the precompiles that ship no test
// vectors, which are also the ones whose caching decision is closest. Their
// cost scales with input length rather than varying per vector, so synthetic
// inputs of a few sizes say more here than a fixture corpus would.
func BenchmarkPrecompileCacheSynthetic(b *testing.B) {
	set := activePrecompiledContracts()

	for _, tc := range precompileCacheSynthetic {
		addr := common.MustParseAddress(precompileAddress(tc.addr))
		p := allPrecompiles[addr]
		for _, n := range []int{32, 128, 1024, 8192} {
			in := make([]byte, n)
			for i := range in {
				in[i] = byte(i)
			}
			out, err := p.Run(in)
			if err != nil {
				continue
			}
			var (
				scope = precompileCacheScope{set, addr}
				cache = NewPrecompileCache()
			)
			label := fmt.Sprintf("%s/len=%d", tc.name, n)

			// Only the precompiles that opt in get a hit measured, going through
			// the same path RunPrecompiledContract does. For the one that does
			// not, its run cost against the lookups below is the whole argument.
			if key, ok := precompileCacheKey(p, in); ok && len(out) <= maxCacheablePrecompileOutput {
				cache.store(scope, key, out)
				b.Run(label+"/hit", func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						k, _ := precompileCacheKey(p, in)
						cache.load(scope, k)
					}
				})
			}
			b.Run(label+"/run", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					p.Run(in)
				}
			})
		}
	}
}

// TestPrecompileCacheBoundedByKeyBytes checks that the precompile result cache
// stays within its byte budget even when its entries carry empty outputs, such
// as a failed signature. The cache key is the precompile input, so it must
// count towards the budget; otherwise a stream of distinct failing inputs would
// grow the cache without bound, since an empty output adds nothing to the size.
func TestPrecompileCacheBoundedByKeyBytes(t *testing.T) {
	cache := NewPrecompileCache()
	scope := precompileCacheScope{activePrecompiledContracts(), common.BytesToAddress([]byte{0x3})}
	p := &mldsa87Verify{}

	// A failing signature runs to an empty output with no error, and is still
	// eligible for caching. Keep its key as the eviction witness.
	var first [mldsa87VerifyMinInputLength]byte // invalid public key
	out, err := p.Run(first[:])
	if err != nil || len(out) != 0 {
		t.Fatalf("expected empty failed-signature output, got len=%d err=%v", len(out), err)
	}
	firstKey, ok := precompileCacheKey(p, first[:])
	if !ok {
		t.Fatal("failed signature unexpectedly not cacheable")
	}
	cache.store(scope, firstKey, out)

	// Store many more distinct failing inputs, whose key bytes alone overrun
	// the 1 MiB budget several times over.
	const n = 1000
	for i := 1; i < n; i++ {
		var in [mldsa87VerifyMinInputLength]byte
		binary.BigEndian.PutUint64(in[64:72], uint64(i))
		key, ok := precompileCacheKey(p, in[:])
		if !ok {
			t.Fatalf("input %d not cacheable", i)
		}
		cache.store(scope, key, nil)
	}
	if _, hit := cache.load(scope, firstKey); hit {
		t.Fatal("cache is unbounded: oldest empty-output entry was never evicted")
	}
}

// TestPerEntryOverhead re-derives the cost the budget charges per entry: fill a
// cache with empty values, take off the key bytes, divide by the entry count.
// Run it with -v to read the measurements. The cost moves with how full the map
// is, so it sweeps entry counts and perEntryOverhead takes the top of what they
// report. The bound is wide on purpose, to catch the constant being wrong by an
// order of magnitude rather than to pin a number that moves with the Go version.
func TestPerEntryOverhead(t *testing.T) {
	const keyLen = 8

	for _, entries := range []int{5_000, 20_000, 60_000} {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)

		// A budget nothing can reach, so every entry added is still held when
		// the second reading is taken.
		c := lru.NewSizeConstrainedCacheWithKeySize[string, []byte](1<<40, precompileEntrySize)
		for i := range entries {
			var key [keyLen]byte
			binary.BigEndian.PutUint64(key[:], uint64(i))
			c.Add(string(key[:]), nil)
		}
		runtime.GC()
		runtime.ReadMemStats(&after)
		runtime.KeepAlive(c)

		held := int64(after.HeapAlloc) - int64(before.HeapAlloc)
		got := (held - int64(entries)*keyLen) / int64(entries)
		if got < perEntryOverhead/3 || got > perEntryOverhead*3 {
			t.Errorf("%d entries: measured %d bytes each, budget charges %d", entries, got, perEntryOverhead)
		} else {
			t.Logf("%d entries: measured %d bytes each", entries, got)
		}
	}
}
