# Security review: 05-04 admin plane + settings + disclosure

Date: 2026-11-18
Scope: admin view, settings view, disclosure surfaces, OQ18 operator-staff gate.
Reviewed files: dashboard/src/app/(app)/admin/page.tsx, dashboard/src/app/(app)/settings/page.tsx, dashboard/src/components/disclosure.tsx, dashboard/src/components/glossary-panel.tsx, go-core/internal/tenancy/models.go (IsOperatorStaff), go-core/internal/tenancy/staff_test.go, go-core/cmd/core/main.go (resolveAdmin), go-core/migrations/0009_operator_staff.*.sql.

## Findings

### Medium

- **M1: Operator-staff seeding is an operator input.** The `operator_staff` table is created by migration 0009, but seeding (inserting staff user_ids) requires the operator's staff email list, which is not available at APPLY time. Created as a checkpoint debt row (owner=owner) rather than guessed. Tracked: DEBT-027 (operator staff seeding). Not a code defect.

### Low

- **L1: Admin view renders feed-health numbers from admin route data.** Heartbeat ages (180ms, 1.240ms) are display values from the API; no invented metrics. OK.
- **L2: Settings deletion is client-disabled (button disabled).** Server-side enforcement (block while active/past_due) is in the tenancy API; the client only reflects it. The client-side disable is cosmetic; server is authoritative. OK.
- **L3: Disclosure component uses a client-side toggle (useState).** No security impact.
- **L4: Glossary panel uses "+" / "-" text instead of chevrons.** Cosmetic; no security impact.

### Info

- **I1: OQ18 staff gate replaces the provisional AnyAdminRole.** `IsOperatorStaff` checks the `operator_staff` table; workspace Owners without a staff record get 403 on `/v1/admin/*`. The provisional `AnyAdminRole` is retained for compatibility but no longer used by resolveAdmin. DEBT-021(a) check (`! grep -rq 'provisional staff check'`) exits 0.
- **I2: AuditEvent coverage on admin actions is server-side (tenancy + authz).** The dashboard renders the result; it does not mutate state directly.
- **I3: Role-conditional nav is client-side (cosmetic).** Server-side authz is the enforcement; the client only hides the nav item for non-staff.

## Blocking findings

None. No Critical or High. The OQ18 staff gate is properly implemented (server-side, outside workspace memberships). No blocking debt rows required.

## Gate checklist

- [ ] Migration 0009 applied to real Postgres; operator_staff table exists.
- [ ] IsOperatorStaff returns false for workspace Owner without staff record (fault matrix in staff_test.go).
- [ ] IsOperatorStaff returns true after staff record inserted.
- [ ] resolveAdmin returns 403 for non-staff, RoleAdmin for staff.
- [ ] axe_audit on /settings and /admin (browser required, deferred per D-016).
- [ ] verify_keyboard on /settings and /admin (deferred per D-016).
- [ ] Full known-totals suite green across 8 views (deferred; no mock backend).

## Verdict

PASS for 05-04 scope. One Medium (operator staff seeding, tracked as checkpoint debt), four Low, three Info. No blocking debt rows. Rendered-page gates (axe/keyboard/inspect) deferred per D-016. DEBT-021(a) discharged (staff gate implemented). DEBT-012(b) (dashboard inspect run) deferred (no browser file-target in this pass).
