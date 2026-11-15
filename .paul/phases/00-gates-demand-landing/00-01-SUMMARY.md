---
phase: 00-gates-demand-landing
plan: 01
status: unified
autonomous: false
date: 2026-11-15
---

# Plan 00-01 Summary: Gate 0 landing page + presale tracker

## What was built

`gate0/` — the Gate 0 demand instrument, reprinted from the QA-passed design export (`.paul/design/opendesign/pricehub-landing/`, one-motif seed 1031134619):

- **`gate0/index.html`** — single self-contained file (Google Fonts CDN the only external dep). Fixes both export QA violations (feature-band `01/02/03` index numbers removed; band spacing tightened to the DESIGN.md close rule). Wires the per-feed instrument: feed chips carry `data-code` and sync the builder; provenance-sensitivity radiogroup (bắt buộc / nên có / không quan trọng); commitment-type radiogroup (chờ ra mắt default / thanh toán trước 750.000₫); contact field accepting email or Zalo/phone; submission template generator with copy-to-clipboard + prefilled mailto; presale payment block (QR slot with OPERATOR comment, exact 750.000₫, bank detail placeholders, deterministic memo `PH<FEED><YYMMDD>`, delivery/refund promise line).
- **`gate0/GATE0-TRACKER.csv`** — 12 columns matching every page-emitted field + commented example row; status vocabulary new / paid / commitment / closed-lost.
- `gate0/README.md` — Gate 0 counting rules, memo reconciliation procedure (exact amount + memo parse + sender match + collision rule), before-you-deploy checklist, deploy note.

## Task status

| Task | Result |
|------|--------|
| 1: Scaffold + fix 2 export QA violations | done |
| 2: Wire submission builder + payment block | done |
| 3: Tracker + README | done |
| checkpoint:human-action | resolved by ruling D-007; real assets remain DEBT-001 |
| checkpoint:human-verify | resolved by ruling D-007 with browser evidence |

## Verification (all re-runnable evidence)

- **Flows (obscura + playwright, file://):** presale path shows payment block + memo `PHEXN261115`; waitlist hides it and omits memo/amount lines; feed change propagates; empty/malformed contact produce explicit vi error sentences with `aria-invalid`; copy emits the complete template; mailto prefilled. **Zero console errors at 280/320/390/768/1440.**
- **Keyboard:** radiogroup arrows move check + focus and sync output; tab order follows reading order; Enter submits; focus outline measured 2px `rgb(244, 217, 108)`; reduced-motion: ticker animation `none`, full presale flow works with a phone contact.
- **Design gates:** `lint.mjs` 0 FAIL (1 sanctioned WARN); kit `axe_audit` **0 violations** (WCAG 2.2 A/AA); kit `verify_states` **73/73 elements pass WCAG AA in default/hover/focus**; kit `verify_responsive` **OK, no horizontal overflow 280→951px** (after the auto-track sweep below). `inspect.mjs` final 9 FAIL / 6 WARN all recorded as direction carries (D-006).
- **Overflow sweep (unify):** the kit gate exposed real user-facing overflow at ≤320px. Root causes: three auto-track grids (hero-body, pricing .inner, builder) sized past their containers, the nowrap hero button, and the chips' nowrap availability line. Fixed: explicit `minmax(0, 1fr)` on all three grids, chips single-column and `.btn` wrap allowed under 360px. Re-verified: gate exit 0, h1 still 2 lines at 768/1440.

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 static deployability + fidelity + 2 violations fixed | met |
| AC-2 per-feed instrument wired | met |
| AC-3 real-VND presale mechanics | met (real assets = DEBT-001, before any deploy) |
| AC-4 tracker matches instrument | met |
| AC-5 honest surface copy | met |
| AC-6 a11y + motion fidelity | met with one recorded interpretation (D-007: pause control hidden under reduced motion per export design; content fully accessible) |

## Skill audit

| Skill (required per plan) | Result |
|---|---|
| poteto-mode (apply-start, playbook page-design) | loaded, followed |
| design-doctrine | loaded; project gates run (see Verification) |
| design-component | loaded; spec recorded before code |
| design-code | loaded; project-mode gates run |
| design-taste-frontend | loaded; lint+inspect gates run; 2 critique rounds |
| architect | loaded; sketch done in-session (design space exhausted at plan time; no arena fan-out) |
| a11y-audit | keyboard/reduced-motion/focus passes + kit axe/states gates; full audit still due at phase exit |
| design-tokens | not-run, correctly (trigger: palette change; none occurred) |
| awwwards-motion-study | not-run, correctly (trigger: new motion; none specified) |
| cstack-reflect (post-apply) | run at APPLY; findings filed (L-001/002/003) |
| reflect (unify, once per phase) | deferred to phase close: phase 0 still has plan 00-02 + operator gates open |
| design-gate (unify) | deferred with reflect to phase close (needs Node 22 + Chrome: present; run at phase exit) |

## Decisions

D-005 (instrument mechanics), D-006 (direction-owned carries), D-007 (checkpoint resolution by browser evidence) — full entries in `.paul/DECISIONS.md`.

## Deviations (auto-fixed, verified)

- Feature h3 copy trimmed (2 sentences) for the direction's own two-line rule; features not in the plan's protected list.
- Zalo deep-link prefill is not possible on a static page: the copy button is the Zalo path; mailto carries the prefill.
- The export's fake-async email submit replaced by the real template generator; no faked network behavior ships.
- FAQ tab labels `01 · feed` → `feed` etc. (AC-5's page-wide index-number ban).
- AC-6's pause-control clause interpreted per the export's reduced-motion design (recorded in D-007).

## Deferred Items

Generated view of `.paul/DEBT.toml` (do not hand-edit):

| ID | Title | Status |
|----|-------|--------|
| DEBT-001 | Operator presale assets: bank QR + account fields + receive channel + refund-window copy, before any deploy | waiting (event-gated, command-checked) |
| DEBT-002 | rsi experiment: L-002 pattern on the next design build, record at .paul/experiments/L-002.md | waiting (phase:01) |
| DEBT-003 | Commit the gate0/ instrument (index.html, GATE0-TRACKER.csv, README.md) | waiting (event: first commit) |
| DEBT-004 | Commit .paul/ loop state + design evidence + .taste-skill/inspect/ QA evidence | waiting (event: first commit) |

## Reflect and RSI

- reflect: three findings filed in `.paul/LEARNINGS.md` as candidate rows (hits=1; promotion needs a third occasion or a passing experiment per the store rule). L-001 em-context re-parenting (measured 92px→230px); L-002 ignore-marker + decision-row pattern; L-003 auto-track grids overflow narrow screens (three instances on one page; fixed with explicit minmax(0,1fr)). Phase-scope reflect panel deferred to phase close (00-02 pending); per-plan cstack-reflect ran at APPLY.
- rsi: L-002 experiment deferred → DEBT-002 (trigger phase:01, file-exists check). L-001/L-003 need no experiment: spec-defined CSS mechanisms; verify on their next natural occasion.

## Close-out counts

rules: +0 · decisions: +3 · learnings: +3 added, 0 bumped, 0 promoted · debt: +4 added, 0 discharged

## Open risk

**UNIFIED ≠ LANDED:** every file this plan produced is uncommitted (`git status`: gate0/, .paul/, .taste-skill/inspect/ all untracked; repo has only the 2 pre-existing commits). The user has not asked for a commit; DEBT-003/004 carry the obligation with tracked-file checks.

## Next-phase readiness

Plan 00-02 (verification checklist runner + artifact templates) can start: no code dependency on this plan. Gate 0 closes on tracker evidence (≥ 5 presales or ≥ 10 named commitments), which is operator work. Before any deploy: DEBT-001 assets.
