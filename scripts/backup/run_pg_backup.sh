#!/usr/bin/env bash
set -euo pipefail

# run_pg_backup.sh
# Wrapper untuk menjalankan dbops backup postgres.
# Cocok dipakai di cron / Kubernetes CronJob.
#
# Variabel lingkungan:
#   PG_HOST, PG_PORT, PG_USER, PG_PASSWORD, PG_DB
#   BACKUP_DEST, BACKUP_COMPRESSION (none|gzip|zstd)
#   BACKUP_ENCRYPT (true/false), BACKUP_ENCRYPT_KEY

DBOPS_BIN="${DBOPS_BIN:-dbops}"
PG_HOST="${PG_HOST:-127.0.0.1}"
PG_PORT="${PG_PORT:-5432}"
PG_USER="${PG_USER:-postgres}"
PG_PASSWORD="${PG_PASSWORD:-}"
PG_DB="${PG_DB:-app_db}"
BACKUP_DEST="${BACKUP_DEST:-/backups/postgres}"
BACKUP_COMPRESSION="${BACKUP_COMPRESSION:-gzip}"
BACKUP_ENCRYPT="${BACKUP_ENCRYPT:-false}"
BACKUP_ENCRYPT_KEY="${BACKUP_ENCRYPT_KEY:-}"

set +o xtrace
echo "[run_pg_backup] dest=${BACKUP_DEST} host=${PG_HOST} db=${PG_DB}"

ENCRYPT_FLAG=()
if [[ "${BACKUP_ENCRYPT}" == "true" ]]; then
  ENCRYPT_FLAG=(--encrypt --encrypt-key "${BACKUP_ENCRYPT_KEY}")
fi

"${DBOPS_BIN}" backup postgres \
  --mode full \
  --dest "${BACKUP_DEST}" \
  --host "${PG_HOST}" \
  --port "${PG_PORT}" \
  --user "${PG_USER}" \
  --password "${PG_PASSWORD}" \
  --db "${PG_DB}" \
  --compression "${BACKUP_COMPRESSION}" \
  "${ENCRYPT_FLAG[@]}"

echo "[run_pg_backup] done."


