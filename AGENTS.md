# AGENTS.md

Working rules for AI agents and contributors in this repository.

## Project identity

TigerOS is a simple, self-hostable application hosting platform. Discord bots are the
first common workload, but the platform is generic: applications may be bots, websites,
APIs, workers, or custom OCI workloads.

The folder name `discordbothostingplatform` is historical. Public naming is **TigerOS**.

## Current direction (Simple Edition)

The previous ISO/packaging generation was archived and replaced by a deliberate rewrite:
a **standard Ubuntu Server VM in Proxmox** installed with **one CLI script (`install.sh`)**.

- No custom ISO, preseed, `.deb` packaging, or PostgreSQL server.
- One Linux amd64 Go binary (`tigeros-api`) serves the JSON API and the built React dashboard.
- State is a single SQLite file (`/var/lib/tigeros/tigeros.db`) with embedded migrations.
- Docker runs user applications behind a typed runtime interface.
- `install.sh` asks a short set of questions interactively and supports `--yes` plus flags
  for fully automated CLI installs. It verifies release SHA256 checksums.

Do not reintroduce the archived ISO roadmap as claimed work.

## Read before working

1. This file.
2. `README.md`.
3. `docs/ARCHITECTURE.md`.
4. `docs/SECURITY.md`.
5. `docs/ROADMAP.md`.
6. `docs/decisions/`.
7. Relevant code and tests.

Do not assume a feature does not exist. Inspect the repository first.

## Engineering rules

1. Never overwrite working functionality without justification.
2. Do not create fake implementations or mark unfinished work as complete.
3. Avoid unnecessary abstractions and dependencies.
4. Use established libraries for cryptography, authentication, HTTP security, and database access.
5. Validate all external input.
6. Handle errors explicitly.
7. Write tests for behavior, not implementation details.
8. Update documentation when behavior changes.
9. Keep the repository buildable at every commit.
10. Keep development reproducible.
11. Never commit secrets, credentials, private keys, or real customer data.
12. Never expose unrestricted host operations through the API.
13. Explain security-sensitive decisions.
14. Report limitations honestly.
15. Prefer boring, auditable designs over clever ones.

## Security rules

Assume hosted applications and users can be malicious.

- Customer workloads run as a non-root UID with dropped capabilities and resource limits.
- Do not expose the Docker socket, host filesystem, host PID namespace, host network namespace, or privileged interfaces to users or the web panel.
- Do not allow arbitrary host commands from the web panel.
- All remote operations must be explicit, typed, authenticated, authorized, and audited.
- Keep secrets out of logs and API responses.
- Path operations must reject traversal and symlink escapes.
- Resource limits are part of correctness, not an optional enhancement.
- Containers alone are not complete isolation for hostile multi-tenant workloads; document this honestly.

## Architecture rules

- Keep control plane, runtime abstraction, storage, networking, installer, and UI separate.
- The control plane must not depend directly on a concrete container runtime outside the runtime adapter.
- The installer and CI/release workflow must consume the same release artifacts.
- No Redis, Prometheus, Loki, gVisor, Firecracker, or distributed scheduling without a demonstrated need and an approved decision record.

## Build and verification

- Local development runs on Windows, Linux, or macOS with Go 1.27 and Node.js 22.
- Run `go test ./...`, `go vet ./...`, `go build ./...`, `bash -n install.sh`, and `npm run build` before claiming a change is complete.
- CI additionally runs `gofmt`, `npm run lint`, `npm run format:check`, and `shellcheck install.sh` on Ubuntu.
- Never report unexecuted tests as successful.
- Clearly identify untested functionality, especially Ubuntu Server installation in Proxmox.

## Git rules

- Make logical commits after completed milestones.
- Use semantic versioning.
- Do not claim production readiness before security and recovery requirements are tested.
- Never commit secrets or generated credentials.

## Communication rules

When a decision materially affects security, compatibility, or long-term architecture:

1. State the problem.
2. List reasonable alternatives.
3. Recommend a default.
4. Document the decision in `docs/decisions/`.

Do not ask about minor implementation details. Choose sensible defaults and document them.

If a task is too large, split it into smaller tasks and complete them in roadmap order.
