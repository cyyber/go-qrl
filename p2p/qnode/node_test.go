// Copyright 2018 The go-ethereum Authors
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

package qnode

import (
	"bytes"
	"fmt"
	"math/big"
	"net/netip"
	"testing"
	"testing/quick"

	"github.com/stretchr/testify/assert"
	"github.com/theQRL/go-qrl/p2p/qnr"
	"github.com/theQRL/go-qrl/rlp"
)

// TestRecordRoundTrip checks that a signed record survives its text encoding and that
// the node built from it has the ID of the signing key.
func TestRecordRoundTrip(t *testing.T) {
	var r qnr.Record
	r.Set(qnr.IPv4{127, 0, 0, 1})
	r.Set(qnr.UDP(30303))
	r.SetSeq(1)
	if err := Sign(&r, privkey); err != nil {
		t.Fatalf("can't sign: %v", err)
	}
	signed, err := New(ValidSchemes, &r)
	if err != nil {
		t.Fatalf("can't verify record: %v", err)
	}
	n, err := Parse(ValidSchemes, signed.String())
	if err != nil {
		t.Fatalf("can't parse text form: %v", err)
	}

	var (
		wantID  = PubkeyToID(pubkey)
		wantSeq = uint64(1)
		wantIP  = qnr.IPv4{127, 0, 0, 1}
		wantUDP = qnr.UDP(30303)
	)
	if n.Seq() != wantSeq {
		t.Errorf("wrong seq: got %d, want %d", n.Seq(), wantSeq)
	}
	if n.ID() != wantID {
		t.Errorf("wrong id: got %x, want %x", n.ID(), wantID)
	}
	want := map[qnr.Entry]any{new(qnr.IPv4): &wantIP, new(qnr.UDP): &wantUDP}
	for k, v := range want {
		desc := fmt.Sprintf("loading key %q", k.QNRKey())
		if assert.NoError(t, n.Load(k), desc) {
			assert.Equal(t, k, v, desc)
		}
	}

	// The record is stored and reloaded through its RLP encoding.
	enc, err := rlp.EncodeToBytes(n.Record())
	if err != nil {
		t.Fatal(err)
	}
	var r2 qnr.Record
	if err := rlp.DecodeBytes(enc, &r2); err != nil {
		t.Fatalf("can't decode: %v", err)
	}
	if _, err := New(ValidSchemes, &r2); err != nil {
		t.Fatalf("can't verify decoded record: %v", err)
	}
}

func TestNodeEndpoints(t *testing.T) {
	id := HexID("00000000000000806ad9b61fa5ae014307ebdc964253adcd9f2c0a392aa11abc00000000000000806ad9b61fa5ae014307ebdc964253adcd9f2c0a392aa11abc")
	type endpointTest struct {
		name     string
		node     *Node
		wantIP   netip.Addr
		wantUDP  int
		wantTCP  int
		wantQUIC int
	}
	tests := []endpointTest{
		{
			name: "no-addr",
			node: func() *Node {
				var r qnr.Record
				return SignNull(&r, id)
			}(),
		},
		{
			name: "udp-only",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.UDP(9000))
				return SignNull(&r, id)
			}(),
		},
		{
			name: "tcp-only",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.TCP(9000))
				return SignNull(&r, id)
			}(),
		},
		{
			name: "quic-only",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.QUIC(9000))
				return SignNull(&r, id)
			}(),
		},
		{
			name: "quic6-only",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.QUIC6(9000))
				return SignNull(&r, id)
			}(),
		},
		{
			name: "ipv4-only-loopback",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv4Addr(netip.MustParseAddr("127.0.0.1")))
				return SignNull(&r, id)
			}(),
			wantIP: netip.MustParseAddr("127.0.0.1"),
		},
		{
			name: "ipv4-only-unspecified",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv4Addr(netip.MustParseAddr("0.0.0.0")))
				return SignNull(&r, id)
			}(),
			wantIP: netip.MustParseAddr("0.0.0.0"),
		},
		{
			name: "ipv4-only",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv4Addr(netip.MustParseAddr("99.22.33.1")))
				return SignNull(&r, id)
			}(),
			wantIP: netip.MustParseAddr("99.22.33.1"),
		},
		{
			name: "ipv6-only",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv6Addr(netip.MustParseAddr("2001::ff00:0042:8329")))
				return SignNull(&r, id)
			}(),
			wantIP: netip.MustParseAddr("2001::ff00:0042:8329"),
		},
		{
			name: "ipv4-loopback-and-ipv6-global",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv4Addr(netip.MustParseAddr("127.0.0.1")))
				r.Set(qnr.UDP(30304))
				r.Set(qnr.IPv6Addr(netip.MustParseAddr("2001::ff00:0042:8329")))
				r.Set(qnr.UDP6(30306))
				return SignNull(&r, id)
			}(),
			wantIP:  netip.MustParseAddr("2001::ff00:0042:8329"),
			wantUDP: 30306,
		},
		{
			name: "ipv4-unspecified-and-ipv6-loopback",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv4Addr(netip.MustParseAddr("0.0.0.0")))
				r.Set(qnr.IPv6Addr(netip.MustParseAddr("::1")))
				return SignNull(&r, id)
			}(),
			wantIP: netip.MustParseAddr("::1"),
		},
		{
			name: "ipv4-private-and-ipv6-global",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv4Addr(netip.MustParseAddr("192.168.2.2")))
				r.Set(qnr.UDP(30304))
				r.Set(qnr.IPv6Addr(netip.MustParseAddr("2001::ff00:0042:8329")))
				r.Set(qnr.UDP6(30306))
				return SignNull(&r, id)
			}(),
			wantIP:  netip.MustParseAddr("2001::ff00:0042:8329"),
			wantUDP: 30306,
		},
		{
			name: "ipv4-local-and-ipv6-global",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv4Addr(netip.MustParseAddr("169.254.2.6")))
				r.Set(qnr.UDP(30304))
				r.Set(qnr.IPv6Addr(netip.MustParseAddr("2001::ff00:0042:8329")))
				r.Set(qnr.UDP6(30306))
				return SignNull(&r, id)
			}(),
			wantIP:  netip.MustParseAddr("2001::ff00:0042:8329"),
			wantUDP: 30306,
		},
		{
			name: "ipv4-private-and-ipv6-private",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv4Addr(netip.MustParseAddr("192.168.2.2")))
				r.Set(qnr.UDP(30304))
				r.Set(qnr.IPv6Addr(netip.MustParseAddr("fd00::abcd:1")))
				r.Set(qnr.UDP6(30306))
				return SignNull(&r, id)
			}(),
			wantIP:  netip.MustParseAddr("192.168.2.2"),
			wantUDP: 30304,
		},
		{
			name: "ipv4-private-and-ipv6-link-local",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv4Addr(netip.MustParseAddr("192.168.2.2")))
				r.Set(qnr.UDP(30304))
				r.Set(qnr.IPv6Addr(netip.MustParseAddr("fe80::1")))
				r.Set(qnr.UDP6(30306))
				return SignNull(&r, id)
			}(),
			wantIP:  netip.MustParseAddr("192.168.2.2"),
			wantUDP: 30304,
		},
		{
			name: "ipv4-quic",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv4Addr(netip.MustParseAddr("99.22.33.1")))
				r.Set(qnr.QUIC(9001))
				return SignNull(&r, id)
			}(),
			wantIP:   netip.MustParseAddr("99.22.33.1"),
			wantQUIC: 9001,
		},
		{ // Because the node is IPv4, the quic6 entry won't be loaded.
			name: "ipv4-quic6",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv4Addr(netip.MustParseAddr("99.22.33.1")))
				r.Set(qnr.QUIC6(9001))
				return SignNull(&r, id)
			}(),
			wantIP: netip.MustParseAddr("99.22.33.1"),
		},
		{
			name: "ipv6-quic",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv6Addr(netip.MustParseAddr("2001::ff00:0042:8329")))
				r.Set(qnr.QUIC(9001))
				return SignNull(&r, id)
			}(),
			wantIP: netip.MustParseAddr("2001::ff00:0042:8329"),
		},
		{
			name: "ipv6-quic6",
			node: func() *Node {
				var r qnr.Record
				r.Set(qnr.IPv6Addr(netip.MustParseAddr("2001::ff00:0042:8329")))
				r.Set(qnr.QUIC6(9001))
				return SignNull(&r, id)
			}(),
			wantIP:   netip.MustParseAddr("2001::ff00:0042:8329"),
			wantQUIC: 9001,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.wantIP != test.node.IPAddr() {
				t.Errorf("node has wrong IP %v, want %v", test.node.IPAddr(), test.wantIP)
			}
			if test.wantUDP != test.node.UDP() {
				t.Errorf("node has wrong UDP port %d, want %d", test.node.UDP(), test.wantUDP)
			}
			if test.wantTCP != test.node.TCP() {
				t.Errorf("node has wrong TCP port %d, want %d", test.node.TCP(), test.wantTCP)
			}
			if quic, _ := test.node.QUICEndpoint(); test.wantQUIC != int(quic.Port()) {
				t.Errorf("node has wrong QUIC port %d, want %d", quic.Port(), test.wantQUIC)
			}
		})
	}
}

func TestHexID(t *testing.T) {
	ref := ID{
		0, 0, 0, 0, 0, 0, 0, 128, 106, 217, 182, 31, 165, 174, 1, 67, 7, 235, 220, 150, 66, 83, 173, 205, 159, 44, 10, 57, 42, 161, 26, 188,
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 255,
	}
	id1 := HexID("0x00000000000000806ad9b61fa5ae014307ebdc964253adcd9f2c0a392aa11abc0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1fff")
	id2 := HexID("00000000000000806ad9b61fa5ae014307ebdc964253adcd9f2c0a392aa11abc0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1fff")

	if id1 != ref {
		t.Errorf("wrong id1\ngot  %v\nwant %v", id1[:], ref[:])
	}
	if id2 != ref {
		t.Errorf("wrong id2\ngot  %v\nwant %v", id2[:], ref[:])
	}
}

func TestID_textEncoding(t *testing.T) {
	ref := ID{
		0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x10,
		0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x20,
		0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27, 0x28, 0x29, 0x30,
		0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x40,
		0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x50,
		0x51, 0x52, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59, 0x60,
		0x61, 0x62, 0x63, 0x64,
	}
	hex := "01020304050607080910111213141516171819202122232425262728293031323334353637383940414243444546474849505152535455565758596061626364"

	text, err := ref.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(text, []byte(hex)) {
		t.Fatalf("text encoding did not match\nexpected: %s\ngot:      %s", hex, text)
	}

	id := new(ID)
	if err := id.UnmarshalText(text); err != nil {
		t.Fatal(err)
	}
	if *id != ref {
		t.Fatalf("text decoding did not match\nexpected: %s\ngot:      %s", ref, id)
	}
}

func TestID_distcmp(t *testing.T) {
	distcmpBig := func(target, a, b ID) int {
		tbig := new(big.Int).SetBytes(target[:])
		abig := new(big.Int).SetBytes(a[:])
		bbig := new(big.Int).SetBytes(b[:])
		return new(big.Int).Xor(tbig, abig).Cmp(new(big.Int).Xor(tbig, bbig))
	}
	if err := quick.CheckEqual(DistCmp, distcmpBig, nil); err != nil {
		t.Error(err)
	}
}

// The random tests is likely to miss the case where a and b are equal,
// this test checks it explicitly.
func TestID_distcmpEqual(t *testing.T) {
	base := ID{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	x := ID{15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0}
	if DistCmp(base, x, x) != 0 {
		t.Errorf("DistCmp(base, x, x) != 0")
	}
}

func BenchmarkDistCmp(b *testing.B) {
	base := ID{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	aID := ID{15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0}
	bID := ID{15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 1}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = DistCmp(base, aID, bID)
	}
}

func TestID_logdist(t *testing.T) {
	logdistBig := func(a, b ID) int {
		abig, bbig := new(big.Int).SetBytes(a[:]), new(big.Int).SetBytes(b[:])
		return new(big.Int).Xor(abig, bbig).BitLen()
	}
	if err := quick.CheckEqual(LogDist, logdistBig, nil); err != nil {
		t.Error(err)
	}
}

func makeIDs() (ID, ID) {
	var a, b ID
	size := len(a)
	// last byte differs
	for i := 0; i < size-1; i++ {
		a[i] = 0xAA
		b[i] = 0xAA
	}
	a[size-1] = 0xAA
	b[size-1] = 0xAB
	return a, b
}

// Benchmark LogDist
func BenchmarkLogDist(b *testing.B) {
	aID, bID := makeIDs() // 256-bit ID
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = LogDist(aID, bID)
	}
}

// The random tests is likely to miss the case where a and b are equal,
// this test checks it explicitly.
func TestID_logdistEqual(t *testing.T) {
	x := ID{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	if LogDist(x, x) != 0 {
		t.Errorf("LogDist(x, x) != 0")
	}
}
