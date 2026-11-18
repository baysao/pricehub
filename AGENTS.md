# pricehub: notes for coding agents

Project brief: `README.md`. Spec and plan state: `.paul/`. API contract: `CONTRACT.md`.

## Always load: context-optimization skills

At the start of every session, before any other work, load these three skills
(Claude Code: the Skill tool, or `/context-budget`, `/ponytail`, `/caveman`; other
agents: your own skill loader) and follow them for the rest of the session:

- `context-budget`: few requests, batched tool calls, hard caps on what any
  single call returns.
- `ponytail`: the simplest solution that works (YAGNI, standard library and
  native features before custom code or new dependencies).
- `caveman`: terse replies, answer first, every technical fact kept.
  Also applies to every file you write or update under `.paul/` (rule R-11 in
  `.paul/SPECIAL-FLOWS.md`); repo files outside `.paul/` stay normal prose.

They control how much you read and write. They never override this file's rules:
verify before claiming, and confirm destructive or outward-facing actions.

## Dev workflow: everything native, gaffa + pgsqlite

In dev nothing runs in a container. `scripts/dev.sh dev` starts
[gaffa](https://github.com/oryon-dominik/interstellar-gaffa) on the repo
`Procfile`; the database is [pgsqlite](https://github.com/erans/pgsqlite)
(PostgreSQL wire protocol over the SQLite file `.dev/data/pricehub.db`). Do not
rebuild images to test a code change.

- Tools: `gaffa` (`cargo binstall gaffa`) and `cargo`. pgsqlite is built from
  a patched source in `vendor/pgsqlite` (gitignored, its own git clone):
  `git clone -b fix/insert-select-returning-timestamptz https://github.com/baysao/pgsqlite vendor/pgsqlite`
  (`scripts/dev.sh setup` clones it when missing). dev.sh runs
  `cargo build --release` there (`setup`, `build db`, and on `dev` when the
  source is newer than the binary; first build about 6 minutes). The upstream
  v0.0.22 release does NOT work with core: INSERT ... SELECT seeds,
  WITH ... INSERT ... RETURNING, timestamptz output, restarts after
  ALTER TABLE. Fixes are proposed upstream in erans/pgsqlite#114.
  `PGSQLITE_BIN` overrides the binary.
- Ingest only accepts feeds registered in `route_states`. In dev the collector
  wrapper registers its own feed (from `collector/config/feed-001.yaml`) once
  core is up; elsewhere operators pre-register feeds (plan 04-01).
- One `dev` session at a time: a second `dev` refuses to start; `stop` (no
  args) also ends the session (gaffa).
- One entry point for everything: **`scripts/dev.sh`** (bash; Git Bash on
  Windows, unchanged on Linux). Run `scripts/dev.sh help`. Each Procfile line
  calls `scripts/dev.sh _svc <name>`, so the service table in dev.sh stays the
  single source of build, run and watch rules.
- core runs with `DB_ENGINE=pgsqlite` (workarounds in
  `go-core/cmd/core/pgsqlite.go` and `internal/sqlcompat`). Production keeps
  PostgreSQL and golang-migrate.
- The container engine (**Kiri** on the Windows dev box, decision D-008; never
  Docker Desktop) is only needed for `app`, `prod` and the compose lint.

```sh
scripts/dev.sh setup            # once: tool check, .env from .env.example, go mod, npm ci, collector venv
scripts/dev.sh dev              # gaffa: db, core, dashboard, collector; rebuild/restart on save
scripts/dev.sh dev db core      # a subset (core needs db)
scripts/dev.sh dev -i           # gaffa TUI: start|s|r <name>, q
scripts/dev.sh db info|shell|snapshot [name]|snapshots|restore <name>|reset
scripts/dev.sh test go          # DB integration tests need a real PostgreSQL in TEST_POSTGRES_DSN
scripts/dev.sh lint             # go vet, ruff, tsc (+ compose config -q with an engine)
scripts/dev.sh status | stop | logs [svc]
scripts/dev.sh app up           # prod images on the dev compose (profile "app"), needs Kiri
scripts/dev.sh prod build       # ops/compose/docker-compose.prod.yml (project pricehub-prod)
```

Native services: `db` (pgsqlite, :55432), `core` (Go, :8080), `alertbot` (Go,
opt-in), `dashboard` (next dev, :3000), `collector` (Python, mock adapter).
Binaries, logs, pids and the database live in `.dev/` (gitignored). Logs: one
gaffa log per session, `.dev/logs/gaffa-YYYY-MM-DD_NNN.log`.

## Compose layout

- `docker-compose.yml`: no longer used by `dev`; default = postgres only (for the
  `app` profile and anyone running core against real PostgreSQL). Postgres binds
  `127.0.0.1:55432` (same as CI, avoids a native PostgreSQL on 5432). Services
  `core-api`, `dashboard`, `collector-sim` sit behind profile `app`.
- `ops/compose/docker-compose.prod.yml` (+ `docker-compose.canary.yml`): production.
- Dockerfiles: `go-core/Dockerfile`, `go-core/cmd/alertbot/Dockerfile`,
  `dashboard/Dockerfile` (build context = **repo root**, it reads
  `design-tokens.json`), `collector-sim/Dockerfile` (context = `collector/`).
- A new dev dependency or code service gets a native entry in `scripts/dev.sh`
  (the `svc_*` functions) plus a `Procfile` line, AND an `app`-profile service
  plus a prod compose entry.

## Environment

- `.env` (gitignored) is created from `.env.example`. Every value in it is a dev
  placeholder. Shell variables override `.env`. Never commit real secrets. Prod
  secrets live in `ops/compose/.env.prod`.
- Dev DSN: `postgres://pricehub:pricehub-dev-only@localhost:55432/pricehub?sslmode=disable`
  (`POSTGRES_DSN` and `TEST_POSTGRES_DSN`).
- Go integration tests that need a live schema (`billing`, `tenancy`, `storage`)
  skip without `TEST_POSTGRES_DSN`. Run the whole suite sequentially per package
  (shared DB; parallel packages race migrations):
  `cd go-core && export TEST_POSTGRES_DSN=$(grep ^TEST_POSTGRES_DSN ../.env | cut -d= -f2-) && for p in $(go list ./internal/... ./cmd/...); do go test -count=1 $p; done`
  (or `scripts/dev.sh test go`).

## Rules

- Verify before claiming: "running" means `scripts/dev.sh status` shows it, and
  `curl localhost:8080/healthz` answers.
- `scripts/dev.sh db reset`, `db restore` and `kiri compose down -v` delete or
  replace a dev database: confirm with the owner first.
- `kiri share` publishes a port to the internet: confirm first, never share postgres.

## Known issue (2026-11-18): RESOLVED same day

`go-core/migrations/0009_operator_staff.up.sql` declared `user_id TEXT` referencing
`users(id) UUID`, which failed migrations on any fresh database. FIXED (user_id is
now UUID); if your dev database is dirty at version 9, run `scripts/dev.sh db reset`
(confirm with the owner first).
