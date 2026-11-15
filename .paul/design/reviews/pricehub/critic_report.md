# Critic Review — pricehub.md (Stage 7)

Reviewers: egm-design (feature-spec + visual-design standards), egm-structural (feature-spec standard), egm-style (style lens). Target: FeatureRange, lines 1..259. Compiled from three independent fresh-context reviews; cross-lens consensus noted.

## Cross-lens consensus (flagged independently by all three)

- **The ASCII architecture diagram (lines 114–139) is corrupted and must be redrawn, not patched.** Broken box borders, content welded into borders ("TLS / out-bound only" labels mid-line), the reconcile cron drawn inside the SePay box on the wrong host, the dashboard arrow pointing into UsageCounter (the dashboard does not write usage), the status page floating unconnected, stray fragments. All three reviewers judged it semantically misleading, not just ugly. (design M1, structural M1, style B1)

## egm-design (feature-spec + visual-design standards)

**Verdict:** feature-spec standard largely met (alternatives exemplary, non-goals explicit, goals honestly conditional, six CUJs complete). **Visual-design standard: FAIL.**

- **B1 (Blocker) — No build gate with an exit code exists for the rendered surface.** No lint/inspect/scenes invocation, no viewport widths, no production-build rule, no FAIL/WARN handling, no token-gate ownership ("lint/inspect judge the rendered page; validate_tokens/contrast judge the source of truth"). A check that cannot fail reports unfinished work as done.
- **M2 — Idea Rule unmet:** no stated idea sentence, no competitor test, subject-owned idea unused. "Price line as stripe" reads true for any aggregator console (category furniture). pricehub's own property is provenance/staleness on every number (three timestamps, data age, route generation bumps) — never used as the composition device. Subject inventory (8–12 pricehub-only things) never assembled.
- **M3 — No claims-per-section, no copy deck, dropped sections unrecorded.** showcase/testimonial/footer silently dropped from the dealt seven; testimonial is the dangerous omission (zero customers + invented quotation = factual misrepresentation in production). Delete testimonial explicitly or reserve for real Gate 0 quotes.
- **M4 — The one live thing unnamed** (per surface), no no-script fallback; dashboard playground not bound as live proof.
- **M5 — No imagery plan:** hero needs "one full-height photograph of the room" — pricehub has no room; imagery class unassigned; dealt photo set mood-matched not subject-matched; licence/credit handling unstated; sample data unmarked.
- **M6 — States/responsiveness unspecified:** no interactive states (hover/focus/pressed/disabled/accessible names), no responsive ruling (PLANNING says "mobile not MVP target" vs the dealt sheet's mandatory mobile compositions — conflict unrecorded), no number-display rules in-range, no stale/unavailable visual treatment despite staleness being the headline honesty claim.
- **M7 — Dashboard app-screen dealing referenced but not recorded:** no seed, no output path, no reprint command for the eight primary views; "styled once" unauditable.
- **m1 — Goal-critical prerequisites compressed out:** Google OAuth consent screen must be published to Production (G3 depends on it); SePay free tier caps at 50 inbound txns/month then 120k VND/mo (G4 rides this cap) — neither mentioned in-spec.
- **m2 — Continuous-ops labor has no in-spec pointer** (hour bands, PLANNING → Operations).
- **Nits:** G5 enumeration under-reports the checklist (8 of 11 rows); G1 reads as if both symbols guaranteed (should be "the feed's verified subset of {XAUUSD, BTCUSD}"); slow-consumer fork unverifiable until annex exists (consider naming coalesce as default); QR "15–30 min" upper bound needs validation against SePay's actual TTL (qr.md notes 15-min availability in one VietQR API flow); missing CUJs for member/role management and API-key revocation ("revoked keys fail instantly" is a PLANNING acceptance item with no journey).

**Passes recorded:** Alternatives Rule exceeded (A–I with reasons + honesty); Visual Alternatives Rule met (seed + rejections with reasons); Non-Goals/Goals/CUJs met; cross-reference accuracy verified (palette/type/seed match direction.json; fee figures match qr.md; egress arithmetic correct; OQ1–18 match PLANNING.md; expired-but-paid hole closed in CUJ 4).

## egm-structural (feature-spec standard)

**Verdict:** mandatory sections present, heading hierarchy clean, Alternatives Rule satisfied; two structural problems significant enough to fix before approval.

- **M1 — Architecture diagram malformed and semantically misleading** (consensus; ownership/topology misread from the figure). Redraw.
- **M2 — The spec claims contract closure it does not possess.** "Closed transition tables", "one slow-consumer behavior fixed", "401/403 body fixed", "status unified" — the defining artifact (CONTRACT.md) does not exist, and the audited range contains no state list, no edges, no error-code vocabulary, not even the nine/six state names. CUJ 5 consumes `degraded`/`unavailable` enums defined nowhere. Reviewing "In Review" means approving promises, not decisions. Either inline short versions (state lists, minimum edges, the one slow-consumer choice) or stop describing them as closed/fixed until the annex exists.
- **m1 — Stream-token cap attribution contradicts itself** (CUJ 3 "capped per OQ7" vs everywhere else "per contract annex"; OQ7 governs pricing/quota, not token mechanics).
- **m2 — "API token"/"API key"/"stream token" drift;** SSE delivery mechanism unnamed (can the stream token go in the query string, the only practical EventSource option, or is that forbidden?).
- **m3 — "Elevated admin" used as if defined;** not one of the five roles; OQ18 may create a platform-admin role outside the five.
- **m4 — Alternative C and Non-Goals line stale after Alternative H ruling** ("dropping WS/dashboard/RBAC/i18n" lists WS among deferred components; "REST + polling only" predates the SSE decision).
- **m5 — One payment object, three unlinked names:** PaymentIntent ↔ "payment order" ↔ checkout-session mapping never stated.
- **m6 — Same-artifact naming drift:** "ack-async 30s" vs "ack-then-async"; "webhook-fail" vs "webhook-failure" (alert-rule names must match exactly — they become metric/alert definitions).
- **m7 — Storage-invariant boundary asserted by slogan:** the load-bearing metadata carve-out (request/route/usage/billing metadata may persist) lives only in PLANNING.md; the spec should carry it verbatim.
- **m8 — No References section** despite ~20 external citation IDs.
- **Nits:** G5 parenthetical under-reports the checklist; "three timestamps" never named; Alternative C lists Cons before Pros; NFR subsections are bold bullets not H3; orphaned specifics (15–30 min absent from annex inventory; ~1,000+ streams limit with no derivation); Risks & Mitigations is the weakest-met standard area (demand risk appears only via G6/Alternative A); response examples stand in for any machine-readable schema (no OpenAPI-style artifact in deliverables).

## egm-style (style lens)

**Verdict:** goals/non-goals/CUJs traceable; writing repeatedly defers decisions with slashes and ranges, reuses single words for distinct things, assumes external context without pointers. One blocker.

- **B1 (Blocker) — Corrupted diagram** (consensus).
- **M2 — "Provider" carries two unreconciled meanings** (broker behind a feed vs payment provider; name SePay in every payment sense).
- **M3 — Admin-role vocabulary drift** (workspace Owner / Billing Admin / elevated admin / operator staff / elevated customers — populations never reconciled).
- **M4 — Contradictory deployment unit:** diagram says "per feed" VPS, text says "one or two terminals per consolidated 4 GB VPS" — affects infra sizing; state the unit once.
- **M5 — Three unreconciled capacity numbers in one bullet** ("thousands of idle" vs "~1,000+ known limit" vs 500-stream arithmetic) — state one planning ceiling, demote the rest.
- **M6 — Scope contradiction on VN-only:** Non-Goal settled vs OQ6 still asking to confirm — reconcile.
- **M7 — Undecided values written as decisions via ranges** (15–30 min, 3–5 s, 5–15 min) — mark as "default X, configurable Y–Z" or move to OQs.
- **M8 — Decision-by-slash without selection rules** (`degraded`/`unavailable`, 401/403, coalesced **or** dropped — predicate wrong: events are coalesced, consumers are dropped; Telegram/Lark never resolved).
- **M9 — Load-bearing terms undefined at first use** (paying-customer trigger defined 200 lines after first use; single-writer rule never defined in-range; contract annex = CONTRACT.md only discoverable at line 268; three senses of "verified"; "three timestamps"; "named commitments").
- **M10 — Internal process jargon with no reachable referent** (Goldfish/EGM/dealt/house rule/app-screen dealing command; consider moving design direction out of "Technical Plan (Architecture)").
- **M11 — Ungrounded evaluative claims carrying the product case** ("uneconomical" unquantified, "brittle", "cannot easily subscribe" hedged, "cheap high fan-out", "well within provider limits", "tolerable but pointless") — replace with figures or delete.
- **Nits (12–19):** colloquial verbs in normative sentences (bumps/lands/sweeps/wired); formatting inconsistencies (Bid/Ask vs bid/ask, Product-B vs Product B, backtick drift); unexpanded abbreviations (i18n, CRUD, RBAC, nav); reference hygiene (unlocated "per the template's rule", "per the quickstart", unstated arrow convention, inconsistent OQ deadline tags); misfiring compressions ("(Owner)" reads as a name; "an open question cannot grant anything"); redundant restatement of normative wording invites drift (state each invariant once, canonically, and reference it); dense sentences (95-word opener; bullet the core module list); undefined-at-point-of-use terms that exist elsewhere (must-SAY checklist, best-effort — cite the defining section).

## Stage 7 severity summary

| Lens | Blocker | Major | Minor | Nit |
|------|---------|-------|-------|-----|
| design | 1 | 7 | 2 | 5 |
| structural | 0 | 2 | 8 | 7 |
| style | 1 | 10 | — | 8 |
| **consensus** | diagram corruption (×3) | contract-closure claims ×2 lenses; Gate-0-instrument/definition gaps ×2 | | |

No redesign required anywhere — the fixes are document work: redraw the diagram, inline or stop-claiming the closed contracts, add the build gate + idea sentence + copy/imagery/state decisions for the rendered surface, and sweep terminology to one canonical vocabulary.
