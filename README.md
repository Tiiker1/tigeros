# TigerOS

TigerOS is a simple, self-hostable application hosting platform.

It is built for **home use first**: run it on your own machine or home server, start and manage your apps through an API (and later a web UI), and keep the system easy to understand.

The same design should be able to grow later into production and multi-node setups without throwing everything away.

## What it is for

- Discord bots
- Small websites and APIs
- Background workers
- Any app that can run as a normal OS process

## How apps run (no Docker)

TigerOS does **not** use Docker, Podman, containerd, or Kubernetes.

Apps run **directly as native OS processes**, started and managed by TigerOS using Go's standard library:

- An app has a `command` (executable + arguments), an optional working directory (`work_dir`), and optional environment variables (`env`).
- TigerOS executes the program **directly**, never through `sh -c` or `cmd /c`, so arguments are not interpreted as shell commands.
- Environment values (like Discord tokens) are stored for the app but **never returned by the API**.
- Stdout and stderr are captured into a bounded in-memory log buffer per app.

### Consequences to know

- **App runtimes must exist on the host.** If an app runs `python bot.py` or `node index.js`, Python or Node.js must be installed on the machine running TigerOS (and on `PATH`). Compiled binaries (Go, Rust, C++) run directly with no extra runtime.
- **Isolation is weaker than containers or VMs.** Today apps run as child processes of the TigerOS user with shared filesystem visibility. Run TigerOS as a normal user, not root/Administrator, and only host apps you trust on a home machine. Linux user isolation and cgroup limits are planned before serious production or multi-tenant use.

## Current status

Fresh restart. Not production-ready.

**Working now:**
- Single Go binary (`cmd/tigeros`) serving a JSON API
- Create/list/get/delete apps
- Start/stop apps as real child processes
- Automatic status update when a process crashes or exits on its own (non-zero exit -> `error`)
- Per-app stdout/stderr logs via API
- Graceful shutdown (stops running child processes when TigerOS stops)

**Not implemented yet:**
- Persistent storage (currently in-memory; app definitions are lost on restart)
- Authentication / TLS (binds to `127.0.0.1:8080` by default)
- Auto-restart policies, CPU/RAM limits, non-root per-app user isolation
- Web UI
- Multi-node support

## Design goals

- Simple to run at home
- Minimal third-party software: **no container runtime or external daemons required**
- Go standard library wherever practical
- Easy to read and modify
- Safe defaults (localhost bind by default, no shell execution, secrets hidden from responses)
- Expandable later to production and multi-node setups

## Running TigerOS

Requirements: **Go 1.25+** (and whatever runtimes your apps themselves need, e.g. Python or Node.js). No Docker needed.

```bash
go run ./cmd/tigeros
```

Default listen address is `127.0.0.1:8080`. Override with `TIGEROS_ADDR` (e.g. `TIGEROS_ADDR=0.0.0.0:8080` on a trusted LAN — currently no auth, so only do this on a network you trust).

### Example API usage

```bash
# Create an app (python must be installed on PATH)
curl -X POST http://127.0.0.1:8080/api/apps \
  -H "Content-Type: application/json" \
  -d '{"name":"my-bot","command":["python","bot.py"],"work_dir":"/path/to/bot","env":{"DISCORD_TOKEN":"your-token"}}'

# Start, stop, logs
curl -X POST http://127.0.0.1:8080/api/apps/<id>/start
curl -X POST http://127.0.0.1:8080/api/apps/<id>/stop
curl http://127.0.0.1:8080/api/apps/<id>/logs
```

## API endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/health` | Health check |
| `GET` | `/api/apps` | List apps |
| `POST` | `/api/apps` | Create app (`name`, `command`, optional `work_dir`, `env`) |
| `GET` | `/api/apps/{id}` | Get app |
| `DELETE` | `/api/apps/{id}` | Stop (if running) and delete app |
| `POST` | `/api/apps/{id}/start` | Start app process |
| `POST` | `/api/apps/{id}/stop` | Stop app process |
| `GET` | `/api/apps/{id}/logs` | Recent stdout/stderr logs |

## Development checks

```bash
go test ./...
go vet ./...
go build ./...
```

## Project layout

```
cmd/tigeros/      - program entrypoint
internal/app/     - app model and validation
internal/runner/  - OS child process execution and log capture
internal/server/  - HTTP API
internal/store/   - app storage interface (in-memory implementation now)
docs/             - architecture and decision records
```
