---
description: "Normalized multi-broker market data API (MT5 feeds) with Vietnam-native billing, sold per feed"
type: Project
about: "pricehub"
---
# pricehub

## What This Is

Market-data SaaS for Vietnamese fintech devs: company runs MetaTrader 5 terminals connected to broker feeds (candidates: GTC, Markets4you, Exness, Vantage, RoboForex), normalizes quotes into one versioned API schema, sells access per **feed** (one provider + one MT5 server + one account pool) via REST and best-effort SSE, with server-verified VN-native billing (dynamic VietQR via SePay; MoMo/ZaloPay only after merchant approval).

## Core Value

VN fintech devs get broker-specific XAUUSD/BTCUSD quotes from many feeds through one API with per-quote provenance — no MT5 infra to run — and pay with VietQR/MoMo/ZaloPay when foreign billing rails exclude them.

## Current State

| Attribute | Value |
|-----------|-------|
| Type | Application |
| Version | 0.1.0 |
| Status | Milestone v0.1 MVP Sandbox complete (sandbox built + verified; public launch = operator decision, not started) |
| Last Updated | 2026-11-18 |

## Requirements

### Core Features

- Google OIDC signup/login → workspace + roles + API keys (hashed, shown once); activation metric: signup → first authenticated call < 10 min for 60% of month-1 signups (conditional on OQ7 trial decision)
- Feed data plane: verified feed serves XAUUSD/BTCUSD via REST latest-quote + best-effort SSE; per-quote provenance (provider, feed, route generation, three timestamps, ages, statuses); in-feed failover emits `source_changed`; never mix Bid/Ask across routes/brokers
- Billing: dynamic VietQR checkout (env-pinned order_code, integer minor units), SePay webhook activates idempotently only on backend-confirmed payment, reconciliation cron covers expired-unreconciled orders, admin queue with AuditEvent
- No durable market-data payloads anywhere (RAM cache only, precise invariant enforced by test); contract annex (`CONTRACT.md`) precedes all endpoint code
- Honest product surface: must-SAY disclosure checklist mapped to customer surfaces; vi/en dashboard with 8 views

### Validated (Shipped)

Validated through v0.1 MVP Sandbox (2026-11-18):

- Auth + tenancy: OIDC login, workspace isolation, hashed API keys with lifecycle.
- Billing: SePay/VietQR webhook with idempotency, entitlement after confirmed payment, reconcile queue, AuditEvent.
- Data plane: MT5 collector + ingest + RAM cache, REST + SSE with provenance (`source_changed`).
- Dashboard: 8 views vi/en, a11y 0 violations.
- Ops: alertbot sidecar, canary deploy + CI security (govulncheck), §13 sandbox acceptance 8/8 PASS, backup/restore drill PASS, security audit 0 crit/0 high/0 med.

Not yet validated: real broker feed behavior under production load, paying-customer activation (<10 min metric unmeasured — no sandbox users yet).

### Active (In Progress)

None yet.

### Planned (Next)

- Phase 0: Gate 0 demand artifact (≥ 5 presales or ≥ 10 named commitments) + Phase 0 partner verification gates (see ROADMAP)
- Phase 1+: contract annex, auth/tenancy, billing, data plane, dashboard, ops — see ROADMAP

### Out of Scope

- Trading/order placement; cross-broker composite feed or best bid/offer
- Tick history/candles storage, replay, tick-completeness guarantees; customer SLA
- Auto-renewing subscriptions via QR/wallet (per-invoice, manual renewal)
- International customers + card payments (Phase 3); customer-operated MT5 (Phase 3); MFA/SSO (P1)
- Deferred per operator ruling, revisit after Gate 0: Product-B billing-rail pivot; minimum-slice re-scope

## Target Users

**Primary:** VN fintech devs building dashboards/apps/alerts — comfortable with REST/WebSocket, need per-feed quotes with clear freshness semantics.
**Secondary:** Businesses integrating multiple broker feeds with one schema, one bill; workspace owners/billing admins paying via bank QR.

## Context

**Business Context:** Operator holds broker accounts, asserts redistribution rights settled (user-owned risk, documented per feed in Phase 0 as formality). Demand unvalidated — Gate 0 precedes all verification spend. Payment rails: SePay (free tier 50 txns/mo, then 120k VND/mo) + dynamic VietQR; receiving-bank compatibility is Phase 0 gate.
**Technical Context:** Greenfield monorepo (Go core / Python collector / Next.js dashboard — see ROADMAP). MT5 runs only on Windows; collector outbound-only. VN-region VPS hosting first. Design doc: `.paul/design/specs/pricehub.md` (single source for build); EGM review reports under `.paul/design/reviews/pricehub/`.

## Constraints

### Technical Constraints

- MT5 terminals need Windows VPS (VN region); collector dials out over TLS only — no inbound ports; broker credentials never leave VPS
- No market-data payloads in any durable store (DB, backups, logs, queues) — automated storage-policy test
- Collector↔core ingest protocol versioned with N-1 window; all customer APIs under `/v1`
- Single-VPS ceilings documented, not promised (egress-bound, ~1,000+ concurrent streams known limit)
- **Browser Support:** Baseline widely available. Use newly available features only when feature-detected, with fallback ≤ 20 lines and no new dependency (D-016). Target traffic: Chrome on Android, Safari on iOS, desktop Chrome/Edge.

### Business Constraints

- Gate 0 demand artifact gates all Phase 0 spend; Phase 2 feed expansion demand-gated (~400–600k VND/mo marginal cost per consolidated VPS ≈ 2–3 subscribers at 199k VND ARPU)
- Hide payment channels until merchant-approved + production-webhook-tested
- SePay free tier = 50 inbound transactions/month; must publish Google OAuth consent screen to Production before Phase 1 signup traffic

### Compliance Constraints

- VN e-invoice compliance before Phase 2 (Invoice numbering scheme decision, OQ10)
- Retain financial records (payments/invoices) per law — immutable plan versions; market-data exclusion unaffected

## Key Decisions

| Decision | Rationale | Date | Status |
|----------|-----------|------|--------|
| Unified = normalization + in-feed failover, no cross-broker mixing | Provenance honesty; composite is P2 with own PRD | 2026-11-15 | Active |
| Stack split: Python/mt5api collector (Windows), Go core, Next.js dashboard | MT5 constraint + team skills (Go/TS) + workload fit | 2026-11-15 | Active |
| VN-region VPS first, global later | Latency/residency/cost; Docker keeps core portable | 2026-11-15 | Active |
| SePay + dynamic VietQR for bank channel | Near-zero cost, sandbox, backend-confirmed payment; aggregator fees deferred | 2026-11-15 | Active |
| Entitlement only after server-confirmed payment | Redirect/screenshot/claim never activates | 2026-11-15 | Active |
| No durable market-data payloads (RAM cache, TTL 30 s default) | PRD storage policy; precise metadata carve-out wording | 2026-11-15 | Active |
| Collector outbound-only; three auth planes (OIDC session / API key / stream token) | PRD DATA-03; Google tokens never substitute API keys | 2026-11-15 | Active |
| V1 WebSocket deferred → REST + SSE | Operator ruling 2026-11-15; WS = largest speculative surface; annex keeps WS schemas reserved | 2026-11-15 | Active |
| Gate 0 demand artifact before Phase 0 spend; Phase 2 expansion demand-gated | Cheapest kill-switch; economics discipline | 2026-11-15 | Active |
| Contract annex before endpoint code | One artifact prevents identified contract gaps | 2026-11-15 | Active |

## Success Metrics

| Metric | Target | Current | Status |
|--------|--------|---------|--------|
| Activation (signup → first authenticated call) | < 10 min, 60% of month-1 signups (conditional on OQ7 trial) | - | Not started (no sandbox users yet; sandbox built) |
| `needs_reconciliation` rate | < 5% of payments monthly | - | Not started (no payments yet; webhook + reconcile queue built) |
| Poll success per feed (internal, not SLA) | ≥ 99% while market open (definition per contract annex) | - | Not started (no production feed yet) |
| Gate 0 demand artifact | ≥ 5 presales (real VND) or ≥ 10 named commitments | 0 | In progress (operator work, DEBT-001) |

## Tech Stack / Tools

| Layer | Technology | Notes |
|-------|------------|-------|
| Collector | Python + `mt5api` (Windows VPS, VN region) | Evaluated in Phase 0; swappable adapter |
| Core API | Go (Linux VPS, Docker Compose) | REST + SSE + billing; PostgreSQL control plane only |
| Dashboard | Next.js + Tailwind + shadcn/ui (vi/en) | Visual direction: one-motif seed 1031134619 (`.taste-skill/direction.json`) |
| Payments | SePay webhook + dynamic VietQR | MoMo/ZaloPay after merchant approval |
| Auth | Google OIDC (PKCE) | Session cookies; consent screen published to Production |
| Hosting | VN-region VPS (Linux + Windows) | Docker Compose; Caddy TLS; externally hosted status page |

## Links

| Resource | Path/URL |
|----------|----------|
| Design doc (build brief) | `.paul/design/specs/pricehub.md` |
| Planning depth | `.paul/PLANNING.md` |
| EGM review reports | `.paul/design/reviews/pricehub/` |
| PRD / payment research | `docs/prd.md` / `docs/qr.md` |
| Visual direction | `.taste-skill/direction.json` |

## Skill Integration Quick Reference

Active map: `.paul/SPECIAL-FLOWS.md`, mode lite customized (2026-11-16): pstack enabled at stage `plan` (architect required at PLAN; interrogate, swarm optional; no APPLY-time pstack stops). uxui, design-research off; reflect passes, Security Audit off. Session rules R-4..R-8 apply: log deferred work → `.paul/DEBT.toml`; evaluate store at every gate.

---
*Created: 2026-11-15. Last updated: 2026-11-18 after v0.1 MVP Sandbox.*