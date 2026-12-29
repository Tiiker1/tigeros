# AGENTS.md

Working rules for this repository.

## What TigerOS is

TigerOS is a simple, self-hostable application hosting platform.

- **Home use first:** easy to run on a personal machine or home server.
- **Expandable later:** design should be able to grow to production use and multi-node setups.
- **Apps are native OS processes.** TigerOS runs apps directly (`os/exec`), **not** in Docker, Podman, containerd, or Kubernetes.

## Current priorities

- Keep it simple and understandable.
- Minimal third-party software. **No external daemons or container runtimes required.** Prefer Go standard library.
- Build a small working core before adding features.
- Prefer boring, explicit code over abstractions.
- No fake features, no fake "done".
- Do not add a phase roadmap; pick the next useful slice and build it.

## Engineering rules

1. Inspect the code before changing it.
2. Keep the repo buildable.
3. Validate external input.
4. Handle errors explicitly.
5. Keep secrets out of logs and responses.
6. Write tests for real behavior.
7. Update docs when behavior changes.
8. Be honest about what is not implemented or not tested.

## Security baseline (process model)

- **Never** execute user input through a shell (`sh -c`, `bash -c`, `cmd /c`, `powershell -c`). Pass executable and arguments separately to `exec.Command`.
- Do not bind to `0.0.0.0` by default while there is no authentication.
- Never leak host environment secrets into child processes or API responses. Pass only an allowlist of host env vars (`PATH`, etc.) plus explicit per-app env. Do not return `env` values in API responses.
- Do not tie child process lifetime to an HTTP request context.
- Run TigerOS itself as a non-root user where possible.
- Treat hosted apps as untrusted. Document honestly that plain child processes have weaker isolation than containers/VMs until OS-level isolation (Linux non-root per-app users, cgroups, namespaces) is implemented.

## When making decisions

For decisions that affect security, data, or future multi-node/production growth:

- state the problem
- state reasonable alternatives
- pick a simple default
- write it down in `docs/decisions/`

## Verification

Before claiming work is done, run:

```bash
go test ./...
go vet ./...
go build ./...
```

Report anything not run.
