#!/usr/bin/env bash
# Design-system migration guard.
#
#  1. audit  — report hardcoded color literals (#hex / rgb()/rgba()) left in app
#              code. After the migration, the ONLY color literals should live in
#              the token files + documented exceptions below.
#  2. guard  — fail if a --status-* token is ever mapped onto a --brand-* value
#              (would corrupt issue status signaling into forest green).
#
# Usage:  sh scripts/audit-hex.sh            # audit + guard, human output
#         sh scripts/audit-hex.sh --strict   # also exit 1 if any stray hex found
set -u

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT" || exit 2

# Lines allowed to contain raw color literals (documented exceptions):
#   - the token source files (design-tokens / maps-design-tokens / mocks)
#   - PARTY_COLORS: 15 TN political-party brand colors (externally defined)
#   - tokenColor('--x', '#fallback'): the Leaflet/canvas bridge's defensive
#     fallback values (mirror the token; needed when getComputedStyle is unavailable)
#   - Google OAuth logo: Google's brand colors, mandated exact by their guidelines
#   - landing accent + '14': hex required for template alpha-append (var() can't
#     be string-concatenated); value mirrors the token, see landing.component.ts
ALLOW='src/styles/design-tokens.css|src/styles/_tokens-generated.css|src/styles/maps-design-tokens.css|PARTY_COLORS|tokenColor\(|#EA4335|#4285F4|#FBBC05|#34A853|accent: .#'

strict=0
[ "${1:-}" = "--strict" ] && strict=1

echo "== 1. status-token guard ==============================================="
# A --status-* custom property must never resolve to a --brand-* var.
if grep -RInE -- '--status-[a-z-]+:\s*var\(--brand' src/styles 2>/dev/null; then
  echo "FAIL: a --status-* token maps to --brand-*. Status hues must stay functional."
  exit 1
fi
echo "ok — no status->brand mapping."
echo

echo "== 2. stray color-literal audit (src/app) =============================="
hits=$(grep -RInE -- '#[0-9a-fA-F]{3,8}\b|rgba?\(' src/app 2>/dev/null \
        | grep -vE "$ALLOW" \
        | grep -vE '//|/\*|\*' ) # drop obvious comment lines (best-effort)

count=$(printf '%s' "$hits" | grep -c . )
if [ "$count" -gt 0 ]; then
  printf '%s\n' "$hits" | head -80
  echo
  echo "TOTAL stray literals (src/app): $count"
  echo "by file:"
  printf '%s\n' "$hits" | sed -E 's/:.*//' | sort | uniq -c | sort -rn | head -30
  [ "$strict" -eq 1 ] && exit 1
else
  echo "clean — no stray color literals in src/app."
fi
