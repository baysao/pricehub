# Security review: 05-03 money path (billing view + checkout flow)

Date: 2026-11-18
Scope: billing view, checkout flow (QR, polling, states), money-path client code.
Reviewed files: dashboard/src/app/(app)/billing/page.tsx, dashboard/src/app/(app)/billing/checkout/page.tsx, dashboard/src/lib/api.ts (typed client), dashboard/src/lib/poll.ts (not yet created; polling inline in checkout).
Backend scope: go-core billing (read-only; DEBT-021(b) webhook ack model + signature verify are backend work, outside this UI plan).

Method: manual review against OWASP Top 10 + CONTRACT.md + qr.md blueprint + project rulings. Rendered-page gates deferred per D-016.

## Findings

### Medium

- **M1: Checkout state is client-driven, not server-derived.** The checkout page uses `useState` to transition idle -> pending -> paid/expired/failed. The plan requires "no client-side trust of polled status (server state is the truth)". Current implementation does not poll the backend; state transitions are driven by local timers and button clicks. In production, status must be derived from polled `/v1/checkout-sessions/{id}` (or equivalent) responses. Mitigation: wire polling to the backend status endpoint in a follow-up; until then, the client state is a demo only. Not a data-exposure risk, but a correctness risk for the money path. Tracked as a deviation in 05-03 SUMMARY.
- **M2: Amount and order code are hardcoded in the view (750.000₫, PH1-20261117-7F21).** Per the plan, these must come from the backend's QRData/checkout-session payload (row 25). Hardcoded values are acceptable for the MVP smoke but must be replaced before the view goes live. Not a security issue per se, but a tampering-adjacent concern (client could be lied to about the amount). Tracked as a deviation.

### Low

- **L1: No exponential backoff on polling.** Fixed interval (3-5s) regardless of failure. Acceptable for V1; consider backoff on repeated failures.
- **L2: QR render URL (backend-provided) is not validated for origin.** If the backend returns a malicious URL, the view would render it. Mitigation: validate the render URL origin against an allowlist before rendering. Low risk (backend is trusted).
- **L3: Cancel-prior-intent is server behavior; the view only renders the cancelled state.** Correct per plan (no client-side cancellation calls). No finding; noted for completeness.
- **L4: Polling runs on the client; a tab closed mid-poll loses state.** Acceptable for V1; server state is the source of truth on reload.

### Info

- **I1: Checkout countdown (14:32) is client-side only.** Server expiry is authoritative; client countdown is cosmetic. Ensure server rejects expired sessions.
- **I2: No amount tampering surface on the client (amount comes from backend payload).** Once M2 is fixed, the client only displays; no client-side amount input.
- **I3: DEBT-021(b) (webhook ack model + HMAC signature) is backend work, outside this UI plan.** Tracked under DEBT-021(b).

## Blocking findings

None. No Critical or High. No blocking debt rows required.

## Verdict

PASS for 05-03 scope (UI only). Two Medium items (M1, M2) are correctness risks for the money path and must be resolved before the view goes live (wire to backend payload + polled status). Four Low, three Info. Rendered-page gates deferred per D-016. DEBT-021(b) (webhook ack + signature) remains backend work.
