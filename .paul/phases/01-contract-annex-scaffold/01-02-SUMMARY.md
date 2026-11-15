---
phase: 01-contract-annex-scaffold
plan: 02
status: unified
autonomous: true
date: 2026-11-16
---

# Plan 01-02 Summary: repo scaffold — compose + CI, green from first commit

## What was built

- **`.gitignore`**: node_modules/dist/build, .env*, collector/venv, MT5 terminal dirs, coverage/test artifacts; `.paul/`, `.taste-skill/`, `design-tokens.json`, `gate0/` explicitly kept tracked (spec line 269).
- **`docker-compose.yml`** (dev): postgres:16-alpine (healthcheck, named volume, dev-only bootstrap credential as the sole literal), core-api (8080, depends_on healthy), dashboard (3000), collector-sim (CORE_INGEST_URL), webhook-tunnel under profile `tunnel`.
- **`ops/compose/docker-compose.prod.yml`**: postgres (volume + `../../ops/backup` mount, `env_file` with `required: false`), core-api/dashboard (no public ports), caddy (80/443, Caddyfile bind mount, data volumes), alert-bot sidecar under profile `alerts` (Phase 6 wiring).
- **`ops/caddy/Caddyfile`**: TLS site block; `/api/*` → core-api:8080, everything else → dashboard:3000; internal/admin planes not exposed.
- **Stub Dockerfiles** (go-core/dashboard/collector-sim): each `# scaffold stub - replaced in Phase 2+`, zero business logic; `kiri compose build` green with all three.
- **`.github/workflows/ci.yml`**: 6 jobs — compose-validate + docs-gate (always on: CONTRACT.md frozen-header/section-count/em-dash/WS-appendix checks), go-core (build/vet/golangci-lint) and suites (storage-policy + idempotency packages' tests with the >= 80% coverage gate on billing/auth/entitlement/authz) guarded on `go-core/go.mod`, collector (ruff/pytest) guarded on `pyproject.toml`, dashboard (npm ci/tsc/eslint/next build) guarded on `package.json`.

## Task status

| Task | Result |
|------|--------|
| 1: scaffold files + stubs | done |
| 2: CI workflow with wired suites | done |

## Qualify results (bare commands)

- `kiri compose -f docker-compose.yml config -q` and `kiri compose -f ops/compose/docker-compose.prod.yml config -q`: both exit 0 (AC-2).
- `kiri compose build`: pricehub-core-api, pricehub-dashboard, pricehub-collector-sim all Built (AC-4 build half); exactly 3 `scaffold stub` markers.
- `ci.yml` parses; jobs `['compose-validate','docs-gate','go-core','suites','collector','dashboard']`; 4 `hashFiles` guards confirmed present (AC-3); guards skip today because go.mod/pyproject/package.json do not exist.
- docs-gate script run locally: PASS (AC-4 CI half, unguarded jobs).
- gitignore matrix: 4 patterns ignored, 4 evidence paths tracked (AC-1).

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 gitignore per spec, evidence intact | met |
| AC-2 both compose files valid + complete | met |
| AC-3 CI complete and wired | met |
| AC-4 green from first commit | met locally (see open risk: CI's real run awaits first push) |

## Decisions

D-010 (container interface = kiri locally, docker = fallback + CI runners) — owner directive mid-run, recorded in DECISIONS.md + STATE table.

## Deviations (auto-fixed, verified)

- Plan verify commands say `docker compose`; local execution used `kiri compose` per D-010 (recorded deviation, not a plan rewrite).
- `${NGROK_AUTHTOKEN:?}` would have failed `compose config` in CI where no .env exists: relaxed to `:-` with a comment. Prod `env_file: .env.prod` made `required: false` for the same reason (compose 2.24+ syntax); real envs land with deploy.
- Probe dirs created by the gitignore test (node_modules/x, collector/venv, MT5_data, dist) were removed after the check.

## Deferred Items

Generated view of `.paul/DEBT.toml`: DEBT-001 (operator assets, waiting) + DEBT-002 (L-002 experiment, waiting). No new rows; the CI-actually-runs gap is the push action below, not a debt row (it discharges by the operator's push, which the git remote records).

## Open risk

**CI has never executed**: origin exists but this state has not been pushed (outward-facing action left to the operator per the loop boundary). Local verification covered every unguarded job's command and the guard logic; the first push is the moment GitHub runs the workflow. Docs-gate + compose-validate are expected green; the guarded jobs are expected to skip.

## Reflect and RSI

- reflect: one candidate finding filed. L-008: compose files that must validate in CI without env files use `required: false` env_file entries and `:-` interpolation defaults, never `:?` (any service, profiled or not, participates in `compose config`). cstack-reflect pass run at APPLY; D-010 recorded as the kiri directive's encoding (no duplicate learning row).
- rsi: no new candidates; DEBT-002 still pending its design-build trigger.

## Close-out counts

rules: +0 · decisions: +1 (D-010) · learnings: +1 added (L-008), 0 bumped, 0 promoted · debt: +0 added, 0 discharged

## Next-phase readiness

Phase 1 plan list complete (2/2 unified). The repo scaffold is committed and CI-green-by-design. Phase 2 (auth/tenancy/API keys) plans against a buildable scaffold; the go-core module lands in 02-01 and the go-core/suites CI jobs activate automatically via their guards.
