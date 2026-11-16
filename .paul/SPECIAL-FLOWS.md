# Special Flows — pricehub

Skill mappings enforced by the PAUL loop. `Priority: required` rows are checked at their **Checked** point; a due-but-unloaded row is loaded by the agent (or, for user-only skills, the agent prints the `/name` and waits).

## Session Rules (part of the preset)

- **R-4 — Deferred work lives in `.paul/DEBT.toml`**, one `[[debt]]` row per item, each with a check that can fail. Not a STATE bullet, not SUMMARY prose, not `.paul/ISSUES.md` unless there is no testable landing condition at all.
- **R-5 — Evaluate the store at the gates the loop already passes:** session entry (`debt.py --run-checks`; an `overdue` blocking row is the next action), plan drafting (an uncovered row is a plan defect), phase exit (`--gate phase-NN-exit` is the only gate that can refuse a close), loop close (discharge becomes a TOML diff). No daemon.

*Rationale: a store nobody is told to read is a file, not a scheduler.*

- **R-6 — Standing user directives that change loop behavior are encoded at close-out.** An always/never directive ("auto approve, do not ask", "solve human checkpoints with browser evidence") becomes an `R-N` row here; a one-off judgment call becomes a `D-NN` row in `DECISIONS.md`. Rationale: a directive left in session memory re-arms the checkpoint the user already resolved.
- **R-7 — Every verification or skill run recorded as "deferred to \<event\>" becomes a command-checked `[[debt]]` row at write time.** Rationale: an obligation living in a SUMMARY table decays exactly when it matures; the row is what the gates machine-check.
- **R-8 — Standing directive (2026-11-15): "auto next, auto approve, do not ask."** Proceed through the loop without pausing for AskUserQuestion; agent-ownable decisions resolve by recorded ruling (D-NN) plus machine or browser evidence. Two hard limits the directive does not override: (1) human-only inputs (bank details, demand evidence, operator rulings on real money) stay debt rows, never fabricated; (2) framework gates that machine-check evidence (Gate 0 demand artifact, phase dependencies, `ops/phase0/check.py`) discharge only through their checks — approval cannot substitute for evidence. Rationale: the user delegated pace, not the kill-switches.
- **R-9 — A skill gated off in `config.md` (`pstack_reflect`, `security_audit.enabled`, …) is skipped everywhere it appears: plan `<skills>` tables, plan task actions, and phase flow all defer to the config key plus its change-log row.** No gap logged, no debt row; the SUMMARY records `skill: skipped (<key>)` at the point the flow would have run it. The rule governs the OFF position only — a key flipped back on runs (e.g. `cstack_reflect: true` since 2026-11-16 runs cstack-reflect → rsi at each plan's UNIFY). Rationale: cstack-reflect, reflect, and paul-security each re-encoded this precedence per-row (2026-11-16); one rule stops a plan written before a toggle from re-arming it — as 04-02 Task 3 (paul-security) was dropped when `security_audit.enabled: false` was confirmed.

## Project Skill Map

| Skill | Work-type trigger | Priority | Checked | Notes |
|---|---|---|---|---|
| architect | plan sketch: types, signatures, module boundaries for any plan with code crossing a function boundary | required | plan | pstack preset (stage plan) |
| interrogate | contested design in the plan, pre-ship review | optional | plan | pstack preset (stage plan) |
| swarm | research and coverage matrices while planning | optional | plan | pstack preset (stage plan) |
| technical-writing | docs, RFCs, PR descriptions (incl. CONTRACT.md) | optional | per-task | pstack preset |
| show-me-your-work | multi-session or autonomous runs | optional | apply-start | pstack preset |
| paul-security | task touches auth, input parsing, a new endpoint, a path, or a dependency; or a phase ships | optional when `security_audit.enabled: true` | per-task | pstack preset; OFF while `security_audit.enabled: false` |
| cstack-reflect | each plan's UNIFY (then `rsi`) | required unless `cstack_reflect: false` (default on) | unify | pstack preset; ON (`cstack_reflect: true`); model-invocable, runs without a prompt |
| reflect | UNIFY close-out, once per phase (then `rsi` handoff) | required when `pstack_reflect: true` | unify | pstack preset; OFF while `pstack_reflect: false` |

*Presets applied 2026-11-15: `pstack` + `uxui` (project renders UI; kit vendored at `~/.agents/ux-ui-agent-skills/`) + `design-research` (awwwards MCP connected; `capturesEnabled: true`, so live-capture rows stay required; `awwwards-setup` row dropped — `~/.awwwards-mcp/preferences.json` already exists; `open-design-lifecycle` row added 2026-11-15 as the design step between research and the uxui rows). `apply-aesthetic` intentionally omitted (design direction owned by the EGM spec + design-taste-frontend draw). `repaint`/`proof` not registered (poteto-mode routes page work to design-taste-frontend; two builders on one surface rewrite each other).*

*2026-11-16: `cstack-reflect` and `reflect` rows gated on `preferences.cstack_reflect` / `preferences.pstack_reflect` in config.md (both `false`, the default). Rows kept so turning a switch on restores them without a preset re-run. Via /paul-config.*

*2026-11-16: `paul-security` row gated on `security_audit.enabled` in config.md (now `false`, the default). Row kept so turning it on restores it. Via /paul-config.*

*2026-11-16: pstack preset disabled (`special_flows.pstack: disabled` in config.md). Rows removed: poteto-mode, architect, interrogate, swarm, technical-writing, show-me-your-work, paul-security, cstack-reflect, reflect. Session Rules kept. Re-enable with /paul-config to restore them. Via /paul-config.*

*2026-11-16: mode lite. uxui and design-research presets disabled; rows removed: frontend-reference-hunt, awwwards-design-md, awwwards-motion-study, awwwards-motion-study, open-design-lifecycle, awwwards-inspiration, awwwards-doctor, design-doctrine, design-tokens, design-component, design-code, a11y-audit, design-gate, design-taste-frontend. Session Rules kept. Turn either back on with /paul-config (Presets, or Mode -> full) before a UI phase.*

*2026-11-16: pstack preset re-enabled with `pstack_stage: plan`: architect runs at PLAN (required), interrogate and swarm optional at PLAN; no poteto-mode row and no per-task architect row, so APPLY runs in-session. Reflect and security rows written in gated form (all three switches off). `design-taste-frontend` not written: page work belongs to the Design presets, which are off. Via /paul-config.*

## Phase Overrides

Per-phase additions/overrides recorded here by `/paul-config` (configure special flows). None yet.
