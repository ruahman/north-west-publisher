# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A PWA for publishers in the North West congregation of Jehovah's Witnesses: assignments, announcements, territories and ships for witnessing (see `README.md`). It is early-stage: the frontends and API are still scaffolds, and the only real data-layer code is the CouchDB migration tool.

## Layout

Four independent projects plus shared dev config. There is no root package manager or Go workspace; each directory is built and tested on its own.

- `app/` — public frontend. Solid + TanStack Router (file-based routes) + Tailwind 4, built with Vite+ (`vp`), pnpm.
- `admin/` — admin frontend. Same stack and structure as `app/` (config and test files are duplicated, not shared), on a different port.
- `api/` — Go HTTP server (stdlib `net/http`, module `north-west-publisher-app/backend`). Hot reload via Air (`api/.air.toml`).
- `data/` — separate Go module (`north-west-publisher/data`) holding CouchDB migrations. Not part of `api/`.
- `.config/caddy/Caddyfile` — local reverse proxy; `.config/couchdb/` — generated CouchDB state (git-ignored).

Everything is expected to run inside the Nix dev shell (`nix develop`, or `just flake`), which provides couchdb, caddy, Go, vite-plus, just and air. Without it those tools are not on PATH.

## Local environment

Caddy puts every service behind HTTPS on `*.north-west-publisher.org`, using its own local CA (`local_certs`):

| Host | Upstream |
|---|---|
| `app.` | `localhost:3000` (Vite) |
| `admin.` | `localhost:3001` (Vite) |
| `api.` | `localhost:8080` (Go; `PORT` overrides) |
| `data.` | `localhost:5984` (CouchDB; Fauxton at `/_utils`) |

Things that are not obvious from the code:

- The four hostnames must resolve to 127.0.0.1. On NixOS that means `networking.hosts` in the system config; editing `/etc/hosts` does not persist.
- Vite rejects unknown `Host` headers, so each frontend's `server.allowedHosts` in `vite.config.ts` must match its Caddy hostname. If you change a port or hostname, update the Caddyfile and `vite.config.ts` together.
- `just caddy` runs under `sudo` (ports 80/443). `caddy trust` needs a running Caddy instance (it talks to the admin API on `:2019`). Chrome on Linux ignores the system trust store, so Caddy's root CA must also be imported into `~/.pki/nssdb`.
- Dev CouchDB login is `admin` / `admin` (local only).
- `just couchdb` first runs `couchdb-config`, which writes `local.ini` only if missing. This is generated rather than checked in because CouchDB ini files cannot expand env vars and CouchDB starts inside the Nix store, so paths must be absolute. The flake's shellHook sets `DEV_STATE_DIR=$PWD/.dev`, so inside `nix develop` the state lives in `.dev/couchdb/`; the recipes fall back to `.config/` outside it. To regenerate settings, delete that `local.ini`.
- CouchDB rejects database names starting with `_` (reserved for its system databases), which is why the migration tracking database is called `migrations`.

## Commands

Run from the repo root unless noted.

```sh
just caddy                 # reverse proxy (sudo)
just couchdb               # CouchDB on 127.0.0.1:5984
just migrate               # apply pending CouchDB migrations
just migrate-down [N]      # revert newest N (default 1)
just migrate-status
```

Per project (`app/` and `admin/` are identical):

```sh
just dev                   # Vite dev server (vp run dev)
just test                  # vp test run
just test-watch
vp test run src/router.test.tsx            # one test file
vp test run -t "shows the not-found"       # one test by name
vp check                   # format + lint + typecheck
./node_modules/.bin/tsc --noEmit
```

`api/`:

```sh
just dev                   # Air: rebuild + restart on .go changes (ignores _test.go)
just run                   # plain go run
just test                  # go test -race -cover ./...
go test -run TestRoot ./...                # one test
```

`data/`: `go test ./...` (add `-run TestName` for a single test, `-race -cover` as in `api/`). Tests use fake HTTP servers, so no CouchDB is needed.

## Architecture notes

**CouchDB migrations (`data/`)** — CouchDB has no schema or migration system, so this is a small Go runner over its HTTP API using only the standard library.
- `couch/` is a minimal HTTP client (`FromEnv` reads `COUCHDB_URL`, `COUCHDB_USER`, `COUCHDB_PASSWORD`; defaults match the local dev server).
- `migrate/` holds the runner: `Run` (up), `Rollback` (down), `Status`. Applied migrations are recorded as one document per ID in the `migrations` database; a failed `Up` or `Down` stops the run and leaves the record unchanged.
- `migrations/` holds the numbered migrations. Each file registers itself in `init()` via `migrate.Register` with an ID like `0002_name` (zero-padded; sorted lexically) and is pulled in by a blank import in `cmd/migrate/main.go`. A test requires every migration to have both `Up` and `Down` and a well-formed unique ID. Keep both idempotent (`EnsureDB` treats HTTP 412 as success).
- `just migrate*` at the root and in `data/` do the same thing. `migrate-down`'s step count only works through the root recipe.
- `0001`'s `Down` deletes `_users` and `_replicator` — destructive on any real data.
- Not wired into API startup; run it manually.

**Frontends** — routes live in `src/routes/` and `src/routeTree.gen.ts` is generated by the TanStack Router plugin (do not hand-edit; `vp check` reports it as unformatted, which is expected). Test files must not go in `src/routes/` or the plugin treats them as routes; they live in `src/__tests__/` or next to `router.tsx`. Tests use Vitest through `vite-plus/test` (importing from `vitest` directly violates the lint rule `vite-plus/prefer-vite-plus-imports`), jsdom, and `@solidjs/testing-library`; `src/test-setup.ts` stubs `window.scrollTo`.

**GitHub Pages** — `.github/workflows/pages.yml` (push to `main`) tests and builds `app/` and `admin/` and publishes them with a landing page (`.github/pages/index.html`) to `https://<user>.github.io/north-west-publisher/{app,admin}/`. Pages-only behavior is driven by env vars, so local dev is unchanged: `BASE_PATH` sets Vite's `base` (default `/`), and `VITE_ROUTER=hash` makes `getRouter()` use hash history with basepath `/`. Hash routing is used because Pages has a single root `404.html`, so history-mode deep links under two sub-apps would 404 on refresh. To reproduce locally: `BASE_PATH=/north-west-publisher/app/ VITE_ROUTER=hash pnpm build`, then serve the output from a folder named `north-west-publisher`. The repo is public, so keep only non-sensitive content on the site; the apps cannot reach the API or CouchDB from Pages. Requires Settings → Pages → Source = GitHub Actions.

**Admin API layer** — `admin/src/api/`: `client.ts` (real `fetch` client plus the `Api` interface both implementations satisfy), `mock.ts` (fake data for building UI before endpoints exist), `index.ts` (exports `api`, chosen by `VITE_API_MOCK`). `admin/.env.development` sets `VITE_API_MOCK=true`, so `just dev` uses the mock; override in `.env.development.local` (`VITE_API_MOCK=false`) to hit the real API. Production builds use the real client (`VITE_API_URL`, default `https://api.north-west-publisher.org`); the Pages build sets `VITE_API_MOCK=true`. Add new endpoints to the `Api` interface first so both implementations must provide them.

**API** — `main.go` only wires `newMux()` and `listenAddr()` so both can be tested with `httptest`. Air writes build output to `api/tmp/`, which is git-ignored.
