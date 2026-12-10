# Gredis
gredis is a very basic and simple redis implementation/clone written in golang. The project is practically is a learning
experience.

## Benchmarks

Benchmarks were run with `redis-benchmark` against the local server (see `benchmarks/set.txt`, `benchmarks/get.txt`).

### Test environment (recorded)
- OS/Platform: not recorded in benchmark files
- CPU/RAM: not recorded in benchmark files
- Go version: see `go.mod` (Go 1.27)
- Server: `gredis` TCP server on `127.0.0.1:6379` (default run), store mode not explicitly recorded in the result files (assumed default KV unless noted otherwise)
- Tool: `redis-benchmark` (multi-thread: no)

### Results (from `benchmarks/*.txt`)

| Workload | Requests | Concurrency (-c) | Payload (-d) | Duration | Throughput (req/s) | avg (ms) | min (ms) | p50 (ms) | p95 (ms) | p99 (ms) | max (ms) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| SET (`-t set`) | 100000 | 50 | 3 bytes | 15.30 s | 6537.66 | 7.639 | 0.176 | 4.855 | 26.063 | 42.847 | 171.391 |
| GET (`-t get`) | 100000 | 50 | 3 bytes | 11.24 s | 8897.59 | 5.611 | 0.144 | 3.175 | 16.591 | 25.999 | 120.703 |

Notes:
- GET results assume keys were seeded beforehand (e.g., via a prior `SET` run) to measure GET hits.
- These are single-run samples from the text files; for more reliable numbers, rerun multiple times and report median/variance.
- Latency percentiles above are taken from the “latency summary (msec)” lines in the benchmark outputs.

## Specs
The following is the goals/specs that this project aims to achieve.
- [x] Base Storage Behaviour (only function implementation, not server implementation)
  - [x] GET
  - [x] SET
  - [x] DELETE
  - [x] LEN
- [x] Base Storage Behaviour (TTL Based)
  - [x] GET
  - [x] SET
  - [x] DELETE
  - [x] LEN
- [x] RESP Deserialization (Only for the given commands below)
- [x] RESP Serialization (Only for the given commands below)
- [x] Server setup
- [x] Handle Race Conditions
- [ ] Handle Command Line Args w/ custom TTL


## Architecture
(To be written)

## Design Choices
(To be written)
