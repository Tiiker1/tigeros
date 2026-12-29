# TigerOS Architecture (Simple Edition)

TigerOS runs as a single Ubuntu Server VM in Proxmox. The control plane is one Go
binary serving both the JSON API and the built React dashboard. State lives in one
SQLite file. User applications run as Docker containers behind a typed runtime interface.

## 1. Principles

1. **Simple deployment.** Standard Ubuntu Server install + one CLI script. No custom ISO, no external database server.
2. **Generic workloads.** Discord bots are a common use case, not a special case in the core lifecycle.
3. **Typed operations only.** No arbitrary shell commands, host paths, or raw container configuration from the web panel.
4. **Runtime independence.** The control plane depends on `internal/runtime.Runtime`, not on Docker directly.
5. **Hostile workload assumption.** Containers are unprivileged, capped, and resource-limited; limitations are documented.
6. **Boring and auditable.** Explicit SQL, explicit HTTP routes, narrow privileged operations.

## 2. System context

```mermaid
flowchart TB
    Browser["Browser :8443"] -->|"HTTPS · cookie + CSRF header"| API["Go API + embedded dashboard"]
    subgraph VM["Ubuntu Server VM (Proxmox)"]
        API --> Auth["internal/auth<br/>bcrypt, sessions, CSRF, RBAC"]
        API --> Store[("SQLite<br/>internal/store/sqlite")]
        API --> Runtime["internal/runtime.Runtime"]
        Runtime --> Docker["internal/runtime/docker<br/>fixed docker CLI args"]
        Docker --> Apps["Unprivileged OCI containers<br/>UID 65532 · cap-drop ALL"]
    end
```

- One binary: `/opt/tigeros/tigeros-api` (Linux amd64, `CGO_ENABLED=0`).
- Dashboard static assets: `/opt/tigeros/web`, served by the API with SPA fallback and
  path/symlink traversal checks.
- SQLite database: `/var/lib/tigeros/tigeros.db` (WAL mode, foreign keys on, migrations embedded).
- Service account: `tigeros` (system user, member of `docker` group — see Security).
- Configuration: `/etc/tigeros/api.env` and `/etc/tigeros/admin.env` (both `0600`).

## 3. Package boundaries

```text
cmd/tigeros-api        Entrypoint, signal handling, wiring
internal/api           chi router, middleware, handlers, static dashboard serving
internal/auth          Password hashing, sessions, cookies, CSRF, rate limiting
internal/config        Environment parsing and validation
internal/runtime       Runtime interface, Docker adapter, mock adapter
internal/store         Store interface, SQLite implementation, in-memory test store
internal/id            Random ID generation
internal/logging       Structured JSON logging
internal/version       Build version
web/dashboard          React + TypeScript + Vite + Tailwind UI
install.sh             Interactive / CLI installer for Ubuntu Server
```

## 4. Authentication and authorization

- `golang.org/x/crypto/bcrypt` for password hashing.
- Opaque 32-byte session tokens; only SHA-256 hashes are stored.
- `tigeros_session` cookie: `HttpOnly`, `Secure` when TLS is enabled, `SameSite=Lax`.
- `tigeros_csrf` cookie: readable by JS; unsafe requests must send `X-CSRF-Token`.
- Login failures are rate-limited per IP and email.
- Roles: `admin` and `user`. Users manage only their own apps; admins manage all apps,
  users, and audit events. Authorization is deny-by-default in each handler.
- Initial admin comes from `TIGEROS_INITIAL_ADMIN_EMAIL` / `TIGEROS_INITIAL_ADMIN_PASSWORD`
  in `/etc/tigeros/admin.env` when the user table is empty. `/api/v1/auth/setup` works
  only while zero users exist.

## 5. Runtime abstraction

`internal/runtime.Runtime` exposes typed operations only:

```text
Create(spec) -> runtime id
Start(id) / Stop(id) / Restart(id) / Delete(id)
Inspect(id) -> state
Logs(id, lines) -> []string
Ping(ctx) -> error
```

The Docker adapter uses `exec.CommandContext` with fixed argument slices — never a shell.
Container defaults:

- `--user 65532:65532`, `--cap-drop ALL`, `--security-opt no-new-privileges`
- `--network tigeros` (created idempotently at startup)
- CPU and memory limits from validated application config
- `tigeros.app_id` label
- no host bind mounts, no privileged mode, no host PID/IPC/network namespaces

## 6. Storage

SQLite schema (embedded migration `0001_init.sql`): `users`, `sessions`, `apps`,
`deployments`, `audit_events`, `schema_migrations`. Timestamps are fixed-width UTC
strings so TEXT ordering is chronological; JSON columns hold app env and audit metadata.

`sqlite.New` sets `foreign_keys=ON`, `busy_timeout=5000`, `journal_mode=WAL`, and
`SetMaxOpenConns(1)` to keep PRAGMAs consistent and avoid write-lock contention.

Migrations are idempotent and run on every startup. No separate DB process or credentials
exist.

## 7. Installation flow

`install.sh` is the single release artifact used on the VM:

1. Preflight (root, systemd, required tools) and load any existing `api.env`.
2. Ask up to four questions (email, password, port, TLS) or accept `--yes` / flags.
3. Download `tigeros-linux-amd64.tar.gz` + `SHA256SUMS` from the chosen GitHub release
   (or use `--archive` offline) and verify the checksum.
4. Install Docker from Ubuntu's `docker.io` package if missing.
5. Create the `tigeros` user/directories, generate self-signed TLS and admin credentials
   when absent, write `api.env` and `tigeros.service`, and start the service.

## 8. Networking

- API listens on `:8443` by default, HTTPS with self-signed cert, or HTTP with `--no-tls`.
- Container apps use an internal Docker network and do not publish host ports by default.
- TigerOS does not modify host firewall rules (`ufw`/nftables); configure those on the VM.

## 9. Observability

- Structured JSON logs from the API (`journalctl -u tigeros`).
- Request IDs on API responses and log lines.
- Audit events in SQLite for authentication, authorization failures, and app mutations.
- On-demand application logs through `GET /api/v1/apps/{id}/logs`.
- Secrets are never logged or returned by API responses; the generated admin password
  is shown once to the operator on the console and stored in `0600` `/etc/tigeros/admin.env`.

## 10. Known risks

1. Docker group membership is root-equivalent.
2. Self-signed TLS requires operator trust handling.
3. Containers share the host kernel and are not VM-grade isolation.
4. SQLite is single-node; no replication or automatic backup is included.
5. No host firewall enforcement by default.
6. Proxmox installation and container lifecycle are not yet validated on real infrastructure.
