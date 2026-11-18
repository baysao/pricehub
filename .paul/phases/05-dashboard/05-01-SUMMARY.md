# 05-01 SUMMARY: Dashboard scaffold + auth/consent (Wave 1)

**Plan:** `.paul/phases/05-dashboard/05-01-PLAN.md`
**Phase:** 05-dashboard (Wave 1 of 4)
**Completed:** 2026-11-18
**Loop:** PLAN done -> APPLY done -> UNIFY pending

## Task statuses

| Task | Status | Qualified by |
|---|---|---|
| T1 Mockup fixes (DEBT-014) | DONE + QUALIFIED | task-1.log (10 lines), polish-log DEBT-014 section status clear, quota grep 0, dash grep 0, fixture values verified, design_lint red 0 (yellow kept: mono figure labels = house style) |
| T2 Dashboard scaffold | DONE + QUALIFIED | npm run build exit 0, verify-tokens PASS, lint_hardcodes 8/8 OK, check_no_emoji OK, validate_tokens 0 errors, i18n smoke vi/en PASS, T2 log present |
| T3 Login + consent + session middleware | DONE + QUALIFIED | 0008 migration up/down present, consent.go (TOSVersion/AcceptTOS/TOSStatus), consent routes in api.go (GET/POST /v1/me/consent), dashboard middleware/session/login/consent/terms/privacy/logout, polish-log T3 entry, build PASS (Middleware 34.5 kB), lint/emoji/tokens green, login smoke PASS (1 passed, 8 skipped) |
| T4 Typed contract client + formatter + fixture | DONE + QUALIFIED | vitest 48/48 PASS, lint_hardcodes 11/11 OK, check_no_emoji OK, verify-tokens PASS, fixture sums 12.650 + 2.450 = 15.100, decimal-string round-trips exact, npm run build exit 0, login smoke PASS (closed after T3 landed) |
| T5 Security guidance review | DONE | SECURITY-REVIEW-05-01.md written; verdict PASS; no Critical/High findings; two Medium (M1 fixed, M2 noted), four Low, four Info; no blocking debt rows |

## Acceptance criteria results

- AC-1 (mockup corrections, DEBT-014): PASS. Quota band/chips removed, rate-limit band with 6.000/3600 + 429=0; production/staging rows re-keyed 12.650/2.450; fixture tickers 3,021.08/3,021.12 and 97,412.50/97,413.10; trial banner dashes removed; login rotation removed; DESIGN.md OQ7 wording + Motion rewritten. Em/en dashes 0 across all 4 screens + DESIGN.md.
- AC-2 (scaffold): PASS. Next.js 15.5 + React 19 + TS5 + Tailwind 3.4 (pinned for tailwind.config.ts); token generator reads root design-tokens.json (W3C DTCG) and emits tailwind.config.ts + tokens.css; zero hand-copied values; vi default (OQ11) with en via ph_locale cookie; app shell per DESIGN.md; placeholder (app) page only.
- AC-3 (login + consent): PASS. Google OIDC button gated by consent checkbox; logged-in unconsented -> consent click-through step with checkbox + email confirmation input (IME-safe Enter via compositionstart/end ref); session cookie Secure/HttpOnly/SameSite; middleware protects (app) routes and fails closed on consent API error; logout route handler revokes + clears cookies + 303; IME composition does not submit.
- AC-4 (typed client): PASS. Envelope parse (code/message/errors[]), partial success returned not thrown, 429 -> RateLimitError with Retry-After + X-RateLimit-*; timeout/aborted/network/malformed_response kinds; page caps clamped; MAX_SYMBOLS 20.
- AC-5 (fixture + known totals): PASS. Fixture JSON base trial workspace + V1-V8 with precomputed expected answers, now pinned 2026-11-17T09:45:00+07:00; decimal-string only (formatPrice rejects number); fixture sums 12.650 + 2.450 = 15.100; all 8 variants threshold math verified; 8 test.fixme skeleton rows for later plans.

## Files modified (summary)

- dashboard/ (new): package.json, next.config.mjs (incl. /v1/* rewrite), postcss.config.mjs, tsconfig.json, .gitignore, scripts/gen-tokens.mjs, scripts/verify-tokens.mjs, tailwind.config.ts (generated), src/app/layout.tsx, src/app/globals.css, src/app/tokens.css (generated), src/app/(app)/layout.tsx, src/app/(app)/page.tsx, src/app/(app)/nav-links.tsx, src/app/(app)/actions.ts, src/app/(auth)/layout.tsx, src/app/(auth)/login/page.tsx, src/app/(auth)/login/login-form.tsx, src/app/(auth)/login/actions.ts, src/app/(auth)/consent/page.tsx, src/app/terms/page.tsx, src/app/privacy/page.tsx, src/app/logout/route.ts, src/middleware.ts, src/lib/session.ts, src/lib/api.ts, src/lib/contract-types.ts, src/lib/format.ts, src/i18n/*, tests/fixtures/workspace.json, tests/unit/{api,format,fixture}.test.ts, tests/vitest.config.ts, tests/playwright.config.ts, tests/known-totals.spec.ts, README.md
- go-core/: migrations/0008_user_consent.up.sql, migrations/0008_user_consent.down.sql, internal/tenancy/consent.go, internal/tenancy/api.go (consent routes appended)
- .paul/design/opendesign/dashboard/: usage.html, overview.html, billing.html, login.html, DESIGN.md, polish-log.md (opendesign copy)
- .paul/design/polish-log.md (appended T1 DEBT-014 section + T3 section)
- .paul/runs/05-01/: task-1.log, task-2.log, task-3.log, task-4.log
- .paul/phases/05-dashboard/: SECURITY-REVIEW-05-01.md, 05-01-SUMMARY.md

## Decisions recorded

- D-022 (2026-11-18): build ahead of Gate 0 (accepted build-ahead risk). Phases 2-4 code + dashboard design track + Phase 5 build proceed pre-Gate-0; machine evidence gates unchanged. (Recorded in DECISIONS.md + DEBT-020 flipped to done.)
- Tailwind pinned to 3.4 (plan mandates tailwind.config.ts; v4 create-next-app no longer emits it).
- Login/consent split: logged-out shows Google button gated by consent checkbox; logged-in unconsented shows consent click-through step at /login (reconciles mockup checkbox with spec item 44).
- ToS/privacy copy: static provisional pages (DEBT-018 wording pending); no invented legal text.
- Consent version is a server constant (tenancy.TOSVersion = "tos-v1-2026-11"); client cannot dictate.
- /v1/* proxied to core-api via next.config.mjs rewrite (so Google login button resolves).

## Deviations

- No worktree parallelism: .paul/design/opendesign/dashboard/, .paul/phases/05-dashboard/, and pricehub.md were uncommitted on main (operator policy auto_commit: false). Git worktrees would not contain plan inputs, so tasks ran as general subagents in the same working directory with disjoint file sets per wave. Recorded per apply-phase Step 1.6.
- T1 (first run) edited all 4 screens but wrote neither task-1.log nor polish-log index entry; re-run produced both; qualified on disk.
- T3 (first run) returned DONE with zero artifacts on disk; re-run (fresh subagent) completed migration + consent.go + routes, then a follow-up completed the dashboard files. Qualified on disk.
- T4 login smoke 404 on /login was the anticipated T3-parallel-landing case; re-run after T3 landed passed (1 passed, 8 skipped by design).
- modern-web-guidance had no guide matching "fetch error handling"; T4 implemented from the kit's js guide (recorded in task-4.log).
- admin.html, api-keys.html, feeds.html, settings.html still contain em/en dashes (outside T1's allowed file list; owned by other 05-dashboard tasks).
- Phone-width (390px) shots not re-taken for T1 (D-018 desktop-first respected).

## Modern Web Guidance applied

- T2: retrieved and applied modern-web-guidance topics "navbar" and "css" (nav links with aria-current, minmax(0,1fr) column, phone base with lg: layers).
- T3: retrieved sign-in form / autofill / form validation guides (context gathered in task-3.log; implemented IME-safe Enter, focus-visible outlines, autofill-friendly inputs).
- T4: attempted "fetch error handling" (no matching guide; retrieval errored on fetch/error/handling); implemented from the kit's js guide instead (recorded).

## Skill audit

- pstack: disabled in .paul/config.md (special_flows.pstack: disabled). Plan skills (poteto-mode, architect, interrogate, swarm, technical-writing, show-me-your-work, arena, how, why) NOT loaded. Non-pstack rows (uxui, design-research, paul-security) applied under their own rules.
- uxui preset: enabled (SPECIAL-FLOWS.md). Per-task rows (design-doctrine, design-tokens, modern-web-guidance, huashu-design, dashboard-design, design-taste-frontend) loaded at task start.
- Reflect: cstack (runs at phase's last UNIFY, not at APPLY).

## Deferrals (with landing conditions)

- T4: 8 test.fixme rows in known-totals.spec.ts -> replaced by real assertions in 05-02 (overview, feeds), 05-03 (api-keys, usage, billing), 05-04 (settings, admin) when each view ships.
- T4: Retry-After-aware 429 backoff/auto-retry not implemented (contract fixes header shape, not retry policy) -> landing: a view plan specifying retry behavior.
- T4: formatVnd throws on non-VND (VN-only V1 makes unreachable) -> landing: Phase 3 international customers.
- T3: ToS/privacy copy is provisional (DEBT-018 pending) -> swap when DEBT-018 lands.
- T3: real OIDC secrets at gate0 -> wire at Phase 0 exit (DEBT-001/009).
- T3: session refresh pending -> T5 / later plan.
- T1: admin/api-keys/feeds/settings still contain em/en dashes -> owned by other 05-dashboard tasks.
- T1: phone-width (390px) shots not re-taken -> later pass if required (D-018 desktop-first).

## Next phase readiness

Wave 1 (05-01) complete. Wave 2 (05-02 overview+playground+feeds+keys+usage, 05-03 billing+phone checkout, 05-04 settings+admin) ready to plan/apply. Wave 2 depends on T2 scaffold (done) and T3 auth (done). DEBT-012(b) (dashboard inspect run) discharges at 05-04 unify. DEBT-021(a) (staff gate) lands in 05-04 (AnyAdminRole -> staff gate in go-core/internal/tenancy/models.go).


## Reflect and RSI

Reflect skill: cstack (configured in .paul/config.md, preferences.reflect = cstack). This is Wave 1 of 4 for Phase 5, not the phase's last plan, so the full reflect pass is deferred to phase close (05-04 unify). This section records the deferred status per the unify skill.

- Reflect pass: deferred to phase close (reflect: cstack).
- RSI: deferred to phase close.
- Rules added: 0 (deferred). Decisions added: 0 new this unify (D-022 already recorded at plan time).
- Learnings: 0 added this unify (deferred to phase close; candidates to consider at close: subagent wrote files outside the stated file set without recording them; mock-OIDC smoke as a reusable verification pattern; decimal-string-only price handling).
- Debt: +3 artifact rows added (DEBT-022 dashboard code, DEBT-023 phases/05-dashboard docs, DEBT-024 design mockups/polish-log); DEBT-014 discharged (status done) by this unify. Counts: overdue=0, scheduled=0, waiting=13, open=0, done=8, dropped=0.
- UNIFIED != LANDED: 54 untracked files (dashboard/ code, .paul/phases/05-dashboard/, .paul/design/opendesign/dashboard/, plus modified tracked files) until the operator commits. Artifact debt rows DEBT-022/23/24 gate the commit.
