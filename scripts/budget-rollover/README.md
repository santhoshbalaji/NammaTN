# Budget rollover: rebuilding the datasets for a new year

One metadata file and one entry point for the datasets that come out of the
Finance Department's budget publications (plan: `docs/budget-rollover-plan.md`).

| Dataset (`run.sh` name) | Parser | Writes into `backend/internal/budgetdata/` |
|---|---|---|
| `demand-books` | `../budget-demand-books/` | `demand_books_<yyyy>_<yy>.json` |
| `works-books` | `../works-books/` | `works_books_<yyyy>_<yy>.json` |
| `central-estimates` | `../central-funds/build_transfers.py` | `central_estimates_<yyyy>_<yy>.json` (2026-27 also `central_direct_transfers_2024_25.json`) |

```sh
python3 -m venv /tmp/budget-env && /tmp/budget-env/bin/pip install pymupdf   # demand books only
PYTHON=/tmp/budget-env/bin/python scripts/budget-rollover/run.sh 2026-27 demand-books > pr-body.md
scripts/budget-rollover/run.sh 2026-27 works-books          # needs poppler's pdftotext
scripts/budget-rollover/run.sh 2026-27 central-estimates
```

`run.sh` downloads into a fresh temporary directory (kept, and printed, so
pages can be checked), builds with `python3 -I`, writes the JSON, runs
`go test ./internal/budgetdata/ -count=1` and prints the PR body on stdout:
whether each file changed, counts, totals, reconciliation, source URLs and
their sha256.

## years.json

Per fiscal year and dataset: the publication URLs and the money columns in the
order the books print them, each `{key, fiscalYear, stage, header}`.

- `stage` is `accounts`, `re`, `be`, `ibe`, `rbe` and, in works books,
  `estimate` and `spentToDate`. `key` is `<stage>_<yyyy>_<yy>` (`rbe_2026_27`),
  `estimate` or `spent_to_<yyyy>_<yy>`: the same scheme as
  `budgetdata.FigureColumn` (PR #293).
- `header` is the printed heading read top to bottom. The parsers find and
  check the columns from it.
- `"format": "legacy"` (2026-27 only) writes the original named fields
  (`legacyField`). Every other year writes a top-level `columns` list and
  `values` keyed by column.
- `"provisional": true` means nobody has read these headings or URLs off a
  published book. `run.sh` refuses such a year without `--allow-provisional`.

## Budget day

2027-28 is provisional: its columns are the **expected** normal-year layout
(Accounts 2025-26, BE 2026-27, RE 2026-27, BE 2027-28), and it has no URLs.

1. Open <https://financedept.tn.gov.in/en/budget-publications/>. File names are
   not predictable (arbitrary upload folder and suffixes), so copy the links
   from the page. `filenamePattern(s)` in `years.json` is only a hint.
2. Open a few books and check every column heading, the page heading of the
   head-of-department table (`pageHeading`, skipped by the demand parser) and,
   for works books, how many money columns there are. Correct `years.json`.
3. Add the URLs: `demandBooks.urls` (ranges with `{n}`), `url` on each works
   publication, `centralEstimates.url`.
4. Run `run.sh 2027-28 <dataset> --allow-provisional`. A parser stops when the
   printed headings differ from `years.json`; fix the entry, or the parser if
   the layout itself changed. Allow time for this.
5. Check figures against the rendered pages (`pdftoppm -r 100 -png`), not only
   the text layer, and the demand total against the budget speech.
6. Set `"provisional": false`, run again, and open a PR with the printed body.

Before the new files can be served:

- The Go package must read the `columns` form (PR #293) and embed the new
  year's files. Until then they are written but **not tested or served**;
  the PR body says so for each such file.
- Add reconciliation tests for the new year in `budgetdata`. The current ones
  hold 2026-27's counts and totals.

Publication No. 60 (central transfers) has **no PDF parser** here. Its figures
are a checked extract (`../central-funds/pub60/`). A new year needs a new
extract (`pub60/central_transfers_<yyyy>_<yy>.json`), a re-read override list
(`estimate_overrides_<yyyy>_<yy>.json`), the PDF's `sha256` and the printed
abstract-versus-detail gap (`abstractGapThousand`) in `years.json`. `run.sh`
refuses a download whose sha256 differs from the one recorded.

The 2026-27 books sit under `…/my-documents/2020/07/`. If the department
reuses those links for a later year, a 2026-27 rebuild will stop at the
heading check (demand and works books) or the sha256 check (Pub 60).

Not covered here: Policy Notes, announcements, CAG accounts, RBI figures.

## Tests

```sh
python3 -I -B -m unittest discover -s scripts/budget-rollover -v
/tmp/budget-env/bin/python -I -B -m unittest discover -s scripts/budget-rollover -v   # with the PDF tests
```

They build a made-up 2027-28 demand book page with PyMuPDF (skipped where it
is not installed), 2027-28 works-book word positions and a tiny Pub 60 extract,
and check that columns are read from `years.json` and that a different order or
year stops the build. No network or real publication is used. CI does not run
them.
