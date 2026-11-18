# Zoom Out Report (Stage 5), pricehub.md

Run: 2026-11-17, `/egm-review .paul/design/specs/pricehub.md feature_spec`, fresh-context `egm-zoom-out` (REVIEW mode). Standards: zoom-out-standard.md, plus visual-design-standard.md for the landing and dashboard sections. Supersedes the earlier 2026-11-17 Stage 5 report.

## Verdict

Context is sufficient, and the core design stays simple and focused on the root problem. Most of the 8 Majors from the previous zoom-out are now closed in the text:
- CUJ 6 / OQ8 now agree.
- The token source is a single canonical file.
- The SSE "deliberate middle" justification is added.
- Item 20 and item 43 now carry triggers.
- The phase vocabulary is defined.
- The cron gap is owned by DEBT-011.
- The file-plan drift is recorded in the Plan-vs-repo reconciliation.

What remains: one sequencing gap at high altitude, two contradictions between the doc and the code or design, two gaps under the visual standard, and the dashboard section growing below the doc's level.

**0 Blocker, 5 Major, 6 Nit.**

## Major

### 1. The doc does not state where Gate 0 stands, while build spend continues past it
- **Scope:** Status header (lines 4-5); G6 (line 37); Alternatives preamble (line 207); Alternative C (lines 221-225); Implementation Plan header (line 289); D4 dashboard paragraph (line 171).
- **Rationale:** G6 and D-003 say the demand artifact comes before spend. Alternatives A to C are "provisional until the Gate 0 demand artifact settles them," and Alternative C specifically cuts the dashboard. In the repo:
  - DEBT-001 is still open: the presale page cannot deploy without the operator's QR and bank fields, so no demand artifact can exist yet.
  - ROADMAP build Phases 2 to 4 are complete.
  - This revision adds a full 8-view dashboard design track.
- The only recorded sequencing override is D-009, and it covers drafting the contract annex only. A fresh reader cannot tell whether the provisional alternatives are still live.
- **Fix:** one header line stating the Gate 0 status (instrument built, not deployed, DEBT-001), plus the owner ruling that covers the build-ahead spend, or a record that none exists.

### 2. Component 2's entitlement description contradicts CUJ 2, OQ7 and the code
- **Scope:** Technical Plan, Components item 2 (line 155).
- **Rationale:** Line 155 says the check per request is `{feed, capability, region}`. CUJ 2 (line 90) and OQ7 (line 64) say the flat plan is one workspace-wide grant, and that the row shape is reserved for later plans. The code agrees with CUJ 2: `internal/entitlement/middleware.go` checks the feed with a `'*'` sentinel (D-004) and `capability = 'quotes'`. The `region` column (migration 0004, default `'VN'`) is written by `billing/machine.go` but never checked.
- **Fix:** reword to "workspace grant (`'*'` = all feeds) + capability `quotes`; region stored, not enforced in V1".

### 3. The dashboard visual direction is detailed below the doc's level and duplicates the DESIGN.md exports
- **Scope:** Dashboard visual direction (lines 158-182); Verification Plan, Rendered-surface gates (line 388).
- **Rationale:** The section carries seeds and `draw.mjs` commands, the 13px clamp history, the 4.446:1 figure, "value-identical" diff notes, DEBT pointers and a file-name mapping. All of it also lives in the DESIGN.md exports and the token files, so the spec is a third copy. Drift is already visible:
  - Palette (line 164) omits `muted-light #c9bd6e`, which is in `design-tokens.json`.
  - Line 388 allows muted on surface "only >=24px regular", while `dashboard/DESIGN.md` rows 25-26 say both ">=24px" and "never `muted` below 18px". At 18 to 23px the rule cannot be read.
- **Fix:** the spec keeps the idea, the rejected alternatives, the view contracts and the gate list. DESIGN.md owns palette values, thresholds, provenance commands and file mapping, and the spec links to it.

### 4. Dashboard Rule: thresholds are missing or are not numbers
- **Scope:** Dashboard view contracts (lines 172-180).
- **Rationale:**
  - **usage:** the quota warning with the Nâng cấp CTA has no threshold. `usage.html` has none either.
  - **admin:** "reconcile queue deltas" has no rule for when a queue item becomes a problem.
  - **feeds and overview:** the stale rule is only "> 5 s pending OQ12".
  - **overview:** the four numbers have no baselines.
- **Fix:** add a numeric quota-warning threshold and an admin-queue rule, labeled as plan config when provisional (the stale rule is already labeled that way).

### 5. The responsive gate is applied to surfaces that are desktop-first by design
- **Scope:** View-contract footnote (line 182); Rendered-surface gates (line 388).
- **Rationale:** The dashboard is declared desktop-first (1440/768, "phone is not an MVP target"), but line 388 names `verify_responsive.mjs` (280-951px) without scoping it to the landing.
  - Below 768 is unspecified for the dashboard: the "squeezed desktop" case the States Rule forbids leaving to the implementer.
  - Billing on a phone: a customer cannot scan a QR shown on their own screen, and no fallback is specified.
- **Fix:** scope the gate (landing 280-951; dashboard: a stated minimum width plus defined below-minimum behavior). Give checkout a phone fallback (bank-app deep link, or amount and reference to copy), or record that phone checkout is out of scope.

## Nit

6. **Competitor test** (line 163): the "stripe/band as price line" motif fits any market-data console. Name what belongs to pricehub (route generation and data age become the band).
7. **Gate Rule wording** (line 388): it does not say the gates run on the production build, or whether Node 22 and Chrome are available in this environment.
8. **Diagram** (lines 133-136): the inner REST/SSE box breaks the core box's outer border on two rows.
9. **Alert placement** (item 4, line 148, item 32): drawn both as a sidecar and as a core package. Carried from the prior pass.
10. **Speculative clause** (line 155): the "adapter canary, when a second live feed exists" text belongs in PLANNING.md or the runbook.
11. **Header lines** (lines 4-5): process narrative ahead of the product summary. Shorten to the status plus one pointer to the reviews folder.

## Checked against the repo

- **Code reuse:** no proposed utility duplicates existing code. Items 14, 16, 27, 28 and 30 are mapped correctly to existing files. Item 25 composes the SePay/vietqr render URL instead of building a bespoke encoder.
- **Cron:** DEBT-011 is accurate; `go-core/cmd/` holds only `core/main.go`.
- **Dashboard:** `dashboard/` holds only a Dockerfile, so items 42-53 are the outstanding work.
- **Evidence:** all 8 dashboard views, their PNGs, DESIGN.md, tokens, tailwind config and qa-report exist.
- **Imagery:** the waiver is explicit and gives a reason, and the testimonial section was dropped.
- **Data plane:** still minimal.
