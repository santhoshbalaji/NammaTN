# Central funds (D7)

`backend/internal/budgetdata/central_funds.json`: what the Union government
gave Tamil Nadu in the last audited year, from CAG's Finance Accounts.

| Part | Source |
|---|---|
| Share of Union taxes, grants from the Union | Finance Accounts Vol I, Statement 2 (PDF p. 24) |
| Grant groups: centrally sponsored, Finance Commission, other transfers | Vol I, Statement 3 (PDF pp. 34–35) |
| Government of India release per scheme | Vol II, Appendix V(A) (PDF pp. 512–539) |

Vol I and Vol II are listed at <https://cag.gov.in/ae/tamil-nadu/en/state-accounts-report?defuat_account_report_type=359> (Finance Accounts).

## Rebuild

```sh
mkdir -p /tmp/cf && cd /tmp/cf
curl -sSLo fa2.pdf '<Vol II URL from central_funds.json "releasesUrl">'
pdftotext -bbox -f 512 -l 539 fa2.pdf va.html
python3 -I <repo>/scripts/central-funds/parse_appendix_va.py va.html \
  <repo>/scripts/central-funds/scheme_map.json \
  <repo>/backend/internal/budgetdata/central_funds.json
```

The script exits non-zero unless the releases add up to the printed totals of
each section and the grand total, for both years, and unless the Statement 3
grant groups add up to the Statement 2 total.

## Notes

- The appendix pages are rotated. The text layer's x is the row and y is the
  column. Each word goes to the column whose printed number ("1 … 15") sits
  nearest it. The GoI release (column 8; column 12 for the year before) is
  printed once per scheme block.
- `scheme_map.json` is hand-read. For each Sl.No it gives the Government of
  India scheme name, the department that runs the state schemes listed under
  it, and a short label for charts. Rows that span several departments, or
  that CAG does not map, have no department.
- Statement 3's group totals print in a broken font, so they are the sums of
  their lines; the script checks them against Statement 2.
- Releases are the Union share recorded in PFMS. The grants booked in the
  accounts are a different measure (CAG footnotes ₹486.45 cr of urban local
  body grants and ₹1.08 cr of EAP assistance missing from PFMS). Money the
  Union pays directly, such as MGNREGS wages, is in neither. Don't add these
  measures together.
- For a new year: update the URLs, page numbers, printed totals and RECEIPTS
  in the script; then re-read the map, because Sl.Nos change between years.

## Union money by department (b and c)

`python3 -I build_transfers.py --year 2026-27 <repo>` also places the two
statewide extracts in departments, and fails unless mapped + unmapped add up to
the statewide totals. `scripts/budget-rollover/run.sh 2026-27
central-estimates` runs it after checking that the published Pub 60 still has
the sha256 the extract was made from. The column headings, extract, override
list, abstract gap and Appendix VI inputs for each fiscal year are in
[`../budget-rollover/years.json`](../budget-rollover/years.json);
`--out-dir` writes somewhere else.

- **Pub 60 grants (estimates).** Every grant sub-head prints a five-digit code in
  square brackets after its name: three digits of demand number, two of scheme
  (`[04202]` = Demand 42, Rural Development). The demand number is looked up in
  `backend/internal/budgetdata/department_sources.json` (`demandNumbers` and
  `cagGrantNumbers2024_25`, which is how Demand 4 reaches both Social Justice and
  the renamed Adi Dravidar department). Rows below a sub-head inherit its
  placement. Sub-heads whose code is missing or whose demand is not in the
  registry stay unmapped and are listed under `mapping.unmapped`.
- **Exceptions.** `estimate_overrides.json` moves a scheme-specific sub-head
  that is coded to Demand 16 (Finance) to the department whose 2026-27 demand
  book runs the scheme (`mappedBy: schemeName`, with its basis; the printed
  demand number is kept). Finance Commission grants stay on Finance. Re-read the
  list each year.
- **Appendix VI direct transfers.** The appendix prints no demand number, so
  `direct_map.json` is a hand-checked list: a scheme is placed only when the
  agency the source names is (or belongs to) one department (`agency`), or when
  the same scheme is placed in a department by Pub 60 or CAG's Appendix V(A), or
  named in that department's 2026-27 demand book or Policy Note
  (`schemeName`). Each entry carries its evidence. Everything else (central
  institutions, companies, banks, federations, several agencies) stays unmapped
  under `mapping.unmapped`.
- The three measures (audited releases, budget estimates, direct payments) are
  different and are never added together.
