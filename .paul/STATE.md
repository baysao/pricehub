---
description: "pricehub — current position and accumulated context"
type: ProjectState
about: "pricehub"
---

# Project State

## Project Reference

See: .paul/PROJECT.md (updated 2026-11-15)

**Core value:** VN fintech developers get broker-specific XAUUSD/BTCUSD quotes from many feeds through one API with per-quote provenance — without operating MT5 infrastructure — paying via VietQR/wallets.
**Current focus:** Milestone v0.1.0 complete — awaiting next milestone definition

## Current Position

Milestone: v0.1 MVP Sandbox (v0.1.0) — ✅ complete 2026-11-18
Phase: None active (all 7 phases complete)
Plan: None
Status: Milestone v0.1.0 complete — debt gate clear (0 overdue · 11 waiting · 20 done), security audit 0 crit/high/med (SEC-031 Low fixed inline), backup/restore drill PASS; ready for next milestone
Last activity: 2026-11-18 — milestone close (MILESTONES.md entry, PROJECT.md evolved, ROADMAP reorganized + archived to .paul/milestones/0.1.0-ROADMAP.md, version 0.1.0)

Progress:
- Milestone: [██████████] 100% (22 of 22 plans unified; 7 of 7 phases complete)
- Phase 3: [██████████] plans complete; sandbox live run = DEBT-009 (operator)
- Phase 4: [██████████] plans complete; the working data plane E2E-verified end to end
- Phase 5: [██████████] 100% (4 of 4 plans unified)
- Phase 6: [██████████] 100% (3 of 3 plans unified)

## Loop Position

Current loop state:
```
○ ○ ○
[Milestone v0.1.0 complete 2026-11-18 — ready for next: /paul:discuss-milestone or /paul:milestone]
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

Last session: 2026-11-18 (Phase 6 apply: 06-01/06-02 unified earlier; 06-03 applied — see below)
Stopped at: 06-03 UNIFY complete — reflect cstack at phase scope (06-01/02/03 SUMMARYs), LEARNINGS +2 (L-023 SQL temp-file, L-024 flip-after-proof), DEBT +2 artifact rows (DEBT-030/031), SUMMARY counts corrected from debt.py (0 overdue · 11 waiting · 20 done), ledger entry appended.
Next action: /paul:discuss-milestone or /paul:milestone to define the next milestone.

---
- UNIFIED 2026-11-18: 05-01 (scaffold + auth/consent + typed client + fixture); SECURITY-REVIEW-05-01 PASS; DEBT-014 discharged; artifact debt DEBT-022/23/24 added (UNIFIED != LANDED, 54 untracked files). Next: /paul-plan 05-02.

- UNIFIED 2026-11-18: 05-02 (overview+playground, feeds, keys, usage; build+smoke+lint green). Next: 05-03.

- UNIFIED 2026-11-18: 05-03 (billing + checkout + SECURITY-REVIEW-05-03 PASS; M1/M2 correctness risks noted). Next: 05-04.

- UNIFIED 2026-11-18: 05-04 (settings + admin + disclosure + OQ18 staff gate; phase 5 complete; reflect pass run, +5 learnings L-018..L-022). Next: phase exit security --full or Phase 6.

- APPLIED 2026-11-18: 06-01 (alert sidecar cmd/alertbot + Telegram, runbooks 3am-incident/reconcile, backup.ps1 + restore.md; drill BLOCKED → DEBT-029).
- APPLIED 2026-11-18: 06-02 (canary deploy.yml build→smoke→promote on v* tags, docker-compose.canary.yml, CI security job govulncheck+npm audit+gitleaks, govulncheck 14→11 stdlib allowlisted, a11y Playwright 0 violations).
- APPLIED 2026-11-18: 06-03 (DEBT-011 reconcile wiring RECONCILE_INTERVAL + SweepExpired ticker in cmd/core; 0009 operator_staff user_id TEXT→UUID; admin_test 401 OQ18 fix + operator_staff allowlist; suite SUITE_FAIL=0; 13-ACCEPTANCE.md 8 §13 rows PASS; RISK-CLOSURE.md R1-R7 + docs/architecture.md; SECURITY-REVIEW-PHASE.md SEC-024..030; debt gate overdue=0; DEBT-011/027/029 discharged; backup/restore drill PASS). Next: UNIFY 06-03 → phase exit security --full.

- UNIFIED 2026-11-18: 06-03 (reflect cstack phase scope; LEARNINGS L-023/L-024; DEBT-030/031 artifact rows; counts 0 overdue · 11 waiting · 20 done; R-11/D-023 caveman-for-.paul/ recorded). Phase 6 complete. Next: phase exit security --full.

- MILESTONE COMPLETE 2026-11-18: v0.1 MVP Sandbox (v0.1.0) — 7 phases, 22 plans, 2026-11-15→2026-11-18; debt gate clear (0 overdue · 11 waiting · 20 done); security audit 0 crit/high/med (SEC-031 Low fixed); ROADMAP archived to .paul/milestones/0.1.0-ROADMAP.md; version 0.1.0 (PROJECT/ROADMAP/STATE/config).

*STATE.md — Updated after every significant action*
