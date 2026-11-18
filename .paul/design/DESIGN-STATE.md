# Design track state

Statuses are derived from the artifacts on disk (rules: `~/.agents/commands/seed/tasks/design.md`).
Created 2026-11-16 from the artifacts made on 2026-11-15, before the track existed.

## landing  (spec: .paul/design/specs/pricehub.md)

| Step | Owner | Artifact (done when it exists) | Status | Note |
|---|---|---|---|---|
| D1 research | frontend-reference-hunt | .paul/design/reference-board-pricehub.md | done | board covers landing + dashboard; coverage partial (no Mobbin/Pinterest) |
| D2 extract | taste | .paul/design/taste/twelvedata.com.md | done | 2026-11-16, twelvedata.com (Direction A content skeleton); structure only, palette and type not adopted |
| D3 draft | egm-draft (+ draw.mjs --options 3) | .paul/design/specs/pricehub.md | done | direction `one-motif`, seed `1031134619`; rejected `sentence-as-layout`, `type-only-statement`. Chosen before the rendered-directions rule: no direction-approved.md (kept done, recorded here) |
| D4 mockup (optional) | open-design-lifecycle + huashu-design lint | .paul/design/opendesign/pricehub-landing/ + polish-log.md D4 entry | done | 2026-11-17 round 3 (design-flow): lint red 0 re-verified; open non-red: mobile 5-6 text-only, REST line mid-word wrap |
| D5 review | egm-review feature_spec | .paul/design/reviews/pricehub/critic_report.md | done | 2026-11-17 egm-review feature_spec: Stages 5-8 run; Stage 7 accepted at 5-round cap (critic_report.md); open items DEBT-019, escalations OQ19/OQ20 (DEBT-020, DEBT-017) |
| D6 readiness | egm-review implementation | .paul/design/reviews/pricehub/implementation_readiness_report.md | done | 2026-11-17/18: re-run on the revised spec — 5-round loop at cap, accepted under R-8; all Blockers/Majors fixed; DEBT-021 carries the build remainders. Shared with dashboard D6 |

## dashboard  (spec: .paul/design/specs/pricehub.md, "Dashboard visual direction" + Dashboard file plan)

| Step | Owner | Artifact (done when it exists) | Status | Note |
|---|---|---|---|---|
| D1 research | frontend-reference-hunt | .paul/design/reference-board-pricehub.md | done | shared board: ref 4 (Bluejack dashboard) + "Dashboard note (Phase 5)" |
| D2 extract | taste | .paul/design/taste/me.thebluejackgroup.com.md | done | 2026-11-16, public demo view; live page differs from board ref 4 (light, DM Sans + Newsreader, red), this file supersedes it |
| D3 draft | egm-draft | .paul/design/specs/pricehub.md | done | same direction and seed; app-screen fragments rule for all 8 views. Gap (2026-11-17): predates the Dashboard Rule, so no screen has its question, problem rules as numbers, actions or a fixture with expected answers yet; add them before D5 re-runs, or Phase 5's known-totals ACs have nothing to test |
| D4 mockup (optional) | open-design-lifecycle + huashu-design lint | .paul/design/opendesign/dashboard/ + polish-log.md D4 entry | done | 2026-11-17: lint red 0, no phone overflow at 320/390 after polish rounds 1-3 (shell grid fix on 7 screens); see polish-log.md |
| D5 review | egm-review feature_spec | .paul/design/reviews/pricehub/critic_report.md | done | 2026-11-17 egm-review feature_spec: Stages 5-8 run; Stage 7 accepted at 5-round cap (critic_report.md); open items DEBT-019, escalations OQ19/OQ20 (DEBT-020, DEBT-017) |
| D6 readiness | egm-review implementation | .paul/design/reviews/pricehub/implementation_readiness_report.md | done | 2026-11-17/18: the same re-run closes it — operator invoked the user-only step; 5-round loop at cap, accepted under R-8 |
