# Works books → `backend/internal/budgetdata/works_books_2026_27.json`

The Finance Department publishes a works book for each capital-works
department with the budget (financedept.tn.gov.in):

| Publication | Department | Works |
|---|---|---|
| 58 | Public Works — Buildings (Demand 39) | `…/2020/07/Publication_No_58-3.pdf` |
| 59 | Highways and Minor Ports (Demand 21) | `…/2020/07/Publication_No_59-3.pdf` |
| 67 | Water Resources (Demand 40) | `…/2020/07/Publication_No_67-3.pdf` |

`scripts/budget-rollover/run.sh 2026-27 works-books` (from the repo root) does
all of it: download, build, test, PR body. URLs, publications and column
headings per fiscal year are in
[`../budget-rollover/years.json`](../budget-rollover/years.json). By hand:

1. Download the three PDFs into an empty folder as `p58.pdf`, `p59.pdf` and
   `p67.pdf` (the site needs a browser User-Agent: `curl -L -A "Mozilla/5.0"`).
2. `python3 -I parse_works.py --year 2026-27 <pdf-dir>`
   — needs poppler's `pdftotext` (with `-tsv`); no Python packages. It writes
   `works_books_2026_27.json` into `backend/internal/budgetdata/` (or into a
   folder or file given as the last argument) and prints one line per
   publication and every account head whose works do not add up to the head's
   printed TOTAL.
3. `cd backend && go test ./internal/budgetdata/` — re-checks every head
   against its printed total and the expected counts.

How it reads the books: each amount is placed in its column by where it sits
under that page's own column headings (`pdftotext -tsv` word positions), so a
blank cell stays blank. Amounts are ₹ thousand, as printed; the API converts.

The columns are found from the first word of each heading in `years.json`, and
must stand in that order. The heading years are checked over the whole book:
the build stops when more than a quarter of the table pages do not print them,
and otherwise lists the odd pages. In 2026-27, Publication 67 misprints
"31.03.2024" (pp. 48, 51) and "Revised Estimate 2026-26" (pp. 227–240,
243–245).

Every head is reconciled: the works under it must add up to its printed
TOTAL row (spending to date may differ by ₹5 thousand of rounding). For
2026-27, all 24 PWD and 107 Highways heads reconcile. 141 of 148 Water
Resources heads reconcile. In the other 7, the budget columns (RE 2025-26,
interim and revised BE 2026-27) still add up, but the printed total of the
estimate or spent-to-date column does not match its own lines (for example
p. 52, where the printed total leaves out a work's ₹10.27 crore spent). The
works are kept and the difference is published with the head.

Districts: a work is placed in a district only when its own text names the
district ("… in Vellore District"), or else when its executing division is
named after a town in one district (basis `division`). Works with neither
stay unplaced.
