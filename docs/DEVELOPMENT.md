# TigerOS Development

> Status: Phase 2 complete; Phase 3 — authentication and permissions is next.

## Working rules

Read `AGENTS.md` before making changes. Work only in the current roadmap phase unless explicitly instructed otherwise.

Current phase: Phase 3 authentication and permissions. Phases 0-2 tooling and verification remain valid. Do not add agent operations, runtime integration, installer logic, or full dashboard features yet.

Phase 3 adds password hashing, sessions, secure cookies, CSRF protection, RBAC, initial administrator setup, login rate limiting, audit events, and security tests.

## Pinned toolchain

| Tool | Version | Source |
|---|---:|---|
| Go | 1.27.5 | `go.mod` |
| Node.js | 26.14.0 | `.nvmrc` |
| npm | 11.21.3 | bundled with Node.js 26.14.0 |
| React | 19.3.1 | `web/dashboard/package.json` |
| Vite | 8.4.4 | `web/dashboard/package.json` |
| TypeScript | 6.0.3 | `web/dashboard/package.json` |
| Tailwind CSS | 4.3.5 | `web/dashboard/package.json` |
| ESLint | 10.17.0 | `web/dashboard/package.json` |
| Prettier | 3.10.3 | `web/dashboard/package.json` |
| PostgreSQL | 17-alpine image | `deployments/development/docker-compose.yml` |

TypeScript is pinned to 6.0.3 because `typescript-eslint` 8.76.0 declares support for TypeScript `<6.1.0`; TypeScript 7 was intentionally not used.

## Prerequisites

- Go 1.27.5 available as `go`.
- Node.js 26.14.0 and npm available as `node` and `npm`.
- Docker with Compose for the local PostgreSQL service.
- Git.

On this Windows development machine Go was installed to `C:\Program Files\Go\bin`; add that directory to `PATH` or invoke the binaries by full path.

A Linux environment is required later for containerd, cgroups v2, AppArmor, seccomp, and installer validation.

## Local configuration

Copy the example environment file and adjust it if needed:

```powershell
Copy-Item .env.example .env
```

`.env` is ignored by Git. The example contains development-only defaults, not production secrets.

Environment variables:

| Variable | Default | Purpose |
|---|---|---|
| `TIGEROS_API_ADDR` | `127.0.0.1:8080` | API listen address |
| `TIGEROS_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |
| `TIGEROS_DATABASE_URL` | unset | Full DSN; overrides the discrete database variables |
| `TIGEROS_DB_HOST` | `127.0.0.1` | PostgreSQL host |
| `TIGEROS_DB_PORT` | `5432` | Local PostgreSQL port |
| `TIGEROS_DB_NAME` | `tigeros_dev` | Local database name |
| `TIGEROS_DB_USER` | `tigeros` | Local database user |
| `TIGEROS_DB_PASSWORD` | `change-me-dev-only` | Local development password only |
| `TIGEROS_DB_SSLMODE` | `disable` | PostgreSQL SSL mode |
| `TIGEROS_TEST_DATABASE_URL` | unset | Disposable database used by integration tests |

The API connects to PostgreSQL on startup, applies pending migrations, and fails closed if the database is unavailable.

## Running the API

```powershell
go run ./cmd/api
```

Endpoints:

- `GET /healthz` — liveness, no dependency checks
- `GET /readyz` — checks PostgreSQL connectivity
- `GET /api/v1/version` — service name and build version

All responses include `X-Request-ID`. The API applies migrations before listening.

The API binds to loopback by default and logs JSON to stdout. Use `Ctrl+C` for graceful shutdown.

## Running the dashboard

Terminal 1:

```powershell
go run ./cmd/api
```

Terminal 2:

```powershell
cd web/dashboard
npm install
npm run dev
```

Open the URL printed by Vite. The dashboard calls `/api/healthz`; Vite proxies `/api` to `http://127.0.0.1:8080`.

The dashboard currently displays real API health and explicitly states that no hosting features are enabled. It contains no fake statistics.

## Local PostgreSQL

```powershell
docker compose -f deployments/development/docker-compose.yml up -d
docker compose -f deployments/development/docker-compose.yml ps
docker compose -f deployments/development/docker-compose.yml down
```

PostgreSQL is bound to `127.0.0.1` only. The compose file creates both `tigeros_dev` and a disposable `tigeros_test` database. The default password is development-only and must not be reused in production.

Docker was not available in the development environment, so this compose file was not executed locally. CI uses an equivalent disposable PostgreSQL service.

## Backend checks

Use explicit package patterns so Go does not traverse `web/dashboard/node_modules`:

```powershell
gofmt -l cmd internal tests
go vet ./cmd/... ./internal/... ./tests/...
go test ./cmd/... ./internal/... ./tests/...
go build ./cmd/... ./internal/... ./tests/...
```

To include integration tests locally, start the development PostgreSQL service and set a disposable database URL:

```powershell
$env:TIGEROS_TEST_DATABASE_URL="postgres://tigeros:change-me-dev-only@127.0.0.1:5432/tigeros_test?sslmode=disable"
go test ./tests/integration/... -race
```

To include the race detector (requires cgo and a C compiler):

```powershell
$env:CGO_ENABLED="1"
go test ./cmd/... ./internal/... ./tests/... -race
```

The local Windows environment did not have `gcc`, so race-enabled tests were not executed locally. CI runs them on Ubuntu.

## Dashboard checks

```powershell
cd web/dashboard
npm ci
npm run lint
npm run format:check
npm run build
```

Additional scripts:

```powershell
npm run dev
npm run preview
npm run lint:fix
npm run format
```

## CI

CI is defined in `.github/workflows/ci.yml`.

- Backend job: formatting (`cmd`, `internal`, and `tests`), vet, race-enabled tests, build using explicit package patterns. It provides a disposable PostgreSQL 17 service for integration tests.
- Dashboard job: `npm ci`, lint, formatting check, build.

Remote CI status must be checked after pushing. A local pass does not replace a GitHub Actions pass.

Phase 1 verification: GitHub Actions runs `50075914023` and `50076231984` passed both jobs. The second run used `checkout@v7`, `setup-go@v7`, and `setup-node@v7`.

Phase 2 verification: GitHub Actions run `50082696271` passed both jobs, including race-enabled API and database integration tests against PostgreSQL 17.

## Implemented in Phase 1

- Go module `github.com/Tiiker1/tigeros`.
- `cmd/api` with graceful shutdown and health endpoints.
- `cmd/agent` and `cmd/cli` as explicit not-implemented stubs.
- `internal/logging` structured JSON logger.
- `internal/health` liveness/readiness handlers.
- `internal/version` build version helper.
- React/TypeScript/Vite/Tailwind dashboard foundation.
- CI, linting, formatting, pinned versions, and initial unit tests.

## Implemented in Phase 2

- PostgreSQL connection configuration and startup connectivity check.
- Embedded, versioned `up`/`down` SQL migrations with a ledger and advisory lock.
- User, application, node, deployment, and audit models with repositories.
- API router with `/api/v1/version`, request IDs, and centralized JSON error handling.
- OpenAPI baseline in `docs/api/openapi.yaml`.
- Repository integration tests against a disposable PostgreSQL database.

## Not implemented

- Authentication, sessions, and RBAC.
- Agent registration, heartbeats, or operations.
- Runtime integration.
- Full dashboard navigation and management pages.
- Storage, networking, backups, updates, installer, or ISO.

## Testing policy

- **Unit tests:** individual modules (initial tests added in Phase 1).
- **Integration tests:** API + database, agent + control plane, agent + runtime, deployments, lifecycle, storage (Phase 2+).
- **Security tests:** auth/authz bypass, privilege escalation, traversal, resource limits, network isolation, secret exposure, privilege restrictions (Phase 3+).
- **Installation tests:** disposable VMs for Debian, Ubuntu, Proxmox VM, bare metal/ISO, reinstall, upgrade, backup, restore, uninstall (Phase 9+).

Rules:

- Record what was actually run.
- Identify untested functionality.
- Do not report a skipped test as passed.
- Security-critical changes require security tests before merge.

## Documentation workflow

When changing a component:

1. Update relevant docs in the same change.
2. Update `docs/decisions/` for significant design choices.
3. Keep `README.md` status accurate.
4. Keep `docs/ROADMAP.md` phase status accurate.
5. Review for contradictions with `docs/ARCHITECTURE.md` and `docs/SECURITY.md`.

## Definition of done

A task is done when:

- Code or documentation is complete.
- Tests relevant to the change pass and are recorded.
- Documentation is updated.
- No secrets are committed.
- No fake or misleading implementation remains.
- Security implications are explained.
- Build and CI are green.
