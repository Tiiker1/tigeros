<div align="center">

# 🐯 TigerOS

**Simple self-hosted app & Discord bot hosting — one Ubuntu Server VM in Proxmox, one CLI installer.**

[![CI](https://github.com/Tiiker1/tigeros/actions/workflows/ci.yml/badge.svg)](https://github.com/Tiiker1/tigeros/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Tiiker1/tigeros?color=brightgreen)](https://github.com/Tiiker1/tigeros/releases)
[![Ubuntu 24.04](https://img.shields.io/badge/Ubuntu_Server-24.04%20LTS-orange)](https://ubuntu.com/download/server)
[![Proxmox VE](https://img.shields.io/badge/Proxmox_VE-VM-ready-red)](https://www.proxmox.com/)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8)](https://go.dev/)
[![License](https://img.shields.io/badge/license-pending-lightgrey)](LICENSE)

</div>

---

## The whole idea

```mermaid
flowchart LR
    A["Proxmox VE"] -->|"Create VM<br/>Ubuntu Server 24.04 ISO"| B["Ubuntu Server VM"]
    B -->|"SSH in · run install.sh"| C["TigerOS installer"]
    C -->|"asks 4 questions<br/>downloads signed release"| D["tigeros.service"]
    D --> E["Go API + Dashboard<br/>https://vm-ip:8443"]
    D --> F["SQLite<br/>/var/lib/tigeros"]
    D --> G["Docker<br/>unprivileged containers"]
    E -->|"deploy / start / stop / logs"| G
```

No custom ISO. No PostgreSQL cluster. No Debian packaging chain.
Install Ubuntu Server the normal way in Proxmox, then run **one script**.

> **Status:** simple-edition rewrite. Code, tests, and release pipeline are implemented;
> end-to-end installation on a real Proxmox VM still needs manual validation.
> See [Limitations](#limitations) before treating this as production-ready.

---

## Quick start (3 steps)

### 1. Create the VM in Proxmox

| Setting | Value |
|---|---|
| ISO | `ubuntu-24.04-live-server-amd64.iso` |
| CPU | 2 cores |
| RAM | 2 GB |
| Disk | 20 GB |
| Network | Bridge (`vmbr0`), DHCP or static IP |
| Install | Ubuntu Server **normal guided install** (SSH enabled) |

### 2. SSH into the VM and run the installer

```bash
curl -fsSL https://raw.githubusercontent.com/Tiiker1/tigeros/master/install.sh -o install.sh
sudo bash install.sh
```

The installer asks only what it needs to know:

```text
==> TigerOS installer — a few questions
Admin email [admin@localhost]: admin@example.com
Generate a random admin password [yes]:
Port to listen on [8443]:
Enable self-signed HTTPS [yes]:
```

It then installs Docker (if missing), downloads the verified release,
generates TLS + admin credentials, writes `/etc/tigeros/api.env`,
and starts `tigeros.service`.

### 3. Open the dashboard

```text
https://<vm-ip>:8443
```

Log in with the admin email and the generated password (shown once, and saved in
`/etc/tigeros/admin.env` with mode `0600`). Accept the self-signed certificate warning
or replace the certificate with your own.

---

## One-liner CLI install (no prompts)

```bash
curl -fsSL https://raw.githubusercontent.com/Tiiker1/tigeros/master/install.sh \
  | sudo bash -s -- --yes
```

With your own admin credentials, without exposing the password in the process list:

```bash
printf '%s\n' 'a-long-random-password' \
  | sudo bash install.sh --yes \
      --admin-email admin@example.com \
      --admin-password-stdin
```

Offline / pre-downloaded release:

```bash
sudo bash install.sh --archive ./tigeros-linux-amd64.tar.gz --yes
```

Run `sudo bash install.sh --help` for every flag, or see [docs/INSTALL.md](docs/INSTALL.md).

---

## What you get

| Capability | Details |
|---|---|
| **Web dashboard** | React + TypeScript UI served by the Go API on one port |
| **Accounts & auth** | bcrypt, opaque session cookies, CSRF, login rate limiting, admin/user roles |
| **Apps & Discord bots** | Create from any OCI image, env vars, CPU/memory limits, start / stop / restart / delete |
| **Logs & audit** | On-demand container logs, audit events for logins and mutations |
| **Database** | Single SQLite file at `/var/lib/tigeros/tigeros.db` — no DB server to manage |
| **Runtime** | Docker adapter behind an interface; containers run as UID 65532, `--cap-drop ALL`, no host mounts |
| **TLS** | Self-signed certificate generated automatically (or plain HTTP with `--no-tls`) |
| **Service** | Hardened `systemd` unit `tigeros.service`, restart on failure |

```mermaid
sequenceDiagram
    actor You as Operator (SSH)
    participant I as install.sh
    participant GH as GitHub Releases
    participant VM as Ubuntu Server
    You->>I: sudo bash install.sh
    I->>You: Ask email / password / port / TLS
    I->>GH: Download tarball + SHA256SUMS
    I->>I: Verify SHA256 checksum
    I->>VM: Install Docker, create tigeros user & dirs
    I->>VM: Generate TLS cert + admin.env (0600)
    I->>VM: Write api.env + tigeros.service
    I->>VM: systemctl enable --now tigeros
    I->>You: Print URL & credential path
```

---

## How it is put together

```mermaid
flowchart TB
    Browser["Browser :8443"] -->|"HTTPS · session cookie + CSRF"| API["Go API<br/>internal/api"]
    subgraph Host["Ubuntu Server VM"]
        API --> Auth["Auth / RBAC / Audit<br/>internal/auth"]
        API --> Store[("SQLite<br/>internal/store/sqlite")]
        API --> Runtime["Runtime interface<br/>internal/runtime"]
        Runtime --> Docker["Docker adapter<br/>internal/runtime/docker"]
        Docker --> App1["Bot / Web app container"]
        Docker --> App2["Bot / Web app container"]
        UI["Dashboard static files<br/>web/dashboard/dist"] --> API
    end
```

Directory map:

```text
install.sh                 One-script Ubuntu Server installer
cmd/tigeros-api/           API entrypoint
internal/api/              HTTP routes, static dashboard serving
internal/auth/             Sessions, bcrypt, CSRF, rate limiting
internal/config/           Environment configuration
internal/runtime/          Runtime interface + Docker adapter + mock
internal/store/            Store interface + SQLite implementation
web/dashboard/             React + TypeScript + Vite + Tailwind UI
docs/                      Install, architecture, security, API, decisions
.github/workflows/         CI and release tarball builds
```

---

## Daily operations

```bash
systemctl status tigeros                 # service state
journalctl -u tigeros -f                 # live logs
sudo cat /etc/tigeros/admin.env          # initial admin credentials
sudo cat /etc/tigeros/api.env            # configuration
curl -k https://localhost:8443/healthz   # health check
```

Re-running `install.sh` updates the binary and dashboard while keeping the SQLite
database, existing admin credentials, and existing TLS certificate.

---

## Limitations (read this)

1. **Docker group is root-equivalent.** The `tigeros` service account accesses the Docker socket to manage containers. This is an MVP trust boundary, not full privilege isolation.
2. **Containers share the host kernel.** Ordinary OCI containers are not complete isolation for hostile multi-tenant workloads.
3. **Self-signed TLS by default.** Browsers show a warning until you install a trusted certificate.
4. **No host port publishing, reverse proxy, or app file manager yet.** Apps run on an internal Docker network.
5. **No backup/restore or signed update pipeline.** Back up `/var/lib/tigeros` and `/etc/tigeros` yourself.
6. **Proxmox installation is not yet validated on real infrastructure.** Test in a lab VM before relying on it.
7. **License is pending** — no `LICENSE` file is included yet.

Security details are in [docs/SECURITY.md](docs/SECURITY.md).

---

## Documentation

- [Installation guide](docs/INSTALL.md) — Proxmox VM setup, flags, troubleshooting
- [Development](docs/DEVELOPMENT.md) — build & test locally on Windows/Linux/macOS
- [Architecture](docs/ARCHITECTURE.md)
- [Security](docs/SECURITY.md)
- [API](docs/API.md)
- [Roadmap](docs/ROADMAP.md)
- [Decision records](docs/decisions/)

## Local development

```bash
cp .env.example .env
go test ./... && go vet ./... && go build ./...
cd web/dashboard && npm ci && npm run build
```
