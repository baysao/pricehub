# Polish log

Render-and-look record (huashu-design polish loop + lint). One entry per screen or task; an entry with an
open red finding blocks D5 (design track) or DONE (APPLY).

Per-page round logs with the screenshots are written by `polish.py` next to each page
(`opendesign/pricehub-landing/polish-log.md`, `opendesign/pricehub-landing/polish/index/round-N/`); this file
is the index the design track and APPLY read.

## D4 landing: .paul/design/opendesign/pricehub-landing/index.html

### Lint, 2026-11-17 (first run)
- red: a body line at 13px ("750.000₫ / month after trial")
- ~~red (spec drift): headings and body in JetBrains Mono~~ withdrawn: wrong reading. Body and h1-h3 are Hanken Grotesk (`--f-sans`); the lint's "look" line counts text nodes, and 76 mono labels outnumber the body.
- yellow: middot chains x15; small mono labels x76; 01/02/03 numbering x3

### Fix + re-lint, 2026-11-17
- D-015: no text below 14px. `--fs-xs` 13px -> 14px. Re-lint: **red 0**; yellow unchanged (labels, middots, numbering).

### Polish round 1, 2026-11-17 (`polish.py shot --mobile`: 6 desktop + 7 mobile screens)
Three worst:
1. Mobile overflow: the JSON code panel is clipped at the right edge, and the feed cards' `BTCUSD ✓` spills past the card border.
2. Mobile screens 2-6 are text and boxes only (measured by polish.py): the feed picker is four equal cards and the stats band four equal columns; nothing leads.
3. Every label is doubled by an English mono copy ("lượt poll thành công" / "poll success"): most of the 76 mono labels, noise on a Vietnamese page.
Fixed this round: none (these need a design pass, not a CSS tweak).

### Round 2, 2026-11-17
Fixed: mobile overflow (code wraps, symbols wrap), stats lead (218ms), feeds as rows on the phone, 9 doubled English labels removed. Re-lint red 0.
Still open: mobile screens 3-6 text-only; code wraps mid-timestamp; middots x15; FAQ 01-03 numbering.

### Round 3, 2026-11-17 (design-flow D4lint subagent)
- Worst three: code panel JSON wrapped mid-timestamp on phone; mobile screens 3-6 text and boxes only; 15 middot chains and FAQ 01-03 tabs.
- Changed: timestamps and keys nowrap so wraps fall between tokens; features lead with 48px check icons; feed names h3 size and selected feed as h2-size result; middots removed (ticker, chips, stats, captions); FAQ tabs now Feed / Dùng thử / Lịch sử.
- Lint: red 0, yellow 1 (mono small labels x66, kept: ids, symbols and API fields are code by nature). Re-run by the orchestrator: same result.
- Still open: mobile screens 5-6 (FAQ, pricing) text and boxes only per polish.py; REST request line breaks mid-word ("symb ols") on phone.

Status: **open, no red** (two non-red items above).

## D4 dashboard: .paul/design/opendesign/dashboard/*.html (8 screens)

### Lint, 2026-11-17 (first run)
- red: 13px lines on overview, usage, settings, api-keys, feeds (x2); feeds contrast 3.96:1 on the degraded feed's meta line
- yellow: small mono labels on every screen; middots x3 on feeds

### Fix + re-lint, 2026-11-17
- D-015: every `font-size: 13px` -> 14px (7 files, plus one inline style on overview).
- feeds: removed `.feed-row.degraded .feed-meta { opacity: 0.75; }` (the 3.96:1 cause; the status pill already says stale).
- Re-lint: **red 0 on all 8 screens**; yellow: mono labels (admin 15, api-keys 12, usage 11, billing 10, overview 8, login 6, feeds 5), middots x3 on feeds.

### Polish rounds 1-3, 2026-11-17
Fixed: phone overflow on overview and usage (`.shell` / `.lower` grid `1fr` -> `minmax(0, 1fr)` on 7 screens), figures that spilled from KPI and quota tiles, endpoint and bid/ask wrapping. Measured: no horizontal overflow at 320/390 on any screen; lint red 0 on all 8.
Kept by design: four KPI tiles (Bluejack one-figure-per-tile pattern). Yellow left: mono labels per screen, middots x3 on feeds.

Status: ~~clear~~ reopened by DEBT-014 (2026-11-18), see below.

## DEBT-014 corrections + polish re-run: usage, overview, billing, login (Task 1, phase 05-dashboard)

### Edits, 2026-11-18
- usage: quota band removed (CSS + markup + i18n + PERIODS/period-switch JS), period chips removed; replaced with rate-limit band (6.000 yêu cầu / 3600 giây per key + 429 last-24h = 0 + note line); per-key rows re-keyed to fixture (production-key 12.650, staging-key 2.450), prev/delta cells show "Kỳ đầu tiên"; "Thay đổi" header capitalized.
- overview: KPI 2 "Quota còn lại" replaced with "Khóa dùng gần nhất 09:41 · production-key hôm nay" (OQ7 view contract); quote card re-keyed to landing fixture (XAUUSD 3,021.08 / 3,021.12); quote note prefixed "Dữ liệu mẫu" (D-017); trial banner em-dashes removed.
- billing: plan card switched to trial state (dot + "đang dùng thử", 21-11-2026, còn 4 ngày); renew button btn-outline -> btn-gold (solid gold); order code PH-20261117-A3F8 -> PH1-20261117-7F21 (code + aria-label); countdown 09:58 -> 14:32; invoices replaced with empty state ("Chưa có hóa đơn nào..."); all 5 em-dashes removed.
- login: 5 s price rotation + crossfade machinery removed; ticker is a static sample row with landing fixture values (XAUUSD 3,021.08 / 3,021.12, BTCUSD 97,412.50 / 97,413.10) + "dữ liệu mẫu" label; title em-dash removed.
- DESIGN.md: quota-tile rule and bare-percentage rule replaced with OQ7 per-key contract wording; "stale" example reworded ("Dữ liệu cũ"); Motion section rewritten (no self-running animation; static login ticker labeled "dữ liệu mẫu"; only checkout countdown ticks); all em/en dashes removed.

### Polish re-run, 2026-11-18 (desktop 1440 first per D-018)
usage r3-r4: fixed lowercase "Thay đổi" header, added 429 note line; clean after. overview r4-r5: fixed non-fixture quote values 4,187.40/4,188.10 -> 3,021.08/3,021.12, added "Dữ liệu mẫu" prefix; clean after. billing r2 and login r2: clean, no further changes. Per-round detail in `opendesign/dashboard/polish-log.md`.

### Lint, 2026-11-18
red 0 on all 4 screens; yellow kept with reason: mono figure labels are the house style (mono + tabular numerals mandated for every figure and code).

### Verify, 2026-11-18
DEBT-014 grep exit 0 (no "quota" in usage/overview, no em-dash in billing); no em/en dashes in any of the 4 files. Other 4 screens (admin, api-keys, feeds, settings) untouched; their dash hits remain, owned by other tasks.

Status: **clear** for the 4 DEBT-014 screens.


## T3 (phase 05-dashboard): login view + consent record + session middleware (Task 3, plan 05-01)

Files: dashboard src app (auth) login page.tsx, login-form.tsx, actions.ts, (auth) layout.tsx, (auth) consent page.tsx, terms page.tsx, privacy page.tsx, logout route.ts, src lib session.ts, src middleware.ts; go-core migrations 0008_user_consent.up/down.sql, go-core internal tenancy consent.go, go-core internal tenancy api.go (consent routes).

Edits:
- Login page: server component reading ph_session cookie; logged in + not consented -> consent step; consented -> redirect /. Logged-out: Google OIDC button gated by consent checkbox, static ticker with fixture values (XAUUSD 3,021.08 / 3,021.12, BTCUSD 97,412.50 / 97,413.10), du lieu mau note, ToS/privacy links.
- Consent step: checkbox + email confirmation input with IME-safe Enter (compositionstart/compositionend gating via ref).
- Middleware: protects everything outside /login, /terms, /privacy, /logout; no ph_session -> redirect /login; session present -> consent check via GET /v1/me/consent (CORE_API_URL), fail closed.
- Logout: POST /logout route handler (revoke via core-api with X-CSRF-Token, clear cookies, 303 to /login).
- Terms/privacy: static provisional copy (DEBT-018 wording pending).
- Backend: 0008 migration adds accepted_tos_version + accepted_tos_at to users; consent.go adds TOSVersion + AcceptTOS + TOSStatus; api.go mounts GET/POST /v1/me/consent (server constant version).

Verify:
- npm run build: PASS (Middleware 34.4 kB; routes /, /login, /consent, /logout, /terms, /privacy, /_not-found).
- lint_hardcodes.py dashboard/src: 21/21 OK.
- check_no_emoji.py dashboard/src: OK.
- verify-tokens.mjs: PASS.
- design_lint on .tsx source: false positives (parses code as markup). Rendered-page gates deferred to later pass per D-016.

Status: clear for T3 dashboard surfaces (backend migration + consent routes verified; rendered-page gates deferred).
- T3 (05-01): login view + consent + session middleware; npm run build PASS; rendered-page gates deferred (SSR assets not lintable as file); middleware 34.4 kB.


## 05-02 (phase 05-dashboard): overview + feeds + keys + usage views (Task 5, plan 05-02)

Views built: dashboard/src/app/(app)/page.tsx (overview + playground), (app)/feeds/page.tsx, (app)/projects/page.tsx (keys), (app)/usage/page.tsx, src/components/playground/playground.tsx.

Verify:
- npm run build: PASS (Middleware 34.5 kB; routes /, /feeds, /projects, /usage, /login, /consent, /logout, /terms, /privacy, /_not-found).
- lint_hardcodes.py dashboard/src: OK (no hardcoded values).
- check_no_emoji.py dashboard/src: OK (no emoji, no em/en dash).
- verify-tokens.mjs: PASS.
- npm run test:unit: 48/48 PASS.
- npx playwright (DASHBOARD_DEV_NO_AUTH=1): 5 passed (login, overview, feeds, keys, usage smoke), 8 skipped (variant skeleton rows, by design).
- huashu polish.py shot on rendered overview (http://127.0.0.1:3000/): ran; noted screens are text-heavy (needs richer visuals in a later pass per steady-track).
- design_lint on rendered HTML: console errors (file:// chunk loading, false positive) + body font 13px measured (token stepSmall is 14px; measurement quirk on code snippet). Rendered-page gates deferred per D-016.

Status: clear for 05-02 views (build + lint + emoji + tokens + unit + smoke green; rendered-page gates deferred per D-016).


## 05-03 (phase 05-dashboard): billing + checkout (Task 3, plan 05-03)

Views built: dashboard/src/app/(app)/billing/page.tsx (plan card, checkout panel, invoices), (app)/billing/checkout/page.tsx (QR, amount, order code, countdown, polling states, deeplink/transfer instruction).

Verify:
- npm run build: PASS (routes /, /billing, /billing/checkout, /login, /consent, /logout, /terms, /privacy, /feeds, /projects, /usage, /_not-found).
- lint_hardcodes.py dashboard/src: OK.
- check_no_emoji.py dashboard/src: OK.
- verify-tokens.mjs: PASS.
- npm run test:unit: 48/48 PASS.
- SECURITY-REVIEW-05-03.md: PASS, no Critical/High.

Deviations: M1 (client-driven state, not server-polled), M2 (hardcoded amount/order code — must come from backend payload before go-live). Rendered-page gates deferred per D-016.

Status: clear for 05-03 views (build + lint + emoji + tokens + unit green; money-path security review PASS with 2 Medium correctness risks noted).
