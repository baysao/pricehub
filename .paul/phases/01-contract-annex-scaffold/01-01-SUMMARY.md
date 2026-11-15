---
phase: 01-contract-annex-scaffold
plan: 01
status: unified
autonomous: false
date: 2026-11-16
---

# Plan 01-01 Summary: CONTRACT.md contract annex

## What was built

`CONTRACT.md` at the repo root: the complete contract annex (16 sections, ~275 lines), **frozen 2026-11-16 at the owner review gate**. Content: error envelope + 13-code vocabulary + HTTP mapping (401/403 split) + partial-success rules; cursor pagination with per-class caps + 20-symbol guard; rate-limit contract (429 body, Retry-After, X-RateLimit-*, per-plan dimension, values = plan config per D-004); SSE stream contract (single-use 300 s tokens, 5-session cap, protocol-version first event, keep-alive, no-replay, one slow-consumer behavior: coalesce then close at 60 s saturation); unified status schema across quote payload/status endpoint/SSE events with `age_ms: {observation, source_time}`; closed payment (13 edges) + subscription (11 edges) transition tables with exercised/reserved annotations (R2) and the PLANNING.md:142 minimum edges; named admin routes with AuditEvent requirements; metric definitions (poll-success taxonomy) + alert definitions; per-endpoint examples (status, usage, checkout-session, stream-token, partial-success quotes); storage invariant verbatim (PLANNING.md:143); WS schemas as reserved appendix (Alternative H); Phase-0 pending values marked.

## Task status

| Task | Result |
|------|--------|
| 1: Draft CONTRACT.md complete | done |
| 2: Trace-back self-review (9 spec bullets + R2 + consistency) | done; 4 defects found and fixed |
| 3: checkpoint:human-verify (owner review gate) | resolved: approved 2026-11-16; annex frozen |

## Qualify results

- Section walk: 16 numbered `##` sections, 0 em dashes, 9 `reserved` annotations, minimum edges verified by grep.
- Trace-back: all nine spec API-surface bullets land with section cites; all four PLANNING.md:142 minimum edges present as table rows; every example matches the envelope and status schema; the code vocabulary covers every error the examples show.
- Pick-one clauses settled and stated: envelope `{data, errors, meta}`; slow-consumer = coalesce then close; stream token = single-use/300 s/5 sessions.
- Zero endpoint code in the repo (AC-5 precondition held at freeze).

## Acceptance criteria

| AC | Result |
|----|--------|
| AC-1 all annex sections present | met |
| AC-2 transition tables closed + annotated (R2) | met |
| AC-3 D-004 encoded, age_ms naming, unified status, WS reserved | met |
| AC-4 storage invariant verbatim + pending markers | met (3 marked placeholders; rules complete without them) |
| AC-5 owner review gate passed, annex frozen | met |

## Decisions

D-009 (owner sequencing override: draft before Gate 0, freeze at review gate) — DECISIONS.md + STATE table. The pick-one clauses are annex-normative (owner approved at the gate); overturning them later is a version bump + changelog entry.

## Deviations (auto-fixed, verified)

- 13 section headers written at `###` instead of `##` (heading-ladder drift); caught by the section-walk verify, promoted in place.
- One em dash in the status header; fixed.
- One false-start sentence (§6 slow-consumer) and a missing vocabulary row (`slow_consumer`); caught by the Task 2 trace, fixed.
- Deviation from the plan's task-1 skeleton worth recording: the plan said envelope shape "or the PRD-consistent shape — pick one"; PRD §9.3's `{data, errors, meta}` was adopted (PRD-consistent), and `meta.request_id` added as a new correlation requirement.

## Deferred Items

Generated view of `.paul/DEBT.toml`:

| ID | Title | Status |
|----|-------|--------|
| DEBT-001 | Operator presale assets before any deploy | waiting (event-gated) |
| DEBT-002 | L-002 experiment on the next design build | waiting (phase:01) |

Phase 0 exit still gated on: 9/9 `ops/phase0` operator gates + DEBT-001. The annex's `pending Phase 0 gate-NN` placeholders fill from those same gates.

## Reflect and RSI

- reflect: two candidate findings filed. L-006: long documents drift heading levels in one-pass writes; verify the ladder by grep before claiming done (this loop: 13 of 16 headers at `###`). L-007: long-form Write calls can emit corrupted/false-start content (hits=2: 00-01's garbled CSV example row, 01-01's false-start §6 sentence); re-read the artifact or run a structural check before treating it as landed. cstack-reflect pass run at APPLY; no reusable-instruction edits proposed.
- rsi: no new candidates; DEBT-002 (L-002 pattern experiment) remains pending its design-build trigger. L-006/L-007 need no experiments (mechanical generation facts; verify on next occurrence).

## Close-out counts

rules: +0 · decisions: +1 (D-009) · learnings: +2 added (L-006, L-007), 0 bumped, 0 promoted · debt: +0 added, 0 discharged

## Open risk

None new. The annex is frozen but NOT yet implemented: 01-02 (compose + CI) and Phase 2+ endpoints implement it. The `pending Phase 0 gate-NN` placeholders stay non-normative until the operator gates fill them.

## Next-phase readiness

Plan 01-02 (docker-compose files + CI pipeline, green from first commit) can start immediately: it depends on this plan's file existing, which it does. Phase 0 evidence gates remain operator-owned.
