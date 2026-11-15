# Learnings

<!--
Rules (paul-unify enforces these; keep them in this header):
- One row per lesson. Before adding a row, look for one with the same cause:
  a hit on it bumps `hits`, it is not a new row.
- `hits` counts independent occasions. A restatement of the same evidence by a
  later reflect pass is not a new occasion and does not bump it.
- status: candidate | validated | rejected
  candidate -> validated only at hits >= 3, or on a passing check, an explicit
  user confirmation, or a reviewer confirmation (rsi: a passing experiment).
  Never on reflection alone.
- applies-to: the loop stage where the rule acts: plan | apply | verify | unify | research.
  paul-plan turns every candidate into a Verification check at that stage
  (research rows only on research plans) and every validated row into a plan Fact.
- Ceiling: at most 30 active rows; archive the oldest below "## Archive".
- Expiry: prune a validated row not hit in 5 plans (move it to the archive).
- Experiments: a candidate that needs a before-and-after test gets an rsi run;
  its record lives at `.paul/experiments/<id>.md`.
-->

| id | status | rule | applies-to | hits | last-hit | evidence |
|----|--------|------|------------|------|----------|----------|
| L-001 | candidate | When re-parenting markup out of the element that set its font-size, re-derive every em-based child's context first: children sized in em silently collapse to the new inherited size. Check computed font sizes of em-based children immediately after re-parenting. | apply | 1 | 2026-11-15 | 00-01: moving .cta-line out of .cta-sentence made .email 0.72em compute from 16px (input 92px wide) and .cta .btn 0.6em (9.6px text); measured 92px→230px / 9.6px→16px after scoped overrides (gate0/index.html). Inspector listed the 10px size but did not fail it. |
| L-002 | candidate | For design-gate clashes between dealt-direction decisions and house-rule lints: apply the lint's per-line ignore marker carrying the real reason + record one decision row naming every carry, instead of redesigning or silently suppressing. Compare friction vs redesign on one more design build before defaulting. | apply | 1 | 2026-11-15 | 00-01: lint 0 FAIL via 17 line-precise taste-skill-ignore markers (mono data face), inspect carries traced to DESIGN.md and recorded in D-006; direction untouched. Needs one more cycle (experiment deferred, DEBT-002). |
| L-003 | candidate | A grid container without an explicit template sizes its implicit auto track to content max-content and can overflow its container on narrow screens. Give every content grid an explicit `minmax(0, 1fr)` column at authoring time, and after re-parenting or measure changes re-run a real overflow probe at 280/320px. | apply | 1 | 2026-11-15 | 00-01 unify: three auto-track grids on one page (hero-body, pricing .inner, builder) each sized past their container; the 28ch h1 measure fix surfaced the first one. Fixed with explicit minmax(0,1fr) + chips 1-col and .btn wrap under 360px; verify_responsive then OK 280-951px. |

## Archive

| id | status | rule | applies-to | hits | last-hit | evidence |
|----|--------|------|------------|------|----------|----------|
