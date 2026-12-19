#!/usr/bin/env bash
# Off-site-ready Postgres backup for NammaTN.
#
# Takes a consistent custom-format dump, optionally encrypts it (GPG), writes it
# to BACKUP_DIR, prunes old local copies, and — when an off-site target is
# configured — uploads it. Designed to run from cron (see docs/self-hosting.md).
#
# Env:
#   DATABASE_URL        required — postgres://user:pass@host:port/db
#   BACKUP_DIR          local dir for dumps (default: ./backups)
#   BACKUP_GPG_RECIPIENT optional — GPG key id/email; when set the dump is encrypted
#   BACKUP_OFFSITE      optional — rclone remote (e.g. "s3:example-db-backups") OR an
#                       "s3://bucket/prefix" path (uses aws cli). Empty = local only.
#   BACKUP_RETENTION_DAYS local retention (default: 14)
set -euo pipefail

: "${DATABASE_URL:?DATABASE_URL is required}"
BACKUP_DIR="${BACKUP_DIR:-./backups}"
RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-14}"
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$BACKUP_DIR"

base="$BACKUP_DIR/nammatn-${STAMP}.dump"
echo "[backup] pg_dump → $base"
# Custom format (-Fc): compressed, parallel-restorable, supports selective restore.
pg_dump --format=custom --no-owner --no-privileges --dbname="$DATABASE_URL" --file="$base"

artifact="$base"
if [ -n "${BACKUP_GPG_RECIPIENT:-}" ]; then
  echo "[backup] encrypting for $BACKUP_GPG_RECIPIENT"
  gpg --yes --batch --encrypt --recipient "$BACKUP_GPG_RECIPIENT" --output "${base}.gpg" "$base"
  rm -f "$base"
  artifact="${base}.gpg"
fi

sha256sum "$artifact" > "${artifact}.sha256" 2>/dev/null || shasum -a 256 "$artifact" > "${artifact}.sha256"
echo "[backup] wrote $artifact ($(du -h "$artifact" | cut -f1))"

# Off-site copy (disaster recovery requires the backup leave the host).
if [ -n "${BACKUP_OFFSITE:-}" ]; then
  case "$BACKUP_OFFSITE" in
    s3://*) echo "[backup] aws s3 cp → $BACKUP_OFFSITE"; aws s3 cp "$artifact" "$BACKUP_OFFSITE/" && aws s3 cp "${artifact}.sha256" "$BACKUP_OFFSITE/" ;;
    *)      echo "[backup] rclone copy → $BACKUP_OFFSITE"; rclone copy "$artifact" "$BACKUP_OFFSITE" && rclone copy "${artifact}.sha256" "$BACKUP_OFFSITE" ;;
  esac
else
  echo "[backup] WARNING: BACKUP_OFFSITE not set — backup is local only (no DR protection)"
fi

# Prune old local dumps.
find "$BACKUP_DIR" -name 'nammatn-*.dump*' -type f -mtime "+${RETENTION_DAYS}" -print -delete || true
echo "[backup] done"
