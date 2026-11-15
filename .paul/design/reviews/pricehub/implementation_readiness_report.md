# Implementation Readiness Test — pricehub.md (Stage 9)

Reviewers: egm-implementation-readiness, egm-codebase-details, egm-style (all fresh context). Target: DetailedRange, lines 260..end (Detailed Implementation Plan + Verification Plan). Compiled from three independent reviews; consensus noted.

## Verdict (per standard)

**NOT implementation-ready as written — fails the Implementation Readiness Standard on three of four tests:**

- **Zero-Decision Rule: FAIL.** The plan leaves the builder roughly a dozen impactful choices: ingest transport (gRPC vs WSS, anchored to an undefined "Research Needed"), single-writer mechanism (advisory lock vs CAS vs queue), environment-pinning convention, session persistence design, Windows supervision wrapper, feed-config artifact format/delivery, decimal-conversion point, dependency selections (migration tool, OIDC library, SSR vs static, SePay QR mechanism, ApiKey scopes OR-decision), and slow-consumer behavior.
- **Phasing & Checkpoints: FAIL.** The plan is a 60-item repo-area-grouped list; no incremental phases each leaving the tree buildable; verification runs only at the end; the only ordering signals are numbering and "CONTRACT.md first" — which itself conflicts with Gate 0 being chronologically first without the doc saying Phase 1 waits on Gate 0.
- **Target Scope: PARTIAL.** Paths are listed and marked, but multiple claimed behaviors have no owning file (see B-list), several entries bundle paths without per-file rationale, one entry refuses to enumerate ("test_poller.py **etc.**"), and directories are named without file lists.
- **Test Plan: PARTIAL.** The billing idempotency suite is specific and good; the rest of claimed behavior (rate limits, revocation, expiry, slow-consumer, env pinning, tenant isolation, partial success) has no named test.

## Blockers (all three lenses converge)

1. **Missing owner files for spec-normative behaviors.** Entitlement middleware (CI gates on the package; no file creates it), rate-limit enforcement, receipt/transactional email (CUJ2/OQ13), activation-funnel event logging (G3's metric has no codepath), subscription state machine + entitlement grant/revoke + period-expiry cron (file #24 covers PaymentIntent only), route/failover processing (RouteState persistence, monotonic generation, `source_changed` fan-out — collector emits, SSE emits, nobody processes), billing HTTP surface (checkout-sessions, subscription, invoices, cancel — domain logic exists, handlers don't), `GET /v1/usage` handler, members/roles/account-management APIs (Settings view needs invite/role-change/deletion/disconnect; AUTH-03/04), log-field allowlist + logging pipeline (the storage-policy test asserts against it), synthetic canary, `collector-sim` (compose references it, nothing builds it), E2E harness, `design-tokens.json` generator, reconcile-binary runtime (prod compose has no such service, no migration runner). Executing the 60 entries verbatim produces a system that cannot check entitlements, send receipts, measure its own activation metric, or run its reconcile cron in production.
2. **Dashboard auth contradiction — three views unbuildable.** The dashboard holds a session; `/v1/feeds/{id}/status`, `/v1/usage`, `/v1/quotes/latest` are API-key-authenticated; keys are hash-stored and shown once. Feeds/Usage/playground views need session-plane endpoint variants, a BFF/proxy, or a session-to-token bridge — none specified. The playground further implies a fourth auth plane contradicting Design Decision #8, pre-decides OQ17, and interacts with G3's metric definition (does an operator-UI poll count as the customer's first call?).
3. **The first deliverable is unexecutable as ordered.** CONTRACT.md must fix rate-limit dimensions, token caps, and usage examples that depend on OQ7; #44 waits on OQ16; #51 on OQ18; receipts on OQ13 — no resolution step, owner, or default exists between the plan's start and the gated files. Entries even mislabel open questions as settled ("metering unit per OQ7 decision").

## Major findings (deduplicated)

- **Ingest transport undecided** with no owner/deadline; "Research Needed" is an unresolvable reference. Decide gRPC vs WSS now — the N-1 window and correlation-ID requirements hold under either.
- **OQ-gated entries with no resolution gate**; ranges-as-decisions (15–30 min, 3–5 s, 5–15 min) and slash-decisions (`degraded`/`unavailable`, 401/403, Telegram/Lark, coalesced-or-dropped) presented as settled.
- **Session storage does not exist** (revocable sessions need server-side state; no Session entity/migration/store; DB-backed vs signed-cookie+denylist undecided).
- **Feed-config artifact undefined** (format, single source of truth across Go/Python runtimes, location, delivery, hot-reload semantics promised but unowned; no concrete feed #1 config).
- **Windows supervision unspecified** (NSSM/WinSW/Task Scheduler; no provisioning ops file).
- **Storage-policy test mechanism undefined** (how a Go test inspects shell backups and runtime log sinks); **log/alert/metric definitions verified only for poll-success**; correlation-ID propagation untested.
- **Verification gaps:** dropped E2E cases (sandbox-vs-production pinning, revoked-keys-fail-instantly, 429 contract, slow-consumer behavior, ingest N-1, expired-entitlement error), no dependency/security scan step, no accessibility step (both are PLANNING gates), no dashboard test files while CI claims "test" for all three components, no deploy pipeline (GitHub Actions → SSH → compose), no staging environment artifact, billing idempotency suite's Postgres infrastructure unspecified, "sandbox vs staging" terminology confusion.
- **Entity/migration gaps:** LedgerEntry and ApiKey omitted from the "all entities" list; Session entity missing; per-plan rate/quota/stream-limit fields absent from Plan/PlanVersion (the data model cannot express what the annex must define); entitlement triple drops the `purpose` dimension.
- **Alert-bot architecture placed three ways** (in-core module / prod sidecar / diagram box) — pick one.
- **Notification/wiring gaps:** status page floats with no data path; disclosure checklist has no verification item; activation events unverified; i18n unverified; no criterion ties verification outcomes to G1–G6.
- **Formatting/entry defects:** entry 20 is a broken editing artifact ("`roles` note — authz module:"); "etc." refusal to enumerate; bare relative paths (`reconcile_test.go`, `restore.sh`); `<project>` placeholder unresolved; duplicated scope between entries (readiness rules ×2, reconcile sweep ×2); terminology drift (ready-but-unavailable variants, stale-while-open variants, expired-unreconciled variants, order_code backtick drift); "reprints direction one-motif" jargon; entry 60 says nothing about what changes in README.md; tone otherwise dense and largely fluff-free.

## What passed

- File marking (Create/Modify) present on all paths; repo-state claims accurate (greenfield confirmed, no false "current state" claims).
- Billing idempotency suite names the right race cases (duplicate/replay/out-of-order/wrong-amount/expired-but-paid/webhook-vs-cron).
- The file inventory is well cross-referenced to the feature spec — goals, CUJs, and PLANNING invariants are traceable into file entries.
- Coverage gate scoped to billing/auth/entitlement is the right instinct (the missing `entitlement` package is an add-file fix, not a gate-design flaw).

**Highest-leverage fixes, in order:** (1) add the entitlement-middleware file and resolve the dashboard-vs-data-plane auth path as one coordinated edit; (2) add owner files for subscription/entitlement transitions, route processing, billing/usage HTTP surface, email, activation events; (3) insert an explicit OQ-resolution step before CONTRACT.md with defaults for each gated entry; (4) partition the 60 items into 4–6 phases with per-phase buildable checkpoints; (5) decide ingest transport and the single-writer mechanism in-document.
