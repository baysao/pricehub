# Security review: auth surface (plan 02-01)

Guidance-mode review per D-008/config.md, run 2026-11-16 over the 02-01 diff (go-core auth/authz packages, entrypoint wiring, migrations). No findings.json written (guidance mode); every confirmed finding stands on quoted source evidence.

## Surface

Google OIDC login (Auth Code + PKCE S256), manual RS256 ID-token verification against Google JWKS (cached, mutex-guarded), Postgres-backed revocable sessions, double-submit CSRF middleware, five-role authz decision table, envelope responses.

## Findings

| ID | Sev | Status | Finding | Evidence |
|----|-----|--------|---------|----------|
| SEC-007 | medium | **debt row (DEBT-007, trigger phase:02)** | CSRF middleware exists (`internal/auth/csrf.go`) but is not yet wired to any state-changing route: `POST /v1/auth/logout` accepts a session cookie without the CSRF header (CSRF-logout annoyance vector), and 02-02's member/role writes must all wrap it. | `grep -q RequireCSRF go-core/internal/auth/oidc.go` fails today (needle proven absent) |
| SEC-008 | low | **fixed** | ID-token verification failure returned the upstream reason to the client (an iss/aud/exp probing oracle). Now: generic message server-side, detail to logs only. | oidc.go Callback: `slog.Warn` + constant message |
| SEC-009 | low | **fixed** | State and nonce compared with `!=` (non-constant-time) against attacker-controlled values. Now `hmac.Equal`. | oidc.go Callback |
| SEC-010 | info | noted | `aud` verified as a single string; Google emits one audience here, so fine for V1. Multi-aud audiences would need a contains-check. | jwt.go VerifyIDToken |
| SEC-011 | info | noted | JWKS refresh failure surfaces as a generic login failure; no pinning of the JWKS URL beyond https (Google CA chain). Acceptable. | jwt.go key() |

## Rejected (no boundary + principal + result)

- SQL injection: every query is pgx-parameterized; no string-built SQL anywhere in the diff.
- Session fixation: no pre-auth session exists; a fresh opaque id is minted only after full verification.
- Open redirect: the post-login redirect target is the hardcoded `/`; no user-controlled redirect parameter exists.
- Secret leakage: no token/credential values logged; config errors list missing var NAMES only.
- Timing: session-id lookup is a primary-key read (opaque 256-bit random); comparisons of secrets are constant-time (SEC-009 fixed).

## Debt rows written

- DEBT-007 (SEC-007): wire `RequireCSRF` onto logout + every 02-02 state-changing route; `kind = "tech"`, `trigger = "phase:02"`; check = the middleware is referenced by the auth route wiring (`grep RequireCSRF go-core/internal/auth/oidc.go`).

## Coverage note

auth 81.9%, authz 96.8% (per-package totals with integration tests against a real postgres; CI suites job runs the same gate with its service container).
