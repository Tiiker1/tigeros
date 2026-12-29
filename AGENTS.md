# AGENTS.md

Working rules for this repository.

## What TigerOS is

TigerOS is a simple, self-hostable application hosting platform.

- **Home use first:** easy to run on a personal machine or home server.
- **Expandable later:** design should be able to grow to production use and multi-node setups.
- Same basic idea: manage and run apps (Discord bots, websites, APIs, workers, any Docker container) from one place.

## Current priorities

- Keep it simple and understandable.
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

## Security baseline (even for home use)

- Do not expose the Docker socket or host control to app users.
- Do not run arbitrary host shell commands from API input.
- Run user apps with least privilege and resource limits when the runtime is implemented.
- Treat app code and user input as untrusted.

## When making decisions

For decisions that affect security, data, or future multi-node/production growth:

- state the problem
- pick a simple default
- write it down in `docs/`

## Verification

Before claiming work is done, run the relevant checks:

```bash
go test ./...
go vet ./...
go build ./...
```

Report anything not run.
