// Copyright 2023 The go-ethereum Authors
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
	"fmt"
	"math/big"
	"testing"
	"time"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/internal/testutil"
	"github.com/theQRL/go-qrl/miner"
	"github.com/theQRL/go-qrl/node"
	"github.com/theQRL/go-qrl/p2p"
	"github.com/theQRL/go-qrl/params"
	"github.com/theQRL/go-qrl/qrl"
	"github.com/theQRL/go-qrl/qrl/downloader"
	"github.com/theQRL/go-qrl/qrl/qrlconfig"
)

func startSimulatedBeaconQRLService(t *testing.T, genesis *core.Genesis, period uint64) (*node.Node, *qrl.QRL, *SimulatedBeacon) {
	t.Helper()

	n, err := node.New(&node.Config{
		P2P: p2p.Config{
			ListenAddr:  "127.0.0.1:0",
			NoDiscovery: true,
			MaxPeers:    0,
		},
	})
	if err != nil {
		t.Fatal("can't create node:", err)
	}

	qrlcfg := &qrlconfig.Config{Genesis: genesis, SyncMode: downloader.FullSync, TrieTimeout: time.Minute, TrieDirtyCache: 256, TrieCleanCache: 256, Miner: miner.DefaultConfig}
	qrlservice, err := qrl.New(n, qrlcfg)
	if err != nil {
		t.Fatal("can't create qrl service:", err)
	}

	simBeacon, err := NewSimulatedBeacon(period, common.Address{}, qrlservice)
	if err != nil {
		t.Fatal("can't create simulated beacon:", err)
	}

	n.RegisterLifecycle(simBeacon)

	if err := n.Start(); err != nil {
		t.Fatal("can't start node:", err)
	}

	qrlservice.SetSynced()
	return n, qrlservice, simBeacon
}

// send 20 transactions, >10 withdrawals and ensure they are included in order
// send enough transactions to fill multiple blocks
func TestSimulatedBeaconSendWithdrawals(t *testing.T) {
	var withdrawals []types.Withdrawal
	txs := make(map[common.Hash512]*types.Transaction)

	var (
		// testWallet is a wallet to use for funding a tester account.
		testWallet = testutil.MustLoadAccount("alice").MustWallet()

		// testAddr is the QRL address of the tester account.
		testAddr = testWallet.GetAddress()
	)

	// short period (1 second) for testing purposes
	var gasLimit uint64 = 10_000_000
	genesis := core.DeveloperGenesisBlock(gasLimit, testAddr)
	node, qrlService, mock := startSimulatedBeaconQRLService(t, genesis, 1)
	_ = mock
	defer node.Close()

	chainHeadCh := make(chan core.ChainHeadEvent, 10)
	subscription := qrlService.BlockChain().SubscribeChainHeadEvent(chainHeadCh)
	defer subscription.Unsubscribe()

	// generate some withdrawals
	for i := range 20 {
		withdrawals = append(withdrawals, types.Withdrawal{Index: uint64(i)})
		if err := mock.withdrawals.add(&withdrawals[i]); err != nil {
			t.Fatal("addWithdrawal failed", err)
		}
	}

	// generate a bunch of transactions
	signer := types.NewZondSigner(qrlService.BlockChain().Config().ChainID)
	tipCap := big.NewInt(params.Shor)
	feeCap := new(big.Int).Add(big.NewInt(params.InitialBaseFee), tipCap)
	for i := range 20 {
		tx, err := types.SignTx(types.NewTx(&types.DynamicFeeTx{Nonce: uint64(i), To: &common.Address{}, Value: big.NewInt(1000), Gas: params.TxGas, GasTipCap: tipCap, GasFeeCap: feeCap, Data: nil}), signer, testWallet)
		if err != nil {
			t.Fatalf("error signing transaction, err=%v", err)
		}
		txs[tx.Hash()] = tx

		if err := qrlService.APIBackend.SendTx(t.Context(), tx); err != nil {
			t.Fatal("SendTx failed", err)
		}
	}

	includedTxs := make(map[common.Hash512]struct{})
	var includedWithdrawals []uint64

	timer := time.NewTimer(30 * time.Second)
	for {
		select {
		case evt := <-chainHeadCh:
			for _, includedTx := range evt.Block.Transactions() {
				includedTxs[includedTx.Hash()] = struct{}{}
			}
			for _, includedWithdrawal := range evt.Block.Withdrawals() {
				includedWithdrawals = append(includedWithdrawals, includedWithdrawal.Index)
			}

			// ensure all withdrawals/txs included. this will at least take two blocks b/c number of withdrawals > 10
			if len(includedTxs) == len(txs) && len(includedWithdrawals) == len(withdrawals) {
				return
			}
		case <-timer.C:
			t.Fatal("timed out without including all withdrawals/txs")
		}
	}
}

// Tests that zero-period dev mode can handle a lot of simultaneous
// transactions/withdrawals
func TestOnDemandSpam(t *testing.T) {
	// This test is flaky, due to various causes, and the root cause is synchronicity.
	// We have optimistic timeouts here and there in the simulated becaon and the worker.
	// This test typically fails on 32-bit windows appveyor.
	t.Skip("flaky test")
	var (
		withdrawals     []types.Withdrawal
		txCount                = 20000
		wxCount                = 20
		testWallet             = testutil.MustLoadAccount("alice").MustWallet()
		testAddr               = testWallet.GetAddress()
		gasLimit        uint64 = 10_000_000
		genesis                = core.DeveloperGenesisBlock(gasLimit, testAddr)
		node, qrl, mock        = startSimulatedBeaconQRLService(t, genesis, 0)
		_                      = newSimulatedBeaconAPI(mock)
		signer                 = types.NewZondSigner(qrl.BlockChain().Config().ChainID)
		chainHeadCh            = make(chan core.ChainHeadEvent, 100)
		sub                    = qrl.BlockChain().SubscribeChainHeadEvent(chainHeadCh)
	)
	defer node.Close()
	defer sub.Unsubscribe()

	// generate some withdrawals
	for i := 0; i < wxCount; i++ {
		withdrawals = append(withdrawals, types.Withdrawal{Index: uint64(i)})
		if err := mock.withdrawals.add(&withdrawals[i]); err != nil {
			t.Fatal("addWithdrawal failed", err)
		}
	}

	// generate a bunch of transactions
	go func() {
		for i := 0; i < txCount; i++ {
			tx, err := types.SignTx(types.NewTx(&types.DynamicFeeTx{Nonce: uint64(i), To: &common.Address{byte(i), byte(1)}, Value: big.NewInt(1000), Gas: params.TxGas, GasTipCap: big.NewInt(params.Shor), GasFeeCap: big.NewInt(params.InitialBaseFee * 2)}), signer, testWallet)
			if err != nil {
				panic(fmt.Sprintf("error signing transaction: %v", err))
			}
			if err := qrl.TxPool().Add([]*types.Transaction{tx}, false)[0]; err != nil {
				panic(fmt.Sprintf("error adding txs to pool: %v", err))
			}
		}
	}()
	var (
		includedTxs int
		includedWxs int
		abort       = time.NewTimer(10 * time.Second)
	)
	defer abort.Stop()
	for {
		select {
		case evt := <-chainHeadCh:
			includedTxs += len(evt.Block.Transactions())
			includedWxs += len(evt.Block.Withdrawals())
			// ensure all withdrawals/txs included. this will take two blocks b/c number of withdrawals > 10
			if includedTxs == txCount && includedWxs == wxCount {
				return
			}
			abort.Reset(10 * time.Second)
		case <-abort.C:
			t.Fatalf("timed out without including all withdrawals/txs: have txs %d, want %d, have wxs %d, want %d",
				includedTxs, txCount, includedWxs, wxCount)
		}
	}
}
