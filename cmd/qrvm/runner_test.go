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

package main

import (
	"strings"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
)

// Tests that log topics are written as 128 hex digits without a 0x prefix.
func TestWriteLogsTopic(t *testing.T) {
	var topic common.LogTopic
	topic[common.LogTopicLength-1] = 0x2a

	var buf strings.Builder
	writeLogs(&buf, []*types.Log{{Topics: []common.LogTopic{topic}}})

	want := "LOG1: " + strings.Repeat("0", 128) + " bn=0 txi=0\n" +
		"00000000  " + strings.Repeat("0", 126) + "2a\n\n"
	if have := buf.String(); have != want {
		t.Fatalf("mismatched results\n\thave: %q\n\twant: %q", have, want)
	}
}
