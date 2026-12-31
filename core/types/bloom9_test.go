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

package types

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/crypto"
)

func TestBloom(t *testing.T) {
	positive := []string{
		"testtest",
		"test",
		"hallo",
		"other",
	}
	negative := []string{
		"tes",
		"lo",
	}

	var bloom Bloom
	for _, data := range positive {
		bloom.Add([]byte(data))
	}

	for _, data := range positive {
		if !bloom.Test([]byte(data)) {
			t.Error("expected", data, "to test true")
		}
	}
	for _, data := range negative {
		if bloom.Test([]byte(data)) {
			t.Error("did not expect", data, "to test true")
		}
	}
}

// TestBloomExtensively does some more thorough tests
func TestBloomExtensively(t *testing.T) {
	var exp = common.HexToHash512("6bfad8c0e8a17ea5847b611b0140ba603e8d9b0c0efcb3ab8a7a8f06aa3aa97cebae297035ad1261ff7e1bc4738debe8899c1f44b6f694a83a10fafcbe8e5ae0")
	var b Bloom
	// Add 100 "random" things
	for i := range 100 {
		data := fmt.Sprintf("xxxxxxxxxx data %d yyyyyyyyyyyyyy", i)
		b.Add([]byte(data))
		//b.Add(new(big.Int).SetBytes([]byte(data)))
	}
	got := crypto.Keccak512Hash(b.Bytes())
	if got != exp {
		t.Errorf("Got %x, exp %x", got, exp)
	}
	var b2 Bloom
	b2.SetBytes(b.Bytes())
	got2 := crypto.Keccak512Hash(b2.Bytes())
	if got != got2 {
		t.Errorf("Got %x, exp %x", got, got2)
	}
}

func BenchmarkBloom9Lookup(b *testing.B) {
	toTest := []byte("testtest")
	bloom := new(Bloom)
	for b.Loop() {
		bloom.Test(toTest)
	}
}

func BenchmarkCreateBloom(b *testing.B) {
	to := common.MustParseAddress("Q00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000299aabbccddeeff001122334455667788")
	var txs = Transactions{
		NewTx(&DynamicFeeTx{
			Nonce:     1,
			Value:     big.NewInt(1),
			Gas:       1,
			GasFeeCap: big.NewInt(1),
			Data:      nil,
		}),
		NewTx(&DynamicFeeTx{
			Nonce:     2,
			To:        &to,
			Value:     big.NewInt(2),
			Gas:       2,
			GasFeeCap: big.NewInt(2),
			Data:      nil,
		}),
	}
	var rSmall = Receipts{
		&Receipt{
			Status:            ReceiptStatusFailed,
			CumulativeGasUsed: 1,
			Logs: []*Log{
				{Address: common.BytesToAddress([]byte{0x11})},
				{Address: common.BytesToAddress([]byte{0x01, 0x11})},
			},
			TxHash:          txs[0].Hash(),
			ContractAddress: common.BytesToAddress([]byte{0x01, 0x11, 0x11}),
			GasUsed:         1,
		},
		&Receipt{
			Status:            ReceiptStatusSuccessful,
			CumulativeGasUsed: 3,
			Logs: []*Log{
				{Address: common.BytesToAddress([]byte{0x22})},
				{Address: common.BytesToAddress([]byte{0x02, 0x22})},
			},
			TxHash:          txs[1].Hash(),
			ContractAddress: common.BytesToAddress([]byte{0x02, 0x22, 0x22}),
			GasUsed:         2,
		},
	}

	var rLarge = make(Receipts, 200)
	// Fill it with 200 receipts x 2 logs
	for i := 0; i < 200; i += 2 {
		copy(rLarge[i:], rSmall)
	}
	exp := common.HexToHash512("f1f955414b05270c5b2a2909f5ec8c955a83170bea06a12796f60ed45905f2e49f8feb2dc2ce9130174aa9e7b828b952f619db4d836fe802aa3b900ea34982bd")
	b.Run("small-createbloom", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			for _, receipt := range rSmall {
				receipt.Bloom = CreateBloom(receipt)
			}
		}
		b.StopTimer()

		bl := MergeBloom(rSmall)
		got := crypto.Keccak512Hash(bl.Bytes())
		if got != exp {
			b.Errorf("Got %x, exp %x", got, exp)
		}
	})
	b.Run("large-createbloom", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			for _, receipt := range rLarge {
				receipt.Bloom = CreateBloom(receipt)
			}
		}
		b.StopTimer()

		bl := MergeBloom(rLarge)
		got := crypto.Keccak512Hash(bl.Bytes())
		if got != exp {
			b.Errorf("Got %x, exp %x", got, exp)
		}
	})
	b.Run("small-mergebloom", func(b *testing.B) {
		for _, receipt := range rSmall {
			receipt.Bloom = CreateBloom(receipt)
		}
		b.ReportAllocs()
		b.ResetTimer()

		var bl Bloom
		for b.Loop() {
			bl = MergeBloom(rSmall)
		}

		got := crypto.Keccak512Hash(bl.Bytes())
		if got != exp {
			b.Errorf("Got %x, exp %x", got, exp)
		}
	})
	b.Run("large-mergebloom", func(b *testing.B) {
		for _, receipt := range rLarge {
			receipt.Bloom = CreateBloom(receipt)
		}
		b.ReportAllocs()
		b.ResetTimer()

		var bl Bloom
		for b.Loop() {
			bl = MergeBloom(rLarge)
		}

		got := crypto.Keccak512Hash(bl.Bytes())
		if got != exp {
			b.Errorf("Got %x, exp %x", got, exp)
		}
	})
}
