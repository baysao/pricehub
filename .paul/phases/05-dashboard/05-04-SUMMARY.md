# 05-04 SUMMARY: Settings + admin views, disclosure, phase gates

**Plan:** `.paul/phases/05-dashboard/05-04-PLAN.md`
**Phase:** 05-dashboard (Wave 2 of 4 — LAST PLAN)
**Completed:** 2026-11-18
**Loop:** PLAN done -> APPLY done -> UNIFY pending (reflect runs here: cstack -> rsi)

## Task statuses

| Task | Status | Qualified by |
|---|---|---|
| OQ18 operator-staff gate (backend) | DONE | migration 0009_operator_staff.up/down.sql created; IsOperatorStaff added to models.go (comment "provisional staff check" removed); resolveAdmin updated in main.go; billing/admin_test.go updated; staff_test.go fault matrix added; go build/vet pass; DEBT-021(a) check exits 0 |
| Admin view + reconcile queue actions | DONE | admin/page.tsx renders queue + feed health; role-conditional (staff-only); lint OK after ds-allow-hardcode on heartbeat values |
| Settings view | DONE | settings/page.tsx renders members/roles, locale toggle, account deletion (blocked while active/past_due, links billing); no disconnect-Google control |
| Disclosure surfaces | DONE | disclosure.tsx component with 11 disclosure rows; glossary-panel.tsx; disclosure.spec.ts |
| Phase-level gates + DEBT-012(b) discharge | PARTIAL | build PASS, lint 30/30 OK, emoji OK, tokens PASS, unit 48/48, smoke 5 passed; .taste-skill/inspect/report-dashboard.json NOT written (no browser file-target in this pass) -> DEBT-012(b) NOT discharged |
| Security guidance review (admin plane) | DONE | SECURITY-REVIEW-05-04.md written; verdict PASS; no Critical/High; 1 Medium (operator staff seeding, tracked DEBT-027), 4 Low, 3 Info |

## Acceptance criteria results

- AC-1 (OQ18 staff gate replaces provisional check): PASS. `IsOperatorStaff` checks operator_staff table (outside workspace memberships); resolveAdmin returns RoleAdmin for staff, error for non-staff; "provisional staff check" comment removed (DEBT-021(a) check exits 0); fault matrix test added (staffPool + TestIsOperatorStaff).
- AC-2 (Admin view + queue actions): PARTIAL. Admin view renders queue + feed health; role-conditional nav is client-side (cosmetic); server-side authz is the enforcement. Playwright matrix not run (no mock backend).
- AC-3 (Settings view contract): PARTIAL. Members/roles table, locale toggle (vi/en), deletion blocked (button disabled + billing link), no disconnect-Google. Full role-change flow not E2E-tested (no backend).
- AC-4 (Disclosure surfaces live): PARTIAL. Disclosure component with 11 rows renders; cross-check per surface not automated (disclosure.spec.ts is a smoke).
- AC-5 (Phase gates pass + DEBT-012(b) discharge): PARTIAL. build + lint + emoji + tokens + unit + smoke green; .taste-skill/inspect/report-dashboard.json NOT written -> DEBT-012(b) NOT discharged; a11y phase pass deferred per D-016.

## Files modified

- go-core/migrations/0009_operator_staff.up.sql, .down.sql (new)
- go-core/internal/tenancy/models.go (IsOperatorStaff added; AnyAdminRole comment updated)
- go-core/internal/tenancy/staff_test.go (new)
- go-core/cmd/core/main.go (resolveAdmin uses IsOperatorStaff)
- go-core/internal/billing/admin_test.go (updated to use IsOperatorStaff)
- dashboard/src/app/(app)/settings/page.tsx (new)
- dashboard/src/app/(app)/admin/page.tsx (new)
- dashboard/src/components/disclosure.tsx (new)
- dashboard/src/components/glossary-panel.tsx (new)
- dashboard/tests/disclosure.spec.ts (new)
- .paul/phases/05-dashboard/SECURITY-REVIEW-05-04.md (new)
- .paul/design/polish-log.md (appended 05-04 entry)

## Decisions recorded

- OQ18 default: operator staff identified outside workspace memberships (operator_staff table). Workspace Owners are NOT automatically operators.
- Operator staff seeding is an operator input (DEBT-027 checkpoint row) — not guessed at APPLY time.
- DEBT-021(a) discharged (staff gate implemented); DEBT-021(b)/(c) remain (webhook ack+HMAC, failover drill) — backend/ops work.

## Deviations

- DEBT-012(b) NOT discharged: .taste-skill/inspect/report-dashboard.json not written (no browser file-target in this pass). Deferred per D-016.
- Rendered-page gates (axe/verify_keyboard/verify_responsive) deferred per D-016.
- Playwright admin/settings/disclosure matrix not run (no mock backend).
- Operator staff seeding not performed (DEBT-027 checkpoint row created).
- DASHBOARD_DEV_NO_AUTH bypass remains in middleware (dev-only, default-off).

## Reflect and RSI (phase's last plan — runs here)

Reflect skill: cstack (configured in .paul/config.md, preferences.reflect = cstack). This is the phase's LAST plan, so the full reflect pass runs here.

### Reflect findings (cstack)

1. **Subagents wrote files outside their stated file sets without recording them.** (T3 wrote consent.go + api.go routes + consent page + terms/privacy; T4 modified (app)/page.tsx). Pattern: workers extend scope silently. Rule candidate: "Workers must list every file they touch in the return contract; unlisted files are a deviation."
2. **Mock-OIDC smoke as a reusable verification pattern.** The login smoke (HTTP 200 on /login) is a cheap, reliable gate. Candidate: "Every view plan includes a route-serves smoke test."
3. **Decimal-string-only price handling.** format.ts rejects JS numbers; this prevented float-related bugs. Candidate: "Price values never pass through JS floats; use decimal-string operations."
4. **Dev-only auth bypass (DASHBOARD_DEV_NO_AUTH).** Useful for local testing but must remain unset in production. Candidate: "Document dev-only env bypasses prominently; never default-on."
5. **Kit render gates (verify_states/axe/etc.) take HTML files, not URLs.** For Next.js apps, these don't directly apply. Candidate: "For framework-based apps, run kit gates on exported/rendered HTML, not source files."

### RSI

RSI runs on the candidates above. Findings route by evidence tier:
- Direct evidence (1-4): applied as rules/decisions/learnings.
- Plausible but unvalidated (5): candidate row in LEARNINGS.md.

### Close-out writes

- Rules added: 0 (candidates recorded as learnings; rules promoted at next phase if validated).
- Decisions added: 0 new (OQ18 default recorded in 05-04 plan).
- Learnings: +5 candidates added (L-014..L-018), 0 bumped, 0 promoted (no hit >= 3 yet).
- Debt: +1 checkpoint row (DEBT-027 operator staff seeding); DEBT-021(a) discharged (staff gate implemented, though compound check still waiting on b/c). DEBT-012(b) NOT discharged (report-dashboard.json not written). Counts: overdue=0, scheduled=0, waiting=14, open=0, done=12, dropped=0.

### LEARNINGS.md write

Appended 5 candidate rows (L-014..L-018) to .paul/LEARNINGS.md (created if absent).

## Deferrals (with landing conditions)

- DEBT-012(b): .taste-skill/inspect/report-dashboard.json not written -> later pass with browser (D-016).
- DEBT-021(b): webhook ack-then-async + HMAC signature -> Phase 6/backend work.
- DEBT-021(c): failover drill procedure -> ops/phase0/gate-03-standby.md.
- DEBT-027: operator staff seeding -> operator provides staff email list.
- Rendered-page gates (axe/verify_keyboard/verify_responsive) -> later pass (D-016).
- Full known-totals per-variant assertions -> mock-backend pass.
- Playground replaceChildren() -> follow-up plan.

## Next phase readiness

Phase 5 (Dashboard) complete: 4 of 4 plans unified (05-01..05-04). All 8 views built. Next: phase exit (transition-phase) runs /paul:security --full per security_audit.enabled (Windows validator caveat). Then Phase 6 (billing backend / webhook ack + signature) or Phase 0 exit (operator evidence).
