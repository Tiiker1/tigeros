# Decision 0001: Native OS processes for Node apps, no containers

- Status: accepted
- Date: 2026-12-29 (updated same day to focus first release on Node.js apps)

## Problem

TigerOS originally used Docker. For home use we want minimal third-party software — no Docker daemon, containerd, or Podman — and a setup simple enough to run and manage from a basic web dashboard.

## Alternatives considered

1. **Docker / Podman / containerd:** bundles app runtimes and gives stronger isolation, but requires external daemon/runtime software and more moving parts. Rejected by owner preference.
2. **Direct Linux namespaces/cgroups from Go (no runtime binary):** container-like isolation with only kernel syscalls, but Linux-only and much more complex to get right early. Deferred to later Linux hardening if needed.
3. **Native OS child processes via Go `os/exec`:** zero external runtime daemons, standard library only, simple code, runs real Node.js apps directly. Weaker isolation than containers, which we accept for trusted home use.

## Decision

Run apps directly as native OS child processes:
- Current focus: **Node.js** apps (`node <entry>` in the app's folder).
- Future runtimes (Python etc.) plug in via a per-app `runtime` field and a small switch in `buildCommand`.
- Never pass user input to a shell (`exec.Command("node", entry)`).
- Pass a basic allowlist of OS env vars plus the app's own `env`.
- Never return `env` values from API responses (`appView`).
- Bind to `127.0.0.1` by default until auth is added.

## Consequences

- `node` must be installed on the host running TigerOS, and `npm install` must be run in the app folder beforehand.
- Apps run as the TigerOS OS user and share its filesystem view. Suitable for trusted home workloads only until OS-level user/cgroup isolation is added.
