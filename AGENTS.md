# AGENTS.md

Working rules for this repository.

## What TigerOS is

TigerOS is a simple, self-hostable app host with a web dashboard.

- **Home use first.** Keep it dead simple to run and understand.
- **Right now: Node.js apps** run as native OS processes. **Later:** Python etc., and eventually production / multi-node use.
- **No Docker, Podman, containerd, or Kubernetes.** Apps run directly via `os/exec` (`node <entry>`).
- **Minimal third-party software.** Prefer Go standard library. Currently zero external Go dependencies and no frontend build step (dashboard is one embedded HTML file).

## Current priorities

- Keep the code small and obvious. Avoid interfaces/wrappers/abstractions until there are two real implementations.
- Do not add a phase roadmap. Build one useful slice at a time.
- No fake features and no fake "done". Be honest about limitations.

## Security baseline

- **Never** run user input through a shell (`sh -c`, `cmd /c`, `powershell -c`). Pass executable and args separately to `exec.Command`.
- Keep default bind on `127.0.0.1` while there is no auth.
- Do not return app `env` values in API responses (use the `appView` struct for responses). Keep `apps.json` permissions `0600`.
- Pass only basic OS env vars + app env to child processes (`childEnv` in `internal/server/app.go`).
- Do not tie child process lifetime to HTTP request context.
- App folders and entry paths must be validated; entry must stay inside the app folder.

## Decision records

For choices affecting security, data, or multi-node/production direction: state problem, alternatives, chosen default in `docs/decisions/`. Update existing decision docs when they change.

## Verification

Before claiming work is done, run and report results:

```bash
go test ./...
go vet ./...
go build ./...
```
