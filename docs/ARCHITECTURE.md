# TigerOS Architecture

> Status: Phase 2 baseline. This document defines intended architecture and records current implementation status.

Current implementation status: the API binary exposes `/healthz`, `/readyz`, and `/api/v1/version`; it connects to PostgreSQL, applies embedded migrations on startup, and provides repositories for the core resource models. The agent and CLI binaries are explicit not-implemented stubs. The dashboard displays real API health. No authentication, runtime, storage, networking, installer, or distributed functionality exists yet.

## 1. Architectural principles

TigerOS is a self-hosted application hosting platform built around a small control plane, authenticated node agents, replaceable runtime backends, and a web dashboard.

Key principles:

1. **Generic applications first.** Discord bot hosting is a template and user experience focus, not a special case in the core lifecycle.
2. **Hostile workload assumption.** User applications may be malicious. Security controls are design requirements.
3. **Clear trust boundaries.** The web dashboard, control plane, node agent, runtime, and applications are separate components.
4. **No unrestricted host operations.** All remote operations are explicit, typed, validated, authorized, and audited.
5. **Runtime independence.** The control plane and agent depend on a runtime interface, not a concrete container runtime.
6. **One software, two install paths.** The Linux installer and ISO install the same release artifacts.
7. **Single-server now, distributed later.** Standalone and distributed modes use the same architecture and agent protocol.
8. **Observable failures.** Logs, metrics, status transitions, and audit events must explain what happened.

## 2. System context

```text
Administrator / user
        |
        v
Web dashboard (browser)
        |
        | HTTPS: REST + WebSocket
        v
Control plane (Go API + PostgreSQL)
        |
        | authenticated typed node protocol
        v
Node agent (Go, systemd service)
        |
        | runtime interface
        v
Runtime backend (initial: containerd)
        |
        v
Hosted applications (isolated OCI workloads)
```

Supporting infrastructure:

- PostgreSQL stores platform metadata and audit data.
- Caddy or a similar reverse proxy terminates TLS and serves the dashboard/API.
- nftables enforces host and application network policy.
- systemd manages platform services.
- AppArmor, seccomp, and cgroups v2 constrain workloads.
- Backups capture PostgreSQL, application data, and platform configuration.

## 3. Trust boundaries

| Boundary | Trust expectation | Required controls |
|---|---|---|
| Browser -> control plane | Untrusted users | Authentication, RBAC, CSRF where applicable, secure cookies, input validation, rate limits |
| Control plane -> node agent | High-value management channel | Mutual TLS or equivalent, node identity, short-lived credentials, typed operations, replay protection, audit |
| Node agent -> runtime | Privileged local boundary | Narrow privileged operations, no runtime socket exposure to users, explicit allowlists |
| Runtime -> application | Hostile code | Non-root execution, seccomp, AppArmor, cgroups, filesystem isolation, network restrictions |
| User -> application storage | User-scoped only | Path validation, ownership checks, traversal/symlink protection, quotas |
| Installer -> host | Powerful local operation | OS checks, conflict detection, explicit confirmation, logs, no silent overwrites |

No customer-facing component may cross more than one boundary at a time. For example, the dashboard must never call containerd directly.

## 4. Control plane architecture

The control plane owns platform state and policy.

### Responsibilities

- User accounts, sessions, authentication, and RBAC.
- Application metadata, configuration, templates, and desired state.
- Node identity, registration, health, and capacity metadata.
- Deployment records and status transitions.
- Scheduling decisions in future distributed mode.
- Resource allocation and policy evaluation.
- Audit logging.
- Backup/update coordination.
- Platform settings.
- API documentation and client contract.

### Intended internal modules

```text
internal/
  auth/           Authentication, sessions, password hashing, cookie/CSRF policy
  users/          User accounts and profile operations
  permissions/    Role-based permission checks
  applications/   Generic application model and lifecycle intent
  deployments/    Deployment records and result states
  scheduler/      Future placement/resource decisions
  nodes/          Node registry, heartbeats, health state
  runtime/        Runtime-neutral contracts and capability metadata
  storage/        Storage allocation metadata and safe path contracts
  monitoring/     Health summaries and future metrics
  networking/     Port allocation and network policy intent
  audit/          Structured audit events
  updates/        Release compatibility and update coordination
  backups/        Backup metadata and restore coordination
```

These are future module boundaries. Phase 2 creates `config`, `id`, `database`, `models`, `repository`, `api`, and `apierror` packages only where the backend foundation requires them.

### API contract

- REST for resource-oriented operations.
- WebSocket for live console/logs and monitoring updates.
- OpenAPI documentation generated or maintained alongside handlers.
- All request and response structures are explicit and versionable.
- Errors have stable machine-readable codes and safe human-readable messages.

The API must never accept arbitrary shell commands, arbitrary host paths, or raw container runtime configuration.

## 5. Node agent architecture

The node agent is a local service running on each worker node. In standalone mode it runs alongside the control plane.

### Responsibilities

- Register and authenticate the node.
- Send heartbeats and health/resource reports.
- Receive typed deployment instructions.
- Create, start, stop, restart, and delete applications through a runtime backend.
- Collect logs and status.
- Enforce resource and storage policy locally.
- Report runtime and application failures.
- Maintain local state reconciliation when disconnected.

### Operational constraints

- Runs as a restricted systemd service.
- No unrestricted remote shell.
- No arbitrary command execution from the control plane.
- No exposure of container runtime sockets to users or the web panel.
- Only narrowly scoped privileged operations are allowed.
- Agent configuration and credentials are protected by filesystem permissions.
- Every mutating operation is validated, authorized, and audited.

### Node protocol

The initial protocol should be request/response over a mutually authenticated HTTPS connection, with WebSocket or streaming only where live logs require it.

Operations are typed, for example:

```text
RegisterNode
Heartbeat
CreateApplication
StartApplication
StopApplication
RestartApplication
DeleteApplication
GetApplicationStatus
GetApplicationLogs
ApplyNetworkPolicy
ApplyStoragePolicy
```

Protocol messages must include:

- Node identity.
- Request identifier for idempotency and replay protection.
- Timestamp.
- Authenticated actor or service identity.
- Explicit operation name.
- Validated payload schema.
- Result or structured error.

## 6. Runtime abstraction

The platform must not import a concrete runtime throughout its code. The node agent calls a common interface implemented by runtime adapters.

Conceptual interface:

```text
CreateApplication(spec) -> result
StartApplication(id) -> result
StopApplication(id) -> result
RestartApplication(id) -> result
DeleteApplication(id) -> result
GetApplicationStatus(id) -> status
GetApplicationLogs(id, options) -> stream
GetApplicationMetrics(id) -> metrics
```

### Application specification

A runtime-neutral application spec includes:

- Unique application ID.
- Owner/tenant ID.
- Template ID and version.
- Runtime class (for example OCI).
- Image or source artifact reference.
- Startup command/entrypoint selected from template.
- Environment variables supplied through controlled secret handling.
- Resource limits: CPU, memory, PIDs, disk.
- Persistent storage mounts restricted to platform-managed paths.
- Network policy and allowed ports.
- Health check definition.
- Security profile: non-root user, seccomp, AppArmor, capability drop list.

Runtime adapters translate this spec into backend-specific configuration.

### Initial backend: containerd

The initial runtime uses containerd and OCI-compatible images.

Required workload defaults:

- Non-root execution.
- No host filesystem mounts.
- No host PID, IPC, or network namespace.
- No privileged mode.
- Dropped Linux capabilities.
- Seccomp profile.
- AppArmor profile.
- CPU/memory/PID limits through cgroups v2.
- Read-only root filesystem where templates permit.
- Dedicated persistent application data directory.

### Future backends

gVisor and Firecracker are planned as optional stronger-isolation backends. They must implement the same interface. Ordinary containers must not be marketed as complete isolation against malicious multi-tenant workloads.

## 7. Application lifecycle

Application state model:

```text
created -> installing -> starting -> running
                           |           |
                           v           v
                         failed <---- stopping -> stopped
                           |             |
                           v             v
                         deleting      restarting
```

Every transition records:

- Actor (user, agent, or system).
- Timestamp.
- Previous and new state.
- Deployment ID where relevant.
- Error result when failed.

Health is not determined only by process existence. Health checks, agent heartbeats, and runtime status reports combine into application health.

## 8. Storage architecture

Each application receives a dedicated storage directory managed by the platform.

Rules:

- Paths are derived from application IDs, never user-provided absolute paths.
- Operations resolve paths under an approved root and reject traversal.
- Symlinks that escape the approved root are rejected.
- Ownership and permissions are enforced.
- Persistent data survives container recreation.
- Quotas are enforced where the filesystem supports them.
- Backups operate through the platform storage layer, not arbitrary host commands.

## 9. Networking architecture

Networking will be layered:

1. **Host firewall:** nftables default-deny inbound with explicit management/port exceptions.
2. **Reverse proxy:** Caddy or equivalent for TLS, dashboard/API routing, and future application domains.
3. **Application network policy:** Per-application port allocation, conflict detection, and controlled exposure.
4. **Runtime network isolation:** Applications do not automatically receive host networking.

Outbound restrictions are a security requirement but exact enforcement technology remains an outstanding decision.

## 10. Installation architecture

Two installers, one artifact set.

### Existing Linux installer

Target platforms: supported Debian and Ubuntu versions on x86-64.

Installer flow:

1. Detect OS/version/architecture.
2. Check system requirements, storage, and network.
3. Detect existing platform installation.
4. Detect conflicting services and explain resolution.
5. Confirm destructive or privileged actions.
6. Install dependencies and release artifacts.
7. Configure PostgreSQL, API, dashboard/reverse proxy, agent, containerd, firewall, and security profiles.
8. Generate initial credentials securely.
9. Run health checks and emit installation logs.

The installer must not silently overwrite existing configuration.

### Bootable ISO

The ISO is based on Debian 13 minimal and provides guided installation for VMs and bare metal.

It must:

- Use the same release artifacts as the Linux installer.
- Configure networking and disks.
- Install the base OS and platform services.
- Enable the node agent.
- Perform first-boot setup.
- Offer a minimal installation option.

Proxmox is a supported deployment target, not a platform dependency.

## 11. Standalone and distributed modes

### Standalone mode (first release)

One machine runs:

- Web dashboard and reverse proxy.
- Control plane API.
- PostgreSQL.
- Node agent.
- Runtime backend.
- Hosted applications.

State is local to the machine. Simplicity and recoverability are prioritized.

### Distributed mode (future)

One control server manages multiple worker nodes.

Reusable pieces:

- Node registration and identity.
- The same agent protocol.
- Control-plane application/deployment records.
- Health and resource reporting.
- Typed scheduling requests.

Deferred pieces:

- Complex distributed scheduling.
- Cross-node storage orchestration.
- Multi-node log aggregation.
- Advanced distributed networking.

The initial release must not pretend distributed functionality exists.

## 12. Observability

Observability includes:

- Structured JSON logs from API, agent, and installer.
- Application stdout/stderr log collection.
- Deployment events and errors.
- Audit events.
- Node health, CPU, memory, disk, uptime, and heartbeats.
- Application status and health checks.
- Future Prometheus-compatible metrics.

Logs must never include passwords, tokens, private keys, or secrets.

## 13. Update and backup architecture

Releases are versioned with semantic versioning.

Update flow:

1. Check signed release metadata.
2. Verify compatibility.
3. Verify artifact integrity.
4. Apply database migrations.
5. Replace platform services.
6. Run health checks.
7. Roll back where practical.
8. Record update logs and audit events.

Unverified artifacts must never execute.

Backups include PostgreSQL, application metadata, application data, platform configuration, and recovery metadata. Restore procedures must be tested before any release is considered stable.

## 14. Known architectural risks

1. **Container isolation limits:** Ordinary OCI containers are not sufficient for hostile multi-tenant workloads without stronger isolation options.
2. **mTLS key management:** Node identities and CA rotation need concrete design before agent implementation.
3. **Network enforcement:** Outbound restrictions need a chosen enforcement mechanism.
4. **Storage quotas:** ext4/project quotas integration must be validated.
5. **ISO build reproducibility:** Shared artifact pipeline is required to avoid installer drift.
6. **Backup consistency:** Database and application data snapshots require transaction/quiesce strategy.
7. **Privileged agent operations:** Agent must remain narrowly scoped and auditable.
8. **Secret delivery:** Secure injection into workloads without leaking through logs, shell history, or `/proc` needs design.

## 15. Outstanding architectural decisions

- Identity/access model details: platform users vs customer tenants vs service accounts.
- Password hashing library and session token format.
- mTLS certificate authority and rotation mechanism.
- Agent transport framework (plain `net/http`, gRPC, or another authenticated protocol).
- Outbound network restriction technology.
- Container image trust policy and signed image verification.
- Quota technology for per-application disk limits.
- Caddy configuration model and domain/TLS automation boundary.
- Backup encryption and storage destination policy.
- License choice.
- Version numbering mismatch in the original specification: milestone order places security hardening before installation, while the example version list places installation before security hardening. `docs/ROADMAP.md` follows milestone order and records the discrepancy.

These decisions must be resolved in decision records before or during the phase that depends on them.

## 16. Documentation review notes

This baseline was reviewed for contradictions against `README.md`, `SECURITY.md`, and `ROADMAP.md`:

- Discord is consistently described as a template/first workload, not the product scope.
- The ISO and existing installer share artifacts.
- Standalone is first; distributed is future.
- PostgreSQL is required and implemented for metadata and audit storage; Redis is explicitly deferred.
- containerd is initial; gVisor/Firecracker are optional future backends.
- Security constraints are requirements, not optional enhancements.
