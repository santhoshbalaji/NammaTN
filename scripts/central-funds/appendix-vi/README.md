# Tamil Nadu direct Union transfers, 2024–25

Appendix VI of the CAG’s *Finance Accounts 2024-25, Government of Tamil Nadu, Volume II* covers PDF pages 546–556 and printed pages 620–630. Its heading gives the scope and audit status in these words. [Appendix VI, printed page 620](https://d1jmc0u14z2tmp.cloudfront.net/uploads/state_accounts_report/account-report-Finnace-Accounts-VOL-II-2024-25-069985791c52995-23338048.pdf#page=546)

> (funds routed outside State Budget) (Unaudited Figures)

The appendix closes with this source note. [Printed page 630](https://d1jmc0u14z2tmp.cloudfront.net/uploads/state_accounts_report/account-report-Finnace-Accounts-VOL-II-2024-25-069985791c52995-23338048.pdf#page=556)

> Schemewise details in the descending order of releases for the current year are given.  
> The releases for the year 2024-25 are as per the information available in the Controller General of Accounts, Government of India website (downloaded on 24/06/2025).

## Reproduce the extraction

From the directory holding the parser, set `pdf` to the downloaded source file and run the following in Bash or Zsh. Python needs only its standard library. Process substitution streams the bounding boxes without saving an intermediate file.

```bash
pdf=/absolute/path/to/fa2.pdf
python3 -I parse_appendix_vi.py <(pdftotext -f 546 -l 556 -bbox "$pdf" -) direct_transfers.json
```

A saved bounding-box file from the same page range or the full PDF is also valid input.

```bash
python3 -I parse_appendix_vi.py appendix-vi-bbox.html direct_transfers.json
```

The eleven rendered pages have sideways table text. The parser uses the visible grid rules from 144 dpi Poppler renders and validates the three fiscal-year header cells and printed footer on every page. It uses bbox x for rows and negative bbox y for columns. Appendix VI labels its amount columns by fiscal year. It has no numbered column header. The parser uses each cell’s position within the grid to keep wrapped scheme and agency text on the correct row. It flattens line breaks and layout spacing, joins hyphenated wraps, and restores the visible comma after “State Employment Guarantee Fund” on printed page 627, which the PDF text layer encodes as a control character. Printed spellings remain as they appear in the source.

The extraction contains 127 scheme rows in printed order. Central Sector Schemes run from serial 1 to 96, then Centrally Sponsored Schemes restart at 1 and run to 31. Both sections appear on printed page 627. Use the row order and section boundary when interpreting serial numbers.

The printed amount unit is **₹ in lakh**. `amount` is 2024–25 and `amountPrev` is 2023–24. The 2022–23 column is included in the reconciliation checks. The printed `..` is represented as `null`, and only numeric cells contribute to the sums. There are 64 numeric 2024–25 cells and 69 numeric 2023–24 cells. All release cells were readable. The grand total’s asterisk is attached to the total in JSON.

## Reconciliation

The 2024–25 grand total is **₹28,07,457.09 lakh (₹28,074.5709 crore)** in the table. Both subtotals and the grand total reconcile exactly to their displayed row amounts for 2024–25 and 2023–24. The three printed 2022–23 totals differ from the sums of the displayed rows. The table below uses exact decimal arithmetic, and the difference is the row sum minus the printed total. [Central Sector subtotal, printed page 627](https://d1jmc0u14z2tmp.cloudfront.net/uploads/state_accounts_report/account-report-Finnace-Accounts-VOL-II-2024-25-069985791c52995-23338048.pdf#page=553) · [Centrally Sponsored subtotal and grand total, printed page 630](https://d1jmc0u14z2tmp.cloudfront.net/uploads/state_accounts_report/account-report-Finnace-Accounts-VOL-II-2024-25-069985791c52995-23338048.pdf#page=556)

| Fiscal year | Printed total | PDF / printed page | Printed (₹ lakh) | Row sum (₹ lakh) | Difference (₹ lakh) |
| --- | --- | --- | ---: | ---: | ---: |
| 2024–25 | Central Sector | 553 / 627 | 20,81,434.12 | 20,81,434.12 | 0.00 |
| 2024–25 | Centrally Sponsored | 556 / 630 | 7,26,022.97 | 7,26,022.97 | 0.00 |
| 2024–25 | Grand total | 556 / 630 | 28,07,457.09 | 28,07,457.09 | 0.00 |
| 2023–24 | Central Sector | 553 / 627 | 16,24,555.82 | 16,24,555.82 | 0.00 |
| 2023–24 | Centrally Sponsored | 556 / 630 | 13,83,996.71 | 13,83,996.71 | 0.00 |
| 2023–24 | Grand total | 556 / 630 | 30,08,552.53 | 30,08,552.53 | 0.00 |
| 2022–23 | Central Sector | 553 / 627 | 18,52,087.53 | 18,52,087.55 | +0.02 |
| 2022–23 | Centrally Sponsored | 556 / 630 | 9,29,566.35 | 9,29,566.36 | +0.01 |
| 2022–23 | Grand total | 556 / 630 | 27,81,653.88 | 27,81,653.91 | +0.03 |

On printed page 630, the asterisk reads “* Actual figure is ₹ 2,80,74,57,10,014/-”. This exceeds the 2024–25 table grand total of ₹2,80,74,57,09,000 by **₹1,014**. The JSON preserves both amounts and sets `reconcile.ok` to `false` for the 2022–23 row-sum differences and the footnote difference. The individual 2024–25 and 2023–24 table checks are all `true`. [Printed page 630](https://d1jmc0u14z2tmp.cloudfront.net/uploads/state_accounts_report/account-report-Finnace-Accounts-VOL-II-2024-25-069985791c52995-23338048.pdf#page=556)
