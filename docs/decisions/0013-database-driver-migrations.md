# ADR 0013 — PostgreSQL driver and migration strategy

- Status: Accepted
- Phase: 2

## Context

Phase 2 needs a production-grade PostgreSQL driver and versioned schema migrations without introducing an ORM or hiding SQL.

## Options considered

1. `database/sql` with `pgx/v5/stdlib` and embedded SQL migrations.
2. GORM or another ORM with automatic migration.
3. `golang-migrate/v4` with an embedded filesystem source.
4. Raw `lib/pq` with unversioned SQL scripts.

## Decision

Use `database/sql` with `github.com/jackc/pgx/v5` v5.13.0 through `pgx/v5/stdlib`.

Implement a small internal migration runner using SQL files embedded with `go:embed`, a `schema_migrations` ledger, and a PostgreSQL advisory lock. Every migration has both `up` and `down` SQL and is applied transactionally.

Do not use an ORM in Phase 2. Repository methods use explicit SQL.

## Consequences

- SQL remains auditable and reviewed.
- No ORM behavior can silently alter schema.
- The migration runner is custom code and requires integration tests.
- Future migration needs (seed data, complex rollbacks) may justify `golang-migrate` later.

## Validation

Unit test covers migration discovery. Integration tests apply up, verify version 1, roll back to version 0, and re-apply against PostgreSQL 17 in CI.
