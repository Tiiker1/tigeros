# Installing TigerOS on Ubuntu Server in Proxmox

This is the supported path: a standard Ubuntu Server VM in Proxmox VE, configured
with one CLI installer. No custom ISO, preseed, or PostgreSQL server is needed.

## Requirements

- Proxmox VE host with network access to GitHub and the Ubuntu apt mirrors.
- VM with Ubuntu Server 24.04 LTS (22.04 also works), `amd64`, systemd, and SSH enabled.
  Suggested sizing: 2 vCPU, 2 GB RAM, 20 GB disk, `vmbr0` bridge.
- Root access via `sudo` inside the VM.
- Outbound HTTPS to `github.com` (or a local release tarball with `--archive`).
- Docker is installed by the script from Ubuntu's `docker.io` package unless already present.

## 1. Create the VM in Proxmox

1. Upload `ubuntu-24.04-live-server-amd64.iso` to Proxmox storage.
2. **Create VM**: 2 cores, 2048 MB RAM, 20 GB disk, bridge `vmbr0`, `qemu-guest-agent` optional.
3. Boot the ISO and complete the normal guided Ubuntu Server install. Enable **OpenSSH server**.
4. Note the VM IP (`ip a` on the VM console or the Proxmox summary tab).

## 2. Run the installer

Interactive (recommended first time):

```bash
curl -fsSL https://raw.githubusercontent.com/Tiiker1/tigeros/master/install.sh -o install.sh
sudo bash install.sh
```

Questions and defaults:

| Question | Default | Notes |
|---|---|---|
| Admin email | `admin@localhost` | Used for first login |
| Generate a random admin password | `yes` | Shown once and saved in `/etc/tigeros/admin.env` (`0600`) |
| Port to listen on | `8443` | HTTPS by default, HTTP if TLS disabled |
| Enable self-signed HTTPS | `yes` | Generates cert in `/etc/tigeros/tls/` |

Non-interactive / scriptable:

```bash
# Accept all defaults
curl -fsSL https://raw.githubusercontent.com/Tiiker1/tigeros/master/install.sh \
  | sudo bash -s -- --yes

# Explicit credentials via stdin (avoids exposing the password in ps)
printf '%s\n' 'a-long-random-password' \
  | sudo bash install.sh --yes \
      --admin-email admin@example.com \
      --admin-password-stdin

# Specific release version and port, plain HTTP
sudo bash install.sh --yes --version v0.1.0 --port 8080 --no-tls

# Offline install from a local release tarball
sudo bash install.sh --yes --archive ./tigeros-linux-amd64.tar.gz
```

All flags:

| Flag | Environment variable | Description |
|---|---|---|
| `-y`, `--yes` | — | Accept defaults, no questions |
| `--admin-email EMAIL` | `TIGEROS_ADMIN_EMAIL` | Initial administrator email |
| `--admin-password PASS` | `TIGEROS_ADMIN_PASSWORD` | Password (visible in process list; prefer stdin) |
| `--admin-password-stdin` | — | Read password from stdin |
| `--port PORT` | `TIGEROS_PORT` | Listen port (1–65535) |
| `--no-tls` / `--tls` | `TIGEROS_NO_TLS` | Disable / enable self-signed HTTPS |
| `--version TAG` | `TIGEROS_VERSION` | Release tag, e.g. `v0.1.0` |
| `--archive PATH` | `TIGEROS_ARCHIVE` | Local release tarball |
| `--repo OWNER/REPO` | `TIGEROS_REPO` | GitHub repo (default `Tiiker1/tigeros`) |
| `--skip-docker` | — | Do not install Docker |
| `-h`, `--help` | — | Show help |

## 3. Verify

```bash
systemctl status tigeros
curl -k https://localhost:8443/healthz
sudo cat /etc/tigeros/admin.env
```

Then open `https://<vm-ip>:8443` in a browser, accept the self-signed certificate
warning, and log in with the admin email and password.

## What the installer creates

| Path | Mode / owner | Purpose |
|---|---|---|
| `/opt/tigeros/tigeros-api` | `0755 root:root` | Go API binary |
| `/opt/tigeros/web/` | `0755 root:root` | Built dashboard files |
| `/etc/tigeros/api.env` | `0600 root:tigeros` | Service configuration |
| `/etc/tigeros/admin.env` | `0600 root:tigeros` | Initial admin credentials |
| `/etc/tigeros/tls/` | `0750 root:tigeros` | Self-signed certificate and key |
| `/var/lib/tigeros/tigeros.db` | `0750 tigeros:tigeros` | SQLite database |
| `/etc/systemd/system/tigeros.service` | `0644 root:root` | Hardened systemd unit |

Re-running the installer updates the binary and dashboard and keeps the database,
existing admin credentials, and existing TLS certificate.

## Replacing the self-signed certificate

Put your own fullchain and private key on the VM, then point `api.env` at them:

```bash
sudo install -m 0640 -o root -g tigeros fullchain.pem /etc/tigeros/tls/custom.crt
sudo install -m 0640 -o root -g tigeros privkey.pem   /etc/tigeros/tls/custom.key
sudo sed -i 's#^TIGEROS_TLS_CERT=.*#TIGEROS_TLS_CERT=/etc/tigeros/tls/custom.crt#' /etc/tigeros/api.env
sudo sed -i 's#^TIGEROS_TLS_KEY=.*#TIGEROS_TLS_KEY=/etc/tigeros/tls/custom.key#' /etc/tigeros/api.env
sudo systemctl restart tigeros
```

Note that `install.sh` preserves custom TLS paths from `api.env` on re-run.

## Troubleshooting

| Symptom | Check |
|---|---|
| Installer fails on checksum | Re-download `install.sh`; confirm release assets exist for the chosen `--version` |
| `systemctl status tigeros` fails | `journalctl -u tigeros -n 50 --no-pager` |
| Cannot start/stop apps | `docker info`, `id tigeros` (must be in `docker` group), `systemctl status docker` |
| Browser cannot reach panel | `ss -tlnp \| grep 8443`, Proxmox VM bridge/IP, Ubuntu firewall (`ufw status`) |
| Forgot admin password | Reset via `/api/v1/auth/setup` only when no users exist; otherwise use SQLite or recreate the VM |

## Uninstall

```bash
sudo systemctl disable --now tigeros
sudo rm -f /etc/systemd/system/tigeros.service
sudo systemctl daemon-reload
sudo rm -rf /opt/tigeros /etc/tigeros /var/lib/tigeros /var/log/tigeros
```

Docker and the `tigeros` system user are left in place; remove them manually if desired.
