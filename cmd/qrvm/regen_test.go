// Copyright 2026 The go-qrl Authors
// This file is part of the go-qrl library.

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/crypto/pqcrypto/wallet"
	"github.com/theQRL/go-qrl/internal/reexec"
	"github.com/theQRL/go-qrl/rlp"
)

// signedTxsFixtures are the transaction inputs that are the signed form of a
// transactions file with seeds, which is in the testdata as well. As for the
// tool, a .rlp file holds the transactions as an RLP list and any other file
// holds them as JSON.
//
// The JSON files serve tools that do not sign: they give each transaction with
// its signature, public key, hash and sender.
var signedTxsFixtures = []struct {
	unsigned string   // the transactions, with the seeds to sign them
	signed   []string // the files that hold their signed form
}{
	{
		unsigned: "./testdata/1/txs.json",
		signed:   []string{"./testdata/1/signed_txs.json", "./testdata/20/txs.rlp", "./testdata/27/txs.rlp"},
	},
	{
		unsigned: "./testdata/3/txs.json",
		signed:   []string{"./testdata/3/signed_txs.json"},
	},
	{
		unsigned: "./testdata/13/txs.json",
		signed:   []string{"./testdata/13/signed_txs.rlp", "./testdata/15/signed_txs.rlp"},
	},
	{
		unsigned: "./testdata/16/unsigned_txs.json",
		signed:   []string{"./testdata/16/signed_txs.rlp"},
	},
	{
		unsigned: "./testdata/24/txs.json",
		signed:   []string{"./testdata/24/signed_txs.json"},
	},
	{
		unsigned: "./testdata/25/txs.json",
		signed:   []string{"./testdata/25/signed_txs.json"},
	},
}

// TestRegenerateT8nFixtures rewrites the testdata of TestT8n, TestT9n and
// TestB11r that is derived from other testdata. Run it with
//
//	WRITE_FIXTURES=1 go test -run TestRegenerateT8nFixtures ./cmd/qrvm
//
// and review the diff. It runs the tool as the tests do, so the transactions
// are signed deterministically and a second run changes nothing.
//
// First it signs the transactions of signedTxsFixtures. Then it runs every
// case of the three tests that has an expected output, and writes what the
// tool printed as that expected output. It goes over the cases of the tests
// themselves, so a new case needs nothing here.
//
// The alloc, env, header and withdrawals files and the transactions with
// seeds stay as they are.
func TestRegenerateT8nFixtures(t *testing.T) {
	if os.Getenv("WRITE_FIXTURES") == "" {
		t.Skip("set WRITE_FIXTURES=1 to regenerate t8n fixtures")
	}
	// The signed transactions come first: expected outputs are derived from
	// them. t8n signs the transactions and writes all of them as the body,
	// also the ones it rejects, so the alloc and env it runs with only have to
	// be valid. Those of testdata/13 serve for every file.
	for _, fixture := range signedTxsFixtures {
		dir := t.TempDir()
		runQrvm(t, "t8n",
			"--input.alloc", "./testdata/13/alloc.json",
			"--input.env", "./testdata/13/env.json",
			"--input.txs", fixture.unsigned,
			"--state.fork", "Zond",
			"--output.basedir", dir,
			"--output.alloc", "",
			"--output.result", "",
			"--output.body", "signed_txs.rlp",
		)
		body, err := os.ReadFile(filepath.Join(dir, "signed_txs.rlp"))
		if err != nil {
			t.Fatalf("%v: could not read the signed transactions: %v", fixture.unsigned, err)
		}
		for _, file := range fixture.signed {
			if strings.HasSuffix(file, ".rlp") {
				writeFixture(t, file, body)
			} else {
				writeFixture(t, file, signedTxsJSON(t, body))
			}
		}
	}
	writeOverflowTransactions(t)
	// The expected outputs.
	type expectedOutput struct {
		file string
		args []string
	}
	var outputs []expectedOutput
	add := func(base, expOut string, args []string) {
		if expOut != "" {
			outputs = append(outputs, expectedOutput{fmt.Sprintf("%v/%v", base, expOut), args})
		}
	}
	for _, tc := range t8nTestCases {
		add(tc.base, tc.expOut, tc.args())
	}
	for _, tc := range t9nTestCases {
		add(tc.base, tc.expOut, tc.args())
	}
	for _, tc := range b11rTestCases {
		add(tc.base, tc.expOut, tc.args())
	}
	for _, output := range outputs {
		writeFixture(t, output.file, runQrvm(t, output.args...))
	}
}

// The JSON transaction decoder rejects numbers above 256 bits. Build the
// boundary cases directly so t9n checks their values after signature validation.
func writeOverflowTransactions(t *testing.T) {
	t.Helper()
	// Same test wallet as testdata/13.
	w, err := wallet.RestoreFromSeedHex("0x01000041f6e321b31e72173f8ff2e292359e1862f24fba42fe6f97efaf641980eff29862f24fba42fe6f97efaf641980eff298")
	if err != nil {
		t.Fatal(err)
	}
	to := common.BytesToAddress(bytes.Repeat([]byte{0x11}, common.AddressLength))
	one, overflow := big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), 256)
	var txs types.Transactions
	for i, pair := range [][2]*big.Int{{overflow, one}, {one, overflow}, {one, one}} {
		tx := types.NewTx(&types.DynamicFeeTx{
			ChainID: one, Nonce: uint64(i + 1), To: &to, Gas: 21000,
			Value: pair[0], GasFeeCap: pair[1], GasTipCap: one,
		})
		signed, err := signTxDeterministic(tx, types.NewZondSigner(one), w)
		if err != nil {
			t.Fatal(err)
		}
		txs = append(txs, signed)
	}
	body, err := rlp.EncodeToBytes(txs)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, "./testdata/17/signed_txs.rlp", []byte(fmt.Sprintf("%q", hexutil.Encode(body))))
}

// runQrvm runs the tool as the tests do, in a re-exec of the test binary, and
// returns what it printed. It fails the test if the tool fails.
func runQrvm(t *testing.T, args ...string) []byte {
	t.Helper()
	cmd := exec.Cmd{
		Path: reexec.Self(),
		Args: append([]string{"qrvm-test"}, args...),
	}
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			t.Fatalf("qrvm %v: %v\n%s", args, err, exitErr.Stderr)
		}
		t.Fatalf("qrvm %v: %v", args, err)
	}
	return out
}

// signedTxsJSON returns the transactions of a body that t8n wrote, in the JSON
// form that t8n reads. It adds the sender to each transaction. t8n ignores it,
// a tool that does not derive the sender from the public key needs it.
func signedTxsJSON(t *testing.T, body []byte) []byte {
	t.Helper()
	var list hexutil.Bytes
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatalf("could not read the signed transactions: %v", err)
	}
	var txs types.Transactions
	if err := rlp.DecodeBytes(list, &txs); err != nil {
		t.Fatalf("could not decode the signed transactions: %v", err)
	}
	out := make([]map[string]any, len(txs))
	for i, tx := range txs {
		enc, err := tx.MarshalJSON()
		if err != nil {
			t.Fatalf("transaction %d: %v", i, err)
		}
		if err := json.Unmarshal(enc, &out[i]); err != nil {
			t.Fatalf("transaction %d: %v", i, err)
		}
		sender, err := types.Sender(types.NewZondSigner(tx.ChainId()), tx)
		if err != nil {
			t.Fatalf("transaction %d: %v", i, err)
		}
		out[i]["sender"] = sender
	}
	enc, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(enc, '\n')
}

func writeFixture(t *testing.T, file string, data []byte) {
	t.Helper()
	if err := os.WriteFile(file, data, 0644); err != nil {
		t.Fatalf("could not write %v: %v", file, err)
	}
	t.Logf("wrote %v", file)
}
