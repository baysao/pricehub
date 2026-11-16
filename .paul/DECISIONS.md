# Decisions

<!-- One entry per decision, newest last. Never edit a decided entry: supersede it
with a new entry that names the old id. -->

## D-001: V1 ships REST + SSE; WebSocket deferred behind a paying-customer trigger
- **Date:** 2026-11-15  **Plan:** pre-PAUL (design finalization)  **Status:** decided
- **Decision:** Phase 1 implements REST + SSE only; WS message schemas stay in the contract annex as a reserved appendix; WS ships when a paying customer demonstrably needs push or a poll-rate bottleneck appears.
- **Why:** WS was the largest speculative surface for an audience with zero named users; the PRD's own dashboard doesn't consume the customer stream. Alternative H in the design doc.
- **Evidence:** `.paul/design/specs/pricehub.md` → Alternative H; PLANNING.md revision note; operator ruling in session.

## D-002: SePay webhook + dynamic VietQR is the V1 bank-payment rail
- **Date:** 2026-11-15  **Plan:** pre-PAUL (ideation)  **Status:** decided
- **Decision:** Per-order QR (env-pinned order_code, integer minor units), backend-only confirmation, ack-then-async webhook with single-writer rule vs the 5–15 min reconcile cron.
- **Why:** Near-zero platform cost with sandbox; satisfies the backend-confirmed-payment invariant; aggregator/VietQR-API fees deferred to scale.
- **Evidence:** `docs/qr.md`; PLANNING.md Design Decisions #4; concepts_brief.

## D-003: Gate 0 demand artifact precedes all Phase 0 verification spend
- **Date:** 2026-11-15  **Plan:** pre-PAUL (design review R7)  **Status:** decided
- **Decision:** ≥ 5 presales (real VND) or ≥ 10 named commitments — with provenance-sensitivity recorded per commitment — before broker/terminal verification money is spent; Alternative A/B/C re-rules on its outcome.
- **Why:** Demand is the plan's largest unvalidated assumption; the gate is the cheapest kill-switch.
- **Evidence:** `.paul/design/specs/pricehub.md` → Phase 0a + Alternative A; consolidated_review_report.md.

## D-004: OQ7/OQ8/OQ17 resolved — flat all-feeds plan, 7-day trial, split grace posture
- **Date:** 2026-11-15  **Plan:** pre-PAUL (OQ7 brainstorm round 2)  **Status:** decided
- **Decision:** Single flat plan ~US$30/mo (integer VND ≈750,000 pinned before checkout), all live feeds included; 7-day trial entitlement at signup (no card); trial expiry = zero-grace full dark; paying-customer renewal = 72-hour "renewal due" serve window post-`current_period_end`; metering = call counter + per-plan rate limit (values = config, mechanism in annex); Gate 0 instrument is per-feed-shaped ("which feed do you need first?" = demand attribution).
- **Why:** Trial data serving is near-zero marginal cost (per-feed polling, shared RAM cache); full dark is correct for trial-expired-never-paid, but zero grace for already-paying customers on manual bank rails is self-inflicted churn (review zoom-out M4); a flat "every feed" presale validates generic demand, so the instrument asks the per-feed pick (zoom-out F1).
- **Evidence:** concepts_brief.md → Round 2 (zoom-out findings, operator adoption); PLANNING.md → Design Decision #15.
- **Parked (recommended by review, not yet ruled):** all-feeds entitlement resolved at check time vs materialized per feed; OQ13 email pulled forward to before trial launch; rate-limit values as config vs pinned; playground against collector-sim demo feed.

## D-005: Gate 0 instrument mechanics: contact template + static bank QR, presale = prepaid month at 750.000₫
- **Date:** 2026-11-15  **Plan:** 00-01 (plan-time routing questions)  **Status:** decided
- **Decision:** The landing captures submissions as a client-built template (copy-to-clipboard + prefilled mailto draft) reconciled manually in `gate0/GATE0-TRACKER.csv`; no form endpoint, no third-party form service. Presale (real VND) = prepaid first month at exactly 750.000₫ via the operator's static bank QR with ASCII memo `PH<FEED><YYMMDD>`; waitlist = named commitment.
- **Why:** Zero third-party dependency keeps demand data with the operator (the artifact's integrity is the point of Gate 0); the amount exactly matching the page figure makes reconciliation exact-match; real money moving at Gate 0 is the demand signal.
- **Evidence:** plan `.paul/phases/00-gates-demand-landing/00-01-PLAN.md` Facts; `gate0/README.md` counting rules; DEBT-001 carries the real assets.

## D-006: Inspector direction-owned carries kept on the Gate 0 landing
- **Date:** 2026-11-15  **Plan:** 00-01 (apply, design gate)  **Status:** decided
- **Decision:** design-taste-frontend house-rule FAILs that contradict the dealt direction (mono data face, eyebrow labels, hairline feature bands, outlined chips/quote card, drawn-check chip icons, photography ban, motion limited to crossfade + ticker, sentence-band composition) are kept as direction carries per plan AC-1 fidelity to the QA-passed export. Real fixes applied in-scope: hero h1 measure 22ch→28ch, feature-band spacing tightened, index numbers removed, `data-ui` on the ticker + quote card (real product fragments per DESIGN.md), feature copy trims for the two-line rule, contact-line sizing overrides.
- **Why:** The plan pins AC-1 to DESIGN.md and protects hero copy/pricing figure/FAQ content/stats band/ticker format; the doctrine rule is "report a clash", and the clash is reported with the inspector's own measurements.
- **Evidence:** `.taste-skill/inspect/report.json` (final 9 FAIL / 6 WARN, each traced to DESIGN.md or an operator call); lint 0 FAIL; screenshots reviewed over two critique rounds.

## D-007: Plan 00-01 checkpoints resolved by agent-verified browser evidence; real operator assets remain DEBT-001
- **Date:** 2026-11-15  **Plan:** 00-01 (checkpoint:human-action + checkpoint:human-verify)  **Status:** decided
- **Decision:** Operator instruction ("use obscura mcp to solve it") resolves the checkpoints via browser automation evidence: full waitlist + presale flows, keyboard pass (radiogroup arrows, tab order, Enter submit, 2px gold focus outline), reduced-motion pass, desktop + mobile renders, zero console errors. The genuinely manual assets (bank QR image, account number/recipient, receive channel, refund-window confirmation) cannot be fabricated and remain owed under DEBT-001 (event-gated, checked by command). AC-6's "pause control present" clause is interpreted per the export's reduced-motion design: the static row is manually scrollable and the pause control hides because there is no motion to pause; content stays fully accessible.
- **Why:** Evidence replaces self-report (prove-it-works); a pause control over a static animation is a dead control; the deploy act itself is the operator's (plan SCOPE LIMITS: no deployment in this plan).
- **Evidence:** Playwright + obscura runs 2026-11-15 (flows, keyboard, reduced-motion, mobile memo PHEXN261115); `gate0/README.md` before-you-deploy checklist; DEBT-001.

## D-008: Presale surface gets a guidance-mode security review before Phase 0 exit
- **Date:** 2026-11-15  **Plan:** 00-02 (unify reflect panel)  **Status:** decided
- **Decision:** The Gate 0 landing is a payment-adjacent PII trust surface (it collects free-form contact strings and prints exact real-money payment instructions with a memo code the operator reconciles against), so config.md's trust-surface rule applies regardless of the client-side-only narrowing in 00-01's skills table. A guidance-mode `/paul-security` review runs before Phase 0 exit; findings land as DEBT rows. DEBT-005 carries the obligation.
- **Why:** config.md mandates a review for trust-surface plans; the shipped surface relocates the trust consumer (human reconciliation of real transfers) without removing the surface; a plan table cell must not silently narrow a config-mandated review.
- **Evidence:** `.paul/config.md` security_audit.enabled + profile standard; 00-01-PLAN.md skills table cell; reflect panel divergent-lens finding 4.

## D-009: Plan and draft the contract annex ahead of Gate 0 evidence (owner sequencing override)
- **Date:** 2026-11-15  **Plan:** 01-01 (planning)  **Status:** decided
- **Decision:** The owner explicitly invoked `/paul:plan 01-01` after seeing the Gate 0 report. The contract annex is a zero-spend document, so planning and drafting it before Gate 0 evidence does not touch the spend the gate protects. Sections whose concrete values come from Phase 0 outputs (feed IDs from gate-01, per-feed config values from gate-04, sandbox behavior from gate-07) carry the schema plus placeholders marked `pending Phase 0 gate-NN`, and the annex is NOT frozen until the owner review gate passes. The Phase 0 exit gate remains evidence-checked: `ops/phase0/check.py` at 9/9 plus DEBT-001 still gate the phase transition and any deploy.
- **Why:** The owner may sequence their own roadmap; the framework's evidence gates (demand artifact, phase exit, deploy blockers) stay machine-checked and cannot be approved away, but they also do not forbid drafting a document. Annex drafting now keeps Phase 1 ready to move the moment the evidence lands.
- **Evidence:** Direct `/paul:plan 01-01` invocation 2026-11-15 following the loop-parked report; ROADMAP Phase 1 dependency line; R-8 limits (2).

## D-010: Container interface is kiri locally; docker only as fallback and in CI
- **Date:** 2026-11-16  **Plan:** 01-02 (apply, owner directive mid-run)  **Status:** decided
- **Decision:** All local container operations (compose config, build, run) go through `kiri` (docker-compatible CLI; `.paul/config.md` tools.container = kiri). The docker CLI is the fallback only when kiri is unreachable. GitHub Actions runners keep `docker compose` — kiri is not available there. Plans' verify commands that say `docker compose` run locally as `kiri compose`, recorded as an auto-fixed deviation, not a plan rewrite.
- **Why:** Owner directive ("we use kiri replace docker") + existing config.md setting; the local docker daemon is not running and need not be.
- **Evidence:** `kiri --help` (docker command compatibility: build, compose, run, ps); owner interruption 2026-11-16 during 01-02 verification.

## D-011: Production service domain is pricehub.giaodich.online
- **Date:** 2026-11-16  **Plan:** 01-02 (post-unify, owner directive)  **Status:** decided
- **Decision:** The production service (core API + dashboard behind caddy) serves at `pricehub.giaodich.online`. The caddy site block uses that hostname with ACME TLS; the ACME contact email stays an operator-fill placeholder in the Caddyfile. Any earlier placeholder hostname (api.pricehub.vn) is superseded.
- **Why:** Owner directive; the domain belongs to the operator's giaodich.online zone, so DNS + TLS ownership already exists.
- **Evidence:** Owner directive 2026-11-16; ops/caddy/Caddyfile updated in the same commit.

## D-012: Route generation semantics — new instance bumps +1; operator_reset is the epoch jump
- **Date:** 2026-11-16  **Plan:** 04-01 (apply, in-session ruling)  **Status:** decided
- **Decision:** CONTRACT §7's "generation is epoch-incremented only on operator reset" and PLANNING.md's route rules ("new source_instance_id bumps route_generation monotonically +1") are read TOGETHER: a batch from a NEW `source_instance_id` bumps generation +1 (reason `failover`, or `primary_up` when the feed has zero prior events); `operator_reset` is the epoch jump reserved for an operator-forced reset. Same-instance batches never touch generation. This is what the 04-01 RouteTracker implements and what 04-02 (status endpoint) and 04-03 (`source_changed`) consume.
- **Why:** The two normative texts conflict on their own; read together they partition cleanly into per-instance rotation (+1) vs epoch jump (operator action). Without the ruling, every consumer of route generations improvises.
- **Evidence:** CONTRACT.md §7 status schema vs PLANNING.md lines 144/150; implemented in go-core/internal/ingest/routes.go, covered by TestIngestRotation/TestIngestMonotonicReturn.

## D-013: API key minting must exclude `_` from the keyid charset
- **Date:** 2026-11-16  **Plan:** 04-02 (apply, in-session)  **Status:** decided
- **Decision:** The key wire format `ph_<keyid>_<secret>` (CONTRACT §1) is parsed by splitting on the FIRST `_`, so the keyid must never contain `_`. Base64url (RawURLEncoding) can emit `_`, so `mint()` regenerates the keyid until it is `_`-free (~12% of raw mints were structurally unresolvable: 8 chars × 1/64 each). The secret keeps base64url unchanged — it is never parsed positionally.
- **Why:** Every minted key containing `_` in its keyid was permanently 401 — a silent production credential bug that only surfaced as test flakiness because keys are minted per test. The parse convention is frozen by the contract; the mint side is the only place the invariant can be enforced.
- **Evidence:** DIAG-401 capture (re-Resolve=ErrNoKey, rowcount=0, no server-side SQL error); 6 consecutive green marketdata runs post-fix vs ~40% failure before; fix in go-core/internal/apikeys/models.go mint().

## D-014: Catalog provider/instrument rows come from a static in-code table filtered by the entitlement resolver
- **Date:** 2026-11-16  **Plan:** 04-02 (apply, in-session)  **Status:** decided
- **Decision:** GET /v1/providers, /v1/feeds, /v1/instruments serve rows from a static in-code provider/instrument table (gate-01 placeholders: provider_id/instrument_type "unknown"), filtered per workspace by entitlement.Resolver.ViewFrom (the resolver is the single visibility authority). Real provider registration is Phase 0/gate-01; route_states pre-registration (04-01) remains the feed placeholder mechanism.
- **Why:** There is no provider registry table yet and none is planned before gate-01; a static table keeps the catalog contract-shaped without inventing schema, and 04-03/04-04 must not re-invent a source.
- **Evidence:** go-core/internal/catalog/handlers.go; TestCatalogFilter (per-workspace filter + '*' sentinel + none-workspace).
