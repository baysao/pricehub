# Stage 8 — Second Zoom-Out Review (Intermediate): `.paul/design/specs/pricehub.md`

Reviewer: egm-zoom-out (fresh context, second pass). Prior reports (Stages 5–7) read first; sources verified against `.paul/PLANNING.md`, `.paul/design/concepts_brief.md`, `.taste-skill/direction.json`, `docs/prd.md`, `docs/qr.md`.

Baseline note: the spec is unchanged since the prior stages reviewed it (their line references still match — the diagram is still at lines 114–139, still corrupted). Every prior finding still stands as written; none are re-reported below except where the *interaction* is the finding.

**Overall:** the argument survives — but only conditionally. The spine (demand-gate → supply verification → contract-first build, provisional rejections pending Gate 0) is intact and no stage demanded redesign. However, the combined critique concentrates on three load-bearing artifacts (Gate 0, the contract annex, the rendered surface), and the prescribed fixes collide with each other in four specific seams. A stage-by-stage revision that applies each report independently would leave the document self-contradicting at exactly those seams. Separately, this pass found that Gate 0 — the highest-order element everything is contingent on — is underspecified at every step (collection, discrimination, consequence), a hole no single prior stage fully exposed because each saw one edge of it.

---

## A. Additions — what Stages 5–7 missed at the document level

### A1. Major — Gate 0 cannot execute its own acceptance criterion, and the spec narrowed the instrument menu without recording it
- **Affected scope:** G6, file #6, PLANNING Phase 0a and Next Actions.
- Gate 0's accept is "≥ 5 presales (real VND transferred) or ≥ 10 named commitments." The only committed instrument is file #6: a *static* landing page + waitlist form + spreadsheet tracker. A static page has no stated path to collect "real VND transferred" — and PLANNING's Next Actions sequence SePay account setup *after* Gate 0 passes, so the concierge-presale option ("manual SePay invoice"), which the review itself rated best, is unavailable in Phase 0a unless sequencing changes or raw bank-transfer mechanics are stated. The spec also silently dropped PLANNING's three-option Gate 0 build (landing page / discovery conversations / concierge presale) down to landing-page-only, without recording the narrowing. Stacked on the Stage 5 finding (the instrument can't discriminate provenance-sensitivity) and Stage 6 Nit 24 (presale vs commitment undefined), the doc's kill/re-open gate is unspecified at collection, discrimination, *and* consequence. One paragraph fixes all of it; without it, the gate everything else is contingent on is decorative in practice.

### A2. Major — The playground implies a fourth auth plane that contradicts the doc's settled three-plane model
- **Affected scope:** file #45; PLANNING Design Decision #8, Auth Strategy route table; CUJ 1, G3, OQ17.
- File #45's "playground sub-view (live poll via short-lived in-browser token)" is not vocabulary drift; it is a *missing mechanism*. The dashboard holds a session, not an API key; the route table authorizes the data plane and `POST /v1/stream-token` by API key only; Design Decision #8 says Google-derived credentials never substitute API keys; and the backend cannot re-mint tokens from user keys (hash-stored, shown once). So the browser token has no minting path in the plan, and whatever shape it takes is an auth surface the "three planes, three mechanisms" ruling does not admit. It also pre-decides OQ17 harder than the catalog filtering flagged — a zero-entitlement query surface shipping with no decision. And it touches G3's definition: the fastest "first successful authenticated API call" would then be the operator's own UI poll — either the activation metric counts a call the customer's integration cannot reproduce, or the metric must explicitly exclude it.

### A3. Major — "Unify status to one schema" is an unrecognized semantic decision, not a formatting job
- **Affected scope:** API-deltas, G1, CUJ 5, files #16/#46; PRD DATA-06.
- The source material has **two axes**: collector status {connected, degraded, disconnected, unknown} and quote status {available, stale, unavailable} — six values across two enums, and G1's payload carries both. Yet CUJ 5 says "the feed degrades to `degraded`/`unavailable`" as if one enum spanning both axes. The annex author must decide whether the unified schema keeps the two-axis model (PRD) or collapses to one feed-level state (CUJ 5 prose) — the spec issues the "unify" instruction without knowing it has to reconcile two incompatible shapes.

### A4. Major — The CI coverage gate names a package the file plan never creates
- File #5 hardens "≥ 80% on billing + auth + entitlement *code paths*" into a gate on "billing/auth/entitlement *packages*." There is no `entitlement` package in the file plan. As written, Phase 1 CI is unimplementable against the plan's own file list: the gate blocks every PR or silently applies to nothing. (Fix-interaction with the missing entitlement middleware: adding the file and fixing the gate wording must land together.)

### A5. Major — Alternative A's re-open has a verdict but no consequence: the contingency structure is decorative at both ends
- Stage 5 showed the trigger can't fire (the instrument can't detect provenance-insensitivity). The unflagged half: even if it fires, the doc defines no response. "Wins on cost structure" — and then? The entire Phase 0 checklist and the seven-file collector block are Product-A supply verification; nothing says the re-open suspends those gates or what the data-source track becomes. One sentence closes it ("re-open = re-plan the data-source track before Phase 0 spend; the Phase 0 supply gates are A-conditional").

### A6. Nit — Two PLANNING data-model items were lost in translation into the spec's entity list
- File #22 claims to migrate "all entities" but enumerates 19 of PLANNING's 21: **LedgerEntry** is absent everywhere (while the reconcile runbook instructs manual refund transfers), and the entitlement dimension drops **purpose** ("region/purpose scope" in PLANNING vs the spec's six-fold `{feed, capability, region}`). Restore or explicitly descope both; silently canonizing the loss is the worst option.

### A7. Nit — The externally hosted status page has no data path
- It floats unconnected in the diagram, no file publishes incident state to it, and neither runbook mentions updating it. Wire it or annotate it as manually updated by a runbook step.

### A8. Nit — The combined fixes mostly absorb Alternative C, and the doc should say so
- WS is already deferred (H ruling), the nine-state machine is due to be trimmed to the exercised sub-machine, and roles/i18n are due Gate 0 contingencies. What remains of C is "no dashboard, API-key-only auth, one role." Recording that keeps the alternatives section honest; otherwise Gate 0's "re-scope per C" promises a re-scope that is largely pre-done.

## B. Cross-stage interactions — where one stage's fix breaks another's

### B1. Major — "Enumerate the state machine in-document" vs "build the exercised sub-machine"
Applied naively, inlining the full closed transition tables while trimming the build to the exercised sub-machine makes the document contradict itself. Coordinate: inline the tables *annotated* Phase-1-exercised vs reserved — the vocabulary already exists in the doc's own test plan.

### B2. Major — The visual-direction block is pulled in opposite directions by two stages
Stage 5 says compress the block to decision + rejection rationale + token pointer; Stage 7 design says expand it (idea sentence, copy deck, states, imagery plan, dealing records, build gate). Resolution needs one decision: the spec keeps the decision, rejections, the one *failing check* (build gate with an exit code), and the token-source pointer; execution-level additions (copy deck, hover/focus states, imagery sourcing, dealing commands) move to a build-phase design contract. Dependency: the build gate's token clause validates against `design-tokens.json`, generated by a generator in no file — the build gate and the generator must be fixed together.

### B3. Major — The diagram redraw cannot be executed before resolving the contradictions it straddles
The redraw must place three things the document answers inconsistently: the alert bot (sidecar in prod compose vs in-core module), the reconcile cron (drawn in the SePay box; actual home is a separate binary on the core host), and the status page's connection. Redrawing before resolving the alert-placement contradiction institutionalizes one of two conflicting answers.

### B4. Nit — Role enumeration must reserve the OQ18 extension point
If OQ18 resolves to "operator staff in a separate workspace," a staff identity arrives outside any five-role enumeration written now. Enumerate the five, mark the extension point explicitly.

### B5. Nit — The `age_ms` naming alignment orphans the disclosure checklist's stale definition
The customer-visible stale disclosure is worded as "`observation_age_ms` > the feed's published stale threshold" — sweeping the naming without sweeping the disclosure copy leaves G5's honesty surface referencing a dead field name.

## C. Does the overall argument survive the combined critique?

Yes, conditionally — with one priority call. No stage found an architectural flaw; every blocker-level item is a document artifact. The four coordinated-fix seams (B1–B4) are where a naive sequential revision would break the document; treat B1–B3 as single coordinated edits. The one place the combined critique genuinely erodes the argument is its highest-order element: Gate 0 is now known to be underspecified at *every* step — it can't discriminate (Stage 5), it can't collect (A1), and its re-open has no consequence (A5). Since the entire 60-file Phase 1 plan is contingent on that gate, repairing the Gate 0 paragraph is the single highest-leverage fix in the document — cheaper than any file it gates.

**Severity summary:** 0 Blockers, 8 Major (A1–A5 additions, B1–B3 interactions), 5 Nit (A6–A8, B4–B5). All fixes are sentences or coordinated edits; no redesign.
