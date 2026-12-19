#!/usr/bin/env python3
"""Extract Tamil Nadu Finance Accounts 2024-25, Volume II, Appendix VI."""
import argparse
from bisect import bisect_right
from collections import Counter
from dataclasses import dataclass
from decimal import Decimal
from html.parser import HTMLParser
import json
from pathlib import Path
import re

FIRST_PDF_PAGE, LAST_PDF_PAGE = 546, 556
FIRST_PRINTED_PAGE = 620
YEARS = ("2024-25", "2023-24", "2022-23")
TITLE = "Finance Accounts 2024-25, Government of Tamil Nadu, Volume II, Appendix VI"
URL = (
    "https://d1jmc0u14z2tmp.cloudfront.net/uploads/state_accounts_report/"
    "account-report-Finnace-Accounts-VOL-II-2024-25-069985791c52995-23338048.pdf"
)
SECTION_HEADERS = {
    "(a) Central Sector Schemes": "Total Central Sector Schemes",
    "(b) Centrally Sponsored Schemes": "Total Centrally Sponsored Schemes",
}
GRAND_TOTAL = "Grand Total (Centrally Sponsored and Central Sector Schemes)"
# The table is sideways in the PDF content stream. These are the printed
# straight grid rules measured in unrotated bbox points at a 144 dpi render.
# Row rules start at the bottom of the header and include the blank spacer.
ROW_RULES = (
    (136.5, 151, 165, 193.5, 236.5, 258, 286, 308.25, 326.5, 345, 364, 392.5, 411.25, 431, 450, 478.5, 502.75, 524.5),
    (125.5, 141.75, 163.5, 192, 220.5, 240.75, 260.5, 303, 332.5, 361, 382.5, 411, 429.5, 472, 492.5, 507.5),
    (136.5, 151, 172, 200.5, 229, 257.5, 277.75, 320.5, 349, 406, 434.5, 455, 483.5, 525.5),
    (118.75, 133.5, 148, 176.5, 197.5, 226, 254.5, 283, 311.5, 354.25, 382.75, 407.75, 436.25, 479),
    (129.5, 143.75, 172.25, 200.75, 215, 243.5, 273.5, 297, 325.5, 345.25, 388, 416.5, 445, 468, 496.5),
    (115.5, 129.5, 172.5, 201, 229.5, 272.25, 294, 336.5, 355.5, 398.5, 427, 469.5, 490.5),
    (136.5, 151, 179.5, 208, 236.5, 265, 284, 298, 326.75, 368.75, 397.25, 412.25, 440.75, 525.5),
    (115.5, 129.5, 158, 186.5, 215, 235.5, 264, 292.5, 321, 335.25, 349.5, 378, 406.5, 435, 478),
    (129.5, 144.5, 164, 192.5, 221, 249.5, 306.75, 327, 355.5, 384, 412.5, 433.5, 462, 490.5),
    (122.5, 136.75, 165.25, 193.75, 213.5, 295, 323.5, 394.75, 423.25, 443, 471.5, 492.5, 521),
    (136.5, 151, 172, 214.5, 243, 300.25, 314.5, 343),
)
# Negate bbox y to obtain columns in the displayed table's reading order.
COLUMN_RULES = (-766.5, -738.75, -525.5, -299.25, -221, -142.5, -68.75)
AMOUNT = re.compile(r"(-?[0-9][0-9,]*\.[0-9]{2}|\.\.)(\s*[*†‡]*)")


@dataclass(frozen=True)
class Word:
    x: float
    y: float
    text: str


class BboxReader(HTMLParser):
    """Read Poppler XHTML, which can contain invalid XML control glyphs."""

    def __init__(self):
        super().__init__()
        self.pages = []
        self.bounds = None
        self.chunks = []

    def handle_starttag(self, tag, attrs):
        if tag == "page":
            self.pages.append([])
        elif tag == "word":
            self.bounds = dict(attrs)
            self.chunks = []

    def handle_data(self, data):
        if self.bounds is not None:
            self.chunks.append(data)

    def handle_endtag(self, tag):
        if tag == "word" and self.bounds is not None:
            bounds = self.bounds
            self.bounds = None
            x = (float(bounds["xmin"]) + float(bounds["xmax"])) / 2
            y = (float(bounds["ymin"]) + float(bounds["ymax"])) / -2
            self.pages[-1].append(Word(x, y, "".join(self.chunks)))


def read_pages(path):
    reader = BboxReader()
    with path.open(encoding="utf-8") as source:
        while chunk := source.read(65536):
            reader.feed(chunk)
    reader.close()
    if len(reader.pages) == LAST_PDF_PAGE - FIRST_PDF_PAGE + 1:
        return reader.pages
    if len(reader.pages) >= LAST_PDF_PAGE:
        return reader.pages[FIRST_PDF_PAGE - 1 : LAST_PDF_PAGE]
    raise ValueError("Use bbox output for all pages 546–556 or the full PDF.")


def lines(words):
    """Restore visual line order within a column of a printed row."""
    result = []
    for word in sorted(words, key=lambda word: word.x):
        if not result or word.x - result[-1][0].x > 2:
            result.append([])
        result[-1].append(word)
    return [
        " ".join(word.text for word in sorted(line, key=lambda word: word.y))
        for line in result
    ]


def cell_text(words):
    # The CAG PDF encodes the visible comma after “Guarantee Fund” as U+000F.
    text = ""
    for line in lines(words):
        if text and not text.endswith(("-", "/")):
            text += " "
        text += line
    return text.replace("Fund\x0f Tamil Nadu", "Fund, Tamil Nadu")


def grid_rows(words, rules):
    rows = [[] for _ in range(len(rules) - 1)]
    for word in words:
        row = bisect_right(rules, word.x) - 1
        if 0 <= row < len(rows) and COLUMN_RULES[0] < word.y < COLUMN_RULES[-1]:
            rows[row].append(word)
    return rows


def read_amount(text, location, issues):
    match = AMOUNT.fullmatch(text)
    if match is None:
        issues.append(f"{location}: expected an amount or '..', found {text!r}. Stored as null.")
        return None, []
    value, flags = match.groups()
    amount = None if value == ".." else Decimal(value.replace(",", ""))
    return amount, list(flags.strip())


def json_number(value):
    return None if value is None else float(value)


def extract(pages):
    rows, totals, checks, issues = [], [], [], []
    amounts_by_section = {label: [] for label in SECTION_HEADERS.values()}
    grand_amounts = None
    section = None

    for page_offset, (page, rules) in enumerate(zip(pages, ROW_RULES, strict=True)):
        pdf_page = FIRST_PDF_PAGE + page_offset
        printed_page = FIRST_PRINTED_PAGE + page_offset
        if not any(word.text == str(printed_page) and word.x > rules[-1] for word in page):
            raise ValueError(f"Could not verify printed page {printed_page} (PDF page {pdf_page}).")
        for column, year in enumerate(YEARS, start=3):
            if not any(
                word.text == year
                and rules[0] - 18 < word.x < rules[0]
                and COLUMN_RULES[column] < word.y < COLUMN_RULES[column + 1]
                for word in page
            ):
                raise ValueError(f"Could not locate the {year} column on PDF page {pdf_page}.")

        for row in grid_rows(page, rules):
            if not row:
                continue
            heading = cell_text(row)
            if heading in SECTION_HEADERS:
                section = SECTION_HEADERS[heading]
                continue

            cells = [[] for _ in range(len(COLUMN_RULES) - 1)]
            for word in row:
                cells[bisect_right(COLUMN_RULES, word.y) - 1].append(word)
            serial, scheme, agency, *release_text = (cell_text(cell) for cell in cells)
            is_total = scheme in (*SECTION_HEADERS.values(), GRAND_TOTAL)
            if not is_total and (section is None or not serial.isdecimal() or not scheme or not agency):
                raise ValueError(f"Unrecognized row on printed page {printed_page}: {heading!r}")
            description = scheme if is_total else f"{section}, serial {serial}"
            values, flags = [], []
            for year, cell in zip(YEARS, release_text, strict=True):
                value, markers = read_amount(cell, f"Printed page {printed_page}, {description}, {year}", issues)
                values.append(value)
                flags.extend(markers)

            if is_total:
                totals.append(dict(
                    label=scheme, amount=json_number(values[0]), pdfPage=pdf_page,
                    printedPage=printed_page, flags=flags,
                ))
                if scheme == GRAND_TOTAL:
                    grand_amounts = values
                    members = [row_amounts for group in amounts_by_section.values() for row_amounts in group]
                else:
                    members = amounts_by_section[scheme]
                for year, printed, column in zip(YEARS, values, zip(*members), strict=True):
                    row_sum = sum((value for value in column if value is not None), Decimal(0))
                    difference = None if printed is None else row_sum - printed
                    checks.append(dict(
                        label=scheme, fiscalYear=year, rowSum=json_number(row_sum),
                        printedAmount=json_number(printed), difference=json_number(difference),
                        pdfPage=pdf_page, printedPage=printed_page, ok=difference == 0,
                    ))
                continue

            sl = int(serial)
            if sl != len(amounts_by_section[section]) + 1:
                raise ValueError(f"Unexpected serial {sl} for {section} on printed page {printed_page}.")
            amounts_by_section[section].append(values)
            rows.append(dict(
                sl=sl, scheme=scheme, agency=agency, amount=json_number(values[0]),
                amountPrev=json_number(values[1]), flags=flags, pdfPage=pdf_page,
                printedPage=printed_page,
            ))

    counts = {section: len(values) for section, values in amounts_by_section.items()}
    if list(counts.values()) != [96, 31] or [total["label"] for total in totals] != [
        *SECTION_HEADERS.values(), GRAND_TOTAL
    ]:
        raise ValueError("Unexpected scheme row counts or subtotal sequence in Appendix VI.")

    note_start = next(word.x for word in pages[0] if word.text == "(funds")
    opening_note = cell_text([
        word for word in pages[0] if abs(word.x - note_start) < 2 and -600 < word.y < -200
    ])
    unit = cell_text([word for word in pages[0] if abs(word.x - note_start) < 2 and word.y > -200])
    if opening_note != "(funds routed outside State Budget) (Unaudited Figures)" or unit != "( ₹ in lakh)":
        raise ValueError("Unexpected Appendix VI note or unit.")

    closing = lines([word for word in pages[-1] if ROW_RULES[-1][-1] < word.x < 400])
    footnote, *closing_note = closing
    exact_match = re.fullmatch(r"\* Actual figure is ₹ ([0-9,]+)/-", footnote)
    if not exact_match or len(closing_note) != 2:
        raise ValueError("Could not verify the note below the final table.")
    exact_rupees = int(exact_match[1].replace(",", ""))
    table_rupees = None if grand_amounts[0] is None else int(grand_amounts[0] * 100_000)
    footnote_difference = None if table_rupees is None else exact_rupees - table_rupees
    caveats = [
        "The printed '..' is stored as null. Only numeric amounts contribute to the row sums.",
        "The appendix also prints 2022-23. Reconciliation covers that column. The scheme rows contain 2024-25 and 2023-24.",
        *issues,
    ]
    for check in checks:
        if check["difference"] not in (None, 0):
            year, page = check["fiscalYear"], check["printedPage"]
            difference = check["difference"]
            caveats.append(
                f"For {check['label']} in {year} on printed page {page}, "
                f"subtracting the printed total from the row sum gives {difference:+.2f} lakh."
            )
    if footnote_difference not in (None, 0):
        caveats.append(
            f"On printed page 630, the 2024-25 exact-rupee footnote and the table grand total "
            f"differ by ₹{abs(footnote_difference):,}."
        )
    return {
        "source": {"title": TITLE, "url": URL, "pdfPages": [FIRST_PDF_PAGE, LAST_PDF_PAGE]},
        "unit": unit.removeprefix("( ").removesuffix(")"),
        "note": opening_note,
        "rows": rows,
        "totals": totals,
        "reconcile": {
            "ok": not issues and all(check["ok"] for check in checks) and footnote_difference == 0,
            "details": {
                "rowCountsBySection": {heading: counts[label] for heading, label in SECTION_HEADERS.items()},
                "rowCountsByPdfPage": dict(Counter(row["pdfPage"] for row in rows)),
                "checks": checks,
                "closingNote": {
                    "text": "\n".join(closing_note), "pdfPage": LAST_PDF_PAGE, "printedPage": 630,
                },
                "exactRupeeFootnote": {
                    "text": footnote, "flag": "*", "pdfPage": LAST_PDF_PAGE, "printedPage": 630,
                    "amountRupees": exact_rupees, "tableAmountRupees": table_rupees,
                    "differenceRupees": footnote_difference,
                },
            },
        },
        "caveats": caveats,
    }


def main():
    arguments = argparse.ArgumentParser(description=__doc__)
    arguments.add_argument("bbox", type=Path)
    arguments.add_argument("output", type=Path)
    args = arguments.parse_args()
    result = extract(read_pages(args.bbox))
    args.output.write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
