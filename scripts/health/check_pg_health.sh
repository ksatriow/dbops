#!/usr/bin/env bash
set -euo pipefail

# check_pg_health.sh
# Jalankan dbops health postgres dan cetak hasil ke stdout (bisa dipipe ke log/alerting).
#
# Variabel lingkungan:
#   PG_HOST, PG_PORT, PG_USER, PG_PASSWORD, PG_DB
#   OUTPUT_FORMAT: text|json|prometheus

DBOPS_BIN="${DBOPS_BIN:-dbops}"
PG_HOST="${PG_HOST:-127.0.0.1}"
PG_PORT="${PG_PORT:-5432}"
PG_USER="${PG_USER:-postgres}"
PG_PASSWORD="${PG_PASSWORD:-}"
PG_DB="${PG_DB:-postgres}"
OUTPUT_FORMAT="${OUTPUT_FORMAT:-text}"

ARGS=(
  health postgres
  --host "${PG_HOST}"
  --port "${PG_PORT}"
  --user "${PG_USER}"
  --password "${PG_PASSWORD}"
  --db "${PG_DB}"
)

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

echo "[check_pg_health] host=${PG_HOST} db=${PG_DB} format=${OUTPUT_FORMAT}"
"${DBOPS_BIN}" "${ARGS[@]}"


