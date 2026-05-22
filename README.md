# 🌩️ Storm — Modern Load Testing for Any Backend Service

**Storm** is a high-performance, multi-protocol load testing tool written in Go. It simulates traffic against your backend services — HTTP, WebSocket, TCP, and gRPC — with configurable virtual users, ramp-up patterns, and detailed reporting.

Think **k6** meets **Artillery**, with a sleek web dashboard.

---

## ✨ Features

- **Multi-Protocol** — Test HTTP/HTTPS, WebSocket, TCP, and gRPC endpoints from a single config
- **Two Load Models** — Choose between concurrent **Virtual Users (VUs)** or exact **Requests Per Second (RPS)** throughput
- **Multi-Phase Tests** — Ramp up, sustain, and cool down with different load profiles per phase
- **Real-Time Progress** — Live metrics printed to the terminal during test execution
- **Detailed Reports** — Every test generates JSON (machine-readable) and HTML (visual) reports
- **Web Dashboard** — Built-in React UI to browse, search, and drill into test results
- **Live Monitoring** — Watch test progress in real-time from the dashboard
- **Graceful Shutdown** — Ctrl+C stops tests cleanly

---

## 📋 Table of Contents

- [Quick Start](#quick-start)
- [Installation](#installation)
  - [Building from Source](#building-from-source)
  - [Prerequisites](#prerequisites)
- [Configuration Guide](#configuration-guide)
  - [File Format](#file-format)
  - [Top-Level Structure](#top-level-structure)
  - [Phases — Two Load Models](#phases--two-load-models)
  - [Protocol Targets](#protocol-targets)
    - [HTTP](#http)
    - [WebSocket](#websocket)
    - [TCP](#tcp)
    - [gRPC](#grpc)
  - [Global Settings](#global-settings)
  - [Full Configuration Reference](#full-configuration-reference)
- [CLI Usage](#cli-usage)
  - [`storm run` — Run a Load Test](#storm-run--run-a-load-test)
  - [`storm ui` — Start the Web Dashboard](#storm-ui--start-the-web-dashboard)
  - [`storm version` — Version Info](#storm-version--version-info)
  - [Command-Line Flags](#command-line-flags)
- [Understanding Test Results](#understanding-test-results)
  - [Terminal Summary](#terminal-summary)
  - [JSON Report](#json-report)
  - [HTML Report](#html-report)
  - [Web Dashboard](#web-dashboard)
- [Example Walkthroughs](#example-walkthroughs)
  - [HTTP API Load Test](#1-http-api-load-test)
  - [RPS-Targeted Throughput Test](#2-rps-targeted-throughput-test)
  - [Multi-Protocol Test](#3-multi-protocol-test)
- [Architecture](#architecture)
- [Development](#development)
  - [Project Structure](#project-structure)
  - [Rebuilding the Web UI](#rebuilding-the-web-ui)
- [Roadmap](#roadmap)

---

## Quick Start

```bash
# 1. Build Storm
cd storm && go build -o storm ./cmd/storm

# 2. Run a quick HTTP test against JSONPlaceholder
./storm run examples/http-test.yaml

# 3. Start the web dashboard to view reports
./storm ui --reports ./reports

# 4. Open http://localhost:8080 in your browser
```

**That's it.** Your first load test will run, generate reports, and be available in the dashboard.

---

## Installation

### Prerequisites

- **Go** 1.22+ ([download](https://go.dev/dl/))
- **Node.js** 18+ and **npm** (only needed if rebuilding the web UI)
- **Git** (to clone the repository)

### Building from Source

```bash
# Clone the repository
git clone https://github.com/mcenny/storm.git
cd storm

# Build the Storm binary
go build -o storm ./cmd/storm

# (Optional) Verify it works
./storm version
```

The binary is now ready at `./storm`. You can move it anywhere in your `$PATH`:

```bash
mv storm /usr/local/bin/
storm version
# → Storm v0.1.0
```

---

## Configuration Guide

Storm uses **YAML** or **JSON** configuration files to define load tests. All examples below use YAML.

### File Format

Storm accepts both `.yaml`/`.yml` and `.json` config files. The structure is identical in both formats.

### Top-Level Structure

```yaml
name: my-test                    # Test name (used in report filenames)
description: "..."               # Optional description
tags:                            # Optional metadata tags
  environment: staging
  team: backend

global:                          # Global settings + phases
  phases: [...]                  # One or more test phases (required)

http:                            # HTTP targets (optional)
  targets: [...]

websocket:                       # WebSocket targets (optional)
  targets: [...]

tcp:                             # TCP targets (optional)
  targets: [...]

grpc:                            # gRPC targets (optional)
  targets: [...]
```

At least one protocol section (`http`, `websocket`, `tcp`, or `grpc`) with targets is required.

### Phases — Two Load Models

Storm supports two load models. You can mix them freely across phases.

#### 1. Virtual Users (VU) Mode

Each VU is a goroutine that loops sending requests approximately once per second. Total RPS ≈ VUs × number of protocols configured.

```yaml
phases:
  - duration: 60s          # How long this phase runs
    target_vus: 50         # Number of concurrent virtual users
    ramp_up_seconds: 15    # Gradually start VUs over 15s
```

Use VU mode when you want to simulate real users — each user performs actions at human-like intervals, and the actual RPS depends on how many users are active and how fast your server responds.

#### 2. Requests Per Second (RPS) Mode

A rate limiter maintains **exact** throughput regardless of response times. Storm automatically adjusts the goroutine pool to hit the target rate.

```yaml
phases:
  - duration: 60s          # How long this phase runs
    target_rps: 500        # Exactly 500 requests per second
    rps_ramp_up_seconds: 20  # Gradually increase from 1 → 500 RPS
    max_workers: 100       # Goroutine pool size (default: target_rps)
```

Use RPS mode when you need to test your server's capacity at a specific throughput level, independent of response times.

#### Phase Detection

Storm automatically detects the mode based on which field is present:

| Mode | Key Field | Behavior |
|------|-----------|----------|
| VU | `target_vus` | Spawns N goroutines, each firing ~1 req/s |
| RPS | `target_rps` | Uses a rate limiter to maintain exact throughput |

If both are set, RPS takes priority.

### Protocol Targets

#### HTTP

```yaml
http:
  targets:
    - name: "Get Users"                  # Display name in reports
      method: GET                        # GET, POST, PUT, PATCH, DELETE
      url: "https://api.example.com/users"
      headers:                           # Request headers
        Authorization: "Bearer token123"
      body: '{"key":"value"}'            # Request body (POST/PUT)
      weight: 2                          # Relative selection weight
      keep_alive: true                   # Reuse connections
      timeout: 30s                       # Per-request timeout
```

Targets support weighted random selection (higher `weight` = more requests). All targets are exercised in each phase.

#### WebSocket

```yaml
websocket:
  targets:
    - name: "Chat Messages"
      url: "wss://echo.websocket.org"
      headers:
        Origin: "https://myapp.com"
      messages:
        - "Hello from Storm!"
        - "Load testing WebSocket"
      weight: 1
```

> **Note:** WebSocket implementation is currently a skeleton ready for integration with [gorilla/websocket](https://github.com/gorilla/websocket) or [nhooyr.io/websocket](https://nhooyr.io/websocket).

#### TCP

```yaml
tcp:
  targets:
    - name: "Redis Ping"
      address: "localhost:6379"
      data: "PING\r\n"
      weight: 2
```

TCP targets send raw bytes and read responses. Useful for testing databases, message queues, and custom TCP protocols.

#### gRPC

```yaml
grpc:
  targets:
    - name: "UserService.GetUser"
      address: "localhost:50051"
      service: "UserService"
      method: "GetUser"
      proto_file: "./proto/user.proto"
      metadata:
        authorization: "bearer token"
      payload: '{"user_id": 123}'
      weight: 1
```

> **Note:** gRPC implementation is currently a skeleton. Full support requires integration with `google.golang.org/grpc` and protobuf reflection.

### Global Settings

```yaml
global:
  phases:
    - duration: 30s
      target_vus: 10

  request_timeout: 30s           # Default timeout for all requests
  retry_count: 2                 # Retry failed requests (0 = no retries)
  retry_delay: 100ms             # Delay between retries
  proxy_url: "http://proxy:8080" # HTTP proxy for all requests
  latency_percentiles:           # Which percentiles to track
    - 50
    - 95
    - 99
    - 99.9
```

### Full Configuration Reference

#### `Phase`

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `duration` | string | required | Phase duration (`30s`, `5m`, `1h`) |
| `target_vus` | int | 0 | VU mode: concurrent virtual users |
| `ramp_up_seconds` | int | 0 | VU mode: seconds to spread VU creation |
| `target_rps` | int | 0 | RPS mode: target requests per second |
| `rps_ramp_up_seconds` | int | 0 | RPS mode: seconds to ramp to target rate |
| `max_workers` | int | target_rps | RPS mode: goroutine pool size |

#### `HTTPTarget`

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `name` | string | required | Display name |
| `method` | string | required | HTTP method |
| `url` | string | required | Target URL |
| `headers` | map | - | Request headers |
| `body` | string | - | Request body |
| `body_from_file` | string | - | Read body from file |
| `weight` | int | 1 | Selection weight |
| `timeout` | duration | global timeout | Per-request timeout |
| `keep_alive` | bool | true | Connection reuse |
| `follow_redirects` | bool | true | Follow HTTP redirects |

#### `WebSocketTarget`

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `name` | string | required | Display name |
| `url` | string | required | WebSocket URL |
| `headers` | map | - | Connection headers |
| `messages` | []string | required | Messages to send |
| `weight` | int | 1 | Selection weight |
| `timeout` | duration | global timeout | Connection timeout |

#### `TCPTarget`

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `name` | string | required | Display name |
| `address` | string | required | host:port |
| `data` | string | required | Data to send |
| `data_from_file` | string | - | Read data from file |
| `weight` | int | 1 | Selection weight |
| `timeout` | duration | global timeout | I/O timeout |

#### `GRPCTarget`

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `name` | string | required | Display name |
| `address` | string | required | host:port |
| `service` | string | required | Service name |
| `method` | string | required | Method name |
| `proto_file` | string | - | Proto definition file |
| `proto_data` | string | - | Inline proto definition |
| `metadata` | map | - | gRPC metadata headers |
| `payload` | string | required | Request payload (JSON) |
| `weight` | int | 1 | Selection weight |
| `timeout` | duration | global timeout | RPC timeout |

---

## CLI Usage

### `storm run` — Run a Load Test

```bash
# Basic usage
storm run examples/http-test.yaml

# Custom output directory
storm run examples/http-test.yaml --output ./my-reports

# Custom report name
storm run examples/http-test.yaml --name "sprint-24-regression"

# Minified JSON (default is pretty-printed)
storm run examples/http-test.yaml --pretty=false
```

**What happens when you run a test:**

1. Storm reads and validates your config file
2. It initializes the protocol engines (HTTP, WebSocket, etc.)
3. Phase execution begins — VUs are spawned or RPS rate limiters start
4. Every 5 seconds, Storm prints progress to the terminal
5. When the test completes, Storm aggregates all metrics
6. Reports are written to the output directory (`./reports/` by default):
   - `{name}-{timestamp}.json` — Machine-readable metrics
   - `{name}-{timestamp}.html` — Self-contained visual report
7. A summary is printed to the terminal

**Interrupting a test:**
Press `Ctrl+C` at any time. Storm will stop gracefully and generate a partial report based on results collected so far.

### `storm ui` — Start the Web Dashboard

```bash
# Start dashboard on default port (8080)
storm ui

# Custom port
storm ui --port 3000

# Custom reports directory
storm ui --reports ./my-reports

# Custom port and directory
storm ui --port 9090 --reports /var/storm/reports
```

The dashboard provides:

- **Reports List** (`/`) — All test runs displayed as summary cards with search/filter
- **Report Detail** (`/report/:name`) — Full drill-down with:
  - Summary cards (total requests, RPS, peak VUs, error rate, mean latency, duration)
  - Latency percentile distribution (P50 through P99.9)
  - Summary statistics (min, max, mean, median, std dev, bytes transferred)
  - Per-protocol breakdown table
  - Per-target breakdown table
- **Live Monitor** (`/live`) — Real-time metrics during an active test (requires the test to publish live data)

The dashboard auto-refreshes every 5 seconds to pick up new reports.

### `storm version` — Version Info

```bash
storm version
# → Storm v0.1.0
```

### Command-Line Flags

#### `storm run`

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--output` | `-o` | `./reports` | Output directory for reports |
| `--name` | `-n` | auto | Report name (default: config name + timestamp) |
| `--pretty` | `-p` | `true` | Pretty-print JSON reports |

#### `storm ui`

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--port` | `-P` | `8080` | Web UI server port |
| `--reports` | `-r` | `./reports` | Reports directory to serve |

---

## Understanding Test Results

### Terminal Summary

When a test completes, Storm prints a summary like this:

```
═══════════════════════════════════════
           TEST RESULTS SUMMARY
═══════════════════════════════════════
  Total Requests:    1560
  Duration:          30.02s
  Requests/sec:      51.9
  Peak VUs:          50
───────────────────────────────────────
  ✅ Success:        1520
  ❌ Errors:         40 (2.56%)
───────────────────────────────────────
  Min Latency:       12.341ms
  Mean Latency:      245.678ms
  Median Latency:    210.543ms
  Max Latency:       1.234s
  Std Dev:           145.321ms
───────────────────────────────────────
  Latency Percentiles:
    P50 :            210.543ms
    P75 :            350.123ms
    P90 :            520.456ms
    P95 :            780.234ms
    P99 :            1.123s
───────────────────────────────────────
```

**Field Descriptions:**

| Field | Description |
|-------|-------------|
| **Total Requests** | Number of requests sent across all protocols |
| **Duration** | Actual elapsed time of the test |
| **Requests/sec** | Average throughput (total / duration) |
| **Peak VUs** | Maximum concurrent virtual users reached |
| **✅ Success** | Requests returning 2xx–4xx (HTTP) or without errors |
| **❌ Errors** | Failed requests (connection errors, 5xx, timeouts) |
| **Error Rate** | Percentage of failed requests |
| **Min/Mean/Median/Max Latency** | Response time statistics |
| **Std Dev** | Latency standard deviation |
| **Percentiles** | Latency at each configured percentile |

### JSON Report

The JSON report (`reports/{name}-{timestamp}.json`) contains the complete metrics data structure. Use it for:

- **CI/CD pipelines** — Parse and assert on RPS, error rates, latency thresholds
- **Custom dashboards** — Feed into Grafana, Datadog, or custom tools
- **Historical analysis** — Store and compare across test runs

Key structure:

```json
{
  "total_requests": 1560,
  "rps": 51.9,
  "peak_vus": 50,
  "elapsed_ms": 30020000000,     // nanoseconds (~30s)
  "overall": {
    "count": 1560,
    "success_count": 1520,
    "fail_count": 40,
    "error_rate_percent": 2.56,
    "mean_latency_ms": 245678000,  // nanoseconds (~245ms)
    "percentile_latencies_ms": {
      "50": 210543000,            // nanoseconds (~210ms)
      "95": 780234000,            // nanoseconds (~780ms)
      "99": 1123456000            // nanoseconds (~1.12s)
    }
  },
  "by_protocol": { ... },
  "by_target": { ... },
  "percentiles": [50, 75, 90, 95, 99]
}
```

> **Note:** All `latency_ms` fields in the JSON output are expressed in **nanoseconds** (Go's default `time.Duration` serialization). Divide by 1,000,000 to get milliseconds.

### HTML Report

The HTML report (`reports/{name}-{timestamp}.html`) is a **self-contained** file with embedded CSS and JavaScript. Open it directly in any browser — no server needed. It displays:

- Summary cards layout
- Latency percentile distribution
- Per-protocol and per-target tables

### Web Dashboard

The dashboard (`storm ui`) offers the richest experience with:

- **Auto-refreshing** report list
- **Search/filter** across reports
- **Drill-down** into individual test runs
- **Live monitoring** during active tests

---

## Example Walkthroughs

### 1. HTTP API Load Test

**File:** `examples/http-test.yaml`

This test uses **JSONPlaceholder**, a free fake API, so you can run it immediately without setting up a backend.

```bash
storm run examples/http-test.yaml
```

**What this config does:**
1. Phase 1: Ramp up to 20 VUs over 10 seconds
2. Phase 2: Sustain 50 VUs for 60 seconds with a 15-second ramp-up
3. Phase 3: Switch to RPS mode — maintain 200 req/s for 30 seconds
4. Phase 4: Cool down to 50 RPS for 30 seconds

It exercises three endpoints: `GET /users`, `GET /posts`, and `POST /posts`.

### 2. RPS-Targeted Throughput Test

**File:** `examples/rps-test.yaml`

This test focuses purely on RPS-based load to measure server capacity at specific throughput levels.

```bash
# First, start a simple test server (or point to your own)
# Then:
storm run examples/rps-test.yaml
```

**What this config does:**
1. Gradually ramp from 1 → 50 RPS over 10 seconds
2. Increase to 500 RPS with a 20-second ramp-up, sustain for 60 seconds
3. Step down to 100 RPS

### 3. Multi-Protocol Test

**File:** `examples/multi-protocol.yaml`

Tests HTTP and TCP endpoints in a single test run.

```bash
storm run examples/multi-protocol.yaml
```

**What this config does:**
- Ramps to 100 VUs over 20 seconds
- Each VU sends: an HTTP GET to `/health` AND a TCP `PING` to Redis
- Two protocols, one phase, mixed traffic

---

## Architecture

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   CLI        │     │   Engine     │     │   Reporter   │
│  (cobra)     │────▶│  (core)      │────▶│  (output)    │
└──────────────┘     └──────┬───────┘     └──────────────┘
                            │                          │
                            ▼                          ▼
                     ┌──────────────┐          ┌──────────────┐
                     │  Scheduler   │          │  JSON/HTML   │
                     │  (phases)    │          │  Files       │
                     └──────┬───────┘          └──────────────┘
                            │
              ┌─────────────┼─────────────┐
              ▼             ▼             ▼
       ┌──────────┐  ┌──────────┐  ┌──────────┐
       │  HTTP    │  │  WebSocket│  │  TCP     │
       │  Protocol│  │  Protocol │  │  Protocol│
       └──────────┘  └──────────┘  └──────────┘

┌──────────────┐     ┌──────────────┐
│  Web UI      │     │  HTML Report │
│  (React +    │◀────│  (standalone)│
│   Vite)      │     └──────────────┘
└──────────────┘
       │
       ▼
┌──────────────┐
│  Go UI       │
│  Server      │
│  (embedded)  │
└──────────────┘
```

The key components are:

- **`cmd/storm/main.go`** — CLI entry point using [cobra](https://github.com/spf13/cobra)
- **`internal/config/`** — YAML/JSON config parsing with validation
- **`internal/engine/`** — Core load generation engine:
  - `scheduler.go` — VU and RPS phase execution with rate limiting
  - `http.go` — HTTP/HTTPS protocol (fully functional)
  - `websocket.go` — WebSocket (skeleton, ready for integration)
  - `tcp.go` — Raw TCP (fully functional)
  - `grpc.go` — gRPC (skeleton, ready for integration)
  - `metrics.go` — Real-time metrics collection and aggregation
- **`internal/reporter/`** — JSON and HTML report generation
- **`internal/ui/`** — Web UI server with embedded React app
- **`web/`** — React + Vite dashboard source

---

## Development

### Project Structure

```
storm/
├── cmd/storm/              # CLI entry point
│   └── main.go
├── internal/
│   ├── config/             # Config parsing (YAML + JSON)
│   ├── engine/             # Load test engine
│   │   ├── engine.go       # Orchestrator
│   │   ├── scheduler.go    # VU + RPS scheduling
│   │   ├── http.go         # HTTP protocol
│   │   ├── websocket.go    # WebSocket protocol
│   │   ├── tcp.go          # TCP protocol
│   │   ├── grpc.go         # gRPC protocol
│   │   ├── protocol.go     # Protocol interface
│   │   └── metrics.go      # Metrics aggregation
│   ├── reporter/           # Report generation
│   ├── ui/                 # Web UI server
│   │   └── static/         # Embedded built React app
├── web/                    # React + Vite dashboard
│   ├── src/
│   │   ├── components/     # React components
│   │   ├── hooks/          # Custom hooks
│   │   └── types/          # TypeScript types
│   ├── package.json
│   └── vite.config.ts
├── examples/               # Sample config files
├── go.mod
└── README.md
```

### Rebuilding the Web UI

After making changes to the React app (`web/`), rebuild and re-embed it:

```bash
# 1. Build the React app
cd web && npm run build

# 2. Copy built files to Go's embedded directory
cd ..
rm -rf internal/ui/static
cp -r web/dist internal/ui/static

# 3. Rebuild the Go binary (includes new embedded files)
go build -o storm ./cmd/storm
```

Or use the one-liner:

```bash
(cd web && npm run build) && rm -rf internal/ui/static && cp -r web/dist internal/ui/static && go build -o storm ./cmd/storm
```

### Running the Web UI in Development Mode

During development, run the frontend separately with hot-reload:

```bash
# Terminal 1: Start Go server
storm ui --port 8080

# Terminal 2: Start Vite dev server (proxies API to Go)
cd web && npm run dev
# Opens at http://localhost:5173
```

---

## Roadmap

- [x] HTTP/HTTPS protocol (fully functional)
- [x] TCP protocol (fully functional)
- [x] VU-based and RPS-based load models
- [x] Multi-phase tests with ramp-up
- [x] JSON and HTML reports
- [x] React + Vite web dashboard
- [x] Real-time live monitoring
- [ ] WebSocket protocol (full implementation)
- [ ] gRPC protocol (full implementation)
- [ ] Weighted random target selection
- [ ] Distributed load generation (multiple machines)
- [ ] CI/CD integration (assertions, exit codes)
- [ ] WebSocket real-time metrics push
- [ ] Test scenarios (complex user journeys)
- [ ] Plugin system for custom protocols

---

## License

MIT

---

*Built with 🌩️ for the open-source community.*
