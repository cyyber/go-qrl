package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/theQRL/go-qrl/crypto"
	"github.com/theQRL/go-qrl/log"
	"github.com/theQRL/go-qrl/signer/core"
	"github.com/theQRL/go-qrl/signer/storage"
	"github.com/urfave/cli/v2"
)

var errVaultMigrationRequired = errors.New("Keccak-512 vault found, stop Clef and run 'clef migrate-vault' with the same --configdir and --signersecret settings")

func vaultPath(configDir string, seed []byte) string {
	return filepath.Join(configDir, hex.EncodeToString(crypto.SHA3_512([]byte("vault"), seed)))
}

func legacyVaultPath(configDir string, seed []byte) string {
	return filepath.Join(configDir, hex.EncodeToString(crypto.Keccak512([]byte("vault"), seed)))
}

func vaultKey(seed []byte, name string) [32]byte {
	return [32]byte(crypto.SHA3_512([]byte(name), seed))
}

func vaultStorage(configDir string, seed []byte, name string) *storage.AESEncryptedStorage {
	key := vaultKey(seed, name)
	return storage.NewAESEncryptedStorage(filepath.Join(vaultPath(configDir, seed), name+".json"), key[:])
}

func openVault(ctx *cli.Context, ui core.UIClientAPI) ([]byte, error) {
	seed, err := readMasterKey(ctx, ui)
	if err != nil {
		return nil, err
	}
	dir := ctx.String(configdirFlag.Name)
	path := vaultPath(dir, seed)
	if info, err := os.Lstat(path); err == nil {
		if !info.IsDir() {
			return nil, fmt.Errorf("invalid vault directory %q", path)
		}
		return seed, nil
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	// Never silently reset a legacy vault's credentials or rule state.
	if _, err := os.Lstat(legacyVaultPath(dir, seed)); err == nil {
		return nil, errVaultMigrationRequired
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if err := os.Mkdir(path, 0700); err != nil {
		return nil, err
	}
	return seed, nil
}

func migrateVault(ctx *cli.Context) error {
	if ctx.NArg() != 0 {
		return errors.New("migrate-vault takes no arguments")
	}
	if err := initialize(ctx); err != nil {
		return err
	}
	seed, err := readMasterKey(ctx, nil)
	if err != nil {
		return err
	}
	defer clear(seed)
	if err := migrateVaultFiles(ctx.String(configdirFlag.Name), seed); err != nil {
		return err
	}
	log.Info("Migrated vault to SHA3-512, original vault preserved")
	return nil
}

func migrateVaultFiles(dir string, seed []byte) error {
	src, dst := legacyVaultPath(dir, seed), vaultPath(dir, seed)
	if _, err := os.Lstat(dst); err == nil {
		return errors.New("SHA3-512 vault already exists, refusing to overwrite it")
	} else if !os.IsNotExist(err) {
		return err
	}
	if info, err := os.Lstat(src); err != nil {
		return fmt.Errorf("cannot open Keccak-512 vault: %w", err)
	} else if !info.IsDir() {
		return errors.New("expected a Keccak-512 vault directory")
	}
	// Publish the whole vault in one rename, only after all stores succeeded.
	stage, err := os.MkdirTemp(dir, ".clef-migration-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for _, name := range []string{"credentials", "jsstorage", "config"} {
		file := name + ".json"
		path := filepath.Join(src, file)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue // Stores are created on first use.
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("expected a regular file for %s", file)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		oldKey := [32]byte(crypto.Keccak512([]byte(name), seed))
		updated, err := storage.ReencryptAESStorage(raw, oldKey, vaultKey(seed, name))
		if err != nil {
			return fmt.Errorf("cannot migrate %s: %w", file, err)
		}
		if err := os.WriteFile(filepath.Join(stage, file), updated, 0600); err != nil {
			return err
		}
	}
	return os.Rename(stage, dst)
}
