---
phase: 02-auth-tenancy-keys
plan: 03
status: unified
autonomous: true
date: 2026-11-16
---

# Plan 02-03 Summary: API keys + activation events + isolation tests

## What was built

- **Migration 0003**: `api_keys` (project-scoped, keyid UNIQUE, `secret_hash` SHA-256, prefix, label, scope default `quotes:read`, last_used_at, revoked_at) + `events` (UNIQUE(workspace_id, kind): signup | first_api_call — the G3 funnel table).
- **`internal/apikeys`**: KeyStore (Create mints `ph_<keyid8>_<secret43>` and persists hash-only; List exposes prefix/label/status, never secrets; Revoke workspace-scoped; Resolve by keyid + constant-time compare; TouchLastUsed; RecordEvent first-only semantics), `RequireAPIKey` middleware (Bearer resolution, last_used touch, first_api_call once-per-workspace, 401 envelopes, no key material logged), session-plane routes (POST create with the shown-once warning, GET list, DELETE revoke — all CSRF-wrapped and role-gated: Admin/Owner manage, every member lists), and `GET /v1/usage` as the key-authenticated activation surface (honest zero counters until Phase 4 wires metering).
- **Signup event**: recorded inside ProvisionSignup's transaction (atomic with provisioning; the events table is shared funnel infra — tenancy writes signup, the key plane writes first_api_call).
- **CI**: `apikeys` joined the suites loop (per-package coverage + gate).

## Task status

| Task | Result |
|------|--------|
| 1: migration 0003 + store + middleware | done |
| 2: routes, usage, signup event, wiring | done |
| 3: integration tests, isolation asserts, CI loop | done |
| 4: guidance-mode security review | done (SECURITY-REVIEW-02-03.md) |

## Verification (bare commands)

- Sequential per-package (CI-shape, count=1): auth 81.0% / authz 100.0% / tenancy 81.5% / **apikeys 80.1%** — all >= 80, all green
- Shown-once proven: stored hash == recomputed sha256(secret portion); no plaintext column (information_schema walk); list response never contains the secret; two mints differ
- Revocation proven: revoked key 401s on /v1/usage
- Activation proven: signup event at provisioning; first_api_call exactly once per workspace across repeated calls
- Isolation proven: A's session on B's project 403; A's key usage scoped to A's workspace id; removed-member access drops (02-02 suite)
- Phase 2 COMPLETE: all three plans unified

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 hashed shown-once revocable | met |
| AC-2 Bearer middleware | met |
| AC-3 activation events server-side | met |
| AC-4 tenant isolation on the key plane | met |
| AC-5 coverage >= 80% + review record | met (80.1% + SECURITY-REVIEW-02-03.md) |

## Decisions

No new D-rows. SEC-016's hash-algorithm rationale documented in the review record (SHA-256 vs KDF: the secret is 256-bit crypto/rand — a password KDF is wrong tooling for a random credential).

## Deviations (auto-fixed, verified)

- Signup event moved from main's provision closure INTO `ProvisionSignup`'s transaction (atomic with provisioning; the plan's original placement let a fixture bypass the funnel) — found by the plan's own integration test.
- ci.yml loop gained `apikeys` (recorded deviation, same pattern as 02-02).
- `TestResolveMalformed` initially included a parseable key shape (panicked on the nil pool): fixed to genuinely malformed shapes only.
- A fresh-container warm-up transient (one sequential run failing auth on a just-recreated postgres) resolved by a readiness wait; CI's healthcheck covers the same shape. Recorded in L-013.

## Deferred Items

Generated view of `.paul/DEBT.toml`: DEBT-001 (operator assets, waiting) · DEBT-002 (L-002 experiment, waiting). SEC-017/018/019 noted in the review with named revisit triggers (no testable landing condition today).

## Reflect and RSI

- reflect: one candidate finding filed. L-013 (fresh postgres containers need a readiness wait before test runs; CI's healthcheck covers it, local loops need pg_isready polling). cstack-reflect run at APPLY.
- rsi: no new candidates; DEBT-002 still pending its design-build trigger.

## Close-out counts

rules: +0 · decisions: +0 · learnings: +1 added (L-013), 0 bumped, 0 promoted · debt: +0 added, 0 discharged

## Open risk

- Real end-to-end activation (a human creating a Google OAuth client + performing login -> key -> call) awaits the operator's OAuth client credentials — the code path is fully test-covered, but no live-Google run has happened yet. That smoke belongs with 02-02/03 wiring validation or the Phase 2 exit UAT.

## Next-phase readiness

PHASE 2 COMPLETE (3/3 plans unified). Phase 3 (billing: plans/PaymentIntent machine, SePay webhook, reconcile, idempotency suite) unblocks — its dependency is Phase 2 auth/tenancy, which is live. The phase exit gate for Phase 2 should also note: Phase 0 evidence still parked with the operator.
