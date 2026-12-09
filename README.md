# eco-retail-analytics-engine

An offline sales and inventory analytics library for deterministic store/SKU reporting over an explicit time window.

## What it does

`AnalyzeRetailSales`:

- Filters transaction rows to the half-open interval `[from, until)`.
- Calculates store/SKU units sold and revenue in integer cents, plus report-wide totals.
- Joins optional inventory snapshots to show on-hand units and days of supply.
- Includes stock-only items without inventing sales demand.
- Ranks items by revenue, units, store, and SKU in a stable order.
- Rejects invalid windows, malformed records, duplicate inventory snapshots, and integer overflow.

## Run

```powershell
go run ./cmd/demo
```

The demo data is synthetic: store IDs, SKUs, transaction times, prices, unit counts, and stock values are illustrative and do not describe real sales or customers. This project makes no network calls and reads no external data sources.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Documentation

- [Architecture](docs/architecture.md)
- [Sales and inventory overview](docs/index.html)

The Pages workflow publishes the static `docs/` directory; it does not configure repository Pages settings.
