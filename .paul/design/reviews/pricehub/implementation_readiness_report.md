# Implementation Readiness Report

**Target:** `.paul/design/specs/pricehub.md`, DetailedRange (the `## Detailed Implementation Plan` H2 through end of file). Run 2026-11-17, `/egm-review .paul/design/specs/pricehub.md implementation` (Stage 9; D6 readiness re-run). Supersedes the 2026-11-15 pre-revision run. Resolution under R-8 (auto accept: PROPOSE FIX applied; owner-owned items reference their existing carriers).

Reviewers (fresh-context Goldfish, one batch per round): `implementation_readiness` (standard: implementation-readiness-standard), `codebase_details` (standard: implementation-readiness-standard), `style` (persona rubric).

## Round 1

Reviewers: implementation-readiness (1 Blocker, 5 Major, 5 Nit), codebase-details (3 Major, 2 Nit), style (1 Major, 17 Nit). Every repo claim in the audited range was checked against the working tree; the reconciliation rows not flagged below verified accurate (including rows 9, 11, 13-16, 18, 21, 27, 34, the not-built rows, the blanket "exists at planned path" line after this round's row additions, and all ten named gate scripts).

### PROPOSE FIX (applied)

| Finding(s) | Fix |
|---|---|
| ir-1 (🔴, items 4/32, row 32): alert-bot slice undecided and unbuildable — prod compose wires an `ops/alert-bot` build context that does not exist; item 32 named 4 of the 7 frozen §13 alerts and left the channel open; row 32 deferred the deployment shape | Item 32 rewritten to cite CONTRACT.md §13: all seven alert definitions (heartbeat-absence, stale-while-session-open, webhook-failure, webhook-ack-timeout, cache-empty-at-market-open, reconcile-backlog, disk-usage), sidecar shape per the built prod compose with the missing build context named, signal emission Phase 1 / channel wiring Phase 6 per §13 (no new ruling needed — the frozen contract already decides). Row 32 records the decided shape and the build-context gap |
| ir-2 (🟡, item 22): migrations required Provider/Feed/InstrumentMapping tables, contradicting D-014 (static in-code catalog, no registry before gate-01); none exist in migrations 0001-0007 | Item 22 scoped to control-plane entities + RouteState/RouteChangeEvent; the D-014 no-table ruling stated in the item. New reconciliation row 22 records the partially-built state |
| cd-3 (🟡, item 10): the described Go-side versioned feed-config schema does not exist — the validation lives in `collector/collector/config.py` (feed artifact `collector/config/feed-001.yaml`); item 10 was not in the reconciliation table, so the blanket "exists at planned path" line covered it wrongly | Item 10 rewritten to the built state (env-only Go config; schema+validation in the collector; Go-side per-feed schema waits for gate-04/OQ12). New reconciliation row 10 |
| ir-3 (🟡, item 48): usage view demands last-period and 429-count fields the frozen CONTRACT §14 does not return | Item 48 now cites DEBT-017(b) as the amendment carrier; until it lands the view renders what §14 returns |
| ir-4 + cd-2 (🟡, row 28): "built, other path" overstated the audit path — AuditEvent fires only on the billing slice | Row 28 → "partially built: billing slice only (`billing/machine.go` `writeAudit` + `billing/admin.go`); key create/revoke, role change, entitlement grant/revoke triggers unbuilt (Phase 2)" |
| ir-5 + cd-1 (🟡, row 30): "built, other path" claimed feed-health routes that do not exist anywhere in `go-core` | Row 30 → "partially built: reconcile-queue, `payments/{id}/resolve`, invoice routes; §10 feed-health and `route-reset` unbuilt, depend on item 31 (not built)" |
| ir-6 (🟡, line 667): "Built outside the plan" materially incomplete (go-core Dockerfile, `streamtoken/api.go`, auth jwt/csrf/session, `apikeys/enricher.go`, `collector/config/feed-001.yaml`, ~12 per-package test suites) | Enumeration extended; "(build Phases 2-4)" disambiguated to "built during Phases 2-4" |
| cd-4 + style-2 (🟢, item 1): CONTRACT.md marked "(Create)" although it exists as the frozen v0.1.0 implemented contract | Item 1 → "(Modify)", frozen status + amendment carriers (DEBT-013, DEBT-017) stated; regeneration forbidden |
| style-1 (🟡, line 686): guardrail "zero duplicate-webhook processing" contradicts the plan's own ack-then-async idempotent design and names no measurable quantity | Reworded: "zero duplicate-induced state changes — every duplicate webhook is received, verified and acked as an idempotent no-op (the idempotency suite covers the duplicate, replay and race cases)" |
| cd-5 (🟢, line 671): collector build command unnamed | "`python -m build` (collector package artifact; CI installs it editable)" |
| ir-7 (🟢, item 7): OIDC lib unnamed | "`golang.org/x/oauth2`, already resolved in go.mod" |
| ir-8 (🟢, lines 559/672): coverage gate drifted from the plan (CI enforces ten packages, plan said four) | Both lines updated to the built gate's ten-package list |
| ir-9 (🟢, item 50): invoice retention miscited to OQ10 | Cited to PRD PAY-09 (financial records); OQ10 scoped to e-invoice compliance/numbering |
| ir-10 (🟢, line 674): E2E sandbox gate hid the operator credential dependency | "(needs operator SePay sandbox credentials — DEBT-009)" added |
| ir-11 (🟢, item 6): Gate 0 page presented G5-clean while the built page carries open copy/a11y debt | "tracked as DEBT-015 and DEBT-016, not silently accepted" added |
| style-5 (🟢, item 11): embedded "(decided and built; ...)" status claim inside the intent-only list | Replaced with a pointer to the reconciliation table |
| style-6 (🟢, lines 592/628): one alert, two names ("stale-while-session-open" vs "stale-while-open") | Runbook line aligned to the §13 name |
| style-7 (🟢, line 593 vs 509): "token denylist" vs the defining section's "name denylist" | Aligned to "name denylist" |
| style-12 (🟢, line 613): "gen" shorthand for the Terms-defined field | "`route_generation` increments by 1" |
| style-15 + 16 (🟢, line 685): en-GB "defence"; WARN defenses had no recording place | "defense"; defenses recorded "in the gate report's notes" |
| style-17 (🟢, line 686): `needs_reconciliation` < 5%/month had no denominator | "< 5% of the month's payment orders (definition: CONTRACT.md §13)" |
| style-18 (🟢, lines 686/687): "before collector alerting is trusted" duplicated in adjacent bullets | Kept once (Metrics verification bullet) |
| D5 round-3 directed note (CONTRACT.md §13 poll-success parenthetical contradicts G5; contract frozen) | Spec records the staleness and names the carrier; DEBT-013 gained item (d) so the obligation is machine-tracked (R-7) |

### DECLINE (nits recorded, not fixed)

style-3 (SSE enumeration restated in items 1 and 18 — item 18 is the implementation site and reads as a checklist), style-4 (partially folded into the item 7 edit), style-8 ("asserts" as plural noun), style-9 ("builds the chosen direction"), style-10 ("from day one"), style-11 ("point" repetition in item 44), style-13 ("interim" duplication in item 57), style-14's residual wording preference (the substantive double-role ambiguity was fixed in the line-667 edit).

### ESCALATE / CONTEST

None. Every owner-owned item (DEBT-009 credentials, DEBT-017 contract amendment) already has its carrier; the fixes reference them instead of duplicating ownership.

## Round 2

Reviewers: implementation-readiness (1 Blocker, 4 Major, 5 Nit), codebase-details (1 Blocker, 4 Major, 2 Nit), style (0 Blocker, 3 Major, 11 Nit). Not clean — two Blockers, both partly churn on round-1 fixes (caught by the re-audit, which is the loop working).

| Finding(s) | Fix |
|---|---|
| ir2-1 + cd2-4 (🔴): `ops/alert-bot/` required by the prod compose yet absent from the numbered list; entrypoint, runtime, and signal transport all undecided | Item 63 added: Go sidecar in `ops/alert-bot/`, maps the seven §13 definitions to Telegram/Lark (§13 fixes condition → severity → first response), consumes the Phase 1 signals, profile-scoped; item 32 keeps the dispatch library scope and cites item 63; row 32 points to item 63 |
| cd2-1 (🔴): round-1 item 22 fix asserted D-014's "static in-code table"; the built catalog sources feeds from `route_states` (0006) via the entitlement resolver, providers from feed-id prefixes, instruments from the cache | Item 22 and row 22 now state the supersession: no registry tables (D-014 stands), no static table either (D-014's wording superseded by the build) |
| ir2-2 (🟡): reconcile cron had no scheduling home (neither compose file, no host cron planned) and an unpinned cadence | Item 9: `reconcile` service in both compose files, 5-minute cadence pinned inside §9's window; row 9 records the decided carrier |
| ir2-3 (🟡): consent gate unspecified — no pages, no persistence, DEBT-006 dated it Phase 2 | Item 44: click-through at first login, `accepted_tos_version`/`accepted_tos_at` on users via a new migration, copy per DEBT-018, Phase 1 supersession stated |
| ir2-4 + cd2-3 (🟡): row 30 false dependency on item 31; refund route omitted | Row 30 names all three unbuilt §10 routes; feed-health/route-reset read RouteState/status, refund 403-reserved pending OQ9 |
| ir2-5 (🟡): no execution order across the 63 items | Dependency-spine paragraph added after the plan intro; task sequencing stays with /paul-plan per phase |
| style2-1 + cd2-2 + ir2-6 (🟡): freeze date contradicted CONTRACT.md's header (2026-11-16) | Item 1 states the header date; redundancy removed |
| style2-2 + cd2-5 + ir2-7 (🟡): poll-success parenthetical is §12, not §13; propagated into DEBT-013(d) and DEBT-017(c) | Spec + both debt rows corrected (DEBT-017 origin note too) |
| style2-3 (🟡): unqualified "Phases 2-4" read as product phases | "build Phases 2-4" |
| 12 🟢 | Duplicate enumerations cited (item 5, item 34); ci.yml mechanism corrected; gate scripts attributed; comma splice fixed; rows reordered numerically + item-order rule; resolved-plan pointer dated; "J" named; Post-Phase-1 grouping folded; backup tooling named; scopes pinned to `quotes:read`; collector build/CI disambiguated; landing build recipe separated; needs_reconciliation denominator added (round-1 style-17 had not actually landed — re-audit caught it) |

ESCALATE/CONTEST: none.

## Round 3

Reviewers: implementation-readiness (0 Blocker, 3 Major, 3 Nit), codebase-details (2 Blocker, 3 Major, 4 Nit), style (0 Blocker, 4 Major, 17 Nit). Not clean — but every lens independently confirmed the reconciliation table now verifies row-by-row against the tree; the residue is mostly churn on round-2 wording.

| Finding(s) | Fix |
|---|---|
| cd3-1 + ir3-4 (🔴): line-670 exception list omitted item 63, asserting `ops/alert-bot/` exists | Item 63 added to the exceptions |
| cd3-2 + ir3-1 (🔴): item 9's cadence pin cited "CONTRACT §9's 5-15 min window" — no such provision in the frozen contract; the window lives in PLANNING.md + DEBT-011 | Citation re-pointed to `.paul/PLANNING.md` and DEBT-011 |
| cd3-3 (🟡): row 13 "built" overstated — metadata verified-vs-unknown attribute not exposed | Row 13 → partially built, Phase 1 remainder |
| cd3-4 + cd3-5 (🟡): items 24/25 missing reconciliation rows while the build diverged (machine.go owns the lifecycle; intent.go is queries; QR = `QRData` payload, no render-URL, checkout route unmounted; webhook Basic Auth only, signature verify not computed) | Rows 24/25 added with the true split; the §9 P2 "signature OK" guard recorded as partially implemented |
| ir3-2 (🟡): row 28's "(Phase 2)" audit-trigger re-scope was uncarried, contradicting item 28 + G4 | Row 28: triggers owed in Phase 1 with items 21/47/50 |
| ir3-3 (🟡): Telegram-vs-Lark undecided in item 63 | Ruling D-020: Telegram first, Lark adapter behind the same dispatch interface |
| style M1 (🟡): "(built: …)" asides contradicted the intent-not-status preamble | Preamble scoped: notes supplementary, table authoritative |
| style M2/M3/M4 (🟡): garden-path in item 63; unverifiable "trusted" gate; undefined gate-01/gate-04 IDs | "signals that core and the collector emit"; "before any §13 collector alert is enabled or acted on"; `ops/phase0/gate-01-providers.md` / `gate-04-symbols.md` locators |
| 14 🟢 | ngrok + golang-migrate named; four-not-three CI jobs; compound readiness state unified; scope wording (hardcoded value, not const); P/S spelled out; watchdog referent; feed-as-product replaced by the Terms term; "lands" removed; static-analysis availability stated; §12 reworded; dependency order; revision line records the guardrail rewording |
| settled | "from day one", candidate-point repetition, "interim" duplication — declined in round 1, not re-opened |

ESCALATE/CONTEST: none. DECISIONS: D-019 (operator directive: ponytail, caveman, context-budget standing), D-020 (Telegram-first alert dispatch).

## Round 4

Reviewers: implementation-readiness (1 Major, 3 Nit), codebase-details (1 Major, 1 Nit — retried once after a concurrency-cap spawn failure), style (0 Blocker, 4 Major, 11 Nit). Not clean; all three lenses confirmed the table and pointer web now verify row-by-row.

| Finding(s) | Fix |
|---|---|
| cd4-1 (🟡): `TEST_POSTGRES_DSN` unnamed — storage-policy test, idempotency suite, tenancy integration skip silently without it; a local green run is not a gate pass | Verification Plan names the variable and the skip-vs-gate rule (CI sets the DSN) |
| ir4-1 (🟡): E2E tier had no owning artifact for signup/quote, failover, reconnect groups | Owners per group: `e2e_sandbox.go` (checkout slice), the Phase 1 plans' sandbox E2E task (quote + reconnect), the gate-03 terminal drill (failover) |
| style-M1 (🟡): DEBT-015/016 pairing crossed in item 6 | Explicit mappings: DEBT-016 (copy deck), DEBT-015 (ticker accessibility) |
| style-M2 + ir4-2 (🟡→🟢): row 22 migrations path misresolved under the abbreviation rule | Full path `go-core/migrations/0001-0007` |
| style-M3 (🟡): 61–62 mislabeled under "Post-Phase-1" | Heading → "Post-Phase-1 and deferred builds" (items name their own phase) |
| style-M4 (🟡): annex scope claim false for payment-conversion; "checkout start" drift | Annex scope enumerated (§12/§9/§10/§11); conversion routed to PLANNING.md, "checkout created" |
| ir4-3 (🟢): §12 fix had two uncoordinated debt carriers | Spec names both; DEBT-013(d) ⇄ DEBT-017(c) cross-referenced, discharge together |
| ir4-4 (🟢): item 43 keyed deletion to OQ11, outside its recorded scope | Separate-ruling wording; true cost claim (two files, no code paths) |
| 9 🟢 | Contract-review tense; accessibility spelled out; §13 dedupe; `reserved`-state transitions; "swappable" dropped; enforcement-point term aligned; OQ9 grammar; row 9/13 wording; built-outside gains GATE0-TRACKER.csv + design-tokens.json + go.sum; inspect-gate phrasing |
| declined | The 951 responsive bound (owned by the gate script's configuration) |

ESCALATE/CONTEST: none.

## Round 5 (cap — accepted)

Reviewers: implementation-readiness (2 Major, 3 Nit), codebase-details (1 Blocker, 1 Major, 1 Nit), style (0 Blocker, 2 Major, 16 Nit). Cap reached; ruling under R-8: accept and proceed; all mechanical and contract-mandated fixes applied, no re-audit.

| Finding(s) | Fix |
|---|---|
| cd5-1 (🔴): built admin-plane staff check is the provisional `AnyAdminRole` — every signup is an Owner, so it gates nothing, while the doc asserted an OQ18 staff-only admin view | Item 20 states the built caveat; row 30 records the provisional gate + owed OQ18 staff gate; **DEBT-021(a)** carries the build work; flagged as a Phase 5 security-review input |
| cd5-2 + ir5-1 (🟡): the cited gate-03 failover drill does not exist (gate doc is a draft with placeholder rulings) | Drill moved to Manual drills with the draft caveat; procedure owed with the gate doc — **DEBT-021(c)** |
| ir5-2 (🟡): D-014 supersession asserted in the spec but absent from the decision log | **D-021** recorded (supersedes D-014's mechanism wording; the no-registry-tables ruling stands) |
| style-M1 (🟡): path-key sentence self-contradictory | "bare paths in the go-core rows resolve under `go-core/internal/` unless written in full" |
| style-M2 (🟡): "Owners per group" ambiguous; "beside it" referent unclear | "Owning artifact per group:" + named artifact |
| ir5-3 (🟢): row 34 omitted `apikeys/integration_test.go` (the cross-workspace asserts) | Actual-path cell updated |
| ir5-4 (🟢): row 25 omitted the sync-vs-ack-then-async divergence | Row 25 names the ack-model rework |
| ir5-5 (🟢): build order placed catalog before its entitlement dependency | Groups swapped; core-stages qualifier added |
| 11 style 🟢 | item 1 dedupe; "capture"; tail dropped; "(native)" dropped; "implements"; item 63 expanded + "small" dropped; footnote trim; px unit; gate-report location; "tracked as"; duplicate approval tail removed |

**Verdict:** implementation-ready. Zero-decision: satisfied (every choice in the range resolves to a frozen contract section, a built artifact, or a recorded ruling — D-014/D-020/D-021). Phasing: build order with the buildable-tree invariant, per-phase sequencing at `/paul-plan`. Target scope: 63 items + authoritative reconciliation table + complete built-outside inventory, all verified. Test plan: every tier names its artifact; DB-gated and operator-gated prerequisites (TEST_POSTGRES_DSN, DEBT-009, gate-03 draft) stated. Carried build remainders: DEBT-021 (machine-checked), landing/dashboards DEBT-012/014/015/016.

ESCALATE/CONTEST: none.

## Round assessment rule

A round is clean when no reviewer raises an unsettled Blocker or Major and no reviewer is not-run. Convergence = two consecutive clean rounds. Cap = 5 rounds.
