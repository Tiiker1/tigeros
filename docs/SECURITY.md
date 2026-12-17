# TigerOS Security Architecture

> Status: Phase 2 baseline. Controls below are requirements, not claims of implementation.

Phase 2 implementation note: the API is bound to `127.0.0.1:8080` by default and exposes health, readiness, and version endpoints. Those endpoints have no authentication because they expose no sensitive data. The API connects to PostgreSQL, applies migrations, and contains repositories for core records, but no resource endpoints are exposed. Authentication, agent operations, runtime integration, and privileged host operations do not exist yet.

## 1. Security objective

TigerOS will execute user-supplied applications. Those applications may be malicious. The platform must assume:

- Users can make mistakes.
- Accounts can be compromised.
- Uploaded code can attempt escape, privilege escalation, network abuse, or data theft.
- Node-to-control-plane communication can be targeted.
- Backups and logs can leak secrets if not designed carefully.

Security is a primary requirement and must be included in each implementation phase.

## 2. Threat model

### Threat actors

| Actor | Capability | Primary concern |
|---|---|---|
| Malicious end user | Creates/configures applications, uploads code, uses files/API | Escape isolation, steal data, abuse resources, pivot to host/network |
| Compromised user account | Uses legitimate credentials | Unauthorized actions, privilege escalation, secret exposure |
| Compromised application | Runs inside a hosted workload | Container escape, host filesystem/network access, credential theft |
| Network attacker | Observes or intercepts traffic | Credential theft, replay, MITM, service disruption |
| Malicious or compromised node | Runs agent and runtime | False reports, unauthorized access to control plane |
| Supply-chain attacker | Modifies packages, images, or updates | Arbitrary code execution through trusted update path |
| Operator error | Misconfigures installer or firewall | Exposure, data loss, unsafe defaults |

### Assets to protect

- Platform credentials and session tokens.
- Node private keys and CA material.
- PostgreSQL data.
- Application data and environment variables.
- Host filesystem, kernel interfaces, and systemd services.
- Runtime sockets and privileged operations.
- Audit trail integrity.
- Update signing keys and release artifacts.

## 3. Host security requirements

Initial supported host: Debian 13 minimal or supported Ubuntu server.

Required controls:

- Minimal installed packages.
- Restricted service accounts for API, agent, database, and runtime components.
- Secure SSH defaults: key authentication preferred, password authentication disabled where practical, root login disabled.
- nftables default-deny inbound firewall with explicit management exceptions.
- AppArmor profiles for platform services and workloads.
- Seccomp profiles for workloads.
- cgroups v2 for resource limits.
- systemd service hardening:
  - `NoNewPrivileges`
  - `ProtectSystem`
  - `ProtectHome`
  - `PrivateTmp`
  - `RestrictAddressFamilies`
  - capability drops where compatible
- Automatic security updates, with logging and operator control.
- Audit logging for privileged and administrative actions.
- Strict file ownership and permissions for configs, databases, credentials, and application data.
- Secure secret storage; no secrets in source control, logs, or world-readable files.

Management services must not be exposed to public networks by default.

## 4. Application isolation requirements

Every hosted application must have:

- A unique platform identity.
- A non-root execution user.
- An isolated filesystem view.
- Dedicated persistent storage under a platform-managed root.
- CPU, memory, and PID limits.
- Disk quota or equivalent storage limit where supported.
- Restricted network access.
- Seccomp and AppArmor enforcement.
- Controlled environment variables and secret injection.
- No privileged capabilities.

Explicitly forbidden:

- Host filesystem mounts.
- Host PID, IPC, or network namespace.
- Container runtime socket access.
- Arbitrary host paths from users.
- Arbitrary privileged containers.
- Unrestricted outbound/inbound network access by default.
- Root execution.

### Container isolation limitation

Ordinary containers share the host kernel and are not complete isolation against a determined attacker. The architecture must support future gVisor or Firecracker backends for stronger isolation. Documentation and UI must not claim that containers are a security boundary equivalent to VMs.

## 5. Control plane security

### Authentication

- Password hashing with an established, memory-hard algorithm.
- Login rate limiting and account lockout/backoff.
- Session expiration, rotation, and revocation.
- Secure cookies: `HttpOnly`, `Secure`, `SameSite` as appropriate.
- CSRF protection where cookie-authenticated state-changing endpoints exist.
- Initial administrator setup on first boot.
- Account management with role-based permissions.

Passwords, tokens, private keys, and API secrets must never appear in logs or API responses.

### Authorization

- Role-based access control.
- Permission checks on every API operation.
- Object-level ownership checks for applications and storage.
- Service permissions for node operations separate from user permissions.
- Deny by default.

### Input validation

- Typed request schemas.
- Strict JSON/content-type handling.
- Length, range, enum, and path validation.
- IDs validated before database or runtime use.
- No shell interpolation.
- No arbitrary environment variable names or dangerous values without policy.
- Stable, safe error responses.

### API hardening

- TLS required outside local development.
- Rate limiting for authentication and sensitive endpoints.
- Request size limits.
- Secure WebSocket authentication and origin checks.
- Security headers.
- Audit events for authentication, authorization failures, and mutating operations.

## 6. Node agent security

The agent is a privileged local component and must be treated as high risk.

Requirements:

- Mutual TLS or equivalently strong authenticated transport.
- Strong node identity and registration approval flow.
- Short-lived credentials where practical.
- Request validation and permission checks.
- Replay protection using request IDs/timestamps/nonce tracking.
- Rate limiting.
- Explicit typed operations only.
- No remote shell.
- No arbitrary host command execution.
- No runtime socket exposure.
- Local state protected by permissions.
- Audit logging for all instructions and results.

The agent must not accept an operation simply because it is well-formed. Authorization, node ownership, and policy must be checked.

## 7. Storage security

- Application paths derived from IDs, not user input.
- Reject absolute paths, `..`, encoded traversal, and symlink escape.
- Resolve final paths under an approved root before access.
- Enforce ownership and permissions.
- Do not follow links outside application storage.
- Quotas where supported.
- Backups encrypted or stored with equivalent protection.
- Never expose host-wide file browsing.

## 8. Networking security

- Default-deny inbound firewall.
- Management services bound to expected interfaces.
- TLS for panel/API/agent traffic.
- Per-application port allocation and conflict detection.
- Application-specific network policies.
- Reverse proxy for controlled exposure.
- Outbound restrictions required; enforcement mechanism undecided.
- No host networking for applications by default.

## 9. Secrets management

Secrets include passwords, API tokens, node keys, database credentials, application environment secrets, update signing keys, and backup encryption keys.

Rules:

- Generate with cryptographically secure randomness.
- Store outside application source trees.
- Restrict file permissions.
- Never log values.
- Never return secrets in API responses except intentionally generated one-time credentials.
- Rotate credentials with documented procedures.
- Prefer secret references over raw values in UI where practical.
- Ensure process environment exposure and `/proc` risks are documented.

## 10. Supply chain and updates

- Versioned releases with semantic versioning.
- Signed release metadata.
- Artifact checksum/signature verification.
- HTTPS-only downloads.
- Database migration compatibility checks.
- Never execute unverified artifacts.
- Update logs and rollback where practical.
- Verify installer artifacts before installation where possible.

## 11. Audit logging

Audit events must include:

- Timestamp.
- Actor/user/service/node.
- Operation.
- Target resource.
- Result.
- Source IP where applicable.
- Request ID.
- Safe metadata only.

Log authentication success/failure, permission failures, application lifecycle changes, storage access policy changes, network changes, backup/restore, updates, and node registration.

## 12. Testing requirements

Security tests must cover:

- Authentication bypass.
- Authorization bypass.
- Privilege escalation.
- Path traversal and symlink escape.
- Unauthorized application/file access.
- Resource limit enforcement.
- Network isolation.
- Secret exposure in logs/API.
- Container privilege restrictions.
- Replay protection and invalid node requests.
- Update artifact rejection.

Tests must be executed and results recorded honestly. Do not mark untested controls as verified.

## 13. Known security risks in Phase 0

1. No code exists yet; none of the controls are implemented or tested.
2. Container isolation is insufficient for hostile multi-tenant workloads until stronger backends are available.
3. mTLS identity issuance, rotation, and revocation are unresolved.
4. Outbound network enforcement mechanism is unresolved.
5. Secret delivery to applications can leak through process inspection unless carefully designed.
6. Disk quota enforcement on ext4 needs validation.
7. ISO/installer artifact signing and verification flow needs design.
8. Backup encryption and restore integrity need design.
9. Multi-user tenancy boundaries need explicit definition.
10. Websocket console access needs strict authorization and logging.

## 14. Outstanding security decisions

- Password hashing algorithm/library and parameters.
- Session token format and lifetime.
- CA topology and node certificate lifecycle.
- Agent transport implementation.
- Seccomp/AppArmor profile generation and distribution.
- Image trust policy and signature verification.
- Outbound firewall implementation.
- Secrets backend and application injection mechanism.
- Tenancy/isolation model for multiple customers per node.
- Backup encryption format and key custody.

No production-readiness claim is valid until these decisions are implemented and tested.
