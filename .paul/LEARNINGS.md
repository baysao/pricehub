# Learnings

<!--
Rules (paul-unify enforces these; keep them in this header):
- One row per lesson. Before adding a row, look for one with the same cause:
  a hit on it bumps `hits`, it is not a new row.
- `hits` counts independent occasions. A restatement of the same evidence by a
  later reflect pass is not a new occasion and does not bump it.
- status: candidate | validated | rejected
  candidate -> validated only at hits >= 3, or on a passing check, an explicit
  user confirmation, or a reviewer confirmation (rsi: a passing experiment).
  Never on reflection alone.
- applies-to: the loop stage where the rule acts: plan | apply | verify | unify | research.
  paul-plan turns every candidate into a Verification check at that stage
  (research rows only on research plans) and every validated row into a plan Fact.
- Ceiling: at most 30 active rows; archive the oldest below "## Archive".
- Expiry: prune a validated row not hit in 5 plans (move it to the archive).
- Experiments: a candidate that needs a before-and-after test gets an rsi run;
  its record lives at `.paul/experiments/<id>.md`.
-->

| id | status | rule | applies-to | hits | last-hit | evidence |
|----|--------|------|------------|------|----------|----------|
| L-001 | candidate | When re-parenting markup out of the element that set its font-size, re-derive every em-based child's context first: children sized in em silently collapse to the new inherited size. Check computed font sizes of em-based children immediately after re-parenting. | apply | 1 | 2026-11-15 | 00-01: moving .cta-line out of .cta-sentence made .email 0.72em compute from 16px (input 92px wide) and .cta .btn 0.6em (9.6px text); measured 92px→230px / 9.6px→16px after scoped overrides (gate0/index.html). Inspector listed the 10px size but did not fail it. |
| L-002 | candidate | For design-gate clashes between dealt-direction decisions and house-rule lints: apply the lint's per-line ignore marker carrying the real reason + record one decision row naming every carry, instead of redesigning or silently suppressing. Compare friction vs redesign on one more design build before defaulting. | apply | 1 | 2026-11-15 | 00-01: lint 0 FAIL via 17 line-precise taste-skill-ignore markers (mono data face), inspect carries traced to DESIGN.md and recorded in D-006; direction untouched. Needs one more cycle (experiment deferred, DEBT-002). |
| L-003 | candidate | A grid container without an explicit template sizes its implicit auto track to content max-content and can overflow its container on narrow screens. Give every content grid an explicit `minmax(0, 1fr)` column at authoring time, and after re-parenting or measure changes re-run a real overflow probe at 280/320px. | apply | 1 | 2026-11-15 | 00-01 unify: three auto-track grids on one page (hero-body, pricing .inner, builder) each sized past their container; the 28ch h1 measure fix surfaced the first one. Fixed with explicit minmax(0,1fr) + chips 1-col and .btn wrap under 360px; verify_responsive then OK 280-951px. |
| L-004 | validated | After any fix motivated by one gate, re-run the full gate set: the gates share one artifact, and a fix validated by one meter is unvalidated by the rest. | apply | 1 | 2026-11-15 | 00-01 unify: the 28ch hero measure fix created the auto-track overflow that the kit responsive gate caught only because unify re-ran the wider gate set. Validated 2026-11-15: user-approved skill edits encode the rule in design-code, design-gate, and design-doctrine Project mode. |
| L-005 | validated | Author every gating check with a negative control (run it once against the state that must fail and watch it report not-discharged; for absence-greps prove the needle exists in the pre-state) and read its exit code from the bare command, never through a pipe. | verify | 2 | 2026-11-15 | 00-01 apply: a DEBT row check was initially un-failable (grep against a mangled needle). 00-02 unify: an exit code was asserted through a pipe (tail's exit recorded as the gate's) and re-verified bare; check.py's unlock path (9/9 to exit 0) was never exercised until the phase-close demonstration. Validated 2026-11-15: user-approved skill edits encode the method in paul-apply and paul-unify. |
| L-006 | candidate | Long structured documents drift heading levels when written in one pass: verify the ladder with a grep (`^## [0-9]` count vs intended sections) before claiming done. | apply | 1 | 2026-11-16 | 01-01: 13 of 16 CONTRACT.md section headers written at `###` instead of `##`; caught by the section-walk verify, promoted in place. |
| L-007 | candidate | Long-form Write calls can emit corrupted or false-start content mid-document (repeated fragments, broken sentences, malformed values). Re-read the written artifact or run a structural check before treating it as landed. | verify | 2 | 2026-11-16 | 00-01: GATE0-TRACKER.csv example row landed garbled (`2026-Example-Row 2026-11-16` in confirmation_date), caught by re-read. 01-01: CONTRACT.md §6 landed with a false-start sentence, caught by the Task 2 trace. |
| L-008 | candidate | Compose files that must validate in CI without env files use `required: false` env_file entries and `:-` interpolation defaults; `:?` fails `compose config` for any service, profiled or not, wherever no env exists. | apply | 1 | 2026-11-16 | 01-02: prod env_file + tunnel `:?` token would have failed the compose-validate job on a runner with no .env; relaxed to `required: false` + `:-`, both configs then validated green via kiri. |
| L-009 | candidate | `//go:embed` paths are package-relative and cannot reach parent directories: assets above the package need a shim file at the asset's owner directory exporting the embed.FS. | apply | 1 | 2026-11-16 | 02-01: cmd/core could not embed go-core/migrations; fixed with go-core/migrations.go (package core, `//go:embed migrations/*.sql`, var MigrationsFS) imported by main. |
| L-010 | candidate | A mock OAuth/OIDC provider must ECHO the nonce (and PKCE verifier) from the login request, not emit a hardcoded one: a fixed nonce makes the mismatch branch fail for the wrong reason and hides the real verification defect. | apply | 1 | 2026-11-16 | 02-01: integration callback test failed with "nonce mismatch" although verification was correct; the mock issuer carried its own nonce until the test set m.nonce = st.Nonce after login. |
| L-011 | candidate | When coverage stays below the gate, the uncovered branches are where defects hide: cover fault branches with REAL faults (rename tables away, kill dependencies) instead of synthetic mocks. Expect the fault matrix to find genuine error-mapping defects. | verify | 1 | 2026-11-16 | 02-02: the table-rename fault matrix caught a real defect the happy-path tests missed (write handlers collapsed all WorkspaceRole errors into 403 "not a member" — a DB outage would have reported an authorization failure, SEC-013); fixed to ErrNotFound->403 / others->500. |
| L-012 | candidate | `go test ./internal/...` runs packages in PARALLEL against one shared database: per-package cleanup (TRUNCATE ... CASCADE) races other packages' fixtures mid-test. Mirror the CI loop (sequential per-package runs) or scope cleanup rows to the package's own fixtures. | verify | 1 | 2026-11-16 | 02-02: tenancy cleanup truncated sessions/users CASCADE while auth tests ran on the same kiri postgres; auth's /v1/me went 401 mid-run. Sequential per-package runs (what the CI suites loop does) resolved it. |
| L-013 | candidate | A freshly recreated test postgres needs a readiness wait (pg_isready polling) before test runs: a 6-second sleep let one sequential run start against a socket that refused connections. CI's service healthcheck covers this shape; local loops need the wait. | verify | 1 | 2026-11-16 | 02-03: one sequential run failed auth against a just-recreated kiri postgres; -count=1 with a readiness loop passed all four packages. |

## Archive

| id | status | rule | applies-to | hits | last-hit | evidence |
|----|--------|------|------------|------|----------|----------|
