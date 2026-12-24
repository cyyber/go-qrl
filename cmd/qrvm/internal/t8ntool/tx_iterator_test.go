// Copyright 2026 The go-qrl Authors
// This file is part of go-qrl.
//
// go-qrl is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// go-qrl is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with go-qrl. If not, see <http://www.gnu.org/licenses/>.

package t8ntool

import (
	"math/big"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/rlp"
)

// TestRlpTxIterator checks that elements that cannot be decoded are reported one
// by one, and that the transactions after them are still returned.
func TestRlpTxIterator(t *testing.T) {
	tx, err := rlp.EncodeToBytes(types.NewTx(&types.DynamicFeeTx{
		ChainID: big.NewInt(1),
		To:      &common.Address{1},
		// More than 1 MiB, which a list of signed transactions reaches easily.
		Data: make([]byte, 1100*1024),
	}))
	if err != nil {
		t.Fatal(err)
	}
	list := func(elems ...string) []byte {
		var raw []rlp.RawValue
		for _, elem := range elems {
			raw = append(raw, rlp.RawValue(elem))
		}
		enc, err := rlp.EncodeToBytes(raw)
		if err != nil {
			t.Fatal(err)
		}
		return enc
	}
	for _, tt := range []struct {
		name string
		data []byte
		want string // one character for each element, 'x' if it cannot be decoded
	}{
		{"empty", list(), ""},
		{"valid", list(string(tx), string(tx)), ".."},
		{"single byte", list("\x01", string(tx)), "x."},
		{"unknown type", list("\x82\x05\x01", string(tx)), "x."},
		{"list", list("\xc2\x01\x02", string(tx)), "x."},
		{"element beyond the end", list(string(tx), "\x83\x01"), ".x"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			it, err := newRlpTxIterator(tt.data)
			if err != nil {
				t.Fatal(err)
			}
			var have string
			for it.Next() && len(have) <= len(tt.want) {
				if _, err := it.Tx(); err != nil {
					have += "x"
				} else {
					have += "."
				}
			}
			if have != tt.want {
				t.Fatalf("wrong elements: have %q, want %q", have, tt.want)
			}
		})
	}
	for _, data := range []string{"", "\x01", "\xc5\x01"} {
		if _, err := newRlpTxIterator([]byte(data)); err == nil {
			t.Errorf("no error for malformed list %x", data)
		}
	}
}
