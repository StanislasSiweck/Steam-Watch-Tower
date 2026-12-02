# Steam Watch Tower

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
