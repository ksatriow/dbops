#!/usr/bin/env bash
set -euo pipefail

# upload_to_gcs.sh
# Upload file backup ke Google Cloud Storage menggunakan gsutil.
#
# Contoh:
#   scripts/backup/upload_to_gcs.sh /backups/postgres/pg_dump_app_db.sql.gz gs://my-bucket/backups/
#
# Prasyarat:
#   - gsutil terinstall dan sudah dikonfigurasi kredensialnya.

SOURCE_PATH="${1:-}"
GCS_URI="${2:-}"

if [[ -z "${SOURCE_PATH}" || -z "${GCS_URI}" ]]; then
  echo "Usage: $0 <source-path> <gcs-uri>"
  exit 1
fi

echo "[upload_to_gcs] ${SOURCE_PATH} -> ${GCS_URI}"
gsutil cp "${SOURCE_PATH}" "${GCS_URI}"
echo "[upload_to_gcs] done."


