# Project Config

**Project:** pricehub
**Created:** 2026-11-15

## Mode

```yaml
mode: standard   # lite (default) | standard | full; see paul-config "Mode". No customizations
```

## Project Settings

```yaml
project:
  name: pricehub
  version: 0.0.0
```

## Tools

```yaml
tools:
  container: kiri       # default; docker is the fallback when kiri is unreachable
  browser: obscura      # default; playwright is the fallback for console/headers/response bodies
```

## Integrations

### Security Audit

```yaml
security_audit:
  enabled: true               # re-enabled 2026-11-16; trust-surface plans name /paul:security, phase exits run it
  default_profile: standard   # quick | standard | deep (kept from the prior enable)
```

*Re-enabled (2026-11-16): trust-surface plans (auth, payments, endpoints, parsing) name a guidance-mode review; confirmed critical/high findings land as `blocking = "phase-NN-exit"` debt rows — with `debt_store: true` restored by the parallel session, they land in DEBT.toml as before. Validator caveat: full-audit `findings.json` cannot be validated on Windows (`O_NOFOLLOW` undefined) — guidance-mode review runs anywhere; expect blocking rows only on a POSIX host or when a finding is evidenced statically.*

### SonarQube

```yaml
sonarqube:
  enabled: false
```

### Enterprise Plan Audit

```yaml
enterprise_plan_audit:
  enabled: false
```

## Special Flows

```yaml
special_flows:
  pstack: disabled           # standard (as lite)
  pstack_stage: plan         # lite; plan | apply | both (only used while pstack is enabled)
  uxui: disabled             # applied by paul-plan for the next UI phase (landing and dashboard D3 done)
  design_research: disabled  # applied by paul-plan when a UI phase's spec specifies motion (no Design option)
  row_overrides: {}
  disabled_rows: []
```

## Preferences

```yaml
preferences:
  auto_commit: false
  verbose_output: false
  debt_store: true         # default (lite and full); false = no DEBT.toml rows or gates
  learnings: true          # auto-on while reflect is not none; LEARNINGS.md read at plan, written at UNIFY
  parallel_agents: true    # operator default; APPLY worktree waves + pstack fan-out + egm-* panels run concurrently; false = one at a time
  reflect: cstack          # standard; none | cstack | pstack: the skill run (then rsi) once per phase, at the last plan's UNIFY
```

## Amendment History

| Date | Change | Reason |
|------|--------|--------|
| 2026-11-17 | `reflect: cstack` now runs at phase close (framework change: cstack and pstack share the moment, the UNIFY of each phase's last plan; the value only picks the skill) | Phase 4: 04-03 is the only plan without a SUMMARY, so it is the phase's last plan; cstack-reflect -> rsi runs once at its UNIFY over all four Phase 4 SUMMARY files; via /paul-config |
| 2026-11-16 | `cstack_reflect: true` + `pstack_reflect: false` migrated to `reflect: cstack` (framework change: one option `none \| cstack \| pstack`) | behaviour unchanged: every plan's UNIFY runs cstack-reflect then rsi; the pstack phase panel does not run; learnings stays on; via /paul-config |
| 2026-11-16 | Design option removed from paul-config (framework change) | design presets now follow the application's need: `paul-plan` applies `uxui` (and `design-research` when the spec has motion) before drafting the next UI phase, since DESIGN-STATE.md shows D3 done for landing and dashboard; keys unchanged until then |
| 2026-11-16 | `mode: lite → standard` | operator request via /paul-config "mode standart" (read as `standard`); every standard switch was already at its value (security_audit on with profile standard, cstack_reflect true, learnings true, debt_store true, pstack disabled, pstack_stage plan, Design off, pstack_reflect false, parallel_agents true), so only `mode` changed; no SPECIAL-FLOWS.md rows change (both features read config.md, pstack stays off) |
| 2026-11-16 | `security_audit.enabled: false → true` (profile standard restored) + `cstack_reflect: false → true` (auto-turns `learnings: true`) | operator directive via /paul-config: the wave-11 SSE/collector surfaces and Phase 5's dashboard get the security review lane; reflect→rsi chain back on at every plan's UNIFY |
| 2026-11-16 | `debt_store: false → true` (lite now keeps the debt store on); `learnings` stays `false` and turns on automatically while `cstack_reflect` or `pstack_reflect` is on | framework change via /paul-config: debt gates at session start, plan time, APPLY start and phase exit run again from the rows on disk (DEBT-001, DEBT-002, DEBT-009 still waiting); Session Rules R-4, R-5, R-7 active again; mode stays lite, no customizations |
| 2026-11-16 | `mode: lite` applied with no customizations: `special_flows.pstack: enabled → disabled`; every other switch already at its lite value (pstack_stage plan, uxui/design_research disabled, debt_store/learnings/cstack_reflect/pstack_reflect false, security_audit off, parallel_agents true) | operator request via /paul-config "lite mode on"; pstack preset rows removed from SPECIAL-FLOWS.md (architect, interrogate, swarm, technical-writing, show-me-your-work, paul-security, cstack-reflect, reflect); Session Rules kept; drafted 04-03 and 04-04 list architect, cstack-reflect, poteto-mode (04-03 also paul-security) in `<skills>`: those rows are skipped at their checked moments |
| 2026-11-16 | `debt_store` and `learnings` added, both `false` (new switches; lite turns them off) | operator request via /paul-config: lite drops the DEBT.toml store with its gates and LEARNINGS.md; DEBT.toml and LEARNINGS.md left on disk untouched; the 3 open rows (DEBT-001, DEBT-002, DEBT-009) copied to STATE.md Deferred Issues; new deferrals go to ISSUES.md + STATE.md; mode stays lite (customized: pstack enabled) |
| 2026-11-16 | `cstack_reflect: true → false` (lite mode now turns cstack-reflect and rsi off; full keeps them on) | operator request via /paul-config: lite drops the per-plan cstack-reflect -> rsi pass; each plan's UNIFY writes `reflect: skipped (cstack_reflect: false)` and `rsi: skipped (cstack_reflect: false)`; mode stays lite (customized: pstack enabled) |
| 2026-11-16 | `cstack_reflect: false → true` (new framework default); pass moved from APPLY to every plan's UNIFY | operator request: cstack-reflect is cheap, runs by default at UNIFY with rsi after it; pstack_reflect (phase panel) stays off; APPLY ends with the SUMMARY; via /paul-config |
| 2026-11-16 | `special_flows.pstack: disabled → enabled` (stage `plan`) | operator request: pstack runs at PLAN (architect required; interrogate, swarm optional) and its sketch goes into each plan; APPLY runs in-session with no poteto-mode/architect stops; reflect rows and paul-security row re-written in gated form (cstack_reflect, pstack_reflect, security_audit all still off); mode stays lite, now customized; via /paul-config |
| 2026-11-16 | `pstack_stage: plan` added (new key, default) | framework change: when pstack is on, architect (+ interrogate, swarm) runs at PLAN and its sketch goes into the plan; APPLY runs in-session with no poteto-mode/architect stops; pstack itself stays disabled here; via /paul-config |
| 2026-11-16 | `mode: lite` set; `uxui` and `design_research` enabled → disabled; `parallel_agents` true → false | operator request: PAUL runs lite by default (core loop + debt store + LEARNINGS + close-out); 14 uxui/design-research preset rows removed from SPECIAL-FLOWS.md, Session Rules kept; pstack, reflect passes and Security Audit were already off; re-enable per switch or Mode → full via /paul-config before a UI phase |
| 2026-11-16 | `special_flows.pstack: enabled → disabled` | operator request: 9 `pstack preset` rows removed from SPECIAL-FLOWS.md (poteto-mode, architect, interrogate, swarm, technical-writing, show-me-your-work, paul-security, cstack-reflect, reflect); Session Rules R-4..R-8 kept; drafted plans 04-02/03/04 run without their pstack skills (Task 3 security reviews stay as plan tasks); cstack_reflect/pstack_reflect/security_audit keep their values; via /paul-config |
| 2026-11-16 | top-level `pstack: enabled` block removed; `special_flows.pstack` is the one switch (still `enabled`) | framework change: pstack on/off now governs every PAUL step, not only the SPECIAL-FLOWS rows; duplicate key migrated; via /paul-config |
| 2026-11-16 | `security_audit.enabled: true → false` (off is now the framework default) | operator request: no automatic guidance reviews on trust-surface plans and no `--full` at phase exits; `paul-security` row in SPECIAL-FLOWS.md gated on the setting; existing security debt rows (SEC-002, SEC-007, SEC-020) kept; `/paul:security` still runs when typed; via /paul-config |
| 2026-11-16 | `pstack_reflect: false` added (new key, default off) | operator request: the phase-scope pstack `reflect` panel and its rsi handoff no longer run at UNIFY; SUMMARY records `reflect (phase): skipped (pstack_reflect: false)`; the `reflect` row in SPECIAL-FLOWS.md is treated as off; close-out writes and LEARNINGS hit bumps still run; via /paul-config |
| 2026-11-16 | `cstack_reflect: false` added (new key, default off) | operator request: per-plan cstack-reflect -> rsi no longer runs at APPLY finalize; SUMMARY records `reflect:`/`rsi: skipped (cstack_reflect: false)`; the `cstack-reflect` row in SPECIAL-FLOWS.md and plan `<skills>` tables is treated as off; phase-scope `reflect` panel at UNIFY unchanged; via /paul-config |
| 2026-11-16 | `parallel_agents` yaml synced to true (the earlier amendment row said true while the yaml held false — inconsistency resolved) and made the project default | operator directive via /paul-config: APPLY worktree waves (04-03 ∥ 04-04) and pstack fan-out run concurrently |
| 2026-11-16 | `parallel_agents: false → true` | operator request mid-Phase-4 planning: APPLY task waves (worktree), pstack fan-out and egm-* reviewers now run concurrently; waves are the plan frontmatter values, so 04-02/03/04 wave fields (10/11/11) become real parallelism at APPLY |
| 2026-11-15 | `pstack_parallel` merged into `parallel_agents` (stays `false`) | one switch now covers APPLY task waves and pstack fan-out (architect, arena, swarm, interrogate, how + why); via /paul-config |
| 2026-11-15 | `open-design-lifecycle` row added to SPECIAL-FLOWS.md (design-research preset, required, per-task) | the preset had research rows but no design step; paul-plan already reads `.paul/design/opendesign/<slug>/` and nothing produced it. OpenDesign MCP verified connected |
| 2026-11-15 | design-research preset rows written to SPECIAL-FLOWS.md (frontend-reference-hunt, awwwards-design-md, awwwards-motion-study ×2, awwwards-inspiration, awwwards-doctor; awwwards-setup dropped — preferences exist) | config said `design_research: enabled` but the rows were missing; config and table must not disagree |
| 2026-11-15 | Initial config: Security Audit enabled (profile standard), pstack + uxui presets written to SPECIAL-FLOWS.md, design_research enabled | via /seed launch default integrations |

---
*Config created: 2026-11-15*
