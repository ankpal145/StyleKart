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
│  product_master  sku_mapping  inventory_live  returns   │
└──────────┬──────────┬──────────┬──────────┬────────────┘
           │          │          │          │
           v          v          v          v
┌─────────────────────────────────────────────────────────┐
│                    CSV Importers                        │
│  Handles messy data: missing fields, case mismatches,   │
│  date format variations, empty cells                    │
└──────────┬──────────┬──────────┬──────────┬────────────┘
           │          │          │          │
           v          v          v          v
┌─────────────────────────────────────────────────────────┐
│              Normalisation & Validation                  │
│  Status normalisation · Price sanity · Duplicate detect  │
│  Missing field flags · HSN compliance · Mapping gaps     │
└──────────────────────────┬─────────────────────────────┘
                           │
              ┌────────────┼────────────┐
              v            v            v
┌──────────────┐  ┌──────────────┐  ┌──────────────┐
│   Mapping    │  │  Reconciler  │  │   Unified    │
│   Service    │  │   Engine     │  │   View       │
│              │  │              │  │   Builder    │
│ SK↔WH↔MYN↔AJ│  │ 6 issue types│  │ per-SKU      │
│ Coverage %   │  │ severity     │  │ aggregation  │
└──────┬───────┘  └──────┬───────┘  └──────┬───────┘
       │                 │                 │
       v                 v                 v
┌─────────────────────────────────────────────────────────┐
│                     HTTP API                            │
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
| `STALE_SYNC` | low | Channel data older than 7 days |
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

### Run the Reconciliation Worker

```bash
# Human-readable report
go run ./cmd/worker/ -data testdata

# JSON output (for piping to dashboards or further processing)
go run ./cmd/worker/ -data testdata -json
```

### Run the API Server

```bash
go run ./cmd/server/ -data testdata -addr :8080
```

Then query the endpoints:

```bash
# Health check
curl http://localhost:8080/health

# Unified inventory view (single source of truth per SKU)
curl http://localhost:8080/v1/inventory

# Filter by specific SKU
curl http://localhost:8080/v1/inventory?sku=SK-TUN-018

# All reconciliation issues
curl http://localhost:8080/v1/reconciliation/issues

# Filter by type
curl http://localhost:8080/v1/reconciliation/issues?type=OVERSELL_RISK

# Filter by severity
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

## Project Structure

```
├── cmd/
│   ├── server/main.go                             # HTTP server entrypoint
│   └── worker/main.go                             # CLI reconciliation worker
├── config/
│   └── config.go                                  # Centralised configuration
├── internal/
│   ├── handler/
│   │   └── http-handler/handler.go                # HTTP handlers + dependency struct
│   ├── repo/
│   │   └── repo.go                                # Repository interfaces + in-memory implementations
│   ├── router/
│   │   └── router.go                              # Route registration + middleware
│   └── service/
│       ├── importer-service/loader.go             # CSV importers (products, mappings, inventory, returns)
│       ├── mapping-service/
│       │   ├── service.go                         # Canonical SKU resolution + coverage metrics
│       │   └── service_test.go                    # Mapping tests
│       ├── reconciliation-service/
│       │   ├── reconciler.go                      # Reconciliation engine + unified view builder
│       │   └── reconciler_test.go                 # Reconciliation tests
│       └── validation-service/
│           └── rules.go                           # Data quality checks
├── pkg/
│   └── models/models.go                           # Shared domain entities and types
└── testdata/
    ├── product_master.csv                         # Sample catalog (21 products, real failure scenarios)
    ├── sku_mapping.csv                            # Sample mappings (~60% complete, matching thread data)
    ├── inventory_live.csv                         # Sample inventory (oversell, OOS, mismatches)
    └── returns_feb.csv                            # Sample returns (missing SKUs, inconsistent reasons)
```

## Design Decisions

**Why CSV imports instead of live API connectors?**
V1 focuses on proving the reconciliation logic is correct and the data model is sound. Shopify/Myntra/Ajio each have different APIs with auth flows and rate limits. CSV import lets StyleKart start getting value immediately by exporting from existing dashboards, while API connectors can be built iteratively for V2.

**Why in-memory storage?**
The dataset sizes involved (hundreds of SKUs, not millions) make in-memory perfectly viable for an MVP. Repository interfaces are already abstracted behind `storage.*Repo`, so swapping to PostgreSQL or SQLite is a one-file change per repo.

**Why compute mapping status dynamically rather than trust the CSV status field?**
The thread explicitly notes that the status column in the mapping sheet is unreliable. The system recomputes `mapped`/`partial`/`unmapped` by checking which external codes are actually populated, making it self-healing.

**Why treat warehouse quantity as ground truth?**
Per the operations team, warehouse counts come from physical audits. Channel quantities are what's *listed*, not what's *available*. The entire purpose of reconciliation is to flag where listed ≠ actual.

## Assumptions

- CSV column headers are lower-cased and trimmed automatically; minor naming variations are handled.
- Warehouse stock is treated as the source-of-truth quantity.
- Missing Ajio/Myntra codes are expected (thread states ~60% mapping completeness) and surfaced as issues rather than silently ignored.
- "Stale" threshold is set to 7 days based on the current 2x/week manual update cadence.
- In-memory storage is acceptable for this MVP; persistence is a V2 concern.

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
| Stale data decisions | `STALE_SYNC` flags any channel data older than 7 days |
| Unmappable Myntra returns | `ResolveByExternal()` allows reverse lookup from marketplace code to canonical SKU |

## V2 Roadmap (Not Implemented)

- **Live API connectors**: Shopify Admin API, Myntra Partner API, Ajio Seller API for real-time stock pulls.
- **Persistent storage**: PostgreSQL with migration tooling.
- **Scheduled reconciliation**: Cron-based daily runs with Slack/email alerting.
- **Return reason normalisation**: NLP-based clustering of free-text return reasons into standard categories.
- **Channel stock allocation engine**: Given warehouse stock, optimally split across channels based on sell-through rates.
- **Dashboard UI**: React frontend consuming the existing JSON API.
