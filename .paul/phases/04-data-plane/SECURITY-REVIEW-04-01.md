# Security review: ingest gateway + RAM cache + route processing (plan 04-01)

Guidance-mode review per D-008/config.md (profile standard), run 2026-11-16 over the 04-01 diff: migration 0006, `internal/quotes` (Quote + QuoteCache), `internal/ingest` (server + RouteTracker), config keys, main wiring, storage-policy allowlist.

## Findings

| ID | Sev | Status | Finding | Evidence |
|----|-----|--------|---------|----------|
| SEC-021 | low | noted | Minted `batch_id` (when the collector omits it) is `UnixNano` in base36 — two batches minted within clock granularity can collide. Cosmetic only: batch_id is an echo/correlation field, never a cache or DB key. The real collector (04-04) always sends batch_id. Optional hardening: 8 bytes of crypto/rand. | server.go batchID mint |
| SEC-022 | info | noted (by design) | One shared secret authorizes all feeds: a secret-holder can rotate routes / write caches for any feed (route-spoofing blast radius = whole data plane). Accepted by the in-plan transport decision (single operator, collector is our own component on an operator VPS, outbound-only). Revisit if multi-tenant collectors ever exist — would need per-feed credentials. | server.go Mount, main.go wiring |
| SEC-023 | low | noted | Batch-level `observed_at` and the collector's declared `generation` are accepted-but-ignored; the server stamps observed = received at ingest time. `age_ms.observation` therefore measures server-side age, not collector-side. Harmless at seconds-scale poll intervals; 04-02's status endpoint consumes cache freshness (which uses the same stamps) so behavior is self-consistent. | server.go receivedAt, quotes.QuoteRoute |

## Verified clean

- **Constant-time secret compare**: `subtle.ConstantTimeCompare(header, secret) != 1` → 401; missing header compares as `""`. Length-difference early return leaks only the secret's length (operator-chosen, high entropy) — same acceptance rationale as SEC-016. Secret never logged (main logs mount state + ttl/stale only; server logs batch_id/feed_id/counts).
- **Parse safety**: 1 MiB `MaxBytesReader`; `DisallowUnknownFields`; decimal validation is format-regex + digit-string comparison — zero float parsing in the whole pipeline (grep: no ParseFloat/float64 under internal/).
- **SQL**: all RouteTracker statements parameterized; single tx with `SELECT … FOR UPDATE` serializes rotations; generation arithmetic exists only in routes.go and only increments.
- **Storage invariant**: route_states/route_change_events carry metadata only (no quote columns — migration audited); RAM cache is the only quote holding area; storage-policy gate green with both tables allowlisted.
- **Fail order**: auth (constant-time) → size cap/parse → version window → per-quote validation → tracker → cache. Unauthenticated requests cost one compare; unknown-feed lookup happens only for secret-holders.
- **Cache races**: single RWMutex; Get copies the entry out and recomputes age; no internal slice/map escapes (QualityFlags reassigned to a fresh slice on both paths).
- **Negative control (L-005)**: inverted the compare to `!= 0` → `TestIngestAuth` failed (exit 1, bare), restored → exit 0. The suite genuinely detects the auth fault.

## Debt

No new debt rows: SEC-021/022/023 are noted findings without a testable landing condition today; SEC-022's trigger (multi-tenant collectors) and SEC-023's consumer (04-02 status) are named above.

## Coverage note

quotes 100.0%, ingest 85.5% (per-package totals, DSN-gated integration tests included); both ≥ the 80% gate now wired into the CI suites loop (Fact-60 deviation recorded in DEBT.toml). `go build`/`go vet` clean; storage gate green.
