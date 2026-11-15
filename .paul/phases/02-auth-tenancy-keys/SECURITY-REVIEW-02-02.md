# Security review: tenancy surface (plan 02-02)

Guidance-mode review per D-008/config.md, run 2026-11-16 over the 02-02 diff (tenancy package, migration 0002, authz refactor, CSRF wiring). Findings stand on quoted source evidence; no findings.json (guidance mode).

## Findings

| ID | Sev | Status | Finding | Evidence |
|----|-----|--------|---------|----------|
| SEC-007 | medium | **discharged** (DEBT-007 → done) | CSRF middleware was unwired. Now `RequireCSRF` wraps logout + every member/role/project write; DEBT-007's check passes (`grep RequireCSRF go-core/internal/auth/oidc.go`). | DEBT-07 check exit 0; all write routes registered through `auth.RequireCSRF(sessions)(...)` |
| SEC-012 | medium | **fixed in place** | Last-owner guard race: the owner count inside the transaction was not locked, so two concurrent owner removals/demotions could orphan a workspace. Fixed with `SELECT ... FOR UPDATE` on the workspace's owner rows inside both guards. | models.go ChangeMemberRole/RemoveMember; existing last-owner tests still pass |
| SEC-013 | low | **fixed in place** (fault test caught it) | Write handlers collapsed every `WorkspaceRole` error into 403 "not a member" — a DB outage would report an authorization failure. Now ErrNotFound → 403, other errors → 500 `internal`. Caught by the fault-matrix test (table renamed → expected 500, got 403). | api.go write handlers + TestTenancyFailureBranches |
| SEC-014 | low | noted | Email enumeration via `AddMember` 404 ("No signed-up user has that email"): the surface requires an existing membership, so only already-trusted workspace members can probe. Acceptable for V1; revisit with invites (OQ13). | models.go AddMember |
| SEC-015 | info | noted | Project name unbounded length; DB text column tolerates it. A cap arrives with the API-keys plan (project names surface in key metadata). | models.go CreateProject |

## Verified clean (no boundary + principal + result = no finding)

- Tenant isolation: every store query carries `workspace_id = $1`; member routes resolve the CALLER's role in the ADDRESSED workspace before any data access; non-members get 403 with no workspace-existence signal; the fault-matrix test also proves the removed member loses access immediately.
- Privilege escalation: role grant of `owner` is owner-only (route guard) and provisioning-only (store guard); Admin cannot touch Owner rows; last-owner protection is transactional now (SEC-012).
- CSRF: every state-changing route (logout, members POST/PATCH/DELETE, projects POST) wraps `RequireCSRF`; the middleware compares against the server-side session row, constant-time.
- SQL: all queries parameterized (pgx).
- Envelope: 401/403/404/409/500 map per CONTRACT.md; the 409 validation message does not leak user identities.

## Debt

- DEBT-007 discharged this plan (status = done in place; the TOML diff is the record).
- SEC-012/SEC-013 fixed with tests — no rows owed. No blocking rows created.

## Coverage note

tenancy 81.5% (per-package total with integration tests incl. the fault matrix). CI suites loop already names `tenancy` — the gate enforces >= 80% on every push once this commit lands.
