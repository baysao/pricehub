---
description: "pricehub — current position and accumulated context"
type: ProjectState
about: "pricehub"
---

# Project State

## Project Reference

See: .paul/PROJECT.md (updated 2026-11-15)

**Core value:** VN fintech developers get broker-specific XAUUSD/BTCUSD quotes from many feeds through one API with per-quote provenance — without operating MT5 infrastructure — paying via VietQR/wallets.
**Current focus:** Phase 0 — Gate 0 demand artifact + partner verification gates

## Current Position

Milestone: v0.1 MVP Sandbox (v0.1.0)
Phase: 0 of 7 (Gates & demand landing) — plan 1 of 2 unified
Plan: 00-01 unified (SUMMARY reconciled); next plan 00-02
Status: Loop closed, ready to plan 00-02
Last activity: 2026-11-15T22:04 — Unified .paul/phases/00-gates-demand-landing/00-01-SUMMARY.md

Progress:
- Milestone: [█░░░░░░░░░] 5% (1 of 22 plans)
- Phase 0: [█████░░░░░] 50% (1 of 2 plans)

## Loop Position

Current loop state:
```
PLAN ──▶ APPLY ──▶ UNIFY
  ✓        ✓        ✓     [00-01 closed; next: /paul:plan 00-02]
```

## Accumulated Context

### Decisions

Full decision log: `.paul/PROJECT.md` → Key Decisions + `.paul/PLANNING.md` → Design Decisions (14). Recent decisions affecting current work:

| Decision | Phase | Impact |
|----------|-------|--------|
| V1 = REST + SSE; WebSocket deferred behind paying-customer trigger | all | SSE contract in annex; WS schemas reserved |
| Contract annex (CONTRACT.md) precedes all endpoint code | 1 | First deliverable; review gate before code |
| Gate 0 demand artifact gates all Phase 0 spend | 0 | Landing page + presale mechanics first |
| No durable market-data payloads; metadata may persist | all | Storage-policy test enforces precise wording |
| D-005: Gate 0 instrument = contact template + static bank QR; presale = prepaid month 750.000₫ | 0 | gate0/ built with no form backend; tracker reconciles by memo code |
| D-006: Inspector direction-owned carries kept per AC-1 fidelity | 0 | Landing matches DESIGN.md; house-rule clashes reported, not redesigned |
| D-007: Checkpoints resolved by browser evidence; operator assets remain DEBT-001 | 0 | APPLY can complete; deploy still requires DEBT-001 assets |

### Deferred Issues

The countable source is `.paul/DEBT.toml` — report the computed counts, do not retype the table:

```bash
python ~/.agents/paul-framework/scripts/debt.py
```

Only rows the next plan must actually act on belong here as prose.

| Issue | Origin | Effort | Revisit |
|-------|--------|--------|---------|
| EGM review blockers R1–R7 (document work: Gate 0 paragraph, inline transition tables, owner files, dashboard auth decision, build gate, diagram redraw) | Design review | M | Mapped into Phase scopes (see ROADMAP → Risks); close in Phase 6 plan 06-03 or earlier |

### Blockers/Concerns

| Blocker | Impact | Resolution Path |
|---------|--------|-----------------|
| Demand unvalidated (no pilot users) | Whole-product risk | Gate 0 (Phase 0) — instrument now per-feed-shaped (D-004) |
| ~~OQ7 (pricing/trial/metering unit) unresolved~~ | ~~Blocked metric approval + Phase 1 checkout~~ | **RESOLVED 2026-11-15 (D-004)** — exact integer-VND price pinned before Phase 1 checkout build |
| OQ13 (email provider), OQ16 (VN-only point), OQ18 (admin scope) | Gate specific Phase 1/5 entries | Resolve before the corresponding phases (OQ13 recommended to pull forward to before trial launch — pending ruling) |

## Boundaries (Active)

None yet (first plan not created).

## Session Continuity

Last session: 2026-11-15T22:04
Stopped at: Plan 00-01 unified (loop closed); nothing committed yet
Next action: Run /paul:plan 00-02 (Phase 0 verification checklist runner), or /paul:resume
Resume file: .paul/phases/00-gates-demand-landing/00-01-SUMMARY.md
DUE NOW (2026-11-15): DEBT-001 operator assets (bank QR + fields + receive channel) before any deploy; DEBT-003/004 commit gate0/ + .paul/ + .taste-skill/ evidence on first commit.
Resume context: Design doc `.paul/design/specs/pricehub.md` is the build brief; review debt R1–R7 mapped into ROADMAP phase scopes

---
*STATE.md — Updated after every significant action*
