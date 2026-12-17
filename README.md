# TigerOS

TigerOS is a self-hostable, security-focused application hosting platform.

It provides a Linux-based installation experience, a web control panel, a Go API, a Go node agent, an application runtime abstraction, and infrastructure for isolated application workloads. The first workload focus is Discord bots, but the platform is designed for generic applications from the beginning.

> **Status: Phase 2 complete; Phase 3 — authentication and permissions is next.** PostgreSQL connection, migrations, core models, repositories, API error handling, OpenAPI documentation, and API/database integration tests are implemented and verified in CI. Authentication, node agent operations, runtime integration, installer logic, and full dashboard functionality are still not implemented.

The public repository is [Tiiker1/tigeros](https://github.com/Tiiker1/tigeros). The local folder name is historical.

## Goals

- Install on infrastructure owned by the user: homelabs, Proxmox VMs, KVM VMs, bare metal, Debian servers, and Ubuntu servers.
- Operate independently without an external cloud service.
- Manage applications through a polished, responsive web dashboard.
- Support Discord bots, Python/Node.js applications, websites, APIs, workers, custom OCI images, and future runtimes.
- Treat hosted code as malicious and enforce isolation, least privilege, resource limits, audit logging, and safe recovery.
- Keep stand-alone single-server installs and future distributed multi-node installs architecturally compatible.

## Installation methods

TigerOS will support two installation methods that install the same platform release artifacts:

1. **Existing Linux installer** for supported Debian and Ubuntu systems.
2. **Bootable Debian 13 installation ISO** for VMs and bare metal.

 Neither method requires Proxmox-specific platform functionality.

## Architecture at a glance

```text
Web dashboard (React/TypeScript/Vite/Tailwind)
        |
        | HTTPS / REST + WebSocket
        v
Control plane (Go API, PostgreSQL)
        |
        | authenticated, typed node protocol (mTLS planned)
        v
Node agent (Go)
        |
        | common runtime interface
        v
Runtime backend (initial: containerd/OCI)
        |
        v
Isolated applications (non-root, seccomp, AppArmor, cgroups v2)
```

Standalone mode runs the control plane, PostgreSQL, node agent, runtime, and applications on one machine. Distributed mode will allow one control server to manage multiple worker nodes using the same agent protocol.

## Repository structure

```text
AGENTS.md                  Agent/contributor working rules
README.md                  Project overview
go.mod                     Go module (github.com/Tiiker1/tigeros)
.github/workflows/ci.yml   Formatting, lint, test, and build CI
cmd/api/                   API entrypoint with health, readiness, and version routes
cmd/agent/                 Explicit not-implemented stub
cmd/cli/                   Explicit not-implemented stub
internal/api/              HTTP router, request IDs, and server construction
internal/apierror/         Centralized JSON error contract
internal/config/           Environment configuration and validation
internal/database/         PostgreSQL connection and embedded migrations
internal/models/           Core resource records
internal/repository/       Explicit SQL repositories for core records
internal/{health,logging,id,version}/  Supporting foundations
web/dashboard/             React + TypeScript + Vite + Tailwind dashboard
docs/api/                  OpenAPI contract
runtimes/                  Reserved for future runtime adapters
installer/                 Reserved for installer implementation
infrastructure/            Reserved for systemd/AppArmor/seccomp/nftables config
deployments/development/   Local PostgreSQL development environment
tests/integration/         API and database integration tests
```

Placeholder directories are intentionally minimal. Empty modules will be added when their first real implementation exists.

## Documentation

- [Architecture](docs/ARCHITECTURE.md)
- [Security](docs/SECURITY.md)
- [Roadmap](docs/ROADMAP.md)
- [Development](docs/DEVELOPMENT.md)
- [API](docs/API.md)
- [Database](docs/DATABASE.md)
- [Decision records](docs/decisions/)

## Current status

Phase 2 adds the backend foundation:

- Go 1.27.5 module with structured JSON logging and request IDs
- `/healthz`, `/readyz`, and `/api/v1/version` endpoints on `127.0.0.1:8080` by default
- PostgreSQL connection, validation, and embedded versioned migrations
- User, application, node, deployment, and audit models with explicit SQL repositories
- Centralized JSON error responses that do not expose internal causes
- OpenAPI baseline and API/database integration tests
- React/TypeScript/Vite/Tailwind dashboard that displays real API health
- CI for formatting, vetting, race-enabled tests, database integration tests, linting, and builds

The following are **not implemented yet**:

- Authentication and RBAC
- Functional node agent
- containerd integration
- Full dashboard pages and navigation
- Application templates
- Linux installer or ISO
- Backup/update systems
- Production security validation

See [docs/ROADMAP.md](docs/ROADMAP.md) for the ordered implementation plan and [docs/SECURITY.md](docs/SECURITY.md) for known risks and unresolved decisions.

## License

License selection is pending. Do not assume this project is released under a specific license until a `LICENSE` file is added.
