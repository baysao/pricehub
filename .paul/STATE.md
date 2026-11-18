---
description: "pricehub — current position and accumulated context"
type: ProjectState
about: "pricehub"
---

# Project State

## Project Reference

See: .paul/PROJECT.md (updated 2026-11-15)

**Core value:** VN fintech developers get broker-specific XAUUSD/BTCUSD quotes from many feeds through one API with per-quote provenance — without operating MT5 infrastructure — paying via VietQR/wallets.
**Current focus:** Phase 6 Ops — plans 06-01/06-02/06-03 created (all before any apply, phase rule); 06-01 next

## Current Position

Milestone: v0.1 MVP Sandbox (v0.1.0)
Phase: 6 of 7 (Ops, hardening & sandbox exit) — plans drafted, none applied
Plan: 06-01 (alerting sidecar + runbooks + backup/restore drill) — next
Status: All three Phase 6 plans created before any apply (phase rule); operator debt DEBT-001/009/027 still waiting (human-only, not blocking)
Last activity: 2026-11-18 — Phase 6 kickoff (06-01/02/03 plans created; paul.toml/STATE.md updated)

Progress:
- Milestone: [█████░░░░░] 78% (16 of 25 plans unified; 25 of 25 planned)
- Phase 3: [██████████] plans complete; sandbox live run = DEBT-009 (operator)
- Phase 4: [██████████] plans complete; the working data plane E2E-verified end to end
- Phase 5: [██████████] 100% (4 of 4 plans unified)
- Phase 6: [░░░░░░░░░░] 0% (0 of 3 plans applied; 06-01 next)

## Loop Position

Current loop state:
```
PLAN ──▶ APPLY ──▶ UNIFY
  ✓        ☐        ☐     [06-01..06-03 drafted 2026-11-18; 06-01 next]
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

Last session: 2026-11-17/18 (D6 readiness review — operator invoked `/egm-review .paul/design/specs/pricehub.md implementation`)
Stopped at: D6 COMPLETE — the full antagonistic loop ran 5 rounds (cap accepted under R-8) on the DetailedRange: every Blocker/Major fixed across rounds, settled nits declined, zero escalations/contests. Rulings recorded: D-019 (ponytail/caveman/context-budget standing), D-020 (Telegram-first alerts), D-021 (catalog = route_states + resolver; D-014 static wording superseded). DEBT-013(d) amended, DEBT-021 created (admin staff gate, webhook ack+signature, failover drill). Loop record: goldfish_review_report.md Stage 9 section + implementation_readiness_report.md
Stopped at: Plans 05-01..05-04 created 2026-11-18 (all four before any apply, per the phase rule). Concurrent session clobbered this file's top blocks with stale pre-D6 content at 00:13 — restored here; its own SPECIAL-FLOWS addition (working-mode rows) kept. DEBT-020 (event:phase-05-plan, operator ruling on build-ahead OQ19) fired at planning and is surfaced to the operator — plans proceed under R-8, the row stays waiting.
Next action: Phase 5 exit security review recorded (SECURITY-REVIEW-PHASE.md, guidance basis, incomplete on Windows validators; no Critical/High). Next: Phase 6 (billing backend / webhook ack + signature, DEBT-021(b)) or Phase 0 exit (operator evidence: DEBT-001/009). Commit untracked files (DEBT-022..026).
Resume file: .paul/HANDOFF-2026-11-18.md
Resume context:
- PAUSED 2026-11-18T00:55 at the DEBT-020 operator gate — the four Phase 5 plans are drafted, nothing applied; see HANDOFF-2026-11-18.md
- Mode standard (reflect cstack, learnings on, security_audit on profile standard); working-mode skills ponytail/caveman/context-budget standing (D-019, R-10); uxui preset applied by paul-plan (10 rows)
- Round-5 blocker worth remembering: the built admin-plane check is provisional `AnyAdminRole` and gates nothing (every signup is an Owner) — DEBT-021(a); Phase 5 security-review input
- Standing: R-8 auto-continue/auto-approve; auto_commit false — design-track + review work stays uncommitted on main by operator choice
- Phase 0 exit still awaits operator evidence (DEBT-001)

---
- UNIFIED 2026-11-18: 05-01 (scaffold + auth/consent + typed client + fixture); SECURITY-REVIEW-05-01 PASS; DEBT-014 discharged; artifact debt DEBT-022/23/24 added (UNIFIED != LANDED, 54 untracked files). Next: /paul-plan 05-02.

- UNIFIED 2026-11-18: 05-02 (overview+playground, feeds, keys, usage; build+smoke+lint green). Next: 05-03.

- UNIFIED 2026-11-18: 05-03 (billing + checkout + SECURITY-REVIEW-05-03 PASS; M1/M2 correctness risks noted). Next: 05-04.

- UNIFIED 2026-11-18: 05-04 (settings + admin + disclosure + OQ18 staff gate; phase 5 complete; reflect pass run, +5 learnings L-018..L-022). Next: phase exit security --full or Phase 6.

*STATE.md — Updated after every significant action*
