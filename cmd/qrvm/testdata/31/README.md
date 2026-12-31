This test does some QRVM execution, and can be used to test the tracers and trace-outputs.
This test should yield three output-traces, in separate files

For example:
```
[user@work qrvm]$ go  run . t8n --input.alloc ./testdata/31/alloc.json --input.txs ./testdata/31/txs.json --input.env ./testdata/31/env.json --state.fork Zond --output.basedir /tmp --trace
INFO [12-06|09:53:32.123] Created tracing-file                     path=/tmp/trace-0-0xccbf144b1d29ca4302a3dd34e1e5bcb31b4e46232642efe68cbba2d7c01df8122cc28975edd7d752abce85f51368afafc7b1591e1d64ffb9921982e871e93eb9.jsonl
INFO [12-06|09:53:32.124] Created tracing-file                     path=/tmp/trace-1-0x90e4200825536f504c0410edfc779e82f3df68ed61d0665720b3e1cd96492c22b08f585a7d18d0776dcb70b2a9b02c84108a9de013677d58afbd1d00731a3143.jsonl
INFO [12-06|09:53:32.125] Created tracing-file                     path=/tmp/trace-2-0x5181e98dcf357f4dd4fae847d175fe72b10fddfa2869e57e138df0e845b29993105634ba7fb4bed09c2add791d1bca4eae230c6176f9e1546654cbbd1bdbb0c0.jsonl
```

