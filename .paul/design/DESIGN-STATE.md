# Design track state

Statuses are derived from the artifacts on disk (rules: `~/.agents/commands/seed/tasks/design.md`).
Created 2026-11-16 from the artifacts made on 2026-11-15, before the track existed.

## landing  (spec: .paul/design/specs/pricehub.md)

| Step | Owner | Artifact (done when it exists) | Status | Note |
|---|---|---|---|---|
| D1 research | frontend-reference-hunt | .paul/design/reference-board-pricehub.md | done | board covers landing + dashboard; coverage partial (no Mobbin/Pinterest) |
| D2 extract | taste | .paul/design/taste/twelvedata.com.md | done | 2026-11-16, twelvedata.com (Direction A content skeleton); structure only, palette and type not adopted |
| D3 draft | egm-draft (+ draw.mjs --options 3) | .paul/design/specs/pricehub.md | done | direction `one-motif`, seed `1031134619`; rejected `sentence-as-layout`, `type-only-statement` |
| D4 mockup (optional) | open-design-lifecycle | .paul/design/opendesign/pricehub-landing/ | done | index.html, DESIGN.md, tokens.json, desktop + mobile shots |
| D5 review | egm-review feature_spec | .paul/design/reviews/pricehub/critic_report.md | done | |
| D6 readiness | egm-review implementation | .paul/design/reviews/pricehub/implementation_readiness_report.md | done | |

## dashboard  (spec: .paul/design/specs/pricehub.md, "Dashboard visual direction" + Dashboard file plan)

| Step | Owner | Artifact (done when it exists) | Status | Note |
|---|---|---|---|---|
| D1 research | frontend-reference-hunt | .paul/design/reference-board-pricehub.md | done | shared board: ref 4 (Bluejack dashboard) + "Dashboard note (Phase 5)" |
| D2 extract | taste | .paul/design/taste/me.thebluejackgroup.com.md | done | 2026-11-16, public demo view; live page differs from board ref 4 (light, DM Sans + Newsreader, red), this file supersedes it |
| D3 draft | egm-draft | .paul/design/specs/pricehub.md | done | same direction and seed; app-screen fragments rule for all 8 views |
| D4 mockup (optional) | open-design-lifecycle | .paul/design/opendesign/dashboard/ | todo | recommended: 8 views, 7 of them data surfaces; the States section has no screens yet. Unblocked 2026-11-16: OpenDesign headless BYOK over REST works (image open-design-byok, test run e7553a8a succeeded); the MCP cannot carry a BYOK key, so drive generation through POST /api/runs |
| D5 review | egm-review feature_spec | .paul/design/reviews/pricehub/critic_report.md | done | reviewed before any dashboard screen existed; moves back to todo if D4 changes the spec's States section |
| D6 readiness | egm-review implementation | .paul/design/reviews/pricehub/implementation_readiness_report.md | done | same caveat as D5 |
