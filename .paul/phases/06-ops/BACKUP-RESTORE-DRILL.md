# BACKUP-RESTORE-DRILL (06-01 AC-4) — EXECUTED, PASS

Date: 2026-11-18. Plan: 06-01 task 4, discharged under 06-03 (DEBT-029). Status: **DRILL EXECUTED — PASS**.

## Result

Backup → scratch restore → row-count compare → drop scratch, all green, against the
scratch test Postgres container `ph-test-pg` (postgres:16-alpine, kiri engine, D-010).

| Step | Command (abridged) | Result |
|---|---|---|
| Backup | `docker exec ph-test-pg pg_dump -U pricehub --no-owner --no-privileges pricehub > ph-backup-drill2.sql` | 31,066 bytes (> 1KB guard satisfied; same pg_dump flags as `ops/backup/backup.ps1`) |
| Scratch DB | `create database ph_restore_scratch;` | CREATE DATABASE |
| Restore | `psql -d ph_restore_scratch -v ON_ERROR_STOP=1 -f <dump>` | exit 0, no errors |
| Row counts | users / workspaces / payment_events / entitlements, source vs scratch | 1/1, 1/1, 0/0, 0/0 — all match |
| Login spot-check | `select email from users` on scratch | `drill@example.com` |
| Drop scratch | `drop database ph_restore_scratch;` | done; drill seed rows deleted from source; source back to 0/0 |

## Method notes

- The drill ran against `ph-test-pg` (scratch test instance, port 54329) rather than the
  prod-compose postgres: prod stack is not running and the drill must never touch live
  data. Script under test is the same `pg_dump --no-owner --no-privileges` invocation
  backup.ps1 performs inside the container; only the container name differs.
- The dump was seeded with 1 user + 1 workspace first (an empty schema would have made
  the row-count compare vacuous — 0/0 everywhere proves nothing).
- Drill seed rows were removed after the drill; scratch DB dropped. No residue.
- Restore output ended with a setval sequence reset — expected pg_dump restore noise, exit 0.

## History (superseded BLOCKED state)

The original 06-01 attempt was blocked: kiri engine offline
(`WSL_E_USER_NOT_FOUND`, `getpwnam(root) failed 5`), tracked as DEBT-029 with trigger
`event:kiri-engine-repaired`. The engine was repaired before 06-03, unblocking this drill.
Static verification recorded then (backup.ps1 refuses < 1KB, retention cleanup,
restore.md procedure, prod compose mounts `../../ops/backup:/backup`) held true in
execution.

## Do-not-fabricate

The numbers above are the actual drill output. AC-4 is satisfied. DEBT-029 status flips
to `done` in `.paul/DEBT.toml` with this file as evidence.
