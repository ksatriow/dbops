#!/usr/bin/env bash
set -euo pipefail

# upload_to_s3.sh
# Upload file backup ke Amazon S3 menggunakan AWS CLI.
#
# Contoh:
#   scripts/backup/upload_to_s3.sh /backups/postgres/pg_dump_app_db.sql.gz s3://my-bucket/backups/
#
# Prasyarat:
#   - aws cli terinstall dan sudah dikonfigurasi kredensialnya.

SOURCE_PATH="${1:-}"
S3_URI="${2:-}"

if [[ -z "${SOURCE_PATH}" || -z "${S3_URI}" ]]; then
  echo "Usage: $0 <source-path> <s3-uri>"
  exit 1
fi

echo "[upload_to_s3] ${SOURCE_PATH} -> ${S3_URI}"
aws s3 cp "${SOURCE_PATH}" "${S3_URI}"
echo "[upload_to_s3] done."


