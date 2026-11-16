---
phase: 03-billing
plan: 03
status: unified
autonomous: true
date: 2026-11-16
---

# Plan 03-03 Summary: reconcile cron + admin queue + AuditEvent routes

## What was built

- **Migration 0005**: `invoices.payment_intent_id` UNIQUE (idempotent issuance).
- **`internal/billing/reconcile.go`**: SweepExpired (P3 batch over pending-intents-past-expiry, calling the machine per intent — never direct writes), ListReconcileQueue (needs_reconciliation intents oldest-first + unmatched transactions with NULL workspace), CreateInvoiceForIntent (paid-only, idempotent via the unique constraint), InvoiceForIntent.
- **`internal/billing/admin.go`**: `GET /v1/admin/reconcile-queue` (admin plane), `POST /v1/admin/payments/{id}/resolve` (CSRF + admin; action=paid → P8 with the acting admin's AuditEvent + grant + S8 + invoice issuance; refund actions → 403 forbidden naming the OQ9 reservation; CAS conflict → 409; unknown intent → 404 via the new existence check in AdminResolvePaid), `GET /v1/admin/payments/{id}/invoice`.
- **Wiring**: the AnyAdminRole resolver is shared between authz.Mount (/v1/admin/ping) and billing.MountAdmin.

## Verification (bare commands)

- Sequential count=1: all 8 billing tests green; **billing 80.5%** (gate >= 80)
- Route-level asserts: sweep P3 batch; queue 200/403/401; resolve paid 200 (P8 + grant + audit with actor + invoice once); refund 403 naming OQ9; missing CSRF 403; second resolve 409 (CAS); unknown intent 404; unknown provider route 404; non-JSON webhook acked false

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 expiry sweep + reconcile queue | met |
| AC-2 admin routes audit-mandatory + refund reserved | met |
| AC-3 review record | met (SECURITY-REVIEW-03-03.md) |

## Decisions

No new D-rows. In-plan rulings: unknown-intent resolve 404 (existence check before CAS — the test caught the 409 conflation); unmatched queue items carry an empty workspace (the table has none, by definition).

## Deviations (auto-fixed, verified)

- Unmatched queue query fixed: unmatched_transactions has no workspace_id column (the test's 500 caught it).
- AdminResolvePaid gained the existence check (the test's 409-on-unknown caught the conflation).
- admin_test.go rewritten after a malformed draft (the Write tool emitted a mangled multi-return fixture — deleted and rewritten; recorded as a repeat of the L-007 class).
- Invoice/membership test JSON tags: the anonymous struct without an `invoice_number` tag silently unmarshalled empty (underscore keys don't case-fold) — the compare assertion caught it.

## Deferred Items

Generated view of `.paul/DEBT.toml`: DEBT-001 (operator assets) · DEBT-002 (L-002 experiment) · DEBT-008 (done — 03-02 discharged it).

## Reflect and RSI

- reflect: no new candidate rows — the loop's two lessons (L-011 fault matrix, L-012 shared-DB sequencing) were applied directly this loop and held. cstack-reflect run at APPLY.
- rsi: no new candidates; DEBT-002 still pending.

## Close-out counts

rules: +0 · decisions: +0 · learnings: +0 added · debt: +0 added, 0 discharged

## Open risk

- The reconcile sweep's provider-window re-check (late payments the webhook missed) needs the real SePay API — 03-04's sandbox E2E exercises the live shape.

## Next-phase readiness

Plan 03-04 (idempotency suite + sandbox payment E2E) completes Phase 3: the machines, webhook, reconcile, and admin queue are its subjects.
