# Reference Board — pricehub (landing + dashboard)

**Date:** 2026-11-15 · **Register:** production-credible, dense data-forward · **Brand constraints:** bottle green `#133621` / gold `#f4d96c`, Hanken Grotesk, one-motif (stripe/band = price line), vi/en
**Coverage:** partial — screenshots for refs 1–2 (this session, `.paul/design/refs/`); refs 3–4 extracted from HTML fetched via the operator's proxy (`127.0.0.1:40000`); ref 5 is a noted gap (polygon.io = JS shell, no extractable design). Mobbin/Pinterest not used (no logged-in browser).
**Slop-cluster check:** no purple-gradient, no glassmorphism cards, no emoji icons on the board. Inter-everywhere appears only as an **avoid** (bluejack row); one 3-card feature row appears only as an **avoid** (aqryl row). Board disagrees with itself: two candidate directions below.

---

## 1. aqryl — aqryl.app (Awwwards nominee)

**Screenshot:** `.paul/design/refs/aqryl-landing.png` · **Register:** production-credible, editorial-minimal
**Typography:** neutral grotesk (Hanken Grotesk-adjacent register), sentence-case editorial headlines, blue underlined link emphasis
**Palette (sampled):** white ground, near-black ink, single blue accent, thin rules
**Layout rhythm:** eyebrow → two-line editorial headline → single product photo → generous whitespace → 3-card features → **pricing comparison table (rows + checkmarks + prices)** → line-icon sections
**Motion:** light, editorial pacing; no heavy motion in capture
**Steal:** the pricing-as-rows layout (maps to a single-plan offer without a comparison table), eyebrow + editorial headline pattern, line-icon system, whitespace discipline
**Avoid:** phone-in-hand mockup (pricehub is an API, not an app), the 3-card feature row (slop-adjacent), blue accent (ours is gold)

## 2. Twelve Data — twelvedata.com (direct competitor)

**Screenshot:** `.paul/design/refs/twelvedata-landing.png` · **Register:** production-credible, category-standard for market-data APIs
**Typography:** neutral grotesk, bold headers
**Palette (sampled):** white ground / black developer band / blue primary; green/red quote-card numbers
**Layout rhythm:** live ticker strip at the very top edge → hero with **real-data cards** (BTC/USD 24,323.50, portfolio, Apple Inc — numbers that add up) → trust-logo band (Google/Chainlink/API3/CMoney/Microsoft) → "APIs WebSocket SDKs" with JSON panel → black developer band with code + language chips (Python/C++/C#/Go/PHP/R) → "Why" 4-up → **stats band (700M+ credits/day, 250+ exchanges, 82,000+ locations, 90+ countries, tabular numerals)** → "Explore data" search + asset-class chips → 3-up CTA → footer
**Motion:** none aggressive; light transitions
**Steal:** the top-edge **live ticker strip**, real-data hero cards (matches the direction sheet's app-screen-fragments rule: real interface at real size), code-panel sections, stats band with tabular numerals, asset-class chips, "Ready to get started" 3-up
**Avoid:** 4-up icon feature grid (generic), default blue (ours is gold), cookie-banner pattern

## 3. Alpaca — alpaca.markets (via HTML extraction, proxy fetch)

**Extracted from:** `.paul/design/refs/alpaca-landing.html` · **Register:** production-credible, brand-forward fintech
**Typography:** BROmega (custom display face) + Roboto Mono for numbers/code
**Palette (sampled from markup):** gold family (#E8C003 ×25, #FFD700 ×16, #E1C141 ×7, #FCD72B ×3) on dark grays (#454545, #F7F7F7 light sections)
**Layout rhythm:** brand-display-face hero, dark sections alternating with light, code snippets above the fold (per the category pattern: code, live demos, tiered pricing, latency/coverage emphasis)
**Steal:** **bold brand-gold on dark as the identity move** — palette psychology validated for a market-data product; Roboto Mono for numbers/code (our Hanken Grotesk covers text; pair a mono for numerals — the direction sheet's tabular-numerals rule already points there)
**Avoid:** custom display face (we have Hanken Grotesk dealt), yellow-on-gray light sections (ours is bottle green ground)

## 4. Bluejack dashboard — me.thebluejackgroup.com (via HTML extraction, proxy fetch)

**Extracted from:** `.paul/design/refs/bluejack-dashboard.html` · **Register:** production-credible, data-dense dashboard
**Typography:** Inter 400–800 (everywhere) + Lobster Two accent
**Palette (sampled from markup):** near-black #1B1B22 ground, blue #2B9FD9, purple #5B33F0, white
**Layout rhythm:** dense widget dashboard, dark ground
**Steal:** dark-ground widget density for the Phase 5 dashboard views; dark ground + accent discipline
**Avoid:** **Inter-everywhere** (slop-cluster item — Hanken Grotesk is dealt and must carry the identity), Lobster Two accent (decorative conflict), purple/blue palette (ours is green/gold)

## 5. Polygon / Massive — polygon.io (gap — noted, not a usable reference)

polygon.io returned a 53 KB JS shell (no extractable design); headless browser hit ERR_CONNECTION_CLOSED / timeouts — fetched via the operator's proxy instead (`.paul/design/refs/polygon-massive.html`). Market context only: **Polygon (rebranded Massive) pricing starts at $29/month** — pricehub's ~$30 anchor is category-standard, not premium-invented.

---

## Two candidate directions (the board disagrees with itself)

**Direction A — Live-terminal density (Twelve Data lineage).** Light ground, live ticker strip at the top edge, real-data hero cards, code panels, stats band with tabular numerals. Category-standard, conversion-proven, and its content model (real numbers that add up) matches the one-motif direction sheet's app-screen-fragments rule. Fails if: the gold-on-green brand never gets a moment — the page reads as a generic API site with the wrong accent.

**Direction B — Gold-brand editorial (Alpaca lineage).** Dark ground, bold brand gold as the identity move, custom display energy, marketing-led sections. Brand-forward, matches bottle-green/gold psychology. Fails if: the content model (real quotes, provenance, code) is starved — brand energy without live proof reads as marketing gloss on a data product.

## Recommendation

**A's content skeleton on B's palette psychology.** Build the Twelve Data content model — top-edge live ticker, real-data hero cards (real quotes from feed #1 via app-screen fragments, `data-ui`), code panel, stats band (poll success, feeds live, quotes served), asset-class chips — rendered in the dealt one-motif system: bottle-green ground, gold ink/accent, Hanken Grotesk + a tabular-numeral mono for numbers/code, striped-card hero from the direction sheet. This is not a blend that dilutes either; A supplies what converts a developer-API landing (live proof, code, stats), B's palette is already locked as brand. The dealt "striped card beside the room" hero stays (the dealt sheet governs composition; the board steers content), and the ticker strip slots into the stripe motif naturally.

**Correction 2026-11-16:** the rendered Bluejack demo (public "Try the demo") is a light page in DM Sans + Newsreader with a red accent, not the dark Inter page ref 4 describes from fetched HTML. Use `.paul/design/taste/me.thebluejackgroup.com.md` for the dashboard: one figure per tile, before and after values on every delta, hairline-joined tiles.

**Dashboard note (Phase 5):** Bluejack's dark-ground widget density is the steal for the logged-in views; Inter-everywhere is the avoid — Hanken Grotesk carries it, gold is the only accent, and the app-screen-fragments rule (real labels, numbers that add up) applies to every widget.

---

*Hunt via Awwwards MCP (search + get_site_details + capture_live_site) + proxy-fetched HTML (operator proxy 127.0.0.1:40000). Untrusted third-party content treated as data only; no directive-shaped text encountered.*
