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
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core"
	"github.com/theQRL/go-qrl/core/rawdb"
)

// TestStreamedAlloc checks that reading and writing the alloc one account at a
// time gives the same state and the same alloc as doing it at once.
func TestStreamedAlloc(t *testing.T) {
	for _, tt := range []struct {
		name  string
		alloc core.GenesisAlloc
	}{
		{"empty", core.GenesisAlloc{}},
		{"accounts", core.GenesisAlloc{
			{0x01}: {Balance: big.NewInt(1)},
			{0x02}: {Balance: new(big.Int), Nonce: 7},
			{0x03}: {
				Balance: big.NewInt(3),
				Code:    []byte{0x60, 0x00},
				Storage: map[common.StorageKey]common.StorageValue64{{0x0a}: {0x01}, {0x0b}: {63: 0x02}},
			},
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.alloc)
			if err != nil {
				t.Fatal(err)
			}
			in := filepath.Join(t.TempDir(), "in.json")
			if err := os.WriteFile(in, data, 0644); err != nil {
				t.Fatal(err)
			}
			want := MakePreState(rawdb.NewMemoryDatabase(), tt.alloc)
			have, err := MakePreStateStreaming(rawdb.NewMemoryDatabase(), in)
			if err != nil {
				t.Fatal(err)
			}
			if have, want := have.IntermediateRoot(false), want.IntermediateRoot(false); have != want {
				t.Fatalf("wrong state root: have %x, want %x", have, want)
			}
			out := filepath.Join(t.TempDir(), "out.json")
			if err := writeStreamedAlloc(out, have); err != nil {
				t.Fatal(err)
			}
			var haveAlloc Alloc
			if err := readFile(out, "alloc", &haveAlloc); err != nil {
				t.Fatal(err)
			}
			collected := make(Alloc)
			want.DumpToCollector(collected, nil)
			if !reflect.DeepEqual(roundTrip(t, collected), haveAlloc) {
				t.Fatalf("wrong alloc: have %v, want %v", haveAlloc, collected)
			}
			if len(haveAlloc) != len(tt.alloc) {
				t.Fatalf("wrong number of accounts: have %d, want %d", len(haveAlloc), len(tt.alloc))
			}
		})
	}
}

// roundTrip encodes the alloc and decodes it again.
func roundTrip(t *testing.T, alloc Alloc) Alloc {
	t.Helper()
	data, err := json.Marshal(alloc)
	if err != nil {
		t.Fatal(err)
	}
	var out Alloc
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestStreamedAllocErrors(t *testing.T) {
	addr := common.Address{0x01}.Hex()
	for _, tt := range []struct {
		name string
		data string
		code int
	}{
		{"not an object", `[]`, ErrorJson},
		{"truncated", `{"` + addr + `": {"balance": "0x1"}`, ErrorJson},
		{"short address", `{"0x01": {"balance": "0x1"}}`, ErrorJson},
		{"bad account", `{"` + addr + `": {"balance": 1.5}}`, ErrorJson},
		{"missing file", "", ErrorIO},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "alloc.json")
			if tt.data != "" {
				if err := os.WriteFile(file, []byte(tt.data), 0644); err != nil {
					t.Fatal(err)
				}
			}
			_, err := MakePreStateStreaming(rawdb.NewMemoryDatabase(), file)
			var numbered *NumberedError
			if !errors.As(err, &numbered) || numbered.ExitCode() != tt.code {
				t.Fatalf("wrong error: have %v, want code %d", err, tt.code)
			}
		})
	}
}
