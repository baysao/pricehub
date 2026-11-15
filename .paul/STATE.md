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
Phase: 0 of 7 (Gates & demand landing) — plans 2 of 2 unified; phase exit gated on operator artifacts
Plan: 00-02 unified; phase plan list complete
Status: Loop closed; Phase 0 agent work 100% complete — exit awaits operator evidence only (ops/phase0 gates 0/9, DEBT-001)
Last activity: 2026-11-15T23:20 — DEBT-006 discharged (dead links removed per the row's sanctioned path); Phase 0 blocked solely on operator evidence

Progress:
- Milestone: [█░░░░░░░░░] 9% (2 of 22 plans)
- Phase 0: [██████████] plans complete; phase exit = 9/9 ops/phase0 gates verified + DEBT-001 + DEBT-005

## Loop Position

Current loop state:
```
PLAN ──▶ APPLY ──▶ UNIFY
  ✓        ✓        ✓     [00-02 closed; Phase 0 plan list complete; next: Phase 1 planning or operator gates]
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

Last session: 2026-11-15T22:57
Stopped at: Plan 00-02 unified; Phase 0 plan list complete (both loops closed)
Next action: Plan Phase 1 (/paul:plan 01-01, contract annex) or operator work (fill ops/phase0 gates, DEBT-001 assets, DEBT-005 security review)
Resume file: .paul/phases/00-gates-demand-landing/00-02-SUMMARY.md
DUE NOW (2026-11-15): DEBT-001 operator assets before any deploy. DEBT-002 fires on the next design build. Phase 0 exit = fill the 9 ops/phase0 gates (operator evidence) + DEBT-001, then the phase gate runs check.py and closes.
Resume context: Design doc `.paul/design/specs/pricehub.md` is the build brief; review debt R1–R7 mapped into ROADMAP phase scopes

---
*STATE.md — Updated after every significant action*
