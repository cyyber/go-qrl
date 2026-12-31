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

package main

import (
	"strings"
	"testing"

	"github.com/theQRL/go-qrl/common"
)

func TestLibraryPlaceholderPattern(t *testing.T) {
	// Independently computed SHA3-512 prefixes for bare and qualified library names.
	tests := []struct {
		name string
		want string
	}{
		{
			name: "L",
			want: "6bbac080a582f03fa999fb1cc16a1d856191bd84dbaea946312e980c2ddf5e61bf754b5028f93191d8ff237d6030634001dc8799651062d1a96e44e210",
		},
		{
			name: "A:L2",
			want: "4bd621aebc35b60bdce4dfa809933ecb26f1b75ed11fc620eb41b0b338a5e5921e98aadcdd624e51db69fb47b1d9ebf2c6dc159ea610a88a799f43fe7a",
		},
	}

	for _, test := range tests {
		pattern := libraryPlaceholderPattern(test.name)
		if pattern != test.want {
			t.Fatalf("unexpected library placeholder pattern for %q: have %q, want %q", test.name, pattern, test.want)
		}
		if len(pattern) != libraryPlaceholderPatternLength {
			t.Fatalf("unexpected pattern length for %q: have %d, want %d", test.name, len(pattern), libraryPlaceholderPatternLength)
		}
		if len("__$"+pattern+"$__") != 2*common.AddressLength {
			t.Fatalf("placeholder for %q is not address-width: %d", test.name, len("__$"+pattern+"$__"))
		}
		if strings.Contains(pattern, "$") || strings.Contains(pattern, "_") {
			t.Fatalf("pattern for %q should only contain inner hash hex: %q", test.name, pattern)
		}
	}
}

func TestValidateLibraryPlaceholders(t *testing.T) {
	pattern := libraryPlaceholderPattern("A:L2")
	libs := map[string]string{pattern: "L2"}
	known := "__$" + pattern + "$__"
	unknown := "__$" + libraryPlaceholderPattern("B:L3") + "$__"
	for _, test := range []struct {
		name    string
		bin     string
		wantErr bool
	}{
		{"linked bytecode", "0x60" + strings.Repeat("ab", common.AddressLength), false},
		{"included library", "0x60" + known + known + "00", false},
		{"unresolved second library", "0x60" + known + unknown, true},
		{"unterminated placeholder", "0x60__$" + pattern, true},
		{"short placeholder", "0x60__$1234$__", true},
	} {
		if err := validateLibraryPlaceholders(test.bin, libs); (err != nil) != test.wantErr {
			t.Errorf("%s: got error %v, want error %v", test.name, err, test.wantErr)
		}
	}
}
