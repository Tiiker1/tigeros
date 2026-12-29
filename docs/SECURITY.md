# TigerOS Security

Controls and known gaps for the simple-edition rewrite. This is not a production-readiness claim.

## 1. Objective and threat model

TigerOS executes user-supplied applications on a single Ubuntu Server VM. Assume users
make mistakes, accounts can be compromised, and workloads can try to escape isolation
or abuse resources.

| Actor | Concern | Mitigation |
|---|---|---|
| Malicious end user | Unauthorized app access, unsafe input | Session auth, RBAC, ownership checks, validated JSON, CSRF |
| Compromised account | Privilege escalation | Role checks, deny-by-default handlers, audit events |
| Compromised app | Container escape, host access | Non-root UID 65532, dropped capabilities, no host mounts, resource limits |
| Network attacker | Credential theft | Self-signed TLS, `HttpOnly`/`Secure` cookie, SameSite=Lax, login rate limiting |
| Operator error | Unsafe install | Root check, checksum verification, `0600` credential file, explicit questions |
| Supply-chain attacker | Tampered release | SHA256 checksum verified by `install.sh` against release `SHA256SUMS` |

## 2. Implemented controls

### Authentication and authorization

- bcrypt password hashing (`golang.org/x/crypto/bcrypt`).
- Opaque 32-byte random session tokens; only SHA-256 hashes stored in SQLite.
- `HttpOnly`, `SameSite=Lax` session cookie; `Secure` when TLS is enabled.
- Separate CSRF cookie + `X-CSRF-Token` header required on all mutating requests.
- Login rate limiting per IP and email.
- One-time `/api/v1/auth/setup` only when zero users exist.
- `admin` and `user` roles; users can access only their own apps; admins manage users and audit.

### Input validation and path safety

- Typed JSON request bodies; names, image references, env keys, CPU/memory, restart policies validated.
- No shell interpolation: `exec.CommandContext` with fixed argument slices.
- No arbitrary host paths or raw Docker options accepted from the API.
- Static dashboard serving rejects path traversal and symlink escapes; unknown `/api/*` returns JSON 404.

### Runtime isolation

- UID/GID `65532:65532`, `--cap-drop ALL`, `--security-opt no-new-privileges`.
- No host filesystem mounts, no privileged mode, no host PID/IPC/network namespace.
- CPU and memory limits derived from validated config; internal Docker network with no published ports.

### Host and installation

- Dedicated unprivileged `tigeros` system account; `/etc/tigeros` `0750` root:tigeros.
- Generated TLS key `0640` root:tigeros; `api.env` and `admin.env` `0600` root:tigeros.
- systemd hardening: `NoNewPrivileges`, `ProtectHome`, `PrivateTmp`, `ProtectSystem=strict`, explicit `ReadWritePaths`.
- `install.sh` verifies release SHA256SUMs before extraction; warns if `--admin-password` is passed as a CLI argument.

### Secrets and logging

- No passwords, session tokens, or private keys in API responses or application logs.
- Generated admin password is printed once to the operator console and saved only in `/etc/tigeros/admin.env`.
- Audit events store safe metadata only.

## 3. Known limitations

1. **Docker group is root-equivalent.** The `tigeros` account needs Docker socket access to manage containers. This is an MVP limitation, not a complete privilege boundary.
2. **Self-signed TLS.** The generated certificate is not publicly trusted. Replace it for production use.
3. **Container isolation is not VM isolation.** Ordinary OCI containers share the host kernel.
4. **No host firewall enforcement.** Configure `ufw`/nftables on the Ubuntu VM yourself.
5. **No application storage scopes.** No per-app file manager, quotas, or symlink-safe upload API yet.
6. **No host port publishing or reverse proxy.** Apps are not reachable from the network by default.
7. **No backup or signed update pipeline.** Back up `/var/lib/tigeros` and `/etc/tigeros` yourself; release tarballs have SHA256 checksums but no cryptographic signatures.
8. **Single-node only.** SQLite is local to the VM; no clustering or replication.
9. **Proxmox validation pending.** No boot/install result is claimed until tested on real infrastructure.

## 4. Verification checklist

Before production claims, execute and record:

- `go test ./...`, `go vet ./...`, `go build ./...`.
- `npm ci`, `npm run lint`, `npm run build`.
- `bash -n install.sh`, `shellcheck install.sh`.
- Auth bypass, RBAC bypass, CSRF rejection, ownership checks, path traversal tests (`go test ./...` covers these).
- Install on a clean Ubuntu Server 24.04 VM in Proxmox, verify TLS, login, app lifecycle, logs, and audit.
- Inspect running containers for non-root UID, dropped caps, no privileged mode, and resource limits.

Unexecuted tests must never be reported as successful.
