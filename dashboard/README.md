# pricehub dashboard

Next.js (App Router, TS, Tailwind) app for the logged-in pricehub dashboard. vi is the default locale (OQ11); en is kept. All user-facing copy lives in `src/i18n/{vi,en}.json`; no hardcoded strings in components.

## Design tokens

Root `../design-tokens.json` (W3C DTCG) is the single source of truth. Generated files (do not edit by hand):

- `tailwind.config.ts` (Tailwind theme values)
- `src/app/tokens.css` (CSS custom properties on `:root`)

Regenerate and verify:

```
npm run gen-tokens     # or: node scripts/gen-tokens.mjs (also runs as npm prebuild)
npm run verify-tokens  # asserts generated values equal design-tokens.json
```

## Commands

```
npm install
npm run dev    # dev server
npm run build  # production build (runs gen-tokens first)
```

## Layout

- `src/app/layout.tsx`: html/body, fonts (Hanken Grotesk, JetBrains Mono via next/font), locale-aware metadata
- `src/app/(app)/`: app shell (sidebar nav, top bar, content grid) + placeholder page; view screens come with plans 05-02..05-04
- Locale is carried in the `ph_locale` cookie (set by the top-bar toggle server action), default `vi`
