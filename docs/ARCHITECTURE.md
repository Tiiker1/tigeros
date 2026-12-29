# Architecture (draft)

This document describes the intended shape of TigerOS. It is a starting point, not a completed design.

## Goal

A small home-hosting platform that can grow later.

- **Now:** one machine, one operator/family, a few apps, easy setup.
- **Later:** stronger auth/TLS/ops for production, and multi-node support.

## Core idea

```
Web UI  ->  TigerOS API  ->  runtime (Docker)  ->  app containers
                |
             SQLite
```

- **API/server:** one Go binary. Serves the API and (later) the built web UI.
- **State:** SQLite for local/home setup. The storage layer should stay behind an interface so it can evolve.
- **Runtime:** Docker first. Runtime operations go through an internal interface so other runtimes/orchestrators can be added later.
- **Apps:** user workloads run as containers. Discord bots are a common case, but any containerized app is allowed.

## What "expandable later" means

We should avoid choices that block growth, but we should not build distributed systems now.

Keep these boundaries clear from the start:

- **Control plane API** - HTTP/JSON, stable app model.
- **Store** - local SQLite now; don't scatter SQL everywhere.
- **Runtime** - Docker adapter now; don't leak Docker-specific types through the API.
- **Node model** - single local node now; app placement/scheduling can become explicit later.

Things to defer until needed:

- multi-node scheduling
- distributed state/consensus
- complex networking overlays
- Kubernetes integration
- multi-tenant billing/quotas

## App model (initial)

An app is roughly:

- id
- name
- image / build source (TBD)
- command/env/ports
- limits
- status
- created/updated timestamps

Keep the model small. Add fields when there is a real need.

## Security direction

Even in home mode:

- the web UI/API is the control plane; apps do not get host control
- no Docker socket exposed to apps
- no arbitrary shell execution from user input
- resource limits by default
- secrets stored outside logs

Production/multi-node will need more: proper auth, TLS, RBAC, node identity, audit, backups, and stronger isolation.

## Open decisions

- Auth for home mode (none on LAN? local password? magic link?).
- How apps are defined (image only first vs. build from source).
- How logs/metrics are stored and exposed.
- Backup/restore format.
- Multi-node model (agent-based?) when we get there.
