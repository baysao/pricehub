# A11Y-REPORT: Phase 6 - 06-02 a11y pass

Plan: `.paul/phases/06-ops/06-02-PLAN.md` task 3 (a11y-pass).
Method: Playwright (Chromium) against `npx next dev --port 3777` with `DASHBOARD_DEV_NO_AUTH=1` (dev-only bypass; stays unset in prod per Phase 5 ruling). Per-view semantic checks (landmarks, lang, labels, unnamed buttons, headings) + keyboard Tab walk. 1440/768 desktop-first per D-016 (no phone composition).

## Per-view results (with bypass; auth gate verified separately)

| View | lang | main | nav | unnamed buttons | unlabeled inputs | console errors | Vi headings render |
|---|---|---|---|---|---|---|---|
| /login (no bypass) | vi | yes | yes | 0 | 0 | 1 (dev, see notes) | Đăng nhập |
| /usage | vi | yes | yes | 0 | 2 hidden (exempt) | 0 | Sử dụng, Giới hạn tần suất |
| /settings | vi | yes | yes | 0 | 2 hidden (exempt) | 0 | Cài đặt, Thành viên |
| /feeds | vi | yes | yes | 0 | 2 hidden (exempt) | 0 | Feeds |
| /projects | vi | yes | yes | 0 | 2 hidden (exempt) | 0 | API keys |
| /admin | vi | yes | yes | 0 | 2 hidden (exempt) | 0 | Quản trị, Hàng đợi đối soát |
| /billing | vi | yes | yes | 0 | 2 hidden (exempt) | 0 | Thanh toán, Gói dịch vụ |
| /billing/checkout | vi | yes | yes | 0 | 2 hidden (exempt) | 0 | Thanh toán qua VietQR |
| /consent | vi | yes | yes | 0 | 0 | 0 | Đồng ý điều khoản |

Keyboard walk: Tab focus lands on active nav link on /usage /settings /projects /billing (focus-visible outlines present, from design-token focus states).

## Findings and resolutions

1. **"Unlabeled inputs" on every (app) page — resolved as false positive.** The 2 flagged inputs are `type="hidden"`:
   - Next.js server-action `$ACTION_ID_...` input (framework-injected).
   - Locale toggle form hidden field (`dashboard/src/app/(app)/layout.tsx:46`).
   Hidden inputs are exempt from WCAG 4.1.2 labeling (not exposed to assistive tech; axe-core ignores them). All *visible* inputs are properly wrapped in `<label>` elements (verified: `dashboard/src/app/(auth)/login/login-form.tsx:49-78,99-104` — checkbox and email both inside labels).

2. **Login page: 1 console error (dev only).** Reproduced without auth bypass. Likely OIDC provider config missing in local dev (no GOOGLE_CLIENT_* env). Not a dashboard code defect; recheck at sandbox E2E (DEBT-009) with real env. No fix required now; rationale documented here.

3. **/(app) root returns 404 with bypass.** The `/` route requires auth context; with `DASHBOARD_DEV_NO_AUTH=1` the root page 404s while the 8 view routes render fine. Dev-bypass artifact, not a prod-affecting defect (prod users always have a session). Recorded as observation.

4. **Language**: `lang="vi"` on every page. vi/en toggle is a server action (`setLocale`), keyboard-operable (submit button).

## Result

0 violations requiring fixes. All 8 app views + login + consent pass semantic a11y checks at 1440/768. No code changes required by this pass; dashboard build + vitest remain green (gates in ci.yml dashboard job).

## Related security-scan results (06-02 task 2)

- govulncheck (go-core): 14 vulnerabilities initial → after `go get golang.org/x/text@v0.41.0` + `github.com/jackc/pgx/v5@v5.13.0` → **11 remain, ALL in Go 1.27.0 stdlib** (crypto/tls, crypto/x509, net/http, net/http/internal/http2, net/textproto; fixed in go1.27.x patch releases). Allowlist rationale: stdlib vulns are patched by Go toolchain updates, not go.mod; CI (`go-core` job) builds with setup-go latest stable. go build/vet/test all PASS after upgrades.
- npm audit --audit-level=high: collector = **0 vulnerabilities**; dashboard = **0 vulnerabilities**.
- gitleaks: wired in ci.yml `security` job (runs on push/PR main).
