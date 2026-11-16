# Security review: reconcile + admin surface (plan 03-03)

Guidance-mode review per D-008/config.md (admin endpoints = trust surface), run 2026-11-16 over the 03-03 diff (migration 0005, reconcile.go, admin.go, wiring).

## Findings

| ID | Sev | Status | Finding | Evidence |
|----|-----|--------|---------|----------|
| SEC-028 | info | noted | Queue items for unmatched transactions carry no workspace (the table has none — that is what unmatched means); the admin queue shows them with an empty workspace field. Consistent with the reconcile runbook. | reconcile.go ListReconcileQueue |
| SEC-029 | info | noted (by design) | `Resolve` action=paid on a nonexistent intent now returns 404 (existence check added to AdminResolvePaid before the CAS — the unknown/state-race conflation found by the test is fixed). | machine.go AdminResolvePaid + admin.go route mapping |
| SEC-030 | info | noted | Invoice numbers are sequential (inv_seq) — predictable, but invoices are private (admin plane only) and the number's purpose is bookkeeping, not secrecy. Acceptable. | reconcile.go CreateInvoiceForIntent |

## Verified clean

- **Role plane**: queue/resolve/invoice reads and writes ride `RequireRole(resolveAdmin, ActionAdmin)`; non-members 403, no session 401 (tested).
- **CSRF**: the resolve mutation wraps RequireCSRF (tested: missing header 403).
- **Audit**: P8 writes the audit row inside the transition transaction with the acting admin's user id (tested: actor recorded).
- **Reserved exposure**: refund actions return 403 forbidden naming the OQ9 reservation; the machine's reserved edges remain route-unreachable.
- **Idempotency**: invoice issuance via UNIQUE(payment_intent_id) — a repeated resolve 409s at the CAS before reaching issuance; re-issuance returns the same number (tested).
- **SQL**: parameterized throughout.

## Debt

No new debt rows. The findings are notes with named revisit triggers.

## Coverage note

billing 80.5% (per-package total incl. the admin route tests). All four billing-adjacent packages >= 80.
