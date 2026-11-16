---
phase: 03-billing
plan: 01
status: unified
autonomous: true
date: 2026-11-16
---

# Plan 03-01 Summary: Plans/plan_versions + PaymentIntent machine + storage

## What was built

- **Migration 0004**: plans/plan_versions (immutable, UNIQUE(plan_id,version)), subscriptions (UNIQUE workspace), payment_intents (order_code UNIQUE env-pinned, amount+currency locked, idempotency_key), payment_events (provider_transaction_id UNIQUE — replay protection), unmatched_transactions, entitlements (UNIQUE(workspace_id,feed_id,capability,region), `feed_id='*'` sentinel per D-004), invoices (sequential number via inv_seq, e-invoice fields nullable per OQ10), audit_events. Seed: the D-004 flat plan (flat-monthly v1, 750000 VND, 7-day trial, 6000/3600s rate config).
- **`internal/billing/machine.go`**: CONTRACT.md section 9 as executable edge tables (P1-P13, S1-S11 with exercised/reserved flags) + `transitionCAS` (`UPDATE ... WHERE id AND status = from` — zero rows = ErrTransitionConflict; the storage-level single-writer choke point) + side-effects in-transaction (all-feeds entitlement grant with revive semantics, mandatory audit on P2/P8, receipt deferred to OQ13, cross-machine subscription application by current state: S2/S4/S6/S8).
- **`internal/billing/plans.go` + `intent.go`**: plan catalog (Current), CreateIntentForWorkspace (locks amount+currency, env-pinned order code, 30-min expiry), EnsureTrialing (S1 at signup), SubscriptionFor, EventsForIntent, RecordUnmatchedTransaction, GetIntent.
- **Wiring**: the provision closure now also runs S1 (EnsureTrialing).

## Task status

| Task | Result |
|------|--------|
| 1: migration 0004 + seed + catalog | done |
| 2: machines with CAS transitions | done |
| 3: integration tests (every exercised edge, conflicts, entitlements) | done |
| 4: guidance-mode security review | done (SECURITY-REVIEW-03-01.md) |

## Verification (bare commands)

- Sequential count=1: all billing tests green; **billing 83.7%** (gate >= 80); full suite green
- Edge coverage: P1, P2 (+P13 duplicate idempotent), P3, P4, P5, P6, P7, P8 (+audit, +S8 cross-machine), S1-S8 exercised; P9-P12/S9-S11 present as reserved; invalid transitions rejected; CAS conflict proven (second paid write from pending rejected)
- Entitlement lifecycle proven: grant on paid (sentinel '*'), revoke on S3/S7, revive on re-grant (S8) — the ON CONFLICT semantics corrected to DO UPDATE during the loop (02-02's lesson applied)
- Seed proven exactly-once across re-applies; a Postgres CTE visibility bug in the seed (UPDATE cannot see sibling-CTE inserts) was caught by the tests and fixed with sequential statements

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 billing storage complete | met |
| AC-2 payment machine = frozen table | met (CAS + reserved annotations) |
| AC-3 subscription machine + cross-machine path | met |
| AC-4 entitlements per D-004 | met ('*' sentinel, request-time check) |
| AC-5 coverage + review | met (83.7% + SECURITY-REVIEW-03-01.md) |

## Decisions

No new D-rows. Two in-plan rulings: (1) all-feeds grant implemented as the '*' sentinel row (D-004's own text: workspace-level grant checked at request time); (2) receipt marker dropped — the events table's closed kind list rejected it (schema as guard), receipt delivery defers to OQ13 entirely.

## Deviations (auto-fixed, verified)

- Seed rewritten from a single WITH chain to sequential statements: the UPDATE could not see sibling-CTE inserts (Postgres snapshot rule) — caught by the tests (current_version_id NULL after apply).
- `grantAllFeeds` changed from ON CONFLICT DO NOTHING to DO UPDATE SET revoked_at = NULL: re-grants after S3/S7 revocation must revive (S8 test caught it).
- `internal/billing/integration_test.go` grew beyond the sketch to drive every edge + the query layer + guard branches (coverage 73.2% → 83.7%).
- Test-sequence defects fixed repeatedly during the loop (subtests sharing the fixture workspace's subscription state; the machines' CAS correctly rejected stale-precondition tests — the tests were wrong, not the machines).

## Deferred Items

Generated view of `.paul/DEBT.toml`: DEBT-001 (operator assets) · DEBT-002 (L-002 experiment) · DEBT-008 (SEC-020: the 03-02 webhook ships with the amount-match regression test — trigger phase:03).

## Reflect and RSI

- reflect: no new candidate rows — the loop's lessons were already encoded (02-02's ON CONFLICT revive lesson applied directly; the CTE visibility bug is a one-off Postgres mechanism fact recorded here and in the migration comment). Considered and rejected: "data migrations should avoid data-modifying CTE chains" — single occurrence, mechanism documented in-file.
- rsi: no new candidates; DEBT-002 still pending its design-build trigger.

## Close-out counts

rules: +0 · decisions: +0 · learnings: +0 added · debt: +1 added (DEBT-008), 0 discharged

## Open risk

- Webhook authenticity (Basic Auth + signature + amount match) is 03-02's caller-side contract; the machine cannot verify it. DEBT-008 pins the regression test 03-02 must ship.
- Refund edges are implemented-but-unreachable (OQ9 pending); the admin refund route (03-03) must not expose them before the ruling.

## Next-phase readiness

Plan 03-02 (SePay QR + webhook handler + single-writer enforcement) unblocks: the machines are the webhook's callees, the amount-match regression test requirement is pinned as DEBT-008.
