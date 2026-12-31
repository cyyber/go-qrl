// Copyright 2026 The go-qrl Authors
// This file is part of the go-qrl library.

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"testing"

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
		signed:   []string{"./testdata/1/signed_txs.json"},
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
// The inputs that are derived from nothing in the testdata stay as they are:
// the alloc, env, header and withdrawals files, the transactions with seeds,
// and the signed transactions of testdata/17, 20, 27 and 30, which have no
// unsigned form here.
func TestRegenerateT8nFixtures(t *testing.T) {
	if os.Getenv("WRITE_FIXTURES") == "" {
		t.Skip("set WRITE_FIXTURES=1 to regenerate t8n fixtures")
	}
	// The signed transactions come first: expected outputs are derived from
	// them. The body that t8n writes doesn't serve for this, as it leaves out
	// the transactions that t8n rejects.
	for _, fixture := range signedTxsFixtures {
		txs := signTxs(t, fixture.unsigned)
		for _, file := range fixture.signed {
			if strings.HasSuffix(file, ".rlp") {
				writeFixture(t, file, signedTxsRLP(t, txs))
			} else {
				writeFixture(t, file, signedTxsJSON(t, txs))
			}
		}
	}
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

// signTxs signs the transactions of a file with seeds, as t8n does in the tests.
func signTxs(t *testing.T, file string) types.Transactions {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("could not read the transactions: %v", err)
	}
	var list []json.RawMessage
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatalf("%v: %v", file, err)
	}
	var (
		signer = types.NewZondSigner(big.NewInt(1)) // the default chain ID of t8n
		txs    = make(types.Transactions, len(list))
	)
	for i, enc := range list {
		var key struct {
			Seed string `json:"seed"`
		}
		if err := json.Unmarshal(enc, &key); err != nil {
			t.Fatalf("%v: transaction %d: %v", file, i, err)
		}
		w, err := wallet.RestoreFromSeedHex(key.Seed)
		if err != nil {
			t.Fatalf("%v: transaction %d: %v", file, i, err)
		}
		tx := new(types.Transaction)
		if err := json.Unmarshal(enc, tx); err != nil {
			t.Fatalf("%v: transaction %d: %v", file, i, err)
		}
		if txs[i], err = signTxDeterministic(tx, signer, w); err != nil {
			t.Fatalf("%v: transaction %d: %v", file, i, err)
		}
	}
	return txs
}

// signedTxsRLP returns the transactions as an RLP list, in the form of the body
// that t8n writes.
func signedTxsRLP(t *testing.T, txs types.Transactions) []byte {
	t.Helper()
	list, err := rlp.EncodeToBytes(txs)
	if err != nil {
		t.Fatal(err)
	}
	enc, err := json.Marshal(hexutil.Bytes(list))
	if err != nil {
		t.Fatal(err)
	}
	return enc
}

// signedTxsJSON returns the transactions in the JSON form that t8n reads. It
// adds the sender to each transaction. t8n ignores it, a tool that does not
// derive the sender from the public key needs it.
func signedTxsJSON(t *testing.T, txs types.Transactions) []byte {
	t.Helper()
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
