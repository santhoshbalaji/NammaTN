#!/usr/bin/env bash
# Design-token drift gate.
#
# Regenerates all four platform token files from design-tokens/tokens.json
# and fails if the result differs from what is on disk — meaning either:
#   a) someone hand-edited a generated file (diverged from the source), or
#   b) tokens.json was updated but generate.mjs was not re-run.
#
# Usage (in CI):  bash scripts/design-tokens/check.sh
#        (local): npm run tokens:check
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"

GENERATED_FILES=(
  "ios-native/NammaTN/Core/Theme/AppColors.swift"
  "android-native/app/src/main/java/app/nammatn/core/theme/Color.kt"
  "android-native/app/src/main/java/app/nammatn/core/theme/Theme.kt"
  "src/styles/_tokens-generated.css"
)

echo "== design-token drift check ==========================================="
echo "Snapshotting current generated files ..."
TMPDIR="$(mktemp -d)"
trap 'rm -rf "$TMPDIR"' EXIT

# Save current state
for f in "${GENERATED_FILES[@]}"; do
  dir="$TMPDIR/$(dirname "$f")"
  mkdir -p "$dir"
  cp "$f" "$TMPDIR/$f" 2>/dev/null || true
done

echo "Regenerating tokens from design-tokens/tokens.json ..."
node scripts/design-tokens/generate.mjs

echo ""
echo "Checking for drift ..."
DRIFTED=0
for f in "${GENERATED_FILES[@]}"; do
  if [ -f "$TMPDIR/$f" ]; then
    if ! diff -q "$TMPDIR/$f" "$f" > /dev/null 2>&1; then
      echo "DRIFT: $f"
      diff "$TMPDIR/$f" "$f" || true
      DRIFTED=1
    fi
  fi
done

# ── Retired-palette guard ──────────────────────────────────────────────────
# The gold accent was retired (crimson + gold is a party pairing); the accent
# is now slate. Fail if any of the retired gold values reappear in shipped
# code or assets (web, native, icon sources).
echo ""
echo "Checking for retired gold accent colours ..."
RETIRED='(#|0x(FF)?)(E6B800|FFCA00|EAC23C|FFD633|A87E00|FFE082|FFF6DB|C79A2E|C9A94A|F5D878|5C4500)\b'
RETIRED_HITS=$(grep -RInE -i "$RETIRED" src public android-native/app/src ios-native icon-build/src icon-build/generate.mjs 2>/dev/null \
  | grep -vE '\.(png|jpg|jpeg|webp|avif|ico|icns)(:|$)' || true)
if [ -n "$RETIRED_HITS" ]; then
  printf '%s\n' "$RETIRED_HITS" | head -40
  echo ""
  echo "FAIL: retired gold accent colours found. Use the --civic-* tokens (slate)."
  exit 1
fi
echo "ok — no retired gold accent colours."

if [ "$DRIFTED" -eq 0 ]; then
  echo ""
  echo "ok — all generated token files are in sync with design-tokens/tokens.json."
  exit 0
else
  echo ""
  echo "FAIL: Generated token files have drifted from design-tokens/tokens.json."
  echo "Either:"
  echo "  • tokens.json was updated but generate.mjs was not re-run, OR"
  echo "  • a generated file was hand-edited."
  echo ""
  echo "Fix: run  npm run tokens:gen  and commit the regenerated files."
  exit 1
fi
