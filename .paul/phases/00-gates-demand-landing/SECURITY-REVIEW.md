# Security review: presale surface (gate0/index.html)

Guidance-mode review per D-008, run 2026-11-15 at Phase 0 close-out. Scope: `gate0/index.html` (the Gate 0 instrument: per-feed submission builder, presale payment instructions, tracker). Profile: standard (config.md), guidance mode — no `findings.json` written; every confirmed finding stands on source evidence quoted here.

## Surface inventory

Single self-contained static file. Data flows: visitor contact (email/Zalo/phone) → client-side template → clipboard or mailto draft. **No network calls** except the Google Fonts CDN (stylesheet + font files). No storage: no localStorage, sessionStorage, cookies, or any persistence. No backend, no endpoints. Payment instructions are static; the only dynamic values are the memo code (deterministic from chip + date) and the composed template, both generated client-side.

## Findings

| ID | Sev | Status | Finding | Evidence |
|----|-----|--------|---------|----------|
| SEC-001 | medium | **fixed** | No Content-Security-Policy; the Google Fonts CDN stylesheet carried no style-src pinning (CSS injection/exfiltration class). | `<head>` had no CSP meta; only network dep is `fonts.googleapis.com` |
| SEC-002 | medium | **debt row (DEBT-006, blocking phase-00-exit)** | Dead Terms/Privacy/Status footer links (`href="#"` ×3) on a page that collects PII and prescribes real-money transfers: a compliance/honesty gap for a page taking real money. | `grep -c '<li><a href="#"' gate0/index.html` = 3 |
| SEC-003 | low | **fixed** | Host-side transport/framing headers (HTTPS/HSTS, `X-Frame-Options`/`frame-ancestors`) cannot be set in a static file. | Added to the README deploy note (Caddy example) |
| SEC-004 | info | noted | Memo code is predictable (`PH<FEED><YYMMDD>`): a same-feed same-day collision is possible; controlled by the README reconciliation procedure (exact amount + memo parse + bank sender name, which banks make non-spoofable). | README memo reconciliation + collision rule |
| SEC-005 | info | rejected | DOM XSS via the template/msg insertion — rejected: user text goes through `textContent` only; `innerHTML` receives static icon strings; mailto href is `encodeURIComponent`d; no storage, no eval. | page source |
| SEC-006 | info | rejected | PII exfiltration/storage — rejected: no network calls beyond the fonts CDN, no storage APIs used; the template the customer sends IS the record path (by design, D-005). | page source |

## Fixes applied this review (verified)

- **SEC-001:** meta CSP added (`default-src 'none'; style-src 'unsafe-inline' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; script-src 'unsafe-inline'; img-src 'self' data: https:; connect-src 'none'; base-uri 'none'; form-action 'none'`). Regression with CSP enforced: fonts load, full presale flow passes, zero console errors, zero failed requests. External scripts are now blocked by policy.
- **SEC-003:** README deploy note (HTTPS/HSTS + framing headers at the host).

## Debt rows written

- **DEBT-006** (SEC-002): real Terms/Privacy/Status destinations before the page takes real money — `kind = "decision"`, `owner = "owner"`, `blocking = "phase-00-exit"`; check = no `<li><a href="#">` remains in `gate0/index.html` (needle proven: 3 today).

## Rejected findings

SEC-005, SEC-006 (evidence above). No needs_validation records: nothing in this review required a validator run.

## Residual note

Coverage: guidance mode on the one shipped artifact of Phase 0. It is **partial coverage by definition** — it does not cover future Phase 1+ surfaces (auth, billing endpoints, ingest). Those get their own reviews at their phases.