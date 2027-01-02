## EIP-1559 testing

This test contains testcases for EIP-1559, which uses a new transaction type and has a new block parameter.

### Prestate

The alloc portion contains one contract (`Q0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000aaaa`), containing the following code: `0x58585454`: `PC; PC; SLOAD; SLOAD`.

Essentially, this contract does `SLOAD(0)` and `SLOAD(1)`.

The alloc also contains some funds on `Q914FA6a27A962ef6a03e3B9e87aa4645e5e86cCc02B1149c842B1Ff08382f2a006CECB8FfBa41D999E408Ba31A3cBD3d9Dc9645ea17a1136fCdA89116E3eeb10`.

## Transactions

The transaction invokes the contract above.

1. EIP-1559 ACL-transaction, which contains the `0x0` slot for the contract above

## Execution

Running it yields:
```console
$ go run . t8n --state.fork=Zond --input.alloc=testdata/9/alloc.json --input.txs=testdata/9/txs.json --input.env=testdata/9/env.json --trace 2>/dev/null && grep SLOAD trace-*
{"pc":2,"op":84,"gas":"0x48c28","gasCost":"0x834","memSize":0,"stack":["0x0","0x1"],"depth":1,"refund":0,"opName":"SLOAD"}
{"pc":3,"op":84,"gas":"0x483f4","gasCost":"0x64","memSize":0,"stack":["0x0","0x0"],"depth":1,"refund":0,"opName":"SLOAD"}
```

We can also get the post-alloc:
```console
$ go run . t8n --state.fork=Zond --input.alloc=testdata/9/alloc.json --input.txs=testdata/9/txs.json --input.env=testdata/9/env.json --output.alloc=stdout 2>/dev/null
{
  "alloc": {
    "Q0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000aAaa": {
      "code": "0x58585454",
      "balance": "0x3",
      "nonce": "0x1"
    },
    "Q22222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222222": {
      "balance": "0xd6e0"
    },
    "Q914FA6a27A962ef6a03e3B9e87aa4645e5e86cCc02B1149c842B1Ff08382f2a006CECB8FfBa41D999E408Ba31A3cBD3d9Dc9645ea17a1136fCdA89116E3eeb10": {
      "balance": "0xffe6fc39d8c920",
      "nonce": "0x1"
    }
  }
}
```
