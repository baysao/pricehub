# Project Config

**Project:** pricehub
**Created:** 2026-11-15

## Mode

```yaml
mode: lite   # lite (default) | full; see paul-config "Mode". Customized: pstack enabled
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
  enabled: false              # default; true = trust-surface plans name /paul:security, phase exits run it
  default_profile: standard   # quick | standard | deep (kept for a later re-enable)
```

*Off (2026-11-16): no automatic security review, no new security debt rows; `/paul:security` runs only when typed. When on: trust-surface plans (auth, payments, endpoints, parsing) name a guidance-mode review; confirmed critical/high findings land as `blocking = "phase-NN-exit"` debt rows. Validator caveat: full-audit `findings.json` cannot be validated on Windows (`O_NOFOLLOW` undefined) — guidance-mode review runs anywhere; expect blocking rows only on a POSIX host or when a finding is evidenced statically.*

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
  pstack: enabled            # the one pstack switch (mode lite, customized)
  pstack_stage: plan         # default; plan | apply | both (only used while pstack is enabled)
  uxui: disabled             # lite
  design_research: disabled  # lite (project renders UI; turn on with /paul-config before a UI phase)
  row_overrides: {}
  disabled_rows: []
```

## Preferences

```yaml
preferences:
  auto_commit: false
  verbose_output: false
  parallel_agents: true    # operator default; APPLY waves + pstack fan-out run concurrently
  cstack_reflect: true    # default; cstack-reflect -> rsi at each plan's UNIFY
  pstack_reflect: false   # default; true = run the pstack reflect panel -> rsi handoff at each phase UNIFY
```

## Amendment History

| Date | Change | Reason |
|------|--------|--------|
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
