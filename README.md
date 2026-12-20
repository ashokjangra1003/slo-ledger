# SLO Ledger

Track a service error budget through successive request batches.

**Go 1.22+** · Standard library · Integer ratios

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers exhaustion and recovery. To try your own data, send one JSON object to standard input.

```json
{"target_bp":9990,"batches":[[1000,0],[1000,3],[2000,0]]}
```

The result is written to standard output.

```json
[1,-1,1]
```

## How it works

Each pair contains total requests and failures. A target of 9,990 basis points means 99.90% success. The output is cumulative allowed failures rounded down minus cumulative actual failures. Negative values indicate a deficit. The trace is limited to one trillion requests.

Read [the implementation](balance.go) and [the test cases](balance_test.go) together. The tests also cover a perfect target and impossible failures. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Estimate how many successful requests would remove a deficit.
