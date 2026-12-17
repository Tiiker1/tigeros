# TigerOS Development

> Status: Phase 1 complete; Phase 2 — backend foundation is next.

## Working rules

Read `AGENTS.md` before making changes. Work only in the current roadmap phase unless explicitly instructed otherwise.

Current phase: Phase 2 backend foundation. Phase 1 tooling and verification remain valid. Do not add authentication, agent operations, runtime integration, installer logic, or full dashboard features yet.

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
| `TIGEROS_DB_HOST` | `127.0.0.1` | Reserved for Phase 2 |
| `TIGEROS_DB_PORT` | `5432` | Local PostgreSQL port |
| `TIGEROS_DB_NAME` | `tigeros_dev` | Local database name |
| `TIGEROS_DB_USER` | `tigeros` | Local database user |
| `TIGEROS_DB_PASSWORD` | `change-me-dev-only` | Local development password only |

The API does not connect to PostgreSQL yet. Database variables are reserved for Phase 2.

## Running the API

```powershell
go run ./cmd/api
```

Endpoints:

- `GET /healthz`
- `GET /readyz`

Both return JSON with `status`, `service`, `version`, and `time`. They are read-only and do not inspect dependencies yet.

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

PostgreSQL is bound to `127.0.0.1` only. The default password is development-only and must not be reused in production.

Docker was not available in the Phase 1 development environment, so this compose file was not executed locally during Phase 1 verification.

## Backend checks

Use explicit package patterns so Go does not traverse `web/dashboard/node_modules`:

```powershell
gofmt -l cmd internal
go vet ./cmd/... ./internal/...
go test ./cmd/... ./internal/...
go build ./cmd/... ./internal/...
```

To include the race detector (requires cgo and a C compiler):

```powershell
$env:CGO_ENABLED="1"
go test ./cmd/... ./internal/... -race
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

- Backend job: formatting (`cmd` and `internal`), vet, race-enabled tests, build using explicit package patterns.
- Dashboard job: `npm ci`, lint, formatting check, build.

Remote CI status must be checked after pushing. A local pass does not replace a GitHub Actions pass.

Phase 1 verification: GitHub Actions runs `50075914023` and `50076231984` passed both jobs. The second run used `checkout@v7`, `setup-go@v7`, and `setup-node@v7`.

## Implemented in Phase 1

- Go module `github.com/Tiiker1/tigeros`.
- `cmd/api` with graceful shutdown and health endpoints.
- `cmd/agent` and `cmd/cli` as explicit not-implemented stubs.
- `internal/logging` structured JSON logger.
- `internal/health` read-only health handler.
- `internal/version` build version helper.
- React/TypeScript/Vite/Tailwind dashboard foundation.
- CI, linting, formatting, pinned versions, and initial unit tests.

## Not implemented

- Database connection, migrations, and models.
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
