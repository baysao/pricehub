# Stage 5 — Initial Zoom Out Review: `.paul/design/specs/pricehub.md`

Reviewer: egm-zoom-out (fresh context). Target: full file. Context sufficiency: PASS (objective and motivation determinable; traceable to sources; review history carried honestly).

**Overall:** the document holds together unusually well at altitude — the argument runs demand-gate (Gate 0) → supply verification (Phase 0) → contract-first build, and the Alternatives section records re-open triggers instead of burying rejections. The findings below are the places where the argument does not survive its own logic, plus the resolved-plan content that was lost in translation.

---

## Findings

### Major 1 — The Gate 0 instrument cannot produce the evidence that Alternative A's re-opening depends on
- **Affected scope:** G6, The Problem, Alternative A
- The doc rejects build-vs-buy "provisionally" and rules: "Ruling re-opens at Gate 0: if the demand artifact shows customers who don't need broker-specific pricing, this alternative wins on cost structure." But Gate 0's accept criteria are "≥ 5 presales or ≥ 10 named commitments" — a willingness-to-pay test for *feed-as-product*. A priced landing page selling broker feeds will collect demand for "gold prices" regardless of whether buyers care about broker-level provenance. Presales passing therefore does not rule on Alternative A; it can pass with provenance-sensitivity at zero. The concierge/discovery option *could* capture this, but the doc never says the artifact must record provenance-sensitivity per commitment. As written, the doc's own kill/re-open logic for its strongest challenge is decorative. Fix: add the discriminating question to the Gate 0 instrument, or reassign the Alternative A trigger to a test that can actually settle it.

### Major 2 — The WebSocket rejection rationale indicts SSE nearly word-for-word, yet SSE escapes the trigger
- **Affected scope:** Non-Goals, Alternative H, CUJ 3, file #18
- Alternative H is rejected as "the largest speculative surface in the plan — … for an audience with zero named users; the PRD's own dashboard doesn't consume it," and WS is deferred behind a paying-customer trigger. Every clause of that argument except machinery size applies to the SSE endpoint too: zero named users, the dashboard polls status rather than consuming the customer stream, and the first push consumer is hypothetical — the ruling's own Overview line even says "SSE (or polling) covers streaming," i.e., polling is the acknowledged sufficient substitute. The doc applies the paying-customer trigger to WS but ships SSE unconditionally in Phase 1, with its whole token/stream-token/slow-consumer/session-cap apparatus. Either state why SSE escapes its own logic (near-zero marginal cost on Go's net/http, value of fixing stream semantics in the contract annex early), or apply the same trigger — polling-only V1 is strictly simpler (no stream-token endpoint, no slow-consumer policy, no session caps). At the exact seam a reviewer will pull, the argument is inconsistent.

### Major 3 — Resolved-plan decisions survived review but did not survive translation into the doc
- **Affected scope:** Goals, Open Questions, Alternatives
- The doc declares PLANNING.md as its design basis, but three review-won decisions are absent: (a) the guardrail metrics — `needs_reconciliation` < 5% of payments/month, zero duplicate-webhook processing, poll-success ≥ 99% definition; (b) the payment-conversion secondary metric; (c) PLANNING.md Design Decision #14 — Phase 2 feed expansion is *demand-gated* (feed N added only when feed N−1's revenue covers its ~400–600k VND/month marginal cost, or the operator accepts the loss) plus the pre-expansion cost annex. A reader of this doc alone concludes Phase 2 expansion is verification-gated — the exact posture the review dismantled — and that billing has no numeric guardrail. Carry them as goals/notes or extend the delegation explicitly.

### Major 4 — The implementation plan builds surfaces whose controlling decisions are still open
- **Affected scope:** file #45, file #27, files #24/#34, OQ7/OQ9/OQ10/OQ17
- Three ordering conflicts between "Target Files" and the doc's own Open Questions: (a) the Overview "playground sub-view (live poll via short-lived in-browser token)" is a de facto pre-payment evaluation surface — precisely what OQ7 (trial/free tier) and OQ17 (what zero-entitlement accounts may query) exist to decide; it ships in Phase 1 with no recorded decision of what it may serve; (b) the Invoice entity ships with "sequential numbering" in Phase 1 while OQ10 is scheduled "before Phase 2" — if compliance imposes a scheme, Phase 1 numbering is the error-prone retrofit the review warned against; (c) the PaymentIntent lifecycle implements all nine states while the test plan admits `failed`, `refund_pending`, `refunded` are "reserved states marked unexercised" — refund policy is OQ9, undecided, so Phase 1 builds transitions that have no defined policy and will never run. Build the exercised sub-machine; extend when the OQs land.

### Major 5 — Standing YAGNI items are committed as unconditional Phase 1 scope without a stated trigger
- **Affected scope:** file #20, file #43, Components, Alternative C
- The doc defers the minimum-slice question to Gate 0 — but then commits the exact items the review flagged as speculative-scale as unconditional scope: five roles (PRD AUTH-05 explicitly permits a reduced set in MVP; the only hard requirement is billing-vs-API-key permission separation), and dual-locale vi/en dictionaries for a product whose V1 customer population is 100% Vietnamese by non-goal. If Gate 0 passes, these are defensible; if it re-scopes per Alternative C, they are scrap — yet unlike everything else in the doc, these items carry no Gate 0 contingency and no one-line trigger (e.g., "en locale when the first non-vi requirement appears"). Tie them to the Gate 0 outcome like the rest of the plan, or record the trigger.

### Nit 1 — Alert placement is contradictory
File #4 ("alert-bot sidecar" in prod compose) vs file #32 (`go-core/internal/alerts/bot.go` in-core). Pick one owner; if core owns alerting, no sidecar.

### Nit 2 — Slow-consumer vocabulary drift between doc and plan
CUJ 3 says "coalesced **or** dropped"; PLANNING.md says "coalesce **or** disconnect." "Dropped" is ambiguous (events dropped vs connection dropped) — a client-observable contract item. Keep the vocabulary identical until the contract annex fixes the one behavior.

### Nit 3 — The visual-direction block sits below the doc's altitude and references an unlisted artifact
Palette hexes, typeface weights, seed numbers, re-deal commands duplicate `direction.json` (verified consistent, but it is the source of truth). The doc needs the decision, the rejection rationale, and the token-source pointer — the rest belongs to the build phase. Separately, `design-tokens.json` is "generated from this direction at build time" but no generator or tooling appears anywhere in the 60-file plan.

### Nit 4 — The root README still promises WebSocket in V1
The WS deferral was propagated to the PRD (inline amendment note) and PLANNING.md (revision note), but the repo root README blueprint still lists the WebSocket auth plane and the six WS message names as the V1 interface. A fresh reader triangulating from README gets a different contract than this doc's.

### Nit 5 — OSS billing-engine reuse is never weighed in an otherwise thorough alternatives section
The doc weighs payment-rail aggregators vs direct integration but never weighs billing-engine reuse (Lago/OpenMeter-class) for the subscription/entitlement/metering machinery. Hand-rolling is probably right here — per-invoice VietQR webhook entitlement is niche and OSS engines assume recurring card billing — but the consideration is absent. Codebase-reuse vector checked separately: the repo is greenfield (docs only), so all reuse is ecosystem-level, and the ecosystem choices made (Go stdlib SSE, SePay, Google OIDC, shadcn/ui) are standard.

---

## What checked out under scrutiny (verified, not assumed)

- Gate 0 sequencing is real: the implementation plan states Phase 0a/0 produce no production code, so the full Phase 1 file plan is contingent, not immediate.
- The data plane is minimal and avoids premature optimization: RAM-only cache, no Redis/queue persistence, no k8s, ceilings documented as purchase criteria rather than promised (egress arithmetic checks out).
- OQ numbering (1–18) matches PLANNING.md exactly; the conditional G3 metric and its redefinition rule are carried faithfully.
- The contract-annex-first ordering (file #1 before any endpoint code) is enforced consistently across Goals, file plan, quality gates, and verification plan.
- The 60-file plan stays at module altitude — no pseudocode, signatures, or loop-level detail; anti-weeds passes.

**Severity summary:** 0 Blockers, 5 Major, 5 Nit. The Majors are all fixable with added sentences or small scope moves, not redesign.
