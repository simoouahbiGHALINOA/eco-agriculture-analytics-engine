# eco-agriculture-analytics-engine

A deterministic Go library for comparing agricultural field observations across seasons. It aggregates crop yield and seed, fertilizer, and water inputs, and calculates field-level yield variance.

## Metrics and units

`analyticsengine.Analyze` accepts one record per field per season. Area is integer square meters, yield is integer kilograms, seed and fertilizer are integer grams, and water is integer liters. A field-season record must have non-empty season and field IDs, positive area, and non-negative yield and inputs; duplicate fields within one season are rejected.

Results are returned in sorted season order with total area, yield, and inputs; area-weighted seasonal yield in kg/ha; and the population variance of individual field yields in (kg/ha)?. Variance is computed from each field's yield-per-hectare rate, not from total yield. Empty input returns an empty result. Invalid records and overflowing integer totals return errors rather than partial results. Field records are sorted before floating-point calculations to keep results stable regardless of input order.

## Run the demo

```powershell
go run ./cmd/demo
```

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Project layout

- `internal/analyticsengine`: validated seasonal domain and analytics
- `cmd/demo`: offline example with field observations
- `docs/architecture.md`: aggregation and metric definitions
- `docs/index.html`: static GitHub Pages overview (served from `main` / `docs`)
