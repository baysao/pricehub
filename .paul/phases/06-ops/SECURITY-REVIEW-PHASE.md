# SECURITY-REVIEW-PHASE: Phase 6 exit review

Plan: `.paul/phases/06-ops/06-03-PLAN.md` (phase-exit task). Format follows the
`.paul/phases/03-billing/SECURITY-REVIEW-03-01.md` precedent. Scope: the Phase 6
surface — deployment images and compose hardening (06-01/06-02/06-03 diff),
alert sidecar, canary pipeline, reconcile wiring, plus the exit assertions that
changed in 06-03. Phase 3 (billing) and Phase 5 (dashboard) surfaces were
reviewed at their own exits; this is the delta review.

## Findings

| ID | Sev | Status | Finding | Evidence |
|---|---|---|---|---|
| SEC-024 | Low | Accepted | Base images tag-pinned, not digest-pinned (`golang:1.25-alpine`, `alpine:3.20`, `python:3.12-alpine`, `node:22-alpine`). Tag drift on Docker Hub could substitute content. Acceptable for v0.1 sandbox; digest pinning is a hardening follow-up, not a phase blocker. | `go-core/Dockerfile`, `dashboard/Dockerfile`, `collector-sim/Dockerfile` |
| SEC-025 | Info | Closed | `.dockerignore` excludes `.git`, `.env`, `.env.*`, `.paul`, `ops`, `docs` from the root build context — no secrets or internal docs can enter image layers or build cache. Verified: `.dockerignore:8-18`. | `.dockerignore` |
| SEC-026 | Info | Closed | Runtime containers run as non-root: `core` uid 10001 (`go-core/Dockerfile:10`), `collector` uid 10001 (`collector-sim/Dockerfile:9`), `node` uid 1000 (`dashboard/Dockerfile:16`). No privileged mounts, no host sockets in either compose file. | Dockerfiles, `docker-compose.yml`, `ops/compose/docker-compose.prod.yml` |
| SEC-027 | Info | Closed | Secret hygiene in compose: prod compose carries no literals — secrets arrive via `env_file: .env.prod` (gitignored, outside repo); dev compose uses documented dev-only placeholders (`POSTGRES_PASSWORD: pricehub-dev-only`, `docker-compose.yml:22`) and `${VAR:-}` expansion for optional profiles. `.env.example` contains dev-only placeholder values only. | `ops/compose/docker-compose.prod.yml:2`, `docker-compose.yml:22,73,85`, `.env.example` |
| SEC-028 | Info | Closed | Reconcile sweep wiring (06-03, DEBT-011) adds no network surface: in-process goroutine, `time.NewTicker`, each sweep bounded by a 2-minute context timeout; errors are logged and the loop continues (transient DB outage cannot crash core or leak goroutines). Cadence clamped 5-15 min, 0 disables. | `go-core/cmd/core/main.go`, `go-core/internal/config/config.go` |
| SEC-029 | Info | Closed | Migration `0009_operator_staff.up.sql` `user_id TEXT→UUID` tightens integrity: operator-staff rows now type-correctly reference `users(id) UUID` (`migrations/0001_users_sessions.up.sql:6`). No data loss risk on fresh DBs; TEXT column had no production rows. | `go-core/migrations/0009_operator_staff.up.sql` |
| SEC-031 | Low | Closed | Backup dumps contain user PII (`google_sub`, `email`) but `backup.ps1` writes `ph-backup-*.sql` into the tracked `ops/backup/` dir with no `.gitignore` pattern — one accidental `git add -A` commits PII dumps. Fixed: `ph-backup-*.sql` added to `.gitignore`. No dump file exists yet. | `.gitignore` (tail), `ops/backup/backup.ps1:5,16` |
| SEC-030 | Info | Closed | 06-03 test-assertion corrections are not gate-weakening: (a) admin dev-queue expectation 403→401 matches OQ18 behavior shipped in `0bf2c68` — `RequireRole` maps any resolver error to the 401 envelope, denial does not leak role info (`internal/authz/roles.go:58-75`, `roles_test.go:65-109`); (b) `storage/policy_test.go` allowlist adds `operator_staff` (roster: emails/user ids, no payloads) — the payload-absence invariant itself is unchanged and passing. | `go-core/internal/billing/admin_test.go:179-185`, `go-core/internal/storage/policy_test.go:17-18`, `.paul/phases/06-ops/13-ACCEPTANCE.md` |

No High or Medium findings in the Phase 6 delta.

## Verified clean

- **Static, minimal runtime image**: `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"` → static `/core` on `alpine:3.20`; toolchain stays in the build stage (`go-core/Dockerfile`).
- **Dashboard multi-stage**: build stage discarded; runtime copies only package.json, next.config.mjs, node_modules (pruned `--omit=dev`), `.next`. Dependencies lockfile-pinned via `npm ci` (`dashboard/Dockerfile`).
- **Collector**: installs from local source only (`pip install .` from build context), no remote fetch at build time (`collector-sim/Dockerfile`).
- **Prod compose exposure**: core and dashboard publish no ports ("no public ports: caddy fronts it on the docker network", `ops/compose/docker-compose.prod.yml:35`); alert-bot sidecar reads `TELEGRAM_BOT_TOKEN`/`TELEGRAM_CHAT_ID` from the same env file, no inline token (`:74`).
- **Backup mount**: prod postgres mounts `../../ops/backup:/backup` (06-01) — dump path is a mounted volume, not an image layer.
- **Canary**: deploy workflow builds → smoke-tests canary on `127.0.0.1:8081` against the external prod volume → promotes; security job (govulncheck + npm audit + gitleaks) wired in `ci.yml` (06-02).
- **Known vuln posture** (06-02 scan results, `A11Y-REPORT.md:39-43`): govulncheck 11 remaining, all Go 1.27.0 stdlib (patched by toolchain, allowlisted with rationale); npm audit high: collector 0, dashboard 0; gitleaks on push/PR.

## Debt rows

None added. Existing rows referenced by this review: DEBT-011 (reconcile sweep —
discharged this phase, see debt gate), DEBT-029 (backup/restore drill — blocked
on engine at 06-01; engine now healthy, drill queued as the phase-6 exit
follow-up), DEBT-009 (OIDC env-dependent login console error — verified at
sandbox E2E, not before).

## Coverage note

Reviewed: all three Dockerfiles, both compose files, `.dockerignore`,
`.env.example`, reconcile wiring (`config.go`, `cmd/core/main.go`), migration
0009, the two 06-03 test-assertion files. Not re-reviewed here (covered at
their own phase exits): billing handlers and webhook flow (Phase 3,
SEC-001..020), dashboard auth/session surface (Phase 5), alertbot/canary code
(06-01/06-02 intra-plan reviews). Coverage of the delta is 100% of the Phase 6
diff.

Phase-exit re-check (guidance pass, 2026-11-18): alertbot `main.go`,
`alerting.go`, `ci.yml`, `deploy.yml`, `backup.ps1` re-read in-thread — no new
High/Medium; deploy notes (runner-ephemeral SSH key without cleanup,
collaborator-scoped `${{ github.ref_name }}` interpolation, TOFU
`StrictHostKeyChecking=accept-new`) recorded as informational. Validators for
the full-audit JSON path are unavailable on Windows; findings stand on source
evidence quoted here.
