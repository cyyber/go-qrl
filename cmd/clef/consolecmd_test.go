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
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/theQRL/go-qrl/accounts/keystore"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/signer/storage"
)

const testAddress = "QBb81a0496aa34a64f96c2bCd28793165e1e6C08af0605b119cc768764901d2E4B48b5b9c049C57469CcA8a0421D2E31DF5C637a9cee8f3DA83964261B6CF9a22"

func TestVaultStorage(t *testing.T) {
	seed := make([]byte, 256)
	dir := t.TempDir()
	// Independently computed SHA3-512 vectors for a zero master seed.
	const id = "5c58a392f1ffe2a4d93a1a288124bc9021e35252b52ab0601dea6985d870000c98c21b605bda45a3d27efcc0861633ff5967a37e5b1b2f28194d6ee3ac965ddf"
	path := filepath.Join(dir, id)
	if got := vaultPath(dir, seed); got != path {
		t.Fatalf("vault path = %q, want %q", got, path)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	for name, key := range map[string]string{
		"config":      "f3259c919ec3c524aa9ce38169c5afc8de04c78c28963d9a00ec43575f85e390",
		"credentials": "48639bfe04f45c8fc9a8e32ef15ad686953f251dc7c1e132fcfd41e22545cc8f",
		"jsstorage":   "24acf0c250e8121510cae8eaeeb73a4221b28e524c90acbb00a0b93a6050ae64",
	} {
		vaultStorage(dir, seed, name).Put("test", name)
		store := storage.NewAESEncryptedStorage(filepath.Join(path, name+".json"), common.FromHex(key))
		if got, err := store.Get("test"); err != nil || got != name {
			t.Errorf("reading %s with its expected AES-256 key returned %q, %v", name, got, err)
		}
	}
}

func TestMigrateVault(t *testing.T) {
	// Independent Keccak-512 vectors from the previous Clef format.
	const oldID = "43abeba1184b57b4fdfa8d26fbcf831c63b0fbc4f3616c529fb44e3f92e71111974b9d9e3936da98d640bde652d3c1025b885a1f346c7629db939bb06dd7a351"
	const password = "test master password"
	dir := t.TempDir()
	seed := make([]byte, 256)
	secret := filepath.Join(t.TempDir(), "custom-seed.json")
	cipherSeed, err := encryptSeed(seed, []byte(password), keystore.LightArgon2idT, keystore.LightArgon2idM, keystore.LightArgon2idP)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(secret, cipherSeed, 0400))
	legacy := filepath.Join(dir, oldID)
	require.NoError(t, os.Mkdir(legacy, 0700))
	originals := make(map[string][]byte)
	for name, key := range map[string]string{
		"config":      "e94ab1d717494a2046fd01c848a7beb5c94e04ffd9b131c6e5c91c9d926bb19e",
		"credentials": "5739b76b15314cdcfbdc9edeadacaedb82a4e9ded26a1a62fc61aafdd55e3759",
		"jsstorage":   "3a1aa5b7dfb3de4c28fdd831e64b2f3ab6e22078649b1c1162c4cbaf95c2b33a",
	} {
		path := filepath.Join(legacy, name+".json")
		store := storage.NewAESEncryptedStorage(path, common.FromHex(key))
		store.Put("first", name)
		store.Put("second", "saved value")
		originals[name], err = os.ReadFile(path)
		require.NoError(t, err)
	}
	run := func(command string, args ...string) *testproc {
		t.Helper()
		flags := []string{"--suppress-bootwarn", command, "--configdir", dir, "--signersecret", secret}
		clef := runClef(t, append(flags, args...)...)
		clef.input(password).WaitExit()
		return clef
	}
	// Opening the vault for a normal operation must not start with empty state.
	blocked := run("delpw", testAddress)
	require.Error(t, blocked.Err)
	require.Contains(t, blocked.StderrText(), "clef migrate-vault")
	require.NoDirExists(t, vaultPath(dir, seed))

	clef := run("migrate-vault")
	require.NoError(t, clef.Err, clef.StderrText())
	for name, original := range originals {
		raw, err := os.ReadFile(filepath.Join(legacy, name+".json"))
		require.NoError(t, err)
		require.Equal(t, original, raw)
		store := vaultStorage(dir, seed, name)
		for key, want := range map[string]string{"first": name, "second": "saved value"} {
			got, err := store.Get(key)
			require.NoError(t, err)
			require.Equal(t, want, got)
		}
		if runtime.GOOS != "windows" {
			info, err := os.Stat(filepath.Join(vaultPath(dir, seed), name+".json"))
			require.NoError(t, err)
			require.Equal(t, os.FileMode(0600), info.Mode().Perm())
		}
	}
	// Ordinary writes now use the new vault. Repeating migration cannot roll them back.
	digest := strings.Repeat("a", 128)
	attest := run("attest", digest)
	require.NoError(t, attest.Err, attest.StderrText())
	again := run("migrate-vault")
	require.Error(t, again.Err)
	require.Contains(t, again.StderrText(), "already exists")
	got, err := vaultStorage(dir, seed, "config").Get(rulesetHashKey)
	require.NoError(t, err)
	require.Equal(t, digest, got)
}

func TestMigrateVaultFailure(t *testing.T) {
	seed := make([]byte, 256)
	dir := t.TempDir()
	src, dst := legacyVaultPath(dir, seed), vaultPath(dir, seed)
	require.ErrorIs(t, migrateVaultFiles(dir, seed), os.ErrNotExist)
	require.NoDirExists(t, dst)
	require.NoError(t, os.Mkdir(src, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(src, "credentials.json"), []byte("{}"), 0600))
	// Reject a bad final store even after another store was successfully staged.
	bad := filepath.Join(src, "config.json")
	storage.NewAESEncryptedStorage(bad, make([]byte, 32)).Put("wrong-key", "value")
	require.ErrorContains(t, migrateVaultFiles(dir, seed), "config.json")
	for _, invalid := range []string{"null", "{"} {
		require.NoError(t, os.WriteFile(bad, []byte(invalid), 0600))
		require.ErrorContains(t, migrateVaultFiles(dir, seed), "config.json")
	}
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, filepath.Base(src), entries[0].Name())
	require.NoError(t, os.Remove(bad))
	require.NoError(t, migrateVaultFiles(dir, seed))
	require.FileExists(t, filepath.Join(dst, "credentials.json"))
	require.NoFileExists(t, filepath.Join(dst, "config.json"))
	require.NoFileExists(t, filepath.Join(dst, "jsstorage.json"))
}

func TestAttestRuleset(t *testing.T) {
	// SHA3-512 of "abc".
	const digest = "b751850b1a57168a5693cd924b6b096e08f621827444f70d884f5d0240d2712e10e116e9192af3c91a7ec57647e3934057340b4cf408d5a56592f8274eec53f0"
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
	if got, err := store.Get("ruleset_sha3_512"); err != nil || got != digest {
		t.Fatalf("stored digest = %q, %v, want %q", got, err, digest)
	}
	if !rulesetAttested(store, []byte("abc")) || rulesetAttested(store, []byte("abc\n")) {
		t.Fatal("attestation must match the exact file contents")
	}
	// A digest under the old key must never authorize a ruleset.
	legacy := storage.NewEphemeralStorage()
	legacy.Put("ruleset_sha512", digest)
	require.False(t, rulesetAttested(legacy, []byte("abc")))
}

func TestAttestRejectsInvalidDigest(t *testing.T) {
	for _, digest := range []string{strings.Repeat("a", 64), strings.Repeat("z", 128), strings.Repeat("0", 130)} {
		clef := runClef(t, "--suppress-bootwarn", "attest", "--configdir", t.TempDir(), digest)
		clef.ExpectExit()
		if clef.Err == nil || !strings.Contains(clef.StderrText(), "expected one SHA3-512 digest") {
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
