This example comes from https://github.com/ethereum/go-ethereum/issues/27730.
The input contains four transactions, number `0` and `3` are taken from
`testdata/13`.

Number `1` cannot be RLP-decoded, because its `to` address has only 20 bytes.
Number `2` is a legacy transaction, which go-qrl doesn't have. The expectation is
that these two are rejected, but number `0` and `3` should still be accepted.

```
$ go run . t8n --input.alloc=./testdata/30/alloc.json --input.txs=./testdata/30/txs_more.rlp --input.env=./testdata/30/env.json --output.result=stdout --output.alloc=stdout --state.fork=Zond
```
