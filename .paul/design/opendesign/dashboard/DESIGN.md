# pricehub dashboard  -  Design System (8 logged-in views)

**Status:** QA-passed 2026-11-17 (8/8 views accepted, zero console errors, desktop 1440×900  - 
per-view PNGs beside this file as `dashboard-<view>-desktop.png`)
**Source:** dealt one-motif direction (seed `1031134619`, same system as the landing export at
`.paul/design/opendesign/pricehub-landing/DESIGN.md`) + Bluejack taste extract
(`.paul/design/taste/me.thebluejackgroup.com.md`, structure only) + spec
`.paul/design/specs/pricehub.md` → Dashboard visual direction + file plan items 44-51

## Atmosphere

The landing's bottle-green operations room carried into the logged-in app: everything is ground and
ink; gold is the single accent and the color of the figures that matter. The one motif  -  the price
line as a striped band  -  recurs as the active-nav indicator, KPI-tile top edges, and section
separators. Panels join into one sheet with hairlines (rules, not floating cards); nothing casts a
shadow at rest. No photography, no emoji, no blue/violet, no glassmorphism, no 01/02/03 indexes.

## Color

| Token | Value | Use |
|-------|-------|-----|
| `bg` | `#133621` | Page ground, sidebar |
| `surface` | `#1a4429` | Cards, tables, panels, quickstart/checkout blocks |
| `ink` / `accent` | `#f4d96c` | Headings, nav text, the figures that matter, buttons (solid gold, green text) |
| `muted` | `#b3a55e` | Hairline borders at 20% opacity; secondary text on `surface` only at ≥24px regular or ≥19px bold (18px regular is 4.446:1, below AA-normal's 4.5:1; WCAG large = 24px regular / 18.66px bold)  -  below that, `muted-light` `#c9bd6e` (5.8:1) |
| `muted-light` | `#c9bd6e` | Secondary text below 24px regular or 19px bold (never `muted` below those sizes on `surface`) |
| `accent-ink` | `#133621` | Text on gold buttons |
| live dot | `#f4d96c` | Collector/status dot  -  always dot + text, never color alone; degraded = muted dot + text ("Dữ liệu cũ" [Stale data]) |

Contrast rule unchanged from the landing: `ink` on `bg`/`surface` passes AA at all sizes; `muted`
on `surface` is reserved for large text.

## Typography

| Role | Face | Settings |
|------|------|----------|
| Display/headings | Hanken Grotesk 500 | sentence case, vi locale copy |
| Body | Hanken Grotesk 400 | 16px+, never below 14px (D-015) |
| Numerals/code | JetBrains Mono, `tabular-nums` | every price, age, count, key, order code, timestamp, endpoint, countdown |

## Layout

- App shell: left sidebar on `bg` (wordmark + nav), top bar (workspace name, EN toggle, avatar),
  content area panels joined by hairlines into one sheet
- Nav: Tổng quan / Feeds / API keys / Sử dụng / Thanh toán / Cài đặt (+ Quản trị admin-only);
  active item carries the striped-band indicator
- Page margins 12px; sections alternate ground/surface bands with 12-24px separation
- One radius (16px) everywhere; one button shape (solid gold pill-rectangle) everywhere;
  outline variant = hairline border + gold text, same radius
- Status is always dot + text; drawn chips for symbols (selected = gold outline)

## Component behaviors (from the accepted screens)

- **KPI tile band (overview):** 4 tiles hairline-joined under one shared striped top edge; one large
  mono figure per tile, gold unit, one status line (dot + text). Numbers follow the spec fixture
  (15.100 calls this period); no quota tile: V1 has no period call quota (OQ7).
- **Tables (api-keys, usage, billing, admin):** mono for keys/amounts/dates/codes; hairline row
  separators; labeled actions (Thu hồi / Xóa / Tải PDF / Xác nhận đã nhận / Hoàn tiền) as outline
  buttons; revoked rows muted with explicit status text ("đã thu hồi").
- **Usage:** per-key call counts (production-key 12.650 + staging-key 2.450 = 15.100 this period),
  the per-key rate limit (6.000 requests / 3600 s) and the 429 count (last 24 h); the first period
  shows "Kỳ đầu tiên" instead of deltas; no period quota (OQ7).
- **Checkout panel (billing):** drawn VietQR block, amount in large mono, order code in a copy field,
  mono countdown ticking, status row dot + text polling 3-5s, webhook-only-proof caption.
- **One-time secret dialog (api-keys):** native `<dialog>` with backdrop; mono secret in a copy
  field; warning "Sao chép ngay  -  khóa không hiển thị lần nữa"; explicit buttons.
- **Danger zone (settings):** hairline-separated "Vùng nguy hiểm" with explanation line and
  explicit-text outline button  -  never color-only signaling.
- **Buttons:** solid gold pill (16px radius, green text), hover = 8px striped-band overlay at the
  top edge; focus = 2px gold outline offset 2px; active = 90% scale; disabled = 40% opacity;
  outline variant for secondary/destructive-labeled actions.
- **i18n:** screens carry built-in `data-i18n` vi/en dictionaries; vi is the default locale
  (OQ11 assumption), EN toggle in the top bar.

## Motion

No self-running animation on the logged-in screens: the login ticker is a static sample row labeled
"dữ liệu mẫu" and the overview quote fragment is static. Only the checkout countdown ticks via JS.
Everything else is feedback-only. `prefers-reduced-motion` → everything static.

## Do / Don't

- Do: one gold button per view; hairline-joined panels; dot + text on every
  status; mono with tabular numerals for every figure.
- Don't: drop shadows, gradients, glassmorphism, blue/violet, emoji, ✓ characters, lorem,
  color-only status, `muted` below 24px regular or 19px bold on `surface`, device frames or
  fake grey-bar dashboards (app-screen fragments only), em dashes in copy.

## Explicit anti-pattern list (never ship)

Same list as the landing DESIGN.md: Inter-everywhere · default blue/violet · purple gradients ·
glassmorphism · emoji icons · 01/02/03 index numbers · drop shadows at rest · lorem ipsum ·
card grids above 3 items · photography other than real product fragments · `✓` characters ·
em dashes · `muted` below 24px regular or 19px bold on `surface`.

## Tokens

`tokens.json` (W3C DTCG) and `tailwind.config.js` in this folder mirror the canonical root
`design-tokens.json` (verified equal 2026-11-17); root stays the build-time source per spec
file-plan item 42. Generated screens carry their own inline CSS custom properties with these same
values.
