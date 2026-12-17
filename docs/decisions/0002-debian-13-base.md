# ADR 0002 — Debian 13 as the base OS

- Status: Accepted
- Phase: 0

## Context

The platform needs a reliable, reproducible Linux foundation for both the bootable ISO and existing-server installer.

## Options considered

1. Build a Linux distribution from scratch.
2. Use Debian 13 minimal as the base.
3. Use Ubuntu Server as the only base.
4. Use a container-focused distribution.

## Decision

Use Debian 13 minimal as the base for the dedicated ISO. Support existing Debian and Ubuntu servers through the installer where versions are explicitly validated.

Do not build a kernel or distribution from scratch. The custom OS experience comes from automated installation, hardened configuration, bundled platform services, and first-boot setup.

## Consequences

- Faster and safer path to a supportable platform.
- Familiar systemd/AppArmor/nftables/cgroups environment.
- Installer must handle Debian/Ubuntu differences carefully.
- Ubuntu support requires explicit version matrix and tests.

## Validation

Installation tests must cover clean Debian, clean Ubuntu, Proxmox VM, and ISO installation before support claims are made.
