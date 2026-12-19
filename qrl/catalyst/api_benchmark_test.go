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
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theQRL/go-qrl/beacon/engine"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/params"
	"github.com/theQRL/go-qrl/rpc"
)

// benchTxDataSizes is a spread of calldata sizes approximating the mix in a
// mainnet block, where cheap transfers sit alongside large contract calls.
// Cycling these gives a mean transaction of roughly 700 bytes, which is what
// mainnet blocks of 30 to 40 million gas have been carrying.
var benchTxDataSizes = []int{0, 68, 132, 356, 900, 2500}

// makeBenchNewPayload builds a payload holding numTx transactions, which is the
// only argument engine_newPayloadV2 takes.
func makeBenchNewPayload(b *testing.B, numTx int) engine.ExecutableData {
	config := params.AllBeaconProtocolChanges
	signer := types.NewZondSigner(config.ChainID)

	txs := make([][]byte, numTx)
	for i := range txs {
		size := benchTxDataSizes[i%len(benchTxDataSizes)]
		data := make([]byte, size)
		for j := range data {
			data[j] = byte(i + j)
		}
		tx := types.MustSignNewTx(testWallet, signer, &types.DynamicFeeTx{
			ChainID:   config.ChainID,
			Nonce:     uint64(i),
			GasTipCap: big.NewInt(params.Shor),
			GasFeeCap: big.NewInt(10 * params.Shor),
			Gas:       21000 + uint64(size)*16,
			To:        &testAddr,
			Value:     big.NewInt(1),
			Data:      data,
		})
		enc, err := tx.MarshalBinary()
		if err != nil {
			b.Fatalf("encoding transaction %d failed: %v", i, err)
		}
		txs[i] = enc
	}

	withdrawals := make([]*types.Withdrawal, 16)
	for i := range withdrawals {
		withdrawals[i] = &types.Withdrawal{
			Index:     uint64(i),
			Validator: uint64(i),
			Address:   testAddr,
			Amount:    1e9,
		}
	}

	data := engine.ExecutableData{
		ParentHash:    common.Hash512{0x01},
		FeeRecipient:  testAddr,
		StateRoot:     common.Hash512{0x02},
		ReceiptsRoot:  common.Hash512{0x03},
		LogsBloom:     make([]byte, 256),
		Random:        common.Hash512{0x04},
		Number:        1,
		GasLimit:      60_000_000,
		GasUsed:       30_000_000,
		Timestamp:     1700000000,
		ExtraData:     []byte("benchmark"),
		BaseFeePerGas: big.NewInt(params.Shor),
		Transactions:  txs,
		Withdrawals:   withdrawals,
	}
	block, err := engine.ExecutableDataToBlockNoHash(data)
	if err != nil {
		b.Fatalf("assembling the payload failed: %v", err)
	}
	data.BlockHash = block.Hash()
	return data
}

// makeBenchNewPayloadRequest serializes a payload the way a consensus client
// would send it.
func makeBenchNewPayloadRequest(b *testing.B, numTx int) []byte {
	data := makeBenchNewPayload(b, numTx)
	payload, err := json.Marshal(data)
	if err != nil {
		b.Fatalf("marshaling the payload failed: %v", err)
	}
	return []byte(fmt.Sprintf(
		`{"jsonrpc":"2.0","id":1,"method":"engine_newPayloadV2","params":[%s]}`,
		payload))
}

// newPayloadDecodeStub answers engine_newPayloadV2 with no chain behind it. With
// toBlock set it also assembles the block.
type newPayloadDecodeStub struct {
	toBlock bool
	err     error
}

func (s *newPayloadDecodeStub) NewPayloadV2(params engine.ExecutableData) (engine.PayloadStatusV1, error) {
	if s.toBlock {
		if _, err := engine.ExecutableDataToBlock(params); err != nil {
			s.err = err
		}
	}
	return engine.PayloadStatusV1{Status: engine.VALID}, nil
}

// BenchmarkNewPayloadDecode measures what an engine_newPayloadV2 request costs
// the server before the block reaches the chain. It arrives over HTTP, as it does
// from a consensus client. The decode variant stops once the arguments are
// decoded, decode+block also assembles and hash checks the block.
func BenchmarkNewPayloadDecode(b *testing.B) {
	for _, numTx := range []int{64, 192, 384} {
		req := makeBenchNewPayloadRequest(b, numTx)
		for _, variant := range []struct {
			label   string
			toBlock bool
		}{{"decode", false}, {"decode+block", true}} {
			b.Run(fmt.Sprintf("txs=%d/kb=%d/%s", numTx, len(req)/1024, variant.label), func(b *testing.B) {
				stub := &newPayloadDecodeStub{toBlock: variant.toBlock}
				srv := rpc.NewServer()
				// QRL transactions carry large signatures, so the bigger payloads
				// need the body limit the node gives the engine API endpoint.
				srv.SetHTTPBodyLimit(128 * 1024 * 1024)
				if err := srv.RegisterName("engine", stub); err != nil {
					b.Fatalf("registering the stub failed: %v", err)
				}
				defer srv.Stop()

				body := string(req)
				b.ReportAllocs()
				b.SetBytes(int64(len(req)))
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
					r.Header.Set("content-type", "application/json")
					w := httptest.NewRecorder()
					srv.ServeHTTP(w, r)
					if w.Code != http.StatusOK {
						b.Fatalf("status %d: %s", w.Code, w.Body.String())
					}
				}
				b.StopTimer()
				if stub.err != nil {
					b.Fatalf("assembling the block failed: %v", stub.err)
				}
			})
		}
	}
}
