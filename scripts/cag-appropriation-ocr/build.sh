#!/bin/sh
# Rebuild backend/internal/budgetdata/appropriation_accounts_<year>.json for
# the scanned editions from the committed OCR text:
#   scripts/cag-appropriation-ocr/build.sh [year ...]
# normalise.py applies the image-checked page corrections, then narrow
# token rules; cmd/cag-appropriation-snapshot then parses with the same
# strict cross-checks as the text editions (every grant = its summary row,
# summary = CAG's Grand Total) and writes nothing if any check fails.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
years=${*:-2012-13 2013-14 2014-15 2015-16 2022-23 2023-24}
for year in $years; do
  case $year in
    2012-13|2013-14|2014-15|2015-16) url=https://cag.gov.in/uploads/state_accounts_report/TN_Appropriation_Accounts_$(echo "$year" | tr - _).pdf ;;
    2022-23) url=https://cag.gov.in/uploads/state_accounts_report/account-report-Appropriation-22-23-065d88671af95a3-67527008.pdf ;;
    2023-24) url=https://cag.gov.in/uploads/state_accounts_report/account-report-APPROPRIATION-ACCOUNTS-2023-24-067583074145869-65113022.pdf ;;
  esac
  how=-ocr
  [ "$year" = 2014-15 ] && how=-transcribed # 72-ppi scan: typed from the page images
  python3 -I "$here/normalise.py" "$here/ocr-$year.txt.gz" "$here/corrections-$year.json" > "$work/clean-$year.txt"
  out="$repo/backend/internal/budgetdata/appropriation_accounts_$(echo "$year" | tr - _).json"
  (cd "$repo/backend" && go run ./cmd/cag-appropriation-snapshot -text "$work/clean-$year.txt" -year "$year" -url "$url" $how -out "$out")
done
