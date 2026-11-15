// pricehub - Tailwind theme from tokens.json (W3C DTCG).
// Source of truth: .paul/design/opendesign/pricehub-landing/DESIGN.md
// Authored manually 2026-11-15 (@google/design.md v0.4.0 produced empty output
// in this environment - same values, authored from the same DESIGN.md).

/** @type {import('tailwindcss').Config} */
module.exports = {
  theme: {
    extend: {
      colors: {
        bg: "#133621",
        surface: "#1a4429",
        ink: "#f4d96c",
        accent: "#f4d96c",
        muted: "#b3a55e",
        "muted-light": "#c9bd6e",
        "accent-ink": "#133621",
      },
      fontFamily: {
        display: ["Hanken Grotesk", "sans-serif"],
        body: ["Hanken Grotesk", "sans-serif"],
        mono: ["JetBrains Mono", "Roboto Mono", "monospace"],
      },
      borderRadius: {
        DEFAULT: "16px",
      },
      spacing: {
        margin: "12px",
        section: "12px",
        band: "24px",
        stripe: "28px",
        "band-h": "56px",
      },
      fontSize: {
        "step-small": "clamp(13px, 12.6px + 0.1vw, 14px)",
        "step-body": "clamp(16px, 15.5px + 0.25vw, 19px)",
        "step-lead": "clamp(20px, 18px + 0.7vw, 26px)",
        "step-head": "clamp(28px, 20px + 2.8vw, 44px)",
        "step-display": "clamp(56px, 40px + 6vw, 120px)",
      },
      transitionDuration: {
        crossfade: "1.6s",
        "crossfade-hold": "5.5s",
        ticker: "30s",
      },
    },
  },
};
