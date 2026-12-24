# AP Scraper

Go service that collects AP news articles from AP's RSS feeds (International News, U.S. News, Politics, Business & Finance), normalizes metadata, stores them in local SQLite, and serves them over HTTP. A built-in scheduler re-checks the feeds on a fixed interval.

## Why?

apnews.com doesn't offer open API access, and its own pages are behind a Cloudflare bot check. Feed ingestion therefore uses AP's verified Flipboard RSS feeds instead of fetching article HTML.

## Behavior

- Checks AP's RSS feeds (International News, U.S. News, Politics, Business & Finance, via AP's verified Flipboard account) for new articles every 2 hours; feeds are merged and deduplicated by canonical article URL
- Stores articles locally in SQLite and keeps the last 2 days' worth
- AP serves article pages behind a Cloudflare bot check (HTTP 403 to non-browser clients), so full article text is never fetched. Each entry links straight to the story on apnews.com; the app only stores the feed excerpt
- Serves the articles as JSON over HTTP and through the web UI in `web/` (served at `/`); clicking a headline or thumbnail opens the full article on apnews.com in a new tab
- Articles can be hidden/unhidden; the `/articles` endpoint lists visible articles by default (`?hidden=1` shows hidden ones)

Configuration is **static** in [`server/internal/config/config.go`](server/internal/config/config.go) (paths, listen address, intervals). Environment variables can be added later without changing this layout.

## Paths and storage

Keep runtime data **inside this repo** (e.g. `server/data/`), not under `/tmp` or other paths outside the project.

The database and web UI directory are resolved relative to the repository root (derived from the source file location), so the server works from any working directory; for deployed binaries without the source tree, `./data/apnews.db` and `../web` are resolved against the working directory instead. The database directory is created if missing.

- Database: `server/data/apnews.db` (SQLite WAL + `busy_timeout` via modernc DSN — see `server/internal/store/db.go`)
- Tables: `articles`, `kv`
- The `articles` table uses an autoincrement `id` column. If you have an older database created before this change, delete `server/data/apnews.db` and let the server recreate the schema.

## Development

- `bin/dev.sh` — run `air` hot-reload for `server/main.go` (requires `air` on PATH; serves on `:8081`)
- `bin/purge-data.sh` — delete `server/data/*.db*` runtime database files
- `bin/test.sh` — `go -C server test ./...`

## Docker (prod-style local run)

`./bin/reload-docker-prod.sh` builds the app image (`ap-scraper:prod`), stops/removes any existing `ap-scraper` container, and starts a fresh one with:

- Port mapping: `8081:8081`
- Volume mounts:
  - `./web -> /app/web`
  - `./server/data -> /app/server/data`

## Constraints

- Respect [robots.txt](https://apnews.com/robots.txt), rate limits, and AP terms of use.
- Intended for personal or otherwise permitted use.
