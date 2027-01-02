package qrl

import (
	"context"
	"math/big"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/consensus/beacon"
	"github.com/theQRL/go-qrl/core"
	"github.com/theQRL/go-qrl/core/rawdb"
	"github.com/theQRL/go-qrl/core/txpool"
	"github.com/theQRL/go-qrl/core/txpool/legacypool"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/core/vm"
	"github.com/theQRL/go-qrl/internal/testutil"
	"github.com/theQRL/go-qrl/params"
)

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
