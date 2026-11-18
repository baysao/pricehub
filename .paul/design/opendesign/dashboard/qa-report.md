# Dashboard screens — browser QA record (2026-11-17)

Method: every exported screen opened in the browser (obscura/Chromium) at 1440×900, screenshot
reviewed per view, `browser_console_messages` checked per page. Tooling: obscura browser MCP +
playwright CLI for the saved PNGs. This is the record the spec's "Browser QA passed (zero console
errors, 8/8 views)" claim cites; the inspect gate (DEBT-012) is a separate, still-pending check.

| View | Render | Locale | Console | Notes |
|---|---|---|---|---|
| login | pass | vi ✓ | clean | ticker JS ticks live values (first capture caught crossfade mid-frame); bid < ask held |
| overview | pass | vi ✓ | clean | KPI band adds up (15.100 + 84.900 = 100.000); quote fragment `gen 2 · feed-001`; REST\|SSE tabs |
| feeds | pass | vi ✓ | clean | live vs stale dot+text states; drawn chips; gen glossary line |
| api-keys | pass | vi ✓ | clean | masked mono keys; revoked row muted; `<dialog id="secretDialog">` opens (`open:true` verified in DOM — obscura cannot composite the top layer into captures) |
| usage | pass | vi ✓ | clean | from→to deltas (12.400 → 15.100 (+2.700)); quota bar; 600 req/min line |
| billing | pass | vi ✓ | clean | VietQR panel, order code, ticking countdown, 3–5 s status line, webhook-only-proof caption |
| settings | pass | vi ✓ | clean | role chips, locale toggle, Google row, danger zone verified via DOM text checks |
| admin | pass | vi ✓ | clean | reconcile queue deltas (thiếu 1.000₫ / thừa 30.000₫), feed health 99,2% (1.240/1.250), dot+text |

Limitations recorded: desktop viewport only (1440×900 — no mobile composition captured; 390 is a
gated width under DEBT-012's future inspect run); the one-time-secret dialog verified via DOM
state, not pixels (capture-tool top-layer limitation); screenshots saved as
`dashboard-<view>-desktop.png` beside this file. Zero console errors on every page checked.
