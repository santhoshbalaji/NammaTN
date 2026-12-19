#!/usr/bin/env bash
# Print the path of a pinned, checksum-verified CI security tool for this
# runner's platform (macOS arm64 CI runners; Linux x86_64 kept for portability).
#
#   "$(scripts/ci/tool.sh osv-scanner)" scan --recursive ./
#   "$(scripts/ci/tool.sh gitleaks)" git --config .gitleaks.toml …
#
# Versions and SHA-256 digests come from each project's published release
# checksum file. Downloads are cached on the runner's disk and re-verified on
# every call by cached-binary.sh. Bump a version → update BOTH platforms' digests.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
plat="$(uname -s)-$(uname -m)"   # Darwin-arm64 | Linux-x86_64

OSV=v2.5.1
GITLEAKS=8.24.3

case "$1@$plat" in
  osv-scanner@Darwin-arm64)
    exec "$here/cached-binary.sh" "osv-scanner-$OSV-darwin-arm64" \
      "https://github.com/google/osv-scanner/releases/download/$OSV/osv-scanner_darwin_arm64" \
      75c44d6332f892a1e56286f4105a98ed751ae28d215ca0a8b65cc00d84103054 ;;
  osv-scanner@Linux-x86_64)
    exec "$here/cached-binary.sh" "osv-scanner-$OSV-linux-amd64" \
      "https://github.com/google/osv-scanner/releases/download/$OSV/osv-scanner_linux_amd64" \
      f9f25499a2c8cc367b3af45df2ea7eeca7fbccceab9c35079968f4b3652194be ;;
  gitleaks@Darwin-arm64) asset=darwin_arm64 sum=b90f13bb8c90ab72083d9b0c842e39dafb82c0e5c3f872f407366b7a58909013 ;;
  gitleaks@Linux-x86_64) asset=linux_x64    sum=9991e0b2903da4c8f6122b5c3186448b927a5da4deef1fe45271c3793f4ee29c ;;
  *) echo "no pinned '$1' for $plat" >&2; exit 1 ;;
esac

# gitleaks ships as a tarball: cache + verify the archive, then extract the
# binary into this job's private temp dir.
archive=$("$here/cached-binary.sh" "gitleaks-$GITLEAKS-$asset.tar.gz" \
  "https://github.com/gitleaks/gitleaks/releases/download/v$GITLEAKS/gitleaks_${GITLEAKS}_${asset}.tar.gz" "$sum")
out="${RUNNER_TEMP:-$(mktemp -d)}/gitleaks-$GITLEAKS"
mkdir -p "$out"
tar -xzf "$archive" -C "$out" gitleaks
echo "$out/gitleaks"
