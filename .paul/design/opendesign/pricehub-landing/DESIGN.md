# pricehub — Design System (Gate 0 landing + dashboard foundation)

**Status:** QA-passed 2026-11-15 (landing QA ~90%, zero console errors, desktop 1440 + mobile 390 verified — see `landing-desktop-full.png` / `landing-mobile-full.png`)
**Source:** dealt one-motif direction (seed 1031134619, `.taste-skill/direction.json`) + reference board recommendation (Twelve Data content skeleton in the one-motif system) + operator-confirmed copy

## Atmosphere

Quiet, dense, honest: a bottle-green operations room for market data. Everything is ground and ink; gold is the single accent and the color of all text on the ground. The one motif — the price line as a striped band — recurs as the hero card's top band, the ticker strip, and the section separators. No photography except real product fragments (`data-ui`, real labels, numbers that add up). No gradients, no drop shadows, no emoji, no blue/violet, no glassmorphism, no 01/02/03 index numbers, no thin decorative rules.

## Color

Single accent, explicit values (verified against the QA screenshots):

| Token | Value | Use |
|-------|-------|-----|
| `bg` | `#133621` | Page ground (bottle green) |
| `surface` | `#1a4429` | Cards, ticker, code panel, section surfaces |
| `ink` / `accent` | `#f4d96c` | All text on ground; buttons (solid gold, green text) |
| `muted` | `#b3a55e` | Secondary text on `surface` — only at ≥24px regular or ≥19px bold (18px regular measures 4.446:1, below the 4.5:1 AA-normal threshold; WCAG large text = 24px regular / 18.66px bold); for smaller secondary text use `ink` at 70% opacity or lighten to `#c9bd6e` (5.8:1) |
| `accent-ink` | `#133621` | Text on gold buttons |
| `live-dot` | `#f4d96c` | Collector-status dot (color never the only signal — always dot + text) |

Contrast rule: `ink` on `bg` and on `surface` passes AA at all sizes; `muted` on `surface` is reserved for large text only.

## Typography

| Role | Face | Settings |
|------|------|----------|
| Display | Hanken Grotesk 500 | sentence case, leading 0.9–1.1, two lines max per heading |
| Body | Hanken Grotesk 400 | leading 1.45–1.55, 16px+ body, never below 14px (D-015) |
| Numerals / code | Tabular monospace (JetBrains Mono or Roboto Mono) | all quotes, ages, stats, endpoints; `tabular-nums` enabled |

Scale (5 steps): `--step-small: clamp(13px, 12.6px + 0.1vw, 14px)` · `--step-body: clamp(16px, 15.5px + 0.25vw, 19px)` · `--step-lead: clamp(20px, 18px + 0.7vw, 26px)` · `--step-head: clamp(28px, 20px + 2.8vw, 44px)` · `--step-display: clamp(56px, 40px + 6vw, 120px)` (pricing figure and footer wordmark only).

## Layout

- Page margins 12px; hero split 50/50 with 12px gap (stacks at 390px)
- Sections: ground and `surface` bands alternate; 12px gaps, no large blank stretches (feature bands sit close — 24px separation, not half-screen gaps)
- One radius (16px) everywhere; one button shape (solid gold pill-rectangle, 16px radius) everywhere
- Ticker strip: full-width top edge, `surface` ground, monospace quotes with pause control ("Tạm dừng") and reduced-motion static fallback
- Feature sentence bands: full-width, hairline-separated, no index numbers, no icons
- Code panel: two tabs (REST | SSE), keyboard-operable, real endpoint shapes (`GET /v1/quotes/latest?feed_id=…&symbols=XAUUSD`, `POST /v1/stream-token`)
- Per-feed picker: four chips, drawn check marks (never ✓ characters), screen-reader text "có", selected = gold outline
- Stats band: 2×2 on mobile, 4-across on desktop, tabular numerals, number-above-caption

## Component behaviors

- **Buttons:** solid gold, green text, 16px radius; hover = 8px striped-band overlay at the top edge of the button (motif echo); focus = 2px gold outline offset 2px; active = 90% scale; disabled = 40% opacity
- **Quote card (`data-ui`):** surface ground, monospace figures, status row = dot + text ("collector connected"), route generation shown as "gen N"; all values real or realistically plausible, never lorem
- **Ticker:** CSS animation translating the quote row; `prefers-reduced-motion` → static row, pause control still present
- **FAQ cards:** stacked index-card overlap, tab on top edge (clip-path), one open at a time, first open on load, expand pushes cards below
- **Email CTA:** sentence with inline input (filled `surface` block, one line-height tall, ~7em wide) and final-word button; inline validation message replaces the input's bottom border color (gold = ok, error text = explicit sentence)

## Motion

Slow crossfade is the only signature move: the hero product fragment crossfades between two quote snapshots every 5–6s (1.6s fade). Everything else is feedback-only: hover/focus/active on controls, ticker translation (pausable), card open/close. `prefers-reduced-motion` → static first frame, ticker paused.

## Explicit anti-pattern list (never ship)

Inter-everywhere · default blue/violet · purple gradients · glassmorphism · emoji icons · 01/02/03 index numbers · drop shadows at rest · lorem ipsum or fake company logos · card grids above 3 items · photography other than real product fragments · `✓` characters (drawn checks only) · em dashes (project rule: colon/comma) · `muted` below 18px on `surface`.

## Additional tokens (from QA-verified page)

- Ticker item format: `SYMBOL bid / ask · age Nms · route gen N · BROKER` (monospace, muted broker label)
- Pricing figure: `750.000₫` set at `--step-display`, unit "mỗi tháng" at `--step-body`
- Feature bands carry no numbering; separation is a hairline `#b3a55e` at 20% opacity
