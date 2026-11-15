---
phase: 02-auth-tenancy-keys
plan: 02
status: unified
autonomous: true
date: 2026-11-16
---

# Plan 02-02 Summary: tenancy models/migrations + member/role APIs

## What was built

- **Migration 0002**: workspaces, memberships (UNIQUE(workspace_id,user_id), five-role CHECK), projects (UNIQUE(workspace_id,name)); `users.legacy_role` dropped.
- **`internal/tenancy`**: TenantStore (ProvisionSignup in one transaction — default workspace + Owner membership + "default" project, idempotent on re-login; ListWorkspaces with per-workspace roles; WorkspaceRole; AnyAdminRole reserved-per-OQ18; member CRUD with last-owner + owner-row guards; project CRUD) and Mount with member/role/project routes.
- **Signup auto-provisioning** (CUJ1): the OIDC callback calls an injected `Provision` func (auth stays dependency-free of tenancy).
- **Authz refactor**: `FromSession`'s legacy read deleted; `Mount(mux, RoleResolver)`; the admin-plane resolver is any-admin/owner via `AnyAdminRole`.
- **DEBT-007 discharged**: `RequireCSRF` wraps logout + every member/role/project write (SEC-007 fixed; SEC-012 owner-lock race and SEC-013 error-class collapse fixed in the same pass, with tests).

## Task status

| Task | Result |
|------|--------|
| 1: migration 0002 + store + provisioning | done |
| 2: provisioning wiring + authz refactor + CSRF everywhere | done |
| 3: routes + integration tests | done |
| 4: security review + DEBT-007 discharge | done (SECURITY-REVIEW-02-02.md) |

## Verification (bare commands)

- `go build ./...`, `go vet ./...` exit 0; `legacy_role` reads gone from the codebase
- Sequential per-package runs (CI-style): auth 81.0%, authz 100.0%, tenancy **81.5%** — all >= 80
- Route-level integration tests: provisioning idempotent; owner adds developer; unknown email 404; CSRF-missing 403 on every write; developer denied member-list; last-owner demotion 409; sole-owner removal 409 + re-promote path; removed member loses access immediately; duplicate project 409; fault matrix (tables renamed) → 500 envelopes with request_id
- Negative control honored: DEBT-007's check failed before the wiring, passes after

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 migration + provisioning | met |
| AC-2 member/role/project APIs role-gated + CSRF | met |
| AC-3 workspace-scoped authz replaces legacy_role | met |
| AC-4 tenancy coverage gate active | met (81.5%) |
| AC-5 security review + DEBT-007 discharge | met |

## Decisions

No new D-rows. Two security fixes were made in-plan rather than filed (SEC-012 owner-lock, SEC-013 error-class collapse) — both discovered by tests, both test-verified.

## Deviations (auto-fixed, verified)

- `internal/tenancy/api.go` grew beyond the plan sketch (full route set with per-route guards) — within the plan's own file list.
- Shared-database parallel-package collision discovered: per-package TRUNCATE CASCADE wiped other packages' fixtures mid-run. Local verification now mirrors the CI loop (sequential per-package runs); recorded as learning L-012.
- The fault matrix caught SEC-013 (write handlers collapsed all WorkspaceRole errors into 403): fixed to ErrNotFound → 403, others → 500, per the map-the-whole-integrity-class rule.

## Deferred Items

Generated view of `.paul/DEBT.toml`: DEBT-001 (operator assets, waiting) · DEBT-002 (L-002 experiment, waiting). No new rows; SEC-012/013/014/015 fixed or noted in SECURITY-REVIEW-02-02.md (014/015 are low/info with named revisit triggers).

## Reflect and RSI

- reflect: two candidate findings filed. L-011 (sub-gate coverage: cover fault branches with REAL faults — the table-rename matrix caught a genuine error-mapping defect the happy-path tests missed). L-012 (Go test packages parallelize against a shared DB: per-package CASCADE cleanup races other packages; mirror the CI loop or scope cleanups). cstack-reflect run at APPLY.
- rsi: no new candidates; DEBT-002 still pending its design-build trigger.

## Close-out counts

rules: +0 · decisions: +0 · learnings: +2 added (L-011, L-012), 0 bumped, 0 promoted · debt: +0 added, 1 discharged (DEBT-007)

## Open risk

- OQ18 (admin scope) provisional any-admin check — reserved, unchanged.
- The last-owner guard now locks owner rows; concurrent-transaction behavior verified only by logic review + sequential tests, not a genuine race test (a race harness arrives with the billing idempotency suite pattern in Phase 3).

## Next-phase readiness

Plan 02-03 (API keys + activation events + isolation tests) can start: projects exist for keys to attach to, authz + CSRF patterns are established, and the CI gate covers the tenancy package.
