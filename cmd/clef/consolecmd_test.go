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
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theQRL/go-qrl/accounts/keystore"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/signer/storage"
)

const testAddress = "QBb81a0496aa34a64f96c2bCd28793165e1e6C08af0605b119cc768764901d2E4B48b5b9c049C57469CcA8a0421D2E31DF5C637a9cee8f3DA83964261B6CF9a22"

func TestVaultStorage(t *testing.T) {
	seed := make([]byte, 256)
	dir := t.TempDir()
	// Independently computed Keccak-512 vectors for a zero master seed.
	const id = "43abeba1184b57b4fdfa8d26fbcf831c63b0fbc4f3616c529fb44e3f92e71111974b9d9e3936da98d640bde652d3c1025b885a1f346c7629db939bb06dd7a351"
	path := filepath.Join(dir, id)
	if got := vaultPath(dir, seed); got != path {
		t.Fatalf("vault path = %q, want %q", got, path)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	for name, key := range map[string]string{
		"config":      "e94ab1d717494a2046fd01c848a7beb5c94e04ffd9b131c6e5c91c9d926bb19e",
		"credentials": "5739b76b15314cdcfbdc9edeadacaedb82a4e9ded26a1a62fc61aafdd55e3759",
		"jsstorage":   "3a1aa5b7dfb3de4c28fdd831e64b2f3ab6e22078649b1c1162c4cbaf95c2b33a",
	} {
		vaultStorage(dir, seed, name).Put("test", name)
		store := storage.NewAESEncryptedStorage(filepath.Join(path, name+".json"), common.FromHex(key))
		if got, err := store.Get("test"); err != nil || got != name {
			t.Errorf("reading %s with its expected AES-256 key returned %q, %v", name, got, err)
		}
	}
}

func TestAttestRuleset(t *testing.T) {
	// SHA-512 of "abc".
	const digest = "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f"
	const password = "test master password"
	dir := t.TempDir()
	seed := make([]byte, 256)
	cipherSeed, err := encryptSeed(seed, []byte(password), keystore.LightArgon2idT, keystore.LightArgon2idM, keystore.LightArgon2idP)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "masterseed.json"), cipherSeed, 0400); err != nil {
		t.Fatal(err)
	}
	clef := runClef(t, "--suppress-bootwarn", "attest", "--configdir", dir, strings.ToUpper(digest))
	clef.input(password).WaitExit()
	if clef.Err != nil {
		t.Fatalf("attest failed: %v, %s", clef.Err, clef.StderrText())
	}
	store := vaultStorage(dir, seed, "config")
	if got, err := store.Get("ruleset_sha512"); err != nil || got != digest {
		t.Fatalf("stored digest = %q, %v, want %q", got, err, digest)
	}
	if !rulesetAttested(store, []byte("abc")) || rulesetAttested(store, []byte("abc\n")) {
		t.Fatal("attestation must match the exact file contents")
	}
}

func TestAttestRejectsInvalidDigest(t *testing.T) {
	for _, digest := range []string{strings.Repeat("a", 64), strings.Repeat("z", 128), strings.Repeat("0", 130)} {
		clef := runClef(t, "--suppress-bootwarn", "attest", "--configdir", t.TempDir(), digest)
		clef.ExpectExit()
		if clef.Err == nil || !strings.Contains(clef.StderrText(), "expected one SHA-512 digest") {
			t.Errorf("expected rejection of %q, got %v, %s", digest, clef.Err, clef.StderrText())
		}
	}
}

// TestImportRaw tests clef --importraw
func TestImportRaw(t *testing.T) {
	t.Parallel()
	keyPath := filepath.Join(t.TempDir(), fmt.Sprintf("%v-tempkey.test", t.Name()))
	os.WriteFile(keyPath, []byte("0100003bf5fbadaa64ce2974d2464dc17fdac669557f05bd5329c35aa84e85636d0565f5cb4d3427d6033ccabf0b6c3f157bb5"), 0777)

	t.Run("happy-path", func(t *testing.T) {
		t.Parallel()
		// Run clef importraw
		clef := runClef(t, "--suppress-bootwarn", "--lightkdf", "importraw", keyPath)
		clef.input("myverylongpassword").input("myverylongpassword")
		// 64-byte QRL address derived from the test seed above.
		if out := string(clef.Output()); !strings.Contains(out,
			"Key imported:\n  Address "+testAddress) {
			t.Logf("Output\n%v", out)
			t.Error("Failure")
		}
	})
	// tests clef --importraw with mismatched passwords.
	t.Run("pw-mismatch", func(t *testing.T) {
		t.Parallel()
		// Run clef importraw
		clef := runClef(t, "--suppress-bootwarn", "--lightkdf", "importraw", keyPath)
		clef.input("myverylongpassword1").input("myverylongpassword2").WaitExit()
		if have, want := clef.StderrText(), "Passwords do not match\n"; have != want {
			t.Errorf("have %q, want %q", have, want)
		}
	})
	// tests clef --importraw with a too short password.
	t.Run("short-pw", func(t *testing.T) {
		t.Parallel()
		// Run clef importraw
		clef := runClef(t, "--suppress-bootwarn", "--lightkdf", "importraw", keyPath)
		clef.input("shorty").input("shorty").WaitExit()
		if have, want := clef.StderrText(),
			"password requirements not met: password too short (<10 characters)\n"; have != want {
			t.Errorf("have %q, want %q", have, want)
		}
	})
}

// TestListAccounts tests clef --list-accounts
func TestListAccounts(t *testing.T) {
	t.Parallel()
	keyPath := filepath.Join(t.TempDir(), fmt.Sprintf("%v-tempkey.test", t.Name()))
	os.WriteFile(keyPath, []byte("0100003bf5fbadaa64ce2974d2464dc17fdac669557f05bd5329c35aa84e85636d0565f5cb4d3427d6033ccabf0b6c3f157bb5"), 0777)

	t.Run("no-accounts", func(t *testing.T) {
		t.Parallel()
		clef := runClef(t, "--suppress-bootwarn", "--lightkdf", "list-accounts")
		if out := string(clef.Output()); !strings.Contains(out, "The keystore is empty.") {
			t.Logf("Output\n%v", out)
			t.Error("Failure")
		}
	})
	t.Run("one-account", func(t *testing.T) {
		t.Parallel()
		// First, we need to import
		clef := runClef(t, "--suppress-bootwarn", "--lightkdf", "importraw", keyPath)
		clef.input("myverylongpassword").input("myverylongpassword").WaitExit()
		// Secondly, do a listing, using the same datadir
		clef = runWithKeystore(t, clef.Datadir, "--suppress-bootwarn", "--lightkdf", "list-accounts")
		if out := string(clef.Output()); !strings.Contains(out, testAddress+" (keystore:") {
			t.Logf("Output\n%v", out)
			t.Error("Failure")
		}
	})
}

// TestListWallets tests clef --list-wallets
func TestListWallets(t *testing.T) {
	t.Parallel()
	keyPath := filepath.Join(t.TempDir(), fmt.Sprintf("%v-tempkey.test", t.Name()))
	os.WriteFile(keyPath, []byte("0100003bf5fbadaa64ce2974d2464dc17fdac669557f05bd5329c35aa84e85636d0565f5cb4d3427d6033ccabf0b6c3f157bb5"), 0777)

	t.Run("no-accounts", func(t *testing.T) {
		t.Parallel()
		clef := runClef(t, "--suppress-bootwarn", "--lightkdf", "list-wallets")
		if out := string(clef.Output()); !strings.Contains(out, "There are no wallets.") {
			t.Logf("Output\n%v", out)
			t.Error("Failure")
		}
	})
	t.Run("one-account", func(t *testing.T) {
		t.Parallel()
		// First, we need to import
		clef := runClef(t, "--suppress-bootwarn", "--lightkdf", "importraw", keyPath)
		clef.input("myverylongpassword").input("myverylongpassword").WaitExit()
		// Secondly, do a listing, using the same datadir
		clef = runWithKeystore(t, clef.Datadir, "--suppress-bootwarn", "--lightkdf", "list-wallets")
		if out := string(clef.Output()); !strings.Contains(out, "Account 0: "+testAddress) {
			t.Logf("Output\n%v", out)
			t.Error("Failure")
		}
	})
}
