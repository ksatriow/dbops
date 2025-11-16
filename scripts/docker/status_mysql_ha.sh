#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
COMPOSE_DIR="${ROOT_DIR}/deployments/docker/mysql-ha"

echo "[status_mysql_ha] using dir=${COMPOSE_DIR}"
cd "${COMPOSE_DIR}"
docker compose ps


