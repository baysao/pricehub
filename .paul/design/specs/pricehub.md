# pricehub: Multi-Broker Market Data API

*   **Author:** Vu Tran (operator)
*   **Status:** Approved by the operator 2026-11-15.
*   **Revision:** 2026-11-17, dashboard screens and the D5 review fixes; operator approval pending (Revision history).
*   **Known deviations:** Alternatives A-C are deferred, not rejected, until Gate 0 (OQ19); visual-standard deviations are recorded in D-018.
*   **Gate 0:** instrument built, not deployed (DEBT-001: presale QR image and bank fields pending); no demand artifact yet.
*   **Pending gates:** DEBT-012 (rendered evidence).
*   **Open review items:** DEBT-019 (12 Majors accepted at the D5 review cap, `.paul/design/reviews/pricehub/critic_report.md`), DEBT-014 (mockups), DEBT-017 (CONTRACT amendments), DEBT-018 (disclosure copy), DEBT-020 (OQ19 ruling).
*   **Reviews:** `.paul/design/reviews/pricehub/`.

--------------------------------------------------------------------------------

## Overview

pricehub is a market-data SaaS run by the operator (Vu Tran, the single owner and only staff member) for Vietnamese fintech developers and businesses. The operator runs MetaTrader 5 terminals connected to broker feeds (candidates: GTC, Markets4you, Exness, Vantage, RoboForex), normalizes their quotes into one versioned API schema, and organizes its catalog per **feed**: one provider, one MT5 server, one account pool. V1 sells one flat plan that covers every live feed (OQ7). Customers integrate once (REST for latest quotes, SSE for best-effort streaming, WebSocket deferred behind a paying-customer trigger) and pay with Vietnam-native rails (dynamic VietQR bank transfer via SePay; MoMo/ZaloPay added only after merchant approval).

The system has three components, each required by a constraint: MT5 runs only on Windows (the collector), the public API must hold many open streams cheaply (the Go core), and the dashboard is forms and tables in two languages (Next.js). Market data is never stored durably, a RAM cache with a short TTL is the only holding area. V1 is Vietnam-only and best-effort (no SLA).

**Built today (2026-11-17).** Most of the Go core (ingest, quote cache, REST, SSE, OIDC, workspaces, API keys, entitlement, rate limit, billing state machines, SePay webhook, reconcile functions, admin queue) and the Python collector exist, several under different paths than the plan names (Detailed Implementation Plan → Plan-vs-repo reconciliation). Not built: the reconcile cron wiring (DEBT-011), metrics, alert dispatch, the ops runbooks and backups, and the whole dashboard (`dashboard/` holds only a Dockerfile). The dashboard exists only as HTML mockups.

Design basis: `.paul/PLANNING.md` (resolved after the 6-lens Goldfish review), `.paul/design/concepts_brief.md`, and the normative baseline `docs/prd.md` (written in **Vietnamese**, the language of the operator and the target customers; this spec amends it normatively in the contract annex) with the checkout blueprint `docs/qr.md`.

### Terms

Product terms:
*   **Operator:** Vu Tran, the sole owner and only staff member; approves this spec and runs the terminals. **Operator staff** means the operator plus anyone later given the internal admin role (today, only the operator). "Owner" with a capital O is the customer workspace role.
*   **Gate 0 instrument:** the Gate 0 landing page (`gate0/index.html`) with its tracker; not a tradable instrument.
*   **Feed:** the catalog unit: one provider, one MT5 server, one account pool (a primary and a standby account). Requests name a feed; in V1 one flat plan covers every live feed (OQ7); Gate 0 counts demand per feed. PLANNING.md's checklist row "the purchasable unit is one feed" predates OQ7 and is read this way.
*   **Route / route generation:** a route is the MT5 account instance currently serving a feed. `route_generation` is an integer that goes up by 1 whenever that instance changes (failover included); `operator_reset` is a deliberate epoch jump (D-012).
*   **`mt5api`:** the third-party Python library that reads quotes from a running MetaTrader 5 terminal; the collector wraps it behind an adapter so it can be swapped (Phase 0 evaluates it).
*   **Single-writer rule:** every payment and subscription state change goes through one transition function that updates the row only if it is still in the expected from-state (a compare-and-swap, `go-core/internal/billing/machine.go`). The webhook path and the reconcile cron both call it, so whichever writes second changes nothing. The closed transition tables (from-state, event, guard, to-state, actor) are CONTRACT.md §9.

Product phases (this document) vs build phases (`.paul/ROADMAP.md`, numbered separately; "build Phase N" below always says so):

| Product phase | Produces | Gates |
|---|---|---|
| 0a, Gate 0 | demand artifact: at least 5 presales or 10 named commitments | Phase 0 spend |
| 0, verification | provider and feed list, `mt5api` evaluation, rights documentation, SePay sandbox checks (`ops/phase0/`) | Phase 1 build |
| 1, V1 build | everything in Detailed Implementation Plan | first paying customers |
| 2, public launch | live payments at scale, MoMo/ZaloPay, invoice compliance | open marketing |
| 3, expansion | international customers, cards, customer-operated MT5 | n/a |

Number formats in this document: English prose uses the en format (`1,600 VND`, `750,000 VND`); the vi format (`750.000₫`, `15.100`) appears only inside quoted UI strings, the copy deck and the fixture.

Design-process terms:
*   **EGM:** Elephant-Goldfish Model: fresh-context reviewer agents plus a persistent resolver. A **Goldfish lens** is one reviewer persona.
*   **OpenDesign:** the local HTML-mockup generator; exports live under `.paul/design/opendesign/`.
*   **SEED design track:** the steps `/seed design <surface>` runs before a UI build phase: D1 reference hunt, D2 structure extraction from references, D3 direction choice, D4 mockups, D5 and D6 the two `/egm-review` passes.
*   **Direction (dealt):** a seeded, reproducible style configuration (palette, type, motif, section blueprints) produced by the design-taste kit's `draw.mjs` and stored at `.taste-skill/direction.json`. "Reprinting" it means building from that same file, not choosing a new style.
*   **House rules:** the project's own design rules recorded in `.paul/DECISIONS.md` (for example D-015, the 14px text floor).
*   **Design-kit gates:** the scripts that check rendered pages: `lint.mjs` and `inspect.mjs` in `~/.agents/skills/design-taste-frontend/scripts/`, and `verify_states.mjs`, `verify_responsive.mjs` and the contrast and token checks in `~/.agents/ux-ui-agent-skills/scripts/`. They live on the operator's machine, not in this repo.
*   **Known-totals check:** a Playwright test that loads each dashboard screen with the fixture below and asserts the exact figures and problem labels appear.
*   **App-screen fragment:** a real piece of the product interface at real size, with real labels and consistent numbers, used as imagery instead of photos. The quote fragment carries a `data-ui` attribute so the inspect gate counts it as a picture.

--------------------------------------------------------------------------------

## The Problem

Developers who need market prices must either negotiate data access with each broker separately or run their own MT5 terminals per broker, each with its own symbols, metadata quirks, session rules, and failure modes. Operating that fleet for one product costs a Windows VPS and broker accounts per feed; per-broker integration takes, by the operator's estimate, days to weeks, and leaves each team writing its own failover with no data-freshness signals. On top of that, VN developers without international cards cannot easily subscribe to foreign market-data APIs, and global billing stacks do not handle VietQR/MoMo/ZaloPay.

Proposed approach: the operator runs the terminals once and sells normalized, provenance-tagged quotes per feed through one API, with server-verified Vietnam-native billing and entitlement. "Unified" means schema normalization and failover *within* one feed's account pool: never cross-broker price mixing, no composite feed in V1.

### Positioning

In the offerings the operator reviewed (`.paul/design/concepts_brief.md` → Alternatives Weighed), an aggregator that does not hold broker accounts or run terminals resells prices without per-quote provenance (which broker account, the three timestamps, the route generation). That provenance, plus the disclosures in G5, is what pricehub sells; the feed list alone is not.

--------------------------------------------------------------------------------

## Goals

*   **G1, Data plane:** a verified feed serves XAUUSD/BTCUSD latest quotes via REST and a best-effort SSE stream (server-side SSE pending OQ20), with per-quote provenance (provider, feed, route generation, the three timestamps, `source_time_utc` from the broker, `observed_at` from the collector, `received_at` at core ingest, data age, collector/quote status).
*   **G2, In-feed resilience:** failover between primary and standby accounts inside a feed emits `source_changed` and bumps `route_generation`; Bid/Ask is never mixed across routes or brokers.
*   **G3, Activation time:** signup (Google OIDC) → first successful authenticated API call in under 10 minutes for 60% of month-1 signups, measured over the 7-day trial (OQ7). Multi-account trial noise is handled in the metric definition, not by anti-abuse code (PLANNING.md → Success Metrics; CONTRACT.md §12 gains the wire-level metric in Phase 1).
*   **G4, Payment-confirmed billing:** dynamic VietQR checkout where entitlement is granted only after backend-confirmed, idempotent payment; wrong-amount/late payments land in `needs_reconciliation` and are resolved by operator staff (OQ18 default) with a full audit trail.
*   **G5, Disclosure coverage:** every item in the must-SAY checklist (the 11 rows of PLANNING.md → Customer Disclosure Checklist) is visible on its assigned customer surface; the mapping is the Disclosure map (G5) section. The Gate 0 instrument shows product facts only (symbols, price, trial terms, API shape) and no operational figures such as quotes served, poll success or latency (Non-Goals: internal targets are never advertised).
*   **G6, Demand evidence before spend:** Gate 0 (Phase 0a) produces a written demand artifact (at least 5 presales or 10 named commitments) before Phase 0 verification money is spent. The instrument asks "which feed do you need first?", so the result attributes demand per feed and can settle Alternative A (buy vs operate).

--------------------------------------------------------------------------------

## Non-Goals

*   No order placement, trading, or any broker write operations.
*   No cross-broker composite feed, best bid/offer, or price mixing.
*   No tick history, candles, replay, or tick-completeness guarantees (payloads never stored durably; polling may skip intermediate ticks).
*   No customer SLA or end-to-end latency guarantees, internal targets exist but are never advertised.
*   No WebSocket endpoint in V1, SSE (or polling) covers streaming; WS is deferred behind a paying-customer trigger (reasoning: Alternative H).
*   No auto-renewing subscriptions via QR/wallet in V1 (per-invoice payments; manual renewal with in-app countdown).
*   No international customers or card payments in V1 (Phase 3).
*   No customer-operated MT5 connections in V1 (Phase 3).
*   No MFA / enterprise SSO in V1.
*   Out of scope per operator ruling (revisited after Gate 0): Product-B billing-rail pivot; minimum-slice re-scope (dropping WS/dashboard/RBAC/i18n).

--------------------------------------------------------------------------------

## Open Questions

Carried from the resolved plan (PLANNING.md → Open Questions); retained so drafting/review sessions do not re-ask them.

1.  Exact provider list, legal entities, MT5 servers, and feed IDs, Phase 0.
2.  Standby warm vs cold; concurrent broker session policy; monthly cost delta + verification labor per option, Phase 0.
3.  MoMo/ZaloPay merchant account, API, webhook production status, Phase 0/2.
4.  Distribution-rights scope per feed (display, regions, redistribution). Deliverable: written permission per feed, Phase 0.
5.  MT5 terminal disk-write findings; final storage-claim wording, Phase 0.
6.  International customers in V1: confirm VN-only default, before Phase 2.
7.  Resolved, see below.
8.  Resolved, see below.
9.  Refund / short-pay / overpay / late-payment policy, before Phase 2.
10. Invoice/e-invoice compliance + Invoice entity numbering scheme, before Phase 2.
11. Dashboard default locale (vi assumed), before Phase 1 UI build.
12. Per-feed cache/stale/polling threshold values (schema validation rules already fixed), Phase 1 config work.
13. Transactional email provider, before Phase 1.
14. `feed_id`↔provider binding: permanent SKU with disclosed swap, or bound forever, before Phase 2.
15. Fallback receiving account / business account (billing SPOF mitigation), before Phase 2.
16. VN-only enforcement point (pre-signup copy vs checkout vs geo-block), before Phase 1 UI build.
17. Resolved, see below.
18. Admin view scope: operator staff vs elevated customers, before Phase 1 dashboard build. **Default until resolved:** the admin view and the reconcile queue are operator-staff only; a customer sees the state and the next step in their billing view but cannot change entitlement.
19. Build ahead of Gate 0: the operator has not recorded a ruling that covers the build Phase 2-4 code and the dashboard design track before a demand artifact exists (D-009 covers only drafting the contract annex). The operator records one in `.paul/DECISIONS.md`, or Alternatives A-C stay able to discard that work. Deadline: before build Phase 5 planning (DEBT-020).
20. Stream access for server integrations: G1 promises SSE to developers, but stream tokens are minted only from a dashboard session (CSRF-protected), which a backend service does not have. Proposed (simplest): `GET /v1/stream` also accepts `Authorization: Bearer ph_<key>` through the existing API-key middleware; the stream token stays for browsers, which cannot send headers (CONTRACT.md, identity planes). No second mint route and no session cap shared with the playground. Operator ruling needed (CONTRACT.md is frozen): DEBT-017, before build Phase 5 planning.

### Resolved questions

*   **OQ7 (2026-11-15):** one flat plan at about US$30 per month; 750,000 VND is the pinned Gate 0 test price, re-pinned before the Phase 1 checkout build. All live feeds are included as one workspace-level grant checked at request time (no per-feed rows). A 7-day trial starts at signup with no card. Metering is a call counter shown in the usage view plus one per-plan rate limit; there is **no period call quota** in V1. Values are plan config; mechanism in CONTRACT.md §5 and §14. PLANNING.md → Design Decision #15.
*   **OQ8 (2026-11-15):** trial expiry cuts data immediately (no grace). A paying customer gets a 72-hour "renewal due" window after `current_period_end` (state `past_due`, data still served), then data stops. PLANNING.md → Design Decision #15.
*   **OQ17 (2026-11-15):** the 7-day trial is the evaluation surface (live queries, all feeds). After the trial the data plane is dark. Operator option: a playground against the collector-sim demo feed for expired accounts.

--------------------------------------------------------------------------------

## Critical User Journeys (CUJs)

### CUJ 1: Developer signup → first quote

*   **Given**: A new visitor with a Google account and `email_verified=true`; trial/entitlement rules per OQ7/17.
*   **When**: They click "Continue with Google", consent to ToS/privacy, and the system auto-creates user + default workspace (Owner) + first project; they create an API key (secret shown once) and call `GET /v1/quotes/latest?feed_id=...&symbols=XAUUSD` per the quickstart.
*   **Then**: 200 with the full quote envelope (bid/ask as decimal strings, three timestamps, ages, collector/quote status, route); onboarding events logged server-side for the activation metric; no quote payloads in logs.

### CUJ 2: Purchase a plan via dynamic VietQR

*   **Given**: A workspace Owner or Billing Admin; plan catalog visible with per-channel availability (unapproved channels hidden).
*   **When**: They select plan + cycle → backend creates a PaymentIntent (environment-pinned `order_code`, integer minor units, currency locked, 15-30 min expiry) → checkout shows QR + amount + reference + countdown, polling status every 3-5 s → customer pays in a bank app → SePay webhook fires → backend verifies Basic Auth + signature, matches amount + order_code, applies the single-writer transition rule, and activates the subscription idempotently.
*   **Then**: subscription `active`, entitlement materialized as one workspace-level all-feeds grant (OQ7; the per-feed `{feed, capability, region}` row shape is reserved for later plans), receipt email sent, audit trail complete; a duplicate webhook causes exactly one activation.

### CUJ 3: Stream quotes over SSE

*   **Given**: An entitled workspace. **As built, only a signed-in dashboard session can mint a stream token** (CONTRACT.md §6, `go-core/internal/streamtoken/api.go`), so a customer's backend service cannot stream yet: OQ20, DEBT-017.
*   **When**: They call `POST /v1/stream-token` from a signed-in dashboard session (CONTRACT.md: session-authenticated, single-use, TTL 300 s, at most 5 concurrent sessions per workspace), open `GET /v1/stream?token=...` (CONTRACT.md §6), and subscribe to feed symbols. The API key never appears in a URL (CONTRACT.md §1 and §6); it travels only in the `Authorization` header.
*   **Then**: a first event carrying the protocol version, then `quote` snapshots at poll cadence; on in-feed failover a `source_changed` event arrives before quotes from the new route; on reconnect there is no replay, the client re-subscribes and reads the latest snapshot; a slow consumer has its intermediates coalesced and is closed after 60 s of sustained saturation (decided, CONTRACT.md §6).

### CUJ 4: Payment exception → reconciliation

*   **Given**: A payment that is late (after QR expiry), wrong-amount, or unmatched to any order.
*   **When**: The webhook or the 5-15-minute cron detects the mismatch (cron also covers expired-but-unreconciled orders within the provider query window).
*   **Then**: the order lands in `needs_reconciliation` (or the transaction lands in UnmatchedTransaction if no order matches), the customer's billing view shows the state with copy and a resolution path, and operator staff resolve it via the admin queue with an AuditEvent (OQ18 default); entitlement changes only through the transition edges in CONTRACT.md §9.

### CUJ 5: Operator experiences a feed failover

*   **Given**: A live feed with primary + verified standby accounts; alert channel (Telegram/Lark) wired.
*   **When**: The primary terminal fails (session kicked, crash), or the "price unchanged N minutes while session open" alert fires.
*   **Then**: the collector switches to the standby within the same pool, core emits `source_changed` + bumps `route_generation` before serving new-route quotes, dashboard status reflects the new route, and the operator follows the 3 AM runbook; if no valid standby exists, the feed degrades to `degraded`/`unavailable` with alerting, never a silent switch to another broker.

### CUJ 6: Subscription expiry without renewal

*   **Given**: An active subscription nearing `current_period_end`; renewal is manual (QR rails are per-invoice).
*   **When**: The in-app countdown starts 7 days before `current_period_end` (plan config; email secondary); the customer does not pay; `current_period_end` passes.
*   **Then**:
    *   A paying customer enters the 72-hour "renewal due" window (`past_due`): data is still served and the billing view urges renewal (OQ8).
    *   When the window lapses, data stops. The API returns 403 `entitlement_expired` (CONTRACT.md §3), so the integration fails with an actionable error rather than wrong data, and the billing view offers the renewal checkout.
    *   A trial has no window: data stops at trial end.

--------------------------------------------------------------------------------

## Technical Plan (Architecture)

### System shape

Three separately deployed pieces, one contract each. The collector is forced onto Windows (MT5 only runs there); the core carries all public surface; the dashboard is the only browser piece. Every crossing between pieces is authenticated and versioned.

```text
VN Windows VPS (per feed)                VN Linux VPS (core + sidecars)

┌─────────────────────────────┐         ┌────────────────────────────────────────┐
│ MT5 primary terminal ─┐     │───TLS──►│ Ingest gateway (shared secret,         │
│ MT5 standby terminal ─└►    │         │ versioned messages, N-1 window)        │
│   mt5api adapter (Python)   │         │   │ volatile queue (RAM)               │
│   collector (supervised,    │         │   ▼                                    │
│   auto-restart service)     │         │ Quote cache (RAM, TTL 30s default,     │
│ - poll snapshot per feed cfg│         │  per-feed stale thresholds)            │
│ - heartbeat + route events  │         ┌────────────────┬────────────────┐      │
│ - isolated MT5 data dirs    │         │ REST API /v1   │ SSE endpoint   │      │
└─────────────────────────────┘         └────────────────┴────────────────┘      │
                                        │ Billing module ◄─ SePay                │
External:                               │  (Basic Auth + signature, ack-async    │
┌─────────────────────────────┐         │   30s, single-writer with cron)        │
│ SePay (bank-transfer detect)│────────►│ Reconcile cron (cmd/reconcile,         │
└─────────────────────────────┘         │  5-15 min, single-writer rules)        │
                                        │ Control plane: OIDC sessions,          │
Externally hosted status page           │  workspaces/roles, API keys            │
                                        │  (hashed, shown once), Entitlement,    │
                                        │  AuditEvent, Invoice, UsageCounter,    │
                                        │  RouteState/RouteChangeEvent           │
                                        │ Dashboard (Next.js vi/en) READS usage  │
                                        │ alert-bot sidecar ◄ alert rules        │
                                        └────────────────────────────────────────┘
```

### Components

1.  **Collector (Python, Windows VPS, one or two terminals per consolidated 4 GB VPS).** Wraps `mt5api` behind a swappable adapter interface (Phase 0 evaluates the dependency; PRD DATA-03). Polls snapshots at each feed's configured interval, stamps `observed_at`, sends heartbeats, reports route events (account switch, connect loss) with closed reason codes. Runs as a supervised auto-restarting service; dial-out only; broker credentials never leave the VPS; terminal data directories isolated and excluded from backups.
2.  **Core API (Go, Linux VPS, Docker Compose).** Modules:
    *   Ingest gateway: HTTPS `POST /ingest/v1/batch`, shared-secret header, versioned messages with an N-1 window.
    *   Quote cache and catalog.
    *   Entitlement middleware: per request, checks the workspace grant (feed `'*'` = all feeds, D-004) and capability `quotes`. The `region` column is stored (default `VN`) but not enforced in V1; capabilities `candles` and `composite` are reserved (PLANNING.md → Data Model).
    *   Rate limiter: a per-plan value applied per API key (CONTRACT.md §5), so the workspace's effective limit grows with its key count (decision carried by DEBT-019); 429 contract in CONTRACT.md.
    *   Billing: plans and immutable plan versions, the PaymentIntent lifecycle under the single-writer rule, and the SePay webhook (acknowledge within 30 s, process asynchronously).
    *   Reconciliation: the cron sweep plus the admin queue; every action writes an AuditEvent.
    *   SSE stream endpoint.
    *   Metrics and health: log-field allowlist, poll-batch correlation IDs, and a synthetic canary key that polls `/v1/quotes/latest` end to end (PLANNING.md).
    *   Admin API.

    PostgreSQL holds control-plane data only. The storage-policy test asserts this over the live DB schema (no market-data tables or columns); log sinks and off-host backups are covered by the ops runbooks, not by this test.
3.  **Dashboard (Next.js + Tailwind + shadcn/ui, vi/en, VN region).** Eight views per PLANNING.md → UI/UX Needs, with role-conditional nav (admin scope per OQ18) and the disclosure checklist mapped to surfaces. Checkout view implements the qr.md blueprint (QR + amount + order code + countdown + 3-5 s status polling; backend webhook remains the only payment proof).

### Visual direction (landing and dashboard)

This section holds the idea, the rules a reviewer can check, and the screen contracts. Values that only a builder needs (exact token values, provenance commands, file mappings) live in the two exports' `DESIGN.md` files and the root `design-tokens.json`, which are the source of truth for them.

**Chosen direction:** `one-motif`, seed `1031134619`, sector `finance`, recorded in `.taste-skill/direction.json` (2026-11-15). The rejected directions and why: Alternatives Considered → Alternative J.

*   **Idea:** every quote carries a provenance band: a thin gold rule along the top of each quote card, ticker row and feed row, labeled with feed id, route generation and data age. When `route_generation` changes, the band shows the new generation, so failover is visible where the price is read. The same shape is reused for section dividers and the button outline. Rationale: the band is where the product's claim (G5) becomes visible, and a reseller without broker accounts has nothing to put in it (The Problem → Positioning).
*   **Type:** Hanken Grotesk for headings (500) and body (400). JetBrains Mono is the data face: prices, symbols, timestamps, ids, API fields and code. Nothing else uses mono.
*   **Color roles:**

| Role | Token | Value | Where it may appear |
|---|---|---|---|
| ground | `bg` | `#133621` | page background |
| surface | `surface` | `#1a4429` | cards, panels, tables |
| ink | `ink` | `#f4d96c` | primary text and the provenance band |
| action | `accent`, text `accentInk` | `#f4d96c`, `#133621` | the one solid button fill (green text on gold); no other accent color exists |
| secondary text, large | `muted` | `#b3a55e` | on `surface` only at 24px or larger (4.45:1 on `surface` by hand calculation, not yet gate-verified (DEBT-012); WCAG large text only; the type uses weights 400 and 500, so no bold size applies) |
| secondary text, small | `mutedLight` | `#c9bd6e` | every secondary text below 24px |

**Buttons:** one button shape and one corner radius on every page. A secondary action is the same shape, outlined in `ink`; there is no third variant. Destructive actions (revoke key, delete account, record refund) use the outlined shape and always require a typed confirmation.
*   **Text floor:** no text below 14px (D-015). The token files' `stepSmall` lower bound is 14px.
*   **Motion:** landing only, two moving elements: the ticker, and the hero quote card, which crossfades between sample quotes (1.6 s fade, `crossfadeDuration`; 5.5 s hold, `crossfadeHold`). Both are static without JavaScript and under reduced motion. The dashboard has no animation: state changes are instant, and a countdown whose text changes each second is not an animation (the login mockup's rotating price card is dropped, DEBT-014). Without JavaScript, or with reduced motion, the ticker is a static row: the animation runs only after a script adds the class that enables it, and that script also wires the pause control (WCAG 2.2.2). The shipped page still animates without JavaScript: DEBT-015.
*   **Live thing per surface:** on the landing, the feed chooser ("Bạn cần feed nào trước?" [Which feed do you need first?]): the visitor's pick fills the CTA template; no chip is pre-selected; without JavaScript the chips are a plain list and the template names no feed. The ticker is sample data and is labeled so. On the dashboard, the overview playground, which streams real quotes (Dashboard screens → Playground); without JavaScript it shows a copyable curl command.
*   **Precedence:** where the chosen direction and a house rule conflict, the direction wins, unless the house rule is an accessibility rule (contrast, text floor, motion). Every conflict is recorded in `.paul/DECISIONS.md` (precedent: D-006). Recorded deviation: the direction's hero is a striped card beside a photograph; the photograph is replaced by the quote-card fragment (see Imagery).

#### Landing (Gate 0)

The page that ships is `gate0/index.html` (item 6). `.paul/design/opendesign/pricehub-landing/index.html` is design evidence: the polished mockup the shipped page follows.

*   **Copy deck** (Vietnamese is the shipped copy; English gloss in brackets):

| Section | Headline | Supporting sentence | Claim | Proof on the page |
|---|---|---|---|---|
| hero | Giá XAUUSD và BTCUSD, kèm nguồn gốc của từng báo giá [XAUUSD and BTCUSD prices, with the provenance of each quote] | Một API. Dùng thử 7 ngày, không cần thẻ. [One API. 7-day trial, no card.] | one normalized feed API | the ticker, labeled as sample data |
| stats | (no headline) | (none) | the four product facts below | the facts themselves |
| features | Ba điều chúng tôi cam kết [Three things we commit to] | (none) | three disclosures: prices from the chosen feed only, never mixed; failover only inside a feed; no price history is offered, so customers persist on their side (the narrower storage wording waits for OQ5) | one heading per commitment |
| api | Lấy giá mới nhất, hoặc nhận luồng giá liên tục [Get the latest price, or receive a continuous price stream] | REST cho từng lần hỏi giá. SSE gửi bản chụp giá mới nhất sau mỗi lần poll. [REST for each price request; SSE sends the latest price snapshot after each poll.] | one contract across REST and SSE | a two-tab code panel with real endpoint shapes; the SSE tab shows the browser token flow until OQ20 is ruled |
| feeds | Bạn cần feed nào trước? [Which feed do you need first?] | (none) | provenance per quote; per-feed demand | age and route generation on each feed row |
| pricing | Giá: 750.000₫ mỗi tháng [Price: 750,000 VND per month] | (none) | the flat Gate 0 test price | the pinned figure and what it includes |
| faq | Câu hỏi thường gặp [Frequently asked questions] | (per answer) | poll, no-history and manual-renewal semantics | the answers |
| cta | Giữ chỗ cho feed của bạn trước ngày ra mắt. [Reserve your feed before launch.] | (none) | the presale (D-005) | copy-to-clipboard template, prefilled mailto, and the static presale QR |

**Headline rules:** at most 2 lines at 390px and 1 line at 1440px, except the hero (at most 3 lines at 390px); the inspect gate measures it. The hero names no broker until OQ1 and OQ4 settle the provider and its written permission, and no copy says "realtime" (SSE is best-effort). These rules are decision D-017. The shipped page still differs (hero, chooser, "realtime", the api and features lines, the ticker's broker attribution and sample prices): DEBT-016, before deploy.
*   **Stats band facts:** 2 symbols at launch (XAUUSD, BTCUSD); 750,000 VND per month, all feeds included (Gate 0 test price); 7-day trial, no card; 1 API (REST plus SSE) with contract-frozen schemas. All four come from OQ7 and the contract; none is an operational figure, so they meet G5 (product facts only).
*   **Presale capture:** the CTA copies a template and opens a prefilled mailto draft (no form endpoint). The presale itself is real money: the operator's **static** bank QR with memo `PH<FEED><YYMMDD>`, reconciled by hand in `gate0/GATE0-TRACKER.csv` (D-005). This is a scoped exception to Alternative E: at Gate 0 nothing grants entitlement automatically, so G4 does not apply; the risk is a manual-match error, and the page gets a security review before Phase 0 exit (D-008).
*   **Imagery:** interface fragments and type only; no photography or stock images. The landing uses the quote-card and ticker fragments as its pictures, which is fewer than the EGM visual-design standard's four-picture floor (`~/.agents/egm/resources/document_standards/visual-design-standard.md`): a deliberate deviation, D-018. It does not show dashboard screens, because at Gate 0 the dashboard is not built, and showing mockups as the product would claim something that does not exist (G5).
*   **Sample labeling:** at Gate 0 no feed is live, so every provenance value on the landing (ticker, hero card, feed rows: age, route generation, timestamps) is labeled "dữ liệu mẫu" [sample data]. The chooser lists candidate brokers as "Ứng viên, chưa xác nhận quyền phân phối" [Candidate, distribution rights not yet confirmed] (D-017).
*   **Disclosure copy:** the exact wording of every disclosure-bearing string (features, FAQ answers, login consent, checkout copy) is written into this spec before build Phase 5 planning: DEBT-018. Until then the shipped Gate 0 page is the reference.
*   **Subject inventory** (what the page may show): XAUUSD and BTCUSD quotes with bid, ask and three timestamps; feed id and route generation; the provider name per feed; the REST and SSE endpoint shapes from CONTRACT.md; the price and trial terms; the static presale QR; the FAQ answers. Nothing else.

#### Dashboard

Evidence (design-track D4, 2026-11-17): 8 OpenDesign screens in `.paul/design/opendesign/dashboard/` (`<view>.html` plus `dashboard-<view>-desktop.png` at 1440x900), their `DESIGN.md`, and `qa-report.md` (browser QA: zero console errors, 8 of 8 views). The inspect gate has not run on them yet (DEBT-012). The build follows CONTRACT.md field names (§1), not the mockup markup. The dashboard uses app-screen fragments only: no device frames, no grey placeholder bars. The mockups predate the fixture below: their period-quota tiles, per-key figures, paid billing state and login price ticker are superseded, and DEBT-014 brings them in line before they count as evidence for build Phase 5.

View titles (copy deck): Đăng nhập [Sign in], Tổng quan [Overview], Feeds, API keys, Sử dụng [Usage], Thanh toán [Billing], Cài đặt [Settings], Quản trị [Admin]. Button and state labels are those in the view contracts and data-state lists below; empty-state body sentences are written in build Phase 5 and checked against the disclosure map.

##### Interactive states

Hover, focus, pressed, disabled and accessible names follow the component behaviors in `.paul/design/opendesign/dashboard/DESIGN.md`. Only that section of the file applies; its quota tiles, its bare-percentage rule, its "stale" label wording and its animated quote fragment are superseded by this spec (DEBT-014 updates the file). Status is shown as `ink` text plus an icon, never color alone; the focus ring uses `ink`. Checks: contrast in default, hover and focus by `verify_states.mjs`; keyboard operation by `verify_keyboard.mjs`; names, roles and ARIA by `axe_audit.mjs`; pressed and disabled states by assertions in the build Phase 5 Playwright test.

### Dashboard screens (fixture, contracts, states)

#### Fixture

One workspace for every view, at a pinned clock `now = 2026-11-17 09:45 Asia/Ho_Chi_Minh`; the known-totals check reads it from `dashboard/tests/fixtures/workspace.json`, with the expected answers precomputed outside the dashboard code; values are illustrative, real limits are plan config.

| Field | Value |
|---|---|
| workspace | Alpha Trading VN, on trial, 4 days left of 7; members: owner and one developer |
| period | calendar month (CONTRACT.md §14 `period_start`); the trial workspace is in its first period |
| calls this period | 15.100 = production-key 12.650 + staging-key 2.450 (workspace total is the sum of keys) |
| calls last period | none: first period, shown as "Kỳ đầu tiên" [First period] |
| key last used | production-key 2026-11-17 09:41, staging-key 2026-11-16 18:05 (Asia/Ho_Chi_Minh) |
| trial end | 2026-11-21 09:45, so 4 days left at the pinned clock; days left round up |
| rate limit | 6000 requests per 3600 s per API key (CONTRACT.md §14 example; one bucket per key); 429 responses in the last 24 h: 0 (needs DEBT-017) |
| feeds | 2 of 2 live. feed-001 XAUUSD: poll 1 s, quote age 0,8 s, stale threshold 5 s, route generation 3 (yesterday 3). feed-002 BTCUSD: poll 1 s, age 1,1 s, threshold 5 s, generation 1 (yesterday 1) |
| prices | XAUUSD 3,021.08 / 3,021.12; BTCUSD 97,412.50 / 97,413.10 (the landing ticker's sample set; one sample set for both surfaces) |
| billing | no paid invoice yet; plan offer 750.000₫ per month; awaiting-payment state: order code `PH1-20261117-7F21` (CONTRACT.md format; disjoint from the Gate 0 presale memo `PH<FEED><YYMMDD>`, which has no hyphens), amount 750.000₫, countdown 14:32 |
| admin | 0 open reconcile items; feed health (`GET /v1/admin/feeds/health`): both collectors connected, last heartbeat 2 s ago, route generations 3 and 1 |
| api keys | production-key and staging-key, both active; no key unused for 30 days |

Variants (each changes the fields named and has one expected answer):

| Variant | Change | Expected on screen |
|---|---|---|
| V1 trial ending | trial days left 3 | overview: emphasized "Đăng ký" [Subscribe] prompt |
| V2 paid, past due | paid workspace in its second period: calls last period 14.300, this period 15.100; `past_due` entered 30 h ago | overview: calls +800 (+5,6%) vs last period, and the renewal-due banner with "42 giờ" [42 hours] left (the trial tile is replaced by the renewal date) |
| V3 stale feed | feed-001 quote age 6,2 s | feeds and overview: "Dữ liệu cũ" [stale] with the status-page link |
| V4 rate limited | 12 responses with 429 in 24 h | usage: warning showing 12 and the 6000/h limit |
| V5 reconcile backlog | 2 open items, one opened 26 h ago | admin: 2 listed, the 26 h item flagged at the top |
| V6 collector silent | feed-002 last heartbeat 45 s ago | admin: "Mất kết nối collector" [Collector disconnected] on feed-002 with the runbook link |
| V7 QR expired | server reports the intent `expired` | billing: "Mã QR đã hết hạn" [QR code expired] and "Tạo mã mới" [Create a new code] |
| V8 key unused | staging-key last used 31 days ago | api-keys: the row flagged "không dùng 30 ngày" [unused 30 days] with a revoke action |

Number formats: VND amounts use the vi format in both locales (`750.000₫`); call counts, percentages and durations follow the active locale (vi `15.100`, `5,6%`, `6,2 s`; en `15,100`, `5.6%`, `6.2 s`); FX and crypto prices always use the en format (`3,021.08`), matching the API's decimal strings. All figures use tabular numerals.

#### Status labels

One label per CONTRACT.md §7 value, used on every view:

| Contract value | Label | Action beside it |
|---|---|---|
| quote `available` | "Đang hoạt động" [Live] | none |
| quote `unavailable` while `session_calendar` says the market is closed | "Ngoài giờ giao dịch" [Outside trading hours] with the next open time | none (not an outage) |
| quote `stale` | "Dữ liệu cũ" [Stale data] | status-page link and the outage-layer disclosure |
| quote `unavailable` while the session is open | "Không có dữ liệu" [No data] | status-page link and "Có thể do triển khai hoặc sự cố" [Possibly a deploy or an outage] |
| collector `disconnected` (admin only) | "Mất kết nối collector" [Collector disconnected] | runbook link |

#### View contracts

Each view answers one question. Problem rules are numbers; a value marked *plan config* is a placeholder the operator may change without a spec edit.

| View | Question | Numbers and baselines | Problem rules and the action beside them |
|---|---|---|---|
| login | Can a VN developer with only a Google account get in and consent in one step? | none | OIDC failure or consent denied: error text plus "Thử lại" [Try again] |
| overview | Is my access healthy, and how do I make a first call? | trial days left (of 7) or renewal date; calls this period (vs last period from the second period on); feeds live (of total); most recent key use | trial days left 3 or fewer: emphasized "Đăng ký" [Subscribe] prompt. Paid plan with 7 or fewer days to `current_period_end`: renewal prompt. `past_due`: "renewal due" banner with hours left and the renew action. Any feed `stale` or `unavailable`: its status label and action (Status labels) |
| feeds | Which feeds are live, and how fresh is each? | poll interval (configured); age of the latest quote (vs the feed's stale threshold); route generation (vs yesterday) | while the session is open (CONTRACT.md §7), `age_ms.observation` above the feed's published stale threshold (placeholder 5 s, per-feed config, OQ12): "Dữ liệu cũ" [Stale data] and a "Xem trang trạng thái" [View status page] link; `unavailable`: "Không có dữ liệu" [No data] |
| api-keys | Can I mint and revoke a key without support? | keys, last-used time (vs 30 days), status | zero keys: empty state whose only action is "Tạo khóa đầu tiên" [Create your first key]. A key unused for 30 days (plan config): flagged with a revoke action |
| usage | How much am I calling, and am I near the rate limit? | calls this period per key (vs last period from the second period on); rate limit per key; 429 count, last 24 h. Last-period counts and the 429 count are not in CONTRACT.md §14 yet: DEBT-017 | any 429 in the last 24 h: warning with the count, the limit, and a link to the rate-limit section of the API docs (no upgrade action: there is one plan) |
| billing | What do I owe, and is my payment visible? | amount (equals the plan price); order code; QR countdown; invoice list. Checkout is a task flow, so its numbers have no baseline | QR expired (only when the server reports the intent `expired`; at 00:00 without that report the line reads "Đang kiểm tra lại trạng thái" [Re-checking status]): "Mã QR đã hết hạn" [QR code expired] plus "Tạo mã mới" [Create a new code]; a late payment still lands in `needs_reconciliation`. `needs_reconciliation`: state copy plus the CUJ 4 next step. `past_due`: hours left plus renew checkout. Expired: renew checkout |
| settings | Can I manage roles, locale and deletion without emailing support? | members and roles (a form; no numbers with baselines) | deletion while subscribed: blocked, with the reason and a billing link |
| admin (operator staff) | What needs the operator right now? | open reconcile items and the oldest item's age; per feed: collector status, last heartbeat age, route generation | any open `needs_reconciliation` item is listed; an item open more than 24 h (plan config) is flagged at the top. Last heartbeat older than 30 s (plan config): "Mất kết nối collector" [Collector disconnected] with a runbook link. V1 action per queue item: "Xác nhận đã nhận" [Confirm received] (CONTRACT.md P8 via `payments/{id}/resolve`), writing an AuditEvent and showing pending, done or failed. Refunds stay on the manual runbook path (item 57) and matching an UnmatchedTransaction is done out of band until OQ9 and DEBT-017 settle (CONTRACT.md §9 P9-P10 are reserved; no match route exists). Poll success per feed is added when item 31 (metrics) exists |

#### Data states per view

Every view has loading (skeleton) and error (what failed plus "Thử lại" [Try again]). In addition:
*   overview: no entitlement (trial over: renew checkout link), trial banner, `past_due` banner.
*   feeds: empty catalog, partial metadata ("unknown" shown per attribute).
*   api-keys: empty (above), secret shown once (modal, copy action, cannot be reopened), revoked row (`mutedLight` text, status text "đã thu hồi" [revoked]).
*   usage: zero calls (quickstart link), rate-limited (above).
*   billing: awaiting payment, paid, QR expired, `needs_reconciliation`, `past_due`, expired, empty invoice list.
*   settings: danger-zone confirm (type the workspace name).
*   admin: empty queue, collector disconnected, action pending, action failed (error text, item unchanged).
*   playground: see Dashboard screens → Playground.

The mockups show trial banner, degraded feed (variant V3), secret-once, revoked row and awaiting payment. The other states above are specified here and built in build Phase 5.

#### Widths

The dashboard is composed for 1440 and 768. Below 768 it stacks to one column (tables become one card per row) and must pass the overflow gate down to 360 (Verification Plan), but it is not designed for phones. Recorded deviation from the visual standard's phone-composition rule (D-018): VN visitors mostly use phones (the browser mix behind D-016), which is why the landing and the billing checkout are designed for phones; the other dashboard views serve integration and monitoring work done at a desk. The 360 floor is an assumption (a common small Android width), not a measurement. If build Phase 5 analytics show phone sessions on overview or feeds, those two get a phone composition.

#### Billing checkout on phones

A customer paying from a phone cannot scan a QR on that same screen. Below 768, in order:
*   amount, order code, receiving bank, account number and account name, each with a copy button, and above them: "Nhập đúng mã đơn {order_code} vào nội dung chuyển khoản, không thêm gì khác" [Enter exactly the order code {order_code} as the transfer content, nothing else]. A mistyped code lands in `needs_reconciliation` (CUJ 4);
*   "Mở app ngân hàng" [Open bank app] where the chosen bank supports a deeplink (PRD PAY-01);
*   "Mở ảnh QR" [Open QR image]: opens the QR render URL in a new tab with the instruction "Nhấn giữ ảnh để lưu, rồi chọn ảnh trong app ngân hàng" [Press and hold to save, then pick it in your bank app], and the line "Chỉ dùng trước HH:MM" [Valid only until HH:MM] so a later payment is not made against an expired order. No new endpoint;
*   the countdown and the status line.


#### Playground

The playground streams quotes. It calls `POST /v1/stream-token` with the dashboard session cookie (session-authenticated and CSRF-protected like every session call; single-use, TTL 300 s, at most 5 concurrent sessions per workspace, CONTRACT.md), then opens the SSE stream with that token. The browser never holds an API key. Playground streams are not API calls: they do not count toward any key's rate limit or the usage view, and the session cap bounds them. States:
*   token spent or expired: the playground mints one new token and reconnects; a second failure shows "Thử lại" [Try again].
*   session cap reached (CONTRACT.md `forbidden`): "Đã dùng hết 5 phiên luồng" [All 5 stream sessions in use], no automatic retry.
*   stream dropped: "Đang kết nối lại" [Reconnecting]; on reconnect it shows the latest snapshot (no replay).
*   no entitlement (trial over): the playground is replaced by the renew link (OQ17's demo feed is an operator option, not V1 scope).
*   feed `stale` or `unavailable` mid-stream: the row shows its status label and action.
*   `source_changed`: the row shows the new route generation and a one-line notice.

#### Checkout status (all widths)

Rules at all widths:
*   If status polling fails while an intent is pending, the QR and amount stay on screen, polling retries with backoff (3, 6, 12, then every 30 s) and the line reads "Đang kiểm tra lại trạng thái" [Re-checking status].
*   "Expired" shows only when the server reports the intent `expired`. "Tạo mã mới" [Create a new code] creates a new intent (an `expired` intent has no cancel edge in CONTRACT.md §9); no new code is offered while an intent is pending. A payment that still arrives against the old order lands in `needs_reconciliation` (CUJ 4).
*   The status line is a polite live region that announces state changes only (paid, expired, `needs_reconciliation`); the countdown is announced at 5 minutes and 1 minute left.

### Disclosure map (G5)

| Checklist row (PLANNING.md) | Surface | Specified in |
|---|---|---|
| A feed is one provider, server and account pool; no cross-broker mixing | landing features, feeds view | copy deck; feeds view |
| Standby covers account failure only; a broker outage has no fallback | feeds and overview, beside the degraded label | view contracts |
| Poll-snapshot stream: ticks between polls are not delivered | API docs, quickstart, landing FAQ | copy deck (faq) |
| No history; persist client-side | landing features and FAQ, login consent text, billing checkout, docs | copy deck; login and billing views |
| Stale means observation age above the feed's published threshold | API catalog, feeds view (each row shows its threshold) | feeds problem rule |
| Deploys cause a quote gap, visible in the status endpoint | status endpoint, docs | CONTRACT.md |
| One-period payment, manual renewal | billing checkout copy, subscription view | billing view |
| Metadata may be `unknown` before checkout | feeds catalog | feeds partial-metadata state |
| Plain-language glossary for provenance fields | feeds view: inline explanation and a glossary panel | item 46 |
| VN-only service | login and billing copy; enforcement point OQ16 | login and billing views |
| No SLA; internal reliability numbers never in sales copy | landing | G5 |

### API surface changes vs PRD §9 (normative in the contract annex)

*   New cancel route introduced into the versioned namespace (PRD §9.2 has no cancel endpoint): `POST /v1/billing/payments/{id}/cancel`.
*   Error envelope + machine-readable code vocabulary + HTTP mapping + partial-success rules for multi-symbol requests (undefined in PRD §9.3 beyond `"errors": []`).
*   Pagination convention + page-size caps + max-symbols guard on every list endpoint.
*   Rate-limit response contract: 429 body, `Retry-After`, `X-RateLimit-*`, per-plan dimensions.
*   SSE stream contract (Phase 1): event format, subscribe semantics, keep-alive, reconnect + no-replay rule, one slow-consumer behavior, protocol version in the first event. **WebSocket per-message schemas are deferred** behind a paying-customer trigger (operator ruling 2026-11-15) and kept in the annex as a reserved appendix. The PRD's remaining WS references await amendment: DEBT-013.
*   Stream-token: TTL, single-use (decided, CONTRACT.md §6), per-workspace concurrent-session caps (applies to the SSE stream; WS later).
*   Status unified to one schema across quote payload, `GET /v1/feeds/{id}/status`, and SSE `source_status`/`source_changed` events.
*   Response examples for status, usage, checkout-session, stream-token; named admin reconcile routes.
*   Age-field naming: the annex mandates PRD §9.3's nested `age_ms: {observation, source_time}` (the §9.3 example already uses it); PRD DATA-05's flat `observation_age_ms`/`source_time_age_ms` wording is superseded by the annex, amendment pending, carried by **DEBT-013**.

### Payment data flow (happy path)

1.  Owner selects plan + cycle → core creates PaymentIntent (`created` → `pending` when the provider reference is stored; environment-pinned `order_code`; amount+currency locked).
2.  Dashboard shows dynamic VietQR (amount + reference + countdown), polls status 3-5 s.
3.  Customer pays; SePay detects the balance change → webhook (Basic Auth `merchant_id:secret_key`) → core verifies, matches amount + order_code, persists a PaymentEvent with `provider_transaction_id` (unique), acks `success:true` within 30 s, processes async under the single-writer rule → `paid` → subscription/entitlement transitions per the closed tables → receipt email + AuditEvent.
4.  Duplicate/out-of-order/mismatched webhooks are idempotent no-ops or land in `needs_reconciliation` / `UnmatchedTransaction`; the cron sweeps pendings **and expired-unreconciled** orders every 5-15 min.

--------------------------------------------------------------------------------

## Alternatives Considered

Sources: `.paul/design/concepts_brief.md` → Alternatives Weighed (brainstorm and the 6-lens review), plus the visual-direction choice (Alternative J).

### Deferred to Gate 0 (A, B, C)

These three are not rejected. The operator chose to build the fleet product first; each alternative names the Gate 0 result that would make it win, and Open Question 19 records that work done before that result is at risk.

#### Alternative A: Buy the data instead of operating terminals (aggregators / hosted MT5 gateways)

*   **Pros** (operator research, unverified): BTCUSD is free at tick level from public crypto exchange streams; XAUUSD display-grade quotes are available from aggregator APIs for tens of USD/month; hosted MT5 gateways (MetaApi-class) resell broker-terminal operation with pay-as-you-go pricing, no Windows VPS fleet, no `mt5api` risk, converting the fixed collector cost into variable cost.
*   **Cons**: no broker-level provenance or per-feed identity; no control over polling behavior or symbol metadata; dependency on a third party's uptime and pricing; the operator's stated differentiator (holding broker accounts + redistribution rights) is not used.
*   **Status: deferred to Gate 0.** Not costed in depth during ideation; the zoom-out review flagged it as the highest-impact open alternative. **Wins if** the Gate 0 per-feed picks show customers do not need a specific broker's prices: then a variable-cost data source beats a fixed-cost terminal fleet.

#### Alternative B: Pivot the wedge to Product B, VN billing rail on any data source

*   **Pros**: addresses the VN-payments gap in The Problem (developers without international cards cannot pay foreign APIs); low infrastructure cost (SePay + dynamic VietQR is already researched); separable from broker terminals entirely; testable in about two weeks with a landing page and a stub API (operator estimate).
*   **Cons**: abandons the broker-provenance positioning (The Problem); competitors can adopt the same VN payment methods; still needs a data source for Product B (possibly Alternative A).
*   **Status: deferred to Gate 0** (operator ruling at brainstorm). **Wins if** Gate 0 commitments cite payment rails rather than broker data as the reason to buy.

#### Alternative C: Minimum-slice re-scope (one feed, REST + polling only, no dashboard, API-key-only auth, one role)

*   **Pros**: sized for zero current customers; ships sooner (unmeasured); the review flagged WS, dashboard, RBAC, i18n and the nine-state billing machine as built for an audience not yet shown to exist.
*   **Cons**: discards the PRD's P0 scope and the dashboard the operator expects to sell through; onboarding-by-chat does not match the self-serve SaaS intent; rework later if the full product is validated anyway.
*   **Status: deferred to Gate 0** (operator ruling). **Wins if** Gate 0 lands near the minimum (5 presales) with no demand for self-serve billing; Phase 1 then re-scopes to this slice.

### Rejected (D-J)

#### Alternative D: Payment aggregator or direct per-channel integration instead of SePay + dynamic VietQR

*   **Pros**: aggregators offer one contract for VietQR/MoMo/ZaloPay/cards with normalized webhooks; direct integration avoids a middleman's ceiling.
*   **Cons**: aggregator/VietQR-API fees (annual and/or per-transaction, e.g. ~0.8% or 1,600 VND/txn on VietQR API tiers) at MVP scale; direct MoMo/ZaloPay integration multiplies merchant-approval and webhook-verification work before revenue exists.
*   **Reason for Rejection**: SePay webhook + dynamic VietQR gives server-verified confirmation with free registration and a sandbox (per-transaction fees to be confirmed in Phase 0), the lowest-cost option identified so far that satisfies the "backend-confirmed payment only" invariant. Aggregator fees are revisited at scale; MoMo/ZaloPay arrive per-channel after merchant approval regardless.

#### Alternative E: Static QR payment

*   **Pros**: zero integration; works with any bank account today.
*   **Cons**: cannot carry amount or per-order reference; automated entitlement would rely on manual matching; the plan's own security rules forbid entitlement without server-confirmed, order-linked payment.
*   **Reason for Rejection**: incompatible with G4 (payment-confirmed billing). Dynamic per-order QR is the floor for the chosen invariant.
*   **Scoped exception:** the Gate 0 presale uses the operator's static QR with a memo code and manual matching (D-005), because nothing grants entitlement automatically at Gate 0. See Visual direction → Landing (the Presale capture bullet).

#### Alternative F: Global cloud (SG region) for the core

*   **Pros**: managed Postgres, better observability tooling, easier later scaling.
*   **Cons**: collector→core leaves the country (adds about 30-70 ms, no MVP benefit); data-residency story gets harder to state; higher cost at zero scale.
*   **Reason for Rejection**: operator decision, VN-region VPS first, global later; Docker keeps the core portable so this alternative stays open without rework.

#### Alternative G: Node/TypeScript or Python for the core API

*   **Pros**: one language across core + dashboard (Node), or one language across collector + core (Python).
*   **Cons**: the operator's skills are Go and TypeScript; Go's goroutines suit the SSE stream fan-out; Python core would couple the data plane to the collector's runtime constraints.
*   **Reason for Rejection**: operator-skill fit and workload fit; the stack split (Python collector / Go core / TS dashboard) puts each piece on the runtime its constraint requires (MT5 needs Windows and Python; fan-out suits Go; the dashboard is TypeScript).

#### Alternative H: WebSocket in V1

*   **Pros**: matches PRD §9.4's drafted client expectation; bidirectional subscribe/unsubscribe; richer close-code semantics.
*   **Cons**: the largest component in the plan (token minting, heartbeat and close-code machinery, fan-out capacity) for an audience with no named users; the PRD's own dashboard does not consume it.
*   **Reason for Rejection**: operator ruling 2026-11-15 during design finalization, V1 ships REST + SSE/polling; WS is deferred behind a paying-customer trigger (first customer whose use case demonstrably needs push, or a poll-rate bottleneck). The contract annex keeps WS message schemas as a reserved appendix so the later phase inherits decided semantics. This amends PRD §9.4 scope and PLANNING.md's WS references.

#### Alternative I: AEGIS security-audit skill in the build loadout

*   **Pros**: payments + multi-tenant isolation is prime audit territory; catches OWASP-class issues post-build.
*   **Cons**: operator explicitly declined it in ideation; adds a build-phase gate.
*   **Reason for Rejection**: operator decision, revisit before Phase 2 public launch if a security audit is wanted; recorded in PLANNING.md → Skill Loadout.

#### Alternative J: Other visual directions (`sentence-as-layout`, `type-only-statement`)

*   **Pros**: `sentence-as-layout` gives a strong poster hero for the landing; `type-only-statement` is the least work to build.
*   **Cons**: `sentence-as-layout` has no rule for dense tables, and most dashboard views are tables (feeds, api-keys, usage, admin, the billing invoice list); `type-only-statement` gives the 8 views no shared shape, so they would fall back to default rounded cards.
*   **Reason for Rejection**: neither carries the per-quote provenance band (Visual direction → Idea) across both the landing and the dashboard. Dealt alongside the chosen direction on 2026-11-15 (`.taste-skill/direction.json`).

--------------------------------------------------------------------------------

## Non-Functional Requirements

Critical-risk NFRs only. The risk register is the next section.

*   **Security & Privacy:**
    *   Money paths are the critical surface: webhook signature + Basic Auth verification, `provider_transaction_id` unique enforcement, single-writer transitions, environment-pinned `order_code`, integer minor units. Entitlement is granted only on backend-confirmed `paid`.
    *   Identity: Google `sub` anchor; OIDC claims verified (`iss`/`aud`/`exp`/`nonce`, `email_verified`); sessions are `Secure`/`HttpOnly`/`SameSite` cookies with CSRF protection and revocation.
    *   Tenant isolation asserted by test (cross-workspace 404/403); API keys hash-stored, shown once; secrets in env/secrets manager, never in frontend or logs; log-field allowlist (no prices/keys/tokens/credentials).
    *   Storage policy:
        *   The storage-policy test asserts that the live DB schema has no market-data tables or columns (control-plane allowlist plus market-data name denylist). Log sinks and off-host backups are covered by the runbooks, not by this test.
        *   Known wording gap: PLANNING.md's guardrail names "Postgres, backups, logs, or durable queues" and CONTRACT.md §11 says "in durable stores"; both say more than the test asserts. Reconciliation (CONTRACT.md is frozen): DEBT-013.
        *   No compliance claim may say the test covers more than the DB schema.
*   **Performance & Capacity:**
    *   Single-VPS ceilings documented, not promised: connection count is not expected to be the limit; egress is (~0.6-1.8 KB/s per stream → 500 concurrent streams ≈ 0.8-2.3 TB/month), the chosen VPS plan's bandwidth allowance is a Phase 1 purchase criterion; about 1,000 concurrent streams is the estimated limit (egress-bound, unmeasured until Phase 1).
    *   Quote path budget: poll → cache → serve is estimated at tens of ms (unmeasured); `age_ms.observation` is the customer-visible freshness truth. Deploy empties the RAM cache (by design); market-hours deploy cadence guidance in PLANNING.md → Deployment Strategy → Operations.
    *   Reconcile cron every 5-15 min is subject to SePay's transaction-query API limits, verified at sandbox cutover before the cadence is trusted; collector polling is bounded by feed-config validation (stale ≥ polling, TTL ≥ stale).
*   **Rollout & Rollback:**
    *   Contract annex first: no endpoint ships without it; /v1 is the only customer namespace; the SSE first event carries a protocol version; ingest messages carry a protocol version with an N-1 window so collector/core never need lockstep deploys.
    *   Environments: local compose → staging (separate compose project on the same VPS, a staging incident can contend with production for the host's resources; accepted at this scale, revisit at paying-customer scale) → production; sandbox `order_code` prefixes pinned per environment; one-way sandbox→production cutover checklist.
    *   Rollback = previous image tag via compose; cache-empty restart is correct behavior, not an incident; alert rules (heartbeat-absence, stale-while-open, webhook-failure) fire through the Telegram/Lark bot; restore drill for Postgres is a Phase 1 acceptance item.

--------------------------------------------------------------------------------

## Risks & Mitigations

Condensed from PLANNING.md → Risks & Mitigations (the full register, with likelihood and impact).

| Risk | Mitigation |
|---|---|
| No validated demand | Gate 0 demand artifact before Phase 0 spend; Alternatives A-C re-ruled on its result; OQ19 for work done before it |
| VietQR reconciliation fails (bank not SePay-compatible) | Phase 0 gate before build; fallback provider with a transaction-query API, or manual reconcile by operator staff |
| Webhook spoofing or replay | Signature plus Basic Auth, unique `provider_transaction_id`, idempotent processing, raw event audit |
| Payment after QR expiry, wrong amount, wrong reference | `needs_reconciliation` plus the 5-15 min cron over pending and expired-unreconciled orders; admin queue with AuditEvent; no auto-activation on mismatch |
| Webhook and cron both grant entitlement | Single-writer rule (Overview → Terms); idempotency suite covers the race |
| Standby account prices differ after failover | Never mix routes; `source_changed` and `route_generation`; per-feed metadata disclosed; no continuity promise |
| `mt5api` unsuitable (license, compatibility, timestamps) | Phase 0 evaluation gate; swappable adapter; alternatives MetaTrader5 package or vendor gateways |
| MT5 terminal writes market data to disk | Phase 0 audit; ephemeral or encrypted volumes; claim worded "no durable storage of payloads" |
| Distribution rights do not cover a use case | Written permission per feed in Phase 0 (OQ4); entitlement row reserves region, purpose, redistribution |
| Single VPS is a single point of failure | No SLA; backups, restart runbook, alerting, external status page, deploy-cadence guidance |
| All revenue through one bank account on SePay | Business account and fallback receiving provider decided before Phase 2 (OQ15) |
| Customers think one QR works in every app | Channel-specific QR or deeplink (PRD PAY-01); compatibility copy at checkout |
| Stream count outgrows one VPS (estimated about 1,000 concurrent streams, egress-bound) | VPS bandwidth allowance is a Phase 1 purchase criterion; Docker keeps the core portable (Non-Functional Requirements → Performance & Capacity) |
| A hijacked dashboard session mints stream tokens | CSRF protection on session calls; single-use 300 s tokens; 5 concurrent sessions per workspace; sessions revocable |
| Terminal fleet work exceeds one operator | Operations table reviewed monthly; feeds added only when demand pays for them |

--------------------------------------------------------------------------------

## Detailed Implementation Plan

The list below is the plan as drafted for a monorepo: what each file is for. It is intent, not status: "(Create)" means the plan creates it, and much of it already exists, some under other paths. Current status per item is the Plan-vs-repo reconciliation table after the list. Item notes may carry supplementary built-state observations; the reconciliation table is authoritative where they disagree. Everything is Phase 1 scope unless a phase is named; Phase 0a and 0 produce no production code except the Gate 0 page. Paths are repo-root relative. Phase numbers are product phases (Overview → Terms).

Build order within the plan (each step leaves the tree buildable, CI gate per item 5): contract annex (frozen) → migrations/models → config → ingest → cache → auth/tenancy/apikeys/authz → catalog/quotes/status → billing (plans, intent, sepay, reconcile, invoice) → streamtoken/SSE → usage/metrics/alerts → dashboard (build Phase 5) → ops runbooks and backups. Exact task sequencing is decided at plan time per phase (`/paul-plan`, ROADMAP); this list is the dependency order of the core build stages, not a schedule — supporting items attach to their consumers.

### Target Files to Create/Modify

#### Shared / repo root

1.  `CONTRACT.md` (Modify), **first deliverable.** v0.1.0 contract, frozen: reviewed 2026-11-16 by the operator (CONTRACT.md header); pending wording amendments are tracked as DEBT-013 and DEBT-017 — the file is never regenerated. The contract annex: error envelope + code vocabulary + HTTP mapping + partial-success rules; pagination + page-size caps + max-symbols guard; rate-limit contract (429 body, `Retry-After`, `X-RateLimit-*`, per-plan); SSE stream contract (event format, subscribe semantics, keep-alive, reconnect + no-replay, one slow-consumer behavior, protocol version in the first event) with WS schemas kept as a reserved appendix; stream-token TTL/single-use/session caps; unified status schema (quote payload, status endpoint, SSE events); per-endpoint response examples; closed payment/subscription transition tables; metric definitions (name, type, labels, cardinality cap); alert definitions; admin routes; `age_ms: {observation, source_time}` naming. Every endpoint implements it; that owner review preceded endpoint code.
2.  `.gitignore` (Create), node_modules, dist/build, .env*, collector/venv, MT5 terminal data dirs; `.paul/` and `.taste-skill/` stay tracked (design evidence).
3.  `docker-compose.yml` (Create), dev: core-api, postgres:16, dashboard dev, collector-sim (mock feed), optional webhook tunnel (ngrok, `profiles: ["tunnel"]` — decided in the built compose).
4.  `ops/compose/docker-compose.prod.yml` (Create), prod: core-api, postgres (volume + backup mounts), dashboard (SSR/static), caddy TLS, alert-bot sidecar.
5.  `.github/workflows/ci.yml` (Create), four component jobs (build/test/lint/typecheck) with `hashFiles` existence guards, plus always-on compose-validate and docs-gate jobs; runs storage-policy test + billing idempotency suite on every PR; coverage gate ≥ 80% on the ten packages CI enforces (billing, auth, authz, entitlement, quotes, ingest, usage, ratelimit, catalog, marketdata).

#### Gate 0

6.  `gate0/index.html` (Create), priced landing page + presale capture (static, deployable anywhere); the demand-artifact capture. Capture mechanism per `.paul/DECISIONS.md` D-005: copy-to-clipboard + prefilled mailto draft, no form endpoint, no third-party form service; commitments reconcile manually into `gate0/GATE0-TRACKER.csv`. All displayed figures are product facts only (G5); the built page's open copy-deck and accessibility deviations are tracked as DEBT-016 (copy deck) and DEBT-015 (ticker accessibility).

#### Go core (`go-core/`)

7.  `go-core/go.mod` (Create), module `pricehub/core`; deps: SSE support via net/http, OIDC lib (`golang.org/x/oauth2`, already resolved in go.mod), pgx, migration tool (`github.com/golang-migrate/migrate/v4`, pinned in go.mod).
8.  `go-core/cmd/core/main.go` (Create), entrypoint/wiring, graceful shutdown, readiness rules (cache-empty restart is ready-but-unavailable-per-feed, per PLANNING.md → Deployment Strategy → Operations).
9.  `go-core/cmd/reconcile/main.go` (Create), reconcile cron binary: pendings + expired-unreconciled sweep, 5-minute cadence (pinned within the 5-15 min window recorded in `.paul/PLANNING.md` and DEBT-011), single-writer with webhook path; scheduled as a `reconcile` service in both compose files (same image, its own entrypoint — no host cron).
10. `go-core/internal/config/config.go` (Create), env config (built: global QuoteTTL/QuoteStale/SSE knobs); the versioned feed-config schema with cross-field validation (stale ≥ polling, TTL ≥ stale) lives in the collector (`collector/collector/config.py`), validated per-feed artifact (`collector/config/feed-001.yaml`); a Go-side per-feed schema waits for gate-04 (`ops/phase0/gate-04-symbols.md`, OQ12).
11. `go-core/internal/ingest/server.go` (Create), versioned ingest endpoint: HTTPS `POST /ingest/v1/batch` with a shared-secret header (option history: PLANNING.md → Tech Stack → Research Needed; current status: reconciliation table), correlation-ID propagation, N-1 window.
12. `go-core/internal/quotes/cache.go` (Create), RAM cache: TTL, per-feed stale thresholds, snapshot store, empty-on-restart semantics.
13. `go-core/internal/catalog/api.go` (Create), `GET /v1/providers|feeds|instruments`, entitlement-filtered, metadata verified-vs-unknown attribute exposed.
14. `go-core/internal/quotes/api.go` (Create), `GET /v1/quotes/latest` (multi-symbol, max-symbols guard, partial-success errors).
15. `go-core/internal/health/ready.go` (Create), readiness rules per component: core is ready-but-unavailable-per-feed after a cache-empty restart; collector liveness = heartbeat only.
16. `go-core/internal/status/api.go` (Create), `GET /v1/feeds/{id}/status` on the unified status schema.
17. `go-core/internal/streamtoken/service.go` (Create), token mint/validate; TTL, single-use, per-workspace session caps per contract annex.
18. `go-core/internal/sse/stream.go` (Create), SSE stream endpoint: event format + subscribe semantics, keep-alive, reconnect (no replay), bounded per-client buffer with one slow-consumer behavior, `source_changed` before new-route quotes.
19. `go-core/internal/auth/oidc.go` (Create), Google OIDC (PKCE, minimal scopes, claim verification, `email_verified`), session cookies (Secure/HttpOnly/SameSite), CSRF, re-auth hook.
20. `go-core/internal/authz/roles.go` (Create), five customer roles (Owner / Admin / Developer / Billing Admin / Read Only, per PLANNING.md → Data Model); billing vs API-key permission separation; server-side checks on every billing/admin action. The customer "Admin" role manages members and keys; it does not reach the operator admin view (OQ18 default). Built caveat: the admin-plane check is the provisional `tenants.AnyAdminRole` (self-commented "provisional staff check; reserved per OQ18") — every signup provisions an Owner membership, so it currently gates nothing; the operator-staff gate is owed before the admin plane is exposed (row 30; Phase 5 security-review input).
21. `go-core/internal/apikeys/service.go` (Create), create (secret shown once), hash storage, revoke, label/last_used_at/scopes; the V1 scope is the single value `quotes:read` (hardcoded in built `apikeys/models.go`) — no scope system is planned.
22. `go-core/internal/tenancy/models.go` + `go-core/migrations/` (Create), User/Workspace/Membership/Project models + SQL migrations for all control-plane entities (Plan/PlanVersion/Subscription/Entitlement{feed,capability,region}/PaymentIntent/PaymentEvent+UnmatchedTransaction/AuditEvent/Invoice/UsageCounter/RouteState/RouteChangeEvent). Provider/Feed/InstrumentMapping have no registry tables (D-014: none before gate-01, `ops/phase0/gate-01-providers.md`). The built catalog has no static in-code table either — it sources feeds from `route_states` (migration 0006) via the entitlement resolver, derives providers from feed-id prefixes, and serves instruments from the live cache; D-014's "static in-code table" wording is superseded by this mechanism, the no-registry-tables ruling is not.
23. `go-core/internal/billing/plans.go` (Create), plan catalog + immutable plan_versions.
24. `go-core/internal/billing/intent.go` (Create), PaymentIntent lifecycle implementing the closed transition tables (from-state, event, guard, to-state, side-effects, actor).
25. `go-core/internal/billing/sepay.go` (Create), QR render-URL composition (bank fields → SePay/vietqr render URL per `docs/qr.md`, no bespoke VietQR EMVCo encoder) + webhook handler (Basic Auth + signature verify, amount match in minor units, `provider_transaction_id` uniqueness on PaymentEvent, ack-then-async within 30 s, single-writer, env-pinned order_code).
26. `go-core/internal/billing/reconcile.go` (Create), reconciliation: 5-15 min sweep of pendings **and expired-unreconciled** orders within provider query window; `needs_reconciliation` intake incl. UnmatchedTransaction; admin-resolution edges.
27. `go-core/internal/billing/invoice.go` (Create), Invoice skeleton + sequential numbering (e-invoice fields nullable until Phase 2).
28. `go-core/internal/audit/service.go` (Create), AuditEvent write path (mandatory on manual reconcile, key create/revoke, role change, entitlement grant/revoke).
29. `go-core/internal/usage/counter.go` (Create), UsageCounter per key per period, for display only: V1 has no period call quota (OQ7). The per-plan rate limit lives in `internal/ratelimit/`.
30. `go-core/internal/admin/api.go` (Create), admin reconcile queue + feed health routes (elevated role, AuditEvent on every action).
31. `go-core/internal/metrics/metrics.go` (Create), metric table implementation (types/labels/cardinality caps), `/metrics` on the internal plane.
32. `go-core/internal/alerts/bot.go` (Create), dispatch for the seven frozen CONTRACT.md §13 alert definitions — heartbeat-absence, stale-while-session-open, webhook-failure, webhook-ack-timeout, cache-empty-at-market-open, reconcile-backlog, disk-usage. Signal emission starts in Phase 1 and channel wiring is Phase 6, both per §13; the sidecar that consumes the signals is item 63.
33. `go-core/internal/storage/policy_test.go` (Create), storage-policy test: asserts the no-market-data invariant over the live DB schema (control-plane allowlist + market-data name denylist); log sinks and backup paths are runbook-owned, outside this test's reach.
34. `go-core/internal/tenancy/models_test.go` + `go-core/internal/billing/sepay_test.go` + `go-core/internal/billing/reconcile_test.go` (Create), tenant-isolation asserts (cross-workspace 404/403) + billing idempotency suite: duplicate/replay/out-of-order/wrong-amount/expired-but-paid/webhook-vs-cron race; the transition states left unexercised in V1 are the `reserved`-state transitions of the CONTRACT.md §9 closed payment/subscription transition tables.

#### Collector (`collector/`)

35. `collector/pyproject.toml` (Create), Python package (built: pins `pyyaml` only — `mt5api` is added after the gate-04 evaluation (`ops/phase0/gate-04-symbols.md`), MockAdapter stands in until then).
36. `collector/collector/adapter.py` (Create), mt5api behind an adapter interface (Phase 0 dependency gate).
37. `collector/collector/transport.py` (Create), outbound client to core: TLS, versioned messages, retry/backoff, poll-batch correlation IDs.
38. `collector/collector/poller.py` (Create), per-feed polling loop: snapshot + `observed_at` stamping, heartbeat, route-event emission with reason codes.
39. `collector/collector/config.py` (Create), consumes the versioned feed-config schema (validated artifact).
40. `collector/collector/main.py` (Create), supervised entrypoint (auto-restart service), graceful reconnect/backoff.
41. `collector/tests/test_config.py` + `collector/tests/test_transport.py` + `collector/tests/test_poller.py` + `collector/tests/test_main.py` (Create), unit tests incl. mock-feed simulation (config cross-field validation, transport auth/retry, poller batch shape, supervised-main restart).

#### Dashboard (`dashboard/`)

42. `dashboard/package.json` + `next.config.mjs` + `tailwind.config.ts` (Create), Next.js app shell; implements the chosen direction (Visual direction). Token source: the root `design-tokens.json` (W3C DTCG), which `tailwind.config.ts` mirrors.
43. `dashboard/src/app/layout.tsx` + `dashboard/src/i18n/` (Create), vi/en dictionaries from day one (default vi, OQ11 — OQ11 decides the default locale, not whether English exists; removing English would take a separate ruling). The en dictionaries cost only their two files and no code paths; they are deleted under such a ruling.
44. `dashboard/src/app/(auth)/login/page.tsx` (Create), Google login + ToS/privacy consent gate: click-through consent at first login, recorded per user (new migration adds `accepted_tos_version` + `accepted_tos_at` to users); ToS/privacy copy served from dashboard static pages, wording per DEBT-018 (the gate is product-Phase 1 per CUJ1; DEBT-006's Phase 2 scheduling is superseded); VN-only enforcement point (OQ16 decides where it is enforced; this page is one candidate, undecided).
45. `dashboard/src/app/(app)/page.tsx` (Create), Overview: subscription/entitlement status + quickstart + playground sub-view (live stream via a session-minted stream token; Dashboard screens → Playground). The playground is the OQ17 trial surface for active accounts; the collector-sim demo feed for expired accounts remains the operator option OQ17 records separately.
46. `dashboard/src/app/(app)/feeds/page.tsx` (Create), catalog: the feed is the purchasable catalog unit (Terms), symbols per feed, live status, metadata verified-vs-unknown attribute. The feeds view explains route generation inline (below) and in a glossary panel on the same view (the disclosure map's glossary row):
    *   `route_generation` increments by 1 when the feed's source **instance** changes, a new MT5 account instance serving the feed, same-machine failover included
    *   `operator_reset` is the epoch jump
    *   ruling: D-012 (`.paul/DECISIONS.md`)
47. `dashboard/src/app/(app)/projects/page.tsx` (Create), keys: create/revoke (labeled), secret shown once.
48. `dashboard/src/app/(app)/usage/page.tsx` (Create), calls per key this period and last period, the plan's rate limit, and 429 counts (OQ7: no period quota). CONTRACT.md §14 (frozen) returns current-period counters + `rate_limit` only; the last-period and 429-count fields are the DEBT-017(b) amendment — until it lands, the view renders what §14 returns.
49. `dashboard/src/app/(app)/billing/page.tsx` (Create), plans, checkout (QR + amount + order code + countdown + 3-5 s status polling), invoices, subscription + renewal countdown + manual-renewal checkout.
50. `dashboard/src/app/(app)/settings/page.tsx` (Create), members/roles, locale toggle, account deletion. No "disconnect Google": Google is the only login method. Deletion is blocked while a subscription is `active` or `past_due` (the page states this and links to billing); invoices are retained per the PRD financial-records rule (PAY-09); OQ10 governs e-invoice compliance and numbering, not retention.
51. `dashboard/src/app/(app)/admin/page.tsx` (Create), reconcile queue + feed health (role-conditional nav, staff-vs-tenant per OQ18).
52. `dashboard/src/lib/api.ts` (Create), typed client per CONTRACT.md (error envelope, rate-limit headers, pagination). Screen evidence for items 44-51: `.paul/design/opendesign/dashboard/<view>.html` (item 47's page is the evidence view `api-keys.html`).
53. `dashboard/src/lib/format.ts` (Create), decimal-string price formatting, age display, vi/en number/date formatting; no float math on prices.

#### Ops

54. `ops/caddy/Caddyfile` (Create), TLS termination; internal/admin planes not exposed publicly.
55. `ops/backup/backup.sh` + `restore.sh` (Create), nightly `pg_dump` to off-host object storage via restic, 30+ day retention (bucket/provider is operator infrastructure, decided at deploy); restore drill script (Phase 1 acceptance).
56. `ops/runbooks/3am-runbook.md` (Create), silent-feed scenario: heartbeat timeout → status transition, stale-while-session-open alert, first dashboard/metric to check, watchdog behavior (collector auto-restart, compose restart policy).
57. `ops/runbooks/reconcile-runbook.md` (Create), `needs_reconciliation` handling incl. manual refund transfer procedure (interim rule until OQ9 is resolved: refunds are manual, per-case operator transfers recorded on the reconcile queue, the runbook documents this interim path).
58. `ops/sepay-cutover.md` (Create), one-way sandbox→production cutover checklist (env-pinned order codes, transaction-ID environment check).
59. `ops/status/README.md` (Create), externally hosted status-page setup + incident-notification content (never on the failing VPS).

#### Post-Phase-1 and deferred builds

60. `README.md` (Modify), after Phase 1 code is implemented, re-run `/egm-bootstrap` (contract-README generator) and `/egm-resolve` (applies review findings) so code-grounded contracts replace the planning-stage ones; `/seed graduate` (SEED's graduation step) later re-synthesizes it as the graduation brief.

61. `dashboard/tests/fixtures/workspace.json` (Create), the fixture and variants with precomputed expected answers (Dashboard screens → Fixture).
62. `dashboard/tests/known-totals.spec.ts` (Create), the build Phase 5 Playwright test: known totals per view and variant, pressed and disabled states, the `muted` 24px rule.
63. `ops/alert-bot/` (Create), the alert sidecar the prod compose builds — the compose references this build context under `profiles: ["alerts"]`, so the first profile-scoped build fails until the directory exists: a Go binary mapping the seven §13 alert definitions to Telegram dispatch (ruling D-020: Telegram first, a Lark adapter slots behind the same dispatch interface when needed; §13 fixes condition → severity → first response and sets channel wiring at Phase 6), consuming the Phase 1 signals that core and the collector emit. Profile-scoped: the default stack builds without it.

### Plan-vs-repo reconciliation (2026-11-17)

Status of the plan against the repo (bare paths in the go-core rows resolve under `go-core/internal/` unless written in full). Rows appear in item order.

| Item | Planned path | Actual path | Status |
|---|---|---|---|
| 9 | `go-core/cmd/reconcile/main.go` | functions in `billing/reconcile.go` (`SweepExpired`, `ListReconcileQueue`) | cron wiring not built: DEBT-011 (ROADMAP 03-03 marks it done; the debt row corrects that); fix location decided 2026-11-17 — `reconcile` compose service (item 9), 5-min cadence |
| 10 | `internal/config/config.go` (feed-config schema) | `internal/config/config.go` (env-only) + `collector/collector/config.py` (schema + cross-field validation) | partially built: the Go side is env-only; the versioned per-feed schema and its validation live in the collector (Go-side per-feed schema waits for gate-04, OQ12) |
| 11 | `ingest/server.go` | `ingest/server.go`, `ingest/routes.go` | built |
| 13 | `catalog/api.go` | `catalog/handlers.go` | partially built: routes + entitlement filter built; the metadata verified-vs-unknown attribute is not exposed yet (Phase 1 remainder) |
| 14 | `quotes/api.go` | `marketdata/handlers.go` | built, other path |
| 15 | `health/ready.go` | `health/health.go` | built, renamed |
| 16 | `status/api.go` | `marketdata/handlers.go` (§7 status endpoint) | built, other path |
| 18 | `sse/stream.go` | `sse/handler.go` | built, renamed |
| 20 | `authz/roles.go` | `authz/roles.go`, `tenancy/models.go` | built, renamed: the fifth role is `viewer` in code (migration 0002 CHECK) — the plan's "Read Only"; admin-plane staff check provisional (row 30) |
| 21 | `apikeys/service.go` | `apikeys/api.go`, `apikeys/middleware.go`, `apikeys/models.go` | built, split; V1 scope is the single value `quotes:read` (hardcoded in models.go) |
| 22 | `tenancy/models.go` + `migrations/` | `tenancy/models.go`, `go-core/migrations/0001-0007` | partially built: control-plane entities migrated; no Provider/Feed/InstrumentMapping tables (D-014); built catalog reads `route_states` + entitlement resolver, not a static table (D-014's static wording superseded by the build) |
| 24 | `billing/intent.go` | `billing/machine.go` (lifecycle edges, CAS, event recording) + `billing/intent.go` (query layer) | built, split |
| 25 | `billing/sepay.go` | `billing/sepay.go`, `billing/machine.go` | partially built: webhook handler with Basic Auth + idempotent machine path; the webhook processes synchronously and acks after processing (item 25 mandates ack-then-async within 30 s — rework owed); QR returns a `QRData` payload (no render-URL composition, checkout route unmounted — sandbox-harness caller only); webhook signature verification is not computed (CONTRACT §9 P2 "signature OK" guard partially implemented) |
| 27 | `billing/invoice.go` | `billing/reconcile.go` (`CreateInvoiceForIntent`, `InvoiceForIntent`) | logic built, file not |
| 28 | `audit/service.go` | `billing/machine.go` (`writeAudit`) + `billing/admin.go` | partially built: billing slice only; key create/revoke, role change and entitlement grant/revoke triggers item 28 mandates are unbuilt and owed in Phase 1 with items 21/47/50 (G4 audit trail) |
| 30 | `admin/api.go` | `billing/admin.go` | partially built: reconcile-queue, `payments/{id}/resolve` and invoice routes behind the provisional `AnyAdminRole` staff check (every signup is an Owner — it gates nothing yet; the OQ18 operator-staff gate is owed before exposure); the §10 feed-health, `route-reset` and `payments/{id}/refund` routes are unbuilt — the first two will need only RouteState/status (no item 31 dependency), refund is 403-reserved pending OQ9 |
| 31 | `metrics/metrics.go` | none | not built |
| 32 | `alerts/bot.go` | none | not built; sidecar spec is item 63 (`ops/alert-bot/` does not exist — first `--profile alerts` build fails until item 63 is implemented) |
| 34 | `tenancy/models_test.go`, `billing/sepay_test.go`, `billing/reconcile_test.go` | `tenancy/integration_test.go`, `apikeys/integration_test.go` (cross-workspace asserts) and billing tests under other names | built, renamed |
| 42-53 | `dashboard/` | `dashboard/Dockerfile` only | not built (build Phase 5) |
| 55-59 | `ops/backup/`, `ops/runbooks/`, `ops/sepay-cutover.md`, `ops/status/` | `ops/` holds `caddy/`, `compose/`, `phase0/` | not built |

Items not in the table exist at their planned path (checked 2026-11-17), except items 61-62 (dashboard tests, build Phase 5) and item 63 (the alert sidecar); item 60's README regeneration waits for Phase 1.

Built outside the plan: `go-core/migrations.go`, `go-core/Dockerfile`, `billing/e2e_sandbox.go`, `entitlement/middleware.go`, `ratelimit/limiter.go`, `httpx/`, `billing/machine.go`, `billing/admin.go`, `tenancy/api.go`, `streamtoken/api.go` (mint route; built during build Phases 2-4), `auth/jwt.go`, `auth/csrf.go`, `auth/session.go`, `apikeys/enricher.go`; `collector/config/feed-001.yaml` (the validated feed-config artifact items 10 and 39 consume); the repo-root `collector-sim/` stub; `ops/phase0/` gate docs; `gate0/README.md`; `collector/tests/test_e2e_quote_flow.py`; and the per-package test suites (auth, authz, apikeys, catalog, entitlement, ingest, marketdata, quotes, ratelimit, sse, streamtoken, usage); `gate0/GATE0-TRACKER.csv` (item 6's commitments ledger); repo-root `design-tokens.json` (item 42's token source); `go-core/go.sum`.

### Verification Plan

*   **Build:** `go build ./...` (core), `npm run build` (dashboard), `pip install -e .` (collector — the mechanism CI runs; `python -m build` when a distributable artifact is needed).
*   **Unit/Integration:** `go test ./...` with coverage profile, **≥ 80% coverage gate per item 5 (ten packages)**; `pytest` (collector); the billing idempotency suite (item 34) and the storage-policy test run on every PR via CI. DB-backed tests — the storage-policy test, the billing idempotency suite, `tenancy/integration_test.go` — need `TEST_POSTGRES_DSN` set or they skip silently: a local green run without it is not a gate pass (CI sets the DSN).
*   **Static analysis:** `golangci-lint` (CI-pinned via golangci-lint-action@v6; install locally to run gates), `eslint` + `tsc --noEmit` (dashboard, build Phase 5), `ruff check`.
*   **E2E (sandbox):** scripted flow against staging (needs operator SePay sandbox credentials — DEBT-009). Owning artifact per group: checkout → sandbox payment → webhook → entitlement, plus the late/duplicate/wrong-amount cases — `go-core/internal/billing/e2e_sandbox.go`; signup → key → first quote and stream reconnect (no replay) against the SSE endpoint — a sandbox harness in the same pattern as `e2e_sandbox.go`, created by the Phase 1 plans' E2E task.
*   **Manual drills:** Postgres restore drill; 3 AM runbook tabletop; SePay cutover checklist execution; failover drill (kill primary → `source_changed` + no Bid/Ask mixing) on the gate-03 primary+standby terminal setup — the drill procedure is owed with `ops/phase0/gate-03-standby.md` (draft: rulings pending, no drill steps yet).
*   **Rendered-surface gates (design evidence).** Gates run against the production build — dashboard: `npm run build` then serve; landing: the static `gate0/index.html` served as built — not the dev server or the mockups. They need Node 22 and Chrome on the gate host; a gate that cannot start a browser fails rather than skipping. Each gate owns one claim:
    *   `lint.mjs` (design-taste kit): static rules for the direction.
    *   `inspect.mjs` (design-taste kit): viewport audit (widths in px). Landing at 1440, 768 and 390; dashboard at 1440 and 768.
    *   `verify_responsive.mjs` (ux-ui kit): no horizontal overflow. Landing from 280 to 951; dashboard from 360 to 951, plus the billing checkout composition at 360.
    *   `verify_states.mjs`, `verify_keyboard.mjs`, `axe_audit.mjs` (ux-ui kit): contrast per state, keyboard operation, accessible names and ARIA. Pressed and disabled states: the build Phase 5 Playwright test.
    *   `validate_contrast.py` (ux-ui kit): WCAG AA at the normal-text threshold for every pair in the color-roles table except `muted` on `surface`, which is declared large-text only (3:1). The 24px minimum for `muted` text is asserted by the build Phase 5 Playwright test (computed font size of every `muted` text node).
    *   `validate_tokens.py`, `lint_hardcodes.py` (ux-ui kit): token use, no hardcoded values.
    *   Known-totals check (build Phase 5 Playwright test, per `dashboard-design` qa.md; DEBT-012(c)): the fixture figures and problem labels appear on each view.

    Every FAIL is fixed before a surface is called passing (an exception is a recorded decision that changes the rule, not a defense); every WARN is fixed or defended in one sentence recorded in the gate's report output (e.g. `.taste-skill/inspect/report.json`). History and the pending re-runs (the 2026-11-15 landing run had 9 FAIL and 6 WARN; the dashboard inspect gate has not run): DEBT-012.
*   **Guardrail metrics (as revised 2026-11-17, see Revision history):** `needs_reconciliation` < 5% of the month's payment orders; zero duplicate-induced state changes — every duplicate webhook is received, verified and acked as an idempotent no-op (the idempotency suite covers the duplicate, replay and race cases); zero market-data tables or columns in the DB schema (the storage-policy test asserts it). **Secondary metrics:** poll-success ≥ 99%; payment-conversion tracked from checkout created to `paid`. Wire-level definitions live in the CONTRACT.md annex for the metrics it defines (poll-success §12, `needs_reconciliation` §9/§10, the storage invariant §11); payment-conversion's definition and planning-stage rationale live in PLANNING.md → Success Metrics.
*   **Metrics verification:** the poll-success definition (attempt/success/failure taxonomy + session calendar) implemented per contract annex before any §13 collector alert is enabled or acted on. The parenthetical in CONTRACT.md §12 (Metric definitions) that calls poll success "the internal metric the landing quotes" is stale — the landing quotes no metric (G5); the wording fix is tracked as DEBT-013(d) and DEBT-017(c) — one fix, discharge both rows.

--------------------------------------------------------------------------------

## Revision history

*   2026-11-15: approved by the operator.
*   2026-11-17: dashboard screen evidence (D4); D5 review fixes across Overview (Terms, Built today), Goals, Open Questions (OQ18 default, OQ19, OQ20), CUJs 2-4 and 6, Components, Visual direction, Dashboard screens, Disclosure map, Alternatives (deferred and rejected groups incl. Alternative J), Risks & Mitigations (new), the reconciliation table and the Verification Plan. Operator approval of this revision is pending.
*   2026-11-17 (D6 readiness review, rounds 1-3): Detailed Plan corrections — reconciliation rows 9/10/13/22/24/25/28/30/32 + item-order rule, item 63 alert sidecar (Telegram-first per D-020), freeze date per CONTRACT.md header, §12 pointer, catalog mechanism supersession (`route_states`), build order (dependency), consent-gate decision (item 44), reconcile compose scheduling (item 9), usage-field DEBT-017(b) pointer (item 48), scopes pinned to `quotes:read` (item 21), backup tooling (item 55), gate-script attributions, guardrail metrics reworded (duplicate-state-change target, payment-orders denominator).
