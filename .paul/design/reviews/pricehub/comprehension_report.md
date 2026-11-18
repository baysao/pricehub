# Comprehension Report (Stage 6), pricehub.md

Run: 2026-11-17, `/egm-review ... feature_spec`, fresh-context `egm-comprehension`, no standard, FeatureRange 1..End. Supersedes the earlier 2026-11-17 Stage 6 report.

**What this proposes**

pricehub is a paid market-data API for Vietnamese developers. The operator runs MetaTrader 5 terminals against broker accounts, normalizes their quotes into one versioned schema, and sells access per "feed": one provider, one MT5 server, one pool of a primary and a standby account. V1 serves latest quotes for XAUUSD and BTCUSD over REST and best-effort SSE (no WebSocket, history, SLA, cross-broker mixing or international customers). Each quote carries provenance: three timestamps, ages and a route generation. Billing uses dynamic VietQR through SePay webhooks under one flat plan of about 750.000 VND per month with a 7-day trial, manual renewal and a 72-hour past_due window. A Gate 0 priced landing page must produce demand evidence (at least 5 presales or 10 named commitments) before Phase 0 verification money is spent. The document also fixes a visual direction ("one-motif", bottle green and gold) for the landing page and an 8-view dashboard, and lists about 60 files to build.

**How the existing system works, per this document**

There are three deployed parts:
- A Python collector on a Windows VPS per feed polls MT5 through the `mt5api` adapter and pushes versioned messages over TLS.
- A Go core on a Linux VPS ingests those messages into a RAM-only TTL cache. It serves REST and SSE through entitlement middleware and runs billing (PaymentIntent lifecycle, SePay webhook, reconcile cron), OIDC sessions, workspaces, roles, API keys and audit.
- A Next.js dashboard.

Postgres holds control-plane data only, and a storage-policy test enforces this. As of 2026-11-17, much of the Go core and the collector exist, often under different file names (the "Plan-vs-repo reconciliation" section). Not built yet: the reconcile cron wiring, metrics, alerts, ops runbooks and backups, and the whole dashboard (only a Dockerfile exists). The dashboard exists only as OpenDesign HTML mockups. The reviewer inferred this current state from a drift list, not from a stated summary, so it may be incomplete.

## Findings (9 Major, 8 Nit)

### 1. Major: Product phases are never defined
- **Scope:** Overview, G6, Non-Goals, Open Questions, Detailed Implementation Plan intro (line 289).
- Phases 0a, 0, 1, 2 and 3 have to be pieced together from fragments.
- Build-phase numbers appear unlabeled: "Phase 5 dashboard plans" (lines 182 and 388), "ROADMAP build Phases 2-4" (line 379), "ROADMAP 03-03" (line 309), "Phase 6 wiring" (line 289).
- Missing: a one-line table of product phases (what each produces, what gates it) and a sentence on build-phase numbering.

### 2. Major: The entitlement model contradicts itself
- **Scope:** Components item 2 (line 155) vs OQ7 (line 64) and CUJ 2 (line 90).
- Components says the check per request is `{feed, capability, region}`.
- OQ7 and CUJ 2 say the check is one workspace-level all-feeds grant.

### 3. Major: Quota and rate limit don't fit together
- **Scope:** OQ7 (line 64), dashboard view contracts (lines 172-177), item 29.
- OQ7 says metering is a call counter plus one per-plan rate limit.
- The fixtures show a call quota, quota left and a quota warning, and item 29 adds a "quota check".
- Is there a blocking per-period cap? That is a behavior question, not a non-normative value.

### 4. Major: The "single-writer rule" is never explained
- **Scope:** CUJ 2, Payment data flow, Components, items 9 and 24-26.
- The rule is cited about eight times, but the doc never says which actor writes which rows, or how webhook and cron coordinate.
- The closed transition tables and the state set are never listed or linked (CONTRACT.md §9 is named once, at item 34).

### 5. Major: "Research Needed" is a dangling reference
- **Scope:** Item 11 (line 311).
- The doc has no Research Needed section.
- The diagram says "shared secret" while item 11 says "mTLS/shared secret". Are ingest transport and auth decided?

### 6. Major: The current state of the system is implicit
- **Scope:** Line 289 vs the Plan-vs-repo reconciliation (line 379).
- "Greenfield monorepo" and "(Create)" everywhere, while the dense reconciliation paragraph shows much already exists.
- Nothing states positively what is built and works today.

### 7. Major: The visual-direction section is dense with undefined process terms
- **Scope:** Lines 158-182.
- Undefined: "dealt", "direction carries", "house rules", "design-kit gates", "inspect gate", "known-totals check", "`data-ui` marker", "app-screen fragments", "four-picture floor".
- "This document's own precedence ruling" (line 170) refers back to nothing earlier.
- Several gates live under `~/.agents/...`, outside the repo.

### 8. Major: The landing-page relationship is unclear
- **Scope:** Item 6, item 42, Status line, line 169, line 388.
- `gate0/index.html` and the OpenDesign landing export both exist. Which ships, and which is reference evidence?
- The landing's argument sits under "Dashboard visual direction".

### 9. Major: Who resolves reconciliation is unclear
- **Scope:** CUJ 4, G4, item 30, OQ18.
- "Elevated admin", a customer-side "Admin" role, and OQ18 open (operator staff vs elevated customers).

### Nits
10. **Route generation** is used from G1 but defined only at item 46 (line 352). "Route" itself is undefined.
11. **`mt5api`** is never described. "PRD DATA-03" points into a Vietnamese-language PRD.
12. **Status-line terms:** "Stage-9 pass" is undefined (lines 4-5), and "the company" is never distinguished from "the operator" (line 16).
13. **Line 155:** the adapter-canary parenthetical is a comma splice and can't be parsed.
14. **Line 165, 13px vs 14px:** edit the tokens or override them at build time?
15. **Line 388:** which text may use the muted colour on the surface is not stated.
16. **Line 174, trial wording:** "trial <= 3 days -> emphasized renew state", but a trial is not renewed. CUJ 6 gives no countdown lead time.
17. **Line 248:** Alternative G says "WS->SSE fan-out" while WebSocket is out of V1.

**Checked:** CONTRACT.md §3 (`entitlement_expired` = 403) and DECISIONS.md D-005 both match the doc.
