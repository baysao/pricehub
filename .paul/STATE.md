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
Phase: 2 of 7 (Auth, tenancy & API keys) — plans 3 of 3 unified; PHASE 2 COMPLETE
Plan: 02-03 unified (API keys + activation events + isolation tests)
Status: Loop closed; PHASE 2 COMPLETE — Phase 3 (billing) unblocked; Phase 0 exit still awaits operator evidence
Last activity: 2026-11-16T02:30 — Applied 02-03: API keys hashed/shown-once, Bearer middleware, G3 funnel events, /v1/usage, isolation tests (apikeys 80.1%)

Progress:
- Milestone: [███░░░░░░░] 32% (7 of 22 plans unified)
- Phase 2: [██████████] plans complete; phase exit = /paul:complete-phase (gates: none blocking)

## Loop Position

Current loop state:
```
PLAN ──▶ APPLY ──▶ UNIFY
  ✓        ✓        ✓     [02-03 closed; PHASE 2 COMPLETE; next: Phase 3 planning]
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
| D-008: Presale surface gets a guidance-mode security review before Phase 0 exit | 0 | Review run; SEC-001/003 fixed, SEC-002 → DEBT-006 (discharged) |
| D-009: Annex drafted ahead of Gate 0 (owner sequencing override); freeze only at owner review gate | 1 | CONTRACT.md drafted with pending-Phase-0 placeholders; phase-exit gates unchanged |
| D-010: Container interface = kiri locally, docker = fallback + CI runners | 1 | All local container ops via kiri; plans' docker verify commands run as kiri (recorded deviation) |
| D-011: Production domain = pricehub.giaodich.online (caddy site block, ACME TLS) | 1 | Caddyfile updated; ACME mailbox is an operator-fill placeholder |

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

Last session: 2026-11-16T02:30
Stopped at: Plan 02-03 unified; PHASE 2 COMPLETE (3/3)
Next action: Phase 3 planning (billing: plans/PaymentIntent machine, SePay webhook, reconcile, idempotency suite); Phase 0 exit still awaits operator evidence
Resume file: .paul/phases/02-auth-tenancy-keys/02-03-SUMMARY.md
DUE NOW (2026-11-16): DEBT-001 operator assets before any deploy; Phase 0 exit = 9/9 ops/phase0 gates + DEBT-001.
Resume context: Design doc `.paul/design/specs/pricehub.md` is the build brief; review debt R1–R7 mapped into ROADMAP phase scopes

---
*STATE.md — Updated after every significant action*
