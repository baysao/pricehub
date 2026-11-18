# BACKUP-RESTORE-DRILL (06-01 AC-4) — BLOCKED BY ENGINE

Date: 2026-11-18. Plan: 06-01 task 4. Status: **DRILL NOT EXECUTED — engine offline**.

## Why blocked

The local container engine (kiri, ruling D-010: kiri replaces docker locally) cannot start:

```
kiri ps -> error during connect: Get "http://%2F%2F.%2Fpipe%2Fkiri/v1.56/containers/json": No process is on the other end of the pipe.
kiri diag logs --engine --errors:
  <3>WSL (385948 - Relay) ERROR: CreateProcessParseCommon:1061: getpwnam(root) failed 5
  User not found. Error code: Wsl/WSL_E_USER_NOT_FOUND
```

`kiri daemon` / `kiri boot` print usage and exit 1; the WSL2 distro backing the engine cannot resolve its root user. This is engine/WSL-level breakage; repair is an operator-level action (wsl --shutdown / wsl --update / distro reinstall). Tracked as **DEBT-029** (trigger event:kiri-engine-repaired).

## What exists and is verified statically

- `ops/backup/backup.ps1` — pg_dump of the prod postgres container into `ops/backup/ph-backup-<timestamp>.sql`, refuses dumps < 1KB, retention cleanup (env: POSTGRES_CONTAINER, POSTGRES_USER, RETENTION_DAYS).
- `ops/backup/restore.md` — full drill procedure: backup → create scratch DB `ph_restore_scratch` → psql restore → row-count compare (users / workspaces / payment_events / entitlements) → drop scratch. Prod restore = operator human action.
- `ops/compose/docker-compose.prod.yml` postgres service already mounts `../../ops/backup:/backup`.

## Drill steps to run once engine is repaired (per restore.md)

1. `kiri compose -f ops/compose/docker-compose.prod.yml up -d postgres` (wait for pg_isready healthy).
2. `pwsh ops/backup/backup.ps1` → confirm dump file > 1KB in ops/backup/.
3. Create scratch DB `ph_restore_scratch`; `psql -d ph_restore_scratch -f <dump>`.
4. Compare row counts source vs scratch (users, workspaces, payment_events, entitlements). PASS = all match.
5. Drop scratch DB. Record result in this file (replace this BLOCKED section).

## Do-not-fabricate

AC-4 (restore into scratch DB with row counts matching) is NOT satisfied yet. The drill report gate discharges only through the actual drill (DEBT-029). No drill results are claimed here.
