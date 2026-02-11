# secrets-rotation-orchestrator

Go-based decision engine for secret/key rotation windows and urgency scoring.

## Architecture Intent

Implements a policy-driven lease model to prioritize which secrets should rotate first.

## Implemented Vertical Slice

- Deterministic core decision engine
- Small API/CLI surface for integration
- Unit tests for regression safety
- CI workflow for every push/PR

## Quickstart

```bash
go run ./cmd/cli
```

## Tests

```bash
go test ./...
```
