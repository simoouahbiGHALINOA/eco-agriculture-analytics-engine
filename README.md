# eco-agriculture-analytics-engine

A streaming analytics engine that computes reproducible aggregates with bounded windows.

## Domain

This repository implements agricultural operations behavior around fields and observation records.

## Run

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

## Architecture

- Typed domain model
- Explicit validation and invariants
- Deterministic core logic
- Command-line demonstration
- Unit tests
- GitHub Actions CI
