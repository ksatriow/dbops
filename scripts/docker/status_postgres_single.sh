#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
COMPOSE_DIR="${ROOT_DIR}/deployments/docker/postgres-single"

echo "[status_postgres_single] using dir=${COMPOSE_DIR}"
cd "${COMPOSE_DIR}"
docker compose ps


