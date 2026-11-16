---
phase: 04-data-plane
plan: 01
status: unified
autonomous: true
date: 2026-11-16
---

# Plan 04-01 Summary: Ingest gateway + RAM quote cache + route processing

## What was built

- **Migration 0006**: `route_states` (feed_id PK, source_instance_id, generation INT default 1, active_since) + `route_change_events` (IDENTITY PK, from/to instance + generation, reason_code CHECK in primary_up/failover/operator_reset, feed index). Zero quote columns — control-plane metadata only.
- **`internal/quotes`**: the `Quote` struct (CONTRACT §7 quote object minus envelope fields; bid/ask/last/mid/spread are decimal STRINGS, json tags frozen for 04-02/03 reuse) + `QuoteCache` — per-feed per-symbol RWMutex store, `Set(feed, instance, generation, quotes)` / `Get(feed, symbol) → (Quote, status)` with available/stale/unavailable thresholds, age_ms computed at read time (observation + source_time, the latter clamped ≥ 0), injectable `now` for fake-clock tests. RAM only: empty on restart is correct behavior; no persistence anywhere.
- **`internal/ingest`**: `server.go` Mounts POST `/ingest/v1/batch` — `subtle.ConstantTimeCompare` on X-Ingest-Secret (missing header compares as ""), 1 MiB MaxBytesReader, `DisallowUnknownFields`, v∈{current, current-1} window, per-quote validation (symbol regex + decimal-string format/positiveness — zero float parsing), partial-success response `{batch_id, accepted[], rejected[{symbol, reason}]}`, batch_id echoed (minted as UnixNano base36 when the collector omits it), tracker called once per batch, cache.Set only for accepted quotes, route updated even when all quotes rejected, received_at = server time, logs carry batch_id/feed_id/counts only. `routes.go`: `RouteTracker.Ingest` — single tx with `SELECT … FOR UPDATE`, same-instance = no-op, new instance = generation+1 + event (`primary_up` iff zero prior events for the feed, else `failover`); generation arithmetic exists here and nowhere else, never decreases.
- **Wiring**: `INGEST_SHARED_SECRET` (optional; main mounts the gateway only when set — the route is never public), `QUOTE_TTL_MS`/`QUOTE_STALE_MS` (defaults 30000/5000). Storage-policy allowlist gains route_states + route_change_events.

## Task status

| Task | Result |
|------|--------|
| 1: migration 0006 + cache + ingest + routes + wiring (delegated) | done |
| 2: in-session verification + guidance-mode security review | done (SECURITY-REVIEW-04-01.md) |

## Verification (bare commands, re-run in-session by the orchestrator)

- `go build ./...` + `go vet ./...`: clean
- Sequential per-package (DSN-gated, count=1): **quotes 98.1% → 100.0%** (orchestrator added the Symbols-surface test the delegate left untested) / **ingest 85.5%** — both ≥ the 80% gate; storage policy gate green with both new tables allowlisted (18 tables / 121 columns on the full schema)
- **All 8 packages green count=1 sequential** (auth 81.5 / authz 100.0 / tenancy 81.3 / apikeys 80.1 / billing 81.7 / storage / ingest 85.5 / quotes 100.0)
- L-005 negative control: inverted the secret compare (`!= 1` → `!= 0`) → `TestIngestAuth` FAILED, exit code read bare = 1; restored → exit 0. The suite genuinely detects the auth fault.
- L-007: delegated test files re-read intact (6 cache fake-clock cases + 8 ingest DSN-gated cases, no `t.Parallel`)
- Scope: `git status` shows exactly the 9 listed files (+ loop state + the recorded ci.yml deviation)

## Cross-plan regression caught at unify

`/v1/me` still queried `users.legacy_role` (dropped in 02-02) — masked for two plans because the auth tests ran on 0001-only databases; this loop's shared test database (all migrations) exposed it: /v1/me 401'd deterministically. Fixed: /v1/me returns identity without a role (roles are per-workspace via /v1/workspaces). The auth fixture gained truncate-at-START hygiene (L-012 applied at fixture start, not just cleanup). Recorded as an additional deviation beyond the delegate's list.

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 RAM cache correct (shape, age, stale/unavailable, rotation, empty-on-restart) | met |
| AC-2 Ingest authentic, versioned, validated (401/400s, partial success, cache+route updates) | met |
| AC-3 Route state durable, generation monotonic, no quote payloads | met |
| AC-4 Coverage ≥ 80% both + security review record + allowlist | met (100.0% / 85.5% + SECURITY-REVIEW-04-01.md) |

## Decisions

- **D-012 (new)**: generation semantics conflict between CONTRACT §7 ("epoch-incremented only on operator reset") and PLANNING.md route rules resolved by reading both together: a NEW `source_instance_id` bumps generation +1 with reason `failover` (or `primary_up` on first observation); `operator_reset` is the epoch jump. Recorded in DECISIONS.md; 04-02 (status endpoint) and 04-03 (`source_changed`) consume this ruling.
- SEC-016-style rationale extended: `subtle.ConstantTimeCompare` used because stdlib has no `ConstantTimeStringCompare` (delegate flagged; `go doc crypto/subtle` confirmed) — same constant-time guarantee.

## Deviations (auto-fixed, verified)

- **DEVIATION-04-01-CI** (recorded in DEBT.toml): the plan's Fact 60 mandates adding `quotes` + `ingest` to CI, but `ci.yml` was absent from `files_modified`, so the delegate could not touch it; the orchestrator edited both the suites loop and the 80% coverage gate in-session at finalize. Root cause is a plan-authoring defect — filed as L-014 (third occurrence of this exact pattern: 02-02, 02-03, 04-01).
- Delegate deviations (all verified harmless): `ConstantTimeCompare` instead of the nonexistent `ConstantTimeStringCompare`; `primary_up` gated on zero prior events (spec-literal) rather than generation==1; test 7 adds an empty-symbol rejection to pin the reason string; `age_ms.source_time` clamped ≥ 0 (clock-skew guard); policy_test allowlist landed as one line with two keys (report said "two lines" — cosmetic).

## Deferred Items

Generated view of `.paul/DEBT.toml`: DEBT-001 (gate0 operator assets, waiting) · DEBT-002 (L-002 experiment, waiting) · DEBT-009 (SePay sandbox E2E, waiting) — each named out-of-scope in this plan. SEC-021/022/023 noted in the review with named revisit triggers (no testable landing condition today).

## Reflect and RSI

- reflect: 3 findings → LEARNINGS L-014 (plan Facts that mandate file edits must list the file in files_modified; hits=3 across 02-02/02-03/04-01, eligible for promotion at unify), LEARNINGS L-015 (pwsh→bash `$?` interpolation prints PowerShell's status, not bash's exit; single-quote the `-c` argument), DECISIONS D-012 (generation semantics ruling). Non-durable: missing `ConstantTimeStringCompare` (compiler catches), one workdir typo, pre-authorized architect skip.
- instruction edits proposed: user-level AGENTS.md shell section gains the `$?`-interpolation gotcha line — awaiting approval.
- rsi: no experiment run — L-014/L-015 are mechanical lessons (check = grep/quote-at-write-time, no before/after comparison warranted); DEBT-002 (L-002 design-lint experiment) stays deferred per its standing trigger.

## Close-out counts

rules: +0 · decisions: +1 (D-012) · learnings: +2 (L-014, L-015), 0 bumped, 0 promoted · debt: +0 added, 0 discharged

Orchestrator reconcile additions: quotes Symbols test (+coverage), /v1/me legacy_role regression fix, auth fixture start-hygiene, all-8-package sequential verification.

## Open risk (reconciled)

- The ingest mount is live-but-unreachable until the collector lands (04-04): no client exists yet, so the shared-secret path has no real traffic. 04-04's E2E (black-box via kiri compose + wrong-secret negative control) is the first live exercise.
- 04-02 must add an `OnBatch(feedID, at)` hook to `server.go` for collector liveness — the only sanctioned edit to this plan's landed code.
- Route semantics for `operator_reset` (epoch jump) are ruled (D-012) but unimplemented: no code path emits `operator_reset` yet; an operator tool will need it.

## Next-phase readiness

Wave 9 complete. Wave 10 (04-02: public catalog/quotes/status endpoints + entitlement + rate limit) unblocks — it consumes the `Quote`/`QuoteCache` shapes and the ingest Mount from this plan. Wave 11 (04-03 SSE ∥ 04-04 collector) follows. All work sits uncommitted on main per `auto_commit: false` until the operator acts.
