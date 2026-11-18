# Restore drill (Phase 6 06-01, AC-4)

Purpose: prove `ops/backup/backup.ps1` output actually restores. Run the drill
once per quarter and after any backup-script change. Record results in
`.paul/phases/06-ops/BACKUP-RESTORE-DRILL.md`.

## Drill steps (local kiri Postgres, D-010)

1. Take a backup of a running local stack:
   `powershell -File ops\backup\backup.ps1` (with POSTGRES_CONTAINER pointed at the local kiri container).
2. Create a scratch database (never restore over live data):
   `psql "$DATABASE_URL" -c "create database ph_restore_scratch;"`
3. Restore:
   `psql -d ph_restore_scratch -f ops\backup\ph-backup-<stamp>.sql`
4. Compare row counts source vs scratch:

```bash
for t in users workspaces payment_events entitlements; do
  a=$(psql "$DATABASE_URL" -t -c "select count(*) from $t;")
  b=$(psql ph_restore_scratch -t -c "select count(*) from $t;")
  echo "$t source=$a scratch=$b"
done
```

5. PASS when every compared table's counts match and the scratch DB serves a
   login (spot-check one user row). FAIL when counts differ or restore errors.
6. Cleanup: `psql "$DATABASE_URL" -c "drop database ph_restore_scratch;"`

## Prod restore (operator human action — never run automatically)

Same steps against prod with the operator's go-ahead; stop core-api first to
freeze writes, restore, smoke (health + auth + one quotes request), restart.
