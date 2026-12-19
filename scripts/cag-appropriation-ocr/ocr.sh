#!/bin/sh
# OCR one scanned Appropriation Accounts PDF into ocr-<year>.txt.gz
# (one page per form feed). Needs poppler (pdftoppm) and tesseract 5.
#   scripts/cag-appropriation-ocr/ocr.sh <aa.pdf> <year>
# The committed ocr-*.txt.gz were made this way with tesseract 5.5.4;
# another tesseract version reads some glyphs differently, and the page
# corrections (which match the OCR text exactly) would then need redoing.
set -eu
pdf=$1 year=$2
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
pages=$(pdfinfo "$pdf" | awk '/^Pages:/ {print $2}')
n=1
while [ "$n" -le "$pages" ]; do
  p=$(printf %03d "$n")
  pdftoppm -r 300 -gray -f "$n" -l "$n" -png "$pdf" "$work/img-$p"
  tesseract "$work"/img-$p*.png "$work/p-$p" --psm 6 -c preserve_interword_spaces=1 >/dev/null 2>&1
  rm -f "$work"/img-$p*.png
  n=$((n + 1))
done
# Pages joined by form feeds, in page order.
python3 -I -c 'import sys,glob; print("\f".join(open(f,encoding="utf-8").read() for f in sorted(glob.glob(sys.argv[1]+"/p-*.txt"))), end="")' "$work" \
  | gzip -9 -n > "$here/ocr-$year.txt.gz"
