# A11Y audit record: Gate 0 landing (gate0/index.html)

Phase 0 evidence record, written at phase close (2026-11-15). Every claim below cites a gate run from this phase; nothing is a recap.

## Machine gates (all re-runnable)

| Gate | Result | When |
|------|--------|------|
| kit `axe_audit.mjs` (WCAG 2.2 A/AA, axe-core) | **0 violations** | 00-01 unify + re-confirmed at phase close |
| kit `verify_states.mjs` (+ `--dark`) | **73/73 interactive elements pass WCAG AA in default, hover, focus** (both runs exit 0) | 00-01 unify + phase close |
| kit `verify_responsive.mjs` | **OK, no horizontal overflow 280→951px**, exit 0 | after the auto-track sweep |
| kit `validate_tokens.py` + `validate_contrast.py` on `design-tokens.json` | 26 tokens valid, contrast exit 0 | phase close (token file placed from the dealt direction's DTCG export) |
| kit `lint_hardcodes.py` | OK after sweep: 3 new values tokenized (`--qr-size`, `--control-h`), 22 export-owned layout constants marked `ds-allow-hardcode` citing D-006 | phase close |
| taste `lint.mjs` | 0 FAIL (1 sanctioned WARN: memo date padding) | apply |
| taste `inspect.mjs` | 9 FAIL / 6 WARN recorded as direction carries (D-006), each traced to DESIGN.md or an operator call | apply + 2 re-runs |

## Manual checks (browser evidence, obscura + playwright)

- Keyboard: radiogroup arrow navigation moves check + focus and syncs the builder output; tab order follows reading order; Enter submits; focus outline measured 2px `rgb(244, 217, 108)` with offset.
- Reduced motion: ticker animation `none`, hero renders, full presale flow completes with a phone contact.
- Screen-reader support: drawn checks carry `<span class="sr-only">có</span>`; live regions (`role="status"`, `aria-live="polite"`) announce the template and errors; the decorative FAQ tabs and duplicate ticker list are `aria-hidden`.
- Error surface: empty and malformed contact produce explicit vi sentences with `aria-invalid`, per DESIGN.md's inline-validation behavior.
- Motion posture: crossfade + pausable ticker only (D-006 carry); reduced-motion renders static hero and manually scrollable ticker; the hidden pause control under reduced motion is the recorded interpretation (D-007: no motion to pause).

## Interpretations and carries

- The 9 inspect FAILs are direction carries (D-006), not accessibility defects: mono data face, eyebrow labels, hairline bands, outlined chips/quote card, no photography, motion signature, sentence-band composition, 390px hero headline (protected copy).
- D-007's pause-control interpretation: a pause button with no motion to pause is a dead control; the static row is manually scrollable.

## Residual obligations

- DEBT-001 (operator assets) gates any deploy.
- DEBT-005 (guidance-mode security review) runs before Phase 0 exit; findings become DEBT rows.
- DEBT-002 (L-002 pattern experiment) fires on the next design build.
