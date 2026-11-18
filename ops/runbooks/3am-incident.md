# 3AM Incident Runbook

When a Telegram alert fires (Phase 6 alert-bot sidecar, D-020), work top to bottom.
Escalation contact: [điền trước khi triển khai — operator name / phone].

## Pass/fail
- PASS: the failing symptom has a named check below that returns to normal, and the incident is noted in the ops log with start/end times.
- FAIL: a check cannot be restored within 30 minutes, or data is at risk — escalate immediately.

## Symptom-to-check table

| Symptom (alert subject) | First check | Command | If still failing |
|---|---|---|---|
| core-api down | Is the container up? | `kiri compose -f ops/compose/docker-compose.prod.yml ps core-api` | `kiri compose -f ops/compose/docker-compose.prod.yml up -d --build core-api`; then `kiri compose ... logs core-api --tail 100` |
| healthz/readyz failing | What does readyz say? | `curl -s http://localhost:8080/readyz` (expect `status: ready`) | `problems[]` names the cause: db → next row; config → check `.env.prod` (SEPAY_WEBHOOK_SECRET etc. set) |
| database down | Postgres healthcheck | `kiri compose -f ops/compose/docker-compose.prod.yml ps postgres` | `kiri compose ... logs postgres --tail 50`; if disk full: prune, then follow ops/backup/restore.md to restore to a scratch volume before touching prod data |
| webhook errors (SePay) | Billing logs for rejected callbacks | `kiri compose ... logs core-api --tail 200 | grep -i webhook` | Signature failures → verify SEPAY_WEBHOOK_SECRET matches SePay dashboard; 5xx → check `payment_events.signature_ok=false` rows and rerun per ops/runbooks/reconcile.md |
| collector stale / no quotes | (no dedicated service yet) — readyz db ok but quotes stale | check dashboard quotes endpoint timestamps | restart ingest plane per ops/phase0/gate-03-standby.md failover drill |

## Rules
- Never restore backups over live prod data without the operator's go-ahead (human-only action).
- All destructive container work uses kiri (D-010), never bare docker.
- After recovery, run one smoke: health + auth + one quotes request (same gates as 06-02 deploy pipeline).
