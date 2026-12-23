// Copyright 2025 The go-ethereum Authors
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

package common

import (
	"testing"
	"time"
)

func TestCalculateETA(t *testing.T) {
	tests := []struct {
		name          string
		done, left    uint64
		elapsed, want time.Duration
	}{
		{"zero done", 0, 100, time.Second, 0},
		{"zero elapsed", 1, 100, 0, 0},
		{"slow progress", 16858580, 41802252, 66179848 * time.Millisecond, 164098440 * time.Millisecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalculateETA(tt.done, tt.left, tt.elapsed); got != tt.want {
				t.Errorf("CalculateETA() = %v ms, want %v ms", got.Milliseconds(), tt.want)
			}
		})
	}
}
