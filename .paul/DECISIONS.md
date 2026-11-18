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

## D-015: No text below 14px on any rendered surface
- **Date:** 2026-11-17  **Plan:** design track D4 (landing + dashboard mockups)  **Status:** decided (agent ruling under R-8)
- **Decision:** The minimum size for any text, body or label, is 14px. It replaces the spec's house rule that lifted small text to at least 13px (`.paul/design/specs/pricehub.md`, Dashboard visual direction); the spec line is updated at the next D5 resolve.
- **Why:** The huashu-design lint floor for web body text is 14px; 14px satisfies both rules, so no screen has to choose between them, and the Vietnamese copy with diacritics stays legible at 14px on the bottle-green ground.
- **Evidence:** `.paul/design/polish-log.md` D4 entries; landing `--fs-xs` 13px -> 14px; 7 dashboard screens `font-size: 13px` -> 14px; lint red count 0 on all 9 screens after the change.

## D-016: Browser support policy for the landing page and dashboard
- **Date:** 2026-11-17  **Plan:** framework wiring of modern-web-guidance (front-end tasks)  **Status:** decided (agent ruling under R-8)
- **Decision:** Baseline widely available is the floor. Newly available web platform features are allowed only when feature-detected, with a fallback of at most 20 lines and no new dependency. Recorded as the `**Browser Support:**` line in `.paul/PROJECT.md` Technical Constraints, which `paul-plan` reads for modern-web-guidance.
- **Why:** Vietnamese traffic is mostly Chrome on Android and Safari on iOS; the guides default to Baseline widely available, and a written policy stops each task from re-deciding fallbacks.
- **Evidence:** `npx -y modern-web-guidance@latest` SKILL.md "Interpreting Browser Support & Fallbacks"; `.paul/PROJECT.md` Technical Constraints.

## D-017: Gate 0 landing names no broker as the price source and pre-selects no feed
- **Date:** 2026-11-17  **Plan:** D5 egm-review of `.paul/design/specs/pricehub.md` (Stage 7 round 2)  **Status:** decided (agent ruling under R-8; the owner may reverse it by recording a provider decision under OQ1 and OQ4)
- **Decision:** Until OQ1 (provider list) and OQ4 (written permission per feed) settle, the Gate 0 hero and copy name no broker as the source of pricehub's prices, the feed chooser starts with no feed selected, and no copy promises "realtime" (SSE is best-effort). Exness stays listed as one candidate feed.
- **Why:** Naming a broker as the source before rights exist is a public claim the product cannot yet back (G5); a pre-selected chip biases the per-feed demand count G6 uses to settle Alternative A; "realtime" contradicts the no-latency-guarantee Non-Goal.
- **Evidence:** spec Visual direction -> Landing (copy deck); DEBT-016 carries the page change with an executable check.

## D-018: Recorded visual-standard deviations for the pricehub spec
- **Date:** 2026-11-17  **Plan:** D5 egm-review of `.paul/design/specs/pricehub.md` (Stage 7 round 3)  **Status:** decided (agent ruling under R-8)
- **Decision:** Three deliberate deviations from the EGM visual-design standard and the ux-ui kit: (1) the Gate 0 landing uses interface fragments only, fewer than the four-picture floor, and shows no dashboard screens because the dashboard is not built; (2) dashboard views other than billing checkout are composed for 1440 and 768 only and must pass the overflow gate down to 360, with no designed phone composition; (3) destructive actions share the outlined secondary button shape and always require a typed confirmation, instead of a separate destructive variant.
- **Why:** (1) showing mockups as the product would claim something that does not exist (G5); (2) integration and monitoring work happens at a desk, while the phone-heavy VN traffic behind D-016 is served by the landing and checkout, which are designed for phones; (3) the chosen one-motif direction allows one button shape, and the typed confirmation carries the safety the colour would.
- **Evidence:** spec Visual direction (Imagery, Widths, colour roles); revisit (2) if build Phase 5 analytics show phone sessions on overview or feeds.

## D-019: Working-mode skills enabled standing: ponytail, caveman, context-budget
- **Date:** 2026-11-17  **Plan:** operator directive (session, during the D6 readiness review)  **Status:** decided (operator instruction)
- **Decision:** Three working-mode skills are enabled standing for this project's loop: ponytail (delivery discipline: shortest working diff, reuse before new code, no speculative abstractions — never at the cost of validation, security, or accessibility), caveman (chat voice: answer first, no ceremony, payload verbatim; full sentences for questions, gates, and anything persisted outside chat), context-budget (request economy: batch reconnaissance and execution, bounded reads and outputs, delegate only above the threshold).
- **Why:** The operator directed the enablements mid-session; per R-6 a standing directive is encoded, not left in session memory. The companion R-10 row in `.paul/SPECIAL-FLOWS.md` is where the loop reads it.
- **Evidence:** Skill loads in this session (ponytail, caveman, context-budget); `.paul/SPECIAL-FLOWS.md` Session Rules R-10.

## D-020: Alert sidecar dispatches to Telegram first
- **Date:** 2026-11-17  **Plan:** D6 egm-review implementation (Stage 9 round 3)  **Status:** decided (agent ruling under R-8; the owner may reverse it by recording the channel decision)
- **Decision:** `ops/alert-bot/` (spec item 63) dispatches to Telegram first; a Lark adapter slots behind the same dispatch interface when a Lark workspace is needed. CONTRACT.md §13 names "Telegram/Lark bot (Phase 6 wiring)" without choosing; the implementer needs one target for code, bot registration, and compose secrets.
- **Why:** Telegram is self-serve to register (no workspace admin approval) and the shared dispatch interface makes Lark a drop-in; the choice is build-time config and reversible without contract changes.
- **Evidence:** CONTRACT.md §13 channel line; spec item 63; D6 readiness review round 3 (ir3-3).

## D-021: Catalog mechanism is route_states + resolver; D-014's static-table wording superseded
- **Date:** 2026-11-18  **Plan:** D6 egm-review implementation (Stage 9 rounds 2-5)  **Status:** decided (agent ruling under R-8; supersedes the mechanism wording of D-014)
- **Decision:** The built catalog sources feeds from the `route_states` table (migration 0006) via the entitlement resolver, derives providers from feed-id prefixes, and serves instruments from the live quote cache. D-014's "static in-code provider/instrument table" mechanism wording is superseded by this built mechanism; D-014's ruling that no Provider/Feed/InstrumentMapping registry tables exist before gate-01 (`ops/phase0/gate-01-providers.md`) stands unchanged.
- **Why:** The spec's item 22 and reconciliation row 22 described the supersession, but the decision log still mandated the static table — two normative sources disagreed on the same mechanism; DECISIONS.md's own header rule requires a superseding entry that names the old id.
- **Evidence:** `go-core/internal/catalog/handlers.go`; `go-core/internal/entitlement/middleware.go`; migration `0006_routes.up.sql`; spec item 22 + row 22; D6 readiness review round 5 (ir5-2).

## D-022: Build ahead of Gate 0 — build spend accepted before the demand artifact exists
- **Date:** 2026-11-18  **Plan:** phase-05-plan (DEBT-020 operator ruling on OQ19)  **Status:** decided (operator instruction)
- **Decision:** The operator accepts the risk of building ahead of Gate 0: Phases 2–4 code, the dashboard design track (D1–D6), and the Phase 5 build (plans 05-01..05-04) proceed before the Gate 0 demand artifact exists (presales/commitments per D-003). Gate 0's evidence gates remain unchanged — no Phase 0 exit, no deploy of demand-bearing surfaces, and no further gate/verification spend (broker/terminal verification money per D-003) without the demand artifact; DEBT-001 operator assets and DEBT-009 sandbox E2E still gate Phase 0 exit. This supersedes nothing (D-009 covered only contract-annex drafting); it closes the coverage gap D-009 left open.
- **Why:** The operator reviewed OQ19 with Gate 0 at zero demand signal and chose to keep the build moving; the machine evidence gates (demand artifact, phase exit, deploy blockers) cannot be approved away and are explicitly preserved, so the accepted risk is bounded to labor already spent and labor on the drafted Phase 5 plans.
- **Evidence:** Operator ruling in session 2026-11-18 (DEBT-020 options: accept / pause / defer); `.paul/DEBT.toml` DEBT-020; D-003 (Gate 0 threshold, unchanged); D-009 (prior partial override).

