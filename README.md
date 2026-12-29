# 🐯 TigerOS

A simple, self-hostable app host with a web dashboard.

Built for **home use first** — run it on your own machine, open a web page, and manage your apps with buttons instead of config files.

## What it hosts

- **Right now:** Node.js apps (Discord bots, websites, APIs, background scripts).
- **Later:** Python and other runtimes, plus production and multi-node support.

## Run it

Requirements:
- **Node.js** installed and on `PATH` (this is what runs your apps)
- **Go 1.25+** to build/run TigerOS (no npm build step, no Docker, no external daemons, zero third-party Go packages)

```bash
go run ./cmd/tigeros
```

Open **http://localhost:8080** in your browser.

To build a standalone binary:

```bash
go build -o tigeros ./cmd/tigeros   # Windows: go build -o tigeros.exe ./cmd/tigeros
./tigeros
```

## How to host a Node app

1. Put your Node app in a folder (for example `/home/me/bots/my-bot` or `C:\bots\my-bot`).
2. If it uses packages like `discord.js`, run `npm install` in that folder once.
3. In the TigerOS dashboard, click **+ New app**:
   - **App name:** e.g. `my-bot`
   - **Folder path:** the folder above
   - **Entry file:** e.g. `index.js` (defaults to `index.js`)
   - **Environment variables:** one `KEY=VALUE` per line, e.g. `DISCORD_TOKEN=...`
4. Click **Start**. Use **Logs** to watch stdout/stderr live.

TigerOS runs `node <entry>` inside that folder as a normal OS child process. It does **not** use Docker or any container runtime, and never runs your input through a shell.

## Current behavior & limits (honest list)

- App definitions are saved in `data/apps.json` so they survive TigerOS restarts. (Apps are **not** auto-started on boot yet.)
- Env values (like bot tokens) are saved in `data/apps.json` (`0600` permissions on Linux/macOS; normal user-folder permissions on Windows) and are **never returned by the API or shown in the dashboard**.
- Logs are kept in memory (last ~64 KiB per app) and clear when TigerOS restarts.
- Closing TigerOS cleanly stops running apps. Even if TigerOS crashes or is force-killed on Windows, child apps are cleaned up automatically (Windows Job Objects); on Linux apps run in their own process group.
- Apps run as the same OS user as TigerOS, so isolation is basic — run it for apps **you trust** on your home machine, not strangers' code.
- **No login/password yet.** TigerOS listens on `127.0.0.1:8080` (localhost only) by default. Only set `TIGEROS_ADDR=0.0.0.0:8080` if you trust everyone on your network.

## Environment settings

| Variable | Default | Meaning |
|---|---|---|
| `TIGEROS_ADDR` | `127.0.0.1:8080` | Address the dashboard/API listens on |
| `TIGEROS_DATA_DIR` | `data` | Folder where `apps.json` is saved |

## Adding Python later

Each app already has a `runtime` field (`"node"` today). Adding Python later means:
1. Allow `"python"` in validation (`internal/server/server.go`).
2. Add a `case "python":` in `buildCommand` (`internal/server/app.go`) that runs `python <entry>`.
3. Let the dashboard pick runtime when creating an app.

## Development checks

```bash
go test ./...
go vet ./...
go build ./...
```
