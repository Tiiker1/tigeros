# TigerOS API

> Status: Phase 2 baseline.

The control plane exposes a versioned JSON HTTP API. Phase 2 establishes the transport, health/readiness, version endpoint, error contract, and request IDs. Resource endpoints remain unimplemented until authentication and authorization exist in Phase 3.

## Base URL

```text
http://127.0.0.1:8080
```

The API binds to loopback by default. TLS and reverse-proxy configuration arrive with the installer and security phases.

## Endpoints

| Method | Path | Purpose | Auth |
|---|---|---|---|
| `GET` | `/healthz` | Liveness; does not inspect dependencies | None |
| `GET` | `/readyz` | Readiness; checks PostgreSQL connectivity | None |
| `GET` | `/api/v1/version` | Service name and build version | None |

These endpoints expose no secrets or tenant data.

## Request IDs

Every response includes `X-Request-ID`.

Clients may supply an `X-Request-ID` header containing 1-64 letters, digits, dots, underscores, or hyphens. A UUIDv4 is generated when absent. Malformed values are rejected with `invalid_request_id`. Request IDs are included in structured logs for diagnostics.

## Error format

All API failures use:

```json
{
  "error": {
    "code": "route_not_found",
    "message": "route not found",
    "details": {}
  }
}
```

Internal causes are logged but never serialized. Details are limited to safe validation metadata.

Common codes:

| Code | Status | Meaning |
|---|---:|---|
| `route_not_found` | 404 | Unknown route |
| `method_not_allowed` | 405 | Unsupported method on a known route |
| `invalid_request` | 400 | Malformed or invalid input |
| `invalid_request_id` | 400 | Malformed `X-Request-ID` header |
| `conflict` | 409 | Resource conflict |
| `database_unavailable` | 503 | Readiness check failed |
| `internal_error` | 500 | Unexpected failure |

## Versioning

Public resource routes are prefixed with `/api/v1`. Breaking changes require a new major prefix.

## OpenAPI

The machine-readable contract is [docs/api/openapi.yaml](api/openapi.yaml).

## Planned

Phase 3 adds authentication, sessions, RBAC, and protected user/resource endpoints. The API must not expose application, node, deployment, or audit records until those controls exist.
