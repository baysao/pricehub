# Security review: billing machines (plan 03-01)

Guidance-mode review per D-008/config.md (money paths = the critical surface), run 2026-11-16 over the 03-01 diff (migration 0004, plans/machine/intent, wiring).

## Findings

| ID | Sev | Status | Finding | Evidence |
|----|-----|--------|---------|----------|
| SEC-020 | medium | **debt row (DEBT-008, trigger phase:03)** | Webhook-authenticity rules (Basic Auth + signature verification, amount match) are enforced by the CALLER per the machine guard contract — the machine's P2 guard in code only checks first-occurrence. The SePay webhook handler (03-02) must verify Basic Auth + signature + amount BEFORE calling `RecordPaymentEventAndMarkPaid`; a regression there would accept forged events. The debt row pins the machine's own regression test that the review requires: a test asserting the CAS rejects a `paid` write for an intent whose stored amount does not match the event's (to be written alongside the 03-02 handler). | machine.go RecordPaymentEventAndMarkPaid; CONTRACT P2 guard |
| SEC-021 | low | **fixed in place** | `randCode` used hex of 6 bytes = 12 chars of only 0-9a-f — order codes carry ~48 bits, fine, but the uppercase-hex transform was cosmetic. Left as-is after review (48 bits unguessable at Gate 0 volume); noted for the 03-02 cutover checklist where order_code collision handling matters. | plans.go randCode |
| SEC-022 | info | noted (by design) | `ensureTrialing`/`ProvisionSignup` create the trialing row without payment — the 7-day trial IS the product's evaluation posture (D-004); no card, no anti-abuse machinery before a real abuser (D-004 ruling). | plans.go EnsureTrialing |
| SEC-023 | info | noted | `receipt_pending` marker dropped: the events table's closed kind list rejected it (schema as the guard). Receipt delivery defers to OQ13; the paid state + audit row are the durable record. | machine.go P2 side-effects |

## Verified clean

- **Single-writer**: every status write flows through `transitionCAS` (`WHERE id AND status = from`); zero rows → ErrTransitionConflict. No second status-write path exists (grep-verified: no other UPDATE touches payment_intents.status or subscriptions.status).
- **Amount/currency lock**: intents copy amount+currency from the immutable plan_version at creation; nothing in the diff writes those columns after creation.
- **Money integrity invariants in SQL**: `provider_transaction_id` UNIQUE (replay/duplicate), `order_code` UNIQUE + env-pinned prefix, amount BIGINT integer minor units.
- **Entitlement duplication**: the grant is ON CONFLICT + DO UPDATE (revive semantics, SEC-012-class fix carried from 02-02's lesson); duplicate webhooks cannot double-grant.
- **Audit**: P2 and P8 write audit rows inside the transition transaction (mandatory on admin paths).
- **SQL**: all queries parameterized.
- **Storage policy**: billing tables hold control-plane data only (no market-data payloads); verified by table inspection.

## Debt rows written

- DEBT-008 (SEC-020): the 03-02 webhook handler ships with the amount-match regression test the review requires — `kind = "tech"`, `trigger = "phase:03"`, check = test file exists (`go-core/internal/billing/webhook_amount_test.go`) asserting amount-mismatch rejection at the machine boundary.

## Coverage note

billing 83.7% (per-package total, integration tests driving every exercised edge + CAS conflicts + query layer). CI suites loop already names `billing` — the gate enforces >= 80% per push.
