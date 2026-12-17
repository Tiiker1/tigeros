# ADR 0011 — Go module and toolchain

- Status: Accepted
- Phase: 1

## Context

Phase 1 needs a reproducible Go foundation with no external dependencies yet.

## Options considered

1. Use the GitHub repository path as the module path.
2. Use a neutral internal module path such as `tigeros`.
3. Use separate modules per component.

## Decision

Use module path `github.com/Tiiker1/tigeros` and pin Go `1.27.5` in `go.mod`.

Keep all Phase 1 code dependency-free using the standard library:

- `log/slog` for structured JSON logging.
- `net/http` for the health API.
- `testing` for unit tests.

Use one module for API, agent, CLI, and internal packages. Split only if a concrete build/deploy reason appears later.

## Consequences

- Imports remain valid when the repository is cloned from GitHub.
- CI can use `go-version-file: go.mod`.
- No supply-chain surface from third-party Go modules in Phase 1.
- Database driver and other dependencies will be introduced deliberately in later phases.

## Validation

`gofmt -l cmd internal`, `go vet ./cmd/... ./internal/...`, `go test ./cmd/... ./internal/...`, and `go build ./cmd/... ./internal/...` passed locally on 2026-12-17. Race-enabled tests were not run locally because `gcc` was unavailable; CI runs them on Ubuntu.
