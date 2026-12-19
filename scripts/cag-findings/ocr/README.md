# CAG findings from scanned reports (OCR)

Seven CAG reports on Tamil Nadu have no usable text layer (or one that drops
letters), so `extract_findings.py` cannot read them. Their compliance-audit
summaries were read by OCR instead and added to
`backend/internal/budgetdata/cag_audit_findings.json` with `"scanned": true`
(the UI labels them "Scanned report, read by OCR").

| Registry ID | Report | Findings |
|---|---|---:|
| 121015 | 7/2024 | 14 |
| 118796 | 9/2022 | 8 |
| 115656 | 6/2021 | 13 |
| 113961 | 3/2019 | 7 |
| 113962 | 2/2020 | 11 |
| 113964 | 2/2021 | 9 |
| 114335 | 1/2021 | 5 |

112857 (2/2019) has no paragraph-summary boxes; performance-audit chapters
and paragraphs that open with an introduction instead of a summary box are
left out, as for the text-layer reports.

## Method

- Each summary page was rendered with Poppler (`pdftoppm`, 300 dpi and 450
  dpi, greyscale) and read twice with Tesseract 5 (English, different page
  segmentation; the summary box cropped for the second read).
- A finding is kept only when the two reads agree on ≥ 98 % of word and
  number tokens (all kept findings agree 100 %) and the whole box was checked
  against the page image, with every name and amount resolved. Tesseract often
  misreads ₹; amounts were checked against the printed figure and unit.
- `pdfPage` is the physical 1-based PDF page (it can differ from the printed
  folio). `amountsCr` holds only the rupee amounts in the summary, lakh
  converted to crore.
- Department slugs follow the printed department heading; PSU paragraphs map
  to their administrative department (TANGEDCO → energy, TACTV/ELCOT → it,
  TANSIDCO → msme, TASMAC → home, Civil Supplies Corporation →
  cooperation-food, TIDEL/TIIC/cement and minerals → industries).

## Files

- `summary-spans.tsv` — report, paragraph and PDF page of every summary box read.
- `finding-catalog.tsv`, `departments.tsv` — titles, department headings and slugs.
- `crops.py`, `blocks.py` — crop the summary box from a rendered page.
- `build.py` — rebuilds the findings from the retained OCR reads and checks the agreement.

The page images and raw OCR text are not kept in the repository (no images in
git); re-create them with the commands below.

```sh
id=121015; page=49; prefix=$(printf '%s/p%03d' "$id" "$page")
pdftoppm -f "$page" -l "$page" -r 300 -gray -png -singlefile "$id/source.pdf" "$prefix"
OMP_THREAD_LIMIT=1 tesseract "$prefix.png" "$prefix" -l eng --psm 3
pdftoppm -f "$page" -l "$page" -r 450 -gray -png -singlefile "$id/source.pdf" "$prefix-b"
OMP_THREAD_LIMIT=1 tesseract "$prefix-b.png" "$prefix-b" -l eng --psm 4
python3 crops.py "$id"
python3 build.py ../../../backend/internal/budgetdata/department_sources.json
```

## Recommendations, conclusions and Overview findings from scanned reports

The three verbatim kinds that `../extract_more.py` reads from the text-layer reports are
read here by OCR, with the same two passes (A: 300 dpi `--psm 3`; B: 450 dpi `--psm 4`),
from 12 scanned or bad-text-layer reports: 114335, 117576, 118800, 119486, 115657,
118798, 116197, 113967, 117579, 112857, 117578 and 118801. Rows sit under the report's
`"scanned": true`.

- `more-specs.tsv`: one line per item (report, kind, page and line range of the pass A
  text, section, chapter, paragraph, department slugs, lead-in).
- `more_pick.py`: stage 1. Reads the lines a spec names from pass A, finds the same span in
  pass B, and records agreement, differences, page share and, for Overview items, the
  referenced paragraph's page and amounts. Writes `more-reads.json` (kept, so the build
  reproduces without the OCR text).
- `more-corrections.tsv`: every reviewed correction (`fix` replaces a misread in pass A,
  `passb` accepts a pass B misread). Each was checked against the rendered page.
- `more_build.py`: stage 2. Applies the corrections, restores the rupee sign, runs the
  checks and merges the rows into `cag_audit_findings.json`. `extract_more.py` leaves
  non-paragraph rows of scanned reports alone.

Checks (the build stops on any failure): pass A and B agree on at least 98 % of the words
after the corrections and every remaining difference is an accepted one; at least 97 %
of the words are on the cited page; every crore/lakh amount carries a rupee sign
(quantities such as "3.44 lakh houses" excepted); departments are registry slugs of the
report; an Overview item's paragraph exists in the body and its amounts are printed on
that paragraph's pages.

No scanned report prints a recommendation total, so completeness was checked by counting
the "Recommendation(s):" markers and chapter-end lists in the OCR against the specs.

### 118801 (IT audit of STAR 2.0, Registration Department)

- Recommendations and conclusions come from the body chapters II, III and IV (19, 9 and 5
  recommendations; one conclusion each). Chapter V repeats them and is not read; its
  recommendations match one for one. Chapter V's opening background paragraph and closing
  sentence appear nowhere else and are not added.
- Chapter II's list is nested: each sub-item is a row and the printed group heading
  ("SDC segment:") is its lead-in. The paragraph numbers Chapter V cites for each group are
  not copied to the body rows.
- Overview: the 18 findings of parts II to IV. Part I ("General") is background from the
  Introduction and is not read, as for revenue reports.
- Counts (not rupee amounts) were also looked up: "1,24,304" (2.2.6) is the sum of the
  68,917 and 55,387 requests the paragraph prints; "864" (3.7.1) and "16,777" (3.3.1) are
  printed in charts.

### Overview items left out

13 Overview items stay out because the amount is not printed on the paragraph they cite
(`EXCLUDE_WHY` in `more_build.py` gives the reason for each; the build prints them). Most are
totals the report never prints. One, 112857 paragraph 2.4.3.3 (₹1,451.02 crore), is printed
in Table 2.1 (PDF page 29), but a row can only link the Overview page and the paragraph
page, so it is not added. One, 114335 paragraph 3.3.10.5 (₹1.03 crore), is kept
(`SAME_FIGURE`): the paragraph prints it as ₹102.70 lakh.
