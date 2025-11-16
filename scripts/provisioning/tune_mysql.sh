#!/usr/bin/env bash
set -euo pipefail

# tune_mysql.sh
# Apply tuning parameter MySQL berdasarkan config YAML via dbops.
#
# Contoh:
#   sudo scripts/provisioning/tune_mysql.sh configs/mysql-default.yaml 8.0

CONFIG_PATH="${1:-configs/mysql-default.yaml}"
MYSQL_VERSION="${2:-8.0}"
DBOPS_BIN="${DBOPS_BIN:-dbops}"

echo "[tune_mysql] applying settings from ${CONFIG_PATH} (version=${MYSQL_VERSION})"

sudo "${DBOPS_BIN}" setup mysql \
  --config "${CONFIG_PATH}" \
  --version "${MYSQL_VERSION}" \
  --secure \
  --apply

echo "[tune_mysql] reloading mysql/mysqld service if available..."
if command -v systemctl >/dev/null 2>&1; then
  if systemctl list-unit-files | grep -q mysql.service; then
    sudo systemctl reload mysql || sudo systemctl restart mysql
  elif systemctl list-unit-files | grep -q mysqld.service; then
    sudo systemctl reload mysqld || sudo systemctl restart mysqld
  fi
fi

echo "[tune_mysql] done."


