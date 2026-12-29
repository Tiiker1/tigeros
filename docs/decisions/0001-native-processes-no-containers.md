# Decision 0001: Run apps as native OS processes instead of containers

- Status: accepted
- Date: 2026-12-29

## Problem

TigerOS originally targeted Docker containers for user apps. For a home-first platform whose owner wants minimal third-party software, requiring Docker (a daemon, container runtime, networking stack, and image tooling) adds a large dependency to install, update, and secure.

The owner asked to avoid Docker and preferably avoid similar container-daemon software altogether.

## Alternatives considered

1. **Docker / Podman / containerd**
   - Pros: strong packaging and filesystem/network isolation, bundles app runtimes inside an image.
   - Cons: requires external daemon/runtime software (Docker daemon + containerd + runc, or Podman + conmon, etc.). More moving parts and elevated privileges. Rejected by owner requirement.

2. **Native Linux namespaces, cgroups, and chroot created directly by Go (no runtime binary)**
   - Pros: container-like isolation using only Linux kernel features and Go syscalls.
   - Cons: Linux-only, substantially more complex, requires root or user-namespace setup and rootfs preparation; harder to reason about security early on. Good candidate for *later* hardening on Linux, not the starting point.

3. **WebAssembly sandbox (e.g. wazero)**
   - Pros: strong sandbox, single Go library, no daemons.
   - Cons: apps must be compiled to WASM; cannot run normal Python/Node Discord bots or arbitrary existing programs. Rejected as the general-purpose model.

4. **Direct native OS processes via Go `os/exec`** (chosen)
   - Pros: zero external runtime/daemon dependencies, standard library only, runs anything that runs as a program on the host, simple code, cross-platform, maps cleanly to per-node agents later.
   - Cons: host must have required language runtimes installed; weaker filesystem/network/process isolation than containers; packaging is "bring your files/binaries" instead of images.

## Decision

Use direct OS child processes via Go's `os/exec` (`internal/runner`) as the execution model.

Rules that follow:
- Execute `command` argv directly — never via a shell.
- Pass a minimal allowlist of host environment variables plus explicit app env vars.
- Never return app `env` values in API responses.
- Bind to `127.0.0.1` by default until auth exists.
- Keep the process runner behind an interface/boundary so Linux-specific hardening (per-app non-root users, cgroups v2, mount/network namespaces via syscalls if ever needed) can be added for production without changing the API model.

## Consequences

- Users run e.g. `python bot.py` or `./myserver` on machines where Python or the binary is installed.
- Multi-node later can be a small TigerOS node agent per machine spawning local child processes, coordinated over HTTPS by a central TigerOS control plane.
- Until per-app Unix users and resource limits are implemented, TigerOS is suitable only for trusted home workloads, run as a non-root user.
