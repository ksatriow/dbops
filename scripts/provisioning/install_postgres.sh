#!/usr/bin/env bash
set -euo pipefail

# install_postgres.sh
# Instalasi PostgreSQL di bare-metal/VM dan apply konfigurasi via dbops.
#
# Contoh:
#   sudo scripts/provisioning/install_postgres.sh configs/pg-default.yaml 14
#
# Argumen:
#   $1 - path ke file config YAML (mis. configs/pg-default.yaml)
#   $2 - versi PostgreSQL (mis. 14)

CONFIG_PATH="${1:-configs/pg-default.yaml}"
PG_VERSION="${2:-14}"
DBOPS_BIN="${DBOPS_BIN:-dbops}"

echo "[install_postgres] config=${CONFIG_PATH} version=${PG_VERSION}"

# Jalankan provisioning via dbops (akan install paket + generate config).
sudo "${DBOPS_BIN}" setup postgres \
  --config "${CONFIG_PATH}" \
  --version "${PG_VERSION}" \
  --apply

echo "[install_postgres] enabling and starting postgresql service (if available)..."
if command -v systemctl >/dev/null 2>&1; then
  if systemctl list-unit-files | grep -q postgresql.service; then
    sudo systemctl enable postgresql
    sudo systemctl restart postgresql
  fi
fi

echo "[install_postgres] done."


