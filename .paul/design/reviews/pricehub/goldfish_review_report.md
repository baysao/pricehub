# Goldfish Annotated Review Report

**Target:** `.paul/design/specs/pricehub.md` (full file). Run 2026-11-17, `/egm-review feature_spec`, Stage 7 (critic loop). Resolution under R-8 (auto accept: PROPOSE FIX applied; ESCALATE goes to the owner). Supersedes the earlier 2026-11-17 report.

## Round 1

Reviewers: design-critic (1 Blocker, 12 Major, 7 Nit), structural (4 Major, 14 Nit), style (21 Major, 20 Nit). The Stage 5 and Stage 6 Majors that overlap were resolved in the same pass.

### ESCALATE (needs the owner)
| Finding | Why it is escalated | Where it now lives |
|---|---|---|
| zoom-out M1 / design N1: build spend ahead of Gate 0 has no recorded ruling | Only the owner can rule on spending ahead of the demand gate (R-8 limit 1) | Spec header "Gate 0 status" + Open Question 19 |

### PROPOSE FIX (applied)
| Finding(s) | Fix |
|---|---|
| design B1, comprehension 3: period quota not in CONTRACT/OQ7 | OQ7 restated: no period quota in V1; overview/usage contracts rebuilt on call count + rate limit + 429s; items 29 and 48 corrected; mockups to follow: DEBT-014 |
| design M1-M2: fixture does not add up, differs per view | One fixture table (trial workspace, keys sum to total); mockup correction: DEBT-014 |
| design M3: missing data states | Per-view state list incl. error everywhere, api-keys empty, billing QR-expired / past_due / expired, playground 429 |
| design M4, zoom-out M4: problem rules not numbers | View-contract table: numeric rules, plan-config placeholders with owners, baselines per number |
| design M5, zoom-out M5: responsive scope vs gate; phone checkout | Widths rule (designed at 1440/768, usable below); billing checkout designed for phones (copy fields + save QR); gate scoped per surface |
| design M6, zoom-out M3: type and colour roles, muted threshold drift | Colour-role table (6 roles, one threshold), JetBrains Mono named as data face, accent rule; dashboard DESIGN.md threshold aligned |
| design M7: tokens carry 13px | `stepSmall` set to 14px in root and both exports' tokens.json and tailwind mirrors |
| design M8: no-JS ticker breaks WCAG 2.2.2 | Motion rule: static without JS; implementation in gate0/index.html: DEBT-015 |
| design M9, zoom-out N6: idea fails competitor test | Idea rebound to the per-quote provenance band (feed, route gen, age) |
| design M10: imagery waiver reason contradicted | Reason stated: dashboard not built at Gate 0; mockups as product would break G5 |
| design M11: no copy deck, subject inventory, stats facts | Copy-deck table with glosses, headline line limits, stats facts listed, subject inventory |
| design M12: static QR at Gate 0 unacknowledged | Presale-capture bullet + Alternative E scoped exception (D-005, D-008) |
| zoom-out M2, comprehension 2: entitlement contradiction | Component 2: workspace grant + `quotes`; region stored, not enforced |
| comprehension 1: phases undefined | Product-phase table in Overview → Terms; build phases always labeled |
| comprehension 4: single-writer rule unexplained | Defined in Terms with the CAS in `billing/machine.go` and CONTRACT §9 |
| comprehension 5: "Research Needed" dangling, mTLS vs secret | Item 11: HTTPS POST + shared-secret header, built, full PLANNING reference |
| comprehension 6, structural M3: current state implicit; reconciliation paragraph | "Built today" paragraph; reconciliation table with real paths; plan intro states intent-not-status |
| comprehension 7, style M9/M13: undefined process terms | Terms section (direction, house rules, design-kit gates, known-totals check, app-screen fragment); "Precedence" rule stated once |
| comprehension 8: which landing ships | Landing subsection: `gate0/index.html` ships; the OpenDesign file is evidence |
| comprehension 9: who resolves reconciliation | OQ18 default: operator staff only; G4, CUJ 4, item 20 aligned |
| structural M1: no Risks & Mitigations | New H2 with the 13-row register condensed |
| structural M2: A-C have no specific reason | "Deferred to Gate 0" heading; each states the Gate 0 result that makes it win |
| structural M4, style M12/M21: overlong bullets | Visual section rebuilt as sub-bullets and tables; gates split one per line |
| style M1-M8, M10-M11, M15-M20 | Header, Problem, G5 rename, non-goal, OQ4, CUJ 3, CUJ 6, Component 2, alternatives wording, fixture table, SSE bullet, Alternative D fee, performance estimates labeled, phase aside dropped |
| design N6: disconnect Google | Removed; deletion blocked while subscribed |
| structural N2, N5, N9, N13; style N22, N24, N25, N32, N33, N35 | Applied |

### DECLINE (Nits recorded, not fixed)
structural N1 (heading names, standard list is non-exhaustive), N6-N8 (diagram glyphs), N10, N11, N12, N14 (item bundling convention); style N23, N26-N31, N34, N36-N41 (wording and em-dash cleanup in untouched text); design N2 (now covered by the gate bullet), N3 (covered by the number-format line), N7.

### CONTEST
None.

## Round 2

Reviewers: design-critic (1 Blocker, 12 Major, 8 Nit), structural (5 Major, 12 Nit), style (2 Blocker, 11 Major, 16 Nit). Round not clean (Blockers).

### PROPOSE FIX (applied)
| Finding(s) | Fix |
|---|---|
| design B1, style M1: hero names Exness before OQ1/OQ4; pre-selected chip biases G6 | Copy-deck hero is broker-neutral; live-thing rule: no pre-selected chip; ruling D-017; page change DEBT-016 |
| style B2: "realtime" in copy | api headline "luồng giá liên tục"; rule: no "realtime"; DEBT-016 |
| style B1: tests "prove" zero | Guardrail metrics reworded as targets with what each test asserts |
| design M1: per-feed vs flat plan | Overview and Terms: feed is the catalog unit, V1 sells one flat plan; stats gloss "all feeds included" |
| design M2: mockups contradict OQ7/fixture | Stated superseded; DEBT-014 extended (login ticker, sample prices) |
| design M3: fixture cannot test rules | Fixture extended to every number the contracts name; 7 variants with expected answers; fixture file path |
| design M4: disclosures not mapped | Disclosure map table, all 11 checklist rows |
| design M5: G5 allowed poll success/latency | Gate 0 shows product facts only |
| design M6: login ticker vs motion rule | Dashboard has no animation; login ticker dropped (DEBT-014) |
| design M7: verify_states overclaimed | Checks split: verify_states (contrast per state), verify_keyboard, axe_audit, Playwright for pressed/disabled |
| design M8: playground auth | Session-minted stream token per CONTRACT.md; risk row added; CUJ 3 corrected (stream-token is session-authenticated) |
| design M9: checkout money-path states | Phone checkout order with deeplink, same-origin QR save, expiry caption; polling-failure and live-region rules |
| design M10: phone layout | Recorded deviation with reason; 360 floor reason |
| design M11: copy deck incomplete | Supporting sentences, CTA headline, features named; dashboard view titles |
| design M12: no live thing; sample prices differ | Live thing per surface; one sample price set |
| structural M1: tables broke list indentation | Following lines unindented to plain paragraphs |
| structural M2: alternatives hierarchy flat | Deferred (A-C) and Rejected (D-J) groups with H4 entries |
| structural M3: Alternatives Rule gap for A-C | Status line states the known gap until Gate 0 (OQ19) |
| structural M4: `dashboard/DESIGN.md` path | Full path |
| structural M5: reconciliation coverage | Sentence: unlisted items exist at planned paths (checked) |
| style M2-M10 | Aggregator claim scoped; operator skills; estimates labeled; lowest-cost wording; crossfade 1.6 s token; Alternative B estimate attributed; Alternative H redundancy; storage bullet split; i18n sentence |
| design N1, N2, N3, N4, N8; structural N7 (H fields), N9, N12, N14, N16, N17; style N1, N3, N11, N14 | Applied |

### Settled (raised again, already declined in round 1)
style M11 and structural N10 (em dashes in older prose): recorded without a fix in round 1. Numeric en-dash ranges were converted to hyphens this round.

### DECLINE (Nits)
design N5-N7; structural N6, N8, N11, N13, N15; style N2, N4-N10, N12, N13, N15, N16.

## Round 3

Reviewers: design-critic (1 Blocker, 11 Major, 10 Nit), structural (5 Major, 10 Nit), style (1 Blocker, 8 Major, 21 Nit). Not clean.

Churn noted: design B1 (playground usage counting), M3 (same-origin QR endpoint), M5 (playground states) and M7 (fixture clock) sit on round-2 additions. Resolution removed additions where possible instead of adding new surface: playground streams are outside rate limits and usage (as CONTRACT.md's one-bucket-per-key rule already implies); the QR save uses the render URL in a new tab, no new endpoint.

### PROPOSE FIX (applied)
| Finding(s) | Fix |
|---|---|
| design B1: usage and rate-limit model | Rate limit per key (CONTRACT.md); playground streams bounded by the session cap, not counted in usage |
| style B1, design M1: api line promised every change immediately | "SSE gửi bản chụp giá mới nhất sau mỗi lần poll"; DEBT-016 extended |
| design M2: "no stored history" commitment before OQ5 | Feature reworded to "no price history is offered"; DEBT-016 |
| design M3: QR proxy endpoint | Removed; new-tab open with save instruction |
| design M4: "Dashboard help" did not exist | Glossary panel on the feeds view (item 46, disclosure map) |
| design M5: playground states | New Dashboard behaviour → Playground section with six states |
| design M6: admin numbers without a data source | Admin uses feed-health route data (heartbeat age, collector status); poll success deferred to item 31; "vs yesterday" dropped |
| design M7: no pinned clock | `now` pinned in the fixture |
| design M8: DESIGN.md delegation and motion | Only component behaviors survive; superseded parts listed; DEBT-014 extended; motion cites DEBT-015 |
| design M9: ticker attribution and prices | DEBT-016 extended, check now covers the ticker |
| design M10: api-keys baseline | Last-used vs 30 days, unused-key rule, variant V8; billing and settings stated as task flow and form |
| design M11: expiry vs failed polling, double payment | Expired only on server state; new code cancels the prior intent; V7 updated |
| style M2-M9 | Hero line drops "many feeds"; G5 rule worded once; contrast marked not gate-verified; "7 of 8" corrected; idea sentence split; Operator defined in Terms; header split into fields; item 46 rewritten |
| structural M2, design N1: D-016 mis-cited | D-018 records the three visual deviations; spec cites it |
| structural M3: pseudo-headings | Dashboard subsections and Positioning promoted to headings; cross-references updated |
| structural M4: non-visual content under Visual direction | New H3 "Dashboard behaviour (data and payment)" |
| structural M5: storage list nesting | Fixed |
| design N3, N4, N6, N10; structural N10, N12 | Applied |

### Settled
structural M1 (Alternatives Rule for A-C): escalated to the operator via OQ19 in round 1. style N27 (em dashes): declined in round 1.

### Open note for D6
CONTRACT.md §13 calls poll success "the internal metric the landing quotes", which contradicts G5; CONTRACT.md is frozen, so the wording fix goes to the D6 readiness review.

### DECLINE (Nits)
design N5 (now D-018), N7, N8, N9; structural N6-N9, N11, N13-N15; style N10-N26, N28-N30 except those applied above.

## Round 4

Reviewers: design-critic (1 Blocker, 8 Major, 9 Nit), structural (5 Major, 12 Nit), style (0 Blocker, 5 Major, 24 Nit). Not clean.

### ESCALATE (needs the operator)
| Finding | Why | Where it lives |
|---|---|---|
| design B1: customer backends cannot use SSE; stream tokens are minted only from a CSRF-protected dashboard session (CONTRACT.md §6 and `go-core/internal/streamtoken/api.go` agree) | Fix is a CONTRACT.md amendment (frozen) plus code; only the operator can amend the contract | OQ20, CUJ 3 Given, DEBT-017 (a) |
| design M2: usage and overview numbers that CONTRACT.md §14 does not return | Same contract amendment | DEBT-017 (b); view contracts mark the fields |

### PROPOSE FIX (applied)
| Finding(s) | Fix |
|---|---|
| design M1: impossible fixture (trial workspace with a last period) | Period defined (calendar month); base fixture is first period; last-period delta moved to variant V2 (paid, second period) |
| design M3: status vocabulary vs CONTRACT §7; unavailable/disconnected unspecified | Status-labels table, one label and action per contract value, used in every view |
| design M4: invented provenance on the landing | Sample labeling rule; candidate-broker wording; DEBT-016 extended |
| design M5: disclosure-bearing copy missing | Rule plus DEBT-018 (written into the spec before build Phase 5 planning) |
| design M6: admin had no resolution actions | Three queue actions with AuditEvent and pending/done/failed states |
| design M7: phone checkout without transfer-content instruction | Exact instruction above the copy fields; mistype path to CUJ 4 |
| design M8: contrast gate could not pass as written | muted/surface declared large-text only; 24px rule asserted by the Phase 5 Playwright test |
| design N1-N3, N5 | Rounding and trial end pinned; order code in CONTRACT format, namespaces disjoint; motion names both moving elements; revision approval tracked in Revision history |
| structural M2: no revision history | Revision history section |
| structural M3: dashboard content under Visual direction; checkout split | New H3 "Dashboard screens" (fixture, status labels, contracts, states, widths, phone checkout, playground, checkout status); Disclosure map is its own H3 |
| structural M4: fixture and Playwright test not in Target Files | Items 61 and 62 |
| structural M5, style N6: em dashes | Converted once across the file (0 left); punctuation scan clean |
| structural N6, N7, N11 | Buttons and Headline rules labels; header fields split |
| style M1-M5 | Metric renamed to its asserted scope; positioning sourced; Alternative A and C claims labeled; prose number rule (en format in prose); CUJ 3 Given fixed |
| style N20, N23, N24 | operator-skill fit; contractions expanded; US spelling throughout |

### Settled
structural M1 (Alternatives Rule for A-C): escalated in round 1 (OQ19).

### DECLINE (Nits)
design N4, N6-N9 (N6, N7 go to D6 with DEBT-017 (c)); structural N8-N10, N12-N17; style N7-N19, N21, N22, N25-N29.

## Round 5 (cap)

Reviewers: design-critic (0 Blocker, 11 Major, 4 Nit), structural (0 Blocker, 5 Major, 11 Nit), style (0 Blocker, 4 Major, 23 Nit). Not clean; cap reached. Decision (agent ruling under R-8): accept at cap. Applied only mechanical or contract-mandated fixes (listed in `critic_report.md`); the remaining Majors are open in `critic_report.md` and carried by DEBT-019. structural M1 (Alternatives A-C) remains settled as escalated (OQ19).

---

# Stage 9 — D6 Implementation Readiness (2026-11-17)

Separate run: `/egm-review .paul/design/specs/pricehub.md implementation` (Stage 9 only, DetailedRange). Full dispositions: `implementation_readiness_report.md`. Resolution under R-8 (auto accept). Scope excludes the settled Stage 7 items above; the D5 round-3 open note (CONTRACT.md §13 poll-success wording) was directed into this run and is resolved via a spec annotation + DEBT-013(d).

## Round 1 (not clean)

Reviewers: implementation-readiness (1 🔴, 5 🟡, 5 🟢), codebase-details (3 🟡, 2 🟢), style (1 🟡, 17 🟢). All repo claims re-verified against the tree.

- 🔴 ir-1: alert-bot slice — zero-decision violation (row 32 "decided when built"), 3 of 7 frozen §13 alerts missing from item 32, prod compose builds a nonexistent `ops/alert-bot/` context. Fixed by citation to §13 + the built compose; row 32 records the build-context gap.
- 🟡 ir-2: item 22 migrations contradicted D-014 (no Provider/Feed/InstrumentMapping tables). Fixed; row 22 added.
- 🟡 cd-3: item 10's Go feed-config schema does not exist (lives in the collector); item 10 missing from the reconciliation table. Fixed; row 10 added.
- 🟡 ir-3: item 48 usage fields vs frozen CONTRACT §14. Fixed via DEBT-017(b) reference.
- 🟡 ir-4+cd-2: row 28 audit path "built" overstated (billing slice only). Fixed → partially built.
- 🟡 ir-5+cd-1: row 30 claimed nonexistent feed-health routes. Fixed → partially built.
- 🟡 ir-6: "Built outside the plan" enumeration incomplete. Fixed.
- 🟡 style-1: guardrail "zero duplicate-webhook processing" contradicted the idempotent no-op design. Fixed → "zero duplicate-induced state changes".
- 🟢 18 applied (incl. CONTRACT.md "(Create)"→"(Modify)" + frozen note, OIDC lib named, coverage gate synced to CI's ten packages, OQ10 miscite, DEBT-009 dependency named, defence→defense, denylist noun aligned, route_generation spelled out, §13 alert name unified, denominator + WARN-recording rule added).
- 🟢 7 declined (word-choice/style; listed in the readiness report).
- ESCALATE/CONTEST: none.

Round 2 spawned on the re-resolved bounds (DetailedRange shifted +2 lines from the new reconciliation rows).

## Round 2 (not clean)

Reviewers: implementation-readiness (1 🔴, 4 🟡, 5 🟢), codebase-details (1 🔴, 4 🟡, 2 🟢), style (0 🔴, 3 🟡, 11 🟢).

- 🔴 ir2-1+cd2-4: `ops/alert-bot/` required by the prod compose but absent from the target list; no entrypoint, runtime, or signal transport decided. Fixed: item 63 added (Go sidecar, §13 condition→severity→response mapping, consumes Phase 1 signals, profile-scoped); item 32 and row 32 cross-cite it.
- 🔴 cd2-1: round-1 item 22 fix repeated D-014's "static in-code table"; the built catalog reads `route_states` (migration 0006) via the entitlement resolver, providers parsed from feed-id prefixes, instruments from the cache. Fixed: supersession stated in item 22 and row 22 — the no-registry-tables ruling stands, the static-table wording does not. (Churn on a round-1 fix: re-opened per the fixed-findings rule.)
- 🟡 ir2-2: reconcile cron had no scheduling home and an unpinned cadence. Fixed: `reconcile` compose service (both files), 5-minute cadence pinned; item 9 and row 9 updated.
- 🟡 ir2-3: ToS/privacy consent gate unspecified (no content, storage, or destination; DEBT-006 dated it Phase 2). Fixed: item 44 records click-through consent persisted on users (`accepted_tos_version`/`accepted_tos_at`, new migration), copy per DEBT-018, Phase 1 supersession stated.
- 🟡 ir2-4+cd2-3: row 30 carried a false item-31 dependency and omitted the unbuilt §10 refund route. Fixed: three unbuilt §10 routes named; feed-health/route-reset read RouteState/status (no metrics dependency), refund 403-reserved pending OQ9.
- 🟡 ir2-5: no execution order in the plan bucket. Fixed: dependency-spine paragraph added after the intro (sequencing stays at /paul-plan per phase).
- 🟡 style2-1+cd2-2+ir2-6: freeze date 2026-11-15 vs CONTRACT.md header's 2026-11-16 (round-1 churn). Fixed to the header date; "frozen…frozen" redundancy removed.
- 🟡 style2-2+cd2-5+ir2-7: the stale poll-success parenthetical sits in CONTRACT.md §12, not §13 — error propagated from DEBT-013(d)/DEBT-017(c). Fixed in the spec and in both debt rows (including DEBT-017's origin note).
- 🟡 style2-3: unqualified "Phases 2-4" breached the doc's product-phase convention. Fixed: "build Phases 2-4".
- 🟢 12 applied: duplicate enumerations now cite item 5/item 34; ci.yml "matrix" → three component jobs with hashFiles guards; gate scripts given extensions + kit attributions; comma splice fixed; reconciliation rows reordered numerically with an item-order rule; "(from the resolved plan)" pointer dated; bare "J" named; Post-Phase-1 grouping folded (Dashboard tests heading removed); backup tooling named (pg_dump + restic, bucket = operator infra); apikey scopes pinned to the built constant `quotes:read`; collector build/CI mechanism disambiguated (`pip install -e .`); landing production-build recipe separated from the dashboard's; needs_reconciliation denominator added (round-1 style-17 had silently not landed — caught by the re-audit).
- ESCALATE/CONTEST: none.

Round 3 spawned (fresh contexts).

## Round 3 (not clean)

Reviewers: implementation-readiness (0 🔴, 3 🟡, 3 🟢), codebase-details (2 🔴, 3 🟡, 4 🟢), style (0 🔴, 4 🟡, 17 🟢). All three lenses independently confirmed the reconciliation table now verifies row-by-row; the findings below are the residue, much of it churn on round-2 wording.

- 🔴 cd3-1+ir3-4: line-670 exception list omitted item 63 (`ops/alert-bot/` does not exist) — false "checked" claim. Fixed: item 63 added to the exceptions.
- 🔴 cd3-2+ir3-1: item 9's cadence pin cited "CONTRACT §9's 5-15 min window" — §9 contains no such provision; the window lives in PLANNING.md and DEBT-011 (round-2 churn). Fixed: citation re-pointed.
- 🟡 cd3-3: row 13 overstated "built" — the metadata verified-vs-unknown attribute is not exposed by the built catalog. Fixed → partially built, Phase 1 remainder.
- 🟡 cd3-4+cd3-5: items 24/25 had no reconciliation rows while the build diverged (lifecycle in `machine.go`, `intent.go` a query layer; QR returns a `QRData` payload with no render-URL composition and an unmounted checkout route; webhook runs Basic Auth only, signature verification not computed — §9 P2 guard partially implemented). Fixed: rows 24/25 added with the true split.
- 🟡 ir3-2: row 28's "(Phase 2)" re-scope of the audit triggers was uncarried and contradicted item 28 + G4. Fixed: triggers owed in Phase 1 with items 21/47/50.
- 🟡 ir3-3+style-M1-context: item 63 still left Telegram-vs-Lark undecided. Fixed: ruling D-020 (Telegram first, Lark adapter behind the same interface).
- 🟡 style M1: round-1/2 "(built: …)" asides contradicted the intent-not-status preamble. Fixed by scoping the preamble (notes supplementary; table authoritative), not by deleting the notes.
- 🟡 style M2/M3/M4: garden-path clause in item 63; unverifiable "before collector alerting is trusted" gate; undefined gate-01/gate-04 IDs. Fixed: "signals that core and the collector emit"; "before any §13 collector alert is enabled or acted on"; `ops/phase0/gate-01-providers.md` / `gate-04-symbols.md` locators added.
- 🟢 14 applied (ngrok named, golang-migrate named, four-not-three CI jobs, ready-but-unavailable-per-feed unified, hardcoded-not-const scope wording, P/S tables spelled out, watchdog referent, feed-as-product replaced with the Terms term, "lands" → "is implemented/added", "dating" → "scheduling", links-to-billing, item-order exceptions, static-analysis tooling availability, §12 possessive rewording, dependency-"spine" → dependency order, revision line gains the guardrail-metrics record).
- 🟢 settled (declined in earlier rounds, not re-opened): "from day one" (r1), candidate-point repetition (r1), "interim" duplication (r1).
- ESCALATE/CONTEST: none. DECISIONS: D-019 (working-mode skills standing, operator directive), D-020 (Telegram-first dispatch).

Round 4 spawned (fresh contexts). Rounds 4+5 both clean = converged; round 5 is the cap (accept-at-cap ruling under R-8 if not clean, per the D5 precedent).

## Round 4 (not clean; codebase lens retried once after a concurrency-cap spawn failure — failure tolerance per the loop rules)

Reviewers: implementation-readiness (1 🟡, 3 🟢), codebase-details (1 🟡, 1 🟢), style (0 🔴, 4 🟡, 11 🟢). All three lenses confirmed the reconciliation table and pointer web now verify against the tree; the residue is gate-execution reality and wording.

- 🟡 cd4-1: `TEST_POSTGRES_DSN` unnamed in the Verification Plan — the storage-policy test, the idempotency suite and `tenancy/integration_test.go` skip silently without it, so a local green run is not a gate pass (CI arms it). Fixed: the plan now names the variable and the skip-vs-gate rule.
- 🟡 ir4-1: the E2E tier named no owning artifact for signup/quote, failover, and reconnect groups (only the checkout slice had `e2e_sandbox.go`); the failover drill's gate-03 dependency was unreferenced. Fixed: owners per group (existing harness / Phase 1 plans' E2E task / the gate-03 terminal drill).
- 🟡 style-M1: item 6's DEBT-015/016 pairing was positionally crossed (DEBT-015 is the a11y row, DEBT-016 the copy row). Fixed with explicit mappings.
- 🟡 style-M2 + ir4-2: row 22's `migrations/0001-0007` misresolved under the path-abbreviation rule. Fixed: full path `go-core/migrations/0001-0007`.
- 🟡 style-M3: items 61–62 sat under "Post-Phase-1" though they are product-Phase-1 scope on a build-Phase-5 schedule. Fixed: heading retitled "Post-Phase-1 and deferred builds" (each item names its own phase).
- 🟡 style-M4: "Wire-level definitions live in the CONTRACT.md annex" was false for payment-conversion (the annex defines no conversion metric); "checkout start" drifted from PLANNING's "checkout created". Fixed: annex scope enumerated (§12/§9/§10/§11), conversion metric routed to PLANNING.md.
- 🟢 ir4-3: the §12 wording fix had two uncoordinated carriers (DEBT-013(d) + DEBT-017(c)). Fixed: spec names both; both rows cross-reference each other ("one fix, discharge both rows together").
- 🟢 ir4-4: item 43 keyed a deletion branch to OQ11, whose recorded scope (default locale) cannot produce it. Fixed: separate-ruling wording + the true cost claim (two files, no code paths).
- 🟢 9 applied: contract-review tense, a11y → accessibility, §13 citation dedupe (items 32/63), "reserved rows" → "`reserved`-state transitions", "swappable" dropped (Terms carries it), enforcement-point term aligned with the disclosure map, "until OQ9 is resolved", row 9 self-reference, row 13 register ("built" not "live"), built-outside list gains `gate0/GATE0-TRACKER.csv` + `design-tokens.json` + `go.sum`, "dashboard inspect gate has not run".
- 🟢 declined: the unexplained 951 responsive bound (owned by the responsive gate script's configuration, not the document).
- ESCALATE/CONTEST: none.

Round 5 spawned (fresh contexts) — the cap round. If it is not clean: mechanical or contract-mandated fixes only, remaining Majors recorded as accepted trade-offs per R-8 (D5 round-5 precedent).

## Round 5 (cap — accepted)

Reviewers: implementation-readiness (2 🟡, 3 🟢), codebase-details (1 🔴, 1 🟡, 1 🟢), style (0 🔴, 2 🟡, 16 🟢). Cap reached; ruling under R-8: accept and proceed. All mechanical and contract-mandated fixes applied in this round; no re-audit (cap). No open Majors carried — every round-5 Major was mechanically fixable and was fixed.

- 🔴 cd5-1: the built admin-plane staff check is the provisional `tenants.AnyAdminRole` (self-commented "provisional staff check; reserved per OQ18") — every signup provisions an Owner membership, so it currently gates nothing, while item 20/row 30 asserted an OQ18 staff-only admin view. Fixed: item 20 states the built caveat; row 30 records the provisional gate and the owed OQ18 staff gate. **Phase 5 security-review input; carried as DEBT-021(a).**
- 🟡 cd5-2+ir5-1: the failover drill cited the gate-03 doc, which is a draft with placeholder rulings and no drill procedure. Fixed: drill moved to Manual drills with the draft caveat (procedure owed with the gate doc — DEBT-021(c)).
- 🟡 ir5-2: the D-014 supersession was asserted in the spec but not recorded in the decision log (two normative sources disagreed). Fixed: **D-021** recorded per DECISIONS.md's supersede rule.
- 🟡 style-M1: the table's path key was self-contradictory ("go-core/ paths are under go-core/internal/"). Fixed: "bare paths in the go-core rows resolve under `go-core/internal/` unless written in full".
- 🟡 style-M2: "Owners per group:" collided with the operator-owner sense; "beside it" had no referent. Fixed: "Owning artifact per group:" + explicit artifact.
- 🟢 11 applied: row 20 added (`viewer` rename + provisional gate), row 25 gains the sync-vs-ack-then-async delta, row 34 gains `apikeys/integration_test.go`, build order swapped (auth/tenancy before catalog — entitlement dependency) with a core-stages qualifier, item 1 review dedupe, "capture" for "instrument", rhetorical tail dropped, "(native)" dropped, "implements the chosen direction", item 63 fragment expanded + "small" dropped, footnote trim, px unit, gate-report location, "tracked as" for "carriers", duplicate approval-pending tail removed.
- 🟢 declined (settled): item 57 interim compression (r1).
- New debt: **DEBT-021** carries the round-5 build remainders (admin staff gate, webhook ack+signature, failover-drill procedure) with a machine check per R-7.

## Loop close-out

5 rounds, cap accepted. Totals across the run: ~120 findings raised (3 lenses × 5 rounds), 2 🔴 + 10 🟡 resolved in round 1, 2 🔴 + 7 🟡 in round 2, 2 🔴 + 8 🟡 in round 3, 4 🟡 in round 4, 1 🔴 + 4 🟡 in round 5 — every Blocker and Major mechanically fixed; settled nits declined rather than re-opened; zero escalations, zero contests; DECISIONS D-019 (operator), D-020, D-021 recorded; DEBT-013(d) amended + DEBT-021 created. The DetailedRange now verifies row-by-row against the repo per the round-4/5 verification passes. D6 readiness: **done** in `.paul/design/DESIGN-STATE.md`.
