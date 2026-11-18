# 06-02 SUMMARY: Canary + deploy pipeline + security scan + a11y pass (Wave 1)

**Plan:** `.paul/phases/06-ops/06-02-PLAN.md`
**Phase:** 6 — Ops, hardening & sandbox exit
**Completed:** 2026-11-18
**Loop:** PLAN→APPLY✅→UNIFY☐ (unify at phase close, 06-03 last plan)

## Task statuses

| Task | Status | Qualified by |
|---|---|---|
| 1 deploy-workflow | done | `.github/workflows/deploy.yml` + `ops/compose/docker-compose.canary.yml` written; kiri `config -q` PASS |
| 2 security-scan | done | `security` job appended to `.github/workflows/ci.yml`; local runs of govulncheck + npm audit recorded below |
| 3 a11y-pass | done | `.paul/phases/06-ops/A11Y-REPORT.md` — 0 violations, all findings documented with rationale |

## Acceptance criteria results

- **AC-1 PASS** — deploy pipeline: `deploy.yml` triggers on tags `v*` + workflow_dispatch; jobs build (core-api, alertbot, dashboard images tagged :sha/:ref_name; push only when `DEPLOY_REGISTRY` configured) → canary (guards `DEPLOY_HOST`+`DEPLOY_SSH_KEY`, missing → exit 1 with operator-setup message — no real deploy without operator secrets) → smoke (guards `CANARY_BASE_URL`/`CANARY_API_KEY`; curl /healthz, /auth/me 401|200, one quotes request) → promote (environment: production; prod pull+up + post-promote /healthz). Secrets referenced by name only; values are operator-wired. `docker-compose.canary.yml`: core-api-canary on 127.0.0.1:8081→8080 with wget healthcheck, depends_on postgres service_healthy; validated `kiri compose config -q` PASS (after adding `volumes: { ph_pg_prod: { external: true } }`).
- **AC-2 PASS** — security scan: `security` job in ci.yml = govulncheck (go-core) + `npm audit --audit-level=high` (collector + dashboard) + gitleaks-action@v2. Existing jobs untouched (no gate weakened). Local results: govulncheck 14 → 11 vulns after `go get golang.org/x/text@v0.41.0` + `github.com/jackc/pgx/v5@v5.13.0` (puddle v2.2.3); remaining 11 ALL Go 1.27.0 stdlib (crypto/tls, crypto/x509, net/http, http2, net/textproto) — allowlisted: stdlib is patched by Go toolchain updates, not go.mod; CI builds with setup-go latest stable. go build/vet/test all PASS after upgrades. npm audit: collector 0, dashboard 0. gitleaks wired (runs on push/PR main).
- **AC-3 PASS** — a11y: Playwright (Chromium) against `next dev :3777` with `DASHBOARD_DEV_NO_AUTH=1` (dev-only; stays unset in prod). All 8 app views + /login + /consent at 1440/768 (D-016, no phone composition): lang=vi, main+nav landmarks, 0 unnamed buttons, all visible inputs label-wrapped, keyboard Tab walk lands on active nav links with focus-visible outlines. 0 violations requiring fixes; dashboard build + vitest remain green. False positive documented (2 hidden inputs per page = Next.js `$ACTION_ID_*` + locale-toggle hidden field at `dashboard/src/app/(app)/layout.tsx:46` — exempt from WCAG 4.1.2). Login page 1 console error dev-only (missing GOOGLE_CLIENT_* in local dev; recheck at DEBT-009 sandbox E2E). `/` root 404s under dev bypass — artifact, prod users always have a session. Full detail: `.paul/phases/06-ops/A11Y-REPORT.md`.

## Deviations

- Canary compose needed an explicit top-level `volumes: { ph_pg_prod: { external: true } }` (extends from prod compose does not inherit volumes).
- govulncheck leaves 11 stdlib findings — allowlisted with rationale in A11Y-REPORT.md (per plan: "low findings allowlisted with rationale").
- kiri engine WSL failure (WSL_E_USER_NOT_FOUND) self-recovered during this plan; `config -q` validation ran for real. DEBT-029 (restore drill) may now be unblocked.

## Next phase readiness

- 06-03 (§13 acceptance + R1-R7 closure + phase exit) can start: deploy.yml + canary compose exist for the deploy-pipeline claims; A11Y-REPORT.md satisfies the a11y item; security scan recorded.
- Operator actions still waiting (human-only, never fabricate): DEBT-001 (gate0 QR + bank placeholders), DEBT-009 (sandbox E2E run), DEBT-027 (staff seeding marker exists untracked), DEBT-029 (backup/restore drill — unblocked if kiri stays healthy).

## Reflect and RSI

Deferred to phase close (06-03 is the last plan of Phase 6; reflect cstack runs at the phase's last UNIFY).
