# Milestones

| Milestone | Completed | Duration | Stats |
|---|---|---|---|
| v0.1 MVP Sandbox | 2026-11-18 | 4 days (2026-11-15 → 2026-11-18) | 7 phases, 22 plans |

## ✅ v0.1 MVP Sandbox

Graduated design → paying-customer sandbox (PLANNING.md §13 acceptance). All 7 phases complete and verified at phase exits.

### Stats

| Metric | Value |
|---|---|
| Phases | 7 (00-gates-demand-landing → 06-ops) |
| Plans | 22 |
| Duration | 2026-11-15 → 2026-11-18 |
| Reflect | Skipped at milestone scope: no NEW cross-phase findings beyond per-UNIFY cstack passes; patterns live in LEARNINGS L-001..L-024 |
| Debt at close | overdue=0, waiting=11, open=0, done=20; GATE milestone-0.1.0-exit: clear |

### Key Accomplishments

- Contract annex before code: CONTRACT.md endpoint/behavior spec froze surface first (Phase 1).
- Auth + tenancy: OIDC login, workspace isolation, hashed API keys with lifecycle (Phase 2).
- Billing: SePay/VietQR webhook idempotency, entitlement after confirmed payment, reconcile queue, AuditEvent trail (Phase 3).
- Data plane: MT5 collector (outbound-only) + ingest + RAM cache, REST + SSE with provenance and source_changed (Phase 4).
- Dashboard: 8 views vi/en, a11y 0 violations (Phase 5).
- Ops: alertbot sidecar (Telegram), canary deploy.yml + CI security job (govulncheck 14→11), §13 acceptance 8/8 PASS SUITE_FAIL=0, backup/restore drill PASS (31,066-byte dump, row counts match), phase-exit security audit 0 crit/0 high/0 med + SEC-031 fixed (Phase 6).
- Gate 0 demand artifact drafted; presales commitment collection remains operator work (DEBT-001).

### Key Decisions

D-005..D-023 per STATE.md decisions table. Highlights: D-010 kiri as container runtime, D-011 prod domain pricehub.giaodich.online, D-020 Telegram alert channel, D-021 route_states resolver, D-023 caveman style for .paul/ files (R-11).
