# Security review: API-key surface (plan 02-03)

Guidance-mode review per D-008/config.md, run 2026-11-16 over the 02-03 diff (apikeys package, migration 0003, middleware, usage route, CI loop addition).

## Findings

| ID | Sev | Status | Finding | Evidence |
|----|-----|--------|---------|----------|
| SEC-016 | info | noted (by design) | Secret verification uses SHA-256 hex + constant-time compare, not bcrypt/argon2. Rationale: the secret is 256 bits of crypto/rand — preimage/brute-force at 2^256 is infeasible, and the per-request hot path favors the cheap hash. A password-style KDF would be wrong tooling for a random credential. | models.go Resolve + sha256hex |
| SEC-017 | low | noted | `Resolve` does not validate keyid length/charset before the DB lookup: arbitrary garbage hits one indexed lookup and 401s. Harmless (no injection — parameterized; no oracle — single 401). Optional tightening later. | models.go Resolve |
| SEC-018 | low | noted (by design) | A failure writing the first_api_call event returns 500 on /v1/usage — the funnel state fails closed rather than serving usage without recording activation. Documented intent, not an accident. | middleware.go RequireAPIKey |
| SEC-019 | info | noted | `last_used_at` write per key-auth request is write amplification at scale; fine at Gate 0/Phase 2 volume, revisit with usage-counter batching in Phase 4. | middleware.go TouchLastUsed |

## Verified clean

- **Shown once**: the full key exists only in the create response; storage holds keyid + SHA-256(secret) + prefix — the lifecycle test asserts the stored hash equals recomputed sha256(secret), that no non-hash "secret" column exists, and that the list endpoint never contains the secret.
- **Entropy**: keyid 6 bytes + secret 32 bytes of crypto/rand, base64url.
- **Timing**: hash comparison constant-time (`subtle.ConstantTimeCompare`).
- **Key never in URLs**: Bearer header only; the SSE token pattern (Phase 4) inherits this.
- **Activation spoofing**: events are written only by server paths (provisioning transaction + key-auth middleware); no client-facing event route exists.
- **Isolation**: usage responses carry the key's own workspace id; cross-workspace session-plane access 403s (integration test); revocation is workspace-scoped.
- **CSRF**: every session-plane write wraps RequireCSRF (integration test asserts 403 without the header).

## Debt

No new debt rows. SEC-017/018/019 are noted with their revisit triggers named above; none has a testable landing condition today that a debt check could enforce without re-implementing the review.

## Coverage note

apikeys 80.1% (per-package total incl. route-level integration tests); auth 81.0%, authz 100.0%, tenancy 81.5%. All four packages pass `go test -count=1` sequentially against a fresh database — matching the CI suites job's shape (postgres service + healthcheck + sequential loop).
