## Workload Testing Tool

This tool performs RPC calls against a live node. The tests are generated from a synced
node of the same network. Note the tests require a fully synced node.

To run the tests against a node, use:

```shell
> ./workload test --queries filter_queries.json --history-tests history_tests.json http://host:8545
```

To run a specific test, use the `--run` flag to filter the test cases. Filtering works
similar to the `go test` command. For example, to run only tests for `qrl_getBlockByHash`
and `qrl_getBlockByNumber`, use this command:

```
> ./workload test --run History/getBlockBy http://host:8545
```

### Generating tests

The tests are generated from the chain. To create them for a network, run the following
commands against a synced node:

```shell
> go run . filtergen --queries filter_queries.json http://host:8545
> go run . historygen --history-tests history_tests.json http://host:8545
> go run . tracegen --trace-tests trace_tests.json http://host:8545
```
