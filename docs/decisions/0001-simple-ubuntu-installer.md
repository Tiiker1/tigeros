# Decision 0001: Simple Ubuntu Server VM with a CLI installer

Date: 2026-12-29
Status: accepted (supersedes the ISO/packaging rebuild direction)

## Problem

The previous rebuild produced a complex deployment chain: a remastered Debian 13 netinst
ISO with preseed, `.deb` packaging, a PostgreSQL server, and multiple build scripts.
The target environment is a local Proxmox host where the operator wants to create an
ordinary Ubuntu Server VM and install TigerOS quickly from the CLI.

## Alternatives

1. **Keep and finish the ISO remaster.** Heavy tooling (xorriso/cpio/isolinux), guided
   Debian prompts plus preseed late-commands, and untested hybrid BIOS/UEFI boot.
2. **Debian `.deb` package installed manually on Ubuntu.** Still requires copying artifacts
   and manually configuring a database, TLS, and systemd.
3. **Standard Ubuntu Server VM + one CLI installer (chosen).** Ubuntu's own installer
   handles disk/network/users; `install.sh` handles TigerOS with a few questions or flags.
4. **Fully unattended cloud-init image.** More Proxmox-specific automation, less transparent
   to a human operator, and harder to inspect.

## Decision

Use option 3. `install.sh` is the single on-VM installer. GitHub Actions publishes a
Linux amd64 tarball (`tigeros-api` + built dashboard + `VERSION`) and `SHA256SUMS`.
The installer verifies the checksum, installs Docker if needed, creates the `tigeros`
service account and directories, generates TLS/admin credentials, writes `api.env`,
and enables `tigeros.service`. It is interactive by default and fully scriptable with
`--yes` and explicit flags.

Paired simplification: replace PostgreSQL with embedded SQLite (`modernc.org/sqlite`,
pure Go) so no database server or credentials need provisioning.

## Consequences

- Positive: much smaller codebase and release pipeline, no ISO build, no DB server,
  reproducible installs on any Ubuntu Server VM in Proxmox.
- Positive: encrypted transport and checksum verification remain in place.
- Negative: single-node only; SQLite has no replication and requires manual backup.
- Negative: Docker group remains root-equivalent; containers remain a shared-kernel boundary.
- Unverified: Proxmox end-to-end installation must still be tested on real infrastructure.
