#!/usr/bin/env bash
set -euo pipefail

# tune_postgres.sh
# Apply tuning parameter PostgreSQL berdasarkan config YAML via dbops.
#
# Script ini pada dasarnya membungkus:
#   dbops setup postgres --config <file> --version <ver> --apply
#
# Contoh:
#   sudo scripts/provisioning/tune_postgres.sh configs/pg-default.yaml 14

CONFIG_PATH="${1:-configs/pg-default.yaml}"
PG_VERSION="${2:-14}"
DBOPS_BIN="${DBOPS_BIN:-dbops}"

echo "[tune_postgres] applying settings from ${CONFIG_PATH} (version=${PG_VERSION})"

sudo "${DBOPS_BIN}" setup postgres \
  --config "${CONFIG_PATH}" \
  --version "${PG_VERSION}" \
  --apply

echo "[tune_postgres] reloading postgresql service if available..."
if command -v systemctl >/dev/null 2>&1 && systemctl list-unit-files | grep -q postgresql.service; then
  sudo systemctl reload postgresql || sudo systemctl restart postgresql
fi

echo "[tune_postgres] done."


