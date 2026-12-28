package tracetest

import (
	"encoding/json"
	"math/big"
	"strings"
	"unicode"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/math"
	"github.com/theQRL/go-qrl/core"
	"github.com/theQRL/go-qrl/core/vm"

	// Force-load native and js packages, to trigger registration
	_ "github.com/theQRL/go-qrl/qrl/tracers/js"
	_ "github.com/theQRL/go-qrl/qrl/tracers/native"
)

// To generate a new callTracer test, copy paste the makeTest method below into
// a Gqrl console and call it with a transaction hash you which to export.

/*
// makeTest generates a callTracer test by running a prestate reassembled and a
// call trace run, assembling all the gathered information into a test case.
var makeTest = function(tx, rewind) {
  // Generate the genesis block from the block, transaction and prestate data
  var block   = qrl.getBlock(qrl.getTransaction(tx).blockHash);
  var genesis = qrl.getBlock(block.parentHash);

  delete genesis.gasUsed;
  delete genesis.logsBloom;
  delete genesis.parentHash;
  delete genesis.receiptsRoot;
  delete genesis.size;
  delete genesis.transactions;
  delete genesis.transactionsRoot;
  delete genesis.withdrawals;
  delete genesis.withdrawalsRoot;
  delete genesis.baseFeePerGas;

  genesis.gasLimit  = genesis.gasLimit.toString();
  genesis.number    = genesis.number.toString();
  genesis.timestamp = genesis.timestamp.toString();

  genesis.alloc = debug.traceTransaction(tx, {tracer: "prestateTracer", rewind: rewind});
  for (var key in genesis.alloc) {
    var nonce = genesis.alloc[key].nonce;
    if (nonce) {
      genesis.alloc[key].nonce = nonce.toString();
    }
  }
  genesis.config = admin.nodeInfo.protocols.qrl.config;

  // Generate the call trace and produce the test input
  var result = debug.traceTransaction(tx, {tracer: "callTracer", rewind: rewind});
  delete result.time;

  var context = {
    number:     block.number.toString(),
    timestamp:  block.timestamp.toString(),
    gasLimit:   block.gasLimit.toString(),
    miner:      block.miner,
  };
  if (block.baseFeePerGas) {
    context.baseFeePerGas = block.baseFeePerGas.toString();
  }

  var data = {
    genesis: genesis,
    context: context,
    input:   qrl.getRawTransaction(tx),
    result:  result,
  };

  console.log(JSON.stringify(data, null, 2));
}
*/

// camel converts a snake cased input string into a camel cased output.
func camel(str string) string {
	pieces := strings.Split(str, "_")
	for i := 1; i < len(pieces); i++ {
		pieces[i] = string(unicode.ToUpper(rune(pieces[i][0]))) + pieces[i][1:]
	}
	return strings.Join(pieces, "")
}

// traceContext defines a context used to construct the block context
type traceContext struct {
	Number   math.HexOrDecimal64   `json:"number"`
	Time     math.HexOrDecimal64   `json:"timestamp"`
	GasLimit math.HexOrDecimal64   `json:"gasLimit"`
	Miner    common.Address        `json:"miner"`
	BaseFee  *math.HexOrDecimal256 `json:"baseFeePerGas"`
}

func (c *traceContext) toBlockContext(genesis *core.Genesis) vm.BlockContext {
	context := vm.BlockContext{
		CanTransfer: core.CanTransfer,
		Transfer:    core.Transfer,
		Coinbase:    c.Miner,
		BlockNumber: new(big.Int).SetUint64(uint64(c.Number)),
		Time:        uint64(c.Time),
		GasLimit:    uint64(c.GasLimit),
	}
	context.BaseFee = (*big.Int)(c.BaseFee)
	return context
}

// tracerTestEnv defines a tracer test required fields
type tracerTestEnv struct {
	Genesis      *core.Genesis   `json:"genesis"`
	Context      *traceContext   `json:"context"`
	Input        string          `json:"input"`
	TracerConfig json.RawMessage `json:"tracerConfig"`
}
