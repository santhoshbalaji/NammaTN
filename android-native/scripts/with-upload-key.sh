#!/usr/bin/env bash
set -euo pipefail

KEYCHAIN_SERVICE="in.nammatn.app.upload-keystore"
KEYCHAIN_ACCOUNT="nammatn-upload"

if ! command -v security >/dev/null 2>&1; then
  echo "macOS Keychain command 'security' is unavailable." >&2
  exit 1
fi

KEYCHAIN_PATH="${NAMMATN_KEYCHAIN_PATH:-$(security default-keychain -d user | tr -d '[:space:]\"')}"

if [[ -z "$KEYCHAIN_PATH" || ! -f "$KEYCHAIN_PATH" ]]; then
  echo "The macOS user keychain could not be resolved." >&2
  exit 1
fi

UPLOAD_PASSWORD="$(security find-generic-password \
  -a "$KEYCHAIN_ACCOUNT" \
  -s "$KEYCHAIN_SERVICE" \
  -w \
  "$KEYCHAIN_PATH")"

if [[ -z "$UPLOAD_PASSWORD" ]]; then
  echo "The NammaTN upload-key password is missing from the macOS Keychain." >&2
  exit 1
fi

export NAMMATN_UPLOAD_STORE_PASSWORD="$UPLOAD_PASSWORD"
export NAMMATN_UPLOAD_KEY_PASSWORD="$UPLOAD_PASSWORD"
unset UPLOAD_PASSWORD

if [[ $# -eq 0 ]]; then
  echo "Usage: $0 <command> [args...]" >&2
  exit 2
fi

exec "$@"
