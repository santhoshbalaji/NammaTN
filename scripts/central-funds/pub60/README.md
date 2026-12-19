# Tamil Nadu Union transfers in the 2026-2027 revised budget

The Tamil Nadu Finance Department’s [publication index](https://financedept.tn.gov.in/en/budget-publications/) lists Publication No. 60 as the 2026-2027 RBE edition. [central_transfers.json](central_transfers.json) transcribes its central tax devolution and revenue grants under major head 1601. [Publication No. 60 (PDF)](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_60-3.pdf).

## Published totals

This table converts from the publication’s **Rupees in Thousands** to **₹ crore**. The JSON keeps the printed unit as integers. The last row is calculated from the two lines in the abstract.

| | 2024-2025 Accounts | 2025-2026 Revised Estimate | 2026-2027 Interim Budget Estimate | 2026-2027 Revised Budget Estimate |
|---|---:|---:|---:|---:|
| Shares in Central Tax | 52,491.8800 | 56,819.2300 | 62,530.6500 | 62,530.6500 |
| Grants in Aid from Central Government | 16,509.3753 | 20,073.1069 | 24,761.6642 | 32,921.5654 |
| Calculated sum | 69,001.2553 | 76,892.3369 | 87,292.3142 | 95,452.2154 |

Both printed lines are on PDF page 7, printed page 6. The transfer tables in the cited RBE publications contain only the **Revised Estimate** for 2025-2026. For 2026-2027 they print both budget estimates. The **Revised Budget Estimate** is the current figure in this edition. [Publication No. 60, abstract](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_60-3.pdf#page=7).

## Extraction and page references

`central_transfers.json` is a checked extract; there is no script here that
produces it from the PDF. For another fiscal year, make a new
`central_transfers_<yyyy>_<yy>.json` in the same shape, with the headings and
the PDF's sha256 recorded in
[`../../budget-rollover/years.json`](../../budget-rollover/years.json).

Run these commands from this directory. Downloads use a browser-like user agent and follow redirects.

~~~
base='https://financedept.tn.gov.in/en/my-documents/2020/07'
budget_ua='Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36'
mkdir -p pdf
for file in Publication_No_60-3.pdf Publication_No_61-1.pdf Publication_No_62-3.pdf Publication_No_63-2.pdf; do
  curl -fL --retry 2 -A "$budget_ua" "$base/$file" -o "pdf/$file"
done

pub60='pdf/Publication_No_60-3.pdf'
pdfinfo "$pub60"
shasum -a 256 "$pub60"
pdftotext -layout -f 6 -l 11 "$pub60" -
pdftotext -layout -f 26 -l 27 "$pub60" -
for page in 28 32 33 45 47 48 66 68; do
  pdftotext -layout -f "$page" -l "$page" "$pub60" -
done
pdftotext -layout -f 307 -l 335 "$pub60" -
pdftotext -bbox -f 307 -l 335 "$pub60" -
pdftotext -layout -f 34 -l 35 pdf/Publication_No_62-3.pdf -
pdftotext -layout -f 85 -l 85 pdf/Publication_No_62-3.pdf -
pdftotext -layout -f 9 -l 9 pdf/Publication_No_61-1.pdf -
pdftotext -layout -f 87 -l 88 pdf/Publication_No_63-2.pdf -
~~~

Publication No. 60 has 335 PDF pages and SHA-256 **ffc1b4ef035081d0fb5b4958bdf3ed66ebfb3ecb2a319e2f174d1efc2dc9a065**. Page references are 1-based. On the cited pages of Publication No. 60 the printed page number is one less than the PDF page number.

- **Tax share.** Eight amount-bearing lines come from the detailed pages above and were checked against the revenue summary on PDF pages 8–11, printed pages 7–10. The footnote on PDF page 7, printed page 6, also lists 0008.00.901 and 0028. Those heads have no schedule line in Publication No. 60. Budget Memorandum Part I prints explicit zeroes in all four columns for Integrated Goods and Services Tax and Other Taxes on Income and Expenditure. Both supplemental rows cite PDF page 85, printed page 70. For 0045 the amount is the 901 share of net proceeds on PDF page 68, printed page 67. The full major-head total also includes state receipts. [Publication No. 60, tax-share footnote](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_60-3.pdf#page=7), [Budget Memorandum Part I, central tax table](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_62-3.pdf#page=85).
- **Grants.** Python parsed the Poppler bounding boxes for the English labels, accounting-code column, and the four right-aligned amount columns. For every detail page, the ordered amount rows and accounting codes were independently matched to the `-layout` text. Representative pages were rendered with `pdftoppm` to check layout, the bilingual headings, and page footers. The 484 JSON rows cover one major head, three sub-major heads, 17 minor heads, 124 sub-heads, 124 detailed heads, and 215 sub-detailed heads. [Publication No. 60, start of grant detail](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_60-3.pdf#page=307).
- **Codes and values.** `code` is a dot-delimited path, `printedCode` is the label-column code, and `printedAccountCode` preserves the full account code where it appears. A parent row with a separate printed subtotal carries that subtotal once. Its amount citation is `pdfPage` and `printedPage`. `headingPage` cites its printed name, which can be on a different page. `summaryPage` identifies a corroborating amount line in the revenue summary. Printed ellipses and blank amount cells are `null`. Figures printed as `1` are ₹1,000. Signed deductions are preserved. The numeric checks treat a null as zero for addition.
- **Printed label ambiguity.** Publication No. 60 places `1601.07.101.AB`, “Grants for Health Sector [01909]”, under “Post Devolution Revenue Deficit Grant”. That name and parent are both transcribed as printed. Minor head `1601.07.106` is separately named “Grants for Health Sector”. [Publication No. 60, PDF pages 330–331, printed pages 329–330](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_60-3.pdf#page=330), [PDF page 334, printed page 333](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_60-3.pdf#page=334).

## Reconciliation

- The ten tax-share lines sum to the printed abstract in all four columns. All 269 detailed grant parents reconcile with their immediate children, for 1,076 column comparisons. The 21 major, sub-major and minor-head figures in the PDF page 27 summary match the detailed schedule across all four columns. [Publication No. 60, revenue summary](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_60-3.pdf#page=27).
- For **2024-2025 Accounts**, the Publication No. 60 abstract on printed pages 5–6 (PDF pages 6–7) gives **16,509,37,53** for grants. The revenue summary on printed page 26 (PDF page 27) and detailed total on printed page 334 (PDF page 335) give **16,509,37,50**, which is the sum of the three detailed sub-major heads. The abstract is **₹3,000 higher**. The three estimate columns match. Both Accounts values are retained. [Publication No. 60, abstract](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_60-3.pdf#page=7), [summary](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_60-3.pdf#page=27), [detail](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_60-3.pdf#page=335).
- Budget Memorandum Part I agrees with the abstract. Its Accounts figure for Centrally Sponsored Schemes is **10,422,78.97 lakh**, equivalent to **10,422,78,97 thousand**. Publication No. 60’s detailed `1601.06` is **10,422,78,94 thousand**, on printed page 329 (PDF page 330). The Finance Commission and other-transfer figures agree between those sources. The Annual Financial Statement matches the abstract at PDF page 9, and Budget Memorandum Part II matches the detailed total on printed page 79 (PDF page 88). The difference is traceable to the sub-major-head level. [Budget Memorandum Part I, printed page 34](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_62-3.pdf#page=35), [Publication No. 60, detail](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_60-3.pdf#page=330), [Annual Financial Statement](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_61-1.pdf#page=9), [Budget Memorandum Part II](https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_63-2.pdf#page=88).
