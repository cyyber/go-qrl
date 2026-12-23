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

package rawdb

import (
	"testing"
	"time"

	"github.com/theQRL/go-qrl/core/rawdb/ancienttest"
	"github.com/theQRL/go-qrl/qrldb"
)

func TestMemoryFreezer(t *testing.T) {
	ancienttest.TestAncientSuite(t, func(kinds []string) qrldb.AncientStore {
		tables := make(map[string]freezerTableConfig)
		for _, kind := range kinds {
			tables[kind] = freezerTableConfig{noSnappy: true, prunable: true}
		}
		return NewMemoryFreezer(false, tables)
	})
	ancienttest.TestResettableAncientSuite(t, func(kinds []string) qrldb.ResettableAncientStore {
		tables := make(map[string]freezerTableConfig)
		for _, kind := range kinds {
			tables[kind] = freezerTableConfig{noSnappy: true, prunable: true}
		}
		return NewMemoryFreezer(false, tables)
	})
}

// Tests that a batched read can complete while a write is already waiting for it.
func TestMemoryFreezerReadWithPendingWrite(t *testing.T) {
	f := NewMemoryFreezer(false, map[string]freezerTableConfig{"a": {noSnappy: true}})
	write := func(number uint64) error {
		_, err := f.ModifyAncients(func(op qrldb.AncientWriteOp) error {
			return op.AppendRaw("a", number, []byte{byte(number)})
		})
		return err
	}
	if err := write(0); err != nil {
		t.Fatalf("Failed to write ancient data: %v", err)
	}
	var (
		readErr  = make(chan error, 1)
		writeErr = make(chan error, 1)
	)
	go func() {
		readErr <- f.ReadAncients(func(op qrldb.AncientReaderOp) error {
			go func() { writeErr <- write(1) }()

			// Give the writer the time to queue up behind this read
			time.Sleep(100 * time.Millisecond)

			if _, err := op.Ancient("a", 1); err == nil {
				t.Error("Write took place during the read")
			}
			_, err := op.Ancient("a", 0)
			return err
		})
	}()
	for _, ch := range []chan error{readErr, writeErr} {
		select {
		case err := <-ch:
			if err != nil {
				t.Fatalf("Ancient operation failed: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("Read and write are deadlocked")
		}
	}
}

// Tests that the tail truncation leaves the non-prunable tables untouched.
func TestMemoryFreezerPrunable(t *testing.T) {
	f := NewMemoryFreezer(false, map[string]freezerTableConfig{
		"a": {noSnappy: true, prunable: true},
		"b": {noSnappy: true, prunable: false},
	})
	if _, err := f.ModifyAncients(func(op qrldb.AncientWriteOp) error {
		for i := range uint64(10) {
			if err := op.AppendRaw("a", i, []byte{byte(i)}); err != nil {
				return err
			}
			if err := op.AppendRaw("b", i, []byte{byte(i)}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("Failed to write ancient data: %v", err)
	}
	if _, err := f.TruncateTail(5); err != nil {
		t.Fatalf("Failed to truncate tail: %v", err)
	}
	for i := range uint64(10) {
		if _, err := f.Ancient("a", i); (err == nil) != (i >= 5) {
			t.Errorf("Unexpected result for item %d of the prunable table: %v", i, err)
		}
		if _, err := f.Ancient("b", i); err != nil {
			t.Errorf("Failed to read item %d of the non-prunable table: %v", i, err)
		}
	}
}
