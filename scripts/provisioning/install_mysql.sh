#!/usr/bin/env bash
set -euo pipefail

# install_mysql.sh
# Instalasi MySQL di bare-metal/VM dan apply konfigurasi via dbops.
#
# Contoh:
#   sudo scripts/provisioning/install_mysql.sh configs/mysql-default.yaml 8.0
#
# Argumen:
#   $1 - path ke file config YAML (mis. configs/mysql-default.yaml)
#   $2 - versi MySQL (mis. 8.0)

CONFIG_PATH="${1:-configs/mysql-default.yaml}"
MYSQL_VERSION="${2:-8.0}"
DBOPS_BIN="${DBOPS_BIN:-dbops}"

echo "[install_mysql] config=${CONFIG_PATH} version=${MYSQL_VERSION}"

sudo "${DBOPS_BIN}" setup mysql \
  --config "${CONFIG_PATH}" \
  --version "${MYSQL_VERSION}" \
  --secure \
  --apply

echo "[install_mysql] enabling and starting mysql/mysqld service (if available)..."
if command -v systemctl >/dev/null 2>&1; then
  if systemctl list-unit-files | grep -q mysql.service; then
    sudo systemctl enable mysql
    sudo systemctl restart mysql
  elif systemctl list-unit-files | grep -q mysqld.service; then
    sudo systemctl enable mysqld
    sudo systemctl restart mysqld
  fi
fi

echo "[install_mysql] done."


