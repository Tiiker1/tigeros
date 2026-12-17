# TigerOS Database

> Status: Phase 2 baseline.

PostgreSQL is the required primary database. Phase 2 introduces connections, versioned migrations, core models, and repositories. Authentication uses these tables in Phase 3.

## Connection configuration

`TIGEROS_DATABASE_URL` takes precedence. When absent, the API builds a URL from:

| Variable | Default |
|---|---|
| `TIGEROS_DB_HOST` | `127.0.0.1` |
| `TIGEROS_DB_PORT` | `5432` |
| `TIGEROS_DB_NAME` | `tigeros_dev` |
| `TIGEROS_DB_USER` | `tigeros` |
| `TIGEROS_DB_PASSWORD` | `change-me-dev-only` |
| `TIGEROS_DB_SSLMODE` | `disable` |

Defaults are development-only. Production must use secure credentials and an appropriate SSL mode.

The API applies pending migrations on startup and fails closed if the database is unavailable or migrations fail.

## Migration model

Migrations are versioned SQL files embedded into the binary:

```text
internal/database/migrations/
  0001_initial.up.sql
  0001_initial.down.sql
```

Applied versions are recorded in `schema_migrations`. A PostgreSQL advisory lock serializes concurrent migration attempts.

Migration operations:

- `database.MigrateUp(ctx, db)` applies all pending migrations.
- `database.MigrateDown(ctx, db, target)` rolls back to a target version.
- `database.CurrentVersion(ctx, db)` returns the highest applied version.

Each migration runs in a transaction together with its `schema_migrations` record.

## Core tables

| Table | Purpose |
|---|---|
| `users` | Accounts, roles, and password hashes |
| `applications` | Generic hosted application records and configuration |
| `nodes` | Node agent identity, health, and resource metadata |
| `deployments` | Deployment/lifecycle records |
| `audit_events` | Structured administrative and system actions |
| `schema_migrations` | Applied migration versions |

Application `config` and `resource_limits` are JSONB objects. `environment_refs` is a JSONB array of secret references; raw secret values must not be stored there.

## Status enums

- Applications: `created`, `installing`, `starting`, `running`, `stopping`, `stopped`, `restarting`, `failed`, `deleting`.
- Nodes: `unknown`, `online`, `offline`.
- Deployments: `pending`, `running`, `completed`, `failed`, `cancelled`.
- Users: `owner`, `admin`, `user`.

Database constraints enforce these sets. Repository methods validate them before issuing writes.

## Local development

```powershell
docker compose -f deployments/development/docker-compose.yml up -d
```

The compose file creates `tigeros_dev` and `tigeros_test`. Integration tests use `tigeros_test` and truncate its tables. Never point tests at a database containing real data.

## Integration tests

Set `TIGEROS_TEST_DATABASE_URL`, then run:

```powershell
go test ./tests/integration/... -race
```

Tests skip when the variable is absent. CI provides a disposable PostgreSQL service and executes them.

## Backups

Backup design is a Phase 11 deliverable. At this stage there is no supported backup or restore command. Do not treat development data as durable.
