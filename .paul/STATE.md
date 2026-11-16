---
description: "pricehub — current position and accumulated context"
type: ProjectState
about: "pricehub"
---

# Project State

## Project Reference

See: .paul/PROJECT.md (updated 2026-11-15)

**Core value:** VN fintech developers get broker-specific XAUUSD/BTCUSD quotes from many feeds through one API with per-quote provenance — without operating MT5 infrastructure — paying via VietQR/wallets.
**Current focus:** Phase 4 — Data plane (4/4 plans planned; 04-01 + 04-02 applied, 04-03 ∥ 04-04 next)

## Current Position

Milestone: v0.1 MVP Sandbox (v0.1.0)
Phase: 4 of 7 (Data plane) — plans 4 of 4 unified; PHASE 4 COMPLETE
Plan: 04-03 + 04-04 unified (SSE plane + Python collector; wave-11 parallel delegates)
Status: Loop closed; PHASE 4 COMPLETE — working data plane E2E-verified; Phase 0 exit still awaits operator evidence
Last activity: 2026-11-16T19:35 — 04-02 complete: catalog+quotes/status+entitlement+ratelimit landed, gates green (usage 92.9/entitlement 94.0/ratelimit 90.6/apikeys 80.1/catalog 82.7/marketdata 86.5), flaky-401 root-caused to mint() keyid `_` collision (D-013) and fixed; D-013/D-014 + L-016/L-017 recorded

Progress:
- Milestone: [███░░░░░░░] 55% (12 of 22 plans unified; 16 of 22 planned)
- Phase 3: [██████████] plans complete; sandbox live run = DEBT-009 (operator)
- Phase 4: [██████████] plans complete; the working data plane E2E-verified end to end

## Loop Position

Current loop state:
```
PLAN ──▶ APPLY ──▶ UNIFY
  ✓        ✓        ✓     [04-03 + 04-04 closed; PHASE 4 COMPLETE; next: Phase 5 planning]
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
| D-012: Route generation — new instance bumps +1 (failover/primary_up); operator_reset is the epoch jump | 4 | 04-01 RouteTracker implements; 04-02 status + 04-03 source_changed consume |
| D-013: API key mint() excludes `_` from the keyid (parse splits keyid/secret on first `_`) | 4 | Fixed a ~12% silently-dead-key production bug; all mints resolvable |
| D-014: Catalog rows from static in-code table filtered by entitlement resolver (gate-01 placeholders) | 4 | /v1/providers|feeds|instruments; resolver = single visibility authority |

### Deferred Issues

**Debt store back on (2026-11-16).** `.paul/DEBT.toml` is the countable source again; report the computed counts
with `python ~/.agents/paul-framework/scripts/debt.py`, do not retype the table. It was briefly off the same day;
the rows open at that time, kept here for reference (still tracked in DEBT.toml):

| Debt row | What is owed | Owner | Trigger |
|---|---|---|---|
| DEBT-001 | Checkpoint 00-01 human-action: supply `gate0/assets/qr-presale.png`, fill bank name + account number + recipient, set the receive channel, confirm the refund-window copy before the presale page can deploy | owner | checkpoint 00-01 |
| DEBT-002 | rsi experiment: run the L-002 marker + decision-row pattern on the next design build, compare gate friction vs redesign, record at `.paul/experiments/L-002.md` | agent | phase 01 (rsi is off in lite; runs only if `cstack_reflect` or `pstack_reflect` is turned on) |
| DEBT-009 | Live SePay sandbox E2E: operator provides sandbox credentials and runs `go test -tags e2e ./internal/billing/ -run TestSandboxE2E`, report at `.paul/phases/03-billing/E2E-REPORT.md` | owner | phase 03 |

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

Last session: 2026-11-17T00:45
Stopped at: 04-03 + 04-04 unified (wave-11 delegates; PHASE 4 COMPLETE) — the 20:10 handoff's locked Task-2 design was implemented and tested by the resumed session's delegate (sse handler per plan AC-3..AC-9, ingest publish hook, wiring); design divergences (Hub 8-slot channels vs latest-only, Mount signature) are tested implementations of the same semantics, noted in 04-03-SUMMARY.md
Next action: /paul:plan 04-05?? no — Phase 4 is COMPLETE (4/4). Phase 5 (dashboard) next: turn design presets on via /paul-config before UI work. Phase 0 exit still awaits operator evidence
Resume file: .paul/phases/04-data-plane/04-04-SUMMARY.md
Resume context:
- 04-03 Task 1 landed uncommitted: internal/streamtoken (service/api/service_test), AC-1/AC-2 green, L-005 negative controls in TestConsumeBurnsTokenOnce
- Task 2 design fully locked in handoff (root-mux token-only lane, ingest hooks ...any type-switch, SSE_* knobs, AC-5 source_changed ordering) — do not re-derive
- Standing: R-8 auto-next, all in-session, sequential tests via TEST_POSTGRES_DSN@5433, everything stays uncommitted on main; cstack-reflect → rsi at UNIFY; 04-04 (wave 11) after 04-03
DUE NOW (2026-11-16): DEBT-001 operator assets before any deploy; Phase 0 exit = 9/9 ops/phase0 gates + DEBT-001.
Resume context: Design doc `.paul/design/specs/pricehub.md` is the build brief; review debt R1–R7 mapped into ROADMAP phase scopes

---
*STATE.md — Updated after every significant action*
