# Phase 6 — §13 Acceptance Suite (06-03)

Every PLANNING.md §13 acceptance item mapped to a named, passing check. Suite run
2026-11-18 (06-03 acceptance-suite task) — full sequential per-package run
(L-012, shared `TEST_POSTGRES_DSN` = ph-test-pg, `-count=1`): **SUITE_FAIL=0**, all
internal packages ok. Boundary honored: no §13 item is marked green without a
named passing check below.

## §13 items → named checks

| # | §13 item | Named check (passing) | Result |
|---|---|---|---|
| 1 | No duplicate users per google sub | `go-core/internal/tenancy/integration_test.go` `TestProvisionSignupIdempotent` — user `sub-p1`: first provision `created=true`, re-login `created2=false`, exactly 1 workspace in DB | PASS |
| 2 | No entitlement without backend-confirmed payment | `go-core/internal/entitlement/middleware_test.go` `TestResolverCheck` case 2 — live subscription, **no grant** → `Verdict{Missing}` (also `Allows=false`, `View/ViewFrom=Missing`, :245-251); case 5 — revoked grant → `Missing` despite live window | PASS |
| 2b | Entitlement created only on confirmed payment | `go-core/internal/billing/idempotency_test.go` — live-entitlement count assertions: `duplicate` subtest :74-78 (exactly 1 after paid), `wrong amount` :168-170 (0 after mismatch), `webhook-vs-cron race` :227-229 (1 after paid, every iteration). Sole INSERT path: `go-core/internal/billing/machine.go:97` inside `RecordPaymentEventAndMarkPaid` (machine.go:142) — no direct grant path outside webhook/cron | PASS |
| 3 | Duplicate webhooks → exactly one activation (P13) | `go-core/internal/billing/idempotency_test.go` `TestIdempotencySuite` — `duplicate` (:45, one `payment_events` row per `provider_transaction_id`, 1 live entitlement), `replay` (:80, tampered same-tx delivery is a no-op), `webhook-vs-cron race` (:200). Mechanism: `payment_events.provider_transaction_id` UNIQUE | PASS |
| 4 | Revoked API keys fail instantly | `go-core/internal/apikeys/integration_test.go` `TestKeyLifecycle` (:80) — revoke → next request 401 | PASS |
| 5 | Market-data payloads absent from all durable stores | DB side: `go-core/internal/storage/policy_test.go` `TestStoragePolicy` — 20-table `controlPlaneTables` allowlist vs live schema, 127 columns audited, 0 payload columns (bid/ask/symbol books absent). Collector side: grep evidence below. Runner note: DB check needs `TEST_POSTGRES_DSN`, ran in the acceptance suite | PASS |
| 6 | `source_changed` on in-feed failover | `go-core/internal/sse/handler_test.go` `TStreamRouteChangeEndToEnd` — route change emits `source_changed` banner before next quote | PASS |
| 7 | No Bid/Ask mixing across symbols | `go-core/internal/marketdata/handlers_test.go` `TestQuotesLatest` (:194) + `TestQuotesLatestStructural` (:296) — per-symbol assertions (covered-by-construction: handlers key by symbol, no cross-route path) | PASS |
| 8 | Contract annex reviewed; every Phase 1 endpoint implements it | CONTRACT.md §9 machines P1-P13 exercised by the tests above (P13 = item 3, P2/P8 = item 2/2b); §10 admin routes implemented (`GET /v1/admin/reconcile-queue`, `POST /v1/admin/payments/{id}/resolve|refund`) and covered by `go-core/internal/billing/admin_test.go` `TestAdminReconcile` (:131; incl. OQ18 non-staff 401 envelope + CSRF 403) + `go-core/internal/authz/roles_test.go:65-109` (401/403 envelope shape); §14 partial-success `errors[]` `symbol_not_found` covered by marketdata handler tests. See contract-closure notes in 06-03-SUMMARY.md for the §11 wording caveats | PASS (with §11 caveat, noted) |

## Collector-side payload-absence evidence (item 5)

Grep over `collector/` (Python mt5api collector):

- Durable-write surface is one call: `collector/transport.py:137`
  `body = json.dumps(batch).encode("utf-8")` → HTTP POST to core ingest. No
  file/sqlite/csv/other persistence anywhere in the collector.
- `bid`/`ask` appear only in-memory: `collector/adapter.py:38-39` (tick struct)
  and `collector/poller.py:133-134` (decimal STRINGS in the outbound batch).
- Log lines (`poller.py:96`, `transport.py:217`, `main.py:149`) carry only
  `feed_id`, `batch_id`, accepted/rejected counts, generation, route reason
  codes — no quotes, no symbols books.

## Test-assertion corrections made this phase (not test loosening)

- `go-core/internal/billing/admin_test.go:179-185`: dev-role queue expectation
  403 → 401. Phase 5 (commit 0bf2c68, OQ18) changed `resolveAdmin` to the
  IsOperatorStaff gate; non-staff at the admin plane resolves to an error and
  `RequireRole` (`go-core/internal/authz/roles.go:58-75`) maps any resolver
  error to the 401 unauthenticated envelope — denial must not leak role info.
  The 403 assertion predated 0bf2c68 and had never run green since (integration
  test, needs DSN). Corrected to match CONTRACT envelope semantics.
- `go-core/internal/storage/policy_test.go:17-18`: added `operator_staff` to the
  control-plane allowlist — OQ18 roster table, emails/user ids only, no payloads
  (it otherwise rejects the new table the suite created in phase 5).
- `go-core/migrations/0009_operator_staff.up.sql`: `user_id TEXT` → `UUID` to
  match `users.id` (fresh-DB FK failure, SQLSTATE 42804). Schema bug fix, not a
  test change.

## Result

**All §13 items: PASS.** No gaps open. Acceptance-suite task complete.
