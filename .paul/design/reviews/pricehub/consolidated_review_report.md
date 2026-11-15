# Consolidated Review Report — pricehub.md

**Pipeline:** Consolidated report (all 5 stages, uninterrupted). Reviewers: 9 lenses across 5 stages, all fresh-context. Stage reports in this folder: `zoom_out_report.md` (S5), `comprehension_report.md` (S6), `critic_report.md` (S7 — design/structural/style), `intermediate_zoom_out_report.md` (S8), `implementation_readiness_report.md` (S9 — readiness/codebase-details/style).

## Overall verdict

The design's argument survives every stage — **no architectural flaw was found anywhere** — but the document is not yet done: the implementation plan fails the readiness standard (missing owner files, no phasing, zero-decision violations), the rendered-surface section fails the visual-design standard (no build gate that can fail), the spec claims contract closure it doesn't possess, and Gate 0 — the element everything is contingent on — is underspecified at all three steps (discriminate, collect, consequence). Every blocker is document work; none requires redesign.

**Per-stage verdicts:** S5 context PASS, 5 Major · S6 no Blockers (paraphrase passed both ranges), 14 Major · S7 feature-spec standard largely met / visual standard FAIL (1B, 7M) + structural 2M + style 1B, 10M · S8 8 Major incl. 3 fix-interaction seams · S9 readiness FAIL (3B, ~20M).

## 🔴 Blockers (7, deduplicated)

| # | Finding | Sources | Fix shape |
|---|---------|---------|-----------|
| R1 | **Corrupted architecture diagram** — flagged independently by 4 reviewers; semantically misleading (reconcile cron drawn in the SePay box, dashboard→UsageCounter arrow, status page floating, alert bot placed both in-core and as sidecar) | S6-M8, S7-design-M1, S7-struct-M1, S7-style-B1 | **Coordinated redraw** (S8-B3): resolve alert placement (pick in-core vs sidecar), reconcile-binary home, status-page data path *first*, then redraw |
| R2 | **Spec claims contract closure it does not possess** — "closed transition tables", "one slow-consumer behavior", "401/403 body fixed", "status unified", `degraded`/`unavailable` enums — none defined in-document; CONTRACT.md doesn't exist yet | S6-M2, S7-struct-M2 | Inline annotated short versions per S8-B1 seam: state lists + minimum edges + the one slow-consumer choice, tagged **Phase-1-exercised vs reserved**; or stop describing them as closed |
| R3 | **Implementation plan: missing owner files** — entitlement middleware (CI gates a package that never exists), rate limiter, email, activation events, subscription machine + expiry cron + entitlement grant/revoke, route/failover processing, billing + usage HTTP handlers, members/roles APIs, session storage, logging pipeline, canary, collector-sim, E2E harness, design-tokens generator, reconcile runtime in prod compose | S9 all three lenses (B-list + M1-M13) | Add ~15 file entries; fix CI gate wording in the same edit |
| R4 | **Dashboard auth contradiction** — session vs API-key planes; Feeds/Usage/playground unbuildable; playground implies a fourth auth plane, pre-decides OQ17, and interacts with G3's metric | S9-codebase-B2, S8-A2 | One coordinated decision: session-plane endpoints or BFF/proxy; bind the playground to OQ17 + explicitly include/exclude it from the activation metric |
| R5 | **No build gate with an exit code for the rendered surface** — visual-design standard FAIL: idea sentence + competitor test missing, no claims-per-section/copy deck (testimonial silently dropped — dangerous with zero customers), no imagery plan, no states/responsive ruling, app-screen dealing unrecorded | S7-design-B1+M2-M7, S8-B2 | Per S8-B2 seam: spec keeps decision + rejections + the failing gate + token pointer; copy/imagery/states move to a build-phase design contract; name the generator with the gate |
| R6 | **No phasing/checkpoints** — 60-item repo-area list, verification only at the end, CONTRACT.md "first" vs Gate 0 "chronologically first" unresolved | S9-readiness-B3, S9-codebase-M26, S9-style-M8 | Partition into 4–6 phases, each buildable, with entry/exit verification |
| R7 | **Gate 0 underspecified at every step** — can't discriminate provenance-sensitivity (S5-M1); static page can't collect "real VND" and SePay is sequenced after Gate 0 (S8-A1); Alternative A re-open has no consequence (S8-A5) | S5-M1, S8-A1/A5 | One paragraph: instrument (incl. concierge path + provenance question per commitment), collection mechanics, and the re-open consequence ("re-plan data-source track before Phase 0 spend; supply gates are A-conditional") — **the single highest-leverage fix in the document** |

## 🟡 Majors (deduplicated clusters)

1. **OQ-gated files with no resolution gate; open questions mislabeled as settled** ("per OQ7 decision"; invoice numbering vs OQ10; nine states vs OQ9's missing refund policy — build the exercised sub-machine) — S5-M4, S9a-M4, S9b-B3, S9c-M1. Fix: explicit OQ-resolution step before CONTRACT.md with per-OQ defaults.
2. **SSE escapes its own deferral logic** — the WS rejection rationale indicts SSE nearly word-for-word — S5-M2. Fix: one sentence justifying (near-zero marginal cost on net/http, stream semantics fixed early) or apply the same trigger.
3. **Resolved-plan decisions lost in translation** — guardrail metrics (`needs_reconciliation` < 5%/mo, zero-duplicate-webhooks, poll-success ≥ 99%), payment-conversion metric, demand-gated expansion (PLANNING DD#14) absent from the doc — S5-M3. Fix: carry as goals/notes.
4. **Standing YAGNI items unconditional** (five roles — PRD permits a reduced set; vi/en for a 100%-VN V1) with no Gate 0 trigger; role enumeration must reserve the OQ18 staff-role extension point — S5-M5, S8-B4.
5. **Terminology sweeps (one canonical vocabulary):** provider (broker vs payment — name SePay), verified (×3 senses), elevated admin (not one of the five roles), PaymentIntent↔order↔checkout-session, token trio contradictions (single-use stated both open and decided; in-browser token undefined), status two-axis semantic decision (S8-A3), `capability` vocabulary never enumerated, slow-consumer "dropped vs disconnect" (and the predicate: events are coalesced, consumers are dropped), three conflicting capacity numbers, per-feed vs consolidated deployment unit, VN-only Non-Goal vs OQ6, ack-async vs ack-then-async, stale-while-open variants, storage-invariant precise wording (metadata carve-out) absent, G5 under-reports the checklist, `age_ms` rename orphans the stale disclosure copy — S6/S7/S8 across ~20 findings.
6. **Undecided mechanisms named as decided:** ingest transport (gRPC vs WSS, unresolvable "Research Needed"), single-writer mechanism, environment-pinning convention, session persistence, Windows supervision wrapper, feed-config format/delivery/hot-reload, decimal-conversion point, dependency selections (migration tool, OIDC lib, SSR vs static, SePay QR mechanism, scopes OR-decision), alert-channel choice (Telegram vs Lark) — S9 cluster.
7. **References without paths / process jargon:** docs/prd.md and docs/qr.md never pathed; no References section; `<project>` placeholder; "Research Needed" undefined; taste-skill vocabulary (dealt/reprint/house rule) in an architecture section — S6-M9/M10, S7-struct-m8, S9c-M5/N5/N6.
8. **Verification gaps:** dropped E2E cases (env pinning, revoked keys, 429 contract, slow-consumer, expired-entitlement, N-1), storage-test mechanism undefined, CI infrastructure (Postgres for the idempotency suite, dashboard zero tests), no deploy pipeline/staging artifact, no security-scan/a11y steps (both are PLANNING gates), no tie from verification outcomes to G1–G6 — S9a-M9/M8, S9b-M27/M28, S9c-M7/N8.
9. **Alternative hygiene:** Alternative A re-open consequence (in R7), Alternative C stale after the H ruling and largely pre-absorbed — say so (S8-A8), Alternative H's SSE-consistency (cluster 2), OSS billing-engine reuse unweighed (S5-N5), Cons-before-Pros in C.
10. **Ops wiring:** status page data path (S8-A7), `design-tokens.json` generator unowned (R5 dependency), backup scheduling mechanism, SePay 50-txn free ceiling + OAuth consent-screen production publish missing from NFRs (S7-design-m1), ops-labor pointer (S7-design-m2).

## 🟢 Nits (grouped)

Formatting artifacts (entry 20 broken entry, "etc.", bare relative paths, bold drift, Cons-before-Pros, H3 vs bold-bullet NFRs) · colloquial verbs in normative sentences (bumps/lands/sweeps/wired) · unexpanded abbreviations (i18n, CRUD, RBAC, nav) · dense sentences (95-word opener; bullet the core module list) · redundant invariant restatements (state once canonically, reference elsewhere) · undefined micro-terms (canary, re-auth hook, watchdog, glossary, "verified" criteria, presale vs commitment) · OQ deadline-tag inconsistency · invoice-numbering timing tension · catalog "entitlement-filtered" soft-predecides OQ17 · "PRD DATA-05 wording follows" ambiguity · README still promises WebSocket (N4 — missed third document in the WS sync) · G1 should read "the feed's verified subset of {XAUUSD, BTCUSD}" · missing CUJs (member/role management, key revocation) · sandbox-vs-staging terminology in the E2E bullet.

## Traceability matrix (raw findings → consolidated items)

| Stage report | Findings | Mapped to |
|---|---|---|
| zoom_out_report.md | M1→R7; M2→🟡2; M3→🟡3; M4→R2/R6+🟡1; M5→🟡4; N1→🟡6/R1; N2→🟡5; N3→R5; N4→🟢(README); N5→🟡9 | all |
| comprehension_report.md | M1/M2→R2; M3/M4/M5→🟡5/🟡6; M6→R3+R4; M7→R3; M8→R1; M9→🟡7; M10→R5/🟡7; M11→🟡5; M12/M13→R2/🟡5; M14→🟡6; N15–29→🟢 | all |
| critic_report.md | design B1→R5; design M1-M7→R1/R5/🟡5/🟡10; struct M1→R1; struct M2→R2; struct m1-m8→🟡5/🟡7/🟢; style B1→R1; style M2-M11→🟡5/🟡6/🟢 | all |
| intermediate_zoom_out_report.md | A1/A5→R7; A2→R4; A3→R2/🟡5; A4→R3; A6→🟡3; A7→🟡10; A8→🟡9; B1→R2 seam; B2→R5 seam; B3→R1 seam; B4→🟡4; B5→🟡5 | seams |
| implementation_readiness_report.md | B-list→R3/R4/R6; M-cluster→🟡1/🟡6/🟡8 + R3 details; passed-items recorded | R3-R6 |

## Coordinated-fix seams (apply as single edits, not independent fixes)

1. **R1 + 🟡6(alert placement) + 🟡10(status page):** resolve the three placement contradictions, then redraw the diagram once.
2. **R2 + 🟡1(exercised sub-machine):** inline the transition tables *annotated* Phase-1-exercised vs reserved.
3. **R5 + 🟡10(token generator):** add the build gate and the `design-tokens.json` generator in the same edit; move execution detail to the build-phase contract.
4. **R3 + R4 + 🟡4:** entitlement middleware file + dashboard auth decision + role enumeration with OQ18 extension point land together (the CI gate wording depends on the file; the views depend on the auth decision).

## Recommended fix order

1. **R7 — Gate 0 paragraph** (highest leverage; everything is contingent on it).
2. **R2 — inline annotated state tables** (unblocks honest review of the money path).
3. **R3 + R4 — file additions + auth decision** (makes the plan executable).
4. **R1 — diagram redraw** (after placements resolved).
5. **R5 — build gate + visual-direction trim** (makes the surface verifiable).
6. **R6 — phase partition** (makes the plan navigable).
7. 🟡 terminology sweep + 🟢 nits (mechanical pass).

*Deliverable note: all findings are document work — no redesign was demanded by any stage. The spec's spine (demand-gate → supply verification → contract-first build) survived all nine lenses.*
