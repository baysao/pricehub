# 06-01 SUMMARY: Alerting + runbooks + backups/restore drill (Wave 1)

**Plan**: 06-01 · **Phase**: 6 (Ops, hardening & sandbox exit) · **Completed**: 2026-11-18
**Loop**: PLAN ✓ → APPLY ✓ → UNIFY ✓ (single-plan wave; no parallel workers)

## Task statuses

| Task | Status | Qualified by |
|---|---|---|
| 1. alert-sidecar | done | go build/vet/gofmt clean; `go test ./internal/alerting/` ok (fake transport, no network) |
| 2. compose-wiring | done | alert-bot service replaced in docker-compose.prod.yml (build from go-core context) |
| 3. runbooks | done | 2 runbooks with symptom tables, escalation slot, pass/fail criteria |
| 4. backup-restore | done (drill BLOCKED → DEBT-029) | backup.ps1 + restore.md written; drill engine-blocked, see below |

## Acceptance criteria results

- **AC-1 PASS** — health-check failure dispatches via `Transport` interface; unit test uses fake transport asserting alert on failure transition and recovery message (no network).
- **AC-2 PASS** — TELEGRAM_BOT_TOKEN/CHAT_ID unset → Warn "degraded" and polling continues; never crashes (unit-tested; alertbot main exits cleanly in degraded mode).
- **AC-3 PASS** — ops/runbooks/3am-incident.md + ops/runbooks/reconcile.md: concrete commands, symptom-to-check tables (core down, readyz failing, DB down, webhook errors, collector stale), escalation contact slot `[điền trước khi triển khai]`, pass/fail criteria.
- **AC-4 PARTIAL — drill BLOCKED by engine (DEBT-029)** — backup.ps1 + restore.md complete and statically verified; the actual restore drill could not run: kiri engine WSL failure `WSL_E_USER_NOT_FOUND` (getpwnam(root) failed). Documented in .paul/phases/06-ops/BACKUP-RESTORE-DRILL.md with exact run-later steps. Drill results NOT fabricated.

## Deviations

- Compose alert-bot depends_on core-api only (plan said core+collector — no collector service exists in prod compose; collector runs as separate process, noted in comment).
- Restore drill recorded as DEBT-029 instead of executed (engine offline; operator-level WSL repair).

## Files

- go-core/internal/alerting/alerting.go + alerting_test.go (Transport interface, TelegramTransport, Checker transition-only alerting)
- go-core/cmd/alertbot/main.go + Dockerfile (env: ALERT_HEALTH_URLS, ALERT_POLL_INTERVAL, TELEGRAM_BOT_TOKEN, TELEGRAM_CHAT_ID)
- ops/compose/docker-compose.prod.yml (alert-bot service: build ../../go-core cmd/alertbot/Dockerfile, restart unless-stopped, env_file .env.prod optional)
- ops/runbooks/3am-incident.md, ops/runbooks/reconcile.md
- ops/backup/backup.ps1, ops/backup/restore.md
- .paul/phases/06-ops/BACKUP-RESTORE-DRILL.md (blocked status + run-later steps)
- .paul/DEBT.toml (DEBT-029 added)

## Next phase readiness

06-02 (canary + deploy pipeline + security scan + a11y) can start: no dependency on the drill. D-020 honored (alert sidecar, Telegram-first, degraded no-cred mode). D-017 honored (no broker names, no realtime claims in runbooks).

## Reflect and RSI

Deferred to phase close (06-03 is the last plan of Phase 6).

Debt gate at close of 06-01: overdue=0, waiting=12+1 (DEBT-029 open→waiting on trigger), open=0, done=16, dropped=0.
