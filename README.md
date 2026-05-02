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
│     product_master · sku_mapping · inventory_live       │
│     returns (optional: returns_feb.csv)                 │
└───────────────┬────────────────────────────────┬──────────┘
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
│  GET /v1/inventory · GET /v1/reconciliation/issues · GET /v1/returns/summary │
│  GET /v1/mappings/coverage · POST /v1/reconciliation/run │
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
- Go **1.23+** (see `go.mod`)
- Run CLI and server from the **repository root** (directory containing `go.mod`, `profiles/`, and your `data_dir`).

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
# Linux/macOS:
RECONCILER_INTERVAL_MS=86400000 go run ./cmd/ reconciler
# Windows PowerShell:
$env:RECONCILER_INTERVAL_MS = "86400000"; go run ./cmd/ reconciler
```

**Profiles** — You can pass `profiles/<name>.yml` as an extra argument (`<name>` only, no extension). Leading-dash arguments (e.g. `-json`) are ignored when resolving the profile, so `go run ./cmd/ reconciler -json` still uses `static` unless you pass a profile name explicitly:

```bash
go run ./cmd/ server             # profiles/static.yml when present
go run ./cmd/ server static      # profiles/static.yml
go run ./cmd/ reconciler -json   # JSON report, default/static profile
```

### Reconciler Execution Modes

The reconciler supports two deployment patterns -- pick based on your infra:

| Mode | When | How |
|---|---|---|
| **One-shot** (default) | Production with k8s `CronJob` or OS cron | `reconciler_interval_ms = 0` (default) |
| **Embedded scheduler** | Dev/staging or simple deployments | `reconciler_interval_ms > 0` |

The one-shot mode is the production-recommended pattern: each run starts with clean state, k8s handles retries and observability. The embedded scheduler is simpler for local dev and small deployments where running k8s CronJobs is overkill.

When `returns_feb.csv` exists under **`data_dir`**, the textual reconciler prints a **RETURNS ANALYSIS** summary; **`reconciler -json`** and **`POST /v1/reconciliation/run`** include the same insight under the **`returns`** field (`ReturnsInsights`).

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

# Returns vs product master / SKU mapping (requires returns_feb.csv under data_dir)
curl http://localhost:8080/v1/returns/summary

# Trigger a fresh reconciliation run (JSON body matches ReconciliationReport, includes returns when loaded)
curl -X POST http://localhost:8080/v1/reconciliation/run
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

## Test data (`data_dir`)

Place CSV exports under **`data_dir`** (default `testdata/`):

| File | Required | Purpose |
|---|---|---|
| `product_master.csv` | Yes | Canonical products (`SK_Code`, pricing, attributes) |
| `sku_mapping.csv` | Yes | Internal SKU ↔ warehouse / Myntra / Ajio linkage + mapping **Status** (`Mapped`, `Partial`, `Unmapped`) |
| `inventory_live.csv` | Yes | Warehouse + channel quantities and sync hints |
| `returns_feb.csv` | Optional | Channel returns rows; drives **`returns`** on reconciliation JSON and **`GET /v1/returns/summary`** |

The importer normalises headers (case, spaces, suffixes such as **`(Rs)`** or **` (Internal)`**) so spreadsheets can use human-readable column labels.

### Testing the backend (quick checklist)

1. From repo root: `go build ./... && go vet ./...`
2. **CLI smoke test:** `go run ./cmd/ reconciler` — confirm CSV load counts and reconciler sections (including **RETURNS ANALYSIS** if `returns_feb.csv` exists).
3. **HTTP smoke test:** in one terminal, `go run ./cmd/ server`. If `:8080` is in use: `$env:PORT="8081"` (PowerShell) then retry.
4. In another terminal: `curl http://localhost:8080/health`, then `/v1/inventory`, `/v1/reconciliation/issues`, `/v1/returns/summary`, and optionally `POST /v1/reconciliation/run`.

## Project structure (flat, interview-friendly)

The codebase avoids deep “microservice folders” so you can walk an interviewer **top → down** in one breath:

```
cmd/              # unified CLI → server HTTP or reconciler job
config/           # Viper YAML + env
internal/app/      # Processor: CSV load + Run + optional webhook alert
internal/repo/     # in-memory stores: product, mapping, inventory, issues, channel returns (+ swap for DB later)
internal/service/  # one package: CSV importer, mapping/coverage, reconciliation engine, validation, alerter
internal/api/      # REST routes + JSON + middleware chain
pkg/models/        # domain structs (issues, inventory view, reports)
pkg/logger/        # structured slog wrapper
pkg/middleware/    # recovery, request ID, CORS, access log
profiles/          # static.yml + env overrides
testdata/          # reference CSV layouts (inventory, mapping, products, optional returns feed)
```

### How to explain it in an interview (60 seconds)

1. **Inputs** — CSV exports: `product_master`, `sku_mapping`, `inventory_live`, plus optional **returns** file for linkage analytics.
2. **Canonical SKU** — internal `SK_CODE` is the spine; mapping table links warehouse + marketplace codes; **`Status`** comes from the sheet when valid (falls back to a fill-count heuristic). Coverage reflects that status.
3. **Reconciliation** — warehouse quantity is ground truth; we sum channel listings, detect oversell / OOS-listed / stale sync / total mismatch / unmapped / bad channel data, and persist issues.
4. **Quality** — validation rules flag catalog problems (cost, MRP, HSN, duplicates) so ops sees data debt alongside stock risk.
5. **Surfaces** — JSON API for unified inventory, filtered issues, returns summary, mapping coverage, and manual reconcile; optional webhook for critical severities; CLI job for cron/k8s.

### Architectural patterns (what stayed intentional)

- **Few packages, clear verbs** — `repo` persists, `service` decides, `api` exposes, `app` batches — easy to narrate without a diagram avalanche.
- **Interfaces on repos and services** — in-memory today; swap for PostgreSQL or channel APIs without rewriting rules.
- **Context + typed errors** — `context.Context` through the stack; `repo.ErrNotFound` for missing rows (use `errors.Is`).
- **HTTP hardening** — middleware chain (panic recovery, `X-Request-ID`, CORS, access logs) plus server read/write/idle timeouts and graceful shutdown.
- **`Processor` in `internal/app`** — encodes the batch story (load CSV → reconcile → optional webhook) shared by `server` bootstrap and `reconciler` CLI.

## Design Decisions

**Why CSV imports instead of live API connectors?**
V1 focuses on proving the reconciliation logic is correct and the data model is sound. Shopify/Myntra/Ajio each have different APIs with auth flows and rate limits. CSV import lets StyleKart start getting value immediately by exporting from existing dashboards, while API connectors can be built iteratively for V2.

**Why in-memory storage?**
The dataset sizes involved (hundreds of SKUs, not millions) make in-memory perfectly viable for an MVP. Repository interfaces are already abstracted behind per-entity `*Repo` interfaces with `context.Context` and `error` returns, so swapping to PostgreSQL is a one-impl-file change per entity.

**How is mapping Status (`Mapped` / `Partial` / `Unmapped`) determined?**
The importer reads the spreadsheet **Status** column when present and normalises it (case-insensitive). If the cell is empty or unclear, status is **derived** from how many of warehouse / Myntra / Ajio codes are filled — useful when ops forgets to update the status column.

**Why treat warehouse quantity as ground truth?**
Per the operations team, warehouse counts come from physical audits. Channel quantities are what's *listed*, not what's *available*. The entire purpose of reconciliation is to flag where listed ≠ actual.

**Why a unified CLI entrypoint?**
One `cmd/main.go` switches between `server` (HTTP API) and `reconciler` (batch job). Same binary, fewer deployment artefacts.

**Why `reconciler` instead of `worker`?**
The directory was originally `cmd/worker/`, but in microservices terminology a "worker" is a queue consumer (Kafka/SQS). What we have is a scheduled reconciliation job — naming it `reconciler` reflects what it actually does. The same code supports both one-shot mode (for k8s CronJob) and embedded scheduler mode (for simpler deployments).

## Assumptions

- CSV column headings are matched flexibly (normalised snake_case keys, trimmed, parenthetical suffixes stripped like `MRP (Rs)` → `mrp`; aliases align `Shopify Count` → channel quantities).
- Warehouse stock is treated as the source-of-truth quantity.
- Missing Ajio/Myntra codes are expected (thread states ~60% mapping completeness) and surfaced as issues rather than silently ignored.
- Stale sync threshold and critical oversell threshold are configurable via **YAML / environment variables**.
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
| Unanalysable / unmappable channel returns | Optional returns CSV cross-checked to product master + mapping; **`/v1/returns/summary`** and report **`returns`** field |
| Unmappable Myntra returns (single-order lookup) | `ResolveByExternal()` maps marketplace codes back to canonical SKU where mapping rows contain those codes |

## V2 Roadmap (Not Implemented)

- **Live API connectors**: Shopify Admin API, Myntra Partner API, Ajio Seller API for real-time stock pulls.
- **Persistent storage**: PostgreSQL with migration tooling.
- **k8s CronJob deployment**: YAML manifest for production-grade scheduled execution (replaces embedded scheduler).
- **Slack/email alerters**: extend the HTTP webhook **alerter** beyond webhooks (Slack Incoming Webhook URL is often a drop-in).
- **Return reason normalisation**: NLP-based clustering of free-text return reasons into standard categories.
- **Channel stock allocation engine**: Given warehouse stock, optimally split across channels based on sell-through rates.
- **Dashboard UI**: React frontend consuming the existing JSON API.
- **Dependency injection framework**: Uber `fx` or similar for more complex wiring as the service grows.
