# RISK-CLOSURE: R1–R7 (design-review risks)

Plan: 06-03 (task contract-closure + owner-files + risk-closure).
Source: `.paul/design/reviews/pricehub/consolidated_review_report.md:15-21`.
Each risk is retired with evidence; none is closed with a promise.

## R1 — Corrupted architecture diagram: CLOSED

Redrawn as `docs/architecture.md` (mermaid, 2026-11-18). The four defects the
reviewers named are fixed by construction:

- reconcile cron drawn in the SePay box → SweepExpired is now an **in-process
  goroutine in `go-core/cmd/core`** (wired in 06-03, `RECONCILE_INTERVAL`
  5-15 min, clamped in `internal/config/config.go`); the diagram shows it
  inside core, fed by the billing machine, not by SePay.
- dashboard→UsageCounter arrow → usage counters are core-internal
  (`internal/usage/counter.go` on the request path, durable in Postgres); the
  dashboard is a reader, and no such arrow exists.
- status page floating → `/v1/status` reads the RAM quote cache + route state
  inside core (`internal/quotes`, `internal/ingest/routes.go`); diagram pins
  its data path.
- alert bot placed both in-core and sidecar → resolved: **sidecar
  `go-core/cmd/alertbot`**, own container in
  `ops/compose/docker-compose.prod.yml` (06-01). Diagram shows one placement.

## R2 — Contract-closure claims without in-document definitions: CLOSED (superseded by CONTRACT.md)

The review targeted a spec that described closure it did not have and noted
"CONTRACT.md doesn't exist yet". `CONTRACT.md` now exists at repo root and is
CI-gated (`.github/workflows/ci.yml:25-34`: frozen marker, ≥16 `## N`
sections, no em dash). The claims are now defined in-document:

- "closed transition tables" → §9 Transition tables (:126), machines closed,
  terminal `refunded`/`expired`/`cancelled`.
- "one slow-consumer behavior" → §6 SSE (:78, slow-consumer saturation 60s,
  `event:error`).
- "401/403 body fixed" → §2 error envelope (:18) + §3 codes (:39); admin
  plane 401-vs-403 semantics asserted in `internal/authz/roles_test.go:65-109`.
- "status unified" → §7 status schema (:96).
- `degraded`/`unavailable` enums → §16 notes Phase-0-reserved inputs (:262),
  marked as such rather than claimed closed.

## R3 — ~15 missing owner files: CLOSED (inventory)

Every owner file the review demanded now exists, or its absence is a recorded
decision:

| Owner file demanded | Where it lives |
|---|---|
| Entitlement middleware | `go-core/internal/entitlement/middleware.go` (+test) |
| Rate limiter | `go-core/internal/ratelimit/limiter.go` |
| Subscription machine | `go-core/internal/billing/machine.go` |
| Expiry cron / reconcile runtime | `go-core/internal/billing/reconcile.go`, wired as in-process goroutine in `go-core/cmd/core` (06-03 decision; not a compose service) |
| Entitlement grant/revoke | `billing/machine.go` (sole production INSERT, `RecordPaymentEventAndMarkPaid`) |
| Billing HTTP handlers | `go-core/internal/billing/{intent,plans,sepay,admin}.go` |
| Usage HTTP handlers | `go-core/internal/usage/counter.go` + marketdata request path |
| Members/roles APIs | `go-core/internal/tenancy/api.go` (`Mount`: GET/POST/PATCH/DELETE `/v1/workspaces/{wsID}/members`, staff-gated) |
| Session storage | `go-core/internal/auth/` (csrf.go, jwt.go, oidc.go, sessions) + migrations 0001 |
| Logging pipeline | `go-core/internal/alerting/` + cmd/alertbot (06-01) |
| Canary | `ops/compose/docker-compose.canary.yml` + `.github/workflows/deploy.yml` (06-02) |
| Collector-sim | `go-core/internal/billing/e2e_sandbox.go` (+test; build-tagged so CI never depends on SePay) |
| E2E harness | `e2e_sandbox.go` + `scripts/dev.sh test e2e` (playwright) + dashboard tests |
| Design-tokens generator | `dashboard/scripts/gen-tokens.mjs` + `verify-tokens.mjs` + `dashboard/src/app/tokens.css` |
| Route/failover processing | `go-core/internal/ingest/routes.go` + marketdata/sse |
| Email sender | Deferred by decision (`.paul/DECISIONS.md:29`, OQ13 parked) — Phase 2 scope, not a missing file |

## R4 — Dashboard auth contradiction: CLOSED (decided)

Dashboard is built on the **session plane** (Phase 5, T3 auth done —
`05-01-SUMMARY.md`); the API-key plane serves programmatic clients only. The
playground is bound to OQ17 as resolved in D-004 (session-minted token
placeholder, `05-02-SUMMARY.md:22` AC-3; six states render, contracted 429 /
bounded-session message). Outstanding cosmetic follow-up (`replaceChildren()`,
`05-04-SUMMARY.md:93`) is tracked as plan debt, not an open risk.

## R5 — No build gate with an exit code for the rendered surface: CLOSED (Phase 5)

The gate exists and ran: `05-02-SUMMARY.md:16` — build PASS, lint 21/21,
emoji OK, tokens PASS, unit 48/48, smoke 5 passed. Generator + gate are the
named files `dashboard/scripts/gen-tokens.mjs` / `verify-tokens.mjs`.

## R6 — Keep each phase buildable: CLOSED (standing rule)

ROADMAP partitions work into phases with per-phase exit verification; 06-03
kept `go build ./...` green at every verify step (see `06-03-SUMMARY.md`).

## R7 — Gate 0 underspecified: CLOSED (Phase 0)

Instrument fix landed in Phase 0 per ROADMAP ("instrument fixed in Phase 0,
plan 00-01"); artifacts: `.paul/phases/00-gates-demand-landing/00-02-SUMMARY.md`
(+ A11Y-AUDIT.md, SECURITY-REVIEW.md, reflect-digest-phase0.md).
