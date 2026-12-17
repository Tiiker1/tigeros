# ADR 0010 — Deferred infrastructure

- Status: Accepted
- Phase: 0

## Context

Several technologies are useful later but would add complexity before the core platform exists.

Affected technologies:

- Redis for caching/queues/distributed coordination.
- Prometheus-compatible metrics beyond basic Go monitoring.
- Loki/log aggregation.
- gVisor and Firecracker.
- Distributed scheduling.
- Advanced multi-node networking.
- Additional runtimes/templates beyond initial set.

## Options considered

1. Include all from the start.
2. Design extension points now and add components when needed.
3. Exclude permanently.

## Decision

Design extension points now, but do not integrate these systems without demonstrated need and a new decision record.

Initial release uses:

- Basic Go monitoring.
- PostgreSQL only.
- containerd only.
- Single-server standalone deployment.
- Generic runtime/storage/application boundaries that permit later expansion.

## Consequences

- Faster and safer initial implementation.
- Less operational burden for users.
- Requires discipline to avoid leaking future backend assumptions into core interfaces.

## Validation

Architecture review ensures deferred systems are not dependencies of Phase 1-6 functionality.
