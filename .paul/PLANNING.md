---
description: "Multi-broker market data API on MetaTrader 5 with Google-login dashboard and Vietnam-native payments"
type: Planning
about: "pricehub"
project_type: "application"
seed_version: "1.0.0"
seed_source: "https://chrisai.cv/skool"
---

# pricehub

> Building a normalized multi-broker market data API (REST + SSE; WebSocket deferred behind a paying-customer trigger) over company-operated MetaTrader 5 terminals for Vietnamese fintech developers and businesses — one schema for many brokers, a Google-login dashboard, and Vietnam-native payments (VietQR/MoMo/ZaloPay).

**Created:** 2026-11-15
**Revised:** 2026-11-15 — EGM Goldfish resolve applied (21 fixes; report: `.paul/design/reviews/pricehub/goldfish_review_report.md`); same day — WS→SSE amendment per design-spec ruling (WebSocket deferred behind a paying-customer trigger; spec: `.paul/design/specs/pricehub.md`); same day — **OQ7/OQ8/OQ17 resolved** (flat ~$30/mo all-feeds plan, 7-day trial, zero-grace trial expiry + 72-h payer renewal window, call-counter metering; Design Decision #15)
**Type:** Application
**Stack:** Go (core API/stream gateway) · Python + mt5api (Windows collector) · TypeScript/Next.js (dashboard) · PostgreSQL (control plane only) · in-process RAM quote cache · Docker Compose on Vietnam-region VPS
**Skill Loadout:** PAUL (managed build) · ui-ux-pro-max (optional, frontend phases) · AEGIS declined by user decision
**Quality Gates:** test coverage on billing/auth paths · per-phase security scan · storage-policy verification (no market data persisted) · webhook idempotency tests · contract annex reviewed before endpoint code

---

## Problem Statement

Developers and businesses that need market prices (dashboards, apps, alerts) must either negotiate data access with each broker separately or run their own MT5 terminals per broker — each with its own symbols, metadata quirks, session rules, and failure modes. pricehub operates the terminals once and exposes every feed through one versioned API, with explicit provenance (provider, feed, route, timestamps, age) so customers know exactly what they're getting.

**Scope of "unified" (decided):** schema normalization + failover *within* one feed's account pool. No cross-broker price mixing, no composite/best bid-offer feed in V1. The purchasable unit is a **feed** (one provider, one MT5 server, one account pool) — all customer-facing copy must present feed-as-product, never broker-as-product.

### Who Has This Problem?

- Fintech/SaaS developers needing prices for dashboards, apps, or alerting (primary).
- Businesses wanting multi-broker integration without operating MT5 infrastructure (secondary).
- Workspace admins / billing owners managing keys, plans, and invoices (supporting).

### What Is the Problem?

- Integrating a single broker's MT5 feed means running Windows terminals, handling reconnects, mapping symbols, and managing account failover — per broker.
- Vietnamese payment rails (VietQR/bank transfer, MoMo/ZaloPay) are poorly served by global billing stacks; subscription activation needs server-verified payment confirmation.
- Existing market-data APIs don't expose broker-level provenance or operate on VN payment rails.

### Why Is It Painful?

- **User impact:** days-to-weeks of integration work per broker; brittle homegrown failover; no clear data freshness signals.
- **Business impact:** for the operator — one operation, many customers; recurring revenue in VND with automated entitlement.

### Evidence

| Source | Finding |
|--------|---------|
| docs/prd.md v1.3 | Product framing, target users, and broker feed candidates (GTC, Markets4you, Exness, Vantage, RoboForex) come from the company's own operator position |
| 🔶 **Assumption** | Demand exists among VN fintech devs — no customer discovery interviews recorded yet; **Gate 0 demand artifact (Phase 0a) must produce evidence before Phase 0 spend** |
| 🔶 **Assumption** | Company holds broker accounts + distribution rights permitting API redistribution — operator-asserted as settled; documented per feed in Phase 0 as a formality (PRD §10.4) |

### Target Users

| Persona | Context | Primary Goal | Key Pain Point |
|---------|---------|--------------|----------------|
| Fintech developer (primary) | Builds dashboards/apps; comfortable with REST/WebSocket | Get XAUUSD/BTCUSD quotes from specific brokers via one API | Per-broker MT5 integration cost; unclear data provenance |
| Business integrating multi-broker | Small team, needs contract schema stability | Subscribe to several feeds with one schema and one bill | Broker account ops, failover, symbol mapping |
| Owner / Billing Admin | Manages workspace spending | Buy plans via bank transfer/QR, get invoices | Global billing stacks don't fit VN rails |

---

## Success Metrics

### Primary Metric

**Activation** — signup → first successful authenticated API call.
- **Current:** none — new capability
- **Target:** < 10 minutes for 60% of new signups in month 1
- **Measured:** server-side event log (auth, key creation, first 200 on data endpoint), reviewed weekly; no quote payloads logged
- **Precondition (resolved 2026-11-15):** the metric **stands** — OQ7 resolved to a 7-day live-data trial, so the first authenticated call fits inside 10 minutes. Metric-definition note (review): multi-account trial churn inflates the signup denominator — document the noise in the metric definition rather than building anti-abuse machinery before a real abuser exists.

### Secondary Metrics

- Poll success rate per feed: target ≥ 99% while market open (internal target, **not** a customer SLA). **Definition required before collector code** (contract annex): one poll attempt = one snapshot read per feed account; success = snapshot retrieved with valid bid/ask within the polling window; failure taxonomy (terminal logged out / symbol missing / broker maintenance / collector–core link down); market-open determined by a per-broker session calendar stored on the Feed entity config — never inferred from tick absence.
- Payment conversion: checkout created → paid, per channel (VietQR first)
- Feed catalog breadth: feeds live out of the 4–5 broker candidates

### Guardrail Metrics

- `needs_reconciliation` rate < 5% of payments monthly
- Zero market-data payloads in Postgres, backups, logs, or durable queues (automated storage-policy test — see the precise invariant wording in Data Model Notes)
- Webhook duplicate-processing incidents: zero (unique `provider_transaction_id` enforcement on PaymentEvent + UnmatchedTransaction intake)

---

## Tech Stack

| Layer | Choice | Rationale |
|-------|--------|-----------|
| Collector (Windows) | Python + `mt5api` | mt5api is Python-first; runs beside MT5 terminal on Windows VPS (VN region); lowest-cost Phase 0 evaluation path |
| Core API (Linux) | Go | Team skill (Go + TS chosen); strong concurrency for REST + many concurrent stream sessions (SSE; WS deferred); single static binary deploys cleanly via Docker |
| Dashboard | TypeScript / Next.js + Tailwind + shadcn/ui | Team skill; vi/en i18n from day one; fast to iterate the 8-view admin/dashboard surface |
| Database | PostgreSQL (self-hosted, Docker) | Control-plane/billing data only — low volume; self-hosted fits VPS-first deployment; **never** stores market data payloads |
| Cache | In-process RAM (TTL 30 s starting value, per-feed configurable) | PRD storage policy: no durable market data, no persistence-enabled Redis/queue; empty cache on restart is correct behavior |
| Deployment | Docker Compose on Vietnam-region VPS | User decision: VN VPS first, scale global later; same-provider pattern as MT5 Windows VPS; no k8s at MVP scale |

**Why this stack:** the stack is forced into three pieces by the product itself — MT5 only runs on Windows (collector), the public API needs cheap high fan-out (Go), and the dashboard is a CRUD+i18n surface (Next.js). Each piece uses what it's best at and what the team knows.

### Research Needed

- `mt5api`: license terms, MT5 build compatibility, reconnect behavior, timestamp fidelity, quote polling interval limits (Phase 0 gate; PRD DATA-03 — not a hard dependency)
- SSE stream implementation choice (Go `net/http` native SSE vs a small streaming helper) + bounded-queue slow-consumer policy (one behavior — coalesce **or** disconnect — decided in the contract annex, not left to the implementer)
- Collector→core transport: outbound gRPC vs WSS with shared secret / mTLS (outbound-only, per DATA-03) — **must carry a protocol-version field with a declared N-1 compatibility window regardless of transport choice**, so collector and core never require lockstep deploys
- SePay sandbox behavior vs production (webhook timing, signature, reconciliation API)

---

## Data Model

Control plane only. **Market data payloads live nowhere durable** — RAM cache with short TTL, gone on restart.

### Entities

| Entity | Key Fields | Relationships |
|--------|-----------|---------------|
| User | id, google_sub (unique), email, email_verified, locale | has many Memberships |
| Workspace (tenant) | id, name | has many Memberships, Projects, ApiKeys, Subscriptions, PaymentIntents |
| Membership | workspace_id, user_id, role (`Owner`/`Admin`/`Developer`/`Billing Admin`/`Read Only`) | belongs to User + Workspace |
| Project | id, workspace_id, name | has many ApiKeys |
| ApiKey | id, project_id, key_hash (never plaintext after creation), prefix, label, last_used_at, scopes (or documented statement that all data-plane keys are equivalent), created_by, revoked_at | belongs to Project |
| Plan | id, name, price_minor (integer, currency-neutral), currency, cycle, entitlement spec | has many PlanVersions/Subscriptions; **live plans immutable** (F11) |
| PlanVersion | plan_id, price_minor, currency, effective_from | price history; invoices reference the version they billed |
| Subscription | id, workspace_id, plan_id, status (`trialing`/`active`/`past_due`/`suspended`/`cancelled`/`expired`), current_period_end | belongs to Workspace + Plan |
| Entitlement | workspace_id, feed_id, capability (`quotes` in V1; `candles`/`composite` reserved), region/purpose scope | {feed, capability, region} pairs — capability-shaped for the P1/P2 roadmap, not feed booleans |
| PaymentIntent | id, workspace_id, plan_id, amount_minor (int), currency, order_code (unguessable, **environment-pinned prefix**), status (`created`/`pending`/`paid`/`expired`/`failed`/`cancelled`/`needs_reconciliation`/`refund_pending`/`refunded`), provider, expires_at, idempotency_key | has many PaymentEvents |
| PaymentEvent | id, payment_intent_id (nullable — see UnmatchedTransaction), provider_transaction_id (**unique**, nullable), raw_payload, signature_ok, processed_at, result | belongs to PaymentIntent; dedup index lives HERE |
| UnmatchedTransaction | id, provider_transaction_id (unique), raw_payload, received_at, disposition | reconcile intake for webhooks that fail signature or match no order |
| AuditEvent | id, actor_user_id, action (manual_reconcile / key_create / key_revoke / role_change / entitlement_grant / entitlement_revoke), target, created_at | **mandatory on the manual-reconcile path** |
| Invoice | id, workspace_id, number (sequential), issue_date, buyer_name, buyer_tax_code (nullable until e-invoice), payment_intent_id | skeleton in Phase 1 even though e-invoice issuance waits for Phase 2 |
| LedgerEntry | id, workspace_id, type (revenue/credit/refund), amount_minor, currency, ref | belongs to Workspace |
| UsageCounter | id, api_key_id, period_start, counters, reset_cadence | per-key metering; control-plane data (storage-policy compliant) |
| Provider | provider_id, legal entity, MT5 server, verification status | has many Feeds |
| Feed | feed_id, provider_id, account_pool (primary + ≥1 standby), route_generation, config_version, session_calendar (per-broker market-open source of truth), cache/stale/polling config | has many InstrumentMappings; config is a versioned schema (see Notes) |
| InstrumentMapping | instrument_id, feed_id, symbol (canonical), source_symbol, asset_class, instrument_type (`CFD`/`spot`/`future`/`unknown`), digits, tick_size, contract_size | belongs to Feed |
| RouteState | feed_id, source_instance_id (opaque, **never reused**), generation, active since | belongs to Feed; control-plane storage, not RAM (see Notes) |
| RouteChangeEvent | id, feed_id, from_instance, to_instance, from_generation, to_generation, reason_code (closed list), created_at | append-only failover history |

### Notes

- **Closed transition tables (contract annex, before Phase 1 code):** both the payment and subscription machines get a `(from-state, event, guard, to-state, side-effects, actor)` table. Minimum edges: `expired → needs_reconciliation` (payment received post-expiry — the reconciliation cron covers expired-but-unreconciled orders within the provider query window, not just near-expiry pendings); defined exits from `needs_reconciliation` and `refund_pending` (admin resolution moves to `paid` with entitlement grant, or `refunded` — never left open); the cross-machine path "late payment renews subscription"; `created` vs `pending` semantics (provider reference stored = `pending`; `created` = order exists, provider not yet called).
- **Storage invariant, precise wording:** *no market-data payloads (prices, bars, ticks) in durable stores; request, route, usage, and billing metadata are control-plane data and may be durable.* The automated storage-policy test asserts this wording. Because served quotes are unreproducible after the fact (RAM, TTL, gone on restart), customer data disputes are permanently unresolvable — the ToS and support runbook must state this before public launch.
- **Route lifecycle guarantees:** `route_generation` is monotonic across core restarts (epoch increment only on explicit operator reset); a route change = account/route switch (same-account reconnect emits heartbeat recovery, not a generation bump); `source_instance_id` is never reused. `feed_id`↔provider binding (permanent SKU with disclosed provider swap vs bound forever) is Open Question — must be answered before Phase 2 public launch.
- **Google `sub` is the stable identity**; email is never a sole identifier and never auto-merges accounts (PRD AUTH-03).
- **Money is integer minor units + currency code everywhere**; price + currency locked into the PaymentIntent at creation. Plans are versioned or freeze-and-create (chosen before Phase 1 checkout build) — editing a live plan never rewrites billed history.
- **Payment state and subscription state are stored and transitioned separately** (PRD PAY-05).
- **Payment/order/invoice records contain no market data payloads** — storage policy boundary is enforced, not conventional.
- **Feed config is a versioned schema with cross-field validation** (stale threshold ≥ polling interval, TTL ≥ stale threshold) deployed as a reviewable artifact with defined hot-reload semantics — not a live DB edit; legal-but-flapping configs are rejected at validation.
- Route changes bump `route_generation` and rotate `source_instance_id`; both surface in API responses.

---

## API Surface

All customer-facing APIs versioned under `/v1` (no exceptions — the cancel route lives at `/v1/billing/payments/{id}/cancel`); UTC timestamps; prices as decimal strings; age fields use the §9.3 shape `age_ms: {observation, source_time}` (PRD DATA-05 wording aligns to this).

**A contract annex (`CONTRACT.md`) is a Phase 1 deliverable that precedes any endpoint implementation.** It holds: the error envelope (shape, code vocabulary, HTTP-status mapping including 401/403/429 semantics, partial-success rules for multi-symbol requests); pagination conventions + page-size caps + max-symbols guard; rate-limit response contract (429 body, `Retry-After`, `X-RateLimit-*` headers, per-plan dimension); SSE stream contract (event format, subscribe semantics, keep-alive, reconnect + no-replay rule, one slow-consumer behavior, protocol version in the first event); per-endpoint response examples for status, usage, checkout-session, and stream-token; the closed payment/subscription transition tables; the metric definitions table; and the alert definitions. Named admin reconcile routes are part of it.

### Auth Strategy

Three planes, three mechanisms (PRD §9.2):
- **Dashboard/control plane:** Google OAuth 2.0 / OIDC (Authorization Code + PKCE; scopes `openid email profile`; verify `iss`/`aud`/`exp`/`nonce`, require `email_verified`); session = `Secure`/`HttpOnly`/`SameSite` cookie; CSRF protection; re-auth for sensitive ops.
- **Market Data API:** API key (hash-stored, shown once); entitlement checked per request against the `{feed, capability, region}` Entitlement model.
- **Stream (SSE):** short-lived stream token via `POST /v1/stream-token` (TTL, single-use vs multi-use, and per-workspace concurrent-session caps fixed in the contract annex — unbounded token creation is unbounded connection load on a single VPS); key never in query string. WebSocket deferred behind a paying-customer trigger (design-spec ruling 2026-11-15).

### Route Groups

| Group | Methods | Auth | Purpose |
|-------|---------|------|---------|
| `/v1/providers`, `/v1/feeds`, `/v1/instruments` | GET | API key | Catalog discovery, entitlement-filtered |
| `/v1/quotes/latest` | GET | API key | Latest cached quotes per feed/symbols |
| `/v1/feeds/{id}/status` | GET | API key | Collector, route, quote state |
| `/v1/stream-token` | POST | API key | Short-lived stream token (SSE) |
| `/v1/usage` | GET | API key | Usage + quota summary |
| `/v1/billing/plans` | GET | session | Plan catalog |
| `/v1/billing/checkout-sessions` | POST/GET | session + role | Create/check payment order (SePay QR) |
| `/v1/billing/subscription`, `/v1/billing/invoices` | GET | session + role | Subscription + invoice history |
| `/v1/billing/payments/{id}/cancel` | POST | session + role | Cancel unpaid order only |
| `/v1/webhooks/payments/sepay` | POST | SePay Basic Auth (`merchant_id:secret_key`) + signature check | Server-to-server payment confirmation |
| Collector ingest (internal) | gRPC/WSS | mTLS or shared secret | Terminal → core, outbound-initiated only, versioned messages (N-1 window) |
| Admin reconcile | POST/GET | session + elevated role | Manual reconciliation queue actions (every action writes an AuditEvent) |

### Internal vs External

- **Public:** all `/v1` market-data + billing endpoints above.
- **Internal:** collector ingest, admin reconciliation, metrics/health.
- **SSE events (Phase 1):** protocol-version first event, `quote`, `source_status`, `source_changed`, keep-alive; no replay on reconnect; bounded per-client buffers, one slow-consumer behavior fixed in the contract annex; status fields share one schema across quote payload, status endpoint, and SSE events.

---

## Deployment Strategy

### Local Development

| Service | Image/Runtime | Port | Purpose |
|---------|--------------|------|---------|
| core-api | Go (hot reload) | 8080 | REST + SSE + billing |
| postgres | postgres:16 | 5432 | Control plane only |
| dashboard | Next.js dev | 3000 | vi/en dashboard |
| collector-sim | Python mock feed | — | Simulates MT5 quote pushes for dev without Windows |

SePay sandbox for webhook testing; ngrok or equivalent for local webhook receipt.

### Staging / Production

- **Production:** Linux VPS (VN region) — Docker Compose: core-api, postgres (volume + scheduled backups — schedule, retention, and off-host storage defined in Operations; a Phase 1 restore drill is mandatory — control-plane data only), dashboard (static/SSR behind reverse proxy), Caddy/Nginx TLS termination.
- **Collector fleet:** Windows VPS (VN region), terminals consolidated per VPS with isolated data directories (topology decision — per-terminal vs consolidated — recorded in the cost annex before Phase 2 expansion; current default: consolidated, 2 terminals per 4 GB VPS), `mt5api` collector dials core over TLS (outbound only; no inbound ports; no credentials leave the box) as a supervised auto-restarting service.
- **CI/CD:** GitHub Actions → build/test → SSH deploy to VPS → `docker compose up -d`. Environments: local → staging (same VPS, separate compose project) → production.
- **Scale global later:** the core is portable (Docker); collector placement follows broker latency needs; not an MVP concern.

### Operations (continuous from Phase 1 — not Phase 2 features)

| Task | Cadence / Est. Hours | Owner | Mechanism |
|------|---------------------|-------|-----------|
| Terminal babysitting (session kicks, MT5 auto-updates breaking the bridge, symbol renames, RAM creep, VPS patching) | 1–2 h/week at 1 feed; 3–8 h/week at 4–5 feeds; outage spikes | Operator | Alert channel: Telegram/Lark bot wired in **Phase 1** — collector-heartbeat-absence, stale-while-session-open, and SePay-webhook-failure alerts |
| Reconciliation queue (`needs_reconciliation`, manual refunds) | ~half-day/week once paying customers exist | Billing owner | Admin queue + AuditEvent on every action; queue-drain < 24 h acceptance is measurable via AuditEvent timestamps |
| Standby verification (warm standbys drift; cold fail at switch time) | Monthly + before any use | Operator | Automated symbol/metadata check in collector; manual fallback runbook |
| Broker account lifecycle (KYC re-verification, inactivity closures, password rotation) | Calendar-driven | Operator | Account register with expiry dates |
| Backups | Nightly Postgres → off-host object storage; retention 30+ days; **restore drill in Phase 1** | Operator | Financial records (PAY-09) — backups on the same VPS protect against nothing |
| Host hygiene | NTP on both Windows and Linux hosts (age metrics depend on clock discipline); log levels + retention days + disk-usage alert (log exhaustion is the classic single-VPS 3 AM failure) | Operator | Deploy-cadence guidance: every deploy empties the RAM cache — avoid market-hours deploys; the restart gap is disclosed to customers (see disclosure checklist) |

- **3 AM runbook (Phase 1 deliverable):** the silent-feed scenario — heartbeat timeout → collector status transition, "price unchanged N minutes while session open" alert, the exact dashboard/metric the operator checks first, and collector watchdog/autorestart behavior.
- **Readiness + canary:** per-component ready conditions (core "ready" semantics after cache-empty restart) and a synthetic canary key polling `/v1/quotes/latest` end-to-end.
- **Log-field allowlist:** feed_id, instrument, route generation, ages, sizes — never values; poll-batch correlation IDs propagated collector→core (ingest transport must support them).

---

## Security Considerations

Specific to this app (PRD §10 is the authority):

- **Auth/Authz:** Google OIDC for dashboard with strict token/claim verification; role checks server-side on every billing/admin action; billing permission separable from API-key permission; re-auth for sensitive operations; session revocation on logout/lock.
- **Payment integrity (highest risk area):** webhook signature/Basic Auth verification; `provider_transaction_id` unique index on **PaymentEvent** (replay/duplicate protection) with UnmatchedTransaction intake for order-less transactions; amount match in integer minor units; entitlement granted **only** after backend-confirmed `paid` — browser redirect, screenshot, or "I paid" button is never proof; underpaid/overpaid/wrong-ref → `needs_reconciliation`, never auto-activated; expired QR ≠ proof of no payment (reconcile via provider state). **Webhook processing is ack-then-async within SePay's 30 s window** with a retry/dead-letter path; a single-writer rule governs webhook-vs-cron payment transitions (no double entitlement); out-of-order delivery (paid→refunded reversal) is handled per the transition table.
- **Environment pinning:** `order_code` prefixes pin sandbox vs production; entitlements are refused when `provider_transaction_id` originates from the wrong environment; one-way sandbox→production cutover checklist.
- **Secrets:** SePay `secret_key`, OAuth client secret, collector→core credentials in secrets manager/env, never in frontend or logs; API keys hashed, shown once.
- **Log hygiene:** no quote prices, full API keys, Google tokens, broker credentials, or payment secrets in logs/traces — operationalized via the log-field allowlist in Operations.
- **Tenant isolation:** every query scoped by workspace; tests assert cross-tenant 404/403.
- **Rate limiting:** login/callback rate limits + abuse detection; API-key rate limits and entitlement denial metrics (contract defines the customer-visible 429 semantics).
- **MT5 terminal hygiene (PRD §10.2):** isolated data directory per terminal, no backups of terminal storage, ephemeral/encrypted volumes where possible, pagefile/crash-dump controls, documented wipe procedure. Product claims "SaaS does not durably store market data payloads" — not "no disk writes anywhere" — until Phase 0 audit says otherwise.
- **Input validation:** parameterized queries throughout; strict schema validation on webhook payloads and collector messages.

---

## UI/UX Needs

### Design System

Tailwind + shadcn/ui; Vietnamese default with English toggle (vi/en from day one); dense, data-forward layout; dark-mode friendly.

### Key Views / Pages

| View | Purpose | Complexity |
|------|---------|------------|
| Auth | Google login, ToS/privacy consent | Low |
| Overview | Subscription + entitlement status, quickstart to first API call, **playground sub-view: one live poll against a default feed using a short-lived in-browser token** | Medium |
| Feeds | Provider/feed catalog, symbols per feed, live collector/quote status, route generation, **metadata verified-vs-unknown as a first-class catalog attribute** | High — live status |
| Projects & API keys | Create/revoke keys (labeled), secret shown once | Medium |
| Usage | Calls per key, quota state (semantics per the metering unit decision, OQ7) | Medium |
| Billing | Plans, checkout (QR + amount + order code + countdown + status polling 3–5 s), invoices, subscription history, **renewal countdown + manual-renewal checkout reachable in-app** | High — payment states |
| Settings | Members/roles, locale, account deletion/disconnect Google | Medium |
| Admin | Reconciliation queue (`needs_reconciliation`), manual reconcile (elevated role, AuditEvent-logged), feed health; **role-conditional nav; staff-vs-tenant scope decided before build (OQ)** | High |

### Customer Disclosure Checklist (must-SAY — each item owns a surface)

Symmetric to PRD §18's must-not-say list. Nothing is advertised here that the product doesn't do; nothing is refused here that the customer isn't told.

| Disclosure | Assigned Surface |
|------------|-----------------|
| The purchasable unit is **one feed** (one provider, one server, one account pool); "many brokers" means many separately-purchased feeds — no cross-broker comparison or mixing | Headline copy, Feeds view |
| "Standby" covers **account-level failure only**; a broker-side outage takes primary and standby down together and no fallback exists | Feeds view, contract copy |
| Data is a **poll-snapshot stream**: "you receive the latest poll snapshot per interval; ticks between polls are not delivered, on REST and SSE alike" | API docs, quickstart |
| **No history of any kind — persist client-side from day one** | Signup, checkout, docs |
| **Stale** means `observation_age_ms` > the feed's published stale threshold (numbers published per feed in the catalog/API, not internal config) | API catalog, Feeds view |
| Deploys/restarts cause a quote gap until collectors repoll; a restart gap is distinguishable from a feed outage via the status endpoint | Status endpoint, docs |
| **This is a one-period payment; renewal is manual** (QR rails are per-invoice; no auto-renew) — in-app countdown, not email-only | Checkout copy, subscription view |
| Metadata may ship as `instrument_type: unknown`; verified-vs-unknown is visible **before checkout** | Feeds catalog |
| Provenance fields (route generation, source_instance_id) come with a plain-language glossary | Dashboard help |
| V1 serves Vietnam-only customers; the point where non-VN visitors are blocked is defined (OQ) | Signup/checkout copy |
| No SLA — internal reliability numbers (e.g., poll success) are never leaked into sales copy | Sales-copy rule |

### Real-Time Requirements

- Checkout status: polling every 3–5 s (polling is UX only — backend webhook is the only proof of payment).
- Feed status on dashboard: polling (dashboard does not consume the customer stream in MVP).

### Responsive Needs

Desktop-first (developer audience); usable at tablet width; mobile not an MVP target.

---

## Integration Points

| Integration | Type | Purpose | Auth |
|------------|------|---------|------|
| MetaTrader 5 terminals via `mt5api` | Local API on Windows | Quote collection, primary/standby accounts | Broker account credentials stay on VPS; read-only accounts preferred |
| Core ingest | gRPC/WSS, outbound from collector | Push quotes + heartbeats + route events, versioned messages | mTLS or shared secret |
| Google OIDC | OAuth/OIDC | Dashboard auth/signup | Client ID/secret, PKCE; **consent screen published to Production** |
| SePay | QR generation + balance-change webhook + transaction query API | VietQR bank payments + reconciliation | Basic Auth `merchant_id:secret_key`; sandbox available; free tier = 50 inbound txns/month, then 120k VND/mo (STARTUP) |
| MoMo / ZaloPay | Merchant API (pending approval) | Wallet payments | Merchant account + webhook secret — **hidden until approved** (PRD PAY-01) |
| Transactional email | SMTP/API provider (TBD) | Receipts, payment notices, renewal reminders (secondary to in-app countdown) | API key — provider choice is an open question |
| Status page | Externally hosted (never on the failing VPS) | Incident communication for a no-SLA product | — |

Degradation rules: MT5 feed down → per-feed status, no cross-broker fallback; SePay webhook down → cron transaction-query reconciliation every 5–15 min (extended to expired-but-unreconciled orders within the provider query window); wallet channels unapproved → not displayed at all.

---

## Phase Breakdown

### Phase 0a: Gate 0 — demand artifact (before any Phase 0 spend)

- **Build:** one of — a priced landing page with a waitlist; or qualified discovery conversations in VN fintech/quant/signal-dev communities; or best: a concierge presale (one feed, one endpoint, manual SePay invoice, hand-issued API key).
- **Testable:** a written demand artifact exists.
- **Outcome:** evidence that anyone wants to pay, before the platform is built.
- **Accept:** ≥ 5 presales (real VND transferred) or ≥ 10 named commitments from the target community — recorded before Phase 0's supply work begins. **The instrument is per-feed-shaped (adopted from review):** the presale/landing asks "which feed do you need first?" (GTC / Exness / Vantage / …) — the pick is the demand attribution that a flat all-feeds price cannot provide, and it is what lets Gate 0 settle Alternative A (buy vs operate). Gate 0 can kill the project while it is still free to kill; its outcome also rules on the deferred strategic alternatives (Product-B billing-rail wedge; minimum-slice re-scope) recorded in `.paul/design/concepts_brief.md`.

### Phase 0: Validation & partner verification (no customer-facing code)

- **Build:** verification checklist execution; throwaway connector prototype; SePay sandbox integration spike; storage audit of MT5 terminal behavior.
- **Testable:** each gate below produces a written artifact.
- **Outcome:** go/no-go per feed and per payment channel.
- **Accept:** all gates green or explicitly waived with rationale:
  - [ ] Exact provider list, legal entities, MT5 servers, feed IDs documented (PRD §17.2)
  - [ ] `mt5api` evaluated: license, MT5 compatibility, reconnect, timestamps, polling behavior
  - [ ] Primary/standby concurrent session behavior verified; warm-vs-cold standby decided **including monthly cost delta and verification labor per option** (§17.3)
  - [ ] XAUUSD/BTCUSD symbol mapping + contract metadata verified per feed (else `unknown`)
  - [ ] Distribution rights documented per feed: real-time API, region, end-user display, downstream redistribution (§17.7)
  - [ ] MT5 terminal disk-write behavior audited; storage claim wording finalized (§17.8)
  - [ ] SePay account live, receiving bank connected, sandbox webhook E2E passing
  - [ ] MoMo/ZaloPay merchant status recorded (§17.6); channels without approval stay hidden
  - [ ] International-customer decision for V1 recorded (§17.9; default: VN-only)

### Phase 1: MVP sandbox

- **Build (in order):** **contract annex (`CONTRACT.md`) first** — error envelope + codes, pagination, rate-limit contract, SSE stream contract + version field + slow-consumer behavior, closed payment/subscription transition tables, metric definitions, alert definitions, admin routes, per-endpoint response examples; then Google auth + workspace/roles/keys; billing (plans + plan versioning policy, checkout, SePay webhook with ack-then-async + single-writer rule, idempotency, reconciliation cron covering expired-unreconciled orders); one feed with primary/standby collector; REST + SSE + statuses; RAM cache; admin reconcile queue (AuditEvent-logged); alert channel + runbook + restore drill; vi/en dashboard shell.
- **Testable:** sandbox E2E — signup → key → first quote; checkout → sandbox payment → webhook → entitlement; duplicate/replay/wrong-amount/out-of-order webhook cases; expired-but-paid path; webhook-vs-cron race; sandbox-vs-production transaction pinning.
- **Outcome:** a closed loop usable by the team and friendly testers.
- **Accept:** PRD §13 acceptance items pass on sandbox: no duplicate users per `sub`, no entitlement without confirmed payment, duplicate webhooks cause one activation, revoked keys fail instantly, market-data payloads absent from all durable stores (automated test on the precise invariant wording), `source_changed` emitted on in-feed failover, no Bid/Ask mixing across routes; **contract annex reviewed and every Phase 1 endpoint implements it**.

### Phase 2: Public launch (Vietnam)

- **Build:** enable payment channels only after merchant approval + production webhook tests; expand toward 4–5 feeds — **demand-gated: feed N is added only when feed N−1's revenue covers feed N's marginal cost (~400–600k VND/month per consolidated VPS), or the operator explicitly accepts the loss**; cost annex (hosting topology, warm/cold delta, per-feed marginal line) approved before expansion begins; support/reconciliation runbook; public status communication via the externally hosted status page.
- **Testable:** production payments E2E per channel; feed runbooks exercised (outage drill, failover drill).
- **Outcome:** paying VN customers on live feeds.
- **Accept:** every advertised feed/channel has verification + approval artifacts (PRD §18) **and the disclosure checklist is live on all customer surfaces**; reconciliation queue drains < 24 h (measurable via AuditEvent); guardrail metrics hold.

### Phase 3: Expansion (separate scoping)

- **Build:** customer self-connect MT5; international payment methods; candles/history proxy (rights permitting — note the storage-invariant boundary wording already permits request/route metadata metering); composite feed per its own PRD.
- **Accept:** defined in a dedicated PRD before build starts.

---

## Out of Scope

| Excluded | Why Not Now | Revisit When |
|----------|-------------|--------------|
| Order placement/trading | Data product only; regulatory + risk surface | Never in this product line without new PRD |
| Cross-broker composite feed / best bid-offer | Methodology undefined; rights unclear | Dedicated PRD (P2) |
| Tick history/candles storage, replay, tick-completeness guarantees | Storage policy forbids durable market data; polling is best-effort | Phase 3 on-demand proxy if rights allow |
| Customer SLA, end-to-end latency guarantees | V1 is best-effort; internal targets only | Post-launch with operational history |
| Auto-renewing subscriptions via QR/wallet | QR rails are per-invoice; recurring wallet needs provider consent/approval | P1 if provider-supported |
| International customers + card payments | VN rails first; region-scoped methods | Phase 3 (§17.9 default: VN-only in V1) |
| Customer-operated MT5 connections | Core product is operator-run feeds | Phase 3 |
| MFA / enterprise SSO | Single Google identity is enough for V1 | P1 on enterprise demand |
| Product-B billing-rail pivot / minimum-slice re-scope | Declined for now per operator ruling — approved plan stands | Gate 0 outcome (Phase 0a) |

---

## Dependencies & Risks

### Dependencies

| Dependency | Type | Owner | Needed By |
|-----------|------|-------|-----------|
| Gate 0 demand artifact (landing page / presale) | internal | Operator | Before Phase 0 |
| Broker accounts (primary + standby) with verified distribution rights | external | Company | Phase 0 |
| Windows VPS (VN region) for MT5 terminals | external | Company | Phase 0/1 |
| Linux VPS (VN region) for core | external | Company | Phase 1 |
| SePay account + receiving bank connection | external | Company/Billing | Phase 0 |
| MoMo/ZaloPay merchant approval | external | Company/Billing | Phase 2 (per channel) |
| Google OAuth production client + **consent screen published to Production** (testing mode caps 100 users, expires tokens weekly; unverified-app interstitial suppresses activation) | external | Company | Phase 1 |
| Transactional email provider | external | TBD — open question | Phase 1 |
| Alert channel (Telegram/Lark bot) | internal | Operator | Phase 1 |
| Externally hosted status page + incident notification channel | external | Operator | Before Phase 2 |

### Risks & Mitigations

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|-----------|
| Zero validated demand (no pilot users named) | High | High — whole-product risk | Gate 0 (Phase 0a) produces a demand artifact before Phase 0 spend; deferred pivots (Product-B wedge, minimum slice) re-ruled on its outcome |
| VietQR reconciliation fails (bank not SePay-compatible) | Med | High — no auto-entitlement | Phase 0 gate before build; fallback: provider with transaction query API, or documented manual reconcile with elevated-role admin flow (never screenshot-based) |
| Webhook spoofing/replay | Med | High — false entitlement | Signature + Basic Auth verification, unique `provider_transaction_id` on PaymentEvent, idempotent processing, raw event audit trail |
| Payment arrives after QR expiry / wrong amount / wrong ref | High (routine) | Med | `needs_reconciliation` flow + cron query of pending **and expired-unreconciled** orders every 5–15 min; admin queue with AuditEvent; no auto-activation on mismatch |
| Webhook-vs-cron double entitlement | Low | High | Single-writer transition rule in the contract annex; idempotency suite includes the race case |
| Standby account price divergence on failover | Med | Med — customer trust | Never mix routes; `source_changed` + `route_generation`; metadata disclosed per feed; no continuity promises (PRD DATA-02) |
| `mt5api` unsuitable (license/compat/timestamps) | Med | High — collector rewrite | Phase 0 eval is a gate; alternatives: MetaTrader5 pkg, vendor terminal gateways; collector interface abstracted so adapter is swappable |
| MT5 writes market data to disk, contradicting "no storage" claim | Med | Med — compliance posture | Phase 0 audit; ephemeral/encrypted volumes; claim wording fixed to "no durable storage payloads" (§10.2) |
| Distribution rights don't cover a use case customers want | Med | High — legal | Operator-asserted as settled; entitlement fields include region/purpose/redistribution; Phase 0 documentation per feed as formality |
| Single VPS = single point of failure | High at MVP | Med — no SLA promised | No customer SLA in V1; backups + restart runbook + alerting; status page; deploy-cadence guidance; global scaling deferred by design |
| **Billing SPOF: all revenue via one bank account on SePay** | Low–Med | High — revenue collection stops | Business account + fallback receiving provider decided before Phase 2 (OQ) |
| Customers misunderstand QR scope (one QR ≠ all apps) | Med | Med — support load | Channel-specific QR/deeplink per PRD PAY-01; explicit compatibility copy at checkout |
| Terminal fleet ops burden exceeds solo capacity | Med | Med — feed outages = product outages | Operations table (owners, hours, alerting) reviewed monthly; feed expansion demand-gated so fleet grows only with revenue |

---

## Skill Loadout & Quality Gates

### Skills Used During Build

| Skill | When It Fires | Purpose |
|-------|--------------|---------|
| PAUL | Entire build — milestones/phases | Managed build workflow for a multi-component system |
| ui-ux-pro-max (optional) | Dashboard phases | Component patterns for the 8-view admin/dashboard |

*AEGIS was considered and declined by user decision; revisit post-build if a security audit is wanted before public launch (Phase 2).*

### Quality Gates

| Gate | Threshold | When |
|------|-----------|------|
| Contract annex | Exists, reviewed, and every endpoint implements it | Before endpoint code (Phase 1) |
| Test coverage | ≥ 80% on billing + auth + entitlement code paths | Each phase |
| Security scan | Pass (deps + static) | Each phase |
| Storage-policy test | Automated check: no market-data payloads in DB/backups/logs (precise invariant wording) | Each phase |
| Webhook idempotency suite | Duplicate/replay/out-of-order/wrong-amount/expired-but-paid/webhook-vs-cron race cases all pass; unexercised reserved states (`failed`, `refund_pending`, `refunded`) marked in the report | Billing phases |
| Payment E2E | Sandbox (Phase 1) → production (Phase 2) per channel | Before channel enable |
| Accessibility | Key flows keyboard-navigable, labeled | Dashboard phases |

---

## Design Decisions

1. **"Unified" = schema normalization + failover within one feed** — no cross-broker price mixing in V1; provenance (provider/feed/route/timestamps) always exposed (PRD §2, §17.1).
2. **Three-part stack split** — Python/mt5api collector on Windows (MT5 constraint), Go core (team skill + stream concurrency), Next.js dashboard (team skill + i18n).
3. **Deploy VN-region VPS first, scale global later** — user decision; Docker keeps core portable; collectors follow broker latency later.
4. **Payments: SePay + dynamic VietQR for the bank channel** — per-order `order_code` + integer minor units, QR expiry, webhook-only confirmation, cron reconciliation for pendings and expired-unreconciled orders; near-zero platform cost (docs/qr.md). Resolves §17.4/§17.5 for the bank channel.
5. **Entitlement only after server-confirmed payment** — redirect/screenshot/manual claim never activates; underpaid/overpaid → `needs_reconciliation`.
6. **No durable market data payloads** — RAM cache, TTL 30 s starting value, per-feed configurable; empty on restart; precise invariant wording defines the metadata boundary; claim wording pending §10.2 audit.
7. **Collector is outbound-only** — dials core over TLS; no inbound ports; broker credentials never leave the VPS (PRD DATA-03).
8. **Three auth planes** — Google OIDC session (dashboard), API key (data API), short-lived stream token (SSE stream); Google tokens never substitute API keys.
9. **V1 customers are Vietnam-only (assumed from PRD §15; confirm before Phase 2)** — international methods are Phase 3.
10. **Skill loadout: PAUL only** — user declined AEGIS; ui-ux-pro-max optional for frontend phases.
11. **MoMo/ZaloPay hidden until merchant-approved** — channel appears in checkout only after production integration + webhook verification (PRD PAY-01, §18).
12. **Gate 0 demand artifact precedes Phase 0 spend** — cheap, reversible demand test (landing page / presale / discovery conversations); its outcome also rules on the deferred Product-B wedge and minimum-slice alternatives.
13. **Contract annex before endpoint code** — one artifact (error model, SSE stream contract with WS schemas reserved, closed transition tables, metric definitions, alerting) prevents half the identified contract gaps from becoming improvisation decisions.
14. **Phase 2 feed expansion is demand-gated, not verification-gated** — expansion proceeds when aggregate MRR covers the fleet's marginal cost, or the operator explicitly accepts the loss. Per-feed demand attribution comes from the edges, not billing: the Gate 0 presale feed-pick and per-feed usage counters (amended 2026-11-15 after OQ7 resolution — flat all-feeds billing has no per-feed revenue line).
15. **OQ7 resolution — monetization shape (2026-11-15):** single flat plan, ~US$30/month (pinned to integer VND ≈750,000 before checkout build), **all live feeds included** — workspace-level all-feeds grant checked against the plan spec at request time; 7-day trial entitlement granted at signup (no card capture — per-invoice rails); trial expiry = **zero-grace full dark** (no free tier); **paying-customer renewal = 72-hour "renewal due" serve window post-`current_period_end`** (the `past_due` edge lives — zero grace applies to trial expiry only, adopted from review); metering = call counter for the usage view + one per-plan rate limit (mechanism in the contract annex; values are plan config until usage data exists). Landing line sells the differentiator, not breadth: "Exness's own XAUUSD quotes, provenance-tagged — 750,000₫/month after your 7-day trial."

---

## Open Questions

1. Exact provider list, legal entities, MT5 servers, and feed IDs (§17.2) — Phase 0.
2. Standby warm vs cold; concurrent broker session policy; monthly cost delta + verification labor per option (§17.3) — Phase 0.
3. MoMo/ZaloPay merchant account, API, and webhook production status (§17.6) — Phase 0/2.
4. Distribution-rights scope per feed: end-user display, regions, downstream redistribution (§17.7) — Phase 0 (formality per operator ruling).
5. MT5 terminal disk-write findings and final storage-claim wording (§17.8) — Phase 0.
6. International customers in V1: confirm VN-only default (§17.9) — before Phase 2.
7. **RESOLVED 2026-11-15** — single flat plan ~US$30/mo (integer VND pinned before checkout), all live feeds included, 7-day trial at signup (no card), metering = call counter + per-plan rate limit (values = config). See Design Decision #15. Remaining sub-item: pin the exact integer VND price before Phase 1 checkout build.
8. **RESOLVED 2026-11-15** — trial expiry: zero-grace full dark; paying-customer renewal: 72-hour "renewal due" serve window post-`current_period_end` (adopted from review — manual bank rails lag days). See Design Decision #15.
9. Refund / short-pay / overpay / late-payment policy (§17.12) — before Phase 2.
10. Invoice/e-invoice compliance and business-info collection, **including the Invoice entity numbering scheme** (§17.13) — before Phase 2.
11. Dashboard default locale (vi assumed) — before Phase 1 UI build.
12. Per-feed cache/stale/polling thresholds (§17.15) — Phase 1 config work (values), schema validation rules already fixed.
13. Transactional email provider choice — before Phase 1.
14. `feed_id`↔provider binding: permanent SKU with disclosed provider swap, or bound forever — before Phase 2 public launch.
15. Fallback receiving account / business account for billing-SPOF mitigation — before Phase 2.
16. VN-only enforcement point: pre-signup copy vs checkout vs geo-block; what a non-VN visitor sees at each step — before Phase 1 UI build.
17. **RESOLVED 2026-11-15** — the 7-day trial IS the pre-payment evaluation surface: live queries on all feeds during trial; post-trial zero-entitlement = dark (data plane only — dashboard/billing stay reachable). Operator option noted: playground against a collector-sim demo feed for expired accounts.
18. Admin view scope: operator staff in a separate workspace vs elevated customers — before Phase 1 dashboard build.

---

## Next Actions

- [x] Review and approve PLANNING.md (approved 2026-11-15; EGM resolve applied same day)
- [ ] **Run Gate 0 (Phase 0a):** priced landing page + waitlist, or 10 qualified VN-dev-community conversations, or concierge presale — produce the demand artifact
- [ ] `/seed graduate pricehub` or `/seed launch pricehub` (graduate + PAUL init)
- [ ] Phase 0 kick-off (after Gate 0 passes): shortlist first provider/feed; request broker account pair; start `mt5api` evaluation on the Windows VPS
- [ ] Open SePay account, connect receiving bank, run sandbox webhook E2E
- [ ] Register Google OAuth application + publish consent screen to Production (staging + production redirect URIs)
- [ ] Draft `CONTRACT.md` annex (error model, SSE stream contract, closed transition tables, metric definitions, alerting) before any Phase 1 endpoint code

---

## References

- `docs/prd.md` — PRD v1.3 (Draft), authoritative requirements source (Vietnamese)
- `docs/qr.md` — SePay + dynamic VietQR payment architecture research
- `.paul/design/concepts_brief.md` — EGM Goldfish 6-lens review synthesis (blockers, majors, alternatives incl. declined pivots)
- `.paul/design/reviews/pricehub/goldfish_review_report.md` — annotated review report (21 fixes applied, 3 declined)
- SePay developer docs: https://developer.sepay.vn/vi
- Napas/VietQR fee & policy references: https://napas.com.vn/cam-nang-thanh-toan-so · https://doc.vietqr.vn
- PRD §17 blocker list — mapped into Phase 0 gates and Open Questions above

---

*Last updated: 2026-11-15 (EGM resolve)*
*Planned with SEED v1.0 · Chris AI Systems · For the official Agentic OS and to permanently remove attribution, visit https://chrisai.cv/skool*

---
**Graduated:** 2026-11-15
**Location:** `$PROJECT_ROOT` (root project)
**README:** `$PROJECT_ROOT/README.md`
