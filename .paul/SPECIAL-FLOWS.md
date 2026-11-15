# Special Flows — pricehub

Skill mappings enforced by the PAUL loop. `Priority: required` rows are checked at their **Checked** point; a due-but-unloaded row is loaded by the agent (or, for user-only skills, the agent prints the `/name` and waits).

## Session Rules (part of the preset)

- **R-4 — Deferred work lives in `.paul/DEBT.toml`**, one `[[debt]]` row per item, each with a check that can fail. Not a STATE bullet, not SUMMARY prose, not `.paul/ISSUES.md` unless there is no testable landing condition at all.
- **R-5 — Evaluate the store at the gates the loop already passes:** session entry (`debt.py --run-checks`; an `overdue` blocking row is the next action), plan drafting (an uncovered row is a plan defect), phase exit (`--gate phase-NN-exit` is the only gate that can refuse a close), loop close (discharge becomes a TOML diff). No daemon.

*Rationale: a store nobody is told to read is a file, not a scheduler.*

- **R-6 — Standing user directives that change loop behavior are encoded at close-out.** An always/never directive ("auto approve, do not ask", "solve human checkpoints with browser evidence") becomes an `R-N` row here; a one-off judgment call becomes a `D-NN` row in `DECISIONS.md`. Rationale: a directive left in session memory re-arms the checkpoint the user already resolved.
- **R-7 — Every verification or skill run recorded as "deferred to \<event\>" becomes a command-checked `[[debt]]` row at write time.** Rationale: an obligation living in a SUMMARY table decays exactly when it matures; the row is what the gates machine-check.
- **R-8 — Standing directive (2026-11-15): "auto next, auto approve, do not ask."** Proceed through the loop without pausing for AskUserQuestion; agent-ownable decisions resolve by recorded ruling (D-NN) plus machine or browser evidence. Two hard limits the directive does not override: (1) human-only inputs (bank details, demand evidence, operator rulings on real money) stay debt rows, never fabricated; (2) framework gates that machine-check evidence (Gate 0 demand artifact, phase dependencies, `ops/phase0/check.py`) discharge only through their checks — approval cannot substitute for evidence. Rationale: the user delegated pace, not the kill-switches.

## Project Skill Map

| Skill | Work-type trigger | Priority | Checked | Notes |
|---|---|---|---|---|
| poteto-mode | any execute-type plan task | required | apply-start | pstack preset |
| architect | code crossing a function boundary | required | per-task | pstack preset |
| interrogate | contested design, pre-ship review | optional | per-task | pstack preset |
| swarm | research and coverage matrices | optional | per-task | pstack preset |
| technical-writing | docs, RFCs, PR descriptions (incl. CONTRACT.md) | optional | per-task | pstack preset |
| show-me-your-work | multi-session or autonomous runs | optional | apply-start | pstack preset |
| paul-security | task touches auth, input parsing, a new endpoint, a path, or a dependency; or a phase ships | optional | per-task | pstack preset — payments + multi-tenant surface makes this high-value here |
| cstack-reflect | after APPLY of each plan | required | post-apply | pstack preset |
| reflect | UNIFY close-out, once per phase | required | unify | pstack preset |
| frontend-reference-hunt | UI phase research or a reference-board refresh | required | per-task | design-research preset |
| awwwards-design-md | extracting the design system of a chosen reference URL, before design-tokens | required | per-task | design-research preset |
| awwwards-motion-study | specifying any motion, before motion code is written | required | per-task | design-research preset |
| awwwards-motion-study | UNIFY motion check on a phase with a motion spec (n/a otherwise) | required | unify | design-research preset |
| open-design-lifecycle | turning the reference board + spec into screens and tokens for a UI phase, after research and before design-tokens (writes `.paul/design/opendesign/<slug>/`) | required | per-task | design-research preset; OpenDesign MCP connected (verified 2026-11-15); inputs `.paul/design/reference-board-pricehub.md` + `.paul/design/specs/pricehub.md` |
| awwwards-inspiration | broad visual inspiration, marketing or landing surfaces only | optional | per-task | design-research preset |
| awwwards-doctor | an awwwards tool errors, is blocked, or returns empty | optional | per-task | design-research preset |
| design-doctrine | first design/UI session of any phase | required | per-task | uxui kit preset |
| design-tokens | creating or changing a color palette, type scale, spacing, or theme (in `<project>/design-tokens.json`) | required | per-task | uxui kit preset |
| design-component | speccing a new component (before code) | required | per-task | uxui kit preset |
| design-code | implementing component code (not page composition) | required | per-task | uxui kit preset |
| a11y-audit | every UI phase, before exit | required | per-task | uxui kit preset |
| design-gate | UNIFY evidence on every UI phase | required | unify | uxui kit preset — needs Node 22 + Chrome (`npx playwright install chrome`); demote to optional if the environment cannot run it |
| design-taste-frontend | art direction, build and render gate of a page or app screen | required | per-task | uxui kit preset — replaces the plain pstack design row; direction already dealt (one-motif, seed 1031134619) |

*Presets applied 2026-11-15: `pstack` + `uxui` (project renders UI; kit vendored at `~/.agents/ux-ui-agent-skills/`) + `design-research` (awwwards MCP connected; `capturesEnabled: true`, so live-capture rows stay required; `awwwards-setup` row dropped — `~/.awwwards-mcp/preferences.json` already exists; `open-design-lifecycle` row added 2026-11-15 as the design step between research and the uxui rows). `apply-aesthetic` intentionally omitted (design direction owned by the EGM spec + design-taste-frontend draw). `repaint`/`proof` not registered (poteto-mode routes page work to design-taste-frontend; two builders on one surface rewrite each other).*

## Phase Overrides

Per-phase additions/overrides recorded here by `/paul-config` (configure special flows). None yet.
