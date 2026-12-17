# ADR 0009 — Security defaults for workloads

- Status: Accepted
- Phase: 0

## Context

TigerOS will run untrusted user code on user-owned servers. A compromised application must not gain host access or unrestricted network access.

## Options considered

1. Run applications as root with minimal restrictions for compatibility.
2. Use ordinary containers with default settings.
3. Use hardened non-root OCI containers with seccomp, AppArmor, cgroups limits, and restricted networking.
4. Require microVMs from the start.

## Decision

Initial workloads use hardened OCI containers:

- Non-root execution.
- No host namespace sharing.
- No host filesystem mounts.
- No runtime socket access.
- No privileged mode.
- Dropped capabilities.
- Seccomp and AppArmor profiles.
- CPU/memory/PID limits via cgroups v2.
- Persistent storage only in platform-managed paths.
- Network restrictions by default.

MicroVM/gVisor backends remain future options.

## Consequences

- Some applications may require template adaptation.
- Compatibility is intentionally secondary to host safety.
- Security tests are mandatory, not optional.
- Must clearly document container isolation limitations.

## Validation

Phase 5 and Phase 8 verify non-root execution, limits, profile application, and isolation behavior.
