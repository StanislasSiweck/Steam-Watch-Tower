# Steam Watch Tower

[![CI](https://github.com/StanislasSiweck/Steam-Watch-Tower/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/StanislasSiweck/Steam-Watch-Tower/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/StanislasSiweck/Steam-Watch-Tower/branch/develop/graph/badge.svg)](https://codecov.io/gh/StanislasSiweck/Steam-Watch-Tower)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/StanislasSiweck/Steam-Watch-Tower/badge)](https://scorecard.dev/viewer/?uri=github.com/StanislasSiweck/Steam-Watch-Tower)
[![Go version](https://img.shields.io/github/go-mod/go-version/StanislasSiweck/Steam-Watch-Tower/develop)](go.mod)
[![License](https://img.shields.io/github/license/StanislasSiweck/Steam-Watch-Tower)](LICENSE)
[![GHCR](https://img.shields.io/badge/ghcr.io-steam--watch--tower-blue?logo=docker&logoColor=white)](https://github.com/StanislasSiweck/Steam-Watch-Tower/pkgs/container/steam-watch-tower)
<!-- After the first vX.Y.Z tag:
[![Release](https://img.shields.io/github/v/release/StanislasSiweck/Steam-Watch-Tower)](https://github.com/StanislasSiweck/Steam-Watch-Tower/releases)
-->
<!-- Replace CLIENT_ID with the bot's application ID (Discord Developer Portal):
[![Add to Discord](https://img.shields.io/badge/Add%20to-Discord-5865F2?logo=discord&logoColor=white)](https://discord.com/oauth2/authorize?client_id=CLIENT_ID&scope=bot+applications.commands)
-->

Discord bot that monitors Source game servers (mainly Garry's Mod) without launching the game: online status, name, map, gamemode, player count, ping, etc.

It is the follow-up to [GWatcher](https://github.com/StanislasSiweck/GWatcher). The goal of this project is to show what I have learned since then. I was helped by AI (Claude) during development.

## Features

- Slash commands `/server add`, `/server remove` and `/server channel` (restricted to the "Manage Server" permission)
- Multiple Discord servers, each with its own list of monitored servers
- A status message updated automatically (configurable cron), with pagination and page selection
- Menu to see the list of players connected to a server
- Optional "Connect" button per server
- [A2S](https://developer.valvesoftware.com/wiki/Server_queries) queries run in parallel

## Usage

Requirements: Go 1.26 and a MySQL / MariaDB database.

Copy `.env.example` to `.env` and fill it in:
```bash
DISCORD_TOKEN=token
MYSQL_DSN=user:password@tcp(127.0.0.1:3306)/watch_tower?charset=utf8mb4&parseTime=True&loc=Local

# Optional
DISCORD_GUILD_ID=        # test server (commands registered instantly)
REFRESH_SCHEDULE=@every 1m
QUERY_TIMEOUT=2s
PAGE_LIMIT=10
CONNECT_URL=             # e.g. https://example.com/connect?ip={addr}
```

Run the bot:
```bash
go run .
```

Then on Discord: `/server channel` to choose the status channel, and `/server add` to add a server.

## Docker

```bash
docker build -t watch_tower .
docker run -d --name watch_tower --env-file .env watch_tower
```

The image is multi-stage: a static binary on `gcr.io/distroless/static` (no shell, non-root user). The version printed at startup is set with `--build-arg VERSION=... --build-arg COMMIT=...`.

Images built by the CI (`linux/amd64` and `linux/arm64`) are published on GHCR:
```bash
docker pull ghcr.io/stanislassiweck/steam-watch-tower:develop   # last commit of develop
docker pull ghcr.io/stanislassiweck/steam-watch-tower:latest    # last release (tag vX.Y.Z)
```

## CI

GitHub Actions (`.github/workflows/ci.yml`) on pushes to `develop` / `main`, on `vX.Y.Z` tags and on pull requests:

- **Lint**: `go mod tidy -diff` and golangci-lint (`.golangci.yml`, including gosec)
- **Test**: `go test -race` against a MySQL 8.4 service container
- **Govulncheck**: known vulnerabilities reachable from the code (dependencies and standard library)
- **Secrets**: gitleaks on the whole git history
- **Docker image**: built and scanned with Trivy before any push, then built for `linux/amd64` + `linux/arm64` with SBOM and provenance; pushed to GHCR for `develop` (`:develop`) and for tags (`:X.Y.Z`, `:X.Y`, `:X`, `:latest`)

Dependabot (`.github/dependabot.yml`) keeps Go modules, base images and actions up to date.

Outside the CI, `.github/workflows/scorecard.yml` runs [OpenSSF Scorecard](https://scorecard.dev) on `develop` and every week, and publishes the score shown in the badge. The test coverage is uploaded to [Codecov](https://codecov.io/gh/StanislasSiweck/Steam-Watch-Tower).

## License

[MIT](LICENSE)
