# TigerOS

TigerOS is a simple, self-hostable application hosting platform.

It is built for **home use first**: run it on your own machine or VM, deploy apps through a web UI/API, and keep the system easy to understand. The same design should be able to grow later into production and multi-node setups without throwing everything away.

## What it is for

- Discord bots
- Small websites and APIs
- Background workers
- Any app you can run in a Docker container

## Current status

This repository is a fresh restart.

Right now the goal is a small, working core:

- one Go binary for the API/server
- SQLite for local state
- Docker for running apps
- a simple web UI
- clear, honest docs

This is **not production-ready** yet.

## Design goals

- Simple to run at home
- Easy to read and modify
- Safe defaults where practical
- No fake features
- Expandable later to production and multi-node setups

## Planned direction (not implemented yet)

- Single-node home server (current focus)
- Better auth, TLS, and operations for production use
- Multi-node scheduling and management later

## Development

Requirements:

- Go 1.25+
- Node.js 22+
- Docker (for actually running apps)

Build/check backend:

```bash
go test ./...
go build ./...
```

Run locally:

```bash
go run ./cmd/tigeros
```

Web UI (from `web/`):

```bash
npm install
npm run dev
```

## Project layout

```
cmd/tigeros/      - program entrypoint
internal/         - application code
web/              - web UI
docs/             - architecture and notes
```

## License

TBD.
