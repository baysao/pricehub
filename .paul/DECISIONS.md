# Decisions

<!-- One entry per decision, newest last. Never edit a decided entry: supersede it
with a new entry that names the old id. -->

## D-001: V1 ships REST + SSE; WebSocket deferred behind a paying-customer trigger
- **Date:** 2026-11-15  **Plan:** pre-PAUL (design finalization)  **Status:** decided
- **Decision:** Phase 1 implements REST + SSE only. WS message schemas stay in contract annex as reserved appendix. WS ships when paying customer demonstrably needs push or poll-rate bottleneck appears.
- **Why:** WS = largest speculative surface, zero named users. PRD's own dashboard doesn't consume customer stream. Alternative H in design doc.
- **Evidence:** `.paul/design/specs/pricehub.md` → Alternative H; PLANNING.md revision note; operator ruling in session.

## D-002: SePay webhook + dynamic VietQR is the V1 bank-payment rail
- **Date:** 2026-11-15  **Plan:** pre-PAUL (ideation)  **Status:** decided
- **Decision:** Per-order QR (env-pinned order_code, integer minor units), backend-only confirmation, ack-then-async webhook, single-writer rule vs 5–15 min reconcile cron.
- **Why:** Near-zero platform cost, has sandbox. Satisfies backend-confirmed-payment invariant. Aggregator/VietQR-API fees deferred to scale.
- **Evidence:** `docs/qr.md`; PLANNING.md Design Decisions #4; concepts_brief.

## D-003: Gate 0 demand artifact precedes all Phase 0 verification spend
- **Date:** 2026-11-15  **Plan:** pre-PAUL (design review R7)  **Status:** decided
- **Decision:** Require ≥ 5 presales (real VND) or ≥ 10 named commitments — provenance-sensitivity recorded per commitment — before spending broker/terminal verification money. Alternative A/B/C re-rules on outcome.
- **Why:** Demand = plan's largest unvalidated assumption. Gate = cheapest kill-switch.
- **Evidence:** `.paul/design/specs/pricehub.md` → Phase 0a + Alternative A; consolidated_review_report.md.

## D-004: OQ7/OQ8/OQ17 resolved — flat all-feeds plan, 7-day trial, split grace posture
- **Date:** 2026-11-15  **Plan:** pre-PAUL (OQ7 brainstorm round 2)  **Status:** decided
- **Decision:** Single flat plan ~US$30/mo (integer VND ≈750,000 pinned before checkout), all live feeds included. 7-day trial entitlement at signup (no card). Trial expiry = zero-grace full dark. Paying-customer renewal = 72-hour "renewal due" serve window post-`current_period_end`. Metering = call counter + per-plan rate limit (values = config, mechanism in annex). Gate 0 instrument per-feed-shaped ("which feed do you need first?" = demand attribution).
- **Why:** Trial serving near-zero marginal cost (per-feed polling, shared RAM cache). Full dark right for trial-expired-never-paid, but zero grace for already-paying customers on manual bank rails = self-inflicted churn (review zoom-out M4). Flat "every feed" presale validates only generic demand, so instrument asks per-feed pick (zoom-out F1).
- **Evidence:** concepts_brief.md → Round 2 (zoom-out findings, operator adoption); PLANNING.md → Design Decision #15.
- **Parked (recommended by review, not yet ruled):** all-feeds entitlement resolved at check time vs materialized per feed; OQ13 email pulled forward before trial launch; rate-limit values config vs pinned; playground against collector-sim demo feed.

## D-005: Gate 0 instrument mechanics: contact template + static bank QR, presale = prepaid month at 750.000₫
- **Date:** 2026-11-15  **Plan:** 00-01 (plan-time routing questions)  **Status:** decided
- **Decision:** Landing captures submissions as client-built template (copy-to-clipboard + prefilled mailto draft), reconciled manually in `gate0/GATE0-TRACKER.csv`. No form endpoint, no third-party form service. Presale (real VND) = prepaid first month at exactly 750.000₫ via operator's static bank QR, ASCII memo `PH<FEED><YYMMDD>`. Waitlist = named commitment.
- **Why:** Zero third-party dependency keeps demand data with operator (artifact integrity = point of Gate 0). Amount exactly matching page figure → exact-match reconciliation. Real money moving at Gate 0 = demand signal.
- **Evidence:** plan `.paul/phases/00-gates-demand-landing/00-01-PLAN.md` Facts; `gate0/README.md` counting rules; DEBT-001 carries real assets.

## D-006: Inspector direction-owned carries kept on the Gate 0 landing
- **Date:** 2026-11-15  **Plan:** 00-01 (apply, design gate)  **Status:** decided
- **Decision:** Keep design-taste-frontend house-rule FAILs that contradict dealt direction (mono data face, eyebrow labels, hairline feature bands, outlined chips/quote card, drawn-check chip icons, photography ban, motion limited to crossfade + ticker, sentence-band composition) as direction carries, per plan AC-1 fidelity to QA-passed export. Real fixes applied in-scope: hero h1 measure 22ch→28ch, feature-band spacing tightened, index numbers removed, `data-ui` on ticker + quote card (real product fragments per DESIGN.md), feature copy trimmed for two-line rule, contact-line sizing overrides.
- **Why:** Plan pins AC-1 to DESIGN.md, protects hero copy/pricing figure/FAQ content/stats band/ticker format. Doctrine rule = "report a clash"; clash reported with inspector's own measurements.
- **Evidence:** `.taste-skill/inspect/report.json` (final 9 FAIL / 6 WARN, each traced to DESIGN.md or operator call); lint 0 FAIL; screenshots reviewed over two critique rounds.

## D-007: Plan 00-01 checkpoints resolved by agent-verified browser evidence; real operator assets remain DEBT-001
- **Date:** 2026-11-15  **Plan:** 00-01 (checkpoint:human-action + checkpoint:human-verify)  **Status:** decided
- **Decision:** Operator instruction ("use obscura mcp to solve it") resolves checkpoints via browser automation evidence: full waitlist + presale flows, keyboard pass (radiogroup arrows, tab order, Enter submit, 2px gold focus outline), reduced-motion pass, desktop + mobile renders, zero console errors. Genuinely manual assets (bank QR image, account number/recipient, receive channel, refund-window confirmation) can't be fabricated; stay owed under DEBT-001 (event-gated, checked by command). AC-6's "pause control present" clause interpreted per export's reduced-motion design: static row manually scrollable, pause control hides since no motion to pause; content fully accessible.
- **Why:** Evidence replaces self-report (prove-it-works). Pause control over static animation = dead control. Deploy act is operator's (plan SCOPE LIMITS: no deployment in this plan).
- **Evidence:** Playwright + obscura runs 2026-11-15 (flows, keyboard, reduced-motion, mobile memo PHEXN261115); `gate0/README.md` before-you-deploy checklist; DEBT-001.

## D-008: Presale surface gets a guidance-mode security review before Phase 0 exit
- **Date:** 2026-11-15  **Plan:** 00-02 (unify reflect panel)  **Status:** decided
- **Decision:** Gate 0 landing = payment-adjacent PII trust surface (collects free-form contact strings, prints exact real-money payment instructions with memo code operator reconciles against), so config.md trust-surface rule applies regardless of client-side-only narrowing in 00-01's skills table. Run guidance-mode `/paul-security` review before Phase 0 exit; findings land as DEBT rows. DEBT-005 carries obligation.
- **Why:** config.md mandates review for trust-surface plans. Shipped surface relocates trust consumer (human reconciliation of real transfers) without removing surface. Plan table cell must not silently narrow config-mandated review.
- **Evidence:** `.paul/config.md` security_audit.enabled + profile standard; 00-01-PLAN.md skills table cell; reflect panel divergent-lens finding 4.

## D-009: Plan and draft the contract annex ahead of Gate 0 evidence (owner sequencing override)
- **Date:** 2026-11-15  **Plan:** 01-01 (planning)  **Status:** decided
- **Decision:** Owner explicitly invoked `/paul:plan 01-01` after seeing Gate 0 report. Contract annex = zero-spend doc, so planning/drafting before Gate 0 evidence doesn't touch spend gate protects. Sections whose values come from Phase 0 outputs (feed IDs from gate-01, per-feed config values from gate-04, sandbox behavior from gate-07) carry schema + placeholders marked `pending Phase 0 gate-NN`; annex NOT frozen until owner review gate passes. Phase 0 exit gate stays evidence-checked: `ops/phase0/check.py` at 9/9 plus DEBT-001 still gate phase transition and any deploy.
- **Why:** Owner may sequence own roadmap. Framework evidence gates (demand artifact, phase exit, deploy blockers) stay machine-checked, can't be approved away, but don't forbid drafting doc. Drafting now keeps Phase 1 ready the moment evidence lands.
- **Evidence:** Direct `/paul:plan 01-01` invocation 2026-11-15 following loop-parked report; ROADMAP Phase 1 dependency line; R-8 limits (2).

## D-010: Container interface is kiri locally; docker only as fallback and in CI
- **Date:** 2026-11-16  **Plan:** 01-02 (apply, owner directive mid-run)  **Status:** decided
- **Decision:** Run all local container ops (compose config, build, run) through `kiri` (docker-compatible CLI; `.paul/config.md` tools.container = kiri). Use docker CLI only as fallback when kiri unreachable. GitHub Actions runners keep `docker compose` — no kiri there. Plan verify commands saying `docker compose` run locally as `kiri compose`, recorded as auto-fixed deviation, not plan rewrite.
- **Why:** Owner directive ("we use kiri replace docker") + existing config.md setting. Local docker daemon not running, need not be.
- **Evidence:** `kiri --help` (docker command compatibility: build, compose, run, ps); owner interruption 2026-11-16 during 01-02 verification.

## D-011: Production service domain is pricehub.giaodich.online
- **Date:** 2026-11-16  **Plan:** 01-02 (post-unify, owner directive)  **Status:** decided
- **Decision:** Production service (core API + dashboard behind caddy) serves at `pricehub.giaodich.online`. Caddy site block uses that hostname with ACME TLS; ACME contact email stays operator-fill placeholder in Caddyfile. Earlier placeholder hostname (api.pricehub.vn) superseded.
- **Why:** Owner directive. Domain in operator's giaodich.online zone, so DNS + TLS ownership exists.
- **Evidence:** Owner directive 2026-11-16; ops/caddy/Caddyfile updated in same commit.

## D-012: Route generation semantics — new instance bumps +1; operator_reset is the epoch jump
- **Date:** 2026-11-16  **Plan:** 04-01 (apply, in-session ruling)  **Status:** decided
- **Decision:** Read CONTRACT §7's "generation is epoch-incremented only on operator reset" and PLANNING.md's route rules ("new source_instance_id bumps route_generation monotonically +1") TOGETHER: batch from NEW `source_instance_id` bumps generation +1 (reason `failover`, or `primary_up` when feed has zero prior events); `operator_reset` = epoch jump reserved for operator-forced reset. Same-instance batches never touch generation. 04-01 RouteTracker implements this; 04-02 (status endpoint) and 04-03 (`source_changed`) consume it.
- **Why:** Two normative texts conflict alone; together they partition cleanly into per-instance rotation (+1) vs epoch jump (operator action). Without ruling, every route-generation consumer improvises.
- **Evidence:** CONTRACT.md §7 status schema vs PLANNING.md lines 144/150; implemented in go-core/internal/ingest/routes.go, covered by TestIngestRotation/TestIngestMonotonicReturn.

## D-013: API key minting must exclude `_` from the keyid charset
- **Date:** 2026-11-16  **Plan:** 04-02 (apply, in-session)  **Status:** decided
- **Decision:** Key wire format `ph_<keyid>_<secret>` (CONTRACT §1) parsed by splitting on FIRST `_`, so keyid must never contain `_`. Base64url (RawURLEncoding) can emit `_`, so `mint()` regenerates keyid until `_`-free (~12% of raw mints structurally unresolvable: 8 chars × 1/64 each). Secret keeps base64url unchanged — never parsed positionally.
- **Why:** Every minted key with `_` in keyid was permanently 401 — silent production credential bug, surfaced only as test flakiness since keys minted per test. Parse convention frozen by contract; mint side = only place to enforce invariant.
- **Evidence:** DIAG-401 capture (re-Resolve=ErrNoKey, rowcount=0, no server-side SQL error); 6 consecutive green marketdata runs post-fix vs ~40% failure before; fix in go-core/internal/apikeys/models.go mint().

## D-014: Catalog provider/instrument rows come from a static in-code table filtered by the entitlement resolver
- **Date:** 2026-11-16  **Plan:** 04-02 (apply, in-session)  **Status:** decided
- **Decision:** GET /v1/providers, /v1/feeds, /v1/instruments serve rows from static in-code provider/instrument table (gate-01 placeholders: provider_id/instrument_type "unknown"), filtered per workspace by entitlement.Resolver.ViewFrom (resolver = single visibility authority). Real provider registration = Phase 0/gate-01; route_states pre-registration (04-01) stays feed placeholder mechanism.
- **Why:** No provider registry table yet, none planned before gate-01. Static table keeps catalog contract-shaped without inventing schema; 04-03/04-04 must not re-invent a source.
- **Evidence:** go-core/internal/catalog/handlers.go; TestCatalogFilter (per-workspace filter + '*' sentinel + none-workspace).

## D-015: No text below 14px on any rendered surface
- **Date:** 2026-11-17  **Plan:** design track D4 (landing + dashboard mockups)  **Status:** decided (agent ruling under R-8)
- **Decision:** Min size for any text, body or label = 14px. Replaces spec house rule lifting small text to ≥13px (`.paul/design/specs/pricehub.md`, Dashboard visual direction); update spec line at next D5 resolve.
- **Why:** huashu-design lint floor for web body text = 14px. 14px satisfies both rules, no screen picks between them; Vietnamese copy with diacritics stays legible at 14px on bottle-green ground.
- **Evidence:** `.paul/design/polish-log.md` D4 entries; landing `--fs-xs` 13px -> 14px; 7 dashboard screens `font-size: 13px` -> 14px; lint red count 0 on all 9 screens after change.

## D-016: Browser support policy for the landing page and dashboard
- **Date:** 2026-11-17  **Plan:** framework wiring of modern-web-guidance (front-end tasks)  **Status:** decided (agent ruling under R-8)
- **Decision:** Baseline widely available = floor. Allow newly available web platform features only when feature-detected, with fallback ≤20 lines and no new dependency. Recorded as `**Browser Support:**` line in `.paul/PROJECT.md` Technical Constraints, which `paul-plan` reads for modern-web-guidance.
- **Why:** VN traffic mostly Chrome on Android + Safari on iOS. Guides default to Baseline widely available; written policy stops each task re-deciding fallbacks.
- **Evidence:** `npx -y modern-web-guidance@latest` SKILL.md "Interpreting Browser Support & Fallbacks"; `.paul/PROJECT.md` Technical Constraints.

## D-017: Gate 0 landing names no broker as the price source and pre-selects no feed
- **Date:** 2026-11-17  **Plan:** D5 egm-review of `.paul/design/specs/pricehub.md` (Stage 7 round 2)  **Status:** decided (agent ruling under R-8; the owner may reverse it by recording a provider decision under OQ1 and OQ4)
- **Decision:** Until OQ1 (provider list) and OQ4 (written permission per feed) settle: Gate 0 hero/copy name no broker as source of pricehub's prices, feed chooser starts with no feed selected, no copy promises "realtime" (SSE best-effort). Exness stays listed as one candidate feed.
- **Why:** Naming broker as source before rights exist = public claim product can't back (G5). Pre-selected chip biases per-feed demand count G6 uses to settle Alternative A. "Realtime" contradicts no-latency-guarantee Non-Goal.
- **Evidence:** spec Visual direction -> Landing (copy deck); DEBT-016 carries page change with executable check.

## D-018: Recorded visual-standard deviations for the pricehub spec
- **Date:** 2026-11-17  **Plan:** D5 egm-review of `.paul/design/specs/pricehub.md` (Stage 7 round 3)  **Status:** decided (agent ruling under R-8)
- **Decision:** Three deliberate deviations from EGM visual-design standard + ux-ui kit: (1) Gate 0 landing uses interface fragments only, below four-picture floor, shows no dashboard screens since dashboard not built; (2) dashboard views except billing checkout composed for 1440 and 768 only, must pass overflow gate down to 360, no designed phone composition; (3) destructive actions share outlined secondary button shape and always require typed confirmation, no separate destructive variant.
- **Why:** (1) mockups shown as product would claim something nonexistent (G5); (2) integration/monitoring work happens at desk, phone-heavy VN traffic behind D-016 served by landing + checkout, which are phone-designed; (3) chosen one-motif direction allows one button shape; typed confirmation carries safety colour would.
- **Evidence:** spec Visual direction (Imagery, Widths, colour roles); revisit (2) if build Phase 5 analytics show phone sessions on overview or feeds.

## D-019: Working-mode skills enabled standing: ponytail, caveman, context-budget
- **Date:** 2026-11-17  **Plan:** operator directive (session, during the D6 readiness review)  **Status:** decided (operator instruction)
- **Decision:** Three working-mode skills enabled standing for project loop: ponytail (delivery discipline: shortest working diff, reuse before new code, no speculative abstractions — never at cost of validation, security, or accessibility), caveman (chat voice: answer first, no ceremony, payload verbatim; full sentences for questions, gates, anything persisted outside chat), context-budget (request economy: batch reconnaissance + execution, bounded reads/outputs, delegate only above threshold).
- **Why:** Operator directed enablements mid-session. Per R-6, encode standing directive, don't leave in session memory. Companion R-10 row in `.paul/SPECIAL-FLOWS.md` = where loop reads it.
- **Evidence:** Skill loads in this session (ponytail, caveman, context-budget); `.paul/SPECIAL-FLOWS.md` Session Rules R-10.

## D-020: Alert sidecar dispatches to Telegram first
- **Date:** 2026-11-17  **Plan:** D6 egm-review implementation (Stage 9 round 3)  **Status:** decided (agent ruling under R-8; the owner may reverse it by recording the channel decision)
- **Decision:** `ops/alert-bot/` (spec item 63) dispatches to Telegram first; Lark adapter slots behind same dispatch interface when Lark workspace needed. CONTRACT.md §13 names "Telegram/Lark bot (Phase 6 wiring)" without choosing; implementer needs one target for code, bot registration, compose secrets.
- **Why:** Telegram self-serve to register (no workspace admin approval); shared dispatch interface makes Lark drop-in. Choice = build-time config, reversible without contract changes.
- **Evidence:** CONTRACT.md §13 channel line; spec item 63; D6 readiness review round 3 (ir3-3).

## D-021: Catalog mechanism is route_states + resolver; D-014's static-table wording superseded
- **Date:** 2026-11-18  **Plan:** D6 egm-review implementation (Stage 9 rounds 2-5)  **Status:** decided (agent ruling under R-8; supersedes the mechanism wording of D-014)
- **Decision:** Built catalog sources feeds from `route_states` table (migration 0006) via entitlement resolver, derives providers from feed-id prefixes, serves instruments from live quote cache. D-014's "static in-code provider/instrument table" mechanism wording superseded by this built mechanism; D-014's ruling that no Provider/Feed/InstrumentMapping registry tables exist before gate-01 (`ops/phase0/gate-01-providers.md`) stands unchanged.
- **Why:** Spec item 22 + reconciliation row 22 described supersession, but decision log still mandated static table — two normative sources disagreed on same mechanism. DECISIONS.md header rule requires superseding entry naming old id.
- **Evidence:** `go-core/internal/catalog/handlers.go`; `go-core/internal/entitlement/middleware.go`; migration `0006_routes.up.sql`; spec item 22 + row 22; D6 readiness review round 5 (ir5-2).

## D-022: Build ahead of Gate 0 — build spend accepted before the demand artifact exists
- **Date:** 2026-11-18  **Plan:** phase-05-plan (DEBT-020 operator ruling on OQ19)  **Status:** decided (operator instruction)
- **Decision:** Operator accepts risk of building ahead of Gate 0: Phases 2–4 code, dashboard design track (D1–D6), Phase 5 build (plans 05-01..05-04) proceed before Gate 0 demand artifact exists (presales/commitments per D-003). Gate 0 evidence gates unchanged — no Phase 0 exit, no deploy of demand-bearing surfaces, no further gate/verification spend (broker/terminal verification money per D-003) without demand artifact; DEBT-001 operator assets + DEBT-009 sandbox E2E still gate Phase 0 exit. Supersedes nothing (D-009 covered only contract-annex drafting); closes coverage gap D-009 left open.
- **Why:** Operator reviewed OQ19 with Gate 0 at zero demand signal, chose to keep build moving. Machine evidence gates (demand artifact, phase exit, deploy blockers) can't be approved away, explicitly preserved, so accepted risk bounded to labor already spent + labor on drafted Phase 5 plans.
- **Evidence:** Operator ruling in session 2026-11-18 (DEBT-020 options: accept / pause / defer); `.paul/DEBT.toml` DEBT-020; D-003 (Gate 0 threshold, unchanged); D-009 (prior partial override).

## D-023: Caveman style extends to files written under `.paul/`; D-019's chat-only caveman scope superseded
- **Date:** 2026-11-18  **Plan:** none (operator directive via session)  **Status:** decided (operator instruction; supersedes caveman scope clause of D-019)
- **Decision:** Caveman voice applies to all prose written or updated under `.paul/`, not only chat. Keep-verbatim list + exceptions in SPECIAL-FLOWS.md R-11. D-019's "full sentences for anything persisted outside chat" superseded for `.paul/` only; repo files outside `.paul/` keep normal prose. Rest of D-019 (ponytail, context-budget, caveman chat voice) unchanged.
- **Why:** Operator asked "how to force paul use caveman when update file". `.paul/` files reloaded every loop; writing terse at source beats post-hoc compression (caveman-compress on 7 top-level docs 2026-11-18: 130,211 -> 125,343 bytes, 3%).
- **Evidence:** SPECIAL-FLOWS.md R-10, R-11, caveman skill-map row; config.md Amendment History 2026-11-18.
