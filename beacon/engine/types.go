// Copyright 2022 The go-ethereum Authors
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

package engine

import (
	"fmt"
	"math/big"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/params"
	"github.com/theQRL/go-qrl/trie"
)

//go:generate go run github.com/fjl/gencodec -type PayloadAttributes -field-override payloadAttributesMarshaling -out gen_blockparams.go

// PayloadAttributes describes the environment context in which a block should
// be built.
type PayloadAttributes struct {
	Timestamp             uint64              `json:"timestamp"             gencodec:"required"`
	Random                common.Hash512      `json:"prevRandao"            gencodec:"required"`
	SuggestedFeeRecipient common.Address      `json:"suggestedFeeRecipient" gencodec:"required"`
	Withdrawals           []*types.Withdrawal `json:"withdrawals"`
}

// JSON type overrides for PayloadAttributes.
type payloadAttributesMarshaling struct {
	Timestamp hexutil.Uint64
}

//go:generate go run github.com/fjl/gencodec -type ExecutableData -field-override executableDataMarshaling -out gen_ed.go

// ExecutableData is the data necessary to execute an EL payload.
type ExecutableData struct {
	ParentHash    common.Hash512      `json:"parentHash"    gencodec:"required"`
	FeeRecipient  common.Address      `json:"feeRecipient"  gencodec:"required"`
	StateRoot     common.Hash512      `json:"stateRoot"     gencodec:"required"`
	ReceiptsRoot  common.Hash512      `json:"receiptsRoot"  gencodec:"required"`
	LogsBloom     []byte              `json:"logsBloom"     gencodec:"required"`
	Random        common.Hash512      `json:"prevRandao"    gencodec:"required"`
	Number        uint64              `json:"blockNumber"   gencodec:"required"`
	GasLimit      uint64              `json:"gasLimit"      gencodec:"required"`
	GasUsed       uint64              `json:"gasUsed"       gencodec:"required"`
	Timestamp     uint64              `json:"timestamp"     gencodec:"required"`
	ExtraData     []byte              `json:"extraData"     gencodec:"required"`
	BaseFeePerGas *big.Int            `json:"baseFeePerGas" gencodec:"required"`
	BlockHash     common.Hash512      `json:"blockHash"     gencodec:"required"`
	Transactions  [][]byte            `json:"transactions"  gencodec:"required"`
	Withdrawals   []*types.Withdrawal `json:"withdrawals"   gencodec:"required"`
}

// JSON type overrides for executableData.
type executableDataMarshaling struct {
	Number        hexutil.Uint64
	GasLimit      hexutil.Uint64
	GasUsed       hexutil.Uint64
	Timestamp     hexutil.Uint64
	BaseFeePerGas *hexutil.Big
	ExtraData     hexutil.Bytes
	LogsBloom     hexutil.Bytes
	Transactions  []hexutil.Bytes
}

//go:generate go run github.com/fjl/gencodec -type ExecutionPayloadEnvelope -field-override executionPayloadEnvelopeMarshaling -out gen_epe.go

type ExecutionPayloadEnvelope struct {
	ExecutionPayload *ExecutableData `json:"executionPayload"  gencodec:"required"`
	BlockValue       *big.Int        `json:"blockValue"  gencodec:"required"`
	Override         bool            `json:"shouldOverrideBuilder"`
}

// JSON type overrides for ExecutionPayloadEnvelope.
type executionPayloadEnvelopeMarshaling struct {
	BlockValue *hexutil.Big
}

type PayloadStatusV1 struct {
	Status          string          `json:"status"`
	LatestValidHash *common.Hash512 `json:"latestValidHash"`
	ValidationError *string         `json:"validationError"`
}

// PayloadID is an identifier of the payload build process
type PayloadID [8]byte

func (b PayloadID) String() string {
	return hexutil.Encode(b[:])
}

func (b PayloadID) MarshalText() ([]byte, error) {
	return hexutil.Bytes(b[:]).MarshalText()
}

func (b *PayloadID) UnmarshalText(input []byte) error {
	err := hexutil.UnmarshalFixedText("PayloadID", input, b[:])
	if err != nil {
		return fmt.Errorf("invalid payload id %q: %w", input, err)
	}
	return nil
}

type ForkChoiceResponse struct {
	PayloadStatus PayloadStatusV1 `json:"payloadStatus"`
	PayloadID     *PayloadID      `json:"payloadId"`
}

type ForkchoiceStateV1 struct {
	HeadBlockHash      common.Hash512 `json:"headBlockHash"`
	SafeBlockHash      common.Hash512 `json:"safeBlockHash"`
	FinalizedBlockHash common.Hash512 `json:"finalizedBlockHash"`
}

func encodeTransactions(txs []*types.Transaction) [][]byte {
	var enc = make([][]byte, len(txs))
	for i, tx := range txs {
		enc[i], _ = tx.MarshalBinary()
	}
	return enc
}

func DecodeTransactions(enc [][]byte) ([]*types.Transaction, error) {
	txs := make([]*types.Transaction, len(enc))
	workers := decodeWorkers(enc, runtime.GOMAXPROCS(0))
	if workers < 2 || !decodeParallel(enc, txs, workers) {
		// Decode serially, which also reports the lowest failing index if the
		// parallel decode found an invalid transaction.
		if err := decodeRange(enc, txs, 0, len(enc)); err != nil {
			return nil, err
		}
	}
	return txs, nil
}

// decodeParallel decodes enc into txs concurrently using the given number of
// workers. Rather than splitting enc into fixed contiguous ranges, which can
// load a worker unevenly when a few transactions are much larger than the rest,
// the workers pull transactions from a shared cursor: whoever finishes first
// takes the next transaction, so the work balances itself regardless of how
// transaction sizes are distributed. It reports whether every transaction
// decoded; on failure the caller re-decodes serially to report the lowest
// failing index.
func decodeParallel(enc [][]byte, txs []*types.Transaction, workers int) bool {
	var (
		cursor atomic.Int64
		failed atomic.Bool
		wg     sync.WaitGroup
	)
	for range workers {
		wg.Go(func() {
			for !failed.Load() {
				i := int(cursor.Add(1)) - 1
				if i >= len(enc) {
					return
				}
				var tx types.Transaction
				if tx.UnmarshalBinary(enc[i]) != nil {
					failed.Store(true)
					return
				}
				txs[i] = &tx
			}
		})
	}
	wg.Wait()
	return !failed.Load()
}

// decodeBatchSize is the fewest transactions worth handing to a decode worker.
const decodeBatchSize = 32

// decodeByteBatchSize is the fewest encoded bytes worth handing to a decode
// worker. Sizing the worker pool by total bytes as well as by transaction count
// keeps a block of a few very large transactions (large calldata or many
// EIP-7702 authorizations) from being decoded on a single worker.
const decodeByteBatchSize = 256 * 1024

// decodeWorkers sizes the transaction-decode worker pool from both the number of
// transactions and their total encoded size, bounded by maxProcs. Transaction
// count alone understates the work for a block of a few very large transactions,
// which would otherwise decode serially. Total bytes is only a coarse proxy for
// decode cost (calldata is barely more than a copy, whereas e.g. EIP-7702
// authorization tuples cost far more per byte), so it is used only to decide
// whether a block is worth parallelizing; decodeParallel balances the actual
// per-worker load with a shared cursor, so misjudging the cost here changes only
// how many workers start, never how evenly the work is shared.
func decodeWorkers(enc [][]byte, maxProcs int) int {
	var totalBytes int
	for _, e := range enc {
		totalBytes += len(e)
	}
	// Never use more workers than there are transactions: a single large
	// transaction cannot be decoded in parallel, so extra workers would only add
	// scheduling overhead. For a block below both thresholds this returns < 2 and
	// the caller decodes serially, exactly as before this byte-based sizing.
	return min(maxProcs, len(enc), max(len(enc)/decodeBatchSize, totalBytes/decodeByteBatchSize))
}

// decodeRange decodes enc[from:to] into txs.
func decodeRange(enc [][]byte, txs []*types.Transaction, from, to int) error {
	for i := from; i < to; i++ {
		var tx types.Transaction
		if err := tx.UnmarshalBinary(enc[i]); err != nil {
			return fmt.Errorf("invalid transaction %d: %v", i, err)
		}
		txs[i] = &tx
	}
	return nil
}

// ExecutableDataToBlock constructs a block from executable data.
// It verifies that the following fields:
//
//	len(extraData) <= 32
//
// and that the blockhash of the constructed block matches the parameters.
func ExecutableDataToBlock(data ExecutableData) (*types.Block, error) {
	txs, err := DecodeTransactions(data.Transactions)
	if err != nil {
		return nil, err
	}
	return ExecutableDataToBlockWithTxs(data, txs)
}

// ExecutableDataToBlockWithTxs is ExecutableDataToBlock for callers that already
// decoded data.Transactions with DecodeTransactions.
func ExecutableDataToBlockWithTxs(data ExecutableData, txs []*types.Transaction) (*types.Block, error) {
	block, err := executableDataToBlock(data, txs)
	if err != nil {
		return nil, err
	}
	if block.Hash() != data.BlockHash {
		return nil, fmt.Errorf("blockhash mismatch, want %x, got %x", data.BlockHash, block.Hash())
	}
	return block, nil
}

// ExecutableDataToBlockNoHash is analogous to ExecutableDataToBlock, but is used
// for stateless execution, so it skips checking if the executable data hashes to
// the requested hash (stateless has to *compute* the root hash, it's not given).
func ExecutableDataToBlockNoHash(data ExecutableData) (*types.Block, error) {
	txs, err := DecodeTransactions(data.Transactions)
	if err != nil {
		return nil, err
	}
	return executableDataToBlock(data, txs)
}

// executableDataToBlock assembles the block without checking the block hash.
func executableDataToBlock(data ExecutableData, txs []*types.Transaction) (*types.Block, error) {
	if len(data.ExtraData) > int(params.MaximumExtraDataSize) {
		return nil, fmt.Errorf("invalid extradata length: %v", len(data.ExtraData))
	}
	if len(data.LogsBloom) != 256 {
		return nil, fmt.Errorf("invalid logsBloom length: %v", len(data.LogsBloom))
	}
	// Check that baseFeePerGas is not negative or too big
	if data.BaseFeePerGas != nil && (data.BaseFeePerGas.Sign() == -1 || data.BaseFeePerGas.BitLen() > 256) {
		return nil, fmt.Errorf("invalid baseFeePerGas: %v", data.BaseFeePerGas)
	}
	for i, w := range data.Withdrawals {
		if w == nil {
			return nil, fmt.Errorf("nil withdrawal at index %d", i)
		}
	}
	header := &types.Header{
		ParentHash:  data.ParentHash,
		Coinbase:    data.FeeRecipient,
		Root:        data.StateRoot,
		ReceiptHash: data.ReceiptsRoot,
		Bloom:       types.BytesToBloom(data.LogsBloom),
		Number:      new(big.Int).SetUint64(data.Number),
		GasLimit:    data.GasLimit,
		GasUsed:     data.GasUsed,
		Time:        data.Timestamp,
		BaseFee:     data.BaseFeePerGas,
		Extra:       data.ExtraData,
		Random:      data.Random,
	}
	// The transaction and withdrawal roots are derived from the body.
	body := types.Body{Transactions: txs, Withdrawals: data.Withdrawals}
	return types.NewBlockFromBody(header, body, trie.NewStackTrie(nil)), nil
}

// BlockToExecutableData constructs the ExecutableData structure by filling the
// fields from the given block.
func BlockToExecutableData(block *types.Block, fees *big.Int) *ExecutionPayloadEnvelope {
	data := &ExecutableData{
		BlockHash:     block.Hash(),
		ParentHash:    block.ParentHash(),
		FeeRecipient:  block.Coinbase(),
		StateRoot:     block.Root(),
		Number:        block.NumberU64(),
		GasLimit:      block.GasLimit(),
		GasUsed:       block.GasUsed(),
		BaseFeePerGas: block.BaseFee(),
		Timestamp:     block.Time(),
		ReceiptsRoot:  block.ReceiptHash(),
		LogsBloom:     block.Bloom().Bytes(),
		Transactions:  encodeTransactions(block.Transactions()),
		Random:        block.Random(),
		ExtraData:     block.Extra(),
		Withdrawals:   block.Withdrawals(),
	}

	return &ExecutionPayloadEnvelope{
		ExecutionPayload: data,
		BlockValue:       fees,
		Override:         false,
	}
}

// ExecutionPayloadBodyV1 is used in the response to GetPayloadBodiesByHashV1 and GetPayloadBodiesByRangeV1
type ExecutionPayloadBodyV1 struct {
	TransactionData []hexutil.Bytes     `json:"transactions"`
	Withdrawals     []*types.Withdrawal `json:"withdrawals"`
}
