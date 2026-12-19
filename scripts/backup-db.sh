#!/usr/bin/env bash
# One-off database backup → backups/nammatn-manual-<UTC timestamp>.dump
#
# Runs pg_dump INSIDE the db container (client and server versions always
# match, PostGIS types included) and streams the dump to the host, so nothing
# needs to be installed locally. Works against the dev and prod compose stacks.
#
# Scheduled production backups are handled by the db-backup sidecar in
# docker-compose.prod.yml — this script is for ad-hoc snapshots (e.g. before a
# risky migration) and for dev.
#
# Restore / verify a dump with scripts/restore-db.sh.
set -euo pipefail
cd "$(dirname "$0")/.."

mkdir -p backups
STAMP=$(date -u +%F-%H%M%S)
FILE="backups/nammatn-manual-${STAMP}.dump"

docker compose exec -T db sh -c 'exec pg_dump -Fc -Z 6 -U "${POSTGRES_USER:-app}" "${POSTGRES_DB:-app}"' > "${FILE}"

echo "wrote ${FILE} ($(du -h "${FILE}" | cut -f1))"
