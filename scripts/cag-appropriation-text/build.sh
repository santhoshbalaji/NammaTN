#!/bin/sh
# Rebuild backend/internal/budgetdata/appropriation_accounts_<year>.json for
# the older editions that CAG published with a text layer:
#   scripts/cag-appropriation-text/build.sh [year ...]
# Each PDF is downloaded from CAG, read with `pdftotext -layout` (poppler
# 26.x), and the image-checked page corrections in corrections-<year>.json
# are applied ({page, find, replace, why}; `find` must occur exactly once on
# its page). cmd/cag-appropriation-snapshot then parses with the same strict
# cross-checks as every other edition (each grant = its summary row, summary
# = CAG's Grand Total) and writes nothing if any check fails.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
ua='Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36'
years=${*:-2009-10 2010-11 2011-12 2016-17}
for year in $years; do
  url="https://cag.gov.in/uploads/state_accounts_report/TN_Appropriation_Accounts_$(echo "$year" | tr - _).pdf"
  curl -sfL -A "$ua" -o "$work/aa-$year.pdf" "$url"
  pdftotext -layout "$work/aa-$year.pdf" "$work/aa-$year.txt"
  corr="$here/corrections-$year.json"
  [ -f "$corr" ] || { echo '[]' > "$work/none.json"; corr="$work/none.json"; }
  out="$repo/backend/internal/budgetdata/appropriation_accounts_$(echo "$year" | tr - _).json"
  (cd "$repo/backend" && go run ./cmd/cag-appropriation-snapshot -text "$work/aa-$year.txt" -corrections "$corr" -year "$year" -url "$url" -out "$out")
done
