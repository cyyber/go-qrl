package qrl

import (
	"context"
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
	"github.com/theQRL/go-qrl/core/txpool/locals"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/core/vm"
	"github.com/theQRL/go-qrl/crypto/pqcrypto/wallet"
	"github.com/theQRL/go-qrl/internal/testutil"
	"github.com/theQRL/go-qrl/params"
	"github.com/theQRL/go-qrl/qrl/qrlconfig"
)

var (
	key     = testutil.MustLoadAccount("alice").MustWallet()
	address = common.Address(key.GetAddress())
	funds   = new(big.Int).Mul(big.NewInt(1000), big.NewInt(params.Quanta))
	gspec   = &core.Genesis{
		Config: params.TestChainConfig,
		Alloc: core.GenesisAlloc{
			address: {Balance: funds},
		},
		BaseFee: big.NewInt(params.InitialBaseFee),
	}
	signer = types.NewZondSigner(gspec.Config.ChainID)
)

func initBackend(withLocal bool, accounts []common.Address) *QRLAPIBackend {
	var (
		// Create a database pre-initialize with a genesis block
		db     = rawdb.NewMemoryDatabase()
		engine = beacon.NewFaker()
	)
	chain, _ := core.NewBlockChain(db, nil, gspec, engine, vm.Config{}, nil)

	txconfig := legacypool.DefaultConfig
	txconfig.Journal = "" // Don't litter the disk with test journals
	txconfig.Locals = accounts

	// Two transactions fill the pool
	txconfig.AccountSlots = 1
	txconfig.GlobalSlots = 1
	txconfig.AccountQueue = 1
	txconfig.GlobalQueue = 1

	legacyPool := legacypool.New(txconfig, chain)
	txpool, _ := txpool.New(new(big.Int).SetUint64(txconfig.PriceLimit), chain, []txpool.SubPool{legacyPool})

	qrl := &QRL{
		config:     &qrlconfig.Config{TxPool: txconfig},
		blockchain: chain,
		txPool:     txpool,
	}
	if withLocal {
		qrl.localTxTracker = locals.New("", time.Minute, gspec.Config, txpool)
	}
	return &QRLAPIBackend{
		qrl: qrl,
	}
}

func makeTx(nonce uint64, gasPrice *big.Int, amount *big.Int, key wallet.Wallet) *types.Transaction {
	if gasPrice == nil {
		gasPrice = big.NewInt(params.Shor)
	}
	if amount == nil {
		amount = big.NewInt(1000)
	}
	tx, _ := types.SignNewTx(key, signer, &types.DynamicFeeTx{
		ChainID:   gspec.Config.ChainID,
		Nonce:     nonce,
		GasTipCap: gasPrice,
		GasFeeCap: gasPrice,
		Gas:       params.TxGas,
		To:        &common.Address{0x00},
		Value:     amount,
	})
	return tx
}

func TestSendTx(t *testing.T) {
	testSendTx(t, false, nil)
	testSendTx(t, true, nil)
	testSendTx(t, true, []common.Address{address})
}

func testSendTx(t *testing.T, withLocal bool, accounts []common.Address) {
	b := initBackend(withLocal, accounts)

	// Fill the pool with an executable and a nonce-gapped transaction
	for _, nonce := range []uint64{0, 2} {
		if err := b.SendTx(context.Background(), makeTx(nonce, nil, nil, key)); err != nil {
			t.Fatalf("Unexpected error sending tx: %v", err)
		}
	}
	err := b.SendTx(context.Background(), makeTx(1, nil, nil, key))

	if withLocal && len(accounts) > 0 {
		if err != nil {
			t.Fatalf("Unexpected error sending tx: %v", err)
		}
	} else {
		if !errors.Is(err, txpool.ErrUnderpriced) {
			t.Fatalf("Unexpected error, want: %v, got: %v", txpool.ErrUnderpriced, err)
		}
	}
}

func TestSendTxEnforcesRemotePoolLimits(t *testing.T) {
	w := testutil.MustLoadAccount("alice").MustWallet()
	sender := w.GetAddress()
	to := common.MustParseAddress("Q00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000999")

	db := rawdb.NewMemoryDatabase()
	defer db.Close()

	gspec := &core.Genesis{
		Config: params.TestChainConfig,
		Alloc: core.GenesisAlloc{
			sender: {Balance: new(big.Int).Mul(big.NewInt(1000), big.NewInt(params.Quanta))},
		},
		BaseFee: big.NewInt(params.InitialBaseFee),
	}
	bc, err := core.NewBlockChain(db, nil, gspec, beacon.NewFaker(), vm.Config{}, nil)
	if err != nil {
		t.Fatalf("failed to create blockchain: %v", err)
	}
	defer bc.Stop()

	cfg := legacypool.DefaultConfig
	cfg.Journal = ""
	cfg.AccountSlots = 2
	cfg.GlobalSlots = 4
	cfg.AccountQueue = 2
	cfg.GlobalQueue = 4
	legacyPool := legacypool.New(cfg, bc)
	pool, err := txpool.New(new(big.Int).SetUint64(cfg.PriceLimit), bc, []txpool.SubPool{legacyPool})
	if err != nil {
		t.Fatalf("failed to create txpool: %v", err)
	}
	defer pool.Close()

	backend := &QRLAPIBackend{
		qrl: &QRL{blockchain: bc, txPool: pool},
	}
	signer := types.NewZondSigner(gspec.Config.ChainID)

	// Send 6 future-nonce transactions (nonce gap starting at 5) via RPC SendTx.
	// That is fewer than the pool's 8 global slots, so every submission must be
	// accepted. Because SendTx does not auto-promote callers to local accounts,
	// AccountQueue=2 must then cut this sender's queue down to exactly two.
	for i := uint64(0); i < 6; i++ {
		tx, err := types.SignNewTx(w, signer, &types.DynamicFeeTx{
			ChainID:   gspec.Config.ChainID,
			Nonce:     5 + i,
			GasTipCap: big.NewInt(1e9),
			GasFeeCap: big.NewInt(2e9),
			Gas:       21000,
			To:        &to,
			Value:     big.NewInt(1),
		})
		if err != nil {
			t.Fatalf("sign tx %d: %v", i, err)
		}
		if err := backend.SendTx(context.Background(), tx); err != nil {
			t.Fatalf("SendTx %d failed: %v", i, err)
		}
	}
	// Trigger pool maintenance so queued truncation runs deterministically.
	pool.Sync()

	_, queued := pool.Stats()
	if uint64(queued) != cfg.AccountQueue {
		t.Fatalf("expected RPC sender to keep exactly AccountQueue=%d queued txs, got %d", cfg.AccountQueue, queued)
	}
}
