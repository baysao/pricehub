Source: https://twelvedata.com/ (1440x900, single page, captured 2026-11-16). Design track D2 for pricehub `landing`.
Use for structure, density, spacing rhythm and restraint only. The palette and type below are Twelve Data's and are NOT adopted: pricehub keeps the dealt `one-motif` system (bottle green #133621, gold #f4d96c, Hanken Grotesk). A cookie banner covered the lower-left of every capture.

# Design Map

## Spacing Scale
- Base 10 for layout: 5, 10, 20 (most used, 101), 30, 50, 60, 90, 120px
- Second scale for components: 8, 16, 24, 48px
- Section spacing ~120px (footer padding-top 120px)
- Method: margins (h2 0 0 30px, h3 20px 0) and padding; no flex/grid gap

## Font Hierarchy
- Hero 46px / 64px line, Montserrat, 700 subject + 400 claim in one headline
- Section title 38px / 700
- Stat 30px / 700
- Card title 20px / 700; lead 20px / 400
- Nav 16px / 600
- Body 14px / 25px line, 400
- Ticker, prices, symbols 14px Roboto Mono
- Caption 12px

## Color Palette
- Ground #F7F8FA (42.9% of background area), surface #FFFFFF (28.2%)
- Dark band and footer #1D1D1F (21.7%), dark surface #3A3A40
- Text #212529 / #1D1D1F, white on dark
- Action #2469F0 (0.5% of area; links and CTAs only)
- Price up #56B7B5, price down #FF7070 (change values only)
- Cool-tinted neutral #ECEFF5

## Image Ratios
- No raster images above 80px; the hero uses data cards, feature icons are inline SVG

## Component Tokens
- Radius: 8px (fields, small cards), 16px (panels, hero cards), 100px (buttons, ticker chips), 50% (icons)
- Nested radius: 16px panel around an 8px search field
- Shadow: 0 20px 40px rgba(40,47,112,0.04), single layer, tinted navy; hero stack -50px 100px 120px rgba(60,78,125,0.14)
- Grid: content column ~1170px; hero two columns ~45/55; features 2x2 inside one white panel
- Reused parts: quote card (symbol, name, price, change), mono ticker chip, pill button, icon + title + 2-line feature
- Motion: 0.15s to 0.2s, opacity/transform ease-out; scrolling ticker; prefers-reduced-motion and :focus-visible present
- Alignment: left throughout (hero, features, footer)

---

# Taste DNA

### Figures in mono, sentences in sans
- **Trigger**: When the page had to show prices, symbols and percentage changes next to marketing sentences
- **Decision**: Chose a second family, Roboto Mono, for every figure over one sans family with tabular-nums
- **Reason**: A developer scanning a quote checks digit columns, and a monospaced face makes 3,426.00 and 1,799.74 line up without a table
- **Evidence**: Roboto Mono on 369 text nodes vs Montserrat 715; ticker strip and every card price in mono; sentences, nav and headings all Montserrat

### Product fragments instead of pictures
- **Trigger**: When the hero needed something on the right of the headline
- **Decision**: Chose four live-looking data cards (BTC quote, portfolio list with sparklines, AAPL detail with line chart, XAG/EUR OHLC table) over a photo, device mockup or illustration
- **Reason**: The buyer is evaluating the data itself; a card with Open 112.68 and Volume 183,055,376 proves coverage faster than any picture
- **Evidence**: zero `<img>` above 80px on the page; hero right column holds 4 cards and ~40 figures; decoration limited to inline SVG feature icons

### Color only means direction or action
- **Trigger**: When choosing where color appears on a mostly gray and white page
- **Decision**: Chose to reserve teal and red for price deltas and blue for links and buttons, over brand-colored section backgrounds or tinted cards
- **Reason**: In a market-data product a colored number is read as up or down; color spent on decoration would compete with that signal
- **Evidence**: #F7F8FA + #FFFFFF cover 71.1% of background area; #2469F0 covers 0.5%; #56B7B5 (57 nodes) and #FF7070 (28 nodes) only on change values

### Dense first screen, slow body
- **Trigger**: When balancing proof of depth against readability
- **Decision**: Chose to pack the first viewport with data (ticker strip plus four cards) and then drop to a 2x2 feature panel with 14px/25px lines and ~120px section spacing, over an even density from top to bottom
- **Reason**: The first screen answers "is the data real and broad"; the rest answers "why trust it", which needs reading pace instead of scanning
- **Evidence**: ~40 figures above the fold; feature panel holds 4 items, body 14px at 25px line-height; spacing values 90px and 120px

## What pricehub takes (structure only)
- Numbers in a tabular mono beside Hanken Grotesk (the spec already pairs a mono for numerals).
- Hero proof as `data-ui` app-screen fragments with real feed values, no photos or device frames.
- Gold and green carry the brand; price direction gets its own pair, used on deltas only.
- First screen dense (ticker strip in the stripe motif plus quote fragments), body at reading pace.
