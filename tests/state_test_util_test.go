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

package tests

import (
	"encoding/json"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
)

func TestStateLogsHash(t *testing.T) {
	logs := []*types.Log{{
		Address: common.Address{1},
		Topics:  []common.LogTopic{{2}},
		Data:    []byte{3, 4},
	}}
	// Keccak-512(RLP([[address, [topic], data]])).
	const digest = "3eff6e732794991b8a950f5bf909d75e66277f901f0c86d43605e9b864ce663d94c41baab1b48af768188a134c0ada1d4ddf407ededfb38ca2089e26d7d9ca8a"
	var post stPostState
	if err := json.Unmarshal([]byte(`{"logs":"`+digest+`"}`), &post); err != nil {
		t.Fatal(err)
	}
	if got := LogsHash(logs); got != common.Hash512(post.Logs) {
		t.Fatalf("logs hash = %x, want %s", got, digest)
	}
	if err := json.Unmarshal([]byte(`{"logs":"`+digest[:64]+`"}`), &post); err == nil {
		t.Fatal("accepted a 32-byte logs hash")
	}
}
