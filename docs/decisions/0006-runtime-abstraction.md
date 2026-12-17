# ADR 0006 — Runtime abstraction with containerd first

- Status: Accepted
- Phase: 0

## Context

Applications will run through different execution backends over time. The platform must not hardwire itself to a single runtime.

## Options considered

1. Direct Docker Engine integration everywhere.
2. Direct containerd integration everywhere with no abstraction.
3. Runtime interface with containerd as the first adapter.
4. Multiple runtimes from the start.

## Decision

Define a runtime-neutral interface used by the node agent. Implement containerd/OCI as the first backend. gVisor and Firecracker are future optional backends.

The control plane never calls a runtime directly.

## Consequences

- Future runtimes can be added without rewriting application management.
- More initial design work around the application spec and status model.
- Must avoid exposing runtime-specific fields through generic APIs.
- Container isolation limitations must be documented.

## Validation

Phase 4 uses a mock runtime first. Phase 5 verifies the real containerd adapter against the same interface contract.
