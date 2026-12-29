#!/usr/bin/env bash
# TigerOS installer for Ubuntu Server (Proxmox VM or any systemd Linux host).
#
# Interactive by default: asks a short set of questions with sensible defaults.
# Fully automatable with flags for CLI / scripted installs:
#
#   curl -fsSL https://raw.githubusercontent.com/Tiiker1/tigeros/master/install.sh -o install.sh
#   sudo bash install.sh --yes --admin-email admin@example.com --admin-password-stdin
#
# See docs/INSTALL.md for all options. Never commit generated credentials.

set -euo pipefail

REPO="${TIGEROS_REPO:-Tiiker1/tigeros}"
VERSION="${TIGEROS_VERSION:-}"
ARCHIVE="${TIGEROS_ARCHIVE:-}"
ADMIN_EMAIL="${TIGEROS_ADMIN_EMAIL:-}"
ADMIN_PASSWORD="${TIGEROS_ADMIN_PASSWORD:-}"
PORT="${TIGEROS_PORT:-}"
NO_TLS="${TIGEROS_NO_TLS:-}"
SKIP_DOCKER=0
NON_INTERACTIVE=0
EMAIL_SET=0
PASSWORD_SET=0
PORT_SET=0
TLS_SET=0
EXISTING_TLS_CERT=""
EXISTING_TLS_KEY=""

BIN_DIR="/opt/tigeros"
CONFIG_DIR="/etc/tigeros"
DATA_DIR="/var/lib/tigeros"
LOG_DIR="/var/log/tigeros"
API_ENV="$CONFIG_DIR/api.env"
ADMIN_ENV="$CONFIG_DIR/admin.env"
UNIT_FILE="/etc/systemd/system/tigeros.service"
RELEASE_BASE="https://github.com/$REPO/releases"

say()  { printf '\n==> %s\n' "$*"; }
info() { printf '    %s\n' "$*"; }
warn() { printf 'WARNING: %s\n' "$*" >&2; }
die()  { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'EOF'
TigerOS installer — Ubuntu Server VM (Proxmox)

Usage: sudo bash install.sh [options]

Options:
  -y, --yes                     Accept all defaults (non-interactive)
      --admin-email EMAIL       Administrator email
      --admin-password PASS     Administrator password (visible in process list;
                                prefer --admin-password-stdin)
      --admin-password-stdin    Read administrator password from stdin
      --port PORT               HTTPS/HTTP port (default: 8443)
      --no-tls                  Serve plain HTTP instead of self-signed HTTPS
      --version TAG             Install a specific release tag (e.g. v0.1.0)
      --archive PATH            Install from a local release tarball (offline)
      --repo OWNER/REPO         GitHub repository (default: Tiiker1/tigeros)
      --skip-docker             Do not install Docker
  -h, --help                    Show this help

Environment equivalents: TIGEROS_ADMIN_EMAIL, TIGEROS_ADMIN_PASSWORD,
TIGEROS_PORT, TIGEROS_NO_TLS, TIGEROS_VERSION, TIGEROS_ARCHIVE, TIGEROS_REPO.

Examples:
  sudo bash install.sh
  sudo bash install.sh --yes
  printf '%s\n' 'your-long-password' | sudo bash install.sh --yes --admin-password-stdin
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    -y|--yes) NON_INTERACTIVE=1 ;;
    --admin-email)
      [ "$#" -ge 2 ] || die "--admin-email requires a value"
      ADMIN_EMAIL="$2"; EMAIL_SET=1; shift ;;
    --admin-password)
      [ "$#" -ge 2 ] || die "--admin-password requires a value"
      ADMIN_PASSWORD="$2"; PASSWORD_SET=1; shift
      warn "passing a password as an argument exposes it in the process list; prefer --admin-password-stdin" ;;
    --admin-password-stdin)
      IFS= read -r ADMIN_PASSWORD || true
      [ -n "$ADMIN_PASSWORD" ] || die "empty password read from stdin"
      PASSWORD_SET=1 ;;
    --port)
      [ "$#" -ge 2 ] || die "--port requires a value"
      PORT="$2"; PORT_SET=1; shift ;;
    --no-tls) NO_TLS=1; TLS_SET=1 ;;
    --tls)    NO_TLS=0; TLS_SET=1 ;;
    --version)
      [ "$#" -ge 2 ] || die "--version requires a value"
      VERSION="$2"; shift ;;
    --archive)
      [ "$#" -ge 2 ] || die "--archive requires a value"
      ARCHIVE="$2"; shift ;;
    --repo)
      [ "$#" -ge 2 ] || die "--repo requires a value"
      REPO="$2"; shift ;;
    --skip-docker) SKIP_DOCKER=1 ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown option: $1 (run --help)" ;;
  esac
  shift
done

[ -z "$ADMIN_EMAIL" ] || EMAIL_SET=1
[ -z "$ADMIN_PASSWORD" ] || PASSWORD_SET=1
[ -z "$PORT" ] || PORT_SET=1
case "$NO_TLS" in
  1|true|yes|YES) NO_TLS=1; TLS_SET=1 ;;
  0|false|no|NO)  NO_TLS=0; TLS_SET=1 ;;
  '')             ;;
  *)              die "TIGEROS_NO_TLS must be true or false" ;;
esac

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"
}

preflight() {
  [ "$(id -u)" -eq 0 ] || die "run as root (use sudo bash install.sh)"
  [ -d /run/systemd/system ] || die "systemd is required"
  require_cmd tar
  require_cmd sha256sum
  require_cmd install
  require_cmd useradd

  if [ -f "$API_ENV" ]; then
    # shellcheck disable=SC1090
    . "$API_ENV"
    EXISTING_TLS_CERT="${TIGEROS_TLS_CERT:-}"
    EXISTING_TLS_KEY="${TIGEROS_TLS_KEY:-}"
    if [ "$PORT_SET" -eq 0 ]; then
      PORT="${TIGEROS_ADDR#:}"
      PORT="${PORT:-8443}"
    fi
    if [ "$TLS_SET" -eq 0 ]; then
      if [ -n "$EXISTING_TLS_CERT" ] && [ -n "$EXISTING_TLS_KEY" ]; then
        NO_TLS=0
      else
        NO_TLS=1
      fi
    fi
  fi
  PORT="${PORT:-8443}"
  ADMIN_EMAIL="${ADMIN_EMAIL:-admin@localhost}"
  case "$PORT" in
    ''|*[!0-9]*) die "port must be a number" ;;
  esac
  [ "$PORT" -ge 1 ] && [ "$PORT" -le 65535 ] || die "port must be between 1 and 65535"
}

ask() {
  local prompt="$1" default="$2" answer
  read -r -p "$prompt [$default]: " answer || answer=""
  printf '%s\n' "${answer:-$default}"
}

ask_yes_no() {
  local prompt="$1" default="$2" answer
  read -r -p "$prompt [$default]: " answer || answer=""
  answer="${answer:-$default}"
  case "$answer" in
    y|Y|yes|YES) printf 'yes\n' ;;
    n|N|no|NO)   printf 'no\n' ;;
    *)           warn "invalid answer '$answer'; using $default"; printf '%s\n' "$default" ;;
  esac
}

collect_answers() {
  if [ "$NON_INTERACTIVE" -eq 1 ]; then
    say "TigerOS installer — non-interactive mode"
  else
    say "TigerOS installer — a few questions"
    if [ "$EMAIL_SET" -eq 0 ]; then
      ADMIN_EMAIL="$(ask 'Admin email' "$ADMIN_EMAIL")"
      EMAIL_SET=1
    fi
    if [ "$PASSWORD_SET" -eq 0 ]; then
      if [ "$(ask_yes_no 'Generate a random admin password' 'yes')" = "yes" ]; then
        info "A random password will be generated and shown once at the end."
      else
        while true; do
          read -r -s -p 'Admin password (min 12 chars): ' ADMIN_PASSWORD || true
          printf '\n'
          [ "${#ADMIN_PASSWORD}" -ge 12 ] && break
          warn "password must be at least 12 characters"
        done
        PASSWORD_SET=1
      fi
    fi
    if [ "$PORT_SET" -eq 0 ]; then
      PORT="$(ask 'Port to listen on' "$PORT")"
      case "$PORT" in
        ''|*[!0-9]*) die "port must be a number" ;;
      esac
      [ "$PORT" -ge 1 ] && [ "$PORT" -le 65535 ] || die "port must be between 1 and 65535"
      PORT_SET=1
    fi
    if [ "$TLS_SET" -eq 0 ]; then
      if [ "$(ask_yes_no 'Enable self-signed HTTPS' 'yes')" = "yes" ]; then
        NO_TLS=0
      else
        NO_TLS=1
      fi
      TLS_SET=1
    fi
  fi

  case "$ADMIN_EMAIL" in
    *@*) ;;
    *) die "invalid admin email: $ADMIN_EMAIL" ;;
  esac
}

ensure_deps() {
  local missing=0
  for tool in curl openssl; do
    if ! command -v "$tool" >/dev/null 2>&1; then
      missing=1
      break
    fi
  done
  [ "$missing" -eq 0 ] && return 0

  say "Installing missing system tools"
  command -v apt-get >/dev/null 2>&1 || die "apt-get is required (Ubuntu Server / Debian)"
  apt-get update -qq
  DEBIAN_FRONTEND=noninteractive apt-get install -y -qq ca-certificates curl openssl tar >/dev/null
}

fetch_archive() {
  local workdir tarfile sumfile
  workdir="$(mktemp -d)"

  if [ -n "$ARCHIVE" ]; then
    [ -f "$ARCHIVE" ] || die "archive not found: $ARCHIVE"
    tarfile="$(cd "$(dirname "$ARCHIVE")" && pwd)/$(basename "$ARCHIVE")"
    sumfile="$(dirname "$tarfile")/SHA256SUMS"
    if [ -f "$sumfile" ]; then
      say "Verifying local archive checksum"
      (cd "$(dirname "$tarfile")" && grep "  $(basename "$tarfile")\$" SHA256SUMS | sha256sum -c -)
    else
      warn "no SHA256SUMS next to $tarfile; skipping checksum verification"
    fi
  else
    if [ -z "$VERSION" ]; then
      say "Resolving latest TigerOS release"
      VERSION="$(curl -fsSL "$RELEASE_BASE/latest/download/VERSION")"
      case "$VERSION" in
        v*) ;;
        *) die "unexpected VERSION file from release: $VERSION" ;;
      esac
    fi
    info "Release: $VERSION"
    tarfile="$workdir/tigeros-linux-amd64.tar.gz"
    sumfile="$workdir/SHA256SUMS"
    say "Downloading TigerOS $VERSION"
    curl -fL --retry 3 --retry-delay 2 -o "$tarfile" "$RELEASE_BASE/download/$VERSION/tigeros-linux-amd64.tar.gz"
    curl -fL --retry 3 --retry-delay 2 -o "$sumfile" "$RELEASE_BASE/download/$VERSION/SHA256SUMS"
    say "Verifying SHA256 checksum"
    (cd "$workdir" && grep '  tigeros-linux-amd64.tar.gz$' SHA256SUMS | sha256sum -c -)
  fi

  say "Extracting release"
  tar -xzf "$tarfile" -C "$workdir"
  [ -f "$workdir/package/tigeros-api" ] || die "release archive is missing tigeros-api"
  [ -d "$workdir/package/web" ] || die "release archive is missing web/"

  install -d -m 0755 -o root -g root "$BIN_DIR"
  install -m 0755 -o root -g root "$workdir/package/tigeros-api" "$BIN_DIR/tigeros-api"
  rm -rf "$BIN_DIR/web"
  cp -a "$workdir/package/web" "$BIN_DIR/web"
  chown -R root:root "$BIN_DIR/web"
  chmod -R a+rX "$BIN_DIR/web"
  rm -rf "$workdir"
}

install_docker() {
  if command -v docker >/dev/null 2>&1; then
    info "Docker already installed: $(docker --version)"
  elif [ "$SKIP_DOCKER" -eq 1 ]; then
    warn "Docker not installed (--skip-docker); app lifecycle will fail until Docker is available"
    return 0
  else
    say "Installing Docker from Ubuntu repository"
    command -v apt-get >/dev/null 2>&1 || die "apt-get is required to install Docker"
    apt-get update -qq
    DEBIAN_FRONTEND=noninteractive apt-get install -y -qq docker.io >/dev/null
  fi
  systemctl enable --now docker >/dev/null
}

setup_accounts_and_dirs() {
  say "Creating service account and directories"
  if ! getent group tigeros >/dev/null 2>&1; then
    groupadd --system tigeros
  fi
  if ! getent passwd tigeros >/dev/null 2>&1; then
    useradd --system --gid tigeros --home-dir "$DATA_DIR" --no-create-home --shell /usr/sbin/nologin tigeros
  fi
  if getent group docker >/dev/null 2>&1; then
    usermod -aG docker tigeros
  else
    warn "docker group not found; TigerOS cannot manage containers yet"
  fi

  install -d -m 0750 -o root -g tigeros "$CONFIG_DIR"
  install -d -m 0750 -o tigeros -g tigeros "$DATA_DIR"
  install -d -m 0750 -o tigeros -g tigeros "$LOG_DIR"
}

setup_tls() {
  local cert="$CONFIG_DIR/tls/tigeros.crt" key="$CONFIG_DIR/tls/tigeros.key"
  [ "$NO_TLS" -eq 1 ] && { info "TLS disabled (plain HTTP)"; return 0; }
  install -d -m 0750 -o root -g tigeros "$CONFIG_DIR/tls"
  if [ -f "$cert" ] && [ -f "$key" ]; then
    info "Keeping existing TLS certificate"
    return 0
  fi
  say "Generating self-signed TLS certificate"
  local host ip cnf
  host="$(hostname)"
  ip="$(hostname -I 2>/dev/null | awk '{print $1}' || true)"
  ip="${ip:-127.0.0.1}"
  cnf="$(mktemp)"
  umask 022
  cat > "$cnf" <<EOF
[req]
default_bits = 2048
prompt = no
default_md = sha256
distinguished_name = dn
x509_extensions = v3_req

[dn]
CN = ${host}

[v3_req]
subjectAltName = @alt_names

[alt_names]
DNS.1 = ${host}
DNS.2 = localhost
IP.1 = 127.0.0.1
IP.2 = ${ip}
EOF
  openssl req -x509 -nodes -newkey rsa:2048 -days 825 \
    -keyout "$key" -out "$cert" -config "$cnf" >/dev/null 2>&1
  rm -f "$cnf"
  chown root:tigeros "$cert" "$key"
  chmod 0644 "$cert"
  chmod 0640 "$key"
}

setup_credentials() {
  local generated=0
  if [ -f "$ADMIN_ENV" ]; then
    info "Keeping existing admin credentials in $ADMIN_ENV"
    return 0
  fi
  if [ "$PASSWORD_SET" -eq 0 ]; then
    ADMIN_PASSWORD="$(openssl rand -base64 24 | tr -d '\n')"
    generated=1
  fi
  umask 077
  cat > "$ADMIN_ENV" <<EOF
# TigerOS initial administrator credentials.
# Rotate the password after first login. Read on the VM console with:
#   sudo cat $ADMIN_ENV
TIGEROS_INITIAL_ADMIN_EMAIL=${ADMIN_EMAIL}
TIGEROS_INITIAL_ADMIN_PASSWORD=${ADMIN_PASSWORD}
EOF
  chown root:tigeros "$ADMIN_ENV"
  chmod 0600 "$ADMIN_ENV"
  if [ "$generated" -eq 1 ]; then
    printf '\n    Generated admin password (shown once): %s\n' "$ADMIN_PASSWORD"
  fi
  unset ADMIN_PASSWORD
}

write_config() {
  say "Writing configuration"
  local cert="$CONFIG_DIR/tls/tigeros.crt" key="$CONFIG_DIR/tls/tigeros.key"
  [ -n "$EXISTING_TLS_CERT" ] && cert="$EXISTING_TLS_CERT"
  [ -n "$EXISTING_TLS_KEY" ] && key="$EXISTING_TLS_KEY"

  umask 077
  if [ "$NO_TLS" -eq 1 ]; then
    cat > "$API_ENV" <<EOF
# TigerOS configuration (managed by install.sh)
TIGEROS_ADDR=:${PORT}
TIGEROS_DB_PATH=${DATA_DIR}/tigeros.db
TIGEROS_WEB_DIR=${BIN_DIR}/web
TIGEROS_SECURE_COOKIES=false
TIGEROS_RUNTIME=docker
TIGEROS_LOG_LEVEL=info
EOF
  else
    cat > "$API_ENV" <<EOF
# TigerOS configuration (managed by install.sh)
TIGEROS_ADDR=:${PORT}
TIGEROS_DB_PATH=${DATA_DIR}/tigeros.db
TIGEROS_WEB_DIR=${BIN_DIR}/web
TIGEROS_TLS_CERT=${cert}
TIGEROS_TLS_KEY=${key}
TIGEROS_SECURE_COOKIES=true
TIGEROS_RUNTIME=docker
TIGEROS_LOG_LEVEL=info
EOF
  fi
  chown root:tigeros "$API_ENV"
  chmod 0600 "$API_ENV"
}

write_service() {
  say "Installing systemd service"
  cat > "$UNIT_FILE" <<'EOF'
[Unit]
Description=TigerOS API and dashboard
After=network-online.target docker.service
Wants=network-online.target

[Service]
Type=simple
User=tigeros
Group=tigeros
EnvironmentFile=/etc/tigeros/api.env
EnvironmentFile=/etc/tigeros/admin.env
ExecStart=/opt/tigeros/tigeros-api
Restart=on-failure
RestartSec=3
NoNewPrivileges=true
ProtectHome=true
PrivateTmp=true
ProtectSystem=strict
ReadWritePaths=/var/lib/tigeros /var/log/tigeros

[Install]
WantedBy=multi-user.target
EOF
  chmod 0644 "$UNIT_FILE"
  systemctl daemon-reload
  systemctl enable tigeros.service >/dev/null
  systemctl restart tigeros.service
}

summary() {
  local scheme="https" ip email="$ADMIN_EMAIL"
  [ "$NO_TLS" -eq 1 ] && scheme="http"
  ip="$(hostname -I 2>/dev/null | awk '{print $1}' || true)"
  ip="${ip:-<vm-ip>}"
  if [ -f "$ADMIN_ENV" ]; then
    email="$(sed -n 's/^TIGEROS_INITIAL_ADMIN_EMAIL=//p' "$ADMIN_ENV" | head -n1)"
  fi
  say "TigerOS installed"
  info "URL:         $scheme://$ip:$PORT"
  info "Admin:       $email"
  info "Credentials: sudo cat $ADMIN_ENV"
  info "Status:      systemctl status tigeros"
  info "Logs:        journalctl -u tigeros -f"
  if [ "$NO_TLS" -eq 0 ]; then
    info "Your browser will warn about the self-signed certificate; accept it or install your own cert."
  fi
}

main() {
  preflight
  ensure_deps
  collect_answers
  fetch_archive
  install_docker
  setup_accounts_and_dirs
  setup_tls
  setup_credentials
  write_config
  write_service
  summary
}

main "$@"
