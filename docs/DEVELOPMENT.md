# Local Development

Local development works on Windows, Linux, or macOS. The VM installer is Linux-only.

## Requirements

- Go 1.27+
- Node.js 22+ and npm
- Docker (only to exercise the real runtime adapter; tests use the mock adapter)
- Bash and shellcheck (for installer checks on Linux/macOS)

## Backend

```bash
cp .env.example .env
# Export the variables from .env (PowerShell: Get-Content .env | ForEach-Object { ... })
go mod tidy
go test ./...
go vet ./...
go build ./...
go run ./cmd/tigeros-api
```

On first run with an empty database, `TIGEROS_INITIAL_ADMIN_EMAIL` and
`TIGEROS_INITIAL_ADMIN_PASSWORD` create the initial admin. The API serves the dashboard
from `TIGEROS_WEB_DIR`.

## Dashboard

```bash
cd web/dashboard
npm ci
npm run lint
npm run format:check
npm run build
```

For live development against a local API, run `npm run dev` in `web/dashboard` and set
`VITE_API_BASE_URL` to the API origin if needed.

## Installer checks

```bash
bash -n install.sh        # syntax check (works in Git Bash on Windows)
shellcheck install.sh     # lint (Linux/macOS or CI)
```

Do not run `install.sh` on a development workstation: it modifies `/opt/tigeros`,
`/etc/tigeros`, systemd, and Docker.

## Testing the installer safely

Build a release-like tarball locally and point the installer at it with `--archive`,
or test inside a disposable Ubuntu Server VM in Proxmox:

```bash
mkdir -p /tmp/package
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/package/tigeros-api ./cmd/tigeros-api
(cd web/dashboard && npm ci && npm run build)
cp -a web/dashboard/dist /tmp/package/web
tar -czf tigeros-linux-amd64.tar.gz -C /tmp package
```

See `.github/workflows/release.yml` for the exact automated build steps.

## Git and releases

- Push a `v*` tag to trigger the Release workflow.
- The release publishes `install.sh`, `VERSION`, `tigeros-linux-amd64.tar.gz`,
  `tigeros-<tag>-linux-amd64.tar.gz`, and `SHA256SUMS`.
- Never commit `.env`, generated credentials, TLS keys, or the SQLite database.
