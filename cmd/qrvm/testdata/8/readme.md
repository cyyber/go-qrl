## EIP-2930 testing

This test contains testcases for EIP-2930, which uses transactions with access lists.

### Prestate

The alloc portion contains one contract (`Q0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000aaaa`), containing the following code: `0x5854505854`: `PC; SLOAD; POP; PC; SLOAD`.

Essentially, this contract does `SLOAD(0)` and `SLOAD(3)`.

The alloc also contains some funds on `Q914FA6a27A962ef6a03e3B9e87aa4645e5e86cCc02B1149c842B1Ff08382f2a006CECB8FfBa41D999E408Ba31A3cBD3d9Dc9645ea17a1136fCdA89116E3eeb10`.

## Transactions

There are three transactions, each invokes the contract above.

1. ACL-transaction, which contains some non-used slots
2. Regular transaction
3. ACL-transaction, which contains the slots `0` and `3` in the contract above

## Execution

Running it yields:
```console
$ go run . t8n --state.fork=Zond --input.alloc=testdata/8/alloc.json --input.txs=testdata/8/txs.json --input.env=testdata/8/env.json --trace 2>/dev/null && grep SLOAD trace-*
{"pc":1,"op":84,"gas":"0x484be","gasCost":"0x834","memSize":0,"stack":["0x0"],"depth":1,"refund":0,"opName":"SLOAD"}
{"pc":4,"op":84,"gas":"0x47c86","gasCost":"0x834","memSize":0,"stack":["0x3"],"depth":1,"refund":0,"opName":"SLOAD"}
{"pc":1,"op":84,"gas":"0x49cf6","gasCost":"0x834","memSize":0,"stack":["0x0"],"depth":1,"refund":0,"opName":"SLOAD"}
{"pc":4,"op":84,"gas":"0x494be","gasCost":"0x834","memSize":0,"stack":["0x3"],"depth":1,"refund":0,"opName":"SLOAD"}
{"pc":1,"op":84,"gas":"0x484be","gasCost":"0x64","memSize":0,"stack":["0x0"],"depth":1,"refund":0,"opName":"SLOAD"}
{"pc":4,"op":84,"gas":"0x48456","gasCost":"0x64","memSize":0,"stack":["0x3"],"depth":1,"refund":0,"opName":"SLOAD"}
```
