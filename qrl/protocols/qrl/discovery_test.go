// Copyright 2026 The go-qrl Authors
// This file is part of the go-qrl library.
//
// The go-qrl library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-qrl library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-qrl library. If not, see <http://www.gnu.org/licenses/>.

package qrl

import (
	"net"
	"testing"

	"github.com/theQRL/go-qrl/core/forkid"
	"github.com/theQRL/go-qrl/crypto/nodekey"
	"github.com/theQRL/go-qrl/p2p/qnode"
	"github.com/theQRL/go-qrl/p2p/qnr"
)

// Tests that the node filter only accepts nodes which advertise a compatible fork ID.
func TestNodeFilter(t *testing.T) {
	t.Parallel()

	backend := newTestBackend(1)
	defer backend.close()

	signed := func(entries ...qnr.Entry) *qnode.Node {
		key, err := nodekey.GenerateKey()
		if err != nil {
			t.Fatal(err)
		}
		var r qnr.Record
		for _, e := range entries {
			r.Set(e)
		}
		if err := qnode.Sign(&r, key); err != nil {
			t.Fatal(err)
		}
		n, err := qnode.New(qnode.ValidSchemes, &r)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	filter := NewNodeFilter(backend.chain)
	for _, tt := range []struct {
		name string
		node *qnode.Node
		want bool
	}{
		{"same chain", signed(currentQNREntry(backend.chain)), true},
		{"other chain", signed(&qnrEntry{ForkID: forkid.ID{Hash: [4]byte{1, 2, 3, 4}}}), false},
		{"no qrl entry", signed(), false},
		{"no record", qnode.NewUnsigned(qnode.ID{1}, net.IP{203, 0, 113, 1}, 30303, 30303), false},
	} {
		if have := filter(tt.node); have != tt.want {
			t.Errorf("%s: wrong filter result %v, want %v", tt.name, have, tt.want)
		}
	}
}
