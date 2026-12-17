# AGENTS.md

This file defines working rules for AI agents and contributors in this repository.

## Project identity

This repository contains **TigerOS**, a self-hostable application hosting platform.

TigerOS is not merely a Discord bot panel or a Docker dashboard. Discord bots are the first supported workload type, but the platform must remain generic: applications may be bots, websites, APIs, workers, databases, or custom OCI workloads.

The repository name and local folder are historical (`discordbothostingplatform`); public project documentation uses **TigerOS** and the GitHub repository `Tiiker1/tigeros`.

## Read before working

Before changing code or documentation, read:

1. This file.
2. `README.md`.
3. `docs/ARCHITECTURE.md`.
4. `docs/SECURITY.md`.
5. `docs/ROADMAP.md`.
6. Relevant decision records in `docs/decisions/`.
7. Relevant existing code and tests in the area being changed.

Do not assume a file or feature does not exist. Inspect the repository first.

## Scope discipline

Work in the current roadmap phase. Do not implement future phases early unless explicitly requested.

Current phase: **Phase 2 — backend foundation**.

Phase 1 is complete. Phase 2 delivers the API server, PostgreSQL connection, versioned migrations, core models, centralized error handling, OpenAPI baseline, and API/database integration tests. Implementation is complete locally and awaiting CI verification. Do not implement authentication, agent operations, runtime integration, installer logic, or full dashboard features during Phase 2 unless a later phase explicitly requires them.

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
12. Never expose unrestricted host operations through the API or agent.
13. Explain security-sensitive decisions.
14. Report limitations honestly.
15. Prefer boring, auditable designs over clever ones.

## Security rules

Assume hosted applications and users can be malicious.

- Customer workloads must never run as root.
- Do not expose the container runtime socket, host filesystem, host PID namespace, host network namespace, or privileged system interfaces to customers.
- Do not allow arbitrary host commands from the web panel.
- Agent operations must be explicit, typed, authenticated, authorized, and audited.
- Keep secrets out of logs and API responses.
- Path operations must reject traversal and symlink escapes.
- Resource limits are part of correctness, not an optional enhancement.
- Containers alone are not complete isolation for hostile multi-tenant workloads; document this honestly.

## Architecture rules

- Keep control plane, node agent, runtime backends, storage, networking, and UI modules separate.
- The control plane must not depend directly on a concrete container runtime.
- All runtimes implement the common runtime interface in `docs/ARCHITECTURE.md`.
- The node agent must work in standalone and distributed deployments using the same protocol.
- The ISO installer and existing-Linux installer must consume the same release artifacts.
- Do not add Redis, Prometheus, Loki, gVisor, Firecracker, or distributed scheduling without a demonstrated need and an approved decision record.

## Git rules

- Make logical commits after completed milestones.
- Use semantic versioning.
- Do not claim production readiness before security and recovery requirements are tested.
- Do not report unexecuted tests as successful.
- Clearly identify untested functionality.

## Communication rules

When a decision materially affects security, compatibility, or long-term architecture:

1. State the problem.
2. List reasonable alternatives.
3. Recommend a default.
4. Document the decision in `docs/decisions/`.

Do not ask about minor implementation details. Choose sensible defaults and document them.

If a task is too large, split it into smaller tasks and complete them in roadmap order.
