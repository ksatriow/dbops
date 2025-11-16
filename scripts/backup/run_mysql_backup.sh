#!/usr/bin/env bash
set -euo pipefail

# run_mysql_backup.sh
# Wrapper untuk menjalankan dbops backup mysql.
#
# Variabel lingkungan:
#   MYSQL_HOST, MYSQL_PORT, MYSQL_USER, MYSQL_PASSWORD, MYSQL_DB
#   BACKUP_DEST, BACKUP_COMPRESSION (none|gzip|zstd)
#   BACKUP_ENCRYPT (true/false), BACKUP_ENCRYPT_KEY
#   MYSQL_USE_XTRABACKUP (true/false)

DBOPS_BIN="${DBOPS_BIN:-dbops}"
MYSQL_HOST="${MYSQL_HOST:-127.0.0.1}"
MYSQL_PORT="${MYSQL_PORT:-3306}"
MYSQL_USER="${MYSQL_USER:-root}"
MYSQL_PASSWORD="${MYSQL_PASSWORD:-}"
MYSQL_DB="${MYSQL_DB:-app_db}"
BACKUP_DEST="${BACKUP_DEST:-/backups/mysql}"
BACKUP_COMPRESSION="${BACKUP_COMPRESSION:-gzip}"
BACKUP_ENCRYPT="${BACKUP_ENCRYPT:-false}"
BACKUP_ENCRYPT_KEY="${BACKUP_ENCRYPT_KEY:-}"
MYSQL_USE_XTRABACKUP="${MYSQL_USE_XTRABACKUP:-false}"

set +o xtrace
echo "[run_mysql_backup] dest=${BACKUP_DEST} host=${MYSQL_HOST} db=${MYSQL_DB}"

ENCRYPT_FLAG=()
if [[ "${BACKUP_ENCRYPT}" == "true" ]]; then
  ENCRYPT_FLAG=(--encrypt --encrypt-key "${BACKUP_ENCRYPT_KEY}")
fi

XTRA_FLAG=()
if [[ "${MYSQL_USE_XTRABACKUP}" == "true" ]]; then
  XTRA_FLAG=(--xtrabackup)
fi

"${DBOPS_BIN}" backup mysql \
  --mode full \
  --dest "${BACKUP_DEST}" \
  --host "${MYSQL_HOST}" \
  --port "${MYSQL_PORT}" \
  --user "${MYSQL_USER}" \
  --password "${MYSQL_PASSWORD}" \
  --db "${MYSQL_DB}" \
  --compression "${BACKUP_COMPRESSION}" \
  "${ENCRYPT_FLAG[@]}" \
  "${XTRA_FLAG[@]}"

echo "[run_mysql_backup] done."


