# Phase 5 security summary (phase exit)

Date: 2026-11-18
Phase: 05-dashboard (4 plans: 05-01..05-04)
Trigger: phase exit, security_audit.enabled = true, profile = standard

## Mode

Full audit (`--full`) was requested, but the host is Windows. Per the paul-security skill:
"validate-findings.cjs and validate-coverage-ledger.cjs refuse to read their input unless
fs.constants.O_NOFOLLOW and O_NONBLOCK are integers. Both are undefined on Windows, so
they exit 1 with a capability message before parsing anything." → run_status: incomplete,
incomplete_reason: validators_unavailable_on_this_platform. No `confirmed` rows are
written from an unvalidated run.

## Evidence basis

The trust surface was already reviewed in guidance mode per plan (three reviews, all dispositioned):

- SECURITY-REVIEW-05-01.md: PASS. No Critical/High. Two Medium (M1 fixed in-pass: middleware fetch timeout; M2 noted: CORE_API_URL default in production), four Low, four Info.
- SECURITY-REVIEW-05-03.md: PASS. No Critical/High. Two Medium (M1: client-driven checkout state; M2: hardcoded amount/order code), four Low, three Info. Both Medium are correctness risks for the money path, tracked as deviations, must resolve before go-live.
- SECURITY-REVIEW-05-04.md: PASS. No Critical/High. One Medium (M1: operator staff seeding is an operator input, tracked as DEBT-027), four Low, three Info.

## Phase-level findings

No Critical or High findings across the phase. The guidance reviews cover the trust surface
(auth, consent, session, middleware, logout, checkout, billing, admin plane, settings).

### Additional finding (phase-level, not in per-plan reviews)

- **L5 (Low): DASHBOARD_DEV_NO_AUTH env bypass.** Added to middleware for local smoke testing (default-off). Production leaves it unset. Documented in 05-02 SUMMARY. Risk: if accidentally enabled in production, auth is bypassed. Mitigation: ensure the env var is unset in production deploy config; add a startup check or deploy-time assertion.

## Blocking debt rows

None. No Critical/High confirmed findings. The per-plan Medium findings are tracked as
deviations in their SUMMARYs and as DEBT rows where applicable (DEBT-027 for operator staff seeding).

## Validators

UNAVAILABLE (Windows, O_NOFOLLOW/O_NONBLOCK undefined). Run is incomplete. Guidance-mode
reviews stand on source evidence quoted in-thread; they are not downgraded to needs_validation
because no findings.json was written.

## Verdict

PASS for Phase 5 scope (guidance basis). No blocking debt rows. Phase 5 may proceed to
Phase 6 (billing backend: webhook ack-then-async + HMAC signature, DEBT-021(b)) or
Phase 0 exit (operator evidence). A POSIX-host full audit is recommended before production
deploy to validate the accumulated findings.json (none written) and close the validator gap.
