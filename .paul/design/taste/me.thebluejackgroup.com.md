Source: https://me.thebluejackgroup.com/#summary (public "Try the demo" view, no login; 1440x900, single page, captured 2026-11-16). Design track D2 for pricehub `dashboard`.
Use for structure, density and restraint only. The palette and type below are Bluejack's and are NOT adopted: pricehub keeps the dealt `one-motif` system (bottle green #133621, gold #f4d96c, Hanken Grotesk).
Correction to the reference board (ref 4, written 2026-11-15 from fetched HTML): the rendered demo is a light page set in DM Sans + Newsreader with a red accent, not a dark Inter page with blue and purple. The board's "dark-ground widget density" steal does not match what renders; this file replaces it for the dashboard.

# Design Map

## Spacing Scale
- Small steps: 4, 6 (most used), 8, 10px
- Block steps: 18, 22, 24, 30, 38px
- Tile grid: 4 x 292px, gap 0px, 1px rules between tiles

## Font Hierarchy
- KPI figure 72px / 800, DM Sans, tracking -2.88px
- Page title 36px / 800, tracking -1.08px
- KPI unit 32.4px / 800, accent color
- Narrative paragraph 30px / 500, Newsreader serif
- Row title 17px / 800
- Status link 15px Newsreader italic, underlined
- Body 14.5px / 400; delta 13.5px / 700
- Eyebrow 11px / 700 uppercase, tracking 1.76px to 1.98px

## Color Palette
- Ground #FDFDFB (81.8% of background area), panel #F8F8F5, surface #FFFFFF
- Text #14181E, secondary #565E68, muted #9AA1A9
- Positive delta #1E7A46
- Accent #C0392B (0.2% of area: one CTA, inline figures, KPI units)

## Image Ratios
- No content images; logo and avatar only. 27 SVG paths/canvas nodes are icons and status marks

## Component Tokens
- Radius: 3px, 4px (CTA), 10px (panels), 13px, 50% (avatar)
- Shadow: none on content; one multi-layer shadow on the floating concierge button
- Container 1168px; summary panels in two columns below the tiles
- Reused parts: eyebrow label, KPI tile (eyebrow, figure, caption, status line), change row (delta, title, from to values)
- Motion: 0.15s to 0.28s on transform, color, background; one cubic-bezier(0.2, 0.7, 0.3, 1); typed-in narrative; prefers-reduced-motion and :focus-visible present
- Alignment: left throughout

---

# Taste DNA

### Every change shows its before and after
- **Trigger**: When reporting that a metric went up
- **Decision**: Chose to print the raw from and to values under every percentage (2,765 to 3,992 emails; Up from 1,406) over a bare percentage or an arrow alone
- **Reason**: A percentage without its base cannot be checked; showing both numbers lets the reader verify the claim and judge its size
- **Evidence**: "44% Warmup volume / 2,765 -> 3,992 emails"; "41% Visits / 1,406 -> 1,977 visits"; tile caption "Up from 1,406" under 1,977

### One number per tile, at poster size
- **Trigger**: When laying out the four service tiles
- **Decision**: Chose a single 72px/800 figure with -2.88px tracking per tile, unit in the accent at 32.4px, over sparklines, mini charts or several small stats per tile
- **Reason**: The client opens the page to learn whether each service is on track; one large figure answers that at a glance
- **Evidence**: 4 tiles at 292px, one 72px figure each; units "%" and "/15" in #C0392B; one status line per tile (On course, Live, Recording, 6 positive)

### Rules instead of cards
- **Trigger**: When separating tiles and panels on a light page
- **Decision**: Chose 1px hairlines and a 0px grid gap with no shadow on any content block, over floating cards with drop shadows
- **Reason**: The tiles are parts of one report, not separate objects; shared edges read as a single sheet
- **Evidence**: grid template 292px x4 with gap 0px; the only multi-layer shadow is on the floating concierge button; radii stay between 3px and 13px

### Accent spent on figures only
- **Trigger**: When choosing where the brand red appears
- **Decision**: Chose to put #C0392B on inline figures, units and the single CTA, over colored headers, nav or tile backgrounds
- **Reason**: A reader skimming the page lands on the numbers that matter first
- **Evidence**: #C0392B covers 0.2% of background area (one button); red on "96%", "2,000", "123" and KPI units; positive deltas use a separate green #1E7A46

## What pricehub takes (structure only)
- Usage and billing views: every delta prints its from and to values (calls 12,400 to 15,100), never a bare percentage.
- Overview: one large figure per tile (calls this period, quota left, feeds live, days left), gold units on green, one status line each.
- Tiles share hairline edges in one sheet; the stripe motif, not shadows, carries emphasis.
- Gold goes on the figures that matter and the one primary action, not on headers or nav.
- Not taken: the serif narrative paragraph (pricehub is vi/en and developer-facing; a generated prose summary would need its own copy review).
