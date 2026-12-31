# QRVM tool

The QRVM tool provides a few useful subcommands to facilitate testing at the QRVM
layer.

* transition tool    (`t8n`) : a stateless state transition utility
* transaction tool   (`t9n`) : a transaction validation utility
* block builder tool (`b11r`): a block assembler utility

## State transition tool (`t8n`)


The `qrvm t8n` tool is a stateless state transition utility. It is a utility
which can

1. Take a prestate, including
   - Accounts,
   - Block context information,
   - Previous blockshashes (*optional)
2. Apply a set of transactions,
3. And generate a post-state, including
   - State root, transaction root, receipt root,
   - Information about rejected transactions,
   - Optionally: a full or partial post-state dump

### Specification

The idea is to specify the behaviour of this binary very _strict_, so that other
node implementors can build replicas based on their own state-machines, and the
state generators can swap between a \`geth\`-based implementation and a \`parityvm\`-based
implementation.

#### Command line params

Command line params that need to be supported are

```
    --input.alloc value            (default: "alloc.json")
    --input.env value              (default: "env.json")
    --input.txs value              (default: "txs.json")
    --output.alloc value           (default: "alloc.json")
    --output.basedir value        
    --output.body value           
    --output.result value          (default: "result.json")
    --state.chainid value          (default: 1)
    --state.fork value             (default: "Zond")
    --trace.memory                 (default: false)
    --trace.nostack                (default: false)
    --trace.returndata             (default: false)
```
#### Objects

The transition tool uses JSON objects to read and write data related to the transition operation. The
following object definitions are required.

##### `alloc`

The `alloc` object defines the prestate that transition will begin with.

```go
// Map of address to account definition.
type Alloc map[common.Address]Account
// Genesis account. Each field is optional.
type Account struct {
    Code    []byte                                `json:"code"`
    Storage map[common.StorageKey]common.StorageValue64 `json:"storage"`
    Balance *big.Int                              `json:"balance"`
    Nonce   uint64                                `json:"nonce"`
    Seed    []byte                                `json:"seed"`
}
```

##### `env`

The `env` object defines the environmental context in which the transition will
take place.

```go
type Env struct {
    // required
    CurrentCoinbase  common.Address      `json:"currentCoinbase"`
    CurrentGasLimit  uint64              `json:"currentGasLimit"`
    CurrentNumber    uint64              `json:"currentNumber"`
    CurrentTimestamp uint64              `json:"currentTimestamp"`
    Withdrawals      []*Withdrawal       `json:"withdrawals"`
    // optional
    CurrentRandom     *big.Int           `json:"currentRandom"`
    CurrentBaseFee    *big.Int           `json:"currentBaseFee"`
    ParentGasUsed     uint64             `json:"parentGasUsed"`
    ParentGasLimit    uint64             `json:"parentGasLimit"`
    ParentTimestamp   uint64             `json:"parentTimestamp"`
    BlockHashes       map[uint64]common.Hash512 `json:"blockHashes"`
}
type Withdrawal struct {
    Index          uint64         `json:"index"`
    ValidatorIndex uint64         `json:"validatorIndex"`
    Recipient      common.Address `json:"recipient"`
    Amount         *big.Int       `json:"amount"`
}
```

##### `txs`

The `txs` object is an array of any of the transaction types: `DynamicFeeTx`.

```go
type AccessList []AccessTuple
type AccessTuple struct {
	Address     common.Address `json:"address"        gencodec:"required"`
	StorageKeys []common.StorageKey  `json:"storageKeys"    gencodec:"required"`
}
type DynamicFeeTx struct {
	ChainID    *big.Int        `json:"chainId"`
	Nonce      uint64          `json:"nonce"`
	GasTipCap  *big.Int        `json:"maxPriorityFeePerGas"`
	GasFeeCap  *big.Int        `json:"maxFeePerGas"`
	Gas        uint64          `json:"gas"`
	To         *common.Address `json:"to"`
	Value      *big.Int        `json:"value"`
	Data       []byte          `json:"data"`
	AccessList AccessList      `json:"accessList"`
	PublicKey  *big.Int        `json:"publicKey"`
	Signature  *big.Int        `json:"signature"`
  Seed       *common.Hash    `json:"seed"`
}
```

##### `result`

The `result` object is output after a transition is executed. It includes
information about the post-transition environment. The `logsHash` field is the
64-byte SHA3-512 digest of the RLP-encoded logs in execution order.

```go
type ExecutionResult struct {
    StateRoot   common.Hash512    `json:"stateRoot"`
    TxRoot      common.Hash512    `json:"txRoot"`
    ReceiptRoot common.Hash512    `json:"receiptsRoot"`
    LogsHash    common.Hash512    `json:"logsHash"`
    Bloom       types.Bloom    `json:"logsBloom"`
    Receipts    types.Receipts `json:"receipts"`
    Rejected    []*rejectedTx  `json:"rejected,omitempty"`
    GasUsed     uint64         `json:"gasUsed"`
    BaseFee     *big.Int       `json:"currentBaseFee,omitempty"`
}
```

#### Error codes and output

All logging should happen against the `stderr`.
There are a few (not many) errors that can occur, those are defined below.

##### QRVM-based errors (`2` to `9`)

- Other QRVM error. Exit code `2`
- Failed configuration: when a non-supported or invalid fork was specified. Exit code `3`.
- Block history is not supplied, but needed for a `BLOCKHASH` operation. If `BLOCKHASH`
  is invoked targeting a block which history has not been provided for, the program will
  exit with code `4`.

##### IO errors (`10`-`20`)

- Invalid input json: the supplied data could not be marshalled.
  The program will exit with code `10`
- IO problems: failure to load or save files, the program will exit with code `11`

```
# This should exit with 3
./qrvm t8n --input.alloc=./testdata/1/alloc.json --input.txs=./testdata/1/txs.json --input.env=./testdata/1/env.json --state.fork=Zond+1346 2>/dev/null
exitcode:3 OK
```
#### Forks
### Basic usage

The chain configuration to be used for a transition is specified via the
`--state.fork` CLI flag. A list of possible values and configurations can be
found in [`tests/init.go`](../../tests/init.go).

#### Examples
##### Basic usage

Invoking it with the provided example files
```
./qrvm t8n --input.alloc=./testdata/1/alloc.json --input.txs=./testdata/1/txs.json --input.env=./testdata/1/env.json --state.fork=Zond
```
The two output files contain the allocation and execution result. These
examples use deterministic fixture signatures. Running the command with a seed
uses fresh signing randomness, which changes transaction hashes and the
transaction root. Use `testdata/1/signed_txs.json` to reproduce these bytes.

`alloc.json`
```json
{
  "Q00000000000000000000000000000000c0DecafEc0dEcAfec0DECaFEC0DecaFEC0decAfec0DECAFec0DeCAFEC0DECafec0dEcaFEc0DecAfeC0DEcafeC0deCaFE": {
    "balance": "0x1"
  },
  "Qe22eb845C3857b8CfD5F272FeD318C9463173C496173A37B72ce3372eAFB629EEe124d8B0fcDC329d0ef174374Aed94cA46beADf0E6b593bF71F5abD43E96853": {
    "balance": "0xfffffffffffadf7",
    "nonce": "0x1"
  }
}
```
`result.json`
```json
{
  "stateRoot": "0xb960750c6ef303bd8d462b856e8721aa04c9e5dd19eb48e755c9df291b1e8ac1a7751637c31e050ad7962e8507be75fbc37a9a00bf4e1ddbdea60e0e8f1a8627",
  "txRoot": "0x666a38a75d534fbc3da74e5f32af728025c0f5494dca2c01536bbf9744f259affddb94ecacf7fc8b1de44ebdb211f85efe8daf1c58f6af73f7c9295d0e4d8664",
  "receiptsRoot": "0x9188606eb0b2f86cf934fa454cf3b1388fd8d5e65be4c350370b99d286fb6a4d5cba6d710d155c0c4819e512e99b6a1eff072ed9625ba4c091acca18caacd924",
  "logsHash": "0xd89c3f69106665d3ba761c786d39b2b390395435ccc7dc3fafd7551b2f4bfc8e48ea31812469636f7320ecf11f996e4cd72cd37d5e4d6a58fd717d383613bb84",
  "logsBloom": "0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000",
  "receipts": [
    {
      "type": "0x2",
      "status": "0x1",
      "cumulativeGasUsed": "0x5208",
      "logsBloom": "0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000",
      "logs": null,
      "transactionHash": "0x82e5b861cd01e2f45db13c316370f7b5d5b8ab3187177d926f81b9358a400e1cb0fdf86a50cb81afa922f43c6ed7c6e9cebb101b935516de14de9e184a1c1f26",
      "contractAddress": "Q00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000",
      "gasUsed": "0x5208",
      "effectiveGasPrice": "0x1",
      "blockHash": "0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000",
      "transactionIndex": "0x0"
    }
  ],
  "gasUsed": "0x5208",
  "currentBaseFee": "0x1",
  "withdrawalsRoot": "0x312bccea364395a9fad7cb5692be7478d4606f2fd87689a353fba23fe4ad4688ad1f79e18dabe7402b03310dc574913e355a2bf5540e760e022981a9ebc72901"
}
```

To send both objects to standard output, use the following command.

```
./qrvm t8n --input.alloc=./testdata/1/alloc.json --input.txs=./testdata/1/signed_txs.json --input.env=./testdata/1/env.json --output.result=stdout --output.alloc=stdout --state.fork=Zond
```

The combined output is in [testdata/1/exp.json](./testdata/1/exp.json).

#### Future QIPS

When experimenting with changes before an extra QIP activator is registered, use
the active fork directly:
```
./qrvm t8n --state.fork=Zond --input.alloc=./testdata/1/alloc.json --input.txs=./testdata/1/txs.json --input.env=./testdata/1/env.json
```

#### Block history

The `BLOCKHASH` opcode requires blockhashes to be provided by the caller, inside the `env`.
If a required blockhash is not provided, the exit code should be `4`:
Example where blockhashes are provided: 
```
./qrvm t8n --input.alloc=./testdata/3/alloc.json --input.txs=./testdata/3/txs.json --input.env=./testdata/3/env.json  --trace --state.fork=Zond

```

```
cat trace-0-*.jsonl | grep BLOCKHASH -C2
```
```
{"pc":0,"op":96,"gas":"0x5f58ef8","gasCost":"0x3","memSize":0,"stack":[],"depth":1,"refund":0,"opName":"PUSH1"}
{"pc":2,"op":64,"gas":"0x5f58ef5","gasCost":"0x14","memSize":0,"stack":["0x1"],"depth":1,"refund":0,"opName":"BLOCKHASH"}
{"pc":3,"op":0,"gas":"0x5f58ee1","gasCost":"0x0","memSize":0,"stack":["0xdac58aa524e50956d0c0bae7f3f8bb9d35381365d07804dd5b48a5a297c06af4"],"depth":1,"refund":0,"opName":"STOP"}
{"output":"","gasUsed":"0x17"}
```

In this example, the caller has not provided the required blockhash:
```
./qrvm t8n --input.alloc=./testdata/4/alloc.json --input.txs=./testdata/4/txs.json --input.env=./testdata/4/env.json --trace --state.fork=Zond
ERROR(4): getHash(3) invoked, blockhash for that block not provided
```
Error code: 4

#### Chaining

Another thing that can be done, is to chain invocations:
```
./qrvm t8n --input.alloc=./testdata/1/alloc.json --input.txs=./testdata/1/txs.json --input.env=./testdata/1/env.json --state.fork=Zond --output.alloc=stdout | ./qrvm t8n --input.alloc=stdin --input.env=./testdata/1/env.json --input.txs=./testdata/1/txs.json --state.fork=Zond

```
The first invocation applies the transaction. The second uses the resulting
allocation and rejects the same transaction because its nonce is too low.

In order to meaningfully chain invocations, one would need to provide meaningful new `env`, otherwise the
actual blocknumber (exposed to the QRVM) would not increase.

#### Transactions in RLP form

It is possible to provide already-signed transactions as input to, using an `input.txs` which ends with the `rlp` suffix.
The input format for RLP-form transactions is _identical_ to the _output_ format for block bodies. Therefore, it's fully possible
to use the qrvm to go from `json` input to `rlp` input.

The following command takes **json** the transactions in `./testdata/13/txs.json` and signs them. After execution, they are output to `signed_txs.rlp`.:
```
./qrvm t8n --state.fork=Zond --input.alloc=./testdata/13/alloc.json --input.txs=./testdata/13/txs.json --input.env=./testdata/13/env.json --output.result=alloc_jsontx.json --output.body=signed_txs.rlp
INFO [08-29|20:19:29.728] Trie dumping started                     root=8c0b9c..fcaf54
INFO [08-29|20:19:29.728] Trie dumping complete                    accounts=3 elapsed="149.584µs"
INFO [08-29|20:19:29.729] Wrote file                               file=alloc.json
INFO [08-29|20:19:29.730] Wrote file                               file=alloc_jsontx.json
INFO [08-29|20:19:29.730] Wrote file                               file=signed_txs.rlp
```

The output body contains the RLP list of signed transactions as a JSON hex
string. Inspect its contents with `rlpdump`. A signed example is available
in [testdata/13/signed_txs.rlp](./testdata/13/signed_txs.rlp).

```
rlpdump -hex "$(jq -r . signed_txs.rlp)"
```

Supply the signed transactions as input to replay the transition.
```
./qrvm t8n --state.fork=Zond --input.alloc=./testdata/13/alloc.json --input.txs=./signed_txs.rlp --input.env=./testdata/13/env.json --output.result=alloc_rlptx.json
INFO [08-29|20:20:43.691] Trie dumping started                     root=8c0b9c..fcaf54
INFO [08-29|20:20:43.691] Trie dumping complete                    accounts=3 elapsed="142.292µs"
INFO [08-29|20:20:43.691] Wrote file                               file=alloc.json
INFO [08-29|20:20:43.691] Wrote file                               file=alloc_rlptx.json
```
You might have noticed that the results from these two invocations were stored in two separate files. 
And we can now finally check that they match.
```
cat alloc_jsontx.json | jq .stateRoot && cat alloc_rlptx.json | jq .stateRoot
"0x8c0b9cdb5321425146e3f822ec38c6b085df91836541cfc9b81207ccc28d49ccf0c504d89481a6685869b81dd4f42d7dc5fddb806ce8aa6d66f2223afbfcaf54"
"0x8c0b9cdb5321425146e3f822ec38c6b085df91836541cfc9b81207ccc28d49ccf0c504d89481a6685869b81dd4f42d7dc5fddb806ce8aa6d66f2223afbfcaf54"
```

## Transaction tool

The transaction tool is used to perform static validity checks on transactions such as:
* intrinsic gas calculation
* max values on integers
* fee semantics, such as `maxFeePerGas < maxPriorityFeePerGas`

### Examples

```
./qrvm t9n --state.fork Zond --input.txs testdata/15/signed_txs.rlp
[
  {
    "address": "Q23b66a9c42ab8fF57b2A7216470F682d7A9a0d94aFB3B18C9bff309F48615502b124A2177BeEE50B0A3b3a0944C0D018707b4E361A92c0dE432F6758Ce6Fe843",
    "hash": "0xc39f4a31b8b6df95e7ea1772390d79ceb07c4006e3d5af18492260cfef567f1294616585b0b034a5c6b01e52f3dd60e2eb066aee7231b5228fe82ac2fada225e",
    "intrinsicGas": "0x5208"
  },
  {
    "address": "Q23b66a9c42ab8fF57b2A7216470F682d7A9a0d94aFB3B18C9bff309F48615502b124A2177BeEE50B0A3b3a0944C0D018707b4E361A92c0dE432F6758Ce6Fe843",
    "hash": "0x49708613b3eacf5c62f735d6535874b0a0dc5f2370f675442a0d80d18a5fbe6b6f3ac08a54639d84c3c4c5e2d139c2769c6b83d9dda70be26f610cdbd8a04fac",
    "intrinsicGas": "0x5208"
  }
]
```
## Block builder tool (b11r)

The `qrvm b11r` tool is used to assemble full block rlps.

### Specification

#### Command line params

Command line params that need to be supported are:

```
    --input.header value        `stdin` or file name of where to find the block header to use. (default: "header.json")
    --input.txs value           `stdin` or file name of where to find the transactions list in RLP form. (default: "txs.rlp")
    --output.basedir value      Specifies where output files are placed. Will be created if it does not exist.
    --output.block value        Determines where to put the alloc of the post-state. (default: "block.json")
                                <file> - into the file <file>
                                `stdout` - into the stdout output
                                `stderr` - into the stderr output
    --verbosity value           Sets the verbosity level. (default: 3)
```

#### Objects

##### `header`

The `header` object is a consensus header.

```go=
type Header struct {
        ParentHash      common.Hash512  `json:"parentHash"`
        Coinbase        *common.Address `json:"miner"`
        Root            common.Hash512     `json:"stateRoot"        gencodec:"required"`
        TxHash          *common.Hash512    `json:"transactionsRoot"`
        ReceiptHash     *common.Hash512    `json:"receiptsRoot"`
        Bloom           types.Bloom     `json:"logsBloom"`
        Number          *big.Int        `json:"number"           gencodec:"required"`
        GasLimit        uint64          `json:"gasLimit"         gencodec:"required"`
        GasUsed         uint64          `json:"gasUsed"`
        Time            uint64          `json:"timestamp"        gencodec:"required"`
        Extra           []byte          `json:"extraData"`
        Random          common.Hash512  `json:"prevRandao"`
        BaseFee         *big.Int        `json:"baseFeePerGas"`
        WithdrawalsHash *common.Hash512    `json:"withdrawalsRoot"`
}
```
#### `txs`

The `txs` object is a list of RLP-encoded transactions in hex representation.

```go=
type Txs []string
```

#### `output`

The `output` object contains two values, the block RLP and the block hash.

```go=
type BlockInfo struct {
    Rlp  []byte      `json:"rlp"`
    Hash common.Hash512 `json:"hash"`
}
```

## A Note on Encoding

The encoding of values for `qrvm` utility attempts to be relatively flexible. It
generally supports hex-encoded or decimal-encoded numeric values, and
hex-encoded byte values where applicable. Numeric and generic hex encodings may
follow the [`execution-apis`](https://github.com/ethereum/execution-apis)
conventions where they still apply, but VM64 fixed-width fields must use QRL
widths: Q-prefixed 64-byte addresses; 64-byte topics, storage keys, storage
values, code hashes, trie roots, block hashes and transaction hashes.

## 512-bit state format

This protocol format starts at fresh genesis. Existing chain databases and state
roots must be rebuilt; it does not implement an in-place migration or fork.
Database version 2 uses SHA3-512. Nodes reject version 1 databases and check
the stored genesis hash before opening unversioned chains. Use a fresh data
directory and regenerate the execution and consensus genesis files together.
Regenerate node URLs and republish signed DNS trees for the new node IDs.
Compatible peers still negotiate `qrl/1` and `snap/1`.

`SLOAD`, `SSTORE`, `TLOAD` and `TSTORE` use all 512 bits of their slot operand.
Keys differing above bit 255 address distinct slots and have independent access
list warmth. Access-list keys are encoded as exactly 64 bytes. Storage RPC
queries accept quantities up to 512 bits; fixed-width proof keys use 64 bytes.

`SHA3_512` (`0x22`) takes a memory offset and length and returns a full 64-byte
FIPS 202 SHA3-512 digest. It charges 60 gas plus 12 gas per 64-byte input word,
rounded up, plus normal memory expansion. Existing `KECCAK256` (`0x20`) and
`KECCAK512` (`0x21`) instructions retain their legacy Keccak digests and costs.

Compilers targeting this format must derive mapping slots with
`SHA3-512(encode64(key) || encode64(slot))`, retaining all 64 bytes at each
level of a nested mapping. Dynamic-array bases likewise use SHA3-512, with
slot arithmetic modulo 2^512. Recompile contracts to use the new slot layout.

The `web3_sha3` RPC method and the console's `web3.sha3` return the full
SHA3-512 digest as 128 hex digits with a `0x` prefix. For unlinked libraries,
`abigen` expects `__$` followed by the first 122 hex digits of SHA3-512 of
the fully qualified library name and a trailing `$__`. If the compiler emits
another format, link the libraries before passing the bytecode to `abigen`.

Account trie paths hash the complete 64-byte address with SHA3-512. Storage
trie paths hash the complete 64-byte slot identifier with SHA3-512. Trie node
commitments hash the node's RLP with SHA3-512. Embedded nodes must be shorter
than 64 bytes, and hash references are exactly 64 bytes. The empty root is
`SHA3-512(0x80)`. Transaction, receipt and withdrawal trie roots use this same
trie format. Code commitments, `EXTCODEHASH`, and `CREATE2`'s init-code digest
also use SHA3-512. CREATE2 charges 12 hash gas per 64-byte init-code word.

A block hash is the SHA3-512 digest of the header RLP, and `parentHash` is 64
bytes. `BLOCKHASH` returns the full 64-byte hash. The engine API fields
`blockHash`, `parentHash`, `latestValidHash` and the fork-choice hashes, JSON-RPC
block hash parameters and results, and block hashes in `qrl/1` messages are all
64 bytes. `prevRandao` is 64 bytes as well, in the header, the engine API and
genesis `mixHash`, and `PREVRANDAO` pushes all of it.

A transaction hash is the SHA3-512 digest of the typed transaction encoding,
`SHA3-512(0x02 || rlp(tx))`. The digest that a transaction signature covers is
`SHA3-512(0x02 || rlp([chainId, nonce, maxPriorityFeePerGas, maxFeePerGas, gas,
to, value, data, accessList, descriptor, extraParams]))`. Both are 64 bytes, as
are `transactionHash` in receipts and logs, JSON-RPC transaction hash parameters
and results, and transaction hashes in `qrl/1` messages. Signed messages and
typed data use SHA3-512 as well. The digest of a message is
`SHA3-512("\x19QRL Signed Message:\n" || len(message) || message)`, and typed
data uses SHA3-512 for its type, struct and domain hashes, each of which fills
one 64-byte word. Signatures over legacy Keccak digests do not verify.

The contract ABI hashes with SHA3-512 too. The selector of a function or of an
error is the first four bytes of `SHA3-512(signature)`. The first topic of a
non-anonymous event is `SHA3-512(signature)`, all 64 bytes of it. An indexed
event argument of a dynamic type (`string`, `bytes`, an array or a struct) or of
an external function type is logged as the SHA3-512 digest of its encoding,
which fills the topic as well. The built-in errors are `Error(string)`, selector
`0x5f3515a1`, and `Panic(uint512)`, selector `0x7a08076c`. The VM does not
interpret selectors or topics. This is the convention of the Hyperion compiler,
which `accounts/abi`, the generated bindings, the console and the signer's
selector database follow. Rebuild bindings and recompile contracts
that use legacy Keccak selectors, topics or revert data.

These changes standardize state, block and transaction hashing on SHA3-512.
Other protocol components have separate security requirements.

## Testing

There are many test cases in the [`cmd/qrvm/testdata`](./testdata) directory.
These fixtures are used to power the `t8n` tests in
[`t8n_test.go`](./t8n_test.go). The best way to verify correctness of new `qrvm`
implementations is to execute these and verify the output and error codes match
the expected values.
