# TigerOS Roadmap

## Status rules

- Phases are completed in order.
- A phase is complete only when its deliverables, tests, and documentation updates are done.
- Security and recovery are not deferred until after release.
- Unexecuted tests are never reported as successful.
- Do not claim production readiness before all stability and security validation milestones are complete.

## Current phase

**Phase 3 — Authentication and permissions** is the current phase.

Phases 0-2 are complete. The repository contains a PostgreSQL-backed API foundation and dashboard toolchain, but no authenticated platform functionality exists yet.

---

## Phase 0 — Architecture and planning

Deliverables:

- `README.md`
- `AGENTS.md`
- `docs/ARCHITECTURE.md`
- `docs/SECURITY.md`
- `docs/ROADMAP.md`
- `docs/DEVELOPMENT.md`
- `docs/decisions/`
- Documentation of control plane, node agent, runtime abstraction, installation, and future multi-node architecture
- Identified security risks and unresolved decisions
- Documentation contradiction review

Exit criteria:

- Architecture reviewed.
- Major decisions recorded.
- Contradictions resolved or explicitly listed.
- Phase 1 can begin without designing the whole system ad hoc.

Version reference: pre-0.1.0.

---

## Phase 1 — Development foundation

Implement:

- Repository structure.
- Go module and basic commands.
- React + TypeScript + Vite + Tailwind dashboard project.
- Development environment and local configuration.
- PostgreSQL development instance.
- Structured logging.
- Health check endpoints or equivalent foundations.
- CI for formatting, linting, build, and initial tests.
- Initial unit tests.

Implementation status: complete. GitHub Actions runs `50075914023` and `50076231984` passed both Backend and Dashboard jobs. The second run used `checkout@v7`, `setup-go@v7`, and `setup-node@v7`, with no deprecation warning.

Exit criteria:

- New developer can reproduce the environment.
- CI passes.
- No functional platform behavior is claimed yet.

Local verification performed on 2026-12-17:

- `gofmt -l cmd internal`
- `go vet ./cmd/... ./internal/...`
- `go test ./cmd/... ./internal/...`
- `go build ./cmd/... ./internal/...`
- `npm ci`
- `npm run lint`
- `npm run format:check`
- `npm run build`
- Live API smoke test: `GET /healthz` returned HTTP 200 with a valid JSON body

Not executed locally:

- `go test ./cmd/... ./internal/... -race` — no C compiler available on the Windows host; CI runs it on Ubuntu.
- `deployments/development/docker-compose.yml` — Docker was not available in the development environment.

Target version: 0.1.0.

---

## Phase 2 — Backend foundation

Implement:

- API server.
- Database connection and configuration.
- Versioned migrations.
- User, application, node, deployment, and audit models.
- Centralized error handling.
- OpenAPI documentation baseline.
- Tests for API/database integration.

Implementation status: complete. GitHub Actions run `50082696271` passed both Backend and Dashboard jobs, including race-enabled API/database integration tests against PostgreSQL 17.

Exit criteria:

- API boots against PostgreSQL. Met in CI integration tests.
- Migrations apply cleanly. Met in CI, including up, down, and re-apply.
- Core models tested. Met in CI integration tests.

Local verification performed on 2026-12-17:

- `gofmt -l cmd internal tests`
- `go vet ./cmd/... ./internal/... ./tests/...`
- `go test ./cmd/... ./internal/... ./tests/...` (API and database integration tests skipped locally without `TIGEROS_TEST_DATABASE_URL`)
- `go build ./cmd/... ./internal/... ./tests/...`
- `npm ci`, `npm run lint`, `npm run format:check`, and `npm run build`.

Target version: 0.2.0.

---

## Phase 3 — Authentication and permissions

Implement:

- Login/logout.
- Account creation rules.
- Initial administrator setup.
- Session management, expiration, and revocation.
- Password hashing with established library.
- Login rate limiting.
- Secure cookies and CSRF strategy.
- RBAC and API authorization.
- Audit events.
- Security tests for auth bypass and privilege escalation.

Exit criteria:

- Sensitive endpoints reject unauthenticated/unauthorized users.
- Session and authorization tests pass.

Target version: 0.3.0.

---

## Phase 4 — Node agent

Implement:

- Agent configuration.
- Node registration.
- Authenticated communication.
- Heartbeats and health reporting.
- CPU/memory/disk reporting.
- Typed management operations.
- Local reconciliation.
- systemd integration.
- Mock runtime first.
- Integration tests with control plane.

Exit criteria:

- Agent registers, authenticates, heartbeats, and executes typed mock operations.
- No shell/arbitrary command path exists.

Target version: 0.4.0.

---

## Phase 5 — Runtime foundation

Implement:

- containerd integration behind runtime interface.
- OCI image handling.
- Application create/start/stop/restart/delete.
- Resource restrictions.
- Persistent storage.
- Log collection.
- Health reporting.
- Runtime/security tests.

Exit criteria:

- A test application can be deployed and managed through the runtime interface.
- Resource limits and non-root defaults verified.

Target version: 0.5.0.

---

## Phase 6 — Dashboard

Implement:

- Authentication UI.
- Overview.
- Applications list and details.
- Console/log view.
- File manager scoped to application storage.
- Resource monitoring.
- Node management.
- Settings.
- Loading, empty, success, and error states.
- Accessibility and responsive checks.

Exit criteria:

- Main flows work against a real API and agent/runtime.
- No fake production statistics.

Target version: 0.6.0.

---

## Phase 7 — Application templates

Implement:

- Template model and versioning.
- Python application.
- Node.js application.
- Python Discord bot.
- Node.js Discord bot.
- Static website.
- Custom OCI image.
- Template validation tests.

Exit criteria:

- Templates do not hardcode Discord logic into the generic lifecycle.
- Template versions are traceable.

Target version: 0.7.0.

---

## Phase 8 — Security hardening

Implement and verify:

- AppArmor.
- Seccomp.
- nftables.
- cgroups v2 limits.
- Non-root workloads.
- Storage isolation.
- Network restrictions.
- Secure secrets.
- Audit logging.
- Agent hardening.
- Security test suite.

Exit criteria:

- Security tests actually pass.
- Known gaps documented.

Target version: 0.9.0.

---

## Phase 9 — Linux installer

Implement installer for supported Debian and Ubuntu systems:

- OS/architecture/version detection.
- Requirements and storage checks.
- Existing installation detection.
- Conflict detection and clear errors.
- Dependency and release artifact installation.
- PostgreSQL/API/panel/agent/containerd/firewall configuration.
- Secure initial credentials.
- Installation logs.
- Reinstall and upgrade paths.
- Disposable VM tests.

Exit criteria:

- Clean install verified on supported Debian and Ubuntu VMs.
- Conflicts and rollback behavior tested.

Target version: 0.9.x, with final stable numbering assigned after validation.

---

## Phase 10 — ISO

Implement bootable Debian 13 ISO:

- Guided install.
- Network and disk configuration.
- Minimal install option.
- Same release artifacts as Linux installer.
- First-boot setup.
- Proxmox VM and bare-metal tests.

Exit criteria:

- ISO boots and installs on test environments.
- Resulting platform matches Linux installer behavior.

Target version: 1.0.0 release candidate once installer and ISO validation are complete.

---

## Phase 11 — Backup and updates

Implement:

- PostgreSQL backups.
- Application data backups.
- Platform configuration backups.
- Metadata/recovery information.
- Restore workflow.
- Signed release metadata.
- Artifact verification.
- Database migrations during updates.
- Update logs and rollback where practical.
- Restore tests.

Exit criteria:

- Restore is executed and verified, not merely backed up.
- Unverified artifacts are rejected.

Target version: 1.0.0 after all stability/security gates pass.

---

## Phase 12 — Advanced hosting

Prepare only after stable release:

- Multi-node management.
- Distributed scheduling.
- Stronger isolation backends (gVisor/Firecracker).
- Additional runtimes/templates: PHP, Go, Java, databases, stacks.
- Advanced website hosting.
- Prometheus-compatible metrics and log aggregation if justified.

No advanced feature may compromise the stable standalone platform.

---

## Version reference

Version targets are aligned with roadmap phase order:

- 0.1.0 — development foundation
- 0.2.0 — backend and database
- 0.3.0 — authentication
- 0.4.0 — node agent
- 0.5.0 — runtime integration
- 0.6.0 — initial dashboard
- 0.7.0 — Discord bot hosting/templates
- 0.9.0 — security and reliability
- 0.9.x — Linux installer
- 1.0.0-rc — ISO validation
- 1.0.0 — first stable release after backup/update validation

The original specification's example version list placed installation (0.8.0) before security hardening (0.9.0), while its milestone order placed security hardening first. This roadmap follows the milestone order. The numbering remains a target, not a claim of completion.
