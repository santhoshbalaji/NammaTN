# CAG audit findings

`backend/internal/budgetdata/cag_audit_findings.json` holds the compliance audit
paragraphs of the CAG reports on Tamil Nadu that print CAG's boxed summary at
the head of each paragraph. The department Budget & spending tab shows the
findings that name the department (`auditFindings` on
`GET /departments/{slug}/budget`).

## Regenerate

```sh
mkdir -p work && cd work
# for each id in COMPLIANCE_REPORTS (extract_findings.py), download the report's
# pdfUrl from backend/internal/budgetdata/department_sources.json to <id>.pdf, then:
for f in *.pdf; do id=${f%.pdf}
  pdftohtml -xml -i -q -stdout "$f" > "$id.xml"
  pdftotext -layout "$f" "$id.txt"
done
cd ..
python3 -I scripts/cag-findings/extract_findings.py work \
  backend/internal/budgetdata/department_sources.json \
  backend/internal/budgetdata/cag_audit_findings.json
```

## How a finding is read

- A finding is a numbered heading (`3.2.1  Excess payment of electricity
  charges`) followed by lines set in a font other than the page's body font:
  CAG prints the summary in a shaded box in bold. The body font is worked out
  page by page, because pdftohtml's font names are per-page resource names.
- The department is the ALL-CAPS `… DEPARTMENT(S)` heading above it (it can
  wrap over several lines and name two departments).
- Only chapters titled Compliance Audit are read. Performance audits, subject
  specific audits, State Finances and revenue reports print no per-paragraph
  summary, and scanned reports have no text layer; they stay as links.
- Older reports set ₹ in a symbol font that comes out as `` ` ``, `�`, a stray
  letter glued to "of", or nothing. The sign is restored only for amounts in
  crore/lakh after a money word, so counts stay as printed.
- The script stops if a summary is not on the PDF page it cites (97 % of its
  words, in the page's text), or if a department heading maps to no app
  department.

## Coverage (December 2026)

77 findings from 7 reports: Report 1 of 2025, 1 of 2024 (local bodies),
5 of 2023, 7 of 2022, 3 of 2021, 1 and 4 of 2020. Checked against each
report's table of contents: every Chapter III/IV paragraph with a summary box
is read. Paragraphs without a box (113965 §3.3.1, 113963 §3.7.1, 121017
§4.2.1) are not findings here.
- Scanned reports (no text layer) are read by OCR: see [ocr/README.md](ocr/README.md).

## Recommendations, conclusions and Overview findings (`extract_more.py`)

`extract_more.py` adds three more kinds of verbatim text to the same JSON, from
the reports that have a good text layer. Each row has a `kind`; rows without one
are the audit paragraphs above and are never touched.

- `recommendation`: a chapter-end "x.y Recommendations" bullet, a boxed
  "Recommendation N:", or a State Finances recommendation (inline
  "Recommendation:" paragraphs, with the "(Paragraphs ...)" they cite in
  `refParas`). The reports do not say whether the Government accepted it; the UI
  says "CAG recommended" only.
- `conclusion`: the "x.y Conclusion" paragraph that closes a performance
  audit's chapter.
- `overview`: a bullet of a revenue report's Overview, which ends with
  "(Paragraph x.y)" (also the IT audit 118801, read by OCR); `refParas` /
  `refPdfPage` point at that paragraph.
- Executive Summary prose is not reproduced.

```sh
python3 -I scripts/cag-findings/extract_more.py work \
  backend/internal/budgetdata/department_sources.json \
  backend/internal/budgetdata/cag_audit_findings.json [--dry]
```

`work/` holds `<id>.xml` (pdftohtml -xml) and `<id>.txt` for each report in
`REPORTS`; `sep-ch1/2/3.html` are the published web chapters of the State Finances
report, used as a cross-check of the PDF. The script is idempotent (it drops
existing non-paragraph rows first) and writes only when every check passes:

- at least 97 % of an item's words are on the page(s) it cites;
- recommendation numbering is 1..N and equals the printed "We have made N
  recommendations" where one is printed (`REVIEWED_COUNT`: 119744's Executive
  Summary prints 17 and lists 17, while its Chapters II-V list 18 distinct ones;
  the third item of 5.9 is not in the summary. All 18 are kept);
- table-of-contents sections match the body (`TOC_ALIAS`, `TOC_PARTIAL`);
- each Overview item's paragraph exists and its rupee amounts are on that
  paragraph's page (`EXCLUDE` lists three items where they are not).

Department comes from the registry slug for a standalone report, from a
hand-checked table (`HEADING_SLUGS`) for the mixed reports 113965 / 113963, from
the tax heading for revenue reports (`REVENUE_DEPT`) and `finance` for State
Finances. An item that cannot be mapped is excluded, never guessed. Text is
verbatim apart from whitespace, the rupee-glyph restore, and curly quotes made
straight (the existing `clean`).
