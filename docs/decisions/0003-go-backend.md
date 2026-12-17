# ADR 0003 — Go for API and node agent

- Status: Accepted
- Phase: 0

## Context

The control plane and node agent require a performant, statically buildable, maintainable implementation suitable for Linux services.

## Options considered

1. Go for both API and agent.
2. Python for API and agent.
3. Rust for both.
4. Mixed languages.

## Decision

Use Go for the API/control plane and node agent.

REST will be the primary API style. WebSocket will be used for live console/logs and monitoring.

## Consequences

- One language and toolchain for core backend services.
- Good fit for systemd services and static binaries.
- Less flexible than Python for rapid scripting, but stronger operational characteristics.
- Rust was not chosen because team/tooling assumptions in the specification favor Go.

## Validation

Phase 1 pins the Go version in CI and local development. Phase 2+ adds tests for API and agent behavior.
