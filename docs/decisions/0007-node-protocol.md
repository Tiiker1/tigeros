# ADR 0007 — Authenticated typed node protocol

- Status: Accepted with unresolved implementation details
- Phase: 0

## Context

The control plane sends powerful instructions to node agents. This channel must not permit arbitrary shell execution or replay.

## Options considered

1. SSH command execution.
2. REST over TLS with mutual authentication.
3. gRPC with mutual TLS.
4. Message queue with shared credentials.

## Decision

Use a mutually authenticated, typed request/response protocol between control plane and node agent. WebSocket/streaming is allowed only where live logs require it.

The protocol must support:

- Strong node identity.
- Short-lived credentials where practical.
- Request IDs for idempotency/replay protection.
- Explicit operation names and validated payloads.
- Authorization and audit on every operation.
- Rate limiting.

SSH command execution is rejected.

## Consequences

- Certificate/key lifecycle design is required.
- Control plane and agent must share a versioned protocol contract.
- More implementation work than naive HTTP with a shared token.

## Outstanding details

- Final transport choice: Go `net/http`, gRPC, or another authenticated transport.
- CA topology and certificate rotation.
- Credential storage and revocation.

## Validation

Phase 4 integration tests must prove unauthenticated, unauthorized, replayed, and malformed requests are rejected.
