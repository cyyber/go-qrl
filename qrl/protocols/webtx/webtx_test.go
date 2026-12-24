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

package webtx

import (
	"math/big"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/txpool"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/crypto/pqcrypto/wallet"
	"github.com/theQRL/go-qrl/p2p"
	"github.com/theQRL/go-qrl/params"
)

// stubTxPool records submitted transactions and returns err for each of them.
// Only Add is exercised by the browser tx subprotocol.
type stubTxPool struct {
	added []*types.Transaction
	err   error
}

func (s *stubTxPool) Add(txs []*types.Transaction, sync bool) []error {
	s.added = append(s.added, txs...)
	errs := make([]error, len(txs))
	for i := range errs {
		errs[i] = s.err
	}
	return errs
}

func TestBrowserTxSubprotocol(t *testing.T) {
	key, _ := wallet.Generate(wallet.ML_DSA_87)
	signer := types.NewZondSigner(big.NewInt(1))
	tx, err := types.SignTx(types.NewTx(&types.DynamicFeeTx{To: &common.Address{1}, Value: big.NewInt(0), Gas: params.TxGas, GasFeeCap: big.NewInt(1)}), signer, key)
	if err != nil {
		t.Fatal(err)
	}

	pool := &stubTxPool{}
	proto := NewProtocol(pool)
	if !proto.AllowBrowser {
		t.Fatal("browser tx protocol must set AllowBrowser")
	}

	app, srv := p2p.MsgPipe()
	defer app.Close()
	runErr := make(chan error, 1)
	go func() { runErr <- proto.Run(nil, srv) }()

	var packet TxSubmit
	if err := packet.Append(tx); err != nil {
		t.Fatal(err)
	}
	if err := p2p.Send(app, txSubmitMsg, packet); err != nil {
		t.Fatal(err)
	}
	msg, err := app.ReadMsg()
	if err != nil {
		t.Fatal(err)
	}
	if msg.Code != txResultMsg {
		t.Fatalf("got reply code %d, want %d", msg.Code, txResultMsg)
	}
	var results []TxResult
	if err := msg.Decode(&results); err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if results[0].Result != txResultOK {
		t.Fatalf("got result %d, want %d", results[0].Result, txResultOK)
	}
	if len(pool.added) != 1 || pool.added[0].Hash() != tx.Hash() {
		t.Fatal("transaction was not added to the pool")
	}
	if err := <-runErr; err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
}

func TestBrowserTxSubprotocolInvalid(t *testing.T) {
	key, _ := wallet.Generate(wallet.ML_DSA_87)
	signer := types.NewZondSigner(big.NewInt(1))
	tx, err := types.SignTx(types.NewTx(&types.DynamicFeeTx{To: &common.Address{1}, Value: big.NewInt(0), Gas: params.TxGas, GasFeeCap: big.NewInt(1)}), signer, key)
	if err != nil {
		t.Fatal(err)
	}

	pool := &stubTxPool{err: txpool.ErrInvalidSender}
	proto := NewProtocol(pool)

	app, srv := p2p.MsgPipe()
	defer app.Close()
	runErr := make(chan error, 1)
	go func() { runErr <- proto.Run(nil, srv) }()

	var packet TxSubmit
	if err := packet.Append(tx); err != nil {
		t.Fatal(err)
	}
	if err := p2p.Send(app, txSubmitMsg, packet); err != nil {
		t.Fatal(err)
	}
	msg, err := app.ReadMsg()
	if err != nil {
		t.Fatal(err)
	}
	var results []TxResult
	if err := msg.Decode(&results); err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Result != txResultInvalidTx {
		t.Fatalf("got results %v, want [%d]", results, txResultInvalidTx)
	}
	if err := <-runErr; err != p2p.DiscSubprotocolError {
		t.Fatalf("Run returned %v, want %v", err, p2p.DiscSubprotocolError)
	}
}
