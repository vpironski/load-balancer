# load-balancer

A production-oriented HTTP load balancer written in Go, built for learning purposes with a focus on idiomatic Go patterns, concurrency, and extensibility.

## Overview

```
                     ┌──────────────────────────────────────┐
                     │           Load Balancer              │
                     │                                      │
HTTP Request ───────►│  Server → Handler → Algorithm        │──► Backend 1
                     │               │                      │──► Backend 2
                     │          Pool │ (thread-safe)        │──► Backend 3
                     │               │                      │
                     │    HealthChecker (background goroutine)│
                     └──────────────────────────────────────┘
```

The load balancer sits between clients and a pool of backend servers. Each incoming request is forwarded to a backend chosen by the configured algorithm. A background health checker continuously monitors backend availability and removes unhealthy servers from rotation.

## Features

- **Pluggable algorithms** via a strategy interface — swap algorithms with a single config change
- **Round Robin** — distributes requests sequentially across all healthy backends
- **Least Connections** — routes to the backend with the fewest active connections at the moment
- **Health checking** — periodic background checks remove and restore backends automatically
- **Graceful shutdown** — in-flight requests complete before the server stops
- **YAML configuration** — backends, algorithm, timeouts, and health check settings in one file

## Architecture

### Package structure

```
cmd/
  main.go               Entry point. Loads config, wires up components, starts server.

internal/
  backend/
    backend.go          Backend struct: URL, weight, active connection counter, healthy flag.

  pool/
    pool.go             Thread-safe collection of backends. Exposes filtered views
                        (all / healthy only). Guards state with sync.RWMutex.

  algorithm/
    algorithm.go        Strategy interface: Next(pool) *backend.Backend
    roundrobin.go       Round Robin implementation using atomic counter.
    leastconn.go        Least Connections implementation.

  health/
    checker.go          Background goroutine. Pings each backend on a ticker interval.
                        Marks backends healthy/unhealthy. Runs independently of request path.

  proxy/
    proxy.go            Wraps httputil.ReverseProxy. Increments/decrements active connection
                        counter around each proxied request.

config/
  config.go             Parses config.yaml into a typed Config struct.

config.yaml             Example configuration.
```

### Design decisions

**Why `internal/`?**
Go's `internal` package rule: code inside `internal/` cannot be imported by external modules. This enforces that implementation details stay encapsulated. The only public surface is `cmd/main.go`.

**Why an interface for the algorithm?**
Strategy pattern. The `Server` only calls `algo.Next(pool)` — it has no knowledge of which algorithm runs underneath. Switching from Round Robin to Least Connections is a single line in `config.yaml`. Adding a new algorithm means implementing one interface method and registering it in the factory.

**Why is the health checker a separate goroutine?**
Health state changes asynchronously and independently of requests. Using a `time.Ticker` in a dedicated goroutine keeps the request path clean and low-latency. The checker updates backend state; the algorithm reads it. The only shared state is a `sync.RWMutex`-protected healthy flag on each backend.

**Why `httputil.ReverseProxy`?**
Go's standard library ships a production-quality reverse proxy. It handles header forwarding, hop-by-hop header stripping, response streaming, and error handling. Building this from scratch would add complexity without educational value at this stage.

**Why atomic counter for Round Robin?**
`sync/atomic` operations are lock-free and faster than a mutex for a single integer. Round Robin only needs to atomically increment one counter — a perfect fit. Least Connections needs to compare multiple values and pick the minimum, which requires reading the whole pool and therefore uses a read lock instead.

## Algorithms

### Round Robin

```
Requests:   1    2    3    4    5    6
Backends:   A    B    C    A    B    C
```

Best for: homogeneous backends, short-lived requests of similar cost.

### Least Connections

```
Backend A: 5 active connections  → skip
Backend B: 2 active connections  → chosen
Backend C: 8 active connections  → skip
```

Best for: mixed workloads where some requests are significantly slower than others (e.g. heavy DB queries alongside fast cache hits).

## Configuration

```yaml
server:
  port: 8080
  read_timeout: 10s
  write_timeout: 10s

algorithm: round_robin   # round_robin | least_connections

health_check:
  interval: 10s
  timeout: 2s
  path: /health

backends:
  - url: http://localhost:9001
    weight: 1
  - url: http://localhost:9002
    weight: 1
  - url: http://localhost:9003
    weight: 2
```

## Getting started

```bash
git clone https://github.com/vpironski/load-balancer
cd load-balancer
go mod tidy
go run ./cmd --config config.yaml
```

## License

MIT — see [LICENSE](LICENSE).
