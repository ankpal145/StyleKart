# StyleKart Unified Inventory & SKU Mapping System

A Go backend that establishes a **single source of truth** for inventory and SKU mapping across Shopify, Myntra, and Ajio — solving the core problem behind StyleKart's overselling, return-tracking failures, and broken dashboards.

## Problem Statement

StyleKart operates across three sales channels with **no central inventory system**. Each channel maintains its own stock counts, SKU codes, and sync cadence. The result:

| Impact | Monthly Cost |
|---|---|
| Overselling (selling stock that doesn't exist) | ~₹8L in refunds + reverse shipping |
| Unanalysable returns (31% return rate, unmappable) | ~₹4-5L + dead inventory |
| Manual reconciliation effort | ~₹1.5-2L in ops overhead |
| Decisions made on incorrect dashboards | Unknown but material |

**Root cause**: no canonical SKU system, no automated reconciliation, no unified data layer.

## Solution Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   CSV Data Sources                      │
│           product_master  sku_mapping  inventory_live   │
└───────────────┬────────────────┬────────────────┬──────────┘
                │                │                │
                v                v                v
┌─────────────────────────────────────────────────────────┐
│              Importer Service (structured logging)       │
│  Handles messy data: missing fields, case mismatches,   │
│  date format variations, empty cells                    │
└───────────────┬────────────────┬────────────────┬──────────┘
                │                │                │
                v                v                v
┌─────────────────────────────────────────────────────────┐
│              Validation Service                          │
│  Status normalisation · Price sanity · Duplicate detect  │
│  Missing field flags · HSN compliance · Mapping gaps     │
└──────────────────────────┬─────────────────────────────┘
                           │
              ┌────────────┼────────────┐
              v            v            v
┌──────────────┐  ┌──────────────┐  ┌──────────────┐
│   Mapping    │  │Reconciliation│  │   Unified    │
│   Service    │  │   Service    │  │   View       │
│              │  │              │  │   Builder    │
│ SK↔WH↔MYN↔AJ│  │ 6 issue types│  │ per-SKU      │
│ Coverage %   │  │ severity     │  │ aggregation  │
└──────┬───────┘  └──────┬───────┘  └──────┬───────┘
       │                 │                 │
       v                 v                 v
┌─────────────────────────────────────────────────────────┐
│           HTTP API (middleware: recovery, CORS,          │
│           request ID, structured access logging)         │
│  GET /v1/inventory · GET /v1/reconciliation/issues      │
│  GET /v1/mappings/coverage · POST /v1/reconciliation/run│
└─────────────────────────────────────────────────────────┘
```

### Reconciliation Issue Taxonomy

| Issue Type | Severity | What It Catches |
|---|---|---|
| `OVERSELL_RISK` | critical/high | Sum of channel listings exceeds warehouse stock |
| `LISTED_WHILE_OOS` | critical | Warehouse = 0 but channel shows available stock |
| `TOTAL_LISTED_MISMATCH` | medium | Reported total ≠ computed sum of channels |
| `UNMAPPED_SKU` | high | Product has no mapping — invisible to reconciliation |
| `STALE_SYNC` | low | Channel data older than configurable threshold |
| `CHANNEL_DATA_MISSING` | medium | Negative or absent data for a channel |

### Data Quality Validations

| Rule | What It Catches |
|---|---|
| `missing_cost` | Products without cost price (margin analysis impossible) |
| `price_above_mrp` | Selling price > MRP (marketplace rejection risk) |
| `status_case_mismatch` | "discontinued" vs "Discontinued" inconsistency |
| `missing_description` | Empty descriptions (correlated with higher returns) |
| `missing_hsn` | HSN code absent (GST compliance) |
| `suspected_duplicate` | Same name+fabric+color across different SK-codes |

## Quick Start

### Prerequisites
- Go 1.21+

### Unified CLI

The project uses a single entrypoint (`cmd/main.go`) that dispatches to subcommands:

```bash
# Show available commands and flags
go run ./cmd/

# Start the HTTP API server
go run ./cmd/ server

# Run reconciliation (one-shot mode, human-readable report)
go run ./cmd/ reconciler

# Run reconciliation (JSON output for pipelines)
go run ./cmd/ reconciler -json

# Run reconciliation as embedded scheduler (e.g. every 24h)
RECONCILER_INTERVAL_MS=86400000 go run ./cmd/ reconciler
```

### Reconciler Execution Modes

The reconciler supports two deployment patterns -- pick based on your infra:

| Mode | When | How |
|---|---|---|
| **One-shot** (default) | Production with k8s `CronJob` or OS cron | `reconciler_interval_ms = 0` (default) |
| **Embedded scheduler** | Dev/staging or simple deployments | `reconciler_interval_ms > 0` |

The one-shot mode is the production-recommended pattern: each run starts with clean state, k8s handles retries and observability. The embedded scheduler is simpler for local dev and small deployments where running k8s CronJobs is overkill.

### Using Make

```bash
make run-server              # Start API server
make run-reconciler          # Run reconciliation (one-shot)
make run-reconciler-json     # Run reconciliation, JSON output
make test                    # Run all tests
make cover                   # Run tests with coverage
make vet                     # Run go vet
make build                   # Build all packages
```

### API Endpoints

```bash
# Health check
curl http://localhost:8080/health

# Unified inventory view (single source of truth per SKU)
curl http://localhost:8080/v1/inventory

# Filter by specific SKU
curl http://localhost:8080/v1/inventory?sku=SK-TUN-018

# All reconciliation issues
curl http://localhost:8080/v1/reconciliation/issues

# Filter by type or severity
curl http://localhost:8080/v1/reconciliation/issues?type=OVERSELL_RISK
curl http://localhost:8080/v1/reconciliation/issues?severity=critical

# Mapping coverage report
curl http://localhost:8080/v1/mappings/coverage

# Trigger a fresh reconciliation run
curl -X POST http://localhost:8080/v1/reconciliation/run
```

### Run Tests

```bash
go test ./... -v
```

## Configuration

Configuration is loaded via Viper from `profiles/static.yml`, with environment variables overriding YAML values (12-factor compatible).

| YAML Key | Env Var | Default | Description |
|---|---|---|---|
| `name` | `NAME` | `stylekart` | Service name (appears in logs) |
| `port` | `PORT` | `8080` | HTTP listen port |
| `log_level` | `LOG_LEVEL` | `info` | Log level: debug, info, warn, error |
| `data_dir` | `DATA_DIR` | `testdata` | CSV data directory |
| `stale_sync_days` | `STALE_SYNC_DAYS` | `7` | Days before a sync is flagged stale |
| `critical_oversell_qty` | `CRITICAL_OVERSELL_QTY` | `50` | Oversell unit delta that triggers critical severity |
| `read_timeout_ms` | `READ_TIMEOUT_MS` | `5000` | HTTP server read timeout (ms) |
| `write_timeout_ms` | `WRITE_TIMEOUT_MS` | `10000` | HTTP server write timeout (ms) |
| `idle_timeout_ms` | `IDLE_TIMEOUT_MS` | `120000` | HTTP server idle timeout (ms) |
| `shutdown_timeout_ms` | `SHUTDOWN_TIMEOUT_MS` | `15000` | Graceful shutdown drain timeout (ms) |
| `reconciler_interval_ms` | `RECONCILER_INTERVAL_MS` | `0` | Embedded scheduler interval (0 = one-shot, prod uses k8s CronJob) |
| `alert_webhook_url` | `ALERT_WEBHOOK_URL` | `""` | Webhook URL for critical issue alerts (empty = disabled) |
| `alert_min_severity` | `ALERT_MIN_SEVERITY` | `critical` | Minimum severity to trigger alerts: low, medium, high, critical |

## Project Structure

```
├── cmd/
│   │   main.go                                        # Unified CLI entrypoint (dispatches server / reconciler)
│   ├── server/
│   │       server.go                                  # HTTP API server (graceful shutdown, timeouts)
│   └── reconciler/
│           reconciler.go                              # Reconciliation entrypoint (one-shot or scheduled)
│
├── config/
│       config.go                                      # Flags + env vars + validation
│
├── internal/
│   ├── constants/
│   │       errors.go                                  # Sentinel errors (e.g. ErrNotFound)
│   │
│   ├── dto/
│   │       responses.go                               # API response envelopes
│   │
│   ├── handler/
│   │   │   provider.go                                # Handler DI wiring
│   │   └── http-handler/
│   │           http_handler.go                        # Interface
│   │           http_handler_impl.go                   # Implementation
│   │
│   ├── repo/
│   │   │   provider.go                                # Repo DI wiring (NewMemRepos)
│   │   ├── product-repo/
│   │   │       product_repo.go                        # Interface
│   │   │       product_repo_impl.go                   # In-memory implementation
│   │   ├── mapping-repo/
│   │   │       mapping_repo.go
│   │   │       mapping_repo_impl.go
│   │   ├── inventory-repo/
│   │   │       inventory_repo.go
│   │   │       inventory_repo_impl.go
│   │   └── issue-repo/
│   │           issue_repo.go
│   │           issue_repo_impl.go
│   │
│   ├── router/
│   │       router.go                                  # Route registration + middleware chain
│   │
│   ├── service/
│   │   │   provider.go                                # Service DI wiring (NewServices)
│   │   ├── importer-service/
│   │   │       importer_service.go                    # Interface
│   │   │       importer_service_impl.go               # CSV import with structured logging
│   │   ├── mapping-service/
│   │   │       mapping_service.go                     # Interface
│   │   │       mapping_service_impl.go                # SKU resolution + coverage metrics
│   │   │       mapping_service_test.go
│   │   ├── reconciliation-service/
│   │   │       reconciliation_service.go              # Interface
│   │   │       reconciliation_service_impl.go         # Reconciliation engine + unified view
│   │   │       reconciliation_service_test.go
│   │   ├── alerter-service/
│   │   │       alerter_service.go                     # Interface
│   │   │       alerter_service_impl.go                # Webhook alerter for critical issues
│   │   │       alerter_service_test.go
│   │   └── validation-service/
│   │           validation_service.go                  # Interface
│   │           validation_service_impl.go             # Data quality rules
│   │
│   └── reconciler/
│           processor.go                               # Bootstrap + run logic for reconciler mode
│           processor_test.go
│
├── pkg/
│   ├── logger/
│   │       logger.go                                  # Structured JSON logger (stdlib slog)
│   ├── middleware/
│   │       middleware.go                              # Recovery, RequestID, CORS, access logging
│   └── models/
│           models.go                                  # Shared domain entities and types
│
├── profiles/
│       static.yml                                     # Default config profile (Viper)
│
├── testdata/
│       product_master.csv                             # 21 products with real failure scenarios
│       sku_mapping.csv                                # ~60% complete mappings
│       inventory_live.csv                             # Oversell, OOS, mismatches
│
├── Makefile
├── go.mod
├── LICENSE
└── README.md
```

### Architectural Patterns

- **Interface + Implementation separation** — every repo, service, and handler defines an interface in one file and the implementation in a `_impl.go` file, enabling clean mocking and DB-swap without touching business logic.
- **Provider pattern** — `provider.go` files at each layer (`repo/`, `service/`, `handler/`) aggregate and wire dependencies, keeping the `main.go` entrypoint thin.
- **Context propagation** — `context.Context` flows from HTTP handlers through services into repository calls, enabling cancellation, timeouts, and tracing.
- **Error-returning repo interfaces** — every repo method returns `error` (even in-memory impls return `nil`), so swapping to PostgreSQL requires zero interface changes.
- **Structured logging** — stdlib `log/slog` with JSON output, per-service tagged loggers, and parse-failure warnings in the importer.
- **Production HTTP server** — `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, graceful shutdown with `SIGINT`/`SIGTERM` signal handling and configurable drain timeout.
- **Middleware chain** — recovery (panic catch), request ID generation, CORS headers, structured access logging — applied in order via `middleware.Chain`.

## Design Decisions

**Why CSV imports instead of live API connectors?**
V1 focuses on proving the reconciliation logic is correct and the data model is sound. Shopify/Myntra/Ajio each have different APIs with auth flows and rate limits. CSV import lets StyleKart start getting value immediately by exporting from existing dashboards, while API connectors can be built iteratively for V2.

**Why in-memory storage?**
The dataset sizes involved (hundreds of SKUs, not millions) make in-memory perfectly viable for an MVP. Repository interfaces are already abstracted behind per-entity `*Repo` interfaces with `context.Context` and `error` returns, so swapping to PostgreSQL is a one-impl-file change per entity.

**Why compute mapping status dynamically rather than trust the CSV status field?**
The thread explicitly notes that the status column in the mapping sheet is unreliable. The system recomputes `mapped`/`partial`/`unmapped` by checking which external codes are actually populated, making it self-healing.

**Why treat warehouse quantity as ground truth?**
Per the operations team, warehouse counts come from physical audits. Channel quantities are what's *listed*, not what's *available*. The entire purpose of reconciliation is to flag where listed ≠ actual.

**Why a unified CLI entrypoint?**
Following the beacon service pattern: a single `cmd/main.go` dispatches to `server` or `reconciler` subcommands. This keeps the binary surface minimal while supporting multiple execution modes from one build artifact.

**Why `reconciler` instead of `worker`?**
The directory was originally `cmd/worker/`, but in microservices terminology a "worker" is a queue consumer (Kafka/SQS). What we have is a scheduled reconciliation job — naming it `reconciler` reflects what it actually does. The same code supports both one-shot mode (for k8s CronJob) and embedded scheduler mode (for simpler deployments).

## Assumptions

- CSV column headers are lower-cased and trimmed automatically; minor naming variations are handled.
- Warehouse stock is treated as the source-of-truth quantity.
- Missing Ajio/Myntra codes are expected (thread states ~60% mapping completeness) and surfaced as issues rather than silently ignored.
- Stale sync threshold and critical oversell threshold are configurable via flags/env vars.
- In-memory storage is acceptable for this MVP; persistence is a V2 concern.
- The reconciler supports both one-shot CLI mode (recommended for production with k8s CronJob) and embedded scheduler mode (for dev/staging) via the `reconciler_interval_ms` config.

## What This Solves (Mapped to Thread Problems)

| Thread Problem | How This System Addresses It |
|---|---|
| ₹8L/month overselling | `OVERSELL_RISK` + `LISTED_WHILE_OOS` detect every case automatically |
| No central SKU system | Canonical SK-code with mapping to WH/Myntra/Ajio codes |
| 60% incomplete mapping | `MappingCoverage` API quantifies gaps and lists missing channels per SKU |
| Broken total_listed math | `TOTAL_LISTED_MISMATCH` catches computational errors in source data |
| Manual reconciliation (15-20 hrs/week) | Automated — runs in <1 second across full catalog |
| Discontinued items still listed | `LISTED_WHILE_OOS` flags OOS products and notes discontinued status |
| Missing cost prices, bad pricing | Validation rules flag `missing_cost` and `price_above_mrp` |
| Duplicate products | `suspected_duplicate` detection by name+fabric+color |
| Stale data decisions | `STALE_SYNC` flags any channel data older than configured threshold |
| Unmappable Myntra returns | `ResolveByExternal()` allows reverse lookup from marketplace code to canonical SKU |

## V2 Roadmap (Not Implemented)

- **Live API connectors**: Shopify Admin API, Myntra Partner API, Ajio Seller API for real-time stock pulls.
- **Persistent storage**: PostgreSQL with migration tooling.
- **k8s CronJob deployment**: YAML manifest for production-grade scheduled execution (replaces embedded scheduler).
- **Slack/email alerters**: extend `alerter-service` beyond webhook to support direct Slack and email transports.
- **Return reason normalisation**: NLP-based clustering of free-text return reasons into standard categories.
- **Channel stock allocation engine**: Given warehouse stock, optimally split across channels based on sell-through rates.
- **Dashboard UI**: React frontend consuming the existing JSON API.
- **Dependency injection framework**: Uber `fx` or similar for more complex wiring as the service grows.
