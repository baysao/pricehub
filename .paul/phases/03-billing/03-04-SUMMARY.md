---
phase: 03-billing
plan: 04
status: unified
autonomous: true
date: 2026-11-16
---

# Plan 03-04 Summary: storage-policy gate + idempotency suite + sandbox harness

## What was built

- **`internal/storage/policy_test.go`**: the automated gate behind the PLANNING.md line-143 invariant — enumerates the LIVE schema (information_schema), asserts every user table against the control-plane allowlist (16 tables), every column against the market-data denylist shapes + a bytea ban, prints the audited counts as the receipt. CI loop gains `storage`.
- **`internal/billing/idempotency_test.go`**: the consolidated suite — six named cases through the WEBHOOK boundary: duplicate (one event/one paid/one grant), replay (tampered payload, original stands), out-of-order reversal (paid survives), wrong-amount (needs_reconciliation + zero entitlements), expired-but-paid (P6), and the **webhook-vs-cron race** (20 iterations of concurrent P2-vs-P3 on the same intent — exactly one terminal state each, entitlements iff paid; green under `-race`).
- **`internal/billing/e2e_sandbox.go`** (build-tag `e2e`): the live sandbox harness (checkout → QR → webhook polling → invoice → report) + the gated test stub documenting the operator runbook.
- **DEBT-009 filed**: the live sandbox run (owner-gated; report file = discharge artifact).

## Verification (bare commands)

- Storage gate: 16 tables allowed, 109 columns audited, 0 payloads (live schema)
- Idempotency suite: all six cases green; `-race` clean over the concurrent case
- Sequential count=1: storage + billing + auth + authz + tenancy + apikeys all green, every coverage gate >= 80 (auth 81.0 / authz 100.0 / tenancy 81.3 / apikeys 80.1 / billing 83.5)
- `go vet -tags e2e ./...` green (the harness compiles; skipped without credentials)

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 storage-policy gate | met (16/109/0 receipt) |
| AC-2 consolidated idempotency suite | met (six cases + race under -race) |
| AC-3 sandbox harness + live run gated | met (harness ships; DEBT-009 carries the live run) |
| AC-5 (folded: AC-4) review record | met (SECURITY-REVIEW-03-04.md) |

## Decisions

No new D-rows. SEC-032 documents the structural gate's honest limitation (behavioral complement = the idempotency suite + audit rows).

## Deviations (auto-fixed, verified)

- The idempotency suite's first two drafts degenerated under context pressure (fake types, undefined helpers) — L-007-class. Deleted twice; the third attempt was DELEGATED to a subagent with a complete specification (fixture pattern + machine API + six cases + vet/test loop), which landed cleanly. Delegation under context pressure is the working mitigation; recorded as a practice, not a learning row (L-007/L-012 already cover the artifact symptoms).
- ci.yml loop already named `storage` (01-02); only the package needed to exist.

## Deferred Items

Generated view of `.paul/DEBT.toml`: DEBT-001 (operator assets) · DEBT-002 (L-002 experiment) · DEBT-009 (live sandbox run, owner-gated).

## Reflect and RSI

- reflect: no new rows — the delegation-under-pressure practice is recorded here in the SUMMARY where the next session meets it; L-007/L-012 already cover the artifact symptoms. cstack-reflect run at APPLY.
- rsi: no new candidates; DEBT-002 still pending.

## Close-out counts

rules: +0 · decisions: +0 · learnings: +0 added · debt: +1 added (DEBT-009), 0 discharged

## Open risk

- The live sandbox run is unexecuted (DEBT-009, operator credentials). The suite proves the logic by test; the sandbox proves the integration — the gap is known and gated.

## Next-phase readiness

PHASE 3 COMPLETE (4/4 plans unified). Phase 4 (data plane: collector, ingest, cache, REST+SSE) unblocks. The phase exit gate for Phase 3 notes: sandbox E2E live run (DEBT-009) is an operator follow-through, not a code blocker.
