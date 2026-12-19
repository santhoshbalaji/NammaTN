# RBI state finances (B7)

`backend/internal/budgetdata/rbi_state_finances.json`: Tamil Nadu next to the
other states, from the Reserve Bank of India's "State Finances: A Study of
Budgets of 2025-26" (released 23 Jan 2026). Shown at the bottom of
/budget/fiscal-health; served at `GET /api/v1/budget/state-comparison`; CSV at
`/budget/downloads/state-comparison.csv`.

Source: the Study's own HTML statements on www.rbi.org.in
(`PublicationsView.aspx?id=...`, plain HTTP). The XLSX/PDF copies are behind a
bot challenge and are not used. Statements are found by title on the
publication index page; the page ids and SHA-256 of what was read are stored in
the JSON (`documents`).

## Rebuild

```sh
python3 -I scripts/rbi-state-finances/build_snapshot.py --edition 2025-26 \
  --save-html /tmp/rbi-2025-26 --out backend/internal/budgetdata/rbi_state_finances.json
# offline, from saved pages (index.html + <id>.html):
python3 -I scripts/rbi-state-finances/build_snapshot.py --edition 2025-26 \
  --from-dir /tmp/rbi-2025-26 --out backend/internal/budgetdata/rbi_state_finances.json
```

Next year: run with the new `--edition`, then update the totals pinned in
`rbi_state_finances_test.go` and the `TN_REPO` pins in the script.

## What it refuses to write without

- 28 states + 3 UTs + "All States and UTs" in every statement, same names and order.
- State rows add up to RBI's printed All States and UTs total within Rs 1 crore:
  Statement 2 (receipts, expenditure, deficit), 3 (GFD), 13 (gross interest), 19 (liabilities).
- Deficit = expenditure - receipts per state (Statements 2, 3).
- Implied GSDP (Statement 19 / Statement 20) agrees with Statement 2 / Statement 33
  for every state and year, within 1% or within the rounding band of the printed ratios.
- All-states GFD and RD equal Appendix Table 1 for all three years.
- Statement 1's interest / revenue receipts equals Statement 13 / Statement 2 (within rounding).
- Tamil Nadu matches the repo: GFD 90,430 and RD 45,121 (2023-24), RD 41,635 (2025-26 BE).

## Indicators

GFD/GSDP and RD/GSDP are computed (deficit / implied GSDP) and labelled so; a value
whose rounding band crosses a one-decimal boundary is flagged `approx` (shown "≈").
Liabilities/GSDP, interest/revenue receipts and committed/revenue expenditure are as
RBI prints them (Statements 20 and 1). RBI's all-states ratios are per cent of GDP.
