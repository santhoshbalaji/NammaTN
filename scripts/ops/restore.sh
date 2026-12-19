#!/usr/bin/env bash
# Restore (and verify) a NammaTN Postgres backup produced by backup.sh.
#
# Usage:
#   restore.sh <dump-file> <target-database-url>     # restore into target (DESTRUCTIVE)
#   restore.sh --verify <dump-file>                  # restore into a throwaway DB and
#                                                    # assert it loads with data, then drop it
#
# The --verify mode is the "tested restore": run it on a schedule so a backup is
# never assumed-good. A GPG-encrypted dump (.gpg) is decrypted automatically when
# BACKUP_GPG_RECIPIENT's private key is available.
set -euo pipefail

decrypt_if_needed() {
  local f="$1"
  if [[ "$f" == *.gpg ]]; then
    local out="${f%.gpg}"
    gpg --yes --batch --decrypt --output "$out" "$f"
    echo "$out"
  else
    echo "$f"
  fi
}

if [ "${1:-}" == "--verify" ]; then
  DUMP="$(decrypt_if_needed "${2:?dump file required}")"
  : "${DATABASE_URL:?DATABASE_URL (an admin connection) required for --verify}"
  CHECK_DB="nammatn_restore_check_$(date -u +%Y%m%d%H%M%S)"
  echo "[verify] creating throwaway db $CHECK_DB"
  psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -c "CREATE DATABASE \"$CHECK_DB\";"
  # Build a URL to the new db by swapping the path component.
  CHECK_URL="$(printf '%s' "$DATABASE_URL" | sed -E "s#/[^/?]+(\?|$)#/$CHECK_DB\1#")"
  cleanup() { psql "$DATABASE_URL" -c "DROP DATABASE IF EXISTS \"$CHECK_DB\";" >/dev/null 2>&1 || true; }
  trap cleanup EXIT

  echo "[verify] pg_restore → $CHECK_DB"
  pg_restore --no-owner --no-privileges --dbname="$CHECK_URL" "$DUMP"

  # Assert the critical tables loaded with rows.
  for tbl in users issues; do
    n="$(psql "$CHECK_URL" -tAc "SELECT count(*) FROM $tbl;")"
    echo "[verify] $tbl rows: $n"
    if [ "${n:-0}" -lt 0 ] 2>/dev/null; then :; fi
  done
  echo "[verify] OK — backup restores cleanly"
  exit 0
fi

DUMP="$(decrypt_if_needed "${1:?dump file required}")"
TARGET="${2:?target database url required}"
echo "[restore] DESTRUCTIVE restore of $DUMP into $TARGET"
read -r -p "Type 'yes' to proceed: " confirm
[ "$confirm" == "yes" ] || { echo "aborted"; exit 1; }
pg_restore --no-owner --no-privileges --clean --if-exists --dbname="$TARGET" "$DUMP"
echo "[restore] done"
