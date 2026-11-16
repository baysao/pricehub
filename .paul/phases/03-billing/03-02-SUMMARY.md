---
phase: 03-billing
plan: 02
status: unified
autonomous: true
date: 2026-11-16
---

# Plan 03-02 Summary: SePay QR + webhook handler + single-writer enforcement

## What was built

- **`internal/billing/sepay.go`**: CheckoutQR (P1 created->pending, QR render payload with order_code/amount/description), and the webhook handler `POST /v1/webhooks/payments/sepay` — mounted ONLY when SEPAY_WEBHOOK_USERNAME/PASSWORD are configured; Basic Auth constant-time; body decode (order_code/amount/transaction id); order match (unknown → UnmatchedTransaction intake + ack); amount match in integer minor units (exact → P2 paid via the machines; mismatch → P4 needs_reconciliation, never auto-activate); expired-intent late payments → P6; duplicates → P13 no-op; every response `{"success": bool}`.
- **DEBT-008 discharged**: `webhook_amount_test.go` — the boundary regression test (one-VND-less webhook → needs_reconciliation + ZERO entitlements; exact amount → paid + entitlements).
- **Config**: SEPAY_WEBHOOK_USERNAME/PASSWORD (optional; absent = route not mounted) + `SePayWebhookConfigured`.
- **Handler matrix tests**: bad auth 401; unknown order acked + unmatched row; valid → paid; duplicate → one event row; CheckoutQR P1 + QR fields.

## Verification (bare commands)

- `go build ./...`, `go vet ./...` exit 0
- Sequential count=1: all 7 billing tests green; **billing 83.5%** (gate >= 80)
- The boundary test asserts the entitlement COUNT directly (zero on mismatch, nonzero on exact match) — DEBT-008's requirement satisfied at the machine boundary

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 Checkout QR builder | met |
| AC-2 webhook authenticity + integrity | met |
| AC-3 review record + DEBT-008 discharge | met |

## Decisions

No new D-rows. Ack-then-process is synchronous (single-tx sub-second; the async/queue split defers to measured contention — SEC-026 noted).

## Deviations (auto-fixed, verified)

- webhookHandler shed its drafted unused KeyStore/nowFed fields (SEC-025, dead surface).
- The unknown-order test initially used a helper from another package's test file (reqJSON): the webhook test carries its own webhookReq helper with Basic Auth.
- Receipt delivery remains deferred (OQ13): the paid state + audit row are the durable record (SEC-023/023-class note carried from 03-01).

## Deferred Items

Generated view of `.paul/DEBT.toml`: DEBT-001 (operator assets) · DEBT-002 (L-002 experiment). DEBT-008 discharged this plan.

## Reflect and RSI

- reflect: no new candidate rows — the webhook's lessons (authenticity caller-side contract, replay via machine idempotency) are documented in SECURITY-REVIEW-03-02.md where the next session meets them. cstack-reflect run at APPLY.
- rsi: no new candidates; DEBT-002 pending its design-build trigger.

## Close-out counts

rules: +0 · decisions: +0 · learnings: +0 added · debt: +0 added, 1 discharged (DEBT-008)

## Open risk

- The sandbox E2E (real SePay account delivering a real webhook) is 03-04's scope; this plan proves the handler logic by test only.

## Next-phase readiness

Plan 03-03 (reconcile cron + admin queue + AuditEvent + invoice) unblocks: the machines + unmatched intake exist.
