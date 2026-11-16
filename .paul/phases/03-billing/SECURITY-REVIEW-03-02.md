# Security review: SePay webhook surface (plan 03-02)

Guidance-mode review per D-008/config.md (money boundary), run 2026-11-16 over the 03-02 diff (sepay.go, config additions, webhook_amount_test.go, handler matrix tests).

## Findings

| ID | Sev | Status | Finding | Evidence |
|----|-----|--------|---------|----------|
| SEC-024 | info | noted (by design) | Amount-match enforcement is caller-side (the handler checks before the machine; the machine's CAS enforces state only). DEBT-008's regression test pins the boundary behavior: one-VND-less webhook → needs_reconciliation + zero entitlements; exact amount → paid + entitlements. The test is the enforceable artifact. | webhook_amount_test.go TestWebhookAmountMatchBoundary |
| SEC-025 | low | **fixed in place** | `webhookHandler` carried an unused `nowFed` field and an unused KeyStore reference from drafting — dead surface removed; the handler holds only Billing + config. | sepay.go webhookHandler struct |
| SEC-026 | info | noted | Basic Auth compared constant-time per component; SePay's scheme has no per-request nonce, so replay of an AUTHENTIC webhook body is handled by the machine (provider_transaction_id UNIQUE + P13 no-op), not by the transport. Body replay with a new transaction id but the same order_code lands P13 (paid stays paid) or unmatched — no state corruption. | sepay.go authOK + machine P13 |
| SEC-027 | info | noted | Ack-then-process is synchronous here (single-tx, sub-second at Gate 0 volume) — inside SePay's 30s window; the queue/async split arrives only if the reconcile cron (03-03) shows contention. | sepay.go handle |

## Verified clean

- **Authenticity**: Basic Auth constant-time compared; the route is MOUNTED ONLY when both credentials are configured (no unauthenticated webhook route exists without env).
- **Never auto-activate on mismatch**: amount != stored intent amount → P4 needs_reconciliation + zero entitlements (the DEBT-008 boundary test asserts the entitlement count directly).
- **Order integrity**: unknown order_code → unmatched_transactions intake (reconcile queue's source), never an activation; expired-intent late payments route to P6 (needs_reconciliation), never straight to paid.
- **Replay/duplicate**: provider_transaction_id UNIQUE + P13 idempotent no-op — the duplicate test asserts one event row and unchanged state.
- **No key material in logs/responses**: acks carry {"success": bool} only; errors are generic envelopes; secrets live in env.
- **Single-writer**: no second status-write path — the handler calls only machine methods.

## Debt

DEBT-008 discharged this plan (status = done in place; the check passes: webhook_amount_test.go exists). No new rows.
