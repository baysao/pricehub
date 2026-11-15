# Project Config

**Project:** pricehub
**Created:** 2026-11-15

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
  enabled: true
  default_profile: standard   # quick | standard | deep
```

*Effect: trust-surface plans (auth, payments, endpoints, parsing) name a guidance-mode review; confirmed critical/high findings land as `blocking = "phase-NN-exit"` debt rows. Validator caveat: full-audit `findings.json` cannot be validated on Windows (`O_NOFOLLOW` undefined) — guidance-mode review runs anywhere; expect blocking rows only on a POSIX host or when a finding is evidenced statically.*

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

### pstack

```yaml
pstack: enabled
```

## Special Flows

```yaml
special_flows:
  pstack: enabled
  uxui: enabled
  design_research: enabled   # project renders UI (dashboard + landing); awwwards MCP connected
  row_overrides: {}
  disabled_rows: []
```

## Preferences

```yaml
preferences:
  auto_commit: false
  verbose_output: false
  parallel_agents: false
```

## Amendment History

| Date | Change | Reason |
|------|--------|--------|
| 2026-11-15 | `pstack_parallel` merged into `parallel_agents` (stays `false`) | one switch now covers APPLY task waves and pstack fan-out (architect, arena, swarm, interrogate, how + why); via /paul-config |
| 2026-11-15 | `open-design-lifecycle` row added to SPECIAL-FLOWS.md (design-research preset, required, per-task) | the preset had research rows but no design step; paul-plan already reads `.paul/design/opendesign/<slug>/` and nothing produced it. OpenDesign MCP verified connected |
| 2026-11-15 | design-research preset rows written to SPECIAL-FLOWS.md (frontend-reference-hunt, awwwards-design-md, awwwards-motion-study ×2, awwwards-inspiration, awwwards-doctor; awwwards-setup dropped — preferences exist) | config said `design_research: enabled` but the rows were missing; config and table must not disagree |
| 2026-11-15 | Initial config: Security Audit enabled (profile standard), pstack + uxui presets written to SPECIAL-FLOWS.md, design_research enabled | via /seed launch default integrations |

---
*Config created: 2026-11-15*
