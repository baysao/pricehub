# Critic Report (Stage 7), pricehub.md

Run: 2026-11-17, `/egm-review .paul/design/specs/pricehub.md feature_spec`. Reviewers per round: egm-design (feature-spec-standard + visual-design-standard), egm-structural (feature-spec-standard), egm-style. Resolution log per round: `goldfish_review_report.md`. Supersedes the earlier 2026-11-17 report.

## Outcome

Accepted at the 5-round cap (agent ruling under R-8; the egm-review-loop question "accept, continue past the cap, or return to drafting" resolved as accept). Rounds 4 and 5 raised no Blocker except round 4's stream-auth finding, which is escalated (OQ20, DEBT-017). Not converged: round 5 still raised Majors.

| Round | Blockers | Majors | Clean |
|---|---|---|---|
| 1 | 1 | 37 | no |
| 2 | 3 | 28 | no |
| 3 | 2 | 24 | no |
| 4 | 1 | 18 | no |
| 5 | 0 | 19 | no |

## Escalated to the operator
*   OQ19: build spend ahead of Gate 0 has no recorded ruling (also why Alternatives A-C are deferred, not rejected).
*   OQ20 / DEBT-017: customer backends cannot mint stream tokens (session-only in CONTRACT.md §6 and code); usage fields missing from CONTRACT.md §14; CONTRACT.md §13 wording on poll success.
*   Ratify D-017 and D-018 (agent rulings) with the revision approval.

## Open at the cap (carried by DEBT-019 to D6 and build Phase 5 planning)

Major, design:
1. Rate limit is per key and keys are uncapped, so N keys give N times the per-plan limit; usage view lacks current-window usage (from `X-RateLimit-*`).
2. Usage baseline compares a partial period with a full one; subscription period vs usage period relation undefined; V2 lacks the expected renewal date; percent precision undefined.
3. Admin actions "Ghép với đơn" (no CONTRACT route) and "Ghi nhận hoàn tiền" (CONTRACT §9 rows reserved until OQ9) are not buildable in V1; P8 "Xác nhận đã nhận" needs its evidence input and short-pay rule.
4. Playground reconnect: token re-mint, retry limit, slot release among the 5 sessions; `slow_consumer` and mid-stream `entitlement_expired` states; playground tabs can starve integrations if OQ20 shares the cap.
5. Fixture lacks provider, server and metadata fields, a partial-metadata variant, contract-shaped feed ids, and the broker-naming rule for the dashboard under D-017.
6. Base fixture has no per-view expected strings; no timestamp, relative-time or age-unit format rule.
7. No visual hierarchy for problem states and no lead figure per view (the overview mockup is four equal tiles).
8. Accessible names for icon-only and abbreviated controls are delegated to a DESIGN.md section that has none.
9. The 768 composition is claimed but neither described nor evidenced; the phone checkout has no mockup.

Major, structural:
10. UI material (Visual direction, Dashboard screens, Disclosure map) sits inside Technical Plan; suggested own H2.
11. Dashboard split across "Visual direction → Dashboard" (H4) and "Dashboard screens" (H3).

Major, style:
12. Comma splices left by the em-dash conversion (for example lines on cache TTL, latency guarantees, WS non-goal).

Applied at the cap (mechanical or contract-mandated): item order 60-62, Disclosure-map cross-reference, unbalanced parenthesis, G4 name in Alternative E, FAIL may not be defended (standard's Gate Rule), reconciliation completeness note for items 61-62, "market closed" status label and the session-open condition on `stale` (CONTRACT.md §7), "Đang hoạt động" for `available`, "Gate 0 instrument" defined.

Nits from round 5 are recorded in the reviewer reports only.
