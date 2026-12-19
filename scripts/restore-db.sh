#!/usr/bin/env bash
# Restore a dump produced by backup-db.sh or the db-backup sidecar.
#
#   scripts/restore-db.sh <dumpfile> [target_db]
#
# By default restores into a SCRATCH database (app_restore_check) inside the
# running db container — use this regularly to prove backups actually restore,
# without touching live data:
#
#   scripts/restore-db.sh backups/nammatn-2026-06-11.dump
#   docker compose exec db psql -U app -d app_restore_check -c '\dt'
#   docker compose exec db dropdb -U app app_restore_check     # cleanup
#
# For a REAL restore, stop the backend first (connections block dropdb), then
# pass the live database name explicitly:
#
#   docker compose stop backend
#   scripts/restore-db.sh backups/<file>.dump app
#   docker compose start backend
set -euo pipefail
FILE="${1:?usage: restore-db.sh <dumpfile> [target_db]}"
TARGET="${2:-app_restore_check}"
cd "$(dirname "$0")/.."

[ -f "${FILE}" ] || { echo "no such file: ${FILE}" >&2; exit 1; }

docker compose exec -T db sh -c '
  set -eu
  U="${POSTGRES_USER:-app}"
  dropdb  --if-exists -U "$U" "$1"
  createdb            -U "$U" "$1"
' sh "${TARGET}"

# --no-owner: dumps restore cleanly regardless of the original role name.
docker compose exec -T db sh -c 'exec pg_restore -U "${POSTGRES_USER:-app}" -d "$1" --no-owner' sh "${TARGET}" < "${FILE}"

echo "restored ${FILE} into database '${TARGET}'"
