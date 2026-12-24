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

package catalyst

import (
	"context"
	"math/big"
	"testing"

	"github.com/theQRL/go-qrl/beacon/engine"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/crypto"
	"github.com/theQRL/go-qrl/params"
)

func TestBuildBlockV1(t *testing.T) {
	genesis, blocks := generateChain(5)
	n, qrlservice := startQRLService(t, genesis, blocks)
	defer n.Close()

	parent := qrlservice.BlockChain().CurrentBlock()
	attrs := engine.PayloadAttributes{
		Timestamp:             parent.Time + 1,
		Random:                crypto.Keccak512Hash([]byte("test")),
		SuggestedFeeRecipient: parent.Coinbase,
		Withdrawals:           nil,
	}

	currentNonce, _ := qrlservice.APIBackend.GetPoolNonce(context.Background(), testAddr)
	tx, _ := types.SignTx(types.NewTx(&types.DynamicFeeTx{Nonce: currentNonce, To: &testAddr, Value: big.NewInt(1), Gas: params.TxGas, GasFeeCap: big.NewInt(params.InitialBaseFee * 2), GasTipCap: big.NewInt(params.InitialBaseFee * 2)}), types.NewZondSigner(qrlservice.BlockChain().Config().ChainID), testWallet)

	api := &testingAPI{qrl: qrlservice}

	t.Run("buildOnCurrentHead", func(t *testing.T) {
		envelope, err := api.BuildBlockV1(parent.Hash(), attrs, nil, nil)
		if err != nil {
			t.Fatalf("BuildBlockV1 failed: %v", err)
		}
		if envelope == nil || envelope.ExecutionPayload == nil {
			t.Fatal("expected non-nil envelope and payload")
		}
		payload := envelope.ExecutionPayload
		if payload.ParentHash != parent.Hash() {
			t.Errorf("parent hash mismatch: got %x want %x", payload.ParentHash, parent.Hash())
		}
		if payload.Number != parent.Number.Uint64()+1 {
			t.Errorf("block number mismatch: got %d want %d", payload.Number, parent.Number.Uint64()+1)
		}
		if payload.Timestamp != attrs.Timestamp {
			t.Errorf("timestamp mismatch: got %d want %d", payload.Timestamp, attrs.Timestamp)
		}
		if payload.FeeRecipient != attrs.SuggestedFeeRecipient {
			t.Errorf("fee recipient mismatch: got %x want %x", payload.FeeRecipient, attrs.SuggestedFeeRecipient)
		}
	})

	t.Run("wrongParentHash", func(t *testing.T) {
		wrongParent := common.Hash512{0x01}
		_, err := api.BuildBlockV1(wrongParent, attrs, nil, nil)
		if err == nil {
			t.Fatal("expected error when parentHash is not current head")
		}
		if err.Error() != "parentHash is not current head" {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("buildEmptyBlock", func(t *testing.T) {
		emptyTxs := []hexutil.Bytes{}
		envelope, err := api.BuildBlockV1(parent.Hash(), attrs, &emptyTxs, nil)
		if err != nil {
			t.Fatalf("BuildBlockV1 with empty txs failed: %v", err)
		}
		if envelope == nil || envelope.ExecutionPayload == nil {
			t.Fatal("expected non-nil envelope and payload")
		}
		if len(envelope.ExecutionPayload.Transactions) != 0 {
			t.Errorf("expected empty block, got %d transactions", len(envelope.ExecutionPayload.Transactions))
		}
	})

	t.Run("buildBlockWithTransactions", func(t *testing.T) {
		enc, _ := tx.MarshalBinary()
		txs := []hexutil.Bytes{enc}
		envelope, err := api.BuildBlockV1(parent.Hash(), attrs, &txs, nil)
		if err != nil {
			t.Fatalf("BuildBlockV1 with transaction failed: %v", err)
		}
		if len(envelope.ExecutionPayload.Transactions) != 1 {
			t.Errorf("expected 1 transaction, got %d", len(envelope.ExecutionPayload.Transactions))
		}
	})

	t.Run("buildBlockWithTransactionsFromTxPool", func(t *testing.T) {
		qrlservice.TxPool().Add([]*types.Transaction{tx}, false, true)
		envelope, err := api.BuildBlockV1(parent.Hash(), attrs, nil, nil)
		if err != nil {
			t.Fatalf("BuildBlockV1 with transaction failed: %v", err)
		}
		if len(envelope.ExecutionPayload.Transactions) != 1 {
			t.Errorf("expected 1 transaction, got %d", len(envelope.ExecutionPayload.Transactions))
		}
	})
}

func TestCommitBlockV1(t *testing.T) {
	genesis, blocks := generateChain(5)
	n, qrlservice := startQRLService(t, genesis, blocks)
	defer n.Close()

	api := &testingAPI{qrl: qrlservice}
	ctx := context.Background()

	nextAttrs := func() engine.PayloadAttributes {
		head := qrlservice.BlockChain().CurrentBlock()
		return engine.PayloadAttributes{
			Timestamp:             head.Time + 1,
			Random:                crypto.Keccak512Hash([]byte("commit-test")),
			SuggestedFeeRecipient: head.Coinbase,
		}
	}

	t.Run("commitEmptyBlock", func(t *testing.T) {
		parent := qrlservice.BlockChain().CurrentBlock()
		emptyTxs := []hexutil.Bytes{}
		hash, err := api.CommitBlockV1(ctx, nextAttrs(), &emptyTxs, nil)
		if err != nil {
			t.Fatalf("CommitBlockV1 failed: %v", err)
		}
		head := qrlservice.BlockChain().CurrentBlock()
		if head.Hash() != hash {
			t.Errorf("head hash mismatch: got %x want %x", head.Hash(), hash)
		}
		if head.Number.Uint64() != parent.Number.Uint64()+1 {
			t.Errorf("head number mismatch: got %d want %d", head.Number.Uint64(), parent.Number.Uint64()+1)
		}
		block := qrlservice.BlockChain().GetBlockByHash(hash)
		if block == nil {
			t.Fatal("committed block not found in chain")
		}
		if len(block.Transactions()) != 0 {
			t.Errorf("expected empty block, got %d transactions", len(block.Transactions()))
		}
	})

	t.Run("commitBlockWithTransactions", func(t *testing.T) {
		parent := qrlservice.BlockChain().CurrentBlock()
		nonce, _ := qrlservice.APIBackend.GetPoolNonce(ctx, testAddr)
		tx, _ := types.SignTx(types.NewTx(&types.DynamicFeeTx{Nonce: nonce, To: &testAddr, Value: big.NewInt(1), Gas: params.TxGas, GasFeeCap: big.NewInt(params.InitialBaseFee * 2), GasTipCap: big.NewInt(params.InitialBaseFee * 2)}), types.NewZondSigner(qrlservice.BlockChain().Config().ChainID), testWallet)
		enc, _ := tx.MarshalBinary()
		txs := []hexutil.Bytes{enc}

		hash, err := api.CommitBlockV1(ctx, nextAttrs(), &txs, nil)
		if err != nil {
			t.Fatalf("CommitBlockV1 failed: %v", err)
		}
		head := qrlservice.BlockChain().CurrentBlock()
		if head.Hash() != hash {
			t.Errorf("head hash mismatch: got %x want %x", head.Hash(), hash)
		}
		if head.Number.Uint64() != parent.Number.Uint64()+1 {
			t.Errorf("head number mismatch: got %d want %d", head.Number.Uint64(), parent.Number.Uint64()+1)
		}
		block := qrlservice.BlockChain().GetBlockByHash(hash)
		if block == nil {
			t.Fatal("committed block not found in chain")
		}
		if len(block.Transactions()) != 1 {
			t.Fatalf("expected 1 transaction, got %d", len(block.Transactions()))
		}
		if block.Transactions()[0].Hash() != tx.Hash() {
			t.Errorf("transaction hash mismatch: got %x want %x", block.Transactions()[0].Hash(), tx.Hash())
		}
	})

	t.Run("commitWithExtraData", func(t *testing.T) {
		extra := hexutil.Bytes([]byte("hello"))
		emptyTxs := []hexutil.Bytes{}
		hash, err := api.CommitBlockV1(ctx, nextAttrs(), &emptyTxs, &extra)
		if err != nil {
			t.Fatalf("CommitBlockV1 failed: %v", err)
		}
		block := qrlservice.BlockChain().GetBlockByHash(hash)
		if block == nil {
			t.Fatal("committed block not found in chain")
		}
		if string(block.Extra()) != "hello" {
			t.Errorf("extraData mismatch: got %q want %q", block.Extra(), "hello")
		}
	})
}
