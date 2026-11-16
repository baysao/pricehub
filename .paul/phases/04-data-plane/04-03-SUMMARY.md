---
phase: 04-data-plane
plan: 03
status: unified
autonomous: true
date: 2026-11-17
---

# Plan 04-03 Summary: SSE stream + stream tokens + failover source_changed

## What was built

- **Task 1 (already built before this session)**: `internal/streamtoken` — RAM registry (Mint via crypto/rand, `st_` prefix, single-use burn, TTL 300s, per-workspace live-session counter capped at 5, injectable clock) and `api.go` POST /v1/stream-token on the session plane (session + CSRF + Owner/Developer role, §14 shape). Read, not rewritten.
- **Task 2**: `internal/sse` — GET /v1/stream per CONTRACT.md §6. Token-ONLY auth (absent/non-`st_` credential → 401 unauthenticated — an API key is never a stream credential; `st_`-prefixed unknown/spent/expired → 400 `invalid_parameter`; validation of feed_id/symbols precedes the burn so a 400 never spends a token; >20 symbols → 400 `validation_failed`). Entitlement at connect via the pgx resolver (fail-closed: resolver fault → 500 `internal` envelope, stream never half-opens; Missing → 403 `entitlement_missing`; Expired → 403 `entitlement_expired`) and per poll tick mid-stream (revocation → `forbidden` error event + close; window lapse → `entitlement_expired` + close; fault → `internal` + close). First event `stream_open` {protocol_version "1", feed_id, symbols}; `quote` events carry the §7 quote object verbatim (quotes.Quote — one schema everywhere), read from the QuoteCache at the poll cadence; per-symbol coalescing is structural (each tick reads the latest snapshot — intermediates dropped by construction, nothing queued); idle (tick-unchanged, content-fingerprinted, never float-parsed) symbols re-sent at most once per the idle-resend interval; `: keepalive` comment frames on silence (ticker re-armed per write so gaps stay ≤ the interval); no replay, no buffering. `internal/ingest` gains the minimal publish path: `Hub` (sync-only pub/sub, 8-slot subscriber channels, non-blocking drop-on-full publishes, unsubscribe-once cancel funcs, Count() test seam) — after RouteTracker reports a generation change, Mount looks up the tracker's authoritative from/to in route_change_events and publishes (source_status + source_changed payloads) AFTER the cache update so waking streams read new-route quotes first. `internal/config` gains SSE_POLL_INTERVAL_MS (5s), SSE_KEEPALIVE_MS (15s), SSE_IDLE_RESEND_MS (30s), SSE_SATURATION_MS (60s) — contract defaults, shrinkable in test environments. `cmd/core/main.go` mounts /v1/stream-token on the root mux (session plane) and /v1/stream with token+entitlement deps (outside the rate limiter per §3; most-specific pattern wins over the /v1/ subtree). Slow-consumer behavior: per-frame write deadlines (WriteWait, shipped 5s) + sustained-saturation window (shipped 60s) → best-effort envelope-shaped `slow_consumer` error event + close; the deadline is re-armed before the chunk-terminator flush (a silent flush failure cancels the request context server-side and would end the stream without its error event). The stream runs on the request goroutine alone — no per-connection goroutines or queues to leak.
- **Task 3**: guidance-mode security review recorded at `.paul/phases/04-data-plane/SECURITY-REVIEW-03-03-sse.md` (SEC-024..029, all info/low, zero critical/high; per instruction no DEBT.toml writes).

## Task status

| Task | Result |
|------|--------|
| 1: stream-token service + POST /v1/stream-token | done (pre-built; consumed as-is) |
| 2: SSE handler + route-change events + wiring | done |
| 3: guidance-mode security review | done (findings file only) |

## Verification (all re-run in-session)

- `go build ./...` + `go vet ./...`: clean; gofmt clean on all touched files (pre-existing CRLF drift in untouched packages left alone).
- With `TEST_POSTGRES_DSN` (L-013: server up on 55432), sequential per-package `-count=1`: **sse 90.4% / streamtoken 83.8% / ingest 74.8%** — sse and streamtoken ≥ the 80% gate; ingest unchanged from 04-01 scope (publish path covered, fault branches not).
- `-race -run "TestStream|TestSSE"`: green.
- Cleanup proof: `TestStreamDisconnectCleanup100Cycles` — 100 connect/close cycles, hub subscriber count and registry live-session count return to 0 after EVERY cycle, goroutine count returns to baseline.
- Event ORDER asserted (AC-5): end-to-end through the real ingest batch path (route_states rotation → cache update → hub publish) `source_changed` {from 1, to 2 — tracker-authoritative} strictly precedes the first generation-2 quote, and every post-banner quote serves only the new route's prices (no Bid/Ask mixing).
- Negative controls (L-005): spent token re-use lands in the 400 branch (`TestStreamSpentTokenRejected`); the streamtoken package's second-consume control (`ErrSpent`) and expired control remain green.
- Fault branch (L-011): entitlement resolver fault at connect → 500 `internal` envelope, `Content-Type: application/json`, no `stream_open` in the body (stream never half-opens).
- L-007: handler.go and handler_test.go re-read after the final edits.

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 mint (session plane) | met (Task 1, pre-built; tests green in-session) |
| AC-2 lifecycle + caps | met (spent/unknown → 400 invalid_parameter; over-cap → 403 forbidden incl. a 20-way parallel race test; API key → 401) |
| AC-3 stream_open first with protocol_version "1" | met (first event asserted; symbols echoed; 200 + text/event-stream) |
| AC-4 quote events at poll cadence + idle resend cap | met (§7 quote object shape asserted; idle window counted within the cap; content changes resend immediately) |
| AC-5 source_changed ordering | met (both the quote-side generation-jump fallback and the end-to-end ingest publish path; strict before-first-new-route-quote assertions; no route mixing) |
| AC-6 keepalive + no replay | met (comment frames only during silence, ≥2 per shortened window; reconnect reads stream_open then the NEXT fresh snapshot, no gen-1 replay) |
| AC-7 slow-consumer closure | met (sustained-window semantics: ≥3 consecutive saturated writes at the shortened config, envelope-shaped slow_consumer error event attempted, then close; never a first-failure close) |
| AC-8 mid-stream entitlement loss | met (revocation → forbidden + close; expiry → entitlement_expired + close; cleanup to zero sessions) |
| AC-9 21 symbols → 400 before open | met (validation_failed; the same token still opens a stream afterward — validation precedes the burn) |

## Deviations

- `internal/marketdata/handlers.go`: added one exported read accessor (`LastSeen.Seen`) so the SSE `source_status` event builds the §7 collector field from the single LastSeen source of truth instead of a second tracker (a second tracker would violate the one-status-object rule worse than the accessor). Not in files_modified.
- `internal/ingest/server_test.go`: one line — Mount call gains the hub argument (signature extension).
- `internal/sse` carries a `Deps.WrapWriter` test seam (production nil): real kernel buffers on Windows loopback absorb megabytes and then fail writes in platform-dependent ways (the next conn write fails instantly with a deadline error and net/http cancels the request context), so the §6 sustained-saturation behavior cannot be driven through a real socket reliably; the seam keeps the real deadline mechanics (`saturatingWriter` records attempted frames, fails stalled writes with `os.ErrDeadlineExceeded`). Documented in the Deps comment and the security review.
- The publish path queries route_change_events for the authoritative from/to generations (rare event; one indexed SELECT after a committed rotation) instead of extending RouteTracker.Ingest's return signature — routes.go stays untouched.

## Decisions

- **SSE quote event data = quotes.Quote verbatim**: §6 names "the unified quote object (section 7)" and §7 names the SSE quote event as a consumer of that object; quotes.Quote is the one struct "reused by every market-data endpoint" (bid/ask/last/mid/spread + timestamps + age_ms + capture_mode + route + quality_flags as decimal strings). The §14 REST wrapper (identity/status envelope) stays REST-only.
- **Mid-stream closure vocabulary**: connect-time rejects use §3 (`entitlement_missing`/`entitlement_expired` envelopes); mid-stream closes use §6's closure list — Missing (incl. revocation) → `forbidden`, Expired → `entitlement_expired`, resolver fault → `internal` — per AC-8's "or forbidden per revocation cause".
- **First quote waits one poll tick** (no immediate snapshot send): §6 "the client re-subscribes and reads the next quote as the fresh snapshot".
- **Over-cap ordering burns the token** (Consume → Admit): documented in the handler; self-griefing only (SEC-027).
