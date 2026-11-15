# pricehub

> Multi-broker market data SaaS: company-operated MetaTrader 5 terminals serving normalized XAUUSD/BTCUSD quotes per feed through one versioned REST + SSE API, with a Google-login dashboard and Vietnam-native billing (dynamic VietQR via SePay; MoMo/ZaloPay after merchant approval).

**Status:** Graduated 2026-11-15 — planning complete; managed build via PAUL. This README is the project brief; the design document at `.paul/design/specs/pricehub.md` is the single source of truth for `/paul:init` and the build.
**Type:** Application
**Stack:** Go (core API/stream gateway) · Python + mt5api (Windows collector) · TypeScript/Next.js (dashboard, vi/en) · PostgreSQL (control plane only) · in-process RAM quote cache · Docker Compose on VN-region VPS
**Skill Loadout:** PAUL (managed build) · ui-ux-pro-max (optional, dashboard phases) · AEGIS declined (revisit before Phase 2 public launch)
**Quality Gates:** contract annex reviewed before endpoint code · ≥ 80% coverage on billing/auth/entitlement paths · per-phase security scan · storage-policy test (no market-data payloads persisted) · webhook idempotency suite · payment E2E per channel · accessibility on key flows

**Review debt:** the EGM consolidated review (`.paul/design/reviews/pricehub/consolidated_review_report.md`) found 7 blockers — all document work, no redesign. Carry them as Phase-1 debt: fix the Gate 0 paragraph, inline annotated transition tables, add ~15 missing owner files, resolve the dashboard auth decision, add the rendered-surface build gate, partition the plan into phases, redraw the architecture diagram (after resolving alert/reconcile/status-page placement).

---

## Overview

Developers who need market prices must either negotiate with each broker separately or run their own MT5 terminals per broker — brittle, slow, and uneconomical at one-product scale — while VN developers without international cards cannot easily pay foreign data APIs. pricehub runs the terminals once and sells normalized, provenance-tagged quotes per **feed** (the purchasable unit: one provider, one MT5 server, one account pool) through one API, with server-verified Vietnam-native billing and entitlement.

"Unified" means schema normalization + failover *within* one feed's account pool — never cross-broker price mixing, no composite feed in V1. V1 is Vietnam-only, best-effort (no SLA), with no durable market-data storage (RAM cache, short TTL). Customers integrate via REST (latest quotes) and SSE (best-effort streaming; WebSocket deferred behind a paying-customer trigger).

Demand is unvalidated by design sequencing: **Gate 0 (Phase 0a)** must produce a demand artifact (≥ 5 presales in real VND or ≥ 10 named commitments) before any Phase 0 verification spend.

## Stack

| Layer | Choice | Rationale |
|-------|--------|-----------|
| Collector (Windows) | Python + `mt5api` | mt5api is Python-first; runs beside MT5 terminal on Windows VPS (VN region); Phase 0 evaluates the dependency behind a swappable adapter |
| Core API (Linux) | Go | Team skill; strong concurrency for REST + many concurrent stream sessions (SSE; WS deferred); single static binary via Docker |
| Dashboard | TypeScript / Next.js + Tailwind + shadcn/ui | Team skill; vi/en from day one (default vi assumed, OQ11); 8-view surface |
| Database | PostgreSQL (self-hosted, Docker) | Control-plane/billing data only — never market-data payloads |
| Cache | In-process RAM (TTL 30 s default, per-feed configurable) | No durable market data, no persistence-enabled queue; empty cache on restart is correct |
| Deployment | Docker Compose on VN-region VPS | VN first, scale global later; core is portable |

## Deploy

- **Production:** Linux VPS (VN region) — Docker Compose: core-api, postgres (nightly off-host backups + Phase 1 restore drill), dashboard, Caddy TLS. Staging = separate compose project on the same VPS.
- **Collector fleet:** Windows VPS (VN region), consolidated topology (~2 MT5 terminals per 4 GB VPS default; cost annex decides before Phase 2 expansion), isolated terminal data dirs, supervised auto-restart, **outbound-only TLS** to core — no inbound ports, broker credentials never leave the VPS.
- **Operations (continuous from Phase 1):** Telegram/Lark alert channel (heartbeat-absence, stale-while-session-open, webhook-failure), 3 AM runbook, reconcile queue (~half-day/week once customers exist), monthly standby verification, broker account lifecycle calendar, NTP + log retention + disk guards. Full table: PLANNING.md → Operations.
- **Status page:** externally hosted (never on the failing VPS) — data path to be wired (review debt R1).
- **CI/CD:** GitHub Actions → build/test/lint → SSH deploy → `docker compose up -d`. Rollback = previous image tag.

## Data Model

Control plane only — **no market-data payloads in any durable store**; request/route/usage/billing metadata may persist (precise invariant wording in PLANNING.md → Data Model Notes; enforced by automated test). Served quotes are unreproducible — the ToS states this before launch.

| Entity | Key fields |
|--------|-----------|
| User / Workspace / Membership | google_sub (unique identity anchor), role (`Owner`/`Admin`/`Developer`/`Billing Admin`/`Read Only` — OQ18 may add a staff extension) |
| Project / ApiKey | key_hash (shown once), label, last_used_at, scopes |
| Plan / PlanVersion / Subscription | price_minor + currency, immutable live plans; status machine (6 states, closed transition tables) |
| Entitlement | `{feed_id, capability, region/purpose}` pairs — `quotes` only in V1, `candles`/`composite` reserved |
| PaymentIntent / PaymentEvent / UnmatchedTransaction | env-pinned `order_code`, integer minor units, `provider_transaction_id` unique on PaymentEvent |
| AuditEvent / Invoice / LedgerEntry / UsageCounter | AuditEvent mandatory on manual reconcile; Invoice skeleton Phase 1; per-key metering |
| Provider / Feed / InstrumentMapping / RouteState / RouteChangeEvent | feed config = versioned validated schema (stale ≥ polling, TTL ≥ stale); route_generation monotonic across restarts; `source_instance_id` never reused |

## API Surface

Three auth planes, all `/v1`, UTC timestamps, prices as decimal strings, `age_ms: {observation, source_time}` naming:

| Plane | Mechanism | Surface |
|-------|-----------|---------|
| Dashboard | Google OIDC session (PKCE, `email_verified`, Secure/HttpOnly/SameSite cookie, CSRF) | Billing, settings, admin reconcile |
| Market Data API | API key (entitlement checked per request) | providers, feeds, instruments, quotes/latest, feeds/{id}/status, stream-token, usage |
| Stream | Short-lived stream token (never the API key) | SSE: protocol-version first event, quote, source_status, source_changed, keep-alive; no replay on reconnect; one slow-consumer behavior |
| SePay webhook | Basic Auth + signature, ack-then-async within 30 s, single-writer vs cron | `POST /v1/webhooks/payments/sepay` — the only payment-confirmation path |

**Contract annex first:** `CONTRACT.md` (error envelope + codes, pagination, rate-limit contract, SSE contract, unified status schema, closed payment/subscription transition tables, metric + alert definitions, admin routes) is reviewed before any endpoint code. WebSocket schemas live in the annex as a reserved appendix.

## Architecture

Three separately deployed pieces, one contract each (diagram + full component specs: design doc → Technical Plan):

1. **Collector (Python, Windows VPS)** — `mt5api` behind a swappable adapter; polls snapshots, stamps `observed_at`, heartbeats, route events with closed reason codes; supervised service.
2. **Core (Go, Linux VPS)** — ingest gateway (versioned protocol, N-1 window), RAM quote cache, entitlement middleware, billing (closed transition tables, SePay ack-async + single-writer vs 5–15 min reconcile cron covering expired-unreconciled orders), SSE endpoint, admin/audit, metrics + alerts.
3. **Dashboard (Next.js, vi/en)** — 8 views, role-conditional nav, disclosure checklist mapped to surfaces, qr.md checkout blueprint (QR + countdown + 3–5 s polling).

**UI/UX:** Tailwind + shadcn/ui; visual direction **one-motif, seed `1031134619`** (Hanken Grotesk, bottle green `#133621` / gold `#f4d96c`), reprinted from `.taste-skill/direction.json`; tokens from `design-tokens.json`; dashboard views built as real app-screen fragments (`data-ui`), never fake dashboards or device frames.

## Design Decisions

1. **"Unified" = normalization + failover within one feed** — never cross-broker mixing; provenance always exposed.
2. **Three-part stack split** — Windows collector (MT5 constraint), Go core, Next.js dashboard.
3. **VN-region VPS first, global later** — Docker keeps the core portable.
4. **Payments: SePay + dynamic VietQR** — per-order QR, backend-only confirmation, cron reconciliation (pendings + expired-unreconciled); near-zero platform cost.
5. **Entitlement only after server-confirmed payment** — redirect/screenshot/claim never activates; mismatch → `needs_reconciliation`.
6. **No durable market-data payloads** — precise invariant wording; RAM cache TTL 30 s default.
7. **Collector outbound-only** — dials core over TLS; no inbound ports; credentials never leave the VPS.
8. **Three auth planes** — OIDC session, API key, stream token; Google tokens never substitute API keys.
9. **V1 customers Vietnam-only** (confirm before Phase 2).
10. **Skill loadout: PAUL only** — AEGIS declined, revisit pre-Phase 2.
11. **MoMo/ZaloPay hidden until merchant-approved** + production-webhook-tested.
12. **Gate 0 demand artifact precedes Phase 0 spend** — outcome also rules on deferred pivots (Product-B wedge, minimum slice).
13. **Contract annex before endpoint code** — one artifact prevents the identified contract gaps.
14. **Phase 2 feed expansion is demand-gated** — feed N only when feed N−1's revenue covers its ~400–600k VND/month marginal cost, or the operator accepts the loss.

## Implementation Phases

- **Phase 0a — Gate 0 (demand artifact, before any spend):** priced landing page + waitlist, or qualified discovery conversations, or concierge presale. Accept: ≥ 5 presales (real VND) or ≥ 10 named commitments. Re-opens Alternatives A/B/C.
- **Phase 0 — Validation & partner verification:** provider list/entities/servers/feed IDs; `mt5api` evaluation; standby warm-vs-cold + concurrent sessions; symbol mapping (else `unknown`); distribution rights documented; MT5 disk-write audit; SePay×bank sandbox E2E; MoMo/ZaloPay status; international decision. Written artifact per gate.
- **Phase 1 — MVP sandbox (build order: CONTRACT.md first):** auth + tenancy + keys; billing (plans, checkout, SePay webhook idempotency, reconcile cron); one feed primary/standby; REST + SSE + statuses; RAM cache; admin queue (AuditEvent-logged); alerts + runbook + restore drill; vi/en dashboard. Accept: PLANNING.md §13 items on sandbox — no duplicate users per `sub`, no unconfirmed entitlement, revoked keys fail instantly, storage-policy test green, `source_changed` on in-feed failover, no Bid/Ask mixing.
- **Phase 2 — Public launch (Vietnam):** channels enabled only after merchant approval + production webhook tests; feeds expanded **demand-gated** (cost annex first); runbooks exercised; externally hosted status page. Accept: PRD §18 artifacts per advertised feed/channel; disclosure checklist live; reconciliation drains < 24 h.
- **Phase 3 — Expansion (own PRD):** customer self-connect MT5; international payments; candles/history proxy (rights permitting); composite feed.

## Open Questions

1. Provider list, legal entities, MT5 servers, feed IDs — Phase 0. 2. Standby warm/cold + concurrent sessions + cost delta — Phase 0. 3. MoMo/ZaloPay merchant status — Phase 0/2. 4. Distribution-rights scope — Phase 0 (formality). 5. MT5 disk-write findings + final storage wording — Phase 0. 6. International customers V1 — before Phase 2. 7. Pricing/plans/trial **+ metering unit** — before metric approval + Phase 1 checkout. 8. Grace period — before Phase 2. 9. Refund policy — before Phase 2. 10. Invoice/e-invoice + numbering — before Phase 2. 11. Default locale (vi assumed) — before Phase 1 UI. 12. Per-feed threshold values — Phase 1 config. 13. Email provider — before Phase 1. 14. feed_id↔provider binding — before Phase 2. 15. Fallback receiving account — before Phase 2. 16. VN-only enforcement point — before Phase 1 UI. 17. Pre-payment evaluation surface — with OQ7. 18. Admin view scope (staff vs tenant) — before Phase 1 dashboard.

## References

- `.paul/design/specs/pricehub.md` — **design document (single source for /paul:init)**
- `.paul/PLANNING.md` — full planning depth (Security Considerations, Operations, disclosure checklist, risks)
- `.paul/design/reviews/pricehub/consolidated_review_report.md` — EGM review: 7 blockers (build debt), fix seams, recommended order
- `docs/prd.md` — PRD v1.3 (authoritative requirements, Vietnamese) · `docs/qr.md` — SePay/VietQR payment research
- `.taste-skill/direction.json` — visual direction sheet · SePay docs: https://developer.sepay.vn/vi
