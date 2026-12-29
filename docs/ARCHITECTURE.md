# Architecture (draft)

TigerOS is intentionally small right now.

## What exists today

```
Browser dashboard (one embedded HTML file)
        |
        v  HTTP JSON (localhost by default)
TigerOS Go server (cmd/tigeros + internal/server)
        |
        +-- data/apps.json   (app definitions + env, saved on disk)
        +-- child processes  (node <entry>, managed directly via os/exec)
```

- **One binary, zero external Go dependencies, zero daemons.** No Docker, no database server, no npm build.
- **Apps are folders on disk.** TigerOS runs `node <entry>` with `cmd.Dir = app.Dir` and app `env`.
- **Process state is live.** `App.running` is computed directly from whether `cmd.Wait()` has returned — there is no separate status database to get out of sync.
- **Logs** are captured into an in-memory ring buffer (64 KiB per app).

## Why it's built this way

- Easy to read in one sitting (`internal/server` is ~3 small Go files + 1 HTML file).
- No container runtime to install or secure at home.
- No build toolchain needed to open the dashboard (`go run ./cmd/tigeros` is enough).

## Growing to Python later

Apps carry `runtime` (`"node"` today). A Python runtime adds:
- `case "python":` in `appEntry.buildCommand()` (e.g. `python <entry>` in `app.Dir`, or later a per-app virtualenv).
- Validation allowing `"python"` in `server.go`.
- A runtime dropdown in `index.html`.

## Growing to production and multi-node later

Not built yet, but the current design does not block them:

1. **Hardening single-node (Linux):**
   - Auth + TLS.
   - Per-app Linux non-root users (`cmd.SysProcAttr.Credential`) and cgroup v2 CPU/RAM limits (via Go stdlib syscalls/files, still no daemons).
   - Auto-restart policy and restart-on-boot flag persisted in `apps.json` (or SQLite later if needed).
2. **Multi-node:**
   - A small TigerOS node agent runs on each machine and uses the same process-running code to spawn local Node/Python processes.
   - Central TigerOS control plane talks to node agents over authenticated HTTPS and shows them in the same dashboard.
   - No Kubernetes or container daemon required.
