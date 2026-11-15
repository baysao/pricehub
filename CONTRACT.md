# CONTRACT.md: the pricehub contract annex

**Status:** `frozen: reviewed 2026-11-16 by operator (owner); v0.1.0 is the implemented contract`
**Version:** 0.1.0 (annex versioning: every change to a normative section bumps the version and records the change in the changelog at the end; endpoints declare the annex version they implement)
**Rule:** this annex is the source. Every customer-facing endpoint implements it; no endpoint ships without it. Conflicts between this annex and code are annex bugs or code bugs, never silent divergence.

Normative language: MUST, MUST NOT, SHOULD, MAY per RFC 2119.

## 1. Conventions

- Customer namespace: `/v1` only. No exceptions.
- Timestamps: UTC, ISO 8601 with milliseconds (`2026-01-15T10:30:00.290Z`). Field suffix `_at` for instants.
- Prices: decimal strings (never floats). Money: integer minor units + ISO currency code (`amount_minor`, `currency`).
- Ages: `age_ms: {observation, source_time}` (PRD DATA-05 wording aligns to this).
- Every response carries `meta.request_id` (the server-generated correlation id, echoed in logs).
- Identity planes (from PLANNING.md Auth Strategy): dashboard/control plane = Google OIDC session cookie; Market Data API = API key (`Authorization: Bearer ph_<key>`); stream = short-lived stream token. The API key MUST NOT appear in any query string.

## 2. Error envelope

One envelope everywhere.

```json
{
  "data": null,
  "errors": [
    { "code": "unauthenticated", "message": "Missing or invalid API key.", "details": {} }
  ],
  "meta": { "generated_at": "2026-01-15T10:30:00.320Z", "request_id": "req_9f2c41e7" }
}
```

Rules:

- `data` is the payload on success, `null` on full failure.
- `errors` is empty on full success; non-empty on any failure (4xx/5xx) and on partial success (section 4).
- Each error: `code` (machine-readable, section 3), `message` (human-readable English sentence, stable per code), `details` (object; may carry `field`, `symbol`, `feed_id`).
- The HTTP status carries the class; the body carries the reason. Clients branch on `code`, never on message text.

## 3. Error code vocabulary

| code | HTTP | Retryable | Meaning |
|------|------|-----------|---------|
| `unauthenticated` | 401 | no | Missing, malformed, or revoked credential. |
| `forbidden` | 403 | no | Authenticated but not permitted (role, CSRF, admin plane). |
| `entitlement_missing` | 403 | no | No `{feed, capability, region}` entitlement for this workspace. |
| `entitlement_expired` | 403 | no | Entitlement existed, expired (trial end, renewal lapsed, suspension). |
| `rate_limited` | 429 | yes | Per-plan rate limit exceeded (section 5). |
| `invalid_parameter` | 400 | no | Malformed parameter (bad cursor, unknown enum, oversized list). |
| `symbol_not_found` | 200 partial / 404 | no | Symbol unknown for the feed (partial-success rules, section 4). |
| `feed_unavailable` | 200 partial / 404 | yes | Feed exists but is degraded/unavailable (status schema, section 7). |
| `not_found` | 404 | no | Resource does not exist (also the cross-tenant response: no existence leak). |
| `conflict` | 409 | no | Idempotent replay with a different payload, or a state conflict. |
| `validation_failed` | 400 | no | Cross-field rule failed (e.g. page size over cap). |
| `internal` | 500 | yes | Server fault. Retry with backoff; include `request_id` in reports. |
| `slow_consumer` | stream closure | no | SSE only: 60 s sustained send-buffer saturation closed the stream. Not an HTTP response. |

`401` vs `403`: 401 means the credential itself is missing/invalid/revoked; 403 means the credential is valid and the action is not permitted.

## 4. Partial-success rules (multi-symbol requests)

Applies to every request taking a `symbols` list (multi-symbol by design).

- Unknown or unavailable symbols do not fail the request. The response returns `data` entries for the served symbols and one `errors[]` entry (`symbol_not_found` or `feed_unavailable`) per unserved symbol, each `details.symbol` set. HTTP status is 200.
- If NO requested symbol is servable, `data` is an empty array, `errors[]` carries one entry per requested symbol, and HTTP status is 200 (the request itself was valid; the resource state is in the payload).
- A request is rejected outright (400/404) only when its STRUCTURE is invalid: unknown `feed_id`, malformed list, over-cap list size.

## 5. Rate-limit response contract

- Dimension: per API key, keyed to the key's plan. One bucket per key (call-counter metering per D-004; stream connections are capped separately by stream-token session caps, section 6).
- 429 body: the standard error envelope with `code: "rate_limited"`.
- Headers on every Market Data response (and on 429s from any plane):
  - `X-RateLimit-Limit`: the plan's request cap per window.
  - `X-RateLimit-Remaining`: requests left in the current window.
  - `X-RateLimit-Reset`: epoch seconds when the window resets.
  - `Retry-After`: seconds (present on 429 only).
- Values (caps, window length) are plan configuration, NOT annex constants. The annex fixes the mechanism and headers; PLANNING.md OQ7 resolution (call counter + per-plan rate limit) fixes the dimension.

## 6. SSE stream contract

Endpoint: `GET /v1/stream?token=<stream-token>&feed_id=<feed_id>&symbols=<csv>`.

- Stream token: obtained via `POST /v1/stream-token` (session-authenticated). Properties, fixed here: **single-use**, TTL **300 seconds**, max **5 concurrent sessions per workspace**. A spent, expired, or over-cap token request returns the error envelope (`code: "forbidden"` for over-cap, `invalid_parameter` for expired/spent). The API key never appears in the stream URL.
- First event (mandatory): `event: stream_open` with `data: {"protocol_version": "1", "feed_id": "...", "symbols": [...]}`. Clients MUST verify `protocol_version` before processing further events; a mismatch is a client bug to surface, not to tolerate.
- Event types:
  - `quote`: latest snapshot per symbol, the unified quote object (section 7).
  - `source_status`: feed status change (collector/quote status, section 7 status object).
  - `source_changed`: emitted BEFORE the first `quote` from the new route; carries `{"from_generation": N, "to_generation": N+1}`. In-feed failover only; Bid/Ask never mixes across routes or brokers.
  - `error`: envelope-shaped error (e.g. entitlement revoked mid-stream).
- Poll cadence: events are pushed at the feed's poll interval; idle symbols (tick-unchanged) are re-sent at most once per 30 s.
- Keep-alive: `: keepalive` comment frames every 15 s of silence.
- Reconnect: no replay. The client re-subscribes and reads the next `quote` as the fresh snapshot. The server MUST NOT buffer or replay history (market data is not durable per section 11).
- Slow-consumer behavior (one behavior, fixed): the server coalesces per symbol, always delivering the latest snapshot and dropping intermediates. If the client's send buffer stays saturated for 60 consecutive seconds, the server emits `event: error` with `code: "slow_consumer"` and closes the stream; the client reconnects per the no-replay rule. The server never queues unbounded history.
  - Vocabulary note: `slow_consumer` joins the section 3 table as stream-only, HTTP-equivalent n/a (stream closure, not an HTTP response).
- Stream closure: server closes with `event: error` (`code: "entitlement_expired"` / `"forbidden"` / `"slow_consumer"`) when entitlement, token validity, or backpressure ends the stream.

## 7. Unified status schema

ONE status object everywhere: inside every quote payload, as the `GET /v1/feeds/{feed_id}/status` payload, and inside SSE `source_status`/`source_changed` events.

```json
{
  "collector": "connected",
  "quote": "available",
  "route_generation": 4,
  "route_active_since": "2026-01-10T02:00:00.000Z",
  "source_instance_id": "src_opaque_7f21",
  "session_calendar": "open",
  "stale_threshold_ms": 5000
}
```

- `collector`: `connected` | `disconnected`.
- `quote`: `available` | `stale` | `unavailable`. `stale` = last observation older than the feed's `stale_threshold_ms` while the session is open; `unavailable` = no servable quote (no route, or session closed with no cached quote).
- `route_generation`: monotonic, epoch-incremented only on explicit operator reset (PLANNING.md route lifecycle). `source_instance_id` is opaque and never reused.
- `stale_threshold_ms`: per-feed config value (`pending Phase 0 gate-04`; schema fixed here, cross-field rule stale >= polling, TTL >= stale per PLANNING.md line 149).

Quote object (the `quote` field of market-data payloads and SSE `quote` events): the PRD §9.3 example shape verbatim, including `timestamps: {source_time_utc, observed_at, received_at}`, `route: {source_instance_id, generation}`, `quality_flags: []`.

## 8. Pagination

- Cursor-based: list payloads carry `meta.next_cursor` (opaque string; `null` on the last page). Clients MUST NOT parse the cursor.
- Request: `?cursor=<opaque>&limit=<n>`. Unknown/ expired cursor: 400 `invalid_parameter`.
- Page-size caps (server-clamped, never errored unless above hard cap): feeds 100, instruments 500, invoices 50, usage 200, admin reconcile queue 100.
- Max-symbols guard: `symbols` lists accept at most 20 entries; above the cap the request is rejected 400 `validation_failed`.

## 9. Transition tables

Both machines are closed: every state has at least one inbound and one outbound edge, except terminal states (`refunded`, `expired` on subscription, `cancelled` on payment). `exercised` = live in Phase 1; `reserved` = defined now, exercised when its feature ships. Payment state and subscription state are stored and transitioned separately (PRD PAY-05); the only coupling is the cross-machine edge (row P8).

Payment machine (PaymentIntent; states per PLANNING.md line 127):

| # | from | event | guard | to | side-effects | actor | ann. |
|---|------|-------|-------|----|--------------|-------|------|
| P1 | created | checkout session created | plan + channel valid | pending | provider reference stored; amount+currency locked; order_code (env-pinned) issued; QR rendered | system | exercised |
| P2 | pending | webhook verified | signature OK + amount match + order match, first occurrence | paid | PaymentEvent stored (`provider_transaction_id` unique); entitlement granted; receipt queued; AuditEvent (system path) | webhook | exercised |
| P3 | pending | expiry | `expires_at` passed, no qualifying webhook | expired | QR dead; status page shows expired | cron | exercised |
| P4 | pending | webhook mismatch | signature OK, amount/order mismatch | needs_reconciliation | PaymentEvent stored; queue entry; alert webhook-failure | webhook | exercised |
| P5 | pending | provider error | provider reports failure | failed | terminal for this intent; new intent required | webhook | exercised |
| P6 | expired | late payment observed | webhook/transfer within provider query window | needs_reconciliation | PaymentEvent stored; queue entry | cron or webhook | exercised |
| P7 | created | cancel route | actor owns workspace, state = created | cancelled | terminal; QR voided | owner (session) | exercised (`POST /v1/billing/payments/{id}/cancel`) |
| P8 | needs_reconciliation | admin resolves paid | elevated role + evidence recorded | paid | entitlement granted; AuditEvent (mandatory); subscription renews per S7 | admin | exercised |
| P9 | needs_reconciliation | admin resolves refund | elevated role + evidence recorded | refund_pending | AuditEvent (mandatory) | admin | reserved (refund rails, OQ9) |
| P10 | needs_reconciliation | admin resolves void | elevated role; no recoverable payment | refunded | AuditEvent (mandatory) | admin | reserved (OQ9) |
| P11 | paid | refund requested | OQ9 policy decided; elevated role | refund_pending | AuditEvent | admin | reserved (OQ9) |
| P12 | refund_pending | refund executed | provider/transfer confirmed | refunded | entitlement revoked if active; AuditEvent | admin | reserved (OQ9) |
| P13 | pending | duplicate webhook | `provider_transaction_id` already stored | pending | idempotent no-op; PaymentEvent NOT duplicated | webhook | exercised |

Subscription machine (states per PLANNING.md line 125; D-004 posture):

| # | from | event | guard | to | side-effects | actor | ann. |
|---|------|-------|-------|----|--------------|-------|------|
| S1 | (none) | signup | Google OIDC, `email_verified` | trialing | workspace + Owner membership created; 7-day trial entitlement (all feeds); trial `current_period_end` set | system | exercised |
| S2 | trialing | payment `paid` (P2) | intent for the plan, before trial end | active | paid entitlement replaces trial; `current_period_end` = +1 period | system | exercised |
| S3 | trialing | trial end, no payment | trial `current_period_end` elapsed | expired | zero-grace full dark: entitlement stops; API returns `entitlement_expired` | cron | exercised |
| S4 | active | renewal payment `paid` | before `current_period_end` (or within past_due window) | active | `current_period_end` extended; AuditEvent (system path) | webhook | exercised |
| S5 | active | period end, unpaid | `current_period_end` elapsed | past_due | 72-hour "renewal due" serve window opens; data plane still served | cron | exercised |
| S6 | past_due | payment `paid` | within 72-h window | active | window closes; `current_period_end` extended | webhook | exercised |
| S7 | past_due | 72-h window elapsed | no payment | expired | full dark; API returns `entitlement_expired` | cron | exercised |
| S8 | expired | payment `paid` (P8 reactivation path) | new intent paid after expiry | active | entitlement restored; cross-machine edge "late payment renews subscription" | admin or webhook | exercised |
| S9 | active | owner cancels | session, Owner role | cancelled | entitlement stops at period end (serve through `current_period_end`) | owner | reserved (cancellation UI, Phase 2) |
| S10 | active or past_due | admin suspends | elevated role, abuse or dispute | suspended | entitlement held; AuditEvent | admin | reserved (OQ18 admin scope) |
| S11 | suspended | admin restores | elevated role | prior state | AuditEvent | admin | reserved (OQ18) |

Rules the tables encode:

- `created` = the order exists, the provider has not been called; `pending` = the provider reference is stored. Nothing else distinguishes them.
- Entitlement exists ONLY on backend-confirmed `paid` (P2, P8). Redirect, screenshot, or client claim never grants it.
- Late payment renews the subscription only through P6 -> P8 -> S8. A webhook alone never touches the subscription machine.
- Duplicate/out-of-order webhooks are idempotent no-ops (P13) or land in needs_reconciliation (P4); out-of-order `paid -> refunded` reversal follows P11/P12 (reserved with OQ9).
- Every admin-touching edge writes an AuditEvent.

## 10. Admin routes (named)

All require the elevated admin role (staff plane; OQ18 scope) and write an AuditEvent per action.

| Route | Purpose | Payment/subscription edge |
|---|---|---|
| `GET /v1/admin/reconcile-queue` | List `needs_reconciliation` intents + UnmatchedTransaction intake, oldest first | feeds P8-P10 |
| `POST /v1/admin/payments/{id}/resolve` | Record resolution evidence; move per P8/P9/P10 | P8, P9, P10 |
| `POST /v1/admin/payments/{id}/refund` | Initiate refund per OQ9 policy | P11 |
| `GET /v1/admin/feeds/health` | Route/generation/collector status per feed (read-only; no AuditEvent) | - |
| `POST /v1/admin/feeds/{id}/route-reset` | Epoch-increment `route_generation` (explicit operator reset only) | - (RouteState) |

## 11. Data handling

Storage invariant (verbatim from PLANNING.md line 143): *no market-data payloads (prices, bars, ticks) in durable stores; request, route, usage, and billing metadata are control-plane data and may be durable.* The automated storage-policy test asserts this wording. Because served quotes are unreproducible after the fact (RAM, TTL, gone on restart), customer data disputes are permanently unresolvable: the ToS and support runbook state this before public launch.

Additional rules inherited by every endpoint: payment/order/invoice records contain no market-data payloads; log fields follow the allowlist (no prices, keys, tokens, credentials); the RAM cache empties on deploy (correct behavior, not an incident); usage counters are control-plane data (compliant).

## 12. Metric definitions

| Metric | Type | Labels | Cardinality cap | Meaning |
|---|---|---|---|---|
| `ph_api_requests_total` | counter | endpoint, code_class | <= 50 series | requests served per endpoint class |
| `ph_quotes_served_total` | counter | feed_id, symbol | <= 40 series | quotes served (REST + SSE) |
| `ph_poll_attempts_total` | counter | feed_id | <= 10 series | poll attempts |
| `ph_poll_success_total` | counter | feed_id | <= 10 series | polls classified success (fresh tick read) |
| `ph_poll_failure_total` | counter | feed_id, reason | <= 20 series | failures: `timeout` / `session_error` / `disconnected` |
| `ph_quote_age_observed_ms` | histogram | feed_id | <= 10 series | `age_ms.observation` distribution |
| `ph_sse_active_streams` | gauge | - | 1 series | current SSE sessions |
| `ph_sse_events_total` | counter | event_type | <= 8 series | SSE events emitted |
| `ph_webhook_received_total` | counter | result | <= 6 series | webhook outcomes: verified / signature_fail / mismatch / duplicate |
| `ph_payment_transitions_total` | counter | machine, from, to | <= 60 series | transition-table edges exercised |
| `ph_reconcile_queue_depth` | gauge | - | 1 series | open needs_reconciliation count |

Poll-success definition (the internal metric the landing quotes, never an SLA): a poll attempt is `success` when the snapshot read returns a tick with a source timestamp newer than the previous one, within the feed's session-calendar open window; attempts outside the open window are not counted (the session calendar is the per-broker market-open source of truth, PLANNING.md line 135).

## 13. Alert definitions

| Alert | Condition | Severity | First response |
|---|---|---|---|
| heartbeat-absence | no collector heartbeat > 90 s while session open | critical | 3 AM runbook: check collector, then terminal |
| stale-while-session-open | no fresh tick > 120 s while session calendar open | critical | 3 AM runbook; check route then broker session |
| webhook-failure | any `signature_fail` or `mismatch` webhook | warning | reconcile queue; SePay dashboard |
| webhook-ack-timeout | ack not completed inside SePay's 30 s window | critical | check core load; single-writer contention |
| cache-empty-at-market-open | RAM cache empty while session open > 60 s | critical | ingest/collector down; 3 AM runbook |
| reconcile-backlog | needs_reconciliation older than 1 h | warning | reconcile queue |
| disk-usage | VPS disk > 80% | warning | MT5 terminal dirs + log rotation |

Alert channel: Telegram/Lark bot (Phase 6 wiring); definitions fixed here so the collector and core emit the right signals from Phase 1.

## 14. Per-endpoint response examples

Examples use the §2 envelope and the §7 status/quote shapes. Figures are schema illustrations, not broker claims (PRD §9.3 note applies).

`GET /v1/feeds/{feed_id}/status` (200):

```json
{ "data": { "feed_id": "feed_exness_mt5_a", "status": { "collector": "connected", "quote": "available", "route_generation": 4, "route_active_since": "2026-01-10T02:00:00.000Z", "source_instance_id": "src_opaque_7f21", "session_calendar": "open", "stale_threshold_ms": 5000 } }, "errors": [], "meta": { "generated_at": "2026-01-15T10:30:00.320Z", "request_id": "req_1a2b3c4d" } }
```

`GET /v1/usage` (200):

```json
{ "data": { "period_start": "2026-01-01T00:00:00Z", "metering": "call_count", "counters": [ { "api_key_id": "key_a1", "label": "prod", "calls": 18234, "rate_limit": { "limit": 6000, "window": "3600s" } } ] }, "errors": [], "meta": { "generated_at": "2026-01-15T10:30:00.320Z", "request_id": "req_5e6f7a8b" } }
```

`POST /v1/billing/checkout-sessions` (200; request `{plan_id, cycle}`):

```json
{ "data": { "checkout_id": "ck_7f21", "payment_intent_id": "pi_9c2d", "status": "pending", "amount_minor": 750000, "currency": "VND", "order_code": "PH1-20260115-7F21", "expires_at": "2026-01-15T11:00:00Z", "qr": { "provider": "sepay", "render_url": "https://sandbox.sepay.vn/..." } }, "errors": [], "meta": { "generated_at": "2026-01-15T10:30:00.320Z", "request_id": "req_9c2d1e3f" } }
```

`checkout-session` status polling (`GET /v1/billing/checkout-sessions/{id}`): returns the same shape; `data.status` moves per the payment machine (pending -> paid | expired | needs_reconciliation). The webhook remains the only payment proof; the dashboard polls this endpoint 3-5 s for display only.

`POST /v1/stream-token` (200):

```json
{ "data": { "token": "st_9f2c41e7", "expires_in": 300, "single_use": true, "max_sessions": 5 }, "errors": [], "meta": { "generated_at": "2026-01-15T10:30:00.320Z", "request_id": "req_7b8c9d0e" } }
```

`GET /v1/quotes/latest?feed_id=...&symbols=XAUUSD,VNMUSD` (200, partial success: one symbol unknown):

```json
{ "data": [ { "provider_id": "exness", "feed_id": "feed_exness_mt5_a", "instrument_id": "ins_xauusd_001", "symbol": "XAUUSD", "source_symbol": "XAUUSDm", "asset_class": "commodity", "instrument_type": "unknown", "quote": { "bid": "3021.120", "ask": "3021.340", "last": null, "mid": "3021.230", "spread": "0.220" }, "timestamps": { "source_time_utc": "2026-01-15T10:30:00.125Z", "observed_at": "2026-01-15T10:30:00.290Z", "received_at": "2026-01-15T10:30:00.310Z" }, "age_ms": { "observation": 185, "source_time": 350 }, "status": { "collector": "connected", "quote": "available" }, "capture_mode": "mt5_polling", "route": { "source_instance_id": "src_opaque_7f21", "generation": 4 }, "quality_flags": [] } ], "errors": [ { "code": "symbol_not_found", "message": "Symbol unknown for this feed.", "details": { "symbol": "VNMUSD" } } ], "meta": { "generated_at": "2026-01-15T10:30:00.320Z", "request_id": "req_2c3d4e5f" } }
```

## 15. Reserved appendix: WebSocket per-message schemas

**RESERVED.** WebSocket is deferred behind a paying-customer trigger (design-spec ruling 2026-11-15, Alternative H). These schemas are carried verbatim from PRD §9.4 so a future phase inherits decided semantics; no WS endpoint ships in V1. Endpoint shape was `wss://api.example.com/v1/stream`; message types were `subscription_ack`, `quote`, `source_status`, `source_changed`, `heartbeat`, `error`; no replay on reconnect; client re-subscribes and reads the latest snapshot; bounded queue with coalesce-or-disconnect. When WS activates: the SSE contract above (token, status schema, no-replay, slow consumer) is the baseline it must reconcile with, and this appendix gets its own version bump.

## 16. Pending Phase 0 inputs

| Placeholder | Consuming section | Filled by |
|---|---|---|
| Concrete feed ID list (GTC, EXN, VNT, RBF instances) | §7, §14 | Phase 0 gate-01 |
| Per-feed `stale_threshold_ms` + poll + TTL values | §7, §12 | Phase 0 gate-04 (schema + cross-field rule fixed here) |
| Sandbox-observed webhook timing constants (ack window behavior) | §13 | Phase 0 gate-07 (30 s window fixed by SePay, not by us) |

These placeholders do not block the freeze: the rules and shapes are complete without them.

## Changelog

- 0.1.0 (2026-11-15): initial draft for owner review.
