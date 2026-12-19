# Budget 2027-28 rollover: build-ready plan

Plan written 2026-12-04 (Claude Fable 5.2) for the 2027-28 rollover; the owner approved "Budget 2027-28 readiness" with the defaults in section 6. PR 1 (year resolver: `backend/internal/budgetyear`, `GET /budget/current-year`) is the first step.

Note: the Finance Department's file URLs are not a predictable pattern. Today's books live in an arbitrary upload folder with random suffixes (`…/my-documents/2020/07/DemandBook_41-3.pdf`, but `DemandBook_2.pdf`), so the watcher has to read the listing page, not guess file names.

## 1. Inventory

### Datasets

| Dataset | Source | Expected | Path today |
|---|---|---|---|
| Demand books (57) | Listing `financedept.tn.gov.in/en/budget-publications/`; prefix hard-coded in `store/budget_demand_books.go:20` and `scripts/budget-demand-books/build_budgetdata.py:5` | Feb–Mar 2027 | `parse_demands.py` → `build_budgetdata.py` → embedded `budgetdata/demand_books_2026_27.json` → boot seed `seedDemandBooks` + `applyDemandBookAllocations` |
| Speech, Citizen Budget, MTFP | Same site; URLs in `store/budget_transparency.go:24-29` | Budget day | Hand-typed Go seeds (`budget_whitepaper.go:89-110,195`, `budget_transparency.go:574-587`) |
| Budget announcements | Speech | Budget day | Go seeds `budget_transparency_seed.go`, `_p0_seed.go`, `_audit.go`, `announcement_evidence_seed.go` |
| Works books, Pub 58/59/67 | URLs in `scripts/works-books/parse_works.py:40-44` | With the books | Embedded `works_books_2026_27.json` (`budgetdata/works_books.go:17`) |
| Pub 60 central transfers | `scripts/central-funds/pub60/` | With the books | `build_transfers.py` → embedded `central_estimates_2026_27.json` (`central_transfers.go:30`) |
| Policy Notes | `cms.tn.gov.in/…/docfiles/<code>_e_pn_<yyyy>_<yy>.pdf` | Mar–Jun 2027 | Embedded `policy_note_candidates.json` (244 rows) → pending in `policy_note_tables` → `/admin/policy-notes`. No extraction script is in the repo. |
| Document registry | Hand-maintained | — | `budgetdata/department_sources.json` |
| CAG monthly | — | Daily | `internal/cagmki`; rolls by itself, apart from the 2026-27 notes at `store/budget_monthly.go:197-260` |
| CAG Appropriation Accounts | cag.gov.in | Late 2026–2027 | `appropriation_accounts_<year>.json`; the loader is already multi-year |
| RBI State Finances | rbi.org.in | Yearly | `scripts/rbi-state-finances/build_snapshot.py --edition` (already parameterised) |

### Hard-coded year

Backend defaults:
- `handler/budget.go:49` (`budgetFiscalYearFallback`)
- `handler/budget_transparency.go:31` (`transparencyYear` returns the literal, not the latest published year)
- `store/budget_transparency.go:24` (`transparencyFY`)
- `commitwatch/watch.go:201` (fixed `since` date)

Year baked into the schema and JSON shape (the deepest problem):
- `budgetdata/demand_books.go:16,32-33` (`IBE2026_27`, `RBE2026_27`)
- `store/budget_demand_books.go:51,107-158,221-222,248-249,295-335,408,471` (columns `net_ibe_2026_27`, `rbe_2026_27`)
- `store/budget_transparency.go:293-294,838-851`
- `handler/budget_sources.go:412-422,595,658`
- `handler/works_books.go:20-21,65-66,84`
- `budgetdata/works_books.go:26-27`
- `scripts/works-books/parse_works.py:25,510`
- `scripts/budget-demand-books/parse_demands.py:74,108`
- `scripts/central-funds/build_transfers.py:30-31,168,315`

Frontend:
- `core/budget/budget-transparency.service.ts:23-109` (ten `year = '2026-27'` defaults)
- `core/budget/department-budget.service.ts:13`
- `core/budget/budget-transparency.models.ts:46-48,70-72`
- `pages/public-dashboards/department-budget.helpers.ts:44-154`
- `pages/budget/budget-works.component.ts:28` (`WORKS_YEAR`) and `budget-works.ts:38-67`
- `pages/budget/budget-demands-table.component.ts:50-128`
- `pages/budget/budget-demand-detail.component.ts:55-120`
- `pages/budget/budget-fiscal-health.component.html:50-76`
- `pages/departments/department-delivery.component.ts:77`
- `pages/announcements/announcements-scorecard.component.ts:453`
- `pages/open-data/open-data.component.ts:166-193`
- Label keys in `ui/detail/detail.i18n.ts:39-105` and `ui/dashboard/dashboard.i18n.ts:120-228`
- SEO text in `core/meta/page-meta.ts:314` and `handler/seo_meta.go:125,718`

## 2. Year model

**Recommendation: one server-resolved current year, with every figure column described by metadata instead of by name.**

- **Columns.** 2026-27 was an election year (Accounts 2024-25, RE 2025-26, Interim BE, Revised BE). A normal 2027-28 book should print Accounts 2025-26, BE 2026-27, RE 2026-27, BE 2027-28. Replace the named fields with `columns: [{key, fiscalYear, stage}]` plus `values[]` per row, in the JSON, DB and API. The frontend renders headers from the metadata, with i18n keys like `'{stage} {year}'`. Without this, every year needs a schema migration and about 60 label edits.
- **Current year.** `GET /budget/years` returns `{years, current, previous, coverage}`. `current` is the latest published year whose April has started, otherwise the running financial year. So in Feb–Mar 2027 the default stays 2026-27, with a notice "Budget 2027-28 has been presented" linking to `?year=2027-28`. On 1 April it flips with no deploy. All handlers and services use this resolver; the hub currently uses a calendar rule (`budget-state.store.ts:269`) while the API uses latest-published, and they will disagree.
- **URL.** `?year=2027-28` on `/budget/*` and `/departments/:slug/budget`, omitted for the current year (canonical URL has no year). Unknown or draft years fall back to current with a notice. I did not confirm whether the hub writes the year to the URL today; `budget-hub.component.ts:79` suggests it is store-only.
- **Previous year.** 2026-27 stays in the year select. Its embedded snapshots stay in the binary.
- **Comparison.** The headline is BE 2027-28 against RE 2026-27, both as printed in the new book. A secondary line shows RBE 2026-27 from our stored snapshot, labelled by its source. Never mix the two without labels.
- **Partial ingestion.** `coverage` is a per-year, per-dataset state: `none | detected | pending_review | live`. Each department-tab panel shows its own year's data or a `ui-notice` such as "The Policy Note 2027-28 is not published yet. Showing 2026-27", with a link. No panel silently shows old figures under a new heading. `department_budget.go:142-144` already blanks draft years; extend that per panel.

## 3. Detection: `internal/budgetwatch`

Modelled on commitwatch (it can reuse `UpsertWatchSource` / `MarkWatchRun`).

- **URLs.**
  - The Finance listing and the budget-speech page: collect PDF links whose text or filename carries the target year.
  - cms.tn.gov.in: probe `<code>_e_pn_2027_28.pdf` for every code already in `department_sources.json`.
  - The CAG Tamil Nadu state-accounts listing, for the 2025-26 Appropriation and Finance Accounts.
  - The RBI State Finances index.
- **Cadence.** Daily; every 2 hours from 1 Feb to 30 Jun. Conditional GETs, one request per host at a time.
- **False positives.** A document counts only if all of these hold:
  - 200, starts with `%PDF`, and larger than 50 KB (guards against soft-404 HTML).
  - The year token is in the link.
  - It is seen on two consecutive polls.
  - Its sha256 is stored, so a replaced file re-raises as "changed".
  - Demand books raise one task only when at least 50 of 57 are present; below that the state is "arriving (n/57)".
- **Admin view.** A new `/admin/budget-rollover` page: one row per dataset with state, document links, first-seen date, checks, and the next action. It also sends a bell notification to admins. The page is built from `ui-directory-page` and `ui-data-table`.

## 4. Ingestion per dataset

Embedded snapshots stay, for one main reason: CI has no database, so the reconciliation tests in `go test ./internal/budgetdata/` can only gate a file in git. The diff is reviewable and rollback is a revert. The cost is a deploy of about 11 minutes per dataset, which is acceptable. The existing draft/publish flag already separates "deployed" from "live". Moving parsing into the server would mean porting the PyMuPDF parsers to Go, which is not worth it.

| Dataset | Automatic | Review | Checks before publish |
|---|---|---|---|
| Demand books | Download, parse, build, open PR | One publish click (existing endpoint) | Head-of-department breakdowns reconcile; the 57 nets sum to the speech total; the BE 2026-27 column equals our stored RBE 2026-27 per demand (differences listed); every demand maps to a department |
| Works books | Same | None | Head totals equal the Pub 58/59/67 abstracts and the matching demand's capital heads (existing "Differences") |
| Pub 60 | Same | Only for new unmapped sub-heads (`scheme_map.json`) | Mapped plus unmapped equals the book total |
| Policy Notes | Extract candidates, PR | Mandatory per table (`checked=true`, unchanged) | `Validate()`; official-URL rule; a hash change returns the row to pending |
| Announcements | Draft candidates from the speech into a queue | Mandatory | Amount matches the demand-book provision or carries a reconciliation note |
| Speech/MTFP headline figures | Draft year cloned by the watcher | Finance figures typed or confirmed | Receipts, expenditure and deficit identity |
| CAG Appropriation 2025-26 | Existing `cagappropriation` parser + PR | None | Existing grant-total tests |
| RBI | Existing script | None | Existing tests |

Scripts gain `--year` and read a small `scripts/budget-rollover/years.json` holding column headers and publication URLs. One entry point, `run.sh <year> <dataset>`, downloads into an empty directory, runs the parsers with `python3 -I`, runs the Go tests and prints the PR body. Policy Notes and announcements need a new `policy_note_candidates_<year>.json` split and a small DB-backed announcement candidate queue.

## 5. PR breakdown

**Do now (all mergeable before 2027-28 exists):**

1. **Year resolver.** Add a backend `budgetyear` package (parse, previous, current) and replace the literals in `budget.go:49`, `budget_transparency.go:31` and `store/budget_transparency.go:24`. `GET /budget/years` gains `current`/`previous` (then `api:gen`). Frontend service defaults are removed. *Accept:* table tests for Feb, 31 Mar and 1 Apr; pages unchanged.
2. **Generic columns.** Embedded JSON, the Go types, DB columns (additive migration, backfilled, old columns dropped in a later PR), API, CSV downloads. *Accept:* golden-file test showing 2026-27 API values and CSVs unchanged apart from renamed fields. Test the SQL read-only on prod first, per the existing CI note.
3. **Multi-year registries.** Glob-embed `demand_books_*.json`, `works_books_*.json` and `central_estimates_*.json`, as appropriation accounts already do; handlers select by year. Add a `testdata/` fake 2027-28 (3 demands, 1 works book) to prove two years coexist and that a draft year stays hidden.
4. **Frontend year model.** `?year=`, metadata-driven headers, parameterised i18n keys with Tamil, coverage notices, comparison line, SEO text. Report bundle deltas; run `ui:lint`. Specs use the fake year.
5. **Script parameterisation** plus `run.sh`. Synthetic PDF fixtures generated in the test with PyMuPDF, using normal-year column headers.
6. **`budgetwatch` and `/admin/budget-rollover`.** HTML fixtures in `testdata/` (listing with and without 2027-28 links, soft-404, replaced file).
7. **Announcement candidate queue** and Policy Note per-year files. Removes the dependency on Go seed edits.

**Only when documents exist:** 8. demand books 2027-28, 9. works books and Pub 60, 10. announcements, 11. Policy Notes in batches as they are tabled, 12. CAG 2025-26 accounts (may come first).

## 6. Risks and open questions

Risks:
- **Prod reachability.** The VPS is firewalled from some government hosts (TNGIS). Whether it reaches financedept and cms.tn.gov.in is unverified; test in PR 6. Fallback: run the watcher as a scheduled job off the VPS.
- **Book layout.** The normal-year column layout is an assumption, and the parser regexes (`parse_demands.py:74`) are tuned to four specific columns. Budget half a day of parser fixes on budget day.
- **Renumbering.** Demand numbers or departments may be reorganised; the mapping check will fail loudly, by design.
- **Complaints.** No change here adds issue counts to budget pages. Add a test asserting the department budget payload has no issue fields.

Questions, with my default if you don't answer:
1. **Who publishes the demand-book year?** Default: one click by you on the rollover page after checks pass. The alternative is auto-publish when all checks are green.
2. **Before 1 April, which year is the default?** Default: 2026-27, with a notice linking to 2027-28.
3. **Who reviews 2027-28 Policy Note tables and announcements?** Default: the same staff queue as today; nothing is shown until approved.
4. **Who runs the parse step when the watcher fires?** Default: an agent session under your existing autonomous-merge rule opens and merges the PR; you only publish.
