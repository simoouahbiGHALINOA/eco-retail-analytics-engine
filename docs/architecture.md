# Retail sales analytics architecture

`internal/analyticsengine` computes a reproducible report from transaction rows, optional inventory snapshots, and caller-supplied window boundaries. Transactions use a half-open `[from, until)` window. Revenue uses integer cents with checked multiplication and addition; the report also exposes item-level units, revenue, average daily unit demand, and days of supply where an inventory snapshot exists.

Rows are grouped by store and SKU. Inventory-only records remain visible with no recent sales and no fabricated demand. The result sorts by revenue descending, units descending, then store and SKU. Input validation happens before output is returned; the package accesses no clock, database, network, or filesystem.

`cmd/demo` uses invented sales, stock, and prices to illustrate the API. Its sample values are not real-world sales data or forecasts. `docs/index.html` is static documentation and the Pages workflow uploads only the `docs/` directory.
