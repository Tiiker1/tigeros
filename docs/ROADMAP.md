# TigerOS Roadmap (Simple Edition)

This roadmap replaces the archived ISO/packaging roadmap. The current deliverable is
a simple Ubuntu Server VM appliance installed by one CLI script.

## Status rules

- Do not claim production readiness before security and recovery validation pass.
- Unexecuted tests are never reported as successful.
- Keep the repository buildable on every commit.

## Phase 1 — Simple architecture (done)

- [x] Replace Debian ISO remaster and `.deb` packaging with `install.sh` for Ubuntu Server.
- [x] Replace PostgreSQL with embedded SQLite (single file, no DB server).
- [x] Keep Go API, session auth, RBAC, audit events, Docker runtime adapter, and React dashboard.
- [x] Serve the built dashboard from the API with path/symlink safety.
- [x] Interactive installer with four questions plus full non-interactive CLI flags.
- [x] CI (Go, npm, shellcheck) and GitHub release tarball with SHA256 checksums.
- [x] Rewrite README, AGENTS.md, docs, `.gitignore`, and decision record.

Status: implemented and locally verified with Go/npm/shell syntax checks;
Proxmox end-to-end installation not yet tested.

## Phase 2 — Real infrastructure validation (next)

- [ ] Install on a clean Ubuntu Server 24.04 VM in Proxmox.
- [ ] Verify interactive and `--yes` installer paths, including checksum verification.
- [ ] Verify HTTPS access, first login, credential rotation, and service restart persistence.
- [ ] Create a bot/app, start/stop/restart, inspect logs, and check audit events.
- [ ] Verify container UID, capabilities, and resource limits with `docker inspect`.
- [ ] Record exact environment and test results honestly.

## Phase 3 — Hardening and recovery

- [ ] Backup/restore procedure for `/var/lib/tigeros` and `/etc/tigeros`.
- [ ] Document trusted certificate replacement and password rotation.
- [ ] Host firewall guidance (ufw/nftables) for the VM.
- [ ] Signed release artifacts or GPG verification.
- [ ] Rootless Docker or stronger isolation evaluation.

## Deliberately out of scope for the simple edition

- Custom bootable ISO, preseed, Debian `.deb` packages.
- PostgreSQL, Redis, Prometheus, Loki.
- Multi-node scheduling, node agents, mTLS cluster protocol.
- gVisor, Firecracker, containerd backend.
- Reverse proxy, automatic TLS, host port publishing, app file manager.

## Version reference

- `0.1.0` — simple-edition rewrite.
- `0.2.0` — after Proxmox validation and hardening.
- `1.0.0` — only after security, backup, and recovery gates pass.
