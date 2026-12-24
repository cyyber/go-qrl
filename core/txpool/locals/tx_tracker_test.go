// Copyright 2025 The go-ethereum Authors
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

package locals

import (
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/consensus/beacon"
	"github.com/theQRL/go-qrl/core"
	"github.com/theQRL/go-qrl/core/rawdb"
	"github.com/theQRL/go-qrl/core/txpool"
	"github.com/theQRL/go-qrl/core/txpool/legacypool"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/core/vm"
	"github.com/theQRL/go-qrl/crypto/pqcrypto"
	"github.com/theQRL/go-qrl/internal/testutil"
	"github.com/theQRL/go-qrl/params"
	"github.com/theQRL/go-qrl/qrldb"
)

var (
	key     = testutil.MustLoadAccount("alice").MustWallet()
	address = common.Address(key.GetAddress())
	funds   = big.NewInt(100000000000000000)
	gspec   = &core.Genesis{
		Config: params.TestChainConfig,
		Alloc: core.GenesisAlloc{
			address: {Balance: funds},
		},
		BaseFee: big.NewInt(params.InitialBaseFee),
	}
	signer = types.NewZondSigner(gspec.Config.ChainID)
)

type testEnv struct {
	chain   *core.BlockChain
	pool    *txpool.TxPool
	tracker *TxTracker
	genDb   qrldb.Database
}

func newTestEnv(t *testing.T, n int, gasTip uint64, journal string) *testEnv {
	genDb, blocks, _ := core.GenerateChainWithGenesis(gspec, beacon.NewFaker(), n, func(i int, gen *core.BlockGen) {
		tx, err := types.SignTx(types.NewTx(&types.DynamicFeeTx{Nonce: gen.TxNonce(address), To: &common.Address{0x00}, Value: big.NewInt(1000), Gas: params.TxGas, GasFeeCap: gen.BaseFee()}), signer, key)
		if err != nil {
			panic(err)
		}
		gen.AddTx(tx)
	})

	db := rawdb.NewMemoryDatabase()
	chain, _ := core.NewBlockChain(db, nil, gspec, beacon.NewFaker(), vm.Config{}, nil)

	legacyPool := legacypool.New(legacypool.DefaultConfig, chain)
	pool, err := txpool.New(new(big.Int).SetUint64(gasTip), chain, []txpool.SubPool{legacyPool})
	if err != nil {
		t.Fatalf("Failed to create tx pool: %v", err)
	}
	if n, err := chain.InsertChain(blocks); err != nil {
		t.Fatalf("Failed to process block %d: %v", n, err)
	}
	if err := pool.Sync(); err != nil {
		t.Fatalf("Failed to sync the txpool, %v", err)
	}
	return &testEnv{
		chain:   chain,
		pool:    pool,
		tracker: New(journal, time.Minute, gspec.Config, pool),
		genDb:   genDb,
	}
}

func (env *testEnv) close() {
	env.chain.Stop()
}

func (env *testEnv) setGasTip(gasTip uint64) {
	env.pool.SetGasTip(new(big.Int).SetUint64(gasTip))
}

func (env *testEnv) makeTx(nonce uint64, gasPrice *big.Int) *types.Transaction {
	if nonce == 0 {
		head := env.chain.CurrentHeader()
		state, _ := env.chain.StateAt(head.Root)
		nonce = state.GetNonce(address)
	}
	if gasPrice == nil {
		gasPrice = big.NewInt(params.Shor)
	}
	tx, _ := types.SignTx(types.NewTx(&types.DynamicFeeTx{Nonce: nonce, To: &common.Address{0x00}, Value: big.NewInt(1000), Gas: params.TxGas, GasTipCap: gasPrice, GasFeeCap: gasPrice}), signer, key)
	return tx
}

func (env *testEnv) makeTxs(n int) []*types.Transaction {
	head := env.chain.CurrentHeader()
	state, _ := env.chain.StateAt(head.Root)
	nonce := state.GetNonce(address)

	var txs []*types.Transaction
	for i := 0; i < n; i++ {
		tx, _ := types.SignTx(types.NewTx(&types.DynamicFeeTx{Nonce: nonce + uint64(i), To: &common.Address{0x00}, Value: big.NewInt(1000), Gas: params.TxGas, GasTipCap: big.NewInt(params.Shor), GasFeeCap: big.NewInt(params.Shor)}), signer, key)
		txs = append(txs, tx)
	}
	return txs
}

func (env *testEnv) commit() {
	head := env.chain.CurrentBlock()
	block := env.chain.GetBlock(head.Hash(), head.Number.Uint64())
	blocks, _ := core.GenerateChain(env.chain.Config(), block, beacon.NewFaker(), env.genDb, 1, func(i int, gen *core.BlockGen) {
		tx, err := types.SignTx(types.NewTx(&types.DynamicFeeTx{Nonce: gen.TxNonce(address), To: &common.Address{0x00}, Value: big.NewInt(1000), Gas: params.TxGas, GasFeeCap: gen.BaseFee()}), signer, key)
		if err != nil {
			panic(err)
		}
		gen.AddTx(tx)
	})
	env.chain.InsertChain(blocks)
	if err := env.pool.Sync(); err != nil {
		panic(err)
	}
}

func TestRejectInvalids(t *testing.T) {
	env := newTestEnv(t, 10, 0, "")
	defer env.close()

	var cases = []struct {
		gasTip uint64
		tx     *types.Transaction
		expErr error
		commit bool
	}{
		{
			tx:     env.makeTx(5, nil), // stale
			expErr: core.ErrNonceTooLow,
		},
		{
			tx:     env.makeTx(11, nil), // future transaction
			expErr: nil,
		},
		{
			gasTip: params.Shor,
			tx:     env.makeTx(0, new(big.Int).SetUint64(params.Shor/2)), // low price
			expErr: txpool.ErrUnderpriced,
		},
		{
			tx:     types.NewTx(&types.DynamicFeeTx{ChainID: gspec.Config.ChainID, Nonce: 10, To: &common.Address{0x00}, Value: big.NewInt(1000), Gas: params.TxGas, GasTipCap: big.NewInt(params.Shor), GasFeeCap: big.NewInt(params.Shor), Descriptor: key.GetDescriptor(), PublicKey: key.GetPK()}), // invalid signature
			expErr: pqcrypto.ErrBadSignature,
		},
		{
			commit: true,
			tx:     env.makeTx(10, nil), // stale
			expErr: core.ErrNonceTooLow,
		},
		{
			tx:     env.makeTx(11, nil),
			expErr: nil,
		},
	}
	for i, c := range cases {
		if c.gasTip != 0 {
			env.setGasTip(c.gasTip)
		}
		if c.commit {
			env.commit()
		}
		gotErr := env.tracker.Track(c.tx)
		if c.expErr == nil && gotErr != nil {
			t.Fatalf("%d, unexpected error: %v", i, gotErr)
		}
		if c.expErr != nil && !errors.Is(gotErr, c.expErr) {
			t.Fatalf("%d, unexpected error, want: %v, got: %v", i, c.expErr, gotErr)
		}
	}
}

func TestResubmit(t *testing.T) {
	env := newTestEnv(t, 10, 0, "")
	defer env.close()

	txs := env.makeTxs(10)
	txsA := txs[:len(txs)/2]
	txsB := txs[len(txs)/2:]
	env.pool.Add(txsA, true)
	pending, queued := env.pool.ContentFrom(address)
	if len(pending) != len(txsA) || len(queued) != 0 {
		t.Fatalf("Unexpected txpool content: %d, %d", len(pending), len(queued))
	}
	env.tracker.TrackAll(txs)

	resubmit, all := env.tracker.recheck(true)
	if len(resubmit) != len(txsB) {
		t.Fatalf("Unexpected transactions to resubmit, got: %d, want: %d", len(resubmit), len(txsB))
	}
	if len(all) == 0 || len(all[address]) == 0 {
		t.Fatalf("Unexpected transactions being tracked, got: %d, want: %d", 0, len(txs))
	}
	if len(all[address]) != len(txs) {
		t.Fatalf("Unexpected transactions being tracked, got: %d, want: %d", len(all[address]), len(txs))
	}
}
