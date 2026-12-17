# TigerOS Development

> Status: Phase 0. Detailed commands will be added when Phase 1 introduces the toolchain.

## Working rules

Read `AGENTS.md` before making changes. Work only in the current roadmap phase unless explicitly instructed otherwise.

Current phase: Phase 0 documentation and architecture.

## Prerequisites (planned)

Phase 1 is expected to require:

- Go toolchain (version pinned during Phase 1).
- Node.js and npm/pnpm (version pinned during Phase 1).
- Docker or Podman for local PostgreSQL and disposable test environments.
- Git.
- A Linux environment for security/runtime work. Windows may be used for editing and frontend work, but containerd, cgroups, AppArmor, seccomp, and installer validation require Linux.

Exact versions will be pinned in Phase 1 and mirrored in CI.

## Development principles

1. Keep commits logical and tied to a phase/milestone.
2. Keep the repository buildable.
3. Add tests with behavior changes.
4. Update documentation with behavior changes.
5. Never commit secrets.
6. Do not add dependencies without a clear need.
7. Use established libraries for security-sensitive code.
8. Do not create fake implementations.
9. Do not claim untested functionality works.

## Planned repository modules

```text
cmd/api/                 Future API binary entrypoint
cmd/agent/               Future node agent binary entrypoint
cmd/cli/                 Future CLI binary entrypoint
internal/                Future control-plane modules
web/dashboard/           Future React/TypeScript dashboard
runtimes/                Future runtime adapters and templates
installer/               Future Linux installer and ISO build
infrastructure/         Future systemd/AppArmor/seccomp/nftables configuration
deployments/             Future development/production deployment assets
tests/                   Future unit, integration, security, and e2e tests
```

Do not create implementation files for these areas during Phase 0. Add directories/files when their first real implementation exists.

## Local environment (planned)

Phase 1 will define:

- Environment variable names and example file (`.env.example`).
- Local PostgreSQL service.
- API development command.
- Dashboard development command.
- Migration command.
- Test commands.
- Formatting/linting commands.
- CI checks.

No secrets or real credentials belong in example files.

## Testing policy

- **Unit tests:** individual modules.
- **Integration tests:** API + database, agent + control plane, agent + runtime, deployments, lifecycle, storage.
- **Security tests:** auth/authz bypass, privilege escalation, traversal, resource limits, network isolation, secret exposure, privilege restrictions.
- **Installation tests:** disposable VMs for Debian, Ubuntu, Proxmox VM, bare metal/ISO where available, reinstall, upgrade, backup, restore, uninstall.

Rules:

- Record what was actually run.
- Identify untested functionality.
- Do not report a skipped test as passed.
- Security-critical changes require security tests before merge.

## Documentation workflow

When changing a component:

1. Update relevant docs in the same change.
2. Update `docs/decisions/` for significant design choices.
3. Keep `README.md` status accurate.
4. Keep `docs/ROADMAP.md` phase status accurate.
5. Review for contradictions with `docs/ARCHITECTURE.md` and `docs/SECURITY.md`.

## Definition of done

A task is done when:

- Code or documentation is complete.
- Tests relevant to the change pass and are recorded.
- Documentation is updated.
- No secrets are committed.
- No fake or misleading implementation remains.
- Security implications are explained.
- Build/CI is green.
