---
gate: phase0-03
title: Standby and session policy
status: draft
owner: operator
updated: 2026-11-15
oq: OQ2
---

## What this artifact must answer

1. The warm versus cold standby ruling per feed.
2. The concurrent broker-session policy (how many logins per account are safe).
3. The monthly cost delta of the chosen standby option.
4. The verification labor estimate for the chosen option.

## Findings

[operator fills: findings]

## Decision

[operator fills: ruling]

## Failover drill procedure (DEBT-021(c))

Purpose: verify that a source-instance change increments route_generation (D-012) and that the standby takes over without data loss or silent corruption. Run quarterly or after any feed provisioning change.

### Pre-conditions

1. Primary feed (e.g. feed-001) is healthy: collector status = connected, heartbeat age < 5 s.
2. Standby feed (e.g. feed-002) is provisioned on a different source instance (different machine/broker login).
3. Dashboard is open at the feeds view; note the current `route_generation` value for each feed.
4. Operator has admin access to the MT5 broker terminal (to simulate disconnect) and to the core-api admin route.

### Drill steps

1. **Baseline capture.** Record:
   - `route_generation` for feed-001 (primary) and feed-002 (standby).
   - Last quote timestamp and value for each symbol on both feeds.
   - Collector status and heartbeat age for both feeds.

2. **Simulate primary failure.** Disconnect the primary feed's broker session (close MT5 terminal or revoke the login). Do NOT touch the standby.

3. **Observe failover.** Within 60 seconds:
   - Primary feed status should move to `stale` or `disconnected`.
   - Standby feed should continue serving (collector status = connected).
   - `route_generation` for the affected feed should increment by +1 (D-012: route_generation +1 on source instance change, including same-machine failover).

4. **Verify no data loss.** Compare the last quote before and after failover:
   - No gap in quote timestamps > 2× the poll interval.
   - No duplicate or out-of-order quotes.
   - `quality_flags` on affected quotes should be empty or contain only `stale` (not `gap` or `corrupt`).

5. **Verify glossary/disclosure.** The feeds view glossary panel must still render "gen tăng +1 khi máy nguồn đổi" and the route_generation value must match the backend.

6. **Restore primary.** Reconnect the primary feed's broker session. Verify:
   - Primary feed returns to `connected` status.
   - `route_generation` does NOT increment on restore (restore is not a source-instance change).
   - Standby can be decommissioned or kept as warm standby per the ruling in §Decision.

7. **Post-drill cleanup.** Record the drill result (pass/fail, timestamps, route_generation before/after) in the gate tracker. If fail: file a DEBT row with the failure detail.

### Evidence to capture

- Screenshot of feeds view before and after failover (route_generation visible).
- Backend log: collector disconnect/reconnect events with timestamps.
- `route_generation` values from `/v1/feeds/{id}/status` before and after.
- Quote gap analysis (max gap between consecutive quotes).

### Pass/fail criteria

- PASS: route_generation increments by exactly +1 on failover; no data gaps > 2× poll interval; standby serves within 60s; restore does not increment route_generation.
- FAIL: any of the above violated, or data corruption detected, or failover takes > 60s.

### Frequency

Quarterly, or after any feed provisioning change (new broker, new machine, new symbol set).

### Related

- D-012: route_generation +1 on source instance change (same-machine failover included).
- DEBT-021(c): this procedure.
- CONTRACT.md §7: feed status shapes.
