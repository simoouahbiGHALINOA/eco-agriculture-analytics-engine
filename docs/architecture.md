# Agriculture analytics architecture

## Domain flow

The API accepts in-memory field-season observations and returns one metric summary per season. A record carries season and field IDs, area in square meters, crop yield in kilograms, seed and fertilizer in grams, and water in liters. The package validates IDs and non-negative measurements, requires positive area, and permits only one observation for each field in a season. Integer totals are checked for overflow. Invalid input returns an error and no partial result.

## Metric definitions

- **Season totals:** field count, area, yield, seed, fertilizer, and water are summed within each season.
- **Mean yield:** total seasonal yield divided by total area, converted to kilograms per hectare (1 hectare = 10,000 m?). This is area-weighted.
- **Yield variance:** population variance of individual field yields per hectare, in (kg/ha)?. It quantifies yield spread between fields within a season.
- **Ordering:** seasons and fields are sorted before emitting results and calculating floating-point variance, ensuring repeatable output for differently ordered input rows.

## Structure

`internal/analyticsengine` owns validation, season grouping, and metric calculation. `cmd/demo` illustrates the library with static observations. Tests cover multi-season totals, weighted yield, field-level variance, input-order independence, validation, duplicate field records, and overflow. The static site lives in `docs/` and is served from GitHub Pages' legacy `main` / `docs` source; the Pages workflow checks the landing page.
