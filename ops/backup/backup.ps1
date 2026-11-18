# pricehub Postgres backup (Phase 6 06-01): timestamped pg_dump with retention.
# Run on the prod host (Windows):  powershell -File ops\backup\backup.ps1
# Env: POSTGRES_CONTAINER (default ph-prod-postgres-1), POSTGRES_USER (default pricehub),
#      RETENTION_DAYS (default 14).
# Output: ops\backup\ph-backup-YYYYmmdd-HHmmss.sql

param(
    [string]$PostgresContainer = $env:POSTGRES_CONTAINER,
    [string]$PostgresUser = $(if ($env:POSTGRES_USER) { $env:POSTGRES_USER } else { "pricehub" }),
    [int]$RetentionDays = $(if ($env:RETENTION_DAYS) { [int]$env:RETENTION_DAYS } else { 14 })
)

$ErrorActionPreference = "Stop"
$stamp = Get-Date -Format "yyyyMMdd-HHmmss"
$outDir = Join-Path $PSScriptRoot "."
$outFile = Join-Path $outDir "ph-backup-$stamp.sql"

if (-not $PostgresContainer) { $PostgresContainer = "ph-prod-postgres-1" }

Write-Host "Backing up container '$PostgresContainer' (user $PostgresUser) to $outFile"
docker exec $PostgresContainer pg_dump -U $PostgresUser --no-owner --no-privileges pricehub | Out-File -FilePath $outFile -Encoding utf8

$size = (Get-Item $outFile).Length
if ($size -lt 1KB) {
    Write-Error "Backup file is suspiciously small ($size bytes) - check container name and credentials."
    exit 1
}
Write-Host ("Backup written: {0} ({1:N0} bytes)" -f $outFile, $size)

# Retention: delete backups older than N days
$cutoff = (Get-Date).AddDays(-$RetentionDays)
Get-ChildItem -Path $outDir -Filter "ph-backup-*.sql" |
    Where-Object { $_.LastWriteTime -lt $cutoff } |
    ForEach-Object {
        Write-Host "Removing expired backup: $($_.Name)"
        Remove-Item $_.FullName -Confirm:$false
    }
Write-Host "Backup complete. Retention: $RetentionDays days."
