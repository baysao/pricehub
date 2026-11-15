# pricehub

* **Author:** Vu Tran (operator) — SEED ideation + EGM brainstorm
* **Date:** 2026-11-15

---

## Round 2 — OQ7 pricing/trial/metering drill (2026-11-15)

**Hypothesis ruled in drill:** single flat plan ~US$30/mo (integer VND ≈750–780k pinned before checkout), all live feeds included; 7-day trial entitlement at signup (no card), full dark on expiry, no grace, no free tier; metering = call counter + one per-plan rate limit. Resolves OQ7/OQ8/OQ17.

**Zoom-out lens findings (full report in session; other lenses paused by operator) — operator ruled 2026-11-15: the two must-not-survive items ADOPTED (per-feed-shaped Gate 0 instrument; 72-h payer renewal window, trial stays zero-grace); the four parked recommendations remain pending ruling:**

- **Must-not-survive #1 — Gate 0 instrument mismatch (conditional blocker):** a flat "every feed included" presale validates generic data demand (aggregators serve it at $10–80/mo), not broker-specific demand — it cannot settle Alternative A. Fix at zero cost: make the Gate 0 artifact per-feed-shaped ("which feed do you need first?" is the demand attribution), use the concierge presale (per-feed by construction), or defer OQ7 *structure* until after Gate 0 (the plan's own deadline is "before Phase 1 checkout," which Gate 0 precedes).
- **Must-not-survive #2 — zero grace for the payer cohort:** correct for trial-expired-never-paid; self-inflicted churn for customers who already paid on manual per-invoice rails (bank transfers lag days). Fix: one extra transition edge — 72 h serve window post-`current_period_end` for payers ("renewal due" status) — vs zero grace for trial expiry. If grace is truly zero, `past_due` is a dead state: delete or mark reserved-with-no-edges.
- **M — Landing line "every feed included"** collides with feed-as-product disclosure (catalog size 1: "every" = 1) and fights the feed-2 gate (bundle ratchet). Sell the differentiator instead: "Exness's own XAUUSD quotes, provenance-tagged, 750,000₫/month after a 7-day trial"; scope breadth claim to the live catalog; future-feeds promise at most ToS-level.
- **M — Don't materialize all-feeds entitlement per feed:** resolve at check time from the plan spec (`plan.all_feeds → grant any live feed`); materialize the day a second SKU shape exists. Avoids the "feed live, rows missing" 403 failure mode and the backfill hook.
- **M — Trial abuse is benign; notification is the hole:** accept metric noise (document in metric definition); no ban surface until a real abuser exists; **pull OQ13 (email provider) forward to "before trial launch"** — a trialist who integrates on day 5 discovers expiry through a dead integration.
- **N — "One rate-limit number" is false simplification:** rate limit, concurrent-stream cap, and symbols/request are separate knobs; pin the *mechanism* in the annex, keep values as plan/feed config until usage data exists.
- **N — 750k anchor is cost-derived:** true break-even nearer 2–3 subscribers (shared fixed costs); let Gate 0's feed-pick data inform the final structure (flat vs per-feed SKU).
- **N (operator's call):** Overview playground can point at the collector-sim as a non-purchasable demo feed — keeps expired accounts a working "see it run" surface for near-zero code.

**What survives:** one plan before demand data; monthly-only; live-data trial resolving OQ17; metering-as-counter (no overage); full dark as the *default* posture; per-invoice no-card constraint respected end to end.

## Overview

pricehub is a market-data SaaS for Vietnamese fintech developers. The operator runs MetaTrader 5 terminals connected to 4–5 broker feeds (candidates: GTC, Markets4you, Exness, Vantage, RoboForex) and sells normalized XAUUSD/BTCUSD quotes through one versioned REST/WebSocket API. Customers get per-feed provenance (provider, feed, route, timestamps, data age), a Google-login dashboard, API-key access, and Vietnam-native billing (dynamic VietQR via SePay webhook for the bank channel; MoMo/ZaloPay only after merchant approval).

V1 is deliberately narrow: Vietnam-only customers, best-effort data with no SLA, no durable market-data storage (RAM cache, short TTL), failover only within a single feed's account pool, and no cross-broker price mixing. Nine Phase 0 verification gates (broker/terminal verification, mt5api evaluation, SePay×bank E2E, MT5 disk-write audit) stand between this plan and any production code.

Confirmed constraints from the operator during ideation drilling:
- **Demand is unvalidated.** No pilot customers, design partners, or named users exist today.
- **VPS hosting is the dominant cost line.** The exact figure depends on expansion/backup choices; SePay and email costs are negligible by comparison.
- **Broker redistribution rights are operator-asserted as settled** — accepted as a user-owned risk and excluded from review scope.
- **Stack:** Go core · Python/mt5api collector on Windows VPS (VN region) · Next.js dashboard · self-hosted PostgreSQL (control plane only) · Docker Compose on VN VPS, scale global later.

## Analysis

Six Goldfish lenses reviewed the plan (zoom-out, design critic, implementation-readiness, structural, comprehension, codebase-details). Findings below are deduplicated; severity reflects the reviewers' consensus. Four findings survived as blockers, and they compound: the plan is operationally rigorous on the supply side and unexamined on the demand side, and its contracts stop one abstraction level above implementable.

### Blocker 1 — Build-vs-buy was never weighed, and the demand test is deferred until after the platform exists

The substitutes are real and cheap. BTCUSD: Binance/Coinbase public streams are free, authless, tick-level — a best-effort MT5-pollled snapshot cannot beat free real-time crypto. XAUUSD for display use: Twelve Data / Finage / TraderMade-class aggregators sell normalized gold quotes for tens of USD/month. The "run MT5 for you" layer itself already exists as a product (hosted MT5 gateways such as MetaApi) — a direct ~90% substitute for the collector fleet with no Windows VPS and no mt5api risk. Meanwhile the plan's own evidence table marks demand as an unvalidated assumption and defers validation to Phase 2 launch metrics — after the full platform (OIDC, workspaces, 9-state billing machine, 8-view dashboard) is built. The chosen activation metric measures onboarding friction, not willingness to pay.

Reviewers' counter-proposal: invert the sequencing. The cheapest demand tests cost days — a priced landing page with a waitlist, named commitments from VN fintech communities, or best of all a concierge presale (one feed, one endpoint, manual SePay invoice, hand-issued key). Ten paying customers on a hand-built stub beats a 60% activation rate on a full platform. Add a **Gate 0 demand artifact** before Phase 0's supply spend.

### Blocker 2 — The plan conflates two products, and the defensible one is not the expensive one

**Product A: broker-specific MT5 data.** Weak moat (free demo accounts + one EA replicate it; hosted gateways resell it; aggregators substitute display use cases), high fixed cost (the terminal fleet), capped value (history forbidden by policy, so the features customers historically pay for are all out of scope). Whoever genuinely needs *Exness's* price already has the terminal; a signal service can replicate the relay with one VPS. The provenance machinery (route_generation, source_instance_id) is supply-side artifact — the solution describing itself, not a stated customer need.

**Product B: VN-native billing on any data.** A real gap — VN developers without international cards cannot easily subscribe to foreign data APIs — near-zero cost (the SePay/dynamic-VietQR research is the one component reviewers rated "keep nearly as written"), and fully separable from broker terminals. The plan builds Product A's infrastructure first and treats Product B as a checkout detail. If any wedge survives demand validation, reviewers judge it is B — and B is testable in two weeks with a landing page and a stub API, with the fleet decision made afterward by people who have been paid.

Corollary (YAGNI cluster): for zero customers, the minimum slice is one feed, one terminal, one process serving `/quotes/latest` with an API-key allowlist, REST + polling or SSE (the first WS consumer is hypothetical — the PRD's own dashboard doesn't use it), no dashboard (keys by hand, checkout page from qr.md), API-key-only auth, VN-only UI, one role. Phase 1 as planned builds multi-tenant scaffolding, five roles, vi/en i18n, and nine payment states ahead of any evidence anyone converts.

### Blocker 3 — The contracts stop one abstraction level above implementable

The documents enumerate states, fields, and metric *names*, but not transitions, wire shapes, or arithmetic. Concretely (multiple lenses converged):

- **State machines are enums, not closed machines.** No transition edge is defined for either the 9-state payment machine or the 6-state subscription machine. Specific holes: `created` vs `pending` both initial with no trigger; **`expired`-but-paid has no defined path** (the reconciliation cron only queries orders *nearing* expiry — a lost webhook leaves money in the bank with no state route); `needs_reconciliation` has no defined exit; the cross-machine path "late payment renews subscription" is the least defined edge and the one the product depends on.
- **The error schema is undeclared.** PRD §9.3 shows `"errors": []` with no object shape, code vocabulary, HTTP-status mapping (401 vs 403, stale vs unavailable), or partial-success rules for multi-symbol requests. Every integrating customer hits this on day one; every endpoint implementation blocks on it.
- **WS message schemas don't exist** — six message names, no payloads, no subscribe format, no heartbeat interval, no close codes, no version field. The slow-consumer policy ("coalesced or disconnected") is client-observable and undecided.
- **The webhook contract is one-sided.** Inbound verification is fully specified; outbound obligations (what the endpoint returns inside SePay's 30-second window, retry/dead-letter on processing failure, out-of-order delivery) are not. No concurrency rule prevents the webhook and the reconciliation cron from granting entitlement twice — the idempotency *tests* exist but the contract that makes those outcomes deterministic doesn't.
- **Quota/metering is undefined while `/v1/usage` ships in MVP.** No usage entity in the data model, no metering unit (per call? per symbol? WS session-minutes?), no rate-limit headers. The webhook-dedup unique index sits on the wrong entity (PaymentIntent, not PaymentEvent); unmatched/rejected transactions have no storage at all, so the admin reconcile queue has nothing to show for them.
- **Three of the plan's own acceptance metrics are unverifiable as written:** "zero duplicate webhook processing" (no enforcement field), "poll success ≥ 99%" (no numerator/denominator/failure taxonomy/market-open source), "reconciliation drains < 24 h" (no timestamps anywhere). And the 3 AM scenario — a feed silently stops ticking — has no detector (heartbeat numbers unstated), no alert channel (none named anywhere), no watchdog (collector supervision unspecified), no runbook.
- **No API reference exists on any phase's deliverable list.** No OpenAPI spec, no quickstart, no playground. For an API product this is a launch blocker currently owned by nobody.

Reviewers' counter-proposal: one **contract annex** (CONTRACT.md or PRD §9.5+) holding the error model, pagination, rate-limit headers, WS message schemas, per-endpoint response examples, the closed payment/subscription transition table with transition ownership, the metric table with numerators/denominators, and alert definitions. Roughly half the findings collapse into that single artifact.

### Blocker 4 — No cost model, and the ops labor is misclassified as Phase 2 features

"VPS is the only cost line" was asserted without numbers. Grounded estimates: Windows VPS (2 vCPU/4 GB, VN) ~300–600k VND/mo fits 2 MT5 terminals; Linux core ~150–400k; SePay free tier caps at **50 inbound transactions/month** (then 120k VND/mo). Terminal count is the swing factor: 4–5 feeds × primary+standby = 8–10 terminals; topology ambiguity (per-terminal VPS vs consolidated) is a 2–4x cost swing the plan never decides. Derived economics: **marginal cost per added feed ≈ 400–600k VND/mo ≈ 2–3 subscribers at a 199k VND price point** — a feed that doesn't attract 2–3 paying subscribers loses money, yet Phase 2 expansion is gated on verification artifacts only, never demand or unit economics.

Separately, four recurring tasks are continuous labor from Phase 1, not Phase 2 deliverables: terminal babysitting (session kicks, terminal auto-updates breaking the Python bridge, symbol renames; realistic 1–2 h/week at one feed, 3–8 h/week at 4–5), the reconciliation queue (rated "high (routine)" by the plan's own risk table — a standing half-day/week once customers exist), standby verification cadence (warm standbys drift; cold standbys fail at failover time), and broker account lifecycle (KYC re-verification, inactivity closures). No alerting destination is named anywhere in the plan. And the entire billing plane rides on **one bank account connected to SePay** — a suspension kills revenue collection with no fallback receiver.

### Major findings (deduplicated)

- **Route-counter lifecycle undefined** (structural): does `route_generation` survive core restarts? Can `source_instance_id` be reused? Either wrong answer teaches customers to ignore the change signal or breaks their id-maps. Also undecided: is `feed_id` a permanent SKU whose provider may be swapped, or bound to that provider forever?
- **Entitlement model is feed-shaped; the roadmap is capability-shaped** (structural): P1 candles and P2 composite need `{feed, capability, region}` pairs, not feed booleans; retrofit after customers hold plans is a data migration. Make `Plan.price_vnd` currency-neutral (`price_minor` + currency) now — free with zero customers.
- **The "no durable market data" invariant has soft edges** (structural): is request metadata (symbol/timeframe/range for quota metering) "market data"? Undefined, so the automated storage-policy gate will false-positive or rot. And the invariant makes every quote unreproducible — customer data disputes become permanently unresolvable, which the ToS must state before launch.
- **Per-feed config knobs are coupled but modeled as independent values** (structural): TTL 30s + stale 10s + polling 1s is legal config that produces status flapping; no cross-field validation, no hot-reload semantics, and instrument mappings are verified once, ever (Phase 0) with no re-verification cadence.
- **Namespace/naming drift already exists inside the plan** (structural + codebase-details): `/api/billing/payments/{id}/cancel` outside `/v1`; `age_ms: {observation, source_time}` vs DATA-05's `observation_age_ms`/`source_time_age_ms`; WS has no version negotiation; the collector↔core ingest protocol has no N-1 compatibility policy across independent deployments.
- **Plan price immutability** (implementation-readiness): `price_vnd` is mutable while invoices reference the plan — editing a price rewrites historical billing meaning. Freeze-and-create or plan_versions, decided before the first paid order.
- **Sandbox→production cutover + OAuth publishing** (implementation-readiness + design critic): environment-pinned order codes so a sandbox transaction can never confirm a production entitlement; Google consent screen must be published to Production (testing mode caps 100 users, expires tokens weekly) — unverified-app interstitial suppresses the activation metric at the top of the funnel.
- **Expectation management is missing its must-SAY list** (comprehension): PRD §18 lists what not to claim; nothing assigns the honest refusals to customer-visible surfaces. Three positioning over-claims: the headline ("one schema for many brokers" — the purchasable unit is one feed), "standby" (covers account failure only; a broker outage takes both down, disclosed nowhere), and provenance ("know exactly what you're getting" while shipping `instrument_type: unknown`). Missing disclosures: no history of any kind (persist client-side), deploy/restart quote gaps, manual per-invoice renewal (whose only safety net — email — is an unchosen dependency), stale definition with published numbers, VN-only enforcement point, and the undecided pre-payment evaluation surface (no trial decision = pay before you can evaluate data quality).
- **API surface holes** (codebase-details + design critic): pagination/list caps undefined everywhere; max-symbols guard missing; stream-token TTL/single-use/concurrent-session caps unspecified (unbounded token creation = unbounded connection load on one VPS); status exists in three places (quote payload, status endpoint, WS) with no shared schema; admin reconcile routes unnamed; no invoice entity while `/v1/billing/invoices` ships in Phase 1 (VN e-invoice numbering is sequential — retrofit is error-prone); no audit-log entity on the manual-reconcile path — the one human path that grants entitlement bypassing automated verification; idempotency-key semantics orphaned (scope, TTL, conflict behavior, which endpoints require them); mapping changes have no generation/deprecation policy while customers hardcode `digits`/`tick_size`.

### What survived scrutiny (checked, not challenged)

The SePay/dynamic-VietQR research and its security rules (backend-only confirmation, integer VND, idempotency, reconciliation-on-mismatch) — sound and cheap, keep nearly as written. The mt5api evaluation gate and swappable collector adapter. Phase 0's supply gates individually. Out-of-scope discipline (no trading, no composite, channels hidden until approved). Payment-integrity posture (webhook-only confirmation, state separation) and the three-auth-plane split. The no-replay WS stance is at least explicit, even if its client consequences are not yet documented.

## Goals vs. Non-Goals

* **In-Scope Goals (V1):**
  - Google OIDC signup/login; workspace + roles; API-key management (hashed, shown once)
  - One or more verified broker feeds with primary/standby accounts, in-feed failover emitting `source_changed`
  - REST latest-quote API + best-effort WebSocket stream for XAUUSD/BTCUSD per feed availability
  - RAM quote cache with per-feed TTL/stale config; no market data in any durable store
  - SePay + dynamic VietQR checkout with server-confirmed, idempotent entitlement activation
  - Admin reconciliation queue for `needs_reconciliation` payments; vi/en dashboard
* **Out-of-Scope Non-Goals (V1):**
  - Trading/order placement; cross-broker composite feed or best bid/offer
  - Tick history/candles storage, replay, tick-completeness guarantees
  - Customer SLA or latency guarantees; auto-renewing subscriptions via QR/wallet
  - International customers and card payments (Phase 3); customer-operated MT5 connections (Phase 3)
  - MFA/enterprise SSO (P1 on demand)

## Alternatives Weighed

- **Build vs buy (data source):** use an existing market-data API provider instead of operating MT5 terminals — not weighed in depth during ideation. Goldfish zoom-out challenged this hard: free crypto streams (BTCUSD), aggregator subscriptions (XAUUSD display), and hosted MT5 gateways substitute most stated use cases at a fraction of the cost. **Verdict pending operator decision** — the recommended demand test would settle it.
- **Product wedge: broker-data infrastructure (Product A) vs VN-billing rail on any data (Product B)** — raised by review; the plan as approved builds A first. Verdict pending operator decision.
- **Full platform first vs minimum slice + concierge presale** — operator chose full platform (via SEED plan); reviewers recommend a Gate 0 demand artifact (priced landing page, waitlist, or presale) before Phase 0 spend. Verdict pending.
- **Payment rails:** full payment aggregator vs direct per-channel integration vs SePay webhook + dynamic VietQR — chose SePay: near-zero platform cost, sandbox, webhook-based server confirmation; aggregator/VietQR-API fees deferred until scale requires them.
- **Static QR vs dynamic per-order QR:** chose dynamic per-order QR with unique `order_code` + integer-VND amount; static QR rejected because it cannot support safe automated entitlement.
- **Core hosting:** global cloud (SG region, managed services) vs VN-region VPS — chose VN VPS first (latency in-country, residency, cost); global scaling deferred; Docker keeps the core portable.
- **Stack choice:** Go+TypeScript (team skills) chosen for core/dashboard; Python chosen for the collector because `mt5api` is Python-first and runs beside the MT5 terminal.
- **WebSocket vs REST+SSE in V1:** reviewers recommend REST + polling/SSE for V1 (the plan's own dashboard doesn't consume the customer WS); WS deferred until a paying use case needs push. Verdict pending operator decision.
- **Skill loadout:** PAUL adopted; AEGIS declined by operator decision (revisit before public launch); ui-ux-pro-max optional for dashboard phases.

## Key Decisions & Staging for Next Steps

1. "Unified" = schema normalization + failover within one feed; never cross-broker mixing; provenance always exposed.
2. Three-part stack split forced by the product: Windows collector (mt5api), Go core, Next.js dashboard.
3. VN-region VPS first, global later; Docker Compose + self-hosted Postgres; no k8s at MVP scale.
4. Payments: SePay + dynamic VietQR; per-order QR, backend-only confirmation, cron reconciliation every 5–15 min; underpaid/overpaid → `needs_reconciliation`, never auto-activated.
5. Entitlement only after server-confirmed payment — redirect/screenshot/manual claim never activates.
6. No durable market data; RAM cache TTL 30 s starting value, per-feed configurable; "no durable storage" wording pending MT5 disk-write audit.
7. Collector is outbound-only (dials core over TLS); no inbound ports; broker credentials never leave the VPS.
8. Three auth planes: Google OIDC session (dashboard), API key (data API), short-lived stream token (WS).
9. V1 customers are Vietnam-only (assumed from PRD §15; confirm before Phase 2).
10. MoMo/ZaloPay hidden until merchant-approved + production-webhook-tested.
11. Success metric: signup → first authenticated API call < 10 min for 60% of month-1 signups; guardrails: `needs_reconciliation` < 5%/month, zero market-data persistence.
12. *(From review — pending operator ruling)* Phase 2 feed expansion should be demand-gated (feed N added only when feed N−1's revenue covers its marginal cost), not verification-gated.
13. *(From review — pending operator ruling)* One contract annex (error model, WS schemas, closed payment/subscription transition tables, metric definitions, alerting) written before Phase 1 build.

**Staging:** after the operator rules on the blockers above, accepted refinements merge back into PLANNING.md (via `/egm-resolve`), then this brief feeds `/egm-draft`, which writes the formal design doc at `.paul/design/specs/pricehub.md`.
