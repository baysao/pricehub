# Goldfish Annotated Review Report

**Target:** `.paul/PLANNING.md` (full file)
**Review set:** 6 Goldfish lenses (zoom-out, design critic, implementation-readiness, structural, comprehension, codebase-details) — full deduplicated analysis in `.paul/design/concepts_brief.md`
**Operator ruling (pre-gate):** adopt additive refinements (Gate 0 demand test, contract annex, demand-gated expansion, ops/disclosure annexes); defer strategic pivots (Product-B wedge, minimum-slice re-scope) to Gate 0 results.

## Prioritized Findings & AI Suggestions

### F01 [zoom-out] — Severity: High
* **Affected Scope:** Phase Breakdown (before Phase 0), Design Decisions
* **Discrepancy:** Nine supply gates, zero demand gates; demand validation deferred until after full platform build.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Valid per plan's own Evidence table; operator approved Gate 0 in ruling (c).
* **Proposed Edit:** Insert "Phase 0a — Gate 0 (demand artifact)" before Phase 0: priced landing page with waitlist, or N qualified discovery conversations in VN dev communities, or concierge presale (one feed, one endpoint, manual SePay invoice, hand-issued key); pass = written demand artifact (5 presales or 10 named commitments) before Phase 0 spend begins; also add as Design Decision #12.

### F02 [codebase-details + structural] — Severity: High
* **Affected Scope:** Phase Breakdown Phase 1, Quality Gates, Design Decisions
* **Discrepancy:** Contracts stop one level above implementable: no error schema, no WS message schemas, no transition tables, no metric arithmetic.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Converged finding of three lenses; operator adopted contract annex.
* **Proposed Edit:** Add CONTRACT.md annex as a named Phase 1 deliverable (before any endpoint implementation) covering: error envelope + code vocabulary + HTTP mapping + partial-success rules; pagination conventions + max-symbols guard; rate-limit headers (429, Retry-After, X-RateLimit-*); WS per-message schemas, subscribe/unsubscribe, heartbeat, close codes, version field in `subscription_ack`; per-endpoint response examples for status/usage/checkout/stream-token; closed payment+subscription transition tables (F03); metric table with type/labels/numerator/denominator; alert definitions. Add to Design Decisions as #13. Add Quality Gate: "Contract annex exists and reviewed before endpoint code".

### F03 [structural] — Severity: High
* **Affected Scope:** Data Model Notes, Phase 1, Open Questions
* **Discrepancy:** Payment/subscription state machines are enums without transition edges; `expired`-but-paid has no path; `needs_reconciliation` has no exits; cron only queries near-expiry orders; late-payment-renews-subscription undefined.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Money-in-bank-with-no-state-route is a real correctness hole; cron scope must widen.
* **Proposed Edit:** Add to Data Model Notes + Phase 1 contract annex: closed transition table per machine (from-state, event, guard, to-state, side-effects, actor); minimum edges: `expired → needs_reconciliation` (payment received post-expiry), defined exits from `needs_reconciliation`/`refund_pending`, cron coverage extended to expired-but-unreconciled orders within provider query window, cross-machine path "late payment renews subscription"; define `created` vs `pending` semantics.

### F04 [codebase-details] — Severity: High
* **Affected Scope:** Integration Points, Phase 1
* **Discrepancy:** Webhook contract one-sided: no rule for what the endpoint returns within SePay's 30 s window, no retry/dead-letter on processing failure, no webhook-vs-cron concurrency/transition-ownership rule (double-entitlement race).
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Idempotency tests exist but the contract that makes outcomes deterministic does not.
* **Proposed Edit:** Add to contract annex scope: ack-then-async webhook processing semantics, retry/dead-letter path, single-writer rule (webhook vs cron) for payment state transitions, out-of-order delivery handling (paid→refunded reversal).

### F05 [codebase-details + comprehension + implementation-readiness] — Severity: High
* **Affected Scope:** Data Model, Open Questions, Phase 1
* **Discrepancy:** Quota/metering undefined while `/v1/usage` and Usage view ship in MVP; no usage-counter entity; metering unit undecided and absent from Open Questions.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Entitlement middleware and Usage view depend on the unit; building before deciding guarantees rework.
* **Proposed Edit:** Data Model: add UsageCounter entity (per ApiKey per period, counter fields, reset cadence) — control-plane data, storage-policy compliant. Open Question #7 extended: metering unit (per call / per symbol / WS session-minutes) decided in the same pass as pricing, before Phase 1 checkout build; quota dimensions (rate, concurrent WS sessions, symbols/request) enumerated even if numeric values deferred.

### F06 [codebase-details] — Severity: High
* **Affected Scope:** Data Model
* **Discrepancy:** Webhook-dedup unique index on wrong entity (PaymentIntent instead of PaymentEvent); unmatched/rejected transactions have no storage; no AuditEvent on the manual-reconcile path; no Invoice entity while `/v1/billing/invoices` ships; no route-change history; ApiKey lacks label/last_used_at/scopes.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Guardrail "zero duplicate webhook processing" has no enforcement field; "unmatched payments" metric counts a quantity the schema cannot record; manual reconcile is the one human path granting entitlement bypassing verification — highest-value audit target.
* **Proposed Edit:** Data Model edits: `PaymentEvent.provider_transaction_id` (unique, nullable) + re-home dedup index; new `UnmatchedTransaction` entity (provider txn with no order — reconcile intake); new `AuditEvent` entity (actor, action, target, timestamp — mandatory on manual reconcile, key create/revoke, role change, entitlement grant/revoke); minimal `Invoice` skeleton (number, issue date, buyer fields nullable — VN e-invoice numbering is sequential, retrofit is error-prone); `RouteChangeEvent` append-only history with closed reason-code list; `ApiKey` += label, last_used_at, scopes (or explicit statement all data-plane keys equivalent).

### F07 [structural] — Severity: High
* **Affected Scope:** Data Model, Design Decisions
* **Discrepancy:** Entitlement model is feed-shaped; roadmap (P1 candles, P2 composite) is capability-shaped. `Plan.price_vnd` hardcodes currency.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Retrofitting {feed, capability} pairs after customers hold plans is a schema + customer-plan migration; currency-neutrality is free now.
* **Proposed Edit:** Model entitlement as `{feed_id, capability, region/purpose scope}` pairs with `quotes` as the only V1 capability and `candles`/`composite` as reserved values; rename to `price_minor` + `currency` columns.

### F08 [structural] — Severity: High
* **Affected Scope:** Data Model Notes, Security Considerations
* **Discrepancy:** "No durable market data" boundary undefined at edges (is request metadata market data?); quotes unreproducible → customer disputes permanently unresolvable, unacknowledged.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Undefined boundary rots the storage-policy test via ad-hoc relaxation; the ToS must state non-reproducibility before launch.
* **Proposed Edit:** Restate invariant precisely: "no market-data payloads (prices, bars, ticks) in durable stores; request, route, usage, and billing metadata are control-plane data and may be durable" — write into storage-policy test definition; add non-reproducibility clause to ToS/support runbook checklist before public launch.

### F09 [structural] — Severity: Medium
* **Affected Scope:** Data Model Notes, Open Questions
* **Discrepancy:** Route-counter lifecycle undefined: generation vs restarts, route-change definition, `source_instance_id` reuse, `feed_id`↔provider binding.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Wrong unstated guarantees teach customers to ignore change signals or break their id maps; both are breaking contract changes later.
* **Proposed Edit:** Data Model Notes: RouteState is control-plane storage (not RAM); generation is monotonic across restarts (epoch on manual reset only); route change = account/route switch, not same-account reconnect (same-account reconnect emits heartbeat recovery, not generation bump); `source_instance_id` never reused; feed_id↔provider binding decision added to Open Questions (record answer before Phase 2 public launch).

### F10 [structural + codebase-details] — Severity: Medium
* **Affected Scope:** API Surface
* **Discrepancy:** Namespace/naming drift: `/api/billing/payments/{id}/cancel` outside `/v1`; `age_ms: {observation, source_time}` vs DATA-05's `observation_age_ms`/`source_time_age_ms`; ingest protocol has no N-1 compatibility policy.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Free to fix today, breaking after launch.
* **Proposed Edit:** Normalize cancel route to `/v1/billing/payments/{id}/cancel`; align age-field naming to one shape across DATA-05 and §9.3; add protocol-version field to ingest messages with declared N-1 support window regardless of gRPC/WSS outcome.

### F11 [implementation-readiness] — Severity: Medium
* **Affected Scope:** Data Model Notes, Phase 1
* **Discrepancy:** `price_vnd`/plan mutable while invoices reference it — editing a price rewrites historical billing meaning.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Financial records are retained (PAY-09); decide before first paid order.
* **Proposed Edit:** Data Model note: plans are versioned (`plan_versions`) or freeze-and-create-new policy — pick one before Phase 1 checkout build; live plans immutable.

### F12 [implementation-readiness] — Severity: Medium
* **Affected Scope:** Security Considerations, Phase 1
* **Discrepancy:** Sandbox→production cutover reuses webhook contract; sandbox transaction ID could confirm production entitlement.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Cheap one-way door to prevent cross-environment entitlement.
* **Proposed Edit:** Security Considerations: environment-pinned `order_code` prefixes; refuse entitlements whose `provider_transaction_id` comes from the wrong environment; one-way cutover checklist in Phase 1.

### F13 [design critic + implementation-readiness] — Severity: Medium
* **Affected Scope:** Dependencies
* **Discrepancy:** Google OAuth app verification / consent-screen publishing absent; testing mode caps 100 users and expires tokens; unverified interstitial suppresses activation at the top of the funnel.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Multi-day external lead time the schedule doesn't carry.
* **Proposed Edit:** Dependencies table: add "Google OAuth production client + consent screen published to Production (owner, lead-time)" needed by Phase 1.

### F14 [implementation-readiness + codebase-details] — Severity: High
* **Affected Scope:** Deployment Strategy, Phase 1
* **Discrepancy:** Four continuous ops tasks absent (terminal babysitting hours, reconciliation labor, standby verification cadence, broker account lifecycle); no alerting destination named; no collector watchdog; backups unspecified (schedule/retention/off-host/restore drill); no NTP/log-retention/disk-guard.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** "VPS is the only cost line" is wrong — operator hours start at Phase 1; 3 AM silent-feed failure has no detector or page target.
* **Proposed Edit:** New "Operations" subsection under Deployment Strategy: alert channel = Telegram/Lark bot wired in Phase 1 (collector-heartbeat-absence + SePay-webhook-failure + stale-while-session-open alerts); collector runs as supervised auto-restarting service; weekly-hours estimate per task with named owner; standby verification cadence (monthly, before use); broker account lifecycle calendar; Postgres backup schedule + off-host retention + Phase 1 restore drill; NTP on both host classes; log levels/retention + disk-usage alert; deploy-cadence guidance (cache-empty restart gaps during market hours).

### F15 [implementation-readiness] — Severity: Medium
* **Affected Scope:** Risks, Open Questions, Phase 2
* **Discrepancy:** Entire billing plane rides one bank account via SePay; no fallback receiver; also SePay free tier = 50 txns/month ceiling.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Single account suspension kills revenue collection; ceiling is trivial money but should be stated, not assumed away.
* **Proposed Edit:** Risks: add billing-SPOF row (mitigation: business account + fallback provider decision before Phase 2); note SePay 50-txn free ceiling → 120k VND/mo STARTUP tier at scale; Open Question: fallback receiving account.

### F16 [implementation-readiness] — Severity: High
* **Affected Scope:** Phase Breakdown Phase 2, Design Decisions
* **Discrepancy:** Phase 2 feed expansion gated on verification artifacts only; marginal cost/feed ≈ 400–600k VND/mo ≈ 2–3 subscribers at 199k ARPU; topology (per-terminal vs consolidated VPS) undecided — a 2–4x cost swing.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Operator adopted demand-gated expansion in ruling (c); cost annex required before the biggest economic commitment.
* **Proposed Edit:** Phase 2: expansion rule "feed N added only when feed N−1's revenue covers feed N's marginal cost, or operator explicitly accepts the loss"; add cost-annex requirement (topology decision, warm/cold delta, per-feed marginal line) before Phase 2 approval; record as Design Decision #14.

### F17 [design critic] — Severity: High
* **Affected Scope:** Success Metrics, Open Questions
* **Discrepancy:** Activation metric presupposes trial/free tier; trial decision is Open Question #7; if no trial, the 10-minute metric is unachievable-by-design.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Metric is currently decidable-false depending on an unresolved question; precondition belongs in the metric definition.
* **Proposed Edit:** Success Metrics: add precondition line "stands only if OQ7 resolves to trial/free tier; if no trial, redefine as signup→first call within 24 h of payment confirmation, or add synthetic demo feed"; OQ7 moved from "before Phase 1 checkout" to "before metric approval".

### F18 [comprehension] — Severity: High
* **Affected Scope:** UI/UX Needs, Phase 1/2
* **Discrepancy:** Plan has a must-NOT-say list (PRD §18) but no must-SAY list assigned to customer surfaces; over-claims: "one schema for many brokers" headline (purchasable unit is one feed), "standby" implying broker-outage coverage (covers account failure only), provenance "exactly" while shipping `instrument_type: unknown`; missing disclosures: no history, deploy gaps, manual renewal, stale definition with published numbers, VN-only enforcement point, undecided pre-payment evaluation surface.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** The plan's honesty lives in documents customers never see; each gap becomes support load or distrust at the moment of maximum blame.
* **Proposed Edit:** New "Customer disclosure checklist (must-say)" subsection under UI/UX Needs, each item assigned to a surface: feed-as-product unit of purchase (Feeds view + headline copy); account-failover vs broker-outage layers (Feeds view); metadata verified-vs-unknown as catalog attribute (before checkout); "no history of any kind — persist client-side" (signup + checkout + docs); deploy/restart gap signal (status endpoint + docs); "one-period payment, renewal manual" (checkout copy + subscription view countdown); stale definition with per-feed published numbers (API catalog); VN-only communication point + non-VN visitor behavior (signup vs checkout — decision in Open Questions); pre-payment evaluation surface (which endpoints zero-entitlement accounts can query) added to Open Questions.

### F19 [codebase-details] — Severity: Medium
* **Affected Scope:** Success Metrics, Phase 1
* **Discrepancy:** "Poll success ≥ 99%" has no numerator/denominator/failure taxonomy/market-open source; no session-calendar field on Feed.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Two engineers would implement different counters; every alert inherits the ambiguity.
* **Proposed Edit:** Contract annex: define poll attempt/success/failure taxonomy + market-open source of truth (per-broker session calendar on Feed entity config) before collector code.

### F20 [codebase-details] — Severity: Medium
* **Affected Scope:** Deployment Strategy, Phase 2, Dependencies
* **Discrepancy:** Status communication is a Phase 2 name-bullet; status page cannot live on the failing VPS; incident channel undecided; correlation IDs / log-field allowlist absent; health/readiness semantics + synthetic canary undefined.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** For a no-SLA product, communication is the trust substitute; log-hygiene rule without an allowlist defaults to logging nothing useful.
* **Proposed Edit:** Dependencies: externally hosted status page + incident notification channel (before Phase 2); ops annex: log-field allowlist (feed_id, instrument, route generation, ages, sizes — never values) + poll-batch correlation IDs (ingest transport must propagate them); readiness rules per component + canary probe polling `/v1/quotes/latest` end-to-end.

### F21 [structural] — Severity: Medium
* **Affected Scope:** Data Model Notes, Operations
* **Discrepancy:** Per-feed config knobs (TTL/stale/polling/standby mode) coupled but unvalidated (legal config that flaps status); no hot-reload semantics; instrument mappings verified once, ever.
* **AI Suggestion:** PROPOSE FIX
* **Justification:** Config is deployable artifact, not live DB edit; mappings drift broker-side over years.
* **Proposed Edit:** Data Model Notes: feed config is a versioned schema with cross-field constraints (stale ≥ polling, TTL ≥ stale) deployed as reviewable artifact with defined hot-reload semantics; ops annex: periodic (monthly) instrument-metadata re-verification runbook.

### D1 [zoom-out] — DECLINE (recorded)
* **Discrepancy:** Product-A/Product-B split; recommendation to pivot the wedge to VN-billing rail.
* **Justification:** Operator ruling (c): strategic pivot deferred to Gate 0 results. Recorded in concepts_brief.md Alternatives.

### D2 [zoom-out] — DECLINE (recorded)
* **Discrepancy:** Minimum-slice re-scope: no WS, no dashboard, API-key-only auth, one role, VN-only UI.
* **Justification:** Same ruling — approved PLANNING.md stands; Gate 0 outcome informs re-scope. Recorded in Alternatives.

### D3 [zoom-out] — DECLINE (recorded)
* **Discrepancy:** vi/en i18n and five-role RBAC on day one serve non-existent audiences.
* **Justification:** Low-cost decision already made in approved plan; revisit with first team-sized customer (noted in plan's Out of Scope / P1).

## Summary

* PROPOSE FIX: 21 findings (F01–F21)
* CONTEST: 0
* ESCALATE: 0
* DECLINE: 3 (D1–D3, recorded in `.paul/design/concepts_brief.md` Alternatives)

Status: resolved (2026-11-15 — operator chose auto-accept; all 21 PROPOSE FIX items applied to `.paul/PLANNING.md`; 3 DECLINE items recorded in concepts_brief.md Alternatives; README.md contract refreshed).
