# Intermediate Zoom Out Report (Stage 8), pricehub.md

Run: 2026-11-17, `/egm-review .paul/design/specs/pricehub.md feature_spec`, fresh-context `egm-zoom-out`, focus on additions after Stages 6 and 7. Standards: zoom-out-standard.md, visual-design-standard.md. Prior: `zoom_out_report.md`.

## Verdict

Context is sufficient and the core architecture stays minimal. All 5 Stage 5 Majors are resolved in the text (Gate 0 status, entitlement, DESIGN.md duplication, thresholds, responsive scope). Stage 5 Nits 6, 7, 10 resolved; 8, 9 open.

**0 Blocker, 5 Major, 5 Nit.** Resolution under R-8 (applied the same day): Majors 1-5 and Nit 6 fixed in the spec; Nits 7-10 recorded.

## Major
1. **OQ20 proposed a heavier fix than needed, and SSE was sold without caveat.** The stream token exists only because browser `EventSource` cannot send headers (CONTRACT.md line 16). Simplest fix: `GET /v1/stream` also accepts `Authorization: Bearer ph_<key>` via the existing `apikeys/middleware.go`, with no shared session cap. Overview, G1 and the landing api row should say server SSE is pending OQ20. **Applied.**
2. **Admin actions on reserved or missing contract edges.** Refund is P9/P10 `reserved (OQ9)`; "match to order" has no route (`billing/admin.go` has `reconcile-queue`, `resolve`, `invoice`). V1 = "Xác nhận đã nhận" via `resolve` only; refund stays on the runbook's manual path (item 57); matching is out of band or DEBT-017. **Applied.**
3. **"Tạo mã mới" cancelled the prior intent, which CONTRACT P7 allows only from `created`.** From `expired` the only edge is P6. Delete the cancel step. **Applied.**
4. **OQ19 had no deadline or carrier** while this revision designs the build Phase 5 work it governs. Deadline "before build Phase 5 planning" plus an operator-owned DEBT row. **Applied (DEBT-020).**
5. **The header hid the open review items** (DEBT-019 with 12 Majors accepted at the cap, DEBT-014, -017, -018). **Applied.**

## Nit
6. Components said "one per-plan limit"; it is a per-plan value applied per key (key count multiplies it; decision in DEBT-019). **Applied.**
7. Rolling 24 h 429 count needs new counter storage; prefer period granularity. DEBT-017 bundles three amendments but checks one. Recorded.
8. Token values printed in the spec and in DESIGN.md; drift already (revoked rows `mutedLight` vs DESIGN.md "muted"). Recorded (DEBT-014 updates DESIGN.md).
9. Checkout backoff numbers and announcement minutes are plan-level tuning. Recorded.
10. Diagram border and the alert "sidecar" label (item 4) vs item 32's core package. Recorded.

## Checked against the repo
Entitlement matches `entitlement/middleware.go`. CONTRACT §9: P7 cancel from `created` only, P6 `expired` to `needs_reconciliation`, P9/P10 reserved. No match-to-order route. CONTRACT line 16 confirms the stream token exists to keep the key out of the URL. D-018 records the three deviations. Token values agree across the spec, `design-tokens.json` and `dashboard/DESIGN.md`.
