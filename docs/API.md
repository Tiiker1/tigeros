# TigerOS API

Base URL: same origin as the dashboard by default. All responses are JSON except `204` responses and static dashboard files (`/`, `/assets/*`, SPA fallback routes).
Unknown `/api/*` paths always return JSON `404`, never HTML.

## Error format

```json
{
  "error": {
    "code": "invalid_credentials",
    "message": "Invalid email or password."
  }
}
```

Error codes are stable machine-readable strings. Messages are safe and never expose internal causes or secrets.

## Authentication

Login and setup set two cookies:

- `tigeros_session`: `HttpOnly`, `Secure` when secure cookies are enabled, `SameSite=Lax`.
- `tigeros_csrf`: not `HttpOnly`, `Secure` when secure cookies are enabled, `SameSite=Lax`.

Every mutating request except `/auth/login` and `/auth/setup` must send `X-CSRF-Token: <csrf_token>` from the login/setup response. Requests must include credentials/cookies.

## Endpoints

### Health

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/healthz` | no | Liveness: `{"status":"ok"}` |
| GET | `/readyz` | no | Readiness: checks DB and runtime; `503` when not ready |
| GET | `/api/v1/version` | no | `{"version":"0.1.0","commit":"dev"}` |

### Auth

| Method | Path | Auth | Request | Response |
|---|---|---|---|---|
| POST | `/api/v1/auth/setup` | no, only when zero users | `{"email":"...","password":"..."}` | `201 {"user":{...},"csrf_token":"..."}` |
| POST | `/api/v1/auth/login` | no | `{"email":"...","password":"..."}` | `200 {"user":{...},"csrf_token":"..."}` |
| POST | `/api/v1/auth/logout` | session + CSRF | none | `204` |
| GET | `/api/v1/auth/me` | session | none | `200 {"id":"...","email":"...","role":"admin"}` |

### Applications

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/api/v1/apps` | session | Admin sees all apps; user sees own apps |
| POST | `/api/v1/apps` | session + CSRF | Create app and runtime container |
| GET | `/api/v1/apps/{id}` | session + ownership | App details with runtime status |
| POST | `/api/v1/apps/{id}/start` | session + CSRF + ownership | Start app |
| POST | `/api/v1/apps/{id}/stop` | session + CSRF + ownership | Stop app |
| POST | `/api/v1/apps/{id}/restart` | session + CSRF + ownership | Restart app |
| DELETE | `/api/v1/apps/{id}` | session + CSRF + ownership | Delete app and runtime container |
| GET | `/api/v1/apps/{id}/logs?lines=100` | session + ownership | `{"lines":["..."]}` |

Create request:

```json
{
  "name": "my-bot",
  "image": "docker.io/library/alpine:3.20",
  "env": {"TOKEN_NAME": "value"},
  "cpu_millis": 512,
  "memory_mb": 256,
  "restart_policy": "unless-stopped"
}
```

Validation rules:

- `name`: 3-63 characters, lowercase letters, digits, and hyphens; must start/end alphanumeric.
- `image`: strict registry/repository/image[:tag] reference; no shell characters.
- `env`: object with keys matching `[A-Za-z_][A-Za-z0-9_]*`; values are strings.
- `cpu_millis`: 1-4000.
- `memory_mb`: 32-8192.
- `restart_policy`: `no`, `on-failure`, `always`, or `unless-stopped`.

### Administration

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/api/v1/audit` | admin session | Audit event list |
| GET | `/api/v1/users` | admin session | User list |
| POST | `/api/v1/users` | admin session + CSRF | Create user with `{email,password,role}` |

## Audit events

Authentication success/failure, logout, permission failures, and every application mutation produce an audit event with timestamp, actor, action, target, result, IP, and request ID. Metadata is safe only; secrets are never stored.

## Not exposed

The API does not expose:

- arbitrary command execution
- arbitrary host paths
- raw Docker/container configuration
- container socket access
- unrestricted environment variable names
- host networking or privileged mode
