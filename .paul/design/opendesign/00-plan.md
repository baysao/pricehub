# OpenDesign batches — pricehub dashboard (D4, 2026-11-17)

One project (`pricehub-dashboard`), one design system (dealt `one-motif`, seed `1031134619`,
values from `.paul/design/opendesign/pricehub-landing/tokens.json` — same source of truth as the
landing export). Two batches of 4, submitted sequentially over REST (BYOK headless; the MCP cannot
carry the provider key). Prompts are stored next to this plan (`dashboard-prompt-batch{1,2}.txt`).

Shell DNA (screens 2-4 of batch 1 and all of batch 2): left sidebar (Tổng quan / Feeds / API keys /
Sử dụng / Thanh toán / Cài đặt, + Quản trị admin-only), top bar with workspace + EN toggle,
surface panels joined by hairlines (rules, not floating cards), gold = the only accent.

## Batch 1 — auth + core surfaces (run 1)
1. login.html — Google login + ToS/privacy consent gate, VN-only copy point (OQ16)
2. overview.html — trial banner, 4 KPI tiles (one figure each), quickstart code panel, live quote fragment
3. feeds.html — feed-as-product rows, live/stale states, route generation (glossary), metadata verified-vs-unknown
4. api-keys.html — keys table (create/revoke labeled, secret shown once modal)

## Batch 2 — operational surfaces (run 2, same project, follow-up prompt)
5. usage.html — calls per key, from→to deltas (taste rule), quota state per metering unit (OQ7: call counter)
6. billing.html — flat plan 750.000₫, checkout (VietQR + amount + order code + countdown + 3-5s status polling), invoices, renewal countdown
7. settings.html — members/roles, locale toggle vi/en, account deletion
8. admin.html — reconcile queue (needs_reconciliation rows) + feed health (staff scope per OQ18 assumption)

Acceptance per batch: 80%+ screens acceptable, vi locale compliance (VND `750.000₫`), shared
sidebar/typography/card patterns, tabular mono numerals, dot+text status (never color alone).
