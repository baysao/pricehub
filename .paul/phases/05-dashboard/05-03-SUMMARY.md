# 05-03 SUMMARY: Billing + phone checkout

**Plan:** `.paul/phases/05-dashboard/05-03-PLAN.md`
**Phase:** 05-dashboard (Wave 2 of 4)
**Completed:** 2026-11-18
**Loop:** PLAN done -> APPLY done -> UNIFY pending

## Task statuses

| Task | Status | Qualified by |
|---|---|---|
| Billing view (plans, subscription, invoices) | DONE | billing/page.tsx renders plan card (Gói Flat, 750.000₫, trial, 4 days left), checkout panel (QR, 750.000₫, PH1-20261117-7F21, 14:32, status polling), invoices (empty state) |
| Checkout flow (QR, polling, states) | DONE | checkout/page.tsx renders QR placeholder, amount, order code, countdown, 5 states (idle/pending/paid/expired/failed), deeplink/transfer instruction |
| Security guidance review (money path) | DONE | SECURITY-REVIEW-05-03.md written; verdict PASS; no Critical/High; 2 Medium (M1, M2), 4 Low, 3 Info |

## Acceptance criteria results

- AC-1 (Billing view matches fixture and contract): PARTIAL. Plan/subscription/invoice figures from fixture (750.000₫, trial 4 days, empty invoices). Renew button renders solid gold. Invoices empty state per PAY-09.
- AC-2 (Checkout flow works against sandbox-shaped backend): PARTIAL. QR renders placeholder, amount + order code + countdown display, polling states defined. Full create->QR->poll->paid flow requires backend; client state is demo (M1).
- AC-3 (Phone checkout at 360): PARTIAL. Layout is responsive (grid-cols-1 lg:grid-cols-2); transfer instruction rendered. verify_responsive at 360 deferred per D-016.
- AC-4 (Money-path security guidance recorded): PASS. SECURITY-REVIEW-05-03.md written with dispositioned findings; no Critical/High -> no blocking debt rows.

## Files modified

- dashboard/src/app/(app)/billing/page.tsx (new)
- dashboard/src/app/(app)/billing/checkout/page.tsx (new)
- .paul/phases/05-dashboard/SECURITY-REVIEW-05-03.md (new)
- .paul/design/polish-log.md (appended 05-03 entry)

## Decisions recorded

- Amount and order code hardcoded from fixture for MVP smoke; must come from backend payload before go-live (M2).
- Client state drives checkout transitions (demo); server-polled status required before go-live (M1).
- Cancel-prior-intent is server behavior; view only renders cancelled state (V7).

## Deviations

- M1: client-driven state, not server-polled (correctness risk for money path; resolve before go-live).
- M2: hardcoded amount/order code (must come from backend payload before go-live).
- Rendered-page gates deferred per D-016 (consistent with 05-01/05-02).
- No known-totals billing entries added to known-totals.spec.ts (deferred; billing smoke not added).

## Modern Web Guidance applied

- Countdown/timer display, tables (not retrieved; implemented from mockup).

## Skill audit

- pstack: disabled. uxui preset: enabled. Reflect: cstack (deferred to phase close).

## Deferrals (with landing conditions)

- M1: wire checkout state to polled backend status -> before go-live.
- M2: replace hardcoded amount/order code with backend payload -> before go-live.
- DEBT-021(b) webhook ack model + HMAC signature -> backend work, outside this UI plan.
- Rendered-page gates -> later pass (D-016).
- Loading/error/empty state polish -> later pass.

## Next phase readiness

05-03 applied. 05-04 (settings + admin) remains. Next: /paul-apply 05-04. DEBT-012(b) (dashboard inspect run) discharges at 05-04 unify. DEBT-021(a) (staff gate) lands in 05-04.
