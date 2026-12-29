# Architecture (draft)

This document describes the intended shape of TigerOS. It is a living starting point, not a finished design.

## Goal

A small home-hosting platform with minimal dependencies that can grow later.

- **Now:** one machine, home use, a few apps, easy to understand and run.
- **Later:** stronger auth, isolation, and operations for production, and multi-node setups.

## No container runtime

TigerOS runs apps as **native OS child processes**, not containers.

Why:
- Minimal third-party software: no Docker daemon, no Podman, no containerd, no CNI, no container images registry requirement.
- Go standard library (`os/exec`) does the work.
- Works on Linux, Windows, and macOS with the same core code.

See `docs/decisions/0001-native-processes-no-containers.md` for the full tradeoff analysis.

## Core layout

```
API / CLI / future Web UI  ->  TigerOS API  ->  Process Runner  ->  child OS processes
                                    |
                                  Store
```

- **API/server:** one Go binary (`cmd/tigeros`), serving JSON over HTTP.
- **Store:** interface `internal/store.Store` so SQLite can be added behind it without rewriting handlers. Currently in-memory only.
- **Runner:** `internal/runner.Runner` manages `exec.Cmd` child processes:
  - starts executable directly with argv slice (no shell)
  - passes only an allowlist of host env vars (`PATH`, `HOME`, `SystemRoot`, etc.) plus explicit app env
  - captures stdout/stderr into a bounded in-memory ring buffer (64 KiB per app)
  - stops via `SIGTERM` on Unix (`Kill` on Windows), with a 5s grace period before `Kill` on Unix
  - tracks process lifetime independently of HTTP request contexts
  - reports unexpected exits back to the server via callback to update `App.Status`

## App model

- `id` (UUID)
- `name`
- `command` (array: executable first, arguments after)
- `work_dir` (optional working directory)
- `env` (map; write-only via API, never serialized back)
- `status` (`stopped`, `running`, `error`)
- `created_at`, `updated_at`

## Security reality (current)

Plain child processes are **not** a strong security boundary:
- Apps run as the same OS user as TigerOS.
- Apps can read files that user can read and make network connections.
- Stdout/stderr log buffers are in-memory and can contain secrets an app prints (they are returned to callers of `/logs`; protect the API).

Safe defaults already in place:
- Binds to `127.0.0.1` by default.
- No shell interpretation of command arguments.
- Env values redacted from app API responses.
- Host environment variables not blindly inherited by apps.

Needed before production or hosting untrusted users on Linux:
- Authentication and TLS.
- Run each app as a separate non-root Unix user (or dedicated unprivileged user).
- cgroup v2 limits for CPU, memory, and process count.
- Filesystem scoping (working directories under a dedicated root, permissions, optionally mount namespaces / `chroot` without an external runtime).

## How this grows to production and multi-node later

Because apps are managed behind `Runner` and state behind `Store`, we do not need to rewrite the control plane to add nodes later:

1. **Single node + persistence:** replace in-memory store with SQLite behind `Store`. Keep one `tigeros` binary.
2. **Production single node:** add auth, TLS, systemd service for TigerOS itself, Linux user/cgroup isolation in the Linux runner implementation, disk log rotation or journald.
3. **Multi-node:**
   - Run a small `tigeros-agent` process on each worker machine (same Go binary with a different mode, or separate small binary sharing `internal/runner`).
   - The central TigerOS control plane talks to node agents over authenticated HTTPS (mTLS or bearer tokens per node).
   - Apps are assigned to a node (`node_id` field later). Control plane stores desired state; agents report actual process state.
   - Each agent spawns local child processes using the same runner code. No external orchestrator needed.
4. **What stays deferred until needed:**
   - distributed consensus / Raft
   - Kubernetes or external container orchestration
   - overlay networks
   - multi-tenant billing

## Open decisions

- Persistent store choice and schema (SQLite with pure-Go driver vs CGO `mattn/go-sqlite3`).
- Auth model for home use (local admin password + session cookie vs API tokens).
- Per-app Unix user / cgroup implementation details on Linux.
- Auto-restart policy model (never / on-failure / always, max backoff).
- Port allocation and reverse proxy (built-in simple HTTP reverse proxy in Go stdlib vs external Caddy/nginx).
- Log persistence on disk vs in-memory only.
