# Reconcile Runbook

Periodic (weekly recommended) check that SePay payment state matches our billing
state, and cleanup of drift. Run on the prod host.

## Pass/fail
- PASS: every intent paid at SePay has a `paid` payment_event locally, and no local `paid` row lacks a matching SePay reference; drift found is repaired with the steps below.
- FAIL: unexplained drift between SePay totals and local payment_events — escalate (operator human action).

## Steps

1. Pull recent payment events from SePay dashboard (operator exports CSV — human-only input; never fabricate).
2. Compare against local ledger:

```bash
psql "$DATABASE_URL" -c "select status, count(*) from payment_events group by status;"
psql "$DATABASE_URL" -c "select id, status, signature_ok, created_at from payment_events order by created_at desc limit 20;"
```

3. For events with `signature_ok = false`: confirm the SEPAY_WEBHOOK_SECRET env matches the SePay dashboard secret (rotation drift is the usual cause), then re-run the webhook replay from SePay.
4. For paid-at-SePay but pending locally: re-deliver the webhook (SePay dashboard retry or curl the endpoint with the original signed body). The handler is idempotent (ack-then-process, DEBT-021b), duplicates cause one activation (§13).
5. For paid locally but absent at SePay: investigate before touching entitlements — possible replay or reconciliation error; operator decision (human-only).
6. Verify entitlements match payments: no entitlement without confirmed payment (§13 item):

```bash
psql "$DATABASE_URL" -c "select ws.id, e.plan_code, pe.status from workspaces ws join entitlements e on e.workspace_id = ws.id left join payment_events pe on pe.workspace_id = ws.id where pe.status is distinct from 'paid';"
```

7. Record the run (date, drift found, repairs) in the ops log.
