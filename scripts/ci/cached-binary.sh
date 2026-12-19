#!/usr/bin/env bash
# Print the path of a pinned, checksum-verified download, cached on the
# local tool cache so CI doesn't re-download it every run.
#
#   scripts/ci/cached-binary.sh <cache-name> <url> <sha256>
#
# The SHA-256 is re-checked on EVERY call, so a tampered, partial or stale file
# is discarded and fetched again. The download goes to a temp file and is moved
# into place atomically, so concurrent runner instances sharing $HOME can't
# observe a half-written file.
set -euo pipefail
name="$1" url="$2" sum="$3"
dir="${NAMMATN_CI_CACHE:-$HOME/.cache/nammatn-ci}/bin"
path="$dir/$name"
mkdir -p "$dir"
# sha256sum on Linux, shasum on macOS (the CI runners are Macs).
if command -v sha256sum >/dev/null 2>&1; then sha256() { sha256sum "$1"; }; else sha256() { shasum -a 256 "$1"; }; fi
verify() { [ "$(sha256 "$1" | cut -d' ' -f1)" = "$sum" ]; }
if ! [ -f "$path" ] || ! verify "$path"; then
  tmp=$(mktemp "$dir/.$name.XXXXXX")
  trap 'rm -f "$tmp"' EXIT
  # GitHub release downloads occasionally 5xx; retry transient failures.
  curl -sSfL --retry 4 --retry-all-errors --retry-delay 3 --connect-timeout 20 "$url" -o "$tmp"
  verify "$tmp" || { echo "checksum mismatch for $url" >&2; exit 1; }
  chmod +x "$tmp"
  mv -f "$tmp" "$path"
fi
echo "$path"
