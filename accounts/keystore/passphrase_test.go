// Copyright 2016 The go-ethereum Authors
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

package keystore

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/theQRL/go-qrl/common"
)

const (
	veryLightArgon2idT uint32 = 8
	veryLightArgon2idM uint32 = 2
	veryLightArgon2idP uint8  = 1
)

func TestRejectPreviousWalletAddress(t *testing.T) {
	t.Parallel()
	blob, err := os.ReadFile("testdata/very-light-argon2id.json")
	if err != nil {
		t.Fatal(err)
	}
	key, err := DecryptKey(blob, "")
	if err != nil {
		t.Fatal(err)
	}
	defer zeroWallet(&key.Wallet)
	// The fixture's identical seed derived this address with go-qrllib v0.11.
	key.Address = common.MustParseAddress("Qcf3a354d32c36db1e9c27602bd3c154f5679401e69d7936c2b01fee579e5a1498cfb6ade68ae597b084630fe2eabece638383d6cd4448c5af8d4cec74d691914")
	const mismatch = "keystore address does not match derived address"
	encrypted, err := EncryptKey(key, "", veryLightArgon2idT, veryLightArgon2idM, veryLightArgon2idP)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := DecryptKey(encrypted, ""); got != nil || err == nil || !strings.Contains(err.Error(), mismatch) {
		t.Fatalf("expected encrypted key address mismatch, got %v", err)
	}
	plain, err := json.Marshal(key)
	if err != nil {
		t.Fatal(err)
	}
	var got Key
	if err := json.Unmarshal(plain, &got); got.Wallet != nil || err == nil || !strings.Contains(err.Error(), mismatch) {
		t.Fatalf("expected plain key address mismatch, got %v", err)
	}
}

// Tests that a json key file can be decrypted and encrypted in multiple rounds.
func TestKeyEncryptDecrypt(t *testing.T) {
	t.Parallel()
	keyjson, err := os.ReadFile("testdata/very-light-argon2id.json")
	if err != nil {
		t.Fatal(err)
	}
	password := ""
	address, err := common.NewAddressFromString("Q97e212329d5e66d8d8c78da3ad7f203639708e3d90f086ebf497d8aa7adbdda1c71e2f6587279e2e16d48a5de8c7dd276c7cf9c966191726d18da95c3f8e5151")
	if err != nil {
		t.Fatal(err)
	}

	// Do a few rounds of decryption and encryption
	for i := range 3 {
		// Try a bad password first
		if _, err := DecryptKey(keyjson, password+"bad"); err == nil {
			t.Errorf("test %d: json key decrypted with bad password", i)
		}
		// Decrypt with the correct password
		key, err := DecryptKey(keyjson, password)
		if err != nil {
			t.Fatalf("test %d: json key failed to decrypt: %v", i, err)
		}
		if key.Address != address {
			t.Errorf("test %d: key address mismatch: have %x, want %x", i, key.Address, address)
		}
		// Re-encrypt with a new password and start over
		password += "new data appended" // nolint: gosec
		if keyjson, err = EncryptKey(key, password, veryLightArgon2idT, veryLightArgon2idM, veryLightArgon2idP); err != nil {
			t.Errorf("test %d: failed to re-encrypt key %v", i, err)
		}
	}
}
