# Special Flows — pricehub

**Current state (2026-11-18, mirrors config.md):** mode standard · pstack off · uxui ENABLED (10 kit rows below, applied by paul-plan 2026-11-18 for the Phase 5 dashboard) · design-research off (no motion spec) · skill map: uxui rows + paul-security (gated, ACTIVE) + 3 working-mode rows (required) · debt store ON (`.paul/DEBT.toml`, R-4/R-5/R-7 in DEBT form) · learnings TRUE · reflect cstack (cstack-reflect → rsi at the phase's last UNIFY) · parallel_agents TRUE · security_audit TRUE (profile standard). Design track: `.paul/design/DESIGN-STATE.md`; a step marked `running` is claimed by another session and is never started here (seed design.md "Claim before running"). The switch owner is `.paul/config.md`; this file mirrors it and must not disagree.

Skill mappings enforced by the PAUL loop. `Priority: required` rows are checked at their **Checked** point; a due-but-unloaded row is loaded by the agent (or, for user-only skills, the agent prints the `/name` and waits).

## Session Rules

- **R-4 — Deferred work has a landing condition, recorded where the debt store config puts it.** With `preferences.debt_store: true`: one `[[debt]]` row in `.paul/DEBT.toml` per item, each with a check that can fail. With `debt_store: false` (current): the deferral lands in `.paul/ISSUES.md` with its landing condition in words, plus a line in `STATE.md § Deferred Issues`. Never a STATE bullet, never SUMMARY prose alone.
- **R-5 — Evaluate obligations at the gates the loop already passes.** With the debt store on: session entry (`debt.py --run-checks`; an `overdue` blocking row is the next action), plan drafting, phase exit, loop close. With the store off (current): the gates skip debt reads (`debt.py` reports the store off) — the obligations live in `STATE.md § Deferred Issues` and `.paul/ISSUES.md`, reviewed at the same points by reading them directly. No daemon.

*Rationale: a store nobody is told to read is a file, not a scheduler.*

- **R-6 — Standing user directives that change loop behavior are encoded at close-out.** An always/never directive ("auto approve, do not ask", "solve human checkpoints with browser evidence") becomes an `R-N` row here; a one-off judgment call becomes a `D-NN` row in `DECISIONS.md`. Rationale: a directive left in session memory re-arms the checkpoint the user already resolved.
- **R-7 — Every verification or skill run recorded as "deferred to \<event\>" becomes a machine-checked obligation at write time.** With the debt store on: a command-checked `[[debt]]` row. With the store off (current): an `.paul/ISSUES.md` entry with its landing condition, plus the `STATE.md § Deferred Issues` line. Rationale: an obligation living in a SUMMARY table decays exactly when it matures.
- **R-8 — Standing directive (2026-11-15): "auto next, auto approve, do not ask."** Proceed through the loop without pausing for AskUserQuestion; agent-ownable decisions resolve by recorded ruling (D-NN) plus machine or browser evidence. Two hard limits the directive does not override: (1) human-only inputs (bank details, demand evidence, operator rulings on real money) stay debt rows, never fabricated; (2) framework gates that machine-check evidence (Gate 0 demand artifact, phase dependencies, `ops/phase0/check.py`) discharge only through their checks — approval cannot substitute for evidence. Rationale: the user delegated pace, not the kill-switches.
- **R-9 — A skill gated off in `config.md` (`pstack_reflect`, `security_audit.enabled`, `cstack_reflect`, …) is skipped everywhere it appears: plan `<skills>` tables, plan task actions, and phase flow all defer to the config key plus its change-log row.** No gap logged, no debt row; the SUMMARY records `skill: skipped (<key>)` at the point the flow would have run it. The rule governs the OFF position only — a key flipped back on runs again (the gated rows below restore without a preset re-run). Rationale: cstack-reflect, reflect, and paul-security each re-encoded this precedence per-row (2026-11-16); one rule stops a plan written before a toggle from re-arming it — as 04-02 Task 3 (paul-security) was dropped when `security_audit.enabled: false` was confirmed.
- **R-10 — Working-mode skills (2026-11-17): ponytail, caveman, and context-budget are enabled standing (D-019).** Ponytail governs how changes are built (shortest working diff, reuse-first, no speculative scaffolding — never at the cost of validation, security, or accessibility). Caveman governs chat voice (answer first, payload verbatim; full sentences for questions, gates, and anything persisted outside chat). Context-budget governs request economy (recon+execution batches, bounded reads, delegation only above threshold). Rationale: operator directive encoded per R-6 instead of living in session memory.

## Project Skill Map

| Skill | Work-type trigger | Priority | Checked | Notes |
|---|---|---|---|---|

uxui kit preset applied 2026-11-18 by paul-plan (Phase 5 dashboard UI phase; dashboard D3 done, D4–D6 closed). One gated integration row (active) plus three working-mode user rows (required, R-10):

| Skill | Work-type trigger | Priority | Checked | Notes |
|---|---|---|---|---|
| design-doctrine | first design/UI session of any phase | required | per-task | uxui kit preset |
| design-tokens | creating or changing a color palette, type scale, spacing, or theme (in `<project>/design-tokens.json`) | required | per-task | uxui kit preset |
| design-component | speccing a new component (before code) | required | per-task | uxui kit preset |
| design-code | implementing component code (not page composition) | required | per-task | uxui kit preset |
| a11y-audit | every UI phase, before exit | required | per-task | uxui kit preset |
| design-gate | UNIFY evidence on every UI phase | required | unify | uxui kit preset |
| design-taste-frontend | art direction, build and render gate of a page or app screen | required | per-task | uxui kit preset |
| dashboard-design | building or changing a dashboard, console, admin or other data-heavy screen: components from its patterns on project tokens; known totals, words audit and salience in QUALIFY; its critique at D4 | required | per-task | uxui kit preset |
| modern-web-guidance | any task writing HTML, CSS or browser JS (not backend, infra or tooling): `retrieve` the plan's `<guides>` ids before coding, cross-check in QUALIFY; `legacy-scan` at VERIFY | required | per-task | uxui kit preset |
| huashu-design | render-and-look on every page or app screen built or changed: `polish.py shot` (three worst problems, fix, reshoot) logged in `.paul/design/polish-log.md`, then `design_lint.py check` (red fixed); at UNIFY of a UI phase `design_lint.py ledger add` | required | per-task | uxui kit preset |
| paul-security | auth, payments, endpoints, parsing, trust boundaries | optional when `security_audit.enabled: true` (ACTIVE) | per-task | guidance-mode review; confirmed critical/high → blocking debt rows. 04-03 (SSE) and 04-04 (collector) already carried reviews per D-008; re-armed for Phase 5+ plans |
| context-budget | every session and loop step (token economy: batched recon+execution, bounded reads, delegate only above threshold) | required | plan | working-mode default (R-10, D-019); loaded at PLAN, stays standing through APPLY and UNIFY |
| ponytail | every code change (shortest working diff, reuse-first, no speculative scaffolding; never at the cost of validation, security or a11y) | required | apply-start | working-mode default (R-10, D-019) |
| caveman | all chat output (answer first, payload verbatim; full sentences for questions, gates and anything persisted outside chat) | required | plan | working-mode default (R-10, D-019); does not apply to files written to `.paul/` or the repo |

design-research preset not applied: the spec's dashboard has no animated element (no motion spec).

*Presets applied 2026-11-15: `pstack` + `uxui` (project renders UI; kit vendored at `~/.agents/ux-ui-agent-skills/`) + `design-research` (awwwards MCP connected; `capturesEnabled: true`, so live-capture rows stay required; `awwwards-setup` row dropped — `~/.awwwards-mcp/preferences.json` already exists; `open-design-lifecycle` row added 2026-11-15 as the design step between research and the uxui rows). `apply-aesthetic` intentionally omitted (design direction owned by the EGM spec + design-taste-frontend draw). `repaint`/`proof` not registered (poteto-mode routes page work to design-taste-frontend; two builders on one surface rewrite each other).*

*2026-11-16: lite mode now turns `cstack_reflect` off (cstack-reflect and rsi skipped at every UNIFY; full mode turns it on). The row stays, gated, so turning the switch on restores it.*
*2026-11-16: `cstack-reflect` and `reflect` rows gated on `preferences.cstack_reflect` / `preferences.pstack_reflect` in config.md (both `false`, the default). Rows kept so turning a switch on restores them without a preset re-run. Via /paul-config.*

*2026-11-16: `paul-security` row gated on `security_audit.enabled` in config.md (now `false`, the default). Row kept so turning it on restores it. Via /paul-config.*

*2026-11-16: pstack preset disabled (`special_flows.pstack: disabled` in config.md). Rows removed: poteto-mode, architect, interrogate, swarm, technical-writing, show-me-your-work, paul-security, cstack-reflect, reflect. Session Rules kept. Re-enable with /paul-config to restore them. Via /paul-config.*

*2026-11-16: mode lite. uxui and design-research presets disabled; rows removed: frontend-reference-hunt, awwwards-design-md, awwwards-motion-study, awwwards-motion-study, open-design-lifecycle, awwwards-inspiration, awwwards-doctor, design-doctrine, design-tokens, design-component, design-code, a11y-audit, design-gate, design-taste-frontend. Session Rules kept. Turn either back on with /paul-config (Presets, or Mode -> full) before a UI phase.*

*2026-11-16: pstack preset re-enabled with `pstack_stage: plan`: architect runs at PLAN (required), interrogate and swarm optional at PLAN; no poteto-mode row and no per-task architect row, so APPLY runs in-session. Reflect and security rows written in gated form (all three switches off). `design-taste-frontend` not written: page work belongs to the Design presets, which are off. Via /paul-config.*

*2026-11-16: mode lite, no customizations (via /paul-config "lite mode on"). pstack preset disabled; rows removed: architect, interrogate, swarm, technical-writing, show-me-your-work, paul-security, cstack-reflect, reflect. Session Rules kept.*
*2026-11-16: debt store on again (`preferences.debt_store: true`, the new lite default), so R-4, R-5 and R-7 apply.*
*2026-11-16 (supersedes the note above): debt store back OFF (`preferences.debt_store: false`, the new-template lite default — lite turns the store off). R-4/R-5/R-7 operate in the ISSUES.md + STATE Deferred form; DEBT.toml stays on disk with its 9 rows (3 waiting: DEBT-001/002/009) but no gate reads it. Turning `debt_store: true` on restores the DEBT.toml mechanism and re-enters the waiting rows. Via /paul-config (config.md `debt_store: false` is the operative switch).*

*2026-11-16: mode standard (lite + Security Audit + cstack-reflect -> rsi). No rows added: both run from config.md (`security_audit.enabled`, `preferences.cstack_reflect`) with pstack off.*

*2026-11-17: mode lite (via /paul-config "lite"). `reflect: none` (cstack-reflect → rsi no longer runs at phase close; SUMMARYs record the skip), `learnings: false` (LEARNINGS.md read/write stops; file stays on disk), `security_audit: false` (plans no longer name /paul:security, phase exits no longer run --full; existing security debt rows keep their gates). No rows added or removed: paul-security stays gated, now inactive per R-9; no reflect rows exist since the pstack disable; Session Rules kept. No drafted plans affected: Phase 4 is complete and no Phase 5 plans exist yet.*

*2026-11-17: mode standard again (via /paul-config, operator saw 14 waiting debt rows). `reflect: cstack` restored (cstack-reflect → rsi at the phase's last UNIFY), `learnings: true` restored (LEARNINGS.md read/write resumes from the 5 rows on disk), `security_audit: true` restored with profile `standard`. No rows added or removed: reflect runs from config.md with pstack off (2026-11-16 precedent); the paul-security row above re-armed in place. The debt store did not change — it was already on in lite; the 14 waiting rows are untouched by this switch.*

*2026-11-17: working-mode user rows added (context-budget and caveman checked at plan, ponytail at apply-start; all required). R-10 / D-019 already stated the directive but no row made the loop load the skills. User rows: preset toggles never touch them. Via /paul-config "enable skill context-budget, ponytail, caveman default for optimize tokens".*

*2026-11-18: uxui kit preset applied by paul-plan ("applied by paul-plan: UI phase") — the 10 rows above written, `special_flows.uxui: enabled` in config.md. Trigger: Phase 5 builds the dashboard UI and the dashboard surface's design track shows D3 done (D4–D6 closed 2026-11-17/18). design-research NOT applied: the spec's dashboard has no animated element (no motion spec). Kit vendored at `~/.agents/ux-ui-agent-skills/`; gates need Node 22 + Chrome.*

## Phase Overrides

Per-phase additions/overrides recorded here by `/paul-config` (configure special flows). None yet.
