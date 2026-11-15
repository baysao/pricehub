# pricehub — Multi-Broker Market Data API

*   **Author:** Vu Tran (operator)
*   **Status:** Approved (graduated 2026-11-15; EGM review reports at `.paul/design/reviews/pricehub/`; Gate 0 landing rendered via OpenDesign — export at `.paul/design/opendesign/pricehub-landing/` with `DESIGN.md`, `tokens.json`, `tailwind.config.js`, QA captures)
*   **Date:** 2026-11-15

--------------------------------------------------------------------------------

## Overview

pricehub is a market-data SaaS operated by the company for Vietnamese fintech developers and businesses. The company runs MetaTrader 5 terminals connected to broker feeds (candidates: GTC, Markets4you, Exness, Vantage, RoboForex), normalizes their quotes into one versioned API schema, and sells access per **feed** — the purchasable unit is one provider, one MT5 server, one account pool. Customers integrate once (REST for latest quotes, SSE for best-effort streaming — WebSocket deferred behind a paying-customer trigger) and pay with Vietnam-native rails (dynamic VietQR bank transfer via SePay; MoMo/ZaloPay added only after merchant approval).

The system is three components forced by the product: MT5 only runs on Windows (collector), the public surface needs cheap high fan-out (Go core), and the dashboard is a CRUD+i18n surface (Next.js). Market data is never stored durably — a RAM cache with a short TTL is the only holding area. V1 is Vietnam-only, best-effort (no SLA), and deliberately narrow.

Design basis: `.paul/PLANNING.md` (resolved after the 6-lens Goldfish review) and `.paul/design/concepts_brief.md`.

## The Problem

Developers who need market prices must either negotiate data access with each broker separately or run their own MT5 terminals per broker — each with its own symbols, metadata quirks, session rules, and failure modes. Operating that fleet for one product is uneconomical; per-broker integration is days-to-weeks of work with brittle homegrown failover and no clear data-freshness signals. On top of that, VN developers without international cards cannot easily subscribe to foreign market-data APIs, and global billing stacks do not handle VietQR/MoMo/ZaloPay.

pricehub's answer: the operator runs the terminals once and sells normalized, provenance-tagged quotes per feed through one API, with server-verified Vietnam-native billing and entitlement. "Unified" means schema normalization + failover *within* one feed's account pool — never cross-broker price mixing, no composite feed in V1.

## Goals

*   **G1 — Working data plane:** a verified feed serves XAUUSD/BTCUSD latest quotes via REST and a best-effort SSE stream, with per-quote provenance (provider, feed, route generation, three timestamps, data age, collector/quote status).
*   **G2 — In-feed resilience:** failover between primary and standby accounts inside a feed emits `source_changed` and bumps `route_generation`; Bid/Ask is never mixed across routes or brokers.
*   **G3 — Fast activation:** signup (Google OIDC) → first successful authenticated API call in under 10 minutes for 60% of month-1 signups — **stands (OQ7 resolved 2026-11-15: 7-day live-data trial exists; multi-account trial noise documented in the metric definition, no anti-abuse machinery before a real abuser)**.
*   **G4 — Trustworthy VN billing:** dynamic VietQR checkout where entitlement is granted only after backend-confirmed, idempotent payment; wrong-amount/late payments land in `needs_reconciliation` and are resolvable by an elevated admin with a full audit trail.
*   **G5 — Honest product surface:** every disclosure in the must-SAY checklist (feed-as-product, account-vs-broker outage layers, poll-snapshot semantics, no history, manual renewal, stale definition, deploy gaps, VN-only scope) is visible on its assigned customer surface.
*   **G6 — Demand evidence before spend:** Gate 0 (Phase 0a) produces a written demand artifact (≥ 5 presales or ≥ 10 named commitments) before Phase 0 verification money is spent. **The instrument is per-feed-shaped (adopted from review):** the presale/landing asks "which feed do you need first?" — the pick is the demand attribution that lets Gate 0 settle Alternative A (buy vs operate).

## Non-Goals

*   No order placement, trading, or any broker write operations.
*   No cross-broker composite feed, best bid/offer, or price mixing.
*   No tick history, candles, replay, or tick-completeness guarantees (payloads never stored durably; polling may skip intermediate ticks).
*   No customer SLA or end-to-end latency guarantees — internal targets exist but are never advertised.
*   No WebSocket endpoint in V1 — SSE (or polling) covers streaming; WS is deferred behind a paying-customer trigger (Alternative H ruling, 2026-11-15).
*   No auto-renewing subscriptions via QR/wallet in V1 (per-invoice payments; manual renewal with in-app countdown).
*   No international customers or card payments in V1 (Phase 3).
*   No customer-operated MT5 connections in V1 (Phase 3).
*   No MFA / enterprise SSO in V1.
*   Out of scope per operator ruling (revisited after Gate 0): Product-B billing-rail pivot; minimum-slice re-scope (dropping WS/dashboard/RBAC/i18n).

## Open Questions

Carried from the resolved plan (PLANNING.md → Open Questions); retained so drafting/review sessions don't re-ask them.

1.  Exact provider list, legal entities, MT5 servers, and feed IDs — Phase 0.
2.  Standby warm vs cold; concurrent broker session policy; monthly cost delta + verification labor per option — Phase 0.
3.  MoMo/ZaloPay merchant account, API, webhook production status — Phase 0/2.
4.  Distribution-rights scope per feed (display, regions, redistribution) — Phase 0 formality per operator ruling.
5.  MT5 terminal disk-write findings; final storage-claim wording — Phase 0.
6.  International customers in V1: confirm VN-only default — before Phase 2.
7.  **RESOLVED 2026-11-15** — single flat plan ~US$30/mo (integer VND ≈750,000, pinned exactly before Phase 1 checkout build), all live feeds included (workspace-level all-feeds grant checked at request time), 7-day trial entitlement at signup (no card), metering = call counter for the usage view + one per-plan rate limit (mechanism in contract annex; values are plan config). See PLANNING.md → Design Decision #15.
8.  **RESOLVED 2026-11-15** — trial expiry = zero-grace full dark; paying-customer renewal = 72-hour "renewal due" serve window post-`current_period_end` (the `past_due` edge lives). See PLANNING.md → Design Decision #15.
9.  Refund / short-pay / overpay / late-payment policy — before Phase 2.
10. Invoice/e-invoice compliance + Invoice entity numbering scheme — before Phase 2.
11. Dashboard default locale (vi assumed) — before Phase 1 UI build.
12. Per-feed cache/stale/polling threshold values (schema validation rules already fixed) — Phase 1 config work.
13. Transactional email provider — before Phase 1.
14. `feed_id`↔provider binding: permanent SKU with disclosed swap, or bound forever — before Phase 2.
15. Fallback receiving account / business account (billing SPOF mitigation) — before Phase 2.
16. VN-only enforcement point (pre-signup copy vs checkout vs geo-block) — before Phase 1 UI build.
17. **RESOLVED 2026-11-15** — the 7-day trial IS the pre-payment evaluation surface (live queries, all feeds); post-trial = dark data plane only; operator option: playground against a collector-sim demo feed for expired accounts.
18. Admin view scope: operator staff vs elevated customers — before Phase 1 dashboard build.

## Critical User Journeys (CUJs)

### CUJ 1: Developer signup → first quote

*   **Given**: A new visitor with a Google account and `email_verified=true`; trial/entitlement rules per OQ7/17.
*   **When**: They click "Continue with Google", consent to ToS/privacy, and the system auto-creates user + default workspace (Owner) + first project; they create an API key (secret shown once) and call `GET /v1/quotes/latest?feed_id=...&symbols=XAUUSD` per the quickstart.
*   **Then**: 200 with the full quote envelope (bid/ask as decimal strings, three timestamps, ages, collector/quote status, route); onboarding events logged server-side for the activation metric; no quote payloads in logs.

### CUJ 2: Purchase a plan via dynamic VietQR

*   **Given**: A workspace Owner or Billing Admin; plan catalog visible with per-channel availability (unapproved channels hidden).
*   **When**: They select plan + cycle → backend creates a PaymentIntent (environment-pinned `order_code`, integer minor units, currency locked, 15–30 min expiry) → checkout shows QR + amount + reference + countdown, polling status every 3–5 s → customer pays in a bank app → SePay webhook fires → backend verifies Basic Auth + signature, matches amount + order_code, applies the single-writer transition rule, and activates the subscription idempotently.
*   **Then**: subscription `active`, entitlement rows created for the plan's `{feed, capability, region}` pairs, receipt email sent, audit trail complete; a duplicate webhook causes exactly one activation.

### CUJ 3: Stream quotes over SSE

*   **Given**: An entitled account with a valid API key.
*   **When**: They `POST /v1/stream-token` (short-lived, capped per OQ7) → open the SSE endpoint with the token (never the API token in query, never the API key anywhere) → subscribe to feed symbols per the contract-annex event format.
*   **Then**: a first event carrying the protocol version, then `quote` snapshots at poll cadence; on in-feed failover a `source_changed` event arrives before quotes from the new route; on reconnect there is no replay — the client re-subscribes and reads the latest snapshot; a slow consumer is coalesced **or** dropped (one behavior, fixed in the contract annex).

### CUJ 4: Payment exception → reconciliation

*   **Given**: A payment that is late (after QR expiry), wrong-amount, or unmatched to any order.
*   **When**: The webhook or the 5–15-minute cron detects the mismatch (cron also covers expired-but-unreconciled orders within the provider query window).
*   **Then**: the order lands in `needs_reconciliation` (or the transaction lands in UnmatchedTransaction if no order matches), the customer's billing view shows the state with copy and a resolution path, and an elevated admin resolves it via the queue with an AuditEvent — entitlement changes only through the documented transition edges.

### CUJ 5: Operator experiences a feed failover

*   **Given**: A live feed with primary + verified standby accounts; alert channel (Telegram/Lark) wired.
*   **When**: The primary terminal fails (session kicked, crash) — or the "price unchanged N minutes while session open" alert fires.
*   **Then**: the collector switches to the standby within the same pool, core emits `source_changed` + bumps `route_generation` before serving new-route quotes, dashboard status reflects the new route, and the operator follows the 3 AM runbook; if no valid standby exists, the feed degrades to `degraded`/`unavailable` with alerting — never a silent switch to another broker.

### CUJ 6: Subscription expiry without renewal

*   **Given**: An active subscription nearing `current_period_end`; renewal is manual (QR rails are per-invoice).
*   **When**: The in-app countdown warns before expiry (email secondary); the customer does not pay; grace period (OQ8) elapses.
*   **Then**: entitlement stops per the expiry decision (OQ8: stop live feed or downgrade), the API returns the contract-defined expired-entitlement error (401/403 + body fixed in the contract annex), and the subscription view offers the renewal checkout — the customer's integration fails with an actionable error, not silently wrong data.

--------------------------------------------------------------------------------

## Technical Plan (Architecture)

### System shape

Three separately deployed pieces, one contract each. The collector is forced onto Windows (MT5 only runs there); the core carries all public surface; the dashboard is the only browser piece. Every crossing between pieces is authenticated and versioned.

```text
VN Windows VPS (per feed)                VN Linux VPS (core)
┌──────────────────────────────┐        ┌─────────────────────────────────────┐
│ MT5 primary terminal ─┐      │        │  Ingest gateway (mTLS/shared secret,│
│ MT5 standby terminal ─┴─► mt5api   │        │   versioned msgs, N-1 window)       │
│    collector (Python,           │ TLS │    │        │ volatile queue (RAM)       │
│    supervised auto-restart) ────┼──────┼───►│        ▼                            │
│  - poll snapshot per feed cfg   │ out- │    │  Quote cache (RAM, TTL 30s default, │
│  - heartbeat + route events     │ bound│    │   per-feed stale thresholds)        │
│  - isolated terminal data dirs  │ only │    │   ┌──────────────┬───────────────┐  │
└──────────────────────────────┘        │   │ ▼                             ▼  │
                                        │ REST API /v1        SSE endpoint   │
┌──────────────────────────────┐        │   └───────┬───────────────────┬────┘  │
│ SePay ── webhook ────────────┼────────┼──► Billing module ──► Postgres       │
│ (Basic Auth + signature,     │        │   │ (transition tables,              │
│  ack-async 30s, single-      │        │   │  single-writer rule)             │
│  writer with cron)           │        │   └─ Control plane: OIDC sessions,   │
│ Cron reconcile (5–15 min,    │        │      workspaces/roles, API keys      │
│  incl. expired-unreconciled) │        │      (hashed, shown once),           │
└──────────────────────────────┘        │      Entitlement{feed,capability,    │
                                        │      region}, AuditEvent, Invoice,   │
Public dashboard (Next.js, vi/en) ──────┼──► UsageCounter                     │
Telegram/Lark alert bot ◄───────────────┼── alert rules (heartbeat-absence,   │
Externally hosted status page           │   stale-while-open, webhook-fail)    │
                                        └─────────────────────────────────────┘
```

### Components

1.  **Collector (Python, Windows VPS, one or two terminals per consolidated 4 GB VPS).** Wraps `mt5api` behind a swappable adapter interface (Phase 0 evaluates the dependency; PRD DATA-03). Polls snapshots at each feed's configured interval, stamps `observed_at`, sends heartbeats, reports route events (account switch, connect loss) with closed reason codes. Runs as a supervised auto-restarting service; dial-out only; broker credentials never leave the VPS; terminal data directories isolated and excluded from backups.
2.  **Core API (Go, Linux VPS, Docker Compose).** Modules: ingest gateway (versioned protocol, N-1 window), quote cache + catalog, entitlement middleware (`{feed, capability, region}` check per request), billing (plans/plan_versions, PaymentIntent lifecycle per the closed transition tables, SePay webhook with ack-then-async inside 30 s + single-writer rule vs the reconcile cron), reconciliation (cron + admin queue, every action AuditEvent-logged), SSE stream endpoint, metrics/health (log-field allowlist, poll-batch correlation IDs, canary), admin API. PostgreSQL holds control-plane data only; the storage-policy test asserts the precise invariant wording (no market-data payloads in any durable store).
3.  **Dashboard (Next.js + Tailwind + shadcn/ui, vi/en, VN region).** Eight views per PLANNING.md → UI/UX Needs, with role-conditional nav (admin scope per OQ18) and the disclosure checklist mapped to surfaces. Checkout view implements the qr.md blueprint (QR + amount + order code + countdown + 3–5 s status polling; backend webhook remains the only payment proof).

### Dashboard visual direction (rendered-surface evidence)

Dealt with the design-taste script per the rendered-surface rule; this build reprints the exact direction instead of composing anew:

*   **Chosen:** `one-motif`, **seed `1031134619`**, sector `finance`, dealt 2026-11-15 — full sheet at `.taste-skill/direction.json` (reprint: `node draw.mjs --show`, or re-deal with `--direction one-motif --seed 1031134619`). One shape taken from the subject (the feed route: a stripe/band reading as a price line) runs the whole system — masks, buttons, bullets, section bands. Type: Hanken Grotesk (500 display / 400 body). Palette: bottle green ground `#133621` / surface `#1a4429`, gold ink/accent `#f4d96c`, muted `#b3a55e`; solid gold buttons with green text; one corner radius + one button shape page-wide; house rule lifts small text to ≥ 13px. Motion signature: slow crossfade.
*   **Rejected — `sentence-as-layout`**: poster-sentence hero is strong for a landing shell but has no mechanism inside dense grid/table views; 7 of 8 dashboard views are data surfaces.
*   **Rejected — `type-only-statement`**: cheap to execute and developer-friendly, but leaves the 8-view system without a shared geometry — the views would fall back to generic rounded-rectangle styling, which is exactly the generated look the one-motif direction replaces.
*   **Application:** the public landing/auth shell adopts the dealt hero + section blueprints (striped-card hero, features/stats/faq/cta per the sheet). The logged-in dashboard views are built as **app-screen fragments** per the direction sheet's imagery rules — real interface at real size (real labels, numbers that add up), marked `data-ui`, styled once via the app-screen dealing command — never fake grey-bar dashboards, never device frames. Token source for the build: `<project>/design-tokens.json` (generated from this direction at build time).
*   **Honesty note:** the dealt palette and type are a design decision the owner approved by choosing the direction; any brand-constraint conflict during build is settled per the sheet's precedence (house rules → direction → type/palette → hero → sections) and recorded, not silently redrawn.

### API surface changes vs PRD §9 (normative in the contract annex)

*   Cancel route normalized into the versioned namespace: `POST /v1/billing/payments/{id}/cancel`.
*   Error envelope + machine-readable code vocabulary + HTTP mapping + partial-success rules for multi-symbol requests (undefined in PRD §9.3 beyond `"errors": []`).
*   Pagination convention + page-size caps + max-symbols guard on every list endpoint.
*   Rate-limit response contract: 429 body, `Retry-After`, `X-RateLimit-*`, per-plan dimensions.
*   SSE stream contract (Phase 1): event format, subscribe semantics, keep-alive, reconnect + no-replay rule, one slow-consumer behavior, protocol version in the first event. **WebSocket per-message schemas are deferred** behind a paying-customer trigger (operator ruling 2026-11-15; PRD §9.4 scope moves with it — WS schemas stay in the annex as a reserved appendix).
*   Stream-token: TTL, single-use vs multi-use, per-workspace concurrent-session caps (applies to the SSE stream; WS later).
*   Status unified to one schema across quote payload, `GET /v1/feeds/{id}/status`, and SSE `source_status`/`source_changed` events.
*   Response examples for status, usage, checkout-session, stream-token; named admin reconcile routes.
*   Age-field naming aligned to §9.3's `age_ms: {observation, source_time}`; PRD DATA-05 wording follows.

### Payment data flow (happy path)

1.  Owner selects plan + cycle → core creates PaymentIntent (`created` → `pending` when the provider reference is stored; environment-pinned `order_code`; amount+currency locked).
2.  Dashboard shows dynamic VietQR (amount + reference + countdown), polls status 3–5 s.
3.  Customer pays; SePay detects the balance change → webhook (Basic Auth `merchant_id:secret_key`) → core verifies, matches amount + order_code, persists a PaymentEvent with `provider_transaction_id` (unique), acks `success:true` within 30 s, processes async under the single-writer rule → `paid` → subscription/entitlement transitions per the closed tables → receipt email + AuditEvent.
4.  Duplicate/out-of-order/mismatched webhooks are idempotent no-ops or land in `needs_reconciliation` / `UnmatchedTransaction`; the cron sweeps pendings **and expired-unreconciled** orders every 5–15 min.

--------------------------------------------------------------------------------

## Alternatives Considered

Sources: `.paul/design/concepts_brief.md` → Alternatives Weighed (brainstorm + 6-lens review), plus the visual-direction deal recorded in the Technical Plan. Items A–C remain live alternatives — their rejection is provisional until the Gate 0 demand artifact settles them.

### Alternative A: Buy the data instead of operating terminals (aggregators / hosted MT5 gateways)

*   **Pros**: BTCUSD is free at tick level from public crypto exchange streams; XAUUSD display-grade quotes are available from aggregator APIs for tens of USD/month; hosted MT5 gateways (MetaApi-class) resell broker-terminal operation with pay-as-you-go pricing — no Windows VPS fleet, no `mt5api` risk, converting the fixed collector cost into variable cost.
*   **Cons**: no broker-level provenance or per-feed identity; no control over polling behavior or symbol metadata; dependency on a third party's uptime and pricing; the operator's stated differentiator (holding broker accounts + redistribution rights) is not used.
*   **Reason for Rejection (provisional)**: never weighed in depth during ideation; the Goldfish zoom-out lens flagged it as the plan's strongest challenge. The operator chose to proceed with the fleet build. **Ruling re-opens at Gate 0**: if the demand artifact shows customers who don't need broker-specific pricing, this alternative wins on cost structure.

### Alternative B: Pivot the wedge to Product B — VN billing rail on any data source

*   **Pros**: addresses a real gap (VN developers without international cards cannot easily pay foreign APIs); near-zero infrastructure cost (SePay + dynamic VietQR is already researched); separable from broker terminals entirely; testable in ~two weeks with a landing page and a stub API.
*   **Cons**: abandons the broker-data premise the operator considers the differentiator; thinner moat if VN rails become commoditized; still needs a data source for Product B (possibly Alternative A).
*   **Reason for Rejection (provisional)**: operator ruling during brainstorm resolution — the approved plan stands; recorded as a declined pivot whose case is re-argued with Gate 0 evidence.

### Alternative C: Minimum-slice re-scope (one feed, REST + polling only, no dashboard, API-key-only auth, one role)

*   **Cons**: discards the PRD's P0 scope and the dashboard the operator expects to sell through; onboarding-by-chat doesn't match the self-serve SaaS intent; rework later if the full product is validated anyway.
*   **Pros**: matches a zero-customer reality; ships in a fraction of the time; every deferred component (WS, dashboard, RBAC, i18n, nine-state billing machine) was flagged as speculative-scale engineering for an audience that doesn't exist yet.
*   **Reason for Rejection (provisional)**: operator ruling — same as Alternative B; Gate 0 outcome informs whether Phase 1 re-scopes.

### Alternative D: Payment aggregator or direct per-channel integration instead of SePay + dynamic VietQR

*   **Pros**: aggregators offer one contract for VietQR/MoMo/ZaloPay/cards with normalized webhooks; direct integration avoids a middleman's ceiling.
*   **Cons**: aggregator/VietQR-API fees (annual and/or per-transaction, e.g. ~0.8% or 1,600 VND/txn on VietQR API tiers) at MVP scale; direct MoMo/ZaloPay integration multiplies merchant-approval and webhook-verification work before revenue exists.
*   **Reason for Rejection**: SePay webhook + dynamic VietQR gives server-verified confirmation with near-zero platform cost, a sandbox, and free registration — the cheapest path that satisfies the "backend-confirmed payment only" invariant. Aggregator fees are revisited at scale; MoMo/ZaloPay arrive per-channel after merchant approval regardless.

### Alternative E: Static QR payment

*   **Pros**: zero integration; works with any bank account today.
*   **Cons**: cannot carry amount or per-order reference; automated entitlement would rely on manual matching; the plan's own security rules forbid entitlement without server-confirmed, order-linked payment.
*   **Reason for Rejection**: incompatible with G4 (trustworthy automated billing). Dynamic per-order QR is the floor for the chosen invariant.

### Alternative F: Global cloud (SG region) for the core

*   **Pros**: managed Postgres, better observability tooling, easier later scaling.
*   **Cons**: collector→core leaves the country (~30–70 ms, tolerable but pointless at MVP); data-residency story gets harder to state; higher cost at zero scale.
*   **Reason for Rejection**: operator decision — VN-region VPS first, global later; Docker keeps the core portable so this alternative stays open without rework.

### Alternative G: Node/TypeScript or Python for the core API

*   **Pros**: one language across core + dashboard (Node), or one language across collector + core (Python); faster early iteration for some teams.
*   **Cons**: the team's stated skills are Go + TypeScript; Go's concurrency profile fits the WS→SSE stream fan-out; Python core would couple the data plane to the collector's runtime constraints.
*   **Reason for Rejection**: team-skill fit and workload fit; the stack split (Python collector / Go core / TS dashboard) gives each piece its best-fit runtime.

### Alternative H: WebSocket in V1 (rejected — REST + SSE chosen)

*   **Pros (of WS)**: matches PRD §9.4's drafted client expectation; bidirectional subscribe/unsubscribe; richer close-code semantics.
*   **Cons (of WS)**: the largest speculative surface in the plan — token minting, heartbeat/close-code machinery, fan-out capacity — for an audience with zero named users; the PRD's own dashboard doesn't consume it.
*   **Reason for Rejection**: operator ruling 2026-11-15 during design finalization — V1 ships REST + SSE/polling; WS is deferred behind a paying-customer trigger (first customer whose use case demonstrably needs push, or a poll-rate bottleneck). The contract annex keeps WS message schemas as a reserved appendix so the later phase inherits decided semantics. This amends PRD §9.4 scope and PLANNING.md's WS references.

### Alternative I: AEGIS security-audit skill in the build loadout

*   **Pros**: payments + multi-tenant isolation is prime audit territory; catches OWASP-class issues post-build.
*   **Cons**: operator explicitly declined it in ideation; adds a build-phase gate.
*   **Reason for Rejection**: operator decision — revisit before Phase 2 public launch if a security audit is wanted; recorded in PLANNING.md → Skill Loadout.

*(Visual directions `sentence-as-layout` and `type-only-statement` were also rejected — evidence recorded in Technical Plan → Dashboard visual direction.)*

--------------------------------------------------------------------------------

## Non-Functional Requirements

Critical-risk NFRs only (per the template's rule); the full policy detail lives in PLANNING.md → Security Considerations / Operations.

*   **Security & Privacy:**
    *   Money paths are the critical surface: webhook signature + Basic Auth verification, `provider_transaction_id` unique enforcement, single-writer transitions, environment-pinned `order_code`, integer minor units. Entitlement is granted only on backend-confirmed `paid`.
    *   Identity: Google `sub` anchor; OIDC claims verified (`iss`/`aud`/`exp`/`nonce`, `email_verified`); sessions are `Secure`/`HttpOnly`/`SameSite` cookies with CSRF protection and revocation.
    *   Tenant isolation asserted by test (cross-workspace 404/403); API keys hash-stored, shown once; secrets in env/secrets manager, never in frontend or logs; log-field allowlist (no prices/keys/tokens/credentials).
    *   Storage policy as a test: no market-data payloads in any durable store; request/route/usage/billing metadata may persist (precise invariant wording in Data Model Notes of PLANNING.md).
*   **Performance & Capacity:**
    *   Single-VPS ceilings documented, not promised: Go stream fan-out handles thousands of idle connections; real ceiling is egress (~0.6–1.8 KB/s per stream → 500 concurrent streams ≈ 0.8–2.3 TB/month) — the chosen VPS plan's bandwidth allowance is a Phase 1 purchase criterion; ~1,000+ concurrent streams is the known scale limit.
    *   Quote path budget: poll → cache → serve adds tens of ms; `age_ms.observation` is the customer-visible freshness truth. Deploy empties the RAM cache (by design); market-hours deploy cadence guidance in Operations.
    *   Reconcile cron every 5–15 min is well within provider limits; collector polling is bounded by feed-config validation (stale ≥ polling, TTL ≥ stale).
*   **Rollout & Rollback:**
    *   Contract annex first: no endpoint ships without it; /v1 is the only customer namespace; the SSE first event carries a protocol version; ingest messages carry a protocol version with an N-1 window so collector/core never need lockstep deploys.
    *   Environments: local compose → staging (separate compose project on the same VPS) → production; sandbox `order_code` prefixes pinned per environment; one-way sandbox→production cutover checklist.
    *   Rollback = previous image tag via compose; cache-empty restart is correct behavior, not an incident; alert rules (heartbeat-absence, stale-while-open, webhook-failure) fire through the Telegram/Lark bot; restore drill for Postgres is a Phase 1 acceptance item.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Greenfield monorepo. Everything below is Phase 1 scope unless a phase is named; Phase 0a/0 produce no production code (Gate 0 landing page excepted). Paths are repo-root relative. Rationale per file; no code by design.

### Target Files to Create/Modify

#### Shared / repo root

1.  `CONTRACT.md` (Create) — **first deliverable.** The contract annex: error envelope + code vocabulary + HTTP mapping + partial-success rules; pagination + page-size caps + max-symbols guard; rate-limit contract (429 body, `Retry-After`, `X-RateLimit-*`, per-plan); SSE stream contract (event format, subscribe semantics, keep-alive, reconnect + no-replay, one slow-consumer behavior, protocol version in the first event) with WS schemas kept as a reserved appendix; stream-token TTL/single-use/session caps; unified status schema (quote payload, status endpoint, SSE events); per-endpoint response examples; closed payment/subscription transition tables; metric definitions (name, type, labels, cardinality cap); alert definitions; admin routes; `age_ms: {observation, source_time}` naming. Every endpoint implements it; reviewed before endpoint code.
2.  `.gitignore` (Create) — node_modules, dist/build, .env*, collector/venv, MT5 terminal data dirs; `.paul/` and `.taste-skill/` stay tracked (design evidence).
3.  `docker-compose.yml` (Create) — dev: core-api, postgres:16, dashboard dev, collector-sim (mock feed), optional webhook tunnel.
4.  `ops/compose/docker-compose.prod.yml` (Create) — prod: core-api, postgres (volume + backup mounts), dashboard (SSR/static), caddy TLS, alert-bot sidecar.
5.  `.github/workflows/ci.yml` (Create) — matrix build + test + lint for all three components; runs storage-policy test + billing idempotency suite on every PR; coverage gate ≥ 80% on billing/auth/entitlement packages.

#### Gate 0

6.  `gate0/index.html` (Create) — priced landing page + waitlist/presale form (static, deployable anywhere); the demand-artifact instrument. Pair with a waitlist/presale tracker (spreadsheet suffices).

#### Go core (`go-core/`)

7.  `go-core/go.mod` (Create) — module `pricehub/core`; deps: SSE/streaming support (net/http native), OIDC lib, pgx, migration tool.
8.  `go-core/cmd/core/main.go` (Create) — entrypoint/wiring, graceful shutdown, readiness rules (cache-empty restart is ready-but-unavailable-per-feed, per Operations).
9.  `go-core/cmd/reconcile/main.go` (Create) — reconcile cron binary: pendings + expired-unreconciled sweep, 5–15 min cadence, single-writer with webhook path.
10. `go-core/internal/config/config.go` (Create) — env config + versioned feed-config schema with cross-field validation (stale ≥ polling, TTL ≥ stale) consumed as a reviewable artifact.
11. `go-core/internal/ingest/server.go` (Create) — versioned ingest endpoint (gRPC vs WSS per Research Needed) with mTLS/shared secret, correlation-ID propagation, N-1 window.
12. `go-core/internal/quotes/cache.go` (Create) — RAM cache: TTL, per-feed stale thresholds, snapshot store, empty-on-restart semantics.
13. `go-core/internal/catalog/api.go` (Create) — `GET /v1/providers|feeds|instruments`, entitlement-filtered, metadata verified-vs-unknown attribute exposed.
14. `go-core/internal/quotes/api.go` (Create) — `GET /v1/quotes/latest` (multi-symbol, max-symbols guard, partial-success errors).
15. `go-core/internal/health/ready.go` (Create) — readiness rules per component: core is ready-but-per-feed-unavailable after a cache-empty restart; collector liveness = heartbeat only.
16. `go-core/internal/status/api.go` (Create) — `GET /v1/feeds/{id}/status` on the unified status schema.
17. `go-core/internal/streamtoken/service.go` (Create) — token mint/validate; TTL, single-use, per-workspace session caps per contract annex.
18. `go-core/internal/sse/stream.go` (Create) — SSE stream endpoint: event format + subscribe semantics, keep-alive, reconnect (no replay), bounded per-client buffer with one slow-consumer behavior, `source_changed` before new-route quotes.
19. `go-core/internal/auth/oidc.go` (Create) — Google OIDC (PKCE, minimal scopes, claim verification, `email_verified`), session cookies (Secure/HttpOnly/SameSite), CSRF, re-auth hook.
20. `roles` note — authz module: `go-core/internal/authz/roles.go` (Create) — five roles; billing vs API-key permission separation; server-side checks on every billing/admin action.
21. `go-core/internal/apikeys/service.go` (Create) — create (secret shown once), hash storage, revoke, label/last_used_at/scopes.
22. `go-core/internal/tenancy/models.go` + `go-core/migrations/` (Create) — User/Workspace/Membership/Project models + SQL migrations for all entities (Plan/PlanVersion/Subscription/Entitlement{feed,capability,region}/PaymentIntent/PaymentEvent+UnmatchedTransaction/AuditEvent/Invoice/UsageCounter/Provider/Feed/InstrumentMapping/RouteState/RouteChangeEvent).
23. `go-core/internal/billing/plans.go` (Create) — plan catalog + immutable plan_versions.
24. `go-core/internal/billing/intent.go` (Create) — PaymentIntent lifecycle implementing the closed transition tables (from-state, event, guard, to-state, side-effects, actor).
25. `go-core/internal/billing/sepay.go` (Create) — QR generation, webhook handler (Basic Auth + signature verify, amount match in minor units, `provider_transaction_id` uniqueness on PaymentEvent, ack-then-async within 30 s, single-writer, env-pinned order_code).
26. `go-core/internal/billing/reconcile.go` (Create) — reconciliation: 5–15 min sweep of pendings **and expired-unreconciled** orders within provider query window; `needs_reconciliation` intake incl. UnmatchedTransaction; admin-resolution edges.
27. `go-core/internal/billing/invoice.go` (Create) — Invoice skeleton + sequential numbering (e-invoice fields nullable until Phase 2).
28. `go-core/internal/audit/service.go` (Create) — AuditEvent write path (mandatory on manual reconcile, key create/revoke, role change, entitlement grant/revoke).
29. `go-core/internal/usage/counter.go` (Create) — UsageCounter per key per period; quota check hooked into entitlement middleware; metering unit per OQ7 decision.
30. `go-core/internal/admin/api.go` (Create) — admin reconcile queue + feed health routes (elevated role, AuditEvent on every action).
31. `go-core/internal/metrics/metrics.go` (Create) — metric table implementation (types/labels/cardinality caps), `/metrics` on the internal plane.
32. `go-core/internal/alerts/bot.go` (Create) — Telegram/Lark dispatch: heartbeat-absence, stale-while-session-open, webhook-failure, disk/log guards.
33. `go-core/internal/storage/policy_test.go` (Create) — storage-policy test: asserts no market-data payloads in any durable store (DB, log sinks, backup paths) — the automated gate behind the invariant.
34. `go-core/internal/tenancy/models_test.go` + `go-core/internal/billing/sepay_test.go` + `reconcile_test.go` (Create) — tenant-isolation asserts (cross-workspace 404/403) + billing idempotency suite: duplicate/replay/out-of-order/wrong-amount/expired-but-paid/webhook-vs-cron race; reserved states marked unexercised in the report.

#### Collector (`collector/`)

35. `collector/pyproject.toml` (Create) — Python package; `mt5api` as evaluated dependency.
36. `collector/collector/adapter.py` (Create) — mt5api behind a swappable adapter interface (Phase 0 dependency gate).
37. `collector/collector/transport.py` (Create) — outbound client to core: TLS, versioned messages, retry/backoff, poll-batch correlation IDs.
38. `collector/collector/poller.py` (Create) — per-feed polling loop: snapshot + `observed_at` stamping, heartbeat, route-event emission with reason codes.
39. `collector/collector/config.py` (Create) — consumes the versioned feed-config schema (validated artifact).
40. `collector/collector/main.py` (Create) — supervised entrypoint (auto-restart service), graceful reconnect/backoff.
41. `collector/tests/test_poller.py` etc. (Create) — unit tests incl. mock-feed simulation.

#### Dashboard (`dashboard/`)

42. `dashboard/package.json` + `next.config.mjs` + `tailwind.config.ts` (Create) — Next.js app shell; **reprints direction `one-motif` seed `1031134619`** (Hanken Grotesk, bottle green `#133621` / gold `#f4d96c`, one radius + one button shape; token source: `.paul/design/opendesign/pricehub-landing/tokens.json` — W3C DTCG, mirrors to `tailwind.config.js`; landing reference: `index.html` + `landing-desktop-full.png` in the same folder).
43. `dashboard/src/app/layout.tsx` + `dashboard/src/i18n/` (Create) — vi/en dictionaries from day one (default vi per OQ11 assumption).
44. `dashboard/src/app/(auth)/login/page.tsx` (Create) — Google login + ToS/privacy consent gate; VN-only copy point per OQ16 decision.
45. `dashboard/src/app/(app)/page.tsx` (Create) — Overview: subscription/entitlement status + quickstart + playground sub-view (live poll via short-lived in-browser token).
46. `dashboard/src/app/(app)/feeds/page.tsx` (Create) — catalog: feed-as-product framing, symbols per feed, live status, route generation (glossary), metadata verified-vs-unknown attribute.
47. `dashboard/src/app/(app)/projects/page.tsx` (Create) — keys: create/revoke (labeled), secret shown once.
48. `dashboard/src/app/(app)/usage/page.tsx` (Create) — calls per key, quota state per metering unit (OQ7).
49. `dashboard/src/app/(app)/billing/page.tsx` (Create) — plans, checkout (QR + amount + order code + countdown + 3–5 s status polling), invoices, subscription + renewal countdown + manual-renewal checkout.
50. `dashboard/src/app/(app)/settings/page.tsx` (Create) — members/roles, locale toggle, account deletion / disconnect Google.
51. `dashboard/src/app/(app)/admin/page.tsx` (Create) — reconcile queue + feed health (role-conditional nav, staff-vs-tenant per OQ18).
52. `dashboard/src/lib/api.ts` (Create) — typed client per CONTRACT.md (error envelope, rate-limit headers, pagination).
53. `dashboard/src/lib/format.ts` (Create) — decimal-string price formatting, age display, vi/en number/date formatting; no float math on prices.

#### Ops

54. `ops/caddy/Caddyfile` (Create) — TLS termination; internal/admin planes not exposed publicly.
55. `ops/backup/backup.sh` + `restore.sh` (Create) — nightly Postgres dump to off-host object storage, 30+ day retention; restore drill script (Phase 1 acceptance).
56. `ops/runbooks/3am-runbook.md` (Create) — silent-feed scenario: heartbeat timeout → status transition, stale-while-open alert, first dashboard/metric to check, watchdog behavior.
57. `ops/runbooks/reconcile-runbook.md` (Create) — `needs_reconciliation` handling incl. manual refund transfer procedure.
58. `ops/sepay-cutover.md` (Create) — one-way sandbox→production cutover checklist (env-pinned order codes, transaction-ID environment check).
59. `ops/status/README.md` (Create) — externally hosted status-page setup + incident-notification content (never on the failing VPS).

#### Post-Phase-1

60. `README.md` (Modify) — after Phase 1 code lands, re-run `/egm-bootstrap`/`/egm-resolve` so code-grounded contracts replace the planning-stage ones; `/seed graduate` later re-synthesizes it as the graduation brief.

### Verification Plan

*   **Build:** `go build ./...` (core), `npm run build` (dashboard), Python package build (collector).
*   **Unit/Integration:** `go test ./...` with coverage profile — **≥ 80% on billing + auth + entitlement packages**; `pytest` (collector); the billing idempotency suite (duplicate/replay/out-of-order/wrong-amount/expired-but-paid/webhook-vs-cron race) and the storage-policy test run on every PR via CI.
*   **Static analysis:** `golangci-lint`, `eslint` + `tsc --noEmit`, `ruff check`.
*   **E2E (sandbox):** scripted flow against staging — signup → key → first quote; checkout → sandbox payment → webhook → entitlement; late/duplicate/wrong-amount payment cases; failover drill (kill primary → `source_changed` + no Bid/Ask mixing); stream reconnect (no replay) verified against the SSE endpoint.
*   **Manual drills:** Postgres restore drill; 3 AM runbook tabletop; SePay cutover checklist execution.
*   **Metrics verification:** the poll-success definition (attempt/success/failure taxonomy + session calendar) implemented per contract annex before collector alerting is trusted.

--------------------------------------------------------------------------------

*Drafted with EGM*
