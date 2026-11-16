---
description: "pricehub — milestone and phase structure"
type: Roadmap
about: "pricehub"
---

# Roadmap: pricehub

## Overview

From graduated design to a paying-customer sandbox: operator gates first (Gate 0 demand artifact, partner verification), then a contract-annex-first build (scaffold → auth/tenancy → billing → data plane → dashboard → ops), ending in the Phase-1 sandbox exit that PLANNING.md §13 defines. Phase 2 (public VN launch) and Phase 3 (expansion) follow in later milestones.

## Current Milestone

**v0.1 MVP Sandbox** (v0.1.0)
Status: In progress
Phases: 0 of 7 complete

## Phases

**Phase Numbering:**
- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with [INSERTED])

| Phase | Name | Plans | Status | Completed |
|-------|------|-------|--------|-----------|
| 0 | Gates & demand landing (operator + landing page) | 2 | Plans done; phase exit gated on ops/phase0 (0/9) + DEBT-001/005 | - |
| 1 | Contract annex & repo scaffold | 2 | Plans done; CI's real run = first push | - |
| 2 | Auth, tenancy & API keys | 3 | Plans complete (phase exit pending) | - |
| 3 | Billing (SePay/VietQR) | 4 | Plans complete (sandbox live run = DEBT-009) | - |
| 4 | Data plane (collector, ingest, cache, REST+SSE) | 4 | In progress (04-01 applying) | - |
| 3 | Billing (SePay/VietQR) | 4 | Not started | - |
| 4 | Data plane (collector, ingest, cache, REST+SSE) | 4 | Not started | - |
| 5 | Dashboard (8 views, vi/en) | 4 | Not started | - |
| 6 | Ops, hardening & sandbox exit | 3 | Not started | - |

## Phase Details

### Phase 0: Gates & demand landing

**Goal:** Gate 0 demand artifact exists (≥ 5 presales in real VND or ≥ 10 named commitments with provenance-sensitivity recorded) and Phase 0 verification gates produce their written artifacts.
**Depends on:** Nothing (first phase — operator work + one static page; no production code).
**Research:** Unlikely (operator verification; landing page is static).
**Design:** Before 00-01, run `open-design-lifecycle` on the landing from `.paul/design/reference-board-pricehub.md` + `.paul/design/specs/pricehub.md`; output at `.paul/design/opendesign/<slug>/`.

**Scope:**
- `gate0/index.html` — priced landing page + waitlist/presale form (must support real-VND collection mechanics; the instrument is **per-feed-shaped**: asks "which feed do you need first?" — the pick is the demand attribution; also records provenance-sensitivity per commitment)
- Phase 0 verification checklist artifacts (provider list/entities/servers, mt5api eval, standby policy, symbol mapping, distribution rights, MT5 disk audit, SePay×bank sandbox E2E, MoMo/ZaloPay status, international decision)

**Plans:**
- [x] 00-01: Gate 0 landing page + waitlist/presale tracker
- [x] 00-02: Phase 0 verification checklist runner + artifact templates

### Phase 1: Contract annex & repo scaffold

**Goal:** `CONTRACT.md` (error envelope, pagination, rate-limit contract, SSE stream contract, unified status schema, closed payment/subscription transition tables annotated exercised-vs-reserved, metric + alert definitions, admin routes) reviewed and frozen; repo scaffold buildable in CI.
**Depends on:** Phase 0 (Gate 0 passed; OQ7/metering unit resolved — feeds the annex).
**Research:** Unlikely (document + scaffolding).

**Scope:**
- `CONTRACT.md` (first deliverable — reviewed before any endpoint code)
- `.gitignore`, `docker-compose.yml` (dev incl. collector-sim), `docker-compose.prod.yml`, CI workflow with storage-policy + idempotency suites wired

**Plans:**
- [x] 01-01: CONTRACT.md annex (with owner review gate)
- [x] 01-02: Compose files + CI pipeline (green from first commit — gates scoped to existing packages)

### Phase 2: Auth, tenancy & API keys

**Goal:** Google OIDC login (production consent screen), sessions (revocable — store decision made in-plan), workspaces/roles (OQ18 extension point reserved), API keys (hashed, shown once), tenant isolation proven by test.
**Depends on:** Phase 1 (contract annex defines error envelope/session semantics).
**Research:** Unlikely (established OIDC patterns; library chosen in-plan).

**Scope:**
- OIDC flow + session store + CSRF; roles/authz; ApiKey service; tenancy models + migrations; member/role management APIs; activation-funnel event logging (G3 metric codepath)

**Plans:**
- [x] 02-01: OIDC + sessions + authz roles
- [x] 02-02: Tenancy models/migrations + member/role APIs
- [x] 02-03: API keys + activation events + isolation tests

### Phase 3: Billing (SePay/VietQR)

**Goal:** Plans/plan_versions, PaymentIntent lifecycle per closed transition tables, SePay webhook (ack-async 30 s, single-writer), reconcile cron (pendings + expired-unreconciled), invoices, audit, admin reconcile queue.
**Depends on:** Phase 2 (auth/roles for billing-plane permission separation).
**Research:** Likely (SePay sandbox behavior, webhook timing/signatures).

**Scope:**
- Billing domain + HTTP handlers; email module (receipts — provider per OQ13); idempotency suite incl. expired-but-paid + webhook-vs-cron race; sandbox E2E

**Plans:**
- [x] 03-01: Plans/plan_versions + PaymentIntent machine + storage
- [x] 03-02: SePay QR + webhook handler + single-writer enforcement
- [x] 03-03: Reconcile cron + admin queue + AuditEvent + Invoice skeleton
- [x] 03-04: Idempotency suite + sandbox payment E2E

### Phase 4: Data plane

**Goal:** One verified feed serving XAUUSD/BTCUSD: collector → versioned ingest → RAM cache → REST + SSE with provenance, route processing, `source_changed`.
**Depends on:** Phase 1 (contract annex) + Phase 0 artifacts (feed verified; ingest transport decided in-plan).
**Research:** Likely (mt5api adapter behavior, ingest transport implementation).

**Scope:**
- Collector (adapter/transport/poller/config, supervised service); ingest gateway (N-1 window, correlation IDs); RAM cache; catalog/quotes/status endpoints; entitlement middleware + rate limiter; SSE stream + stream tokens; route/failover processing; decimal-string conversion point

**Plans:**
- [ ] 04-01: Ingest gateway + RAM cache + route processing
- [ ] 04-02: Catalog/quotes/status endpoints + entitlement middleware + rate limiter
- [ ] 04-03: SSE stream + stream tokens + failover `source_changed`
- [ ] 04-04: Collector package + feed #1 config + E2E quote flow

### Phase 5: Dashboard

**Goal:** 8 views (auth, overview+playground, feeds, keys, usage, billing, settings, admin) in vi/en, reprinting visual direction one-motif (seed 1031134619), disclosure checklist live on its surfaces.
**Depends on:** Phase 2 (auth) + Phase 3 (billing) + Phase 4 (data plane APIs).
**Research:** Unlikely (established Next.js patterns; app-screen styling per direction sheet).
**Design:** Before the first view plan, run `open-design-lifecycle` for the 8 dashboard views (research rows first if the reference board needs a dashboard refresh); output at `.paul/design/opendesign/<slug>/`.

**Scope:**
- Next.js shell + i18n; typed contract client; all 8 views; playground bound to OQ17 decision + excluded/included explicitly in the activation metric

**Plans:**
- [ ] 05-01: Shell + i18n + auth + typed client + tokens
- [ ] 05-02: Overview/feeds/keys/usage views
- [ ] 05-03: Billing + checkout view (qr.md blueprint)
- [ ] 05-04: Settings + admin views + disclosure surfaces

### Phase 6: Ops, hardening & sandbox exit

**Goal:** PLANNING.md §13 sandbox acceptance green — alerting, runbooks, backups + restore drill, canary, full E2E suite, security scan, a11y, deploy pipeline.
**Depends on:** Phases 3–5 (surface complete).
**Research:** Likely (Windows supervision wrapper, backup tooling).

**Scope:**
- Alert bot (owner: in-core or sidecar — decided in-plan), runbooks (3 AM, reconcile), backup/restore drill, cutover checklist, canary, deploy job, dashboard tests, a11y pass

**Plans:**
- [ ] 06-01: Alerting + runbooks + backups/restore drill
- [ ] 06-02: Canary + deploy pipeline + security scan + a11y
- [ ] 06-03: Sandbox exit: §13 acceptance run + review-debt (R1–R7) closure pass

## Risks (from design review — `.paul/design/reviews/pricehub/consolidated_review_report.md`)

- **R1** Architecture diagram corrupted → redraw after alert/reconcile/status-page placement decisions (Phase 6 or with 04-01)
- **R2** Contract-closure claims need inline annotated tables (Phase 1, plan 01-01)
- **R3** ~15 missing owner files (mapped into Phases 2–4 scopes above)
- **R4** Dashboard auth contradiction (session vs API-key planes) — decided in Phase 2/5 planning
- **R5** Rendered-surface build gate + `design-tokens.json` generator — added to Phase 5 scope
- **R6** Phasing now applied (this roadmap); keep each phase buildable
- **R7** Gate 0 underspecified (discriminate/collect/consequence) — instrument fixed in Phase 0, plan 00-01

---
*Roadmap created: 2026-11-15 (derived from .paul/design/specs/pricehub.md + PLANNING.md)*
