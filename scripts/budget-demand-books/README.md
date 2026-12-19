# Budget demand books → `backend/internal/budgetdata`

Extracts the official Tamil Nadu demand books (Finance Department,
financedept.tn.gov.in) into the embedded dataset the backend seeds from.

The whole procedure (download, build, test, PR body), from the repo root:

```sh
python3 -m venv /tmp/budget-env && /tmp/budget-env/bin/pip install pymupdf
PYTHON=/tmp/budget-env/bin/python scripts/budget-rollover/run.sh 2026-27 demand-books
```

URLs and column headings per fiscal year are in
[`../budget-rollover/years.json`](../budget-rollover/years.json); see
[its README](../budget-rollover/README.md).

By hand, from this directory (`env` is a venv with `pip install pymupdf`):

1. Download the 55 demand books plus Debt Charges (56) and Public Debt
   Repayment (57) into an empty folder as `d1.pdf` … `d57.pdf`
   (the site needs a browser User-Agent).
2. `env/bin/python -I parse_demands.py --year 2026-27 <pdf-dir> parsed.json` —
   English spans only (the Tamil font is dropped); prints one line per demand
   and flags any head-of-department breakdown that does not reconcile. It stops
   unless each book's Net Expenditure column headings are the year's, in order.
3. `python3 -I build_budgetdata.py --year 2026-27 parsed.json` — writes
   `demand_books_2026_27.json` into `backend/internal/budgetdata/` (or into a
   folder or file given as the last argument).
4. `cd backend && go test ./internal/budgetdata/` — checks every demand
   reconciles and the total matches the budget speech.

Amounts in the books are ₹ thousand; the dataset stores ₹ crore.

CAG monthly accounts are refreshed by the server itself; to refresh the
embedded fallback snapshot run `go run ./cmd/cag-mki-snapshot 2026` from
`backend/` and write the output to `internal/budgetdata/cag_mki_snapshot.json`.
