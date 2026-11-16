---
phase: 04-data-plane
plan: 02
status: applied
autonomous: true
date: 2026-11-16
---

# Plan 04-02 Summary: Catalog + quotes/latest + status + entitlement + rate limit

## What was built

- **Task 1 (completed 04-01, landed with it)**: migration 0007 `usage_counters (id UUID PK, api_key_id FK→api_keys(id), period_start TIMESTAMPTZ, calls BIGINT default 0, UNIQUE(api_key_id, period_start))` — control-plane only, allowlisted in policy_test. `internal/usage` Counter (durable upsert-increment per key per period). `internal/entitlement` Resolver + Middleware (decisionSQL: one round trip for grant (feed_id = $2 OR '*') + subscription status; Missing → 403 entitlement_missing; classify() with 72h past_due grace per S5; catalog lane = check every feed once per request, feed lane = one Check). `internal/ratelimit` fixed-window per key, cap+window from plan_versions, RAM window + durable counter in one path, X-RateLimit-* on pass and 429, 429 = rate_limited + Retry-After. `internal/httpx/errors.go` §3 vocabulary; `envelope.go` gains WriteEnvelope (§4 partial success), WriteJSONPage + PageRequest (§8 pagination, server-clamped).
- **Task 2**: `internal/catalog` — GET /v1/providers, /v1/feeds, §8 cursor pagination (cursor = last row's key, compared verbatim), caps 100/500 clamped server-side, rows from a static provider/instrument table filtered by Resolver.ViewFrom per row. `internal/marketdata` — GET /v1/quotes/latest (§4 partial success via httpx.WriteEnvelope; serves ONLY from the RAM QuoteCache; unknown feed → 404 not_found; malformed symbols → 400 invalid_parameter; >20 → 400 validation_failed; entries wrapped per §14: provider_id/feed_id/instrument_id + nested quote{bid,ask,last(null when absent),mid,spread} + timestamps + age_ms + route{source_instance_id,generation} + quality_flags [] + status{collector,quote}) and GET /v1/feeds/{id}/status (§7 object: collector from LastSeen + 90s, quote from cache freshness, route from route_states, session_calendar "open", stale_threshold_ms 5000). `cmd/core/main.go` mounts apikeys → entitlement → ratelimit → catalog + marketdata; apikeys.Mount takes a variadic UsageEnricher (marketdata provides the adapter); §14 `provider_id`/`instrument_type` carry gate-01 "unknown" placeholders; feed→provider mapping mirrors catalog's providerOf.
- **Task 3**: skipped (security_audit.enabled: false in .paul/config.md) — per R-9 the guidance-mode review does not run; no findings to record.

## Task status

| Task | Result |
|------|--------|
| 1: migration 0007 + usage + entitlement + ratelimit + httpx (delegated 04-01; died on provider usage limit) | done (landed in-session with Task 2) |
| 2: catalog + quotes/latest + status + main wiring | done |
| 3: guidance-mode security review | skipped (security_audit.enabled: false) |

## Verification (all re-run in-session)

- `go build ./...` + `go vet ./...`: clean
- Readiness L-013 (`kiri exec ph-test-pg pg_isready`) then SEQUENTIAL per-package, `-count=1`, coverage:
  **usage 92.9% / entitlement 94.0% / ratelimit 90.6% / apikeys 80.1% / catalog 82.7% / marketdata 86.5%** — all ≥ the 80% gate
- Negative control (L-005): inverted `case view.Missing:` in entitlement/middleware.go → suite FAILED rc=1; restored exactly, suite green again. Exit codes read bare via `${PIPESTATUS[0]}`.
- L-007: all test files re-read post-write; one corrupted line caught and fixed (`handlers_test.go:369`)
- **Flaky-401 root cause (L-006-style finding)**: the intermittent 401s that looked like test flakiness were a real production bug — `mint()` used raw base64url for the keyid, and `Resolve` splits keyid from secret on the FIRST `_`; a keyid containing `_` (~12% of mints: 8 chars × 1/64) parsed wrong → lookup misses → every request 401s for that key forever. Proven via a diagnostic wrapper (rowcount=0, no SQL error server-side) after orphan processes, tracer, and pool theories were eliminated. **Fixed in `mint()`**: regenerate until the keyid is `_`-free. 6 consecutive full marketdata runs green after the fix (was ~40% failure rate); production behavior improvement, not a test change.
- Scope: git status shows exactly the planned files + the 3 unplanned edits recorded under Deviations.

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 envelope everywhere | met (httpx only; apikey material never logged) |
| AC-2 partial success + §14 verbatim | met (TestQuotesLatest/Structural: 200, wrapper fields, symbol_not_found ×1, decimal strings, last null when absent) |
| AC-3 structural rejects | met (404 not_found / 400 invalid_parameter / 400 validation_failed) |
| AC-4 entitlement gates | met (missing/expired 403s; '*' sentinel passes every feed) |
| AC-5 rate limit | met (429 rate_limited + Retry-After + X-RateLimit-* on pass and 429) |
| AC-6 status per §7 | met (connected/disconnected 90s, available/stale/unavailable, route from route_states) |
| AC-7 usage durable + surfaced | met (usage_counters durable; /v1/usage §14 shape via enricher, zero-fill on fault) |
| AC-8 catalog filtered + paginated | met (entitlement-filtered lists, meta.next_cursor null on last page, caps clamp server-side) |

## Decisions

- **D-013 (new)**: `mint()` keyid charset restriction — the parse convention (split keyid/secret on first `_`) is correct and frozen by CONTRACT §1 (`ph_<keyid>_<secret>`); the keyid therefore must not contain `_`. Base64url can emit `_`, so mint loops until the keyid is `_`-free. Alternative rejected: splitting on last `_` (secret can also contain `_`; shifting the convention changes the frozen wire format).
- **D-014 (new)**: catalog rows come from a static in-code provider/instrument table (gate-01 placeholders), filtered by entitlement; real provider registration is Phase 0/gate-01, and the entitlement resolver is the single visibility authority. Documented so 04-03/04-04 don't re-invent a source.

## Deviations (auto-fixed, verified)

- **DEVIATION-04-02-A** (`go-core/internal/apikeys/api.go`, not in plan's files_modified): Mount gained a variadic `UsageEnricher` parameter and /v1/usage now enriches from it (best-effort zero-fill on failure) — the plan's Task 2 lists only catalog/marketdata/main files, but AC-7's §14 usage shape must be served by the route that already exists in apikeys. Verified: TestUsageEnrichment + apikeys package green.
- **DEVIATION-04-02-B** (`go-core/internal/httpx/envelope.go`, not in plan's files_modified): added WriteEnvelope/WriteJSONPage/PageRequest — §4 partial-success + §8 pagination need shared envelope helpers and the plan assumed they existed. Verified: catalog + marketdata packages green.
- **DEVIATION-04-02-CI** (`.github/workflows/ci.yml`, not in files_modified — L-014's 4th occurrence): both loops gained the six new packages (test loop: usage entitlement ratelimit catalog marketdata; 80% gate loop: usage ratelimit catalog marketdata — apikeys already gated). Verified: `go tool cover` percentages from the local runs are all ≥ 80.</think><tool_call>edit<arg_key>newString</arg_key><arg_value>- **DEVIATION-04-02-C** (`go-core/internal/apikeys/models.go`, listed in no plan's files_modified): `mint()` keyid `_`-collision fix per D-013. Verified by 6× consecutive green marketdata runs + apikeys suite green.
- **DEVIATION-04-02-CI** (`.github/workflows/ci.yml`, not in files_modified — L-014's 4th occurrence): both loops gained the six new packages (test loop: usage entitlement ratelimit catalog marketdata; 80% gate loop: usage ratelimit catalog marketdata — apikeys already gated). Verified: all local coverage percentages ≥ 80; ci.yml parses as valid YAML.
- Pre-existing `gofmt -l` noise on ~25 files (CRLF line endings) — untouched per scope discipline.
- `cover_ingest` artifact (04-01 coverage output, un-ignored) deleted at closeout; sibling `cover_*.out` files are gitignored and left alone.

## Deferred Items

Generated view of .paul/DEBT.toml: DEBT-001 (gate0 operator assets, waiting) · DEBT-002 (L-002 experiment, waiting) · DEBT-009 (SePay sandbox E2E, waiting) — each named out-of-scope in this plan. Real feed/provider registration (gate-01), SSE (04-03), collector (04-04) all named out-of-scope.

## Reflect and RSI

- reflect: 4 findings → LEARNINGS L-016 (flaky-looking test failures in packages sharing a DB fixture can be real product bugs — mint/Resolve keyid `_` collision; diagnose by capturing the swallowed error, never by retrying), L-017 (git checkout can't restore untracked files — the L-005 negative-control restore needs an edit-tool revert or a backup copy; sed-inversion + git-checkout assumed tracked), DECISIONS D-013/D-014. Non-durable: stale diag scripts in temp dir (deleted at closeout).
- instruction edits proposed: none this plan.
- rsi: no experiment — L-016/L-017 are diagnosis-discipline lessons (capture-the-error, restore-verification); no before/after benchmark warranted; DEBT-002 stays deferred per its standing trigger.
