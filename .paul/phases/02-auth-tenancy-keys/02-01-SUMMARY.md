---
phase: 02-auth-tenancy-keys
plan: 01
status: unified
autonomous: true
date: 2026-11-16
---

# Plan 02-01 Summary: OIDC + sessions + authz (first real go-core code)

## What was built

- **Module skeleton**: `go-core/go.mod` (module pricehub/core; x/oauth2, pgx/v5, golang-migrate), `cmd/core/main.go` (config → pgx pool → embedded-migration runner → mux → serve), `internal/config` (all-missing-vars-at-once errors), `internal/health` (/healthz, /readyz with db ping + config completeness), `migrations/0001_users_sessions` (users keyed by google_sub + PROVISIONAL legacy_role documented for 02-02; revocable sessions), `internal/httpx` (the one CONTRACT.md envelope: request-id middleware, WriteJSON/WriteError with the §3 code vocabulary).
- **Auth**: `internal/auth/oidc.go` (login/callback/logout/me; signed 10-min state cookie; PKCE S256; manual RS256 ID-token verification against a cached JWKS — signature, exp, iss, aud, nonce, email_verified; user upsert keyed by google_sub), `session.go` (Postgres-backed, opaque 256-bit id, revoke/purge, Secure/HttpOnly/SameSite=Lax cookies), `csrf.go` (constant-time double-submit middleware), `jwt.go` (JWKS cache + VerifyIDToken).
- **Authz**: `internal/authz/roles.go` — five roles, four action groups, `Allowed` deny-by-default decision table, `RequireRole` middleware (401/403 envelopes, role attached to context), DB-backed `FromSession` resolver, wiring-proof `GET /v1/admin/ping`.
- **Tests**: 15 passing — JWT verification (happy/tampered/expired/aud/iss), state-cookie signature+expiry, PKCE params, full callback happy path through the mounted mux (user upsert keyed by sub, session cookies, /v1/me), email_verified rejection, nonce-mismatch + wrong-issuer rejections with generic messages, session lifecycle incl. revocation + expiry + purge, CSRF middleware 403/200, full authz decision table + separation + middleware envelopes.
- **CI**: suites job amended (postgres service container + TEST_POSTGRES_DSN + per-package coverage with totals); go-core/suites jobs now RUN on this commit.

## Verification (bare commands)

- `go build ./...`, `go vet ./...`: exit 0
- `go test` with DSN: auth **81.9%** coverage, authz **96.8%** — the CI gate logic verified with the same numbers
- Binary boots against dev postgres via the compose topology; migrations applied
- Negative controls: DEBT-007 check proven failing today (CSRF not wired yet), passing only when wired

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 skeleton compiles and serves | met |
| AC-2 OIDC verified claims | met (mock-issuer RS256/JWKS round trip; nonce/state/email_verified all enforced) |
| AC-3 sessions revocable, cookies hard, CSRF | met (integration-tested) |
| AC-4 authz server-side | met (decision table + separation + deny-by-default) |
| AC-5 security review clean or filed | met (SEC-007 → DEBT-007; SEC-008/009 fixed in-place; record at SECURITY-REVIEW.md) |

## Decisions

No new D-rows (store/library/migration decisions live in the plan Facts per ROADMAP's "made in-plan"; D-010 kiri governs all container ops — no docker usage this plan).

## Deviations (auto-fixed, verified)

- Additive files beyond the plan list, each required by mechanics: `internal/httpx/envelope.go` (the one envelope writer needs a home), `go-core/migrations.go` (`//go:embed` cannot reach parent dirs from cmd/core), `go-core/Dockerfile` replaced (the 01-02 stub could not run the real binary; AC-1 requires the image to build + boot; multi-stage build with the embedded migrations), `internal/auth/jwt.go` + `internal/authz/integration_test.go` (new files for the verification/coverage halves).
- CI suites job amended (01-02 boundary deviation, recorded): postgres service container + `TEST_POSTGRES_DSN` + per-package coverage totals. Without it, the ≥80% gate is unsatisfiable once store code exists (integration tests skip → coverage collapses). Guards untouched.
- The gate's original awk matched uncovered trailing functions instead of package totals; rewritten to `go test -cover` per-package totals.
- Test-postgres container was removed mid-run and restarted (one environmental failure, not a code defect).

## Deferred Items

Generated view of `.paul/DEBT.toml`: DEBT-001 (operator assets, waiting) · DEBT-002 (L-002 experiment, waiting) · DEBT-007 (SEC-007 CSRF wiring, waiting phase:02, needle-proven).

## Reflect and RSI

- reflect: two candidate findings filed. L-009 (`//go:embed` is package-relative: cross-directory assets need a shim package at the owner directory) and L-010 (a mock OAuth provider must ECHO the login's nonce; a hardcoded nonce makes the mismatch branch fail for the wrong reason and hides real defects). cstack-reflect run at APPLY; no instruction edits proposed.
- rsi: no new candidates; DEBT-002 still pending its design-build trigger.

## Close-out counts

rules: +0 · decisions: +0 · learnings: +2 added (L-009, L-010), 0 bumped, 0 promoted · debt: +1 added (DEBT-007), 0 discharged

## Open risk

- `legacy_role` is provisional (02-02 replaces it with memberships) — documented in the migration and code.
- The binary was boot-tested via tests + topology, not a long-running compose-up session; the full smoke (compose up + login against a REAL Google OAuth client) needs the operator's OAuth client credentials, which do not exist yet (they are operator-owned; no debt row needed — the boot check is part of 02-02's wiring).
