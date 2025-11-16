#!/usr/bin/env bash
set -euo pipefail

# check_mysql_health.sh
# Jalankan dbops health mysql dan cetak hasil.
#
# Variabel lingkungan:
#   MYSQL_HOST, MYSQL_PORT, MYSQL_USER, MYSQL_PASSWORD, MYSQL_DB
#   OUTPUT_FORMAT: text|json|prometheus

DBOPS_BIN="${DBOPS_BIN:-dbops}"
MYSQL_HOST="${MYSQL_HOST:-127.0.0.1}"
MYSQL_PORT="${MYSQL_PORT:-3306}"
MYSQL_USER="${MYSQL_USER:-root}"
MYSQL_PASSWORD="${MYSQL_PASSWORD:-}"
MYSQL_DB="${MYSQL_DB:-}"
OUTPUT_FORMAT="${OUTPUT_FORMAT:-text}"

ARGS=(
  health mysql
  --host "${MYSQL_HOST}"
  --port "${MYSQL_PORT}"
  --user "${MYSQL_USER}"
  --password "${MYSQL_PASSWORD}"
)

if [[ -n "${MYSQL_DB}" ]]; then
  ARGS+=(--db "${MYSQL_DB}")
fi

case "${OUTPUT_FORMAT}" in
  json)
    ARGS+=(--json)
    ;;
  prometheus)
    ARGS+=(--export-prometheus)
    ;;
  *)
    ;;
esac

echo "[check_mysql_health] host=${MYSQL_HOST} db=${MYSQL_DB:-'(none)'} format=${OUTPUT_FORMAT}"
"${DBOPS_BIN}" "${ARGS[@]}"


