// Copyright 2022 The go-ethereum Authors
// This file is part of go-ethereum.
//
// go-ethereum is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// go-ethereum is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with go-ethereum. If not, see <http://www.gnu.org/licenses/>.

package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/theQRL/go-qrl/common"
)

func initGqrl(t *testing.T) string {
	args := []string{"--networkid=42", "init", "./testdata/genesis.json"}
	t.Logf("Initializing gqrl: %v ", args)
	g := runGqrl(t, args...)
	datadir := g.Datadir
	g.WaitExit()
	return datadir
}

// TestExport does a basic test of "gqrl export", exporting the test-genesis.
func TestExport(t *testing.T) {
	t.Parallel()
	outfile := fmt.Sprintf("%v/testExport.out", t.TempDir())
	gqrl := runGqrl(t, "--datadir", initGqrl(t), "export", outfile)
	gqrl.WaitExit()
	if have, want := gqrl.ExitStatus(), 0; have != want {
		t.Errorf("exit error, have %d want %d", have, want)
	}
	have, err := os.ReadFile(outfile)
	if err != nil {
		t.Fatal(err)
	}
	// Exported RLP includes the full 64-byte parent hash, prevRandao and state,
	// transaction, receipt and withdrawal commitments.
	want := common.FromHex("0xf9035af90355b84000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000b84000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000b8403ab7b699df4ed1e243bc33fc32128ff2cad53231f0947a00daf7da6425b91790fd9a69cf8acf7d0048b8f8f21ae24f84792e3f07624209653fb9e61b668a82aeb840312bccea364395a9fad7cb5692be7478d4606f2fd87689a353fba23fe4ad4688ad1f79e18dabe7402b03310dc574913e355a2bf5540e760e022981a9ebc72901b840312bccea364395a9fad7cb5692be7478d4606f2fd87689a353fba23fe4ad4688ad1f79e18dabe7402b03310dc574913e355a2bf5540e760e022981a9ebc72901b901000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000080837a12008080b875000000000000000000000000000000000000000000000000000000000000000002f0d131f1f97aef08aec6e3291b957d9efe71050000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000b8400000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000085174876e800b840312bccea364395a9fad7cb5692be7478d4606f2fd87689a353fba23fe4ad4688ad1f79e18dabe7402b03310dc574913e355a2bf5540e760e022981a9ebc72901c0c0")
	if !bytes.Equal(have, want) {
		t.Fatalf("wrong content exported\nhave: %x\nwant: %x", have, want)
	}
}
