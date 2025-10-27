# RAFT gRPC System

A fully Dockerized, production-grade RAFT consensus system built with Go, gRPC, and Prometheus. Features include fault injection, fuzz testing, observability, and high test coverage. Ideal for distributed systems research, education, or real-world experimentation.

---

## Architecture Overview

- **Language:** Go (1.20+)
- **RPC Layer:** gRPC with Protobuf definitions
- **Cluster Orchestration:** Docker + Compose
- **Testing:** Unit, integration, and fuzz tests (92%+ coverage)
- **Chaos Engineering:** Shell-based fault injection (kill, delay, partition)
- **Observability:** Prometheus metrics (`/metrics` endpoint)

```
coordinator --> [ node1 | node2 | node3 ] <-- communicate via gRPC
                       ^ fault injection, logs, FSM, metrics
```

---

## Project Structure

```
cmd/                # Entrypoints for coordinator and RAFT nodes
pkg/                # Core logic (RAFT, gRPC, config, fault injector)
api/raftpb/         # .proto definitions + generated Go code
tests/              # Unit, integration, and fuzz tests
scripts/            # Cluster launcher and fault injector
docker/             # Dockerfiles and Compose spec
observability/      # Prometheus metrics exporter
```

---

## Quick Start

```bash
# 1. Build and start the cluster
./scripts/start_cluster.sh

# 2. Inject chaos
./scripts/inject_fault.sh node2

# 3. Monitor metrics
curl localhost:9090/metrics
```

---

## Metrics Exported

| Metric Name                       | Description                          |
|----------------------------------|--------------------------------------|
| `raft_consensus_latency_ms`      | Time taken for consensus             |
| `raft_node_uptime_seconds_total` | Node uptime in seconds               |
| `raft_log_entries_applied_total` | FSM-applied log entries              |

---

## Supported Fault Scenarios

- Node kill: `docker kill <container>`
- Network partition: `docker network disconnect`
- Latency injection: `tc netem delay`
- Recovery: `utils.go` restores network & clears delay

---

## Test Suite

- `go test ./...` covers all packages
- Fuzzable FSM logic for command corruption detection
- Cluster integration test simulates multi-node consensus

