# ADR 0014 — API error contract

- Status: Accepted
- Phase: 2

## Context

The API needs consistent errors that never leak credentials, database details, or internal stack information.

## Options considered

1. Plain `http.Error` strings.
2. A stable JSON error envelope with machine-readable codes.
3. Exposing Go error messages directly.
4. GraphQL-style error arrays.

## Decision

Use a JSON envelope:

```json
{"error":{"code":"invalid_request","message":"name is required","details":{}}}
```

Centralize serialization in `internal/apierror`. Internal causes are logged with structured logging and are never serialized. Every response includes `X-Request-ID` generated or accepted from the client.

## Consequences

- Clients can branch on stable codes.
- Logs retain diagnostic detail without exposing it to users.
- Handlers must map domain errors to API errors explicitly.

## Validation

Unit tests verify serialization, hiding of internal causes, and wrapping behavior.
