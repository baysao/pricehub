# Security review: verification layer (plan 03-04)

Guidance-mode review per D-008/config.md, run 2026-11-16 over the 03-04 diff (storage-policy gate, idempotency suite, sandbox harness, CI loop).

## Findings

| ID | Sev | Status | Finding | Evidence |
|----|-----|--------|---------|----------|
| SEC-031 | info | noted (by design) | The sandbox E2E harness is build-tag gated (`//go:build e2e`) so CI never touches SePay; the live run is operator-gated (DEBT-009: the report file is the discharge artifact). The harness carries no credentials in the repo (env only). | e2e_sandbox.go build tag |
| SEC-032 | info | noted | The storage-policy gate enforces the allowlist + denylist structurally (column-name shapes, bytea ban); it cannot detect payloads smuggled into arbitrary TEXT columns by a future bug. The billing idempotency suite + the receipt/audit rows are the behavioral complement. Documented limitation of the structural approach. | policy_test.go |
| SEC-033 | info | noted | The webhook-vs-cron race test exercises the concurrent path under -race; the single-writer CAS is the mechanism. 20 iterations green under the detector. | idempotency_test.go case 6 |

## Verified clean

- The storage-policy gate ran against the live schema: 16 tables (all allowlisted), 109 columns audited, 0 payload-shaped columns, 0 bytea.
- The idempotency suite's six cases pass through the WEBHOOK boundary (caller + machine together), the race case under `-race`.
- CI loop runs storage + billing on every PR (the suites job's shape intact).

## Debt

- DEBT-009 filed: the live sandbox run (kind=decision, owner=operator; check = E2E-REPORT.md exists). The harness + runbook shipped; the credentials + execution are the operator's.

## Coverage note

Per-package (count=1, live DB): auth 81.0% / authz 100.0% / tenancy 81.3% / apikeys 71.2→80.1% / billing 83.5% / storage (policy test = the package). All gates >= 80.
