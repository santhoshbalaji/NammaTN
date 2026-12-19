#!/usr/bin/env bash
# Rebuild one budget dataset for one fiscal year from the official PDFs.
#
#   scripts/budget-rollover/run.sh <year> <demand-books|works-books|central-estimates> [--allow-provisional]
#
# Downloads into a fresh temporary directory, builds with `python3 -I`, writes
# backend/internal/budgetdata/, runs that package's Go tests and prints a
# PR-body summary on stdout (progress goes to stderr).
# PYTHON picks the interpreter; demand books need one with PyMuPDF.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo="$(cd "$here/../.." && pwd)"
PYTHON="${PYTHON:-python3}"
UA='Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36'

usage() { echo "usage: run.sh <year> <demand-books|works-books|central-estimates> [--allow-provisional]" >&2; exit 2; }
fail() { echo "run.sh: $*" >&2; exit 1; }
py() { "$PYTHON" -I -B "$@"; }
years() { py "$here/budgetyears.py" "$@"; }

allow=()
args=()
for a in "$@"; do
  case "$a" in
    --allow-provisional) allow=(--allow-provisional) ;;
    -*) usage ;;
    *) args+=("$a") ;;
  esac
done
[ "${#args[@]}" -eq 2 ] || usage
year="${args[0]}"
dataset="${args[1]}"

# The ${allow[@]+…} form keeps an empty array legal under `set -u` on macOS bash 3.2.
years check "$year" "$dataset" ${allow[@]+"${allow[@]}"}
case "$dataset" in
  demand-books) py -c 'import pymupdf' 2>/dev/null || fail "demand books need PyMuPDF: set PYTHON to a venv that has it (see README.md)" ;;
  works-books) command -v pdftotext >/dev/null || fail "works books need poppler's pdftotext" ;;
esac
command -v go >/dev/null || fail "go is needed for the dataset tests"
downloads="$(years downloads "$year" "$dataset")"
outputs="$(years outputs "$year" "$dataset")"

work="$(mktemp -d "${TMPDIR:-/tmp}/budget-rollover.XXXXXX")"
mkdir "$work/pdf" "$work/out"
echo "run.sh: working in $work" >&2
printf '%s\n' "$downloads" > "$work/downloads.tsv"

while IFS=$'\t' read -r name url; do
  echo "run.sh: downloading $url" >&2
  curl -fsSL --retry 2 -A "$UA" -o "$work/pdf/$name" "$url" || fail "download failed: $url"
  [ "$(head -c 4 "$work/pdf/$name")" = "%PDF" ] || fail "not a PDF: $url"
done < "$work/downloads.tsv"

# Parser output goes to parse.log; show it if the parser stops.
logged() { "$@" >> "$work/parse.log" 2>&1 || { cat "$work/parse.log" >&2; fail "build failed (log: $work/parse.log)"; }; }
case "$dataset" in
  demand-books)
    logged py "$repo/scripts/budget-demand-books/parse_demands.py" --year "$year" "$work/pdf" "$work/parsed.json"
    logged py "$repo/scripts/budget-demand-books/build_budgetdata.py" --year "$year" "$work/parsed.json" "$work/out" ;;
  works-books)
    logged py "$repo/scripts/works-books/parse_works.py" --year "$year" "$work/pdf" "$work/out" ;;
  central-estimates)
    years verify-pub60 "$year" "$work/pdf/p60.pdf"
    logged py "$repo/scripts/central-funds/build_transfers.py" --year "$year" "$repo" --out-dir "$work/out" ;;
esac

: > "$work/changes.tsv"
for f in $outputs; do
  dest="$repo/backend/internal/budgetdata/$f"
  if [ ! -f "$dest" ]; then state=new
  elif cmp -s "$work/out/$f" "$dest"; then state=unchanged
  else state=changed
  fi
  cp "$work/out/$f" "$dest"
  printf '%s\t%s\n' "$f" "$state" >> "$work/changes.tsv"
done

tests=passed
(cd "$repo/backend" && go test ./internal/budgetdata/ -count=1) > "$work/gotest.log" 2>&1 || tests=FAILED
cat "$work/gotest.log" >&2

py "$here/summary.py" "$year" "$dataset" "$work" "$tests"
[ "$tests" = passed ] || fail "go test ./internal/budgetdata/ failed; the new JSON is left in place for inspection"
