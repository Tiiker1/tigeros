# ADR 0004 — PostgreSQL as the primary database

- Status: Accepted
- Phase: 0

## Context

The platform needs durable storage for users, applications, nodes, deployments, settings, and audit events.

## Options considered

1. PostgreSQL.
2. SQLite.
3. MySQL/MariaDB.
4. Embedded key-value store.

## Decision

Use PostgreSQL as the required primary database in standalone mode. Use versioned migrations from the beginning.

Redis is not introduced without demonstrated need.

## Consequences

- Standalone installation includes PostgreSQL configuration and backups.
- Distributed mode has a clear shared-state path.
- More operational complexity than SQLite.
- Backup consistency must be designed and tested.

## Validation

Phase 2 verifies migration up/down behavior and API/database integration tests.
