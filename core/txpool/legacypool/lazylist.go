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

package legacypool

import (
	"math/big"

	"github.com/holiman/uint256"
	"github.com/theQRL/go-qrl/core/txpool"
	"github.com/theQRL/go-qrl/core/types"
)

// lazyList caches an account's nonce-sorted transactions in the form Pending
// returns them, with the fee caps its filter reads decoded once.
type lazyList struct {
	txs  []*txpool.LazyTransaction
	fees []lazyFees // the fee caps of txs[i]
}

type lazyFees struct {
	feeCap, tipCap uint256.Int
}

func newLazyList(pool txpool.LazyResolver, txs types.Transactions) *lazyList {
	l := &lazyList{
		txs:  make([]*txpool.LazyTransaction, len(txs)),
		fees: make([]lazyFees, len(txs)),
	}
	backing := make([]txpool.LazyTransaction, len(txs))
	for i, tx := range txs {
		l.fees[i] = feesOf(tx)
		backing[i] = txpool.LazyTransaction{
			Pool:      pool,
			Hash:      tx.Hash(),
			Tx:        tx,
			Time:      tx.Time(),
			GasFeeCap: tx.GasFeeCap(),
			GasTipCap: tx.GasTipCap(),
			Gas:       tx.Gas(),
		}
		l.txs[i] = &backing[i]
	}
	return l
}

func feesOf(tx *types.Transaction) lazyFees {
	feeCap, feeOverflow := tx.GasFeeCapUint256()
	tipCap, tipOverflow := tx.GasTipCapUint256()
	if feeOverflow || tipOverflow {
		panic("fee cap overflows uint256")
	}
	return lazyFees{feeCap: feeCap, tipCap: tipCap}
}

// slice returns the transactions at positions [from, to), sharing l's arrays.
func (l *lazyList) slice(from, to int) *lazyList {
	return &lazyList{txs: l.txs[from:to], fees: l.fees[from:to]}
}

// pending returns how many of the leading transactions pass filter's minimum
// tip.
func (l *lazyList) pending(filter txpool.PendingFilter) int {
	if filter.MinTip == nil {
		return len(l.fees)
	}
	for i := range l.fees {
		if !l.fees[i].passes(filter) {
			return i
		}
	}
	return len(l.fees)
}

// passes reports whether the transaction passes filter's minimum tip.
func (f *lazyFees) passes(filter txpool.PendingFilter) bool {
	return filter.MinTip == nil || f.tipCmp(filter.MinTip, filter.BaseFee) >= 0
}

// tipCmp compares the tip the transaction pays at baseFee, min(tipCap,
// feeCap-baseFee), with tip, as EffectiveGasTipIntCmp does: a fee cap below the
// base fee pays a negative tip, below any tip.
func (f *lazyFees) tipCmp(tip, baseFee *big.Int) int {
	var minTip, base, paid uint256.Int
	if overflow := minTip.SetFromBig(tip); overflow {
		return -1
	}
	if baseFee == nil {
		return f.tipCap.Cmp(&minTip)
	}
	if overflow := base.SetFromBig(baseFee); overflow || f.feeCap.Lt(&base) {
		return -1
	}
	paid.Sub(&f.feeCap, &base)
	if f.tipCap.Lt(&paid) {
		paid = f.tipCap
	}
	return paid.Cmp(&minTip)
}
