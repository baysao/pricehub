---
phase: 04-data-plane
plan: 04
status: unified
autonomous: true
date: 2026-11-16
---

# Plan 04-04 Summary: Python collector + feed #1 config + E2E quote flow

## What was built

- **`collector/` package** (Python 3.12, stdlib + PyYAML only; pytest/ruff as dev deps; NO mt5api):
  - `collector/config.py` — versioned `FeedConfig` dataclass (version, feed_id, source_instance_id, poll_interval_ms, stale_threshold_ms, ttl_ms, symbols, session_calendar) loaded from YAML with named validation codes: `stale_threshold_below_poll_interval` and `ttl_below_stale_threshold` cross-field rejections (AC-1), plus `missing_field` / `invalid_field` / `unsupported_schema_version`; bool-is-int trap guarded.
  - `collector/adapter.py` — the swappable `Adapter` protocol (`read_snapshot(symbols) -> Snapshot(ticks, broker_ts, source_instance_id)`) with the mt5api slot documented (Phase 0 gate-04 decides); prices are decimal STRINGS by construction. `MockAdapter` (collector-sim role) with test controls: `set_error` (one-shot/persistent), `set_instance_id`, `set_ticks`.
  - `collector/transport.py` — `IngestTransport` POSTing `{v, feed_id, source_instance_id, generation, observed_at, batch_id, quotes[{symbol, source_symbol, bid, ask, last?, mid?, spread?, broker_ts}]}` to `POST /ingest/v1/batch` with `X-Ingest-Secret` (exact header from 04-01's server.go). Bounded capped-exponential backoff on 5xx/network; 4xx NEVER retried: 401/403 -> `TransportAuthError`, 400 `details.supported` -> `TransportVersionError` (hard config error), other 4xx -> `TransportValidationError`. Secret value never logged (header name only). `RouteEvent` validated against the closed reason-code list from migration 0006 (`primary_up`/`failover`/`operator_reset`); `post_route_event` is the client-side operator log stream — 04-01's RouteTracker owns the authoritative route_change_events row, so the gateway has no client route-event endpoint by design. Response parse tolerates both the §2 envelope form (current landed server.go) and the unwrapped form.
  - `collector/poller.py` — per-feed loop: observed_at stamped at read time (around the adapter call), batch assembled with bid/ask/mid/spread as decimal STRINGS (`PollerError` if a price is not a str — the float invariant is enforced at the boundary), one batch per poll interval = the heartbeat cadence (server BatchHook turns batches into the collector last-seen signal). No partial batch: any failure before the post emits nothing. Per-cycle failures keep the loop alive; `max_consecutive_failures` (default 5) crashes the thread into main's supervised restart. Auth/validation rejections are fatal to the poller (no mindless restart). Instance change emits `primary_up` (first observation) / `failover` (reconnect); local generation is informational (1 on first, +1 on failover — the server owns the authoritative value).
  - `collector/main.py` — supervised entrypoint: `--config` YAML, `PRICEHUB_INGEST_URL`/`PRICEHUB_INGEST_SECRET` env (secret never in files/argv/logs); one poller thread per feed; crash -> restart with capped exponential backoff (ladder resets if the crashed thread had done real work); SIGINT/SIGTERM/SIGBREAK -> stop event, all threads joined, return 0; fatal config error -> exit 1 without restart.
  - `collector/pyproject.toml` — minimal setuptools package; `[tool.pytest.ini_options] pythonpath=["."]` makes tests runnable without an install step.
- **`collector/config/feed-001.yaml`** — feed #1: `feed_id: feed_exness_mt5_a` (CONTRACT §14 placeholder naming; concrete list pending gate-01), `source_instance_id: src_e2e_7f21`, `poll_interval_ms: 1000`, `stale_threshold_ms: 5000 # pending Phase 0 gate-04`, `ttl_ms: 30000`, symbols XAUUSD + BTCUSD, `session_calendar: open`, `version: 1`. Validated by a dedicated unit test that loads the shipped artifact.
- **`collector/tests/`** — 44 unit tests (AC-1..AC-4: config schema/cross-field, contract-shaped batches + never-float enforcement + route events + heartbeat cadence, transport auth/retry/version behavior against a real localhost HTTP server, supervised restart/graceful shutdown/fatal-exit/missing-secret) + `test_e2e_quote_flow.py` (AC-5, black-box).

## E2E topology (deviation, forced by the scaffold stub)

`go-core/Dockerfile` is still the Phase-2 scaffold stub (`sleep infinity`), so the compose `core-api` service cannot serve HTTP and it holds host port 8080. The E2E fixture therefore: (1) writes a runtime-only compose override to a temp dir that publishes the compose postgres on 127.0.0.1:55433 (no repo file outside `collector/` is touched); (2) `kiri compose rm -sf core-api` (D-010) to free 8080; (3) `kiri compose up -d postgres` + pg_isready loop (L-013); (4) builds the real core from go-core and runs it as a host process (migrations at startup), waits /healthz; (5) seeds idempotent SQL fixtures (users/workspaces/plans/plan_versions/subscriptions 'active' + 7d window/entitlements '*' capability quotes/projects/api_keys with sha256 secret_hash/route_states pre-registration) via `kiri compose exec -T postgres psql`; (6) runs the collector subprocess (`python -m collector.main`, MockAdapter + real transport) with the ingest secret passed by env; (7) teardown shuts the collector and core cleanly (SIGBREAK with terminate fallback, asserted exited) and restores `core-api` via compose, then asserts `kiri compose ps` shows postgres healthy + core-api Up. The compose topology works unchanged once the real core Dockerfile lands (spec target file 8's replacement).

## Verification (all re-run in-session, exit codes read bare)

- `python -m pytest collector/tests/test_config.py collector/tests/test_poller.py collector/tests/test_transport.py collector/tests/test_main.py -q` -> rc=0 (44 passed); full suite incl. E2E -> rc=0 (48 passed); E2E alone run 3x green (4 passed each).
- `ruff check collector` -> rc=0.
- `go build ./...` + `go vet ./...` -> rc=0 (after the config fix below).
- E2E flow proven on the live wire: wrong secret -> 401 `unauthenticated` + no quote served (data [] and symbol_not_found for both symbols) BEFORE the collector runs (L-005, order-dependent); then the collector's batches land and `GET /v1/quotes/latest?feed_id=...&symbols=XAUUSD,BTCUSD,VNMUSD` returns 200 with the §14 payload — decimal-string bid/ask/mid/spread (asserted on the RAW body: regex proves no bare-float price and that prices are quoted decimals), `last: null`, timestamps triple, age_ms {observation, source_time}, route {source_instance_id, generation: 1}, quality_flags [], status {collector: connected, quote: available}, capture_mode mt5_polling, meta.request_id — plus the `symbol_not_found` partial-success entry with `details.symbol: VNMUSD`; `GET /v1/feeds/feed_exness_mt5_a/status` shows collector connected / quote available / route_generation 1 / session_calendar open / stale_threshold_ms 5000; a 400 version rejection is proven to hit the gateway exactly once (hard failure, no retry).
- L-007: every written file re-read post-write; one corrupted transport tail (a botched Write ending) and one leftover dead line in test_config were caught by the re-reads and fixed.

## Task status

| Task | Result |
|------|--------|
| 1: collector package + unit tests | done |
| 2: feed-001.yaml + E2E quote flow | done |

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 config schema + cross-field validation (named errors, feed-001.yaml pins) | met |
| AC-2 contract-shaped batches, decimal strings, no partial batch, route events with closed-list codes, heartbeat cadence | met |
| AC-3 transport: X-Ingest-Secret, bounded 5xx/network backoff, 4xx never retried, version rejection hard | met |
| AC-4 supervised main: restart with backoff on crash, graceful shutdown, no orphan threads | met |
| AC-5 E2E quote flow incl. raw-wire decimal-string proof, unknown-symbol partial success, status connected, negative control | met |

## Deviations (auto-fixed, verified, recorded)

- **DEVIATION-04-04-CORE-CONFIG** (`go-core/internal/config/config.go` — not in files_modified): `config.Parse` wrote every required env var through `required()`'s pointers into a THROWAWAY `&Config{}`, so the real `Config` stayed empty — whenever all required vars were present, boot failed with "OAUTH_STATE_KEY must be at least 32 bytes" (len("")<32); when any was missing, the misleading missing-vars error fired instead. The core has NEVER booted (04-01/04-02 verified via `go test` against the DB, not the binary; compose runs the stub). The 04-04 E2E is the first live boot, so the minimal fix landed: `required(c *Config)` binds the pointers to the caller's struct (Parse passes `&c`; Complete builds a throwaway it only iterates names over — semantics unchanged). Verified: go build/vet rc=0 + the core boots, migrates, and serves through the whole E2E. L-014's 5th occurrence pattern (AC requiring a file edit outside files_modified).
- **DEVIATION-04-04-E2E-TOPOLOGY** (no repo files touched): compose `core-api` cannot serve (Dockerfile stub) — the E2E runs the real core as a host process against the compose postgres (published via temp override) and restores the compose stack at teardown. Documented in the test module docstring; goes away when the real core Dockerfile lands.
- **DEVIATION-04-04-ENVELOPE-PARSE**: 04-03 (sibling wave-11 agent, editing concurrently) changed the ingest response into the §2 envelope form (`{"data": {batch_id, accepted, rejected}, ...}`); the transport's parser tolerates both envelope-wrapped and unwrapped shapes. Concurrent-edit hazard noted: server.go/handlers.go/main.go were modified mid-run by 04-03; the ingest/marketdata surfaces this plan asserts against were unchanged by those edits.
- One heavy-handed process cleanup mid-debugging (`wmic` kill by command-line filter) terminated unrelated python.exe processes on the box; all subsequent cleanups used explicit Popen handles. No repo impact.

## Deferred Items

Generated view of .paul/DEBT.toml: DEBT-001 (gate0 operator assets, waiting) / DEBT-002 (L-002 experiment, waiting) / DEBT-009 (SePay sandbox E2E, waiting) — out of scope here. Real mt5api adapter (Phase 0 gate-04), OS service wrapper (Phase 6), multi-feed orchestration, backfill, candle storage: out of scope per plan boundaries.

## Reflect and RSI

- reflect: debugging "core cannot boot" consumed the session's largest chunk — the bug was a real landed-code defect invisible to `go test` because no package ever called Parse with a full env; first-live-boot phases should smoke-boot the binary BEFORE building E2E assertions on top. Non-durable: pytest fixture caching made the "collector died at +208ms" mystery a red herring (root cause was the failing test's fast teardown, not a signal bug).
- rsi: no experiment — the fixes were mechanical (pointer-binding bug, tuple/set comparison, transient relay reset retry). DEBT-002 stays deferred per its standing trigger.

## Next-phase readiness

Wave 11 collector half complete: one verified feed serves XAUUSD/BTCUSD end to end (collector -> versioned ingest -> RAM cache -> REST with provenance). The collector-sim compose service remains a stub; the real core Dockerfile replacement (spec target file 8) remains the open Phase-2+ item that makes `kiri compose up` the full topology. All work sits uncommitted on main per `auto_commit: false` until the operator acts.
