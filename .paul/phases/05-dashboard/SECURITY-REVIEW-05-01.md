# Security review: 05-01 auth surface (login, consent, session, middleware, logout)

Date: 2026-11-18
Scope: dashboard auth flow + backend consent routes (plan 05-01, task 3 + task 4 client).
Reviewed files: dashboard/src/middleware.ts, dashboard/src/lib/session.ts, dashboard/src/app/(auth)/**, dashboard/src/app/logout/route.ts, dashboard/next.config.mjs, go-core/internal/tenancy/consent.go, go-core/internal/tenancy/api.go (consent routes), go-core/migrations/0008_user_consent.*.sql.

Method: manual review against OWASP Top 10 + CONTRACT.md envelope + project rulings (D-015..D-021). Rendered-page gates (axe/verify_states) deferred per D-016 (no browser available in this pass).

## Findings

### Medium (no blocking debt row; fixed in this pass where surgical)

- **M1: Middleware consent fetch had no timeout.** A slow core-api could hang the middleware and DoS the dashboard. Fixed: added AbortSignal.timeout(5000). (dashboard/src/middleware.ts)
- **M2: CORE_API_URL defaults to http://127.0.0.1:8080 when unset.** In production with the env var missing, auth silently breaks (login 404s on the rewrite). Not a data exposure, but a high-availability risk. Mitigation recommended: fail fast at build/runtime when NODE_ENV=production and CORE_API_URL is unset. Not fixed in this pass (config change); tracked as a note for phase 05 exit / deploy checklist. Not a blocking debt row.

### Low

- **L1: Logout redirect hardcoded "http://localhost:3000".** Fixed: now uses request.url as the base. (dashboard/src/app/logout/route.ts)
- **L2: (auth)/consent/page.tsx calls core-api directly from the browser with credentials: include.** Depends on CORS configuration on core-api; if misconfigured, consent fails. The login form uses a server action (better). Consolidate to a single server-action path in a later plan. Not fixed.
- **L3: session.ts exports sessionCookieDefaults that are unused (cookies are set by core-api).** Dead code; harmless. Remove in a cleanup pass.
- **L4: CSRF token handling in logout sends an empty X-CSRF-Token when ph_csrf is missing.** core-api RequireCSRF rejects (fail closed). Acceptable.

### Info

- **I1: Terms/privacy copy is provisional (DEBT-018 pending).** Compliance gap tracked under DEBT-018.
- **I2: Consent version is a server constant (tenancy.TOSVersion).** Client cannot dictate the accepted version. Good.
- **I3: Middleware fails closed on consent API error (redirects to /login).** Correct posture.
- **I4: No client-side rate limiting on proxied consent POST; core-api enforces CONTRACT.md section 5 limits.** Acceptable.

## Blocking findings

None. No Critical or High findings. No blocking debt rows required for phase 05 exit on security grounds.

## Gate checklist (for the real database pass)

- [ ] Migration 0008 applied to a real Postgres; users table has accepted_tos_version/accepted_tos_at.
- [ ] GET /v1/me/consent returns accepted:false for a pre-flow user; POST records TOSVersion + timestamp.
- [ ] Cookie flags verified over HTTPS: Secure, HttpOnly, SameSite=Lax.
- [ ] IME composition test (Vietnamese Telex) does not submit on Enter mid-composition.
- [ ] Logged-out request to a protected (app) route redirects to /login.
- [ ] axe audit on /login and /consent (browser required, deferred).

## Verdict

PASS for 05-01 scope. Two Medium items (M1 fixed, M2 noted), four Low, four Info. No blocking debt rows. Rendered-page gates (axe/verify_states) remain deferred to a later pass per D-016.
