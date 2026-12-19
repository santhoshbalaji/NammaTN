"""The ingestion scripts against a made-up 2027-28 budget: a normal year's
columns (Accounts 2025-26, BE 2026-27, RE 2026-27, BE 2027-28), which no
published book has been read for yet.

    python3 -I -B -m unittest discover -s scripts/budget-rollover -v

Standard library only. The demand-book tests draw a small PDF with PyMuPDF and
are skipped where it is not installed: run them with the demand books' venv
(`env/bin/python -I -B -m unittest ...`).
"""
import importlib.util
import json
import os
import subprocess
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
SCRIPTS = os.path.dirname(HERE)
sys.path.append(HERE)
import budgetyears

try:
    import pymupdf
except ImportError:
    pymupdf = None

KEYS = ["accounts_2025_26", "be_2026_27", "re_2026_27", "be_2027_28"]


def script(rel):
    path = os.path.join(SCRIPTS, rel)
    spec = importlib.util.spec_from_file_location(os.path.splitext(os.path.basename(path))[0], path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class YearsFile(unittest.TestCase):
    def test_every_entry_loads(self):
        with open(budgetyears.PATH, encoding="utf-8") as f:
            years = json.load(f)["years"]
        for year in years:
            for dataset in budgetyears.DATASETS:
                cfg = budgetyears.load(year, dataset)
                self.assertEqual(cfg["columns"][-1]["fiscalYear"], year)

    def test_2027_28_is_a_provisional_normal_year(self):
        cfg = budgetyears.load("2027-28", "demand-books")
        self.assertTrue(cfg["provisional"])
        self.assertEqual([c["key"] for c in cfg["columns"]], KEYS)
        self.assertEqual([budgetyears.column_label(c) for c in cfg["columns"]],
                         ["Accounts 2025-26", "BE 2026-27", "RE 2026-27", "BE 2027-28"])
        with self.assertRaises(budgetyears.YearError):
            budgetyears.downloads("demand-books", cfg)  # no URLs yet

    def test_output_names(self):
        self.assertEqual(budgetyears.output_name("demand-books", "2027-28"), "demand_books_2027_28.json")
        self.assertEqual(budgetyears.output_names("central-estimates", budgetyears.load("2027-28", "central-estimates")),
                         ["central_estimates_2027_28.json"])

    def test_run_refuses_a_provisional_year(self):
        r = subprocess.run([os.path.join(HERE, "run.sh"), "2027-28", "demand-books"], capture_output=True,
                           text=True, env=dict(os.environ, PYTHON=sys.executable))
        self.assertNotEqual(r.returncode, 0)
        self.assertIn("provisional", r.stderr)


# --- demand books ------------------------------------------------------------

COLUMN_X = [300, 370, 440, 510]
NORMAL_HEADINGS = [("2025-2026", ["Accounts"]), ("2026-2027", ["Budget", "Estimate"]),
                   ("2026-2027", ["Revised", "Estimate"]), ("2027-2028", ["Budget", "Estimate"])]


def demand_pdf(path, headings):
    """One page laid out like a demand book: gross box, Net Expenditure table, heads of department."""
    doc = pymupdf.open()
    page = doc.new_page(width=595, height=842)

    def put(x, y, text):
        page.insert_text((x, y), text, fontsize=7, fontname="helv")

    def figures(y, values):
        for x, v in zip(COLUMN_X, values):
            put(x, y, v)

    put(40, 40, "DEMAND 99 DEPARTMENT OF TESTS")
    put(40, 60, "ESTIMATE OF THE AMOUNTS REQUIRED")
    figures(80, ["10,00,00", "5,00,00", "...", "15,00,00"])
    put(40, 92, "DEMAND FOR GRANT-Voted")
    put(40, 120, "Net Expenditure")
    put(420, 120, "Rupees in Thousands")
    for x, (year, words) in zip(COLUMN_X, headings):
        put(x, 134, year)
        for i, word in enumerate(words):
            put(x + 4, 146 + 10 * i, word)
    put(40, 180, "2059")
    put(80, 180, "PUBLIC WORKS")
    figures(180, ["1,00,00", "2,00,00", "3,00,00", "4,00,00"])
    put(40, 194, "4059")
    put(80, 194, "CAPITAL OUTLAY")
    figures(194, ["...", "50,00", "60,00", "70,00"])
    put(40, 220, "BUDGET ESTIMATE 2027-2028")
    put(40, 234, "Head of Department")
    put(40, 250, "1 001 01 DIRECTORATE OF TESTS 1-2")
    put(80, 262, "Voted 10,00,00 5,00,00 ... 15,00,00")
    put(40, 280, "TOTAL")
    doc.save(path)
    doc.close()


@unittest.skipUnless(pymupdf, "PyMuPDF is not installed: demand-book PDF tests not run")
class DemandBooks(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.TemporaryDirectory()
        self.addCleanup(self.dir.cleanup)
        self.pdf = os.path.join(self.dir.name, "d99.pdf")
        self.parser = script("budget-demand-books/parse_demands.py")
        self.cfg = budgetyears.load("2027-28", "demand-books")

    def test_columns_come_from_the_year(self):
        demand_pdf(self.pdf, NORMAL_HEADINGS)
        parsed = self.parser.parse(self.pdf, 99, self.cfg)
        self.assertEqual(parsed["title"], "DEPARTMENT OF TESTS")
        self.assertEqual([h["majorHead"] for h in parsed["netHeads"]], ["2059", "4059"])
        self.assertEqual(parsed["net"], dict(zip(KEYS, [1.0, 2.5, 3.6, 4.7])))
        self.assertEqual(parsed["units"][0]["name"], "DIRECTORATE OF TESTS")
        self.assertTrue(parsed["unitsReconcile"])

        build = script("budget-demand-books/build_budgetdata.py")
        cfg = dict(self.cfg, urls=[{"from": 99, "to": 99, "url": "https://example.invalid/{n}.pdf"}])
        doc = build.build([parsed], cfg)
        self.assertEqual((doc["fiscalYear"], doc["version"]), ("2027-28", "BE"))
        self.assertEqual([c["key"] for c in doc["columns"]], KEYS)
        self.assertEqual(doc["columns"][-1], {"key": "be_2027_28", "fiscalYear": "2027-28", "stage": "be",
                                              "label": "BE 2027-28"})
        demand = doc["demands"][0]
        self.assertEqual(demand["net"], {"values": dict(zip(KEYS, [1.0, 2.5, 3.6, 4.7]))})
        self.assertEqual(demand["majorHeads"][1]["values"], dict(zip(KEYS, [0.0, 0.5, 0.6, 0.7])))
        self.assertNotIn("rbe2026_27", json.dumps(doc))
        self.assertIn("(Accounts 2025-26, BE 2026-27, RE 2026-27, BE 2027-28)", doc["unitNote"])

    def test_other_column_order_stops(self):
        demand_pdf(self.pdf, [NORMAL_HEADINGS[i] for i in (0, 2, 1, 3)])  # RE before BE
        with self.assertRaisesRegex(SystemExit, "not the ones in years.json"):
            self.parser.parse(self.pdf, 99, self.cfg)

    def test_another_years_layout_stops(self):
        demand_pdf(self.pdf, NORMAL_HEADINGS)
        with self.assertRaisesRegex(SystemExit, "not the ones in years.json"):
            self.parser.parse(self.pdf, 99, budgetyears.load("2026-27", "demand-books"))


# --- works books -------------------------------------------------------------

def word(x, y, text, width=30):
    return (x, y, x + width, y + 8, text)


def works_page(headings, work=("1,00", "20", "30", "40", "50")):
    """pdftotext word boxes for one Publication 58 page with one work and its TOTAL."""
    xs = [250, 310, 370, 430, 490]
    words = [word(xs[0], 100, "Estimate"), word(xs[0], 110, "Amount")]
    for x, (top, year) in zip(xs[1:], headings):
        words += [word(x, 100, top), word(x, 130, year)]
    words += [word(40, 230, "46."), word(60, 230, "C1:Test"), word(95, 230, "work")]
    words += [word(x, 230, v) for x, v in zip(xs, work)]
    words += [word(40, 260, "TOTAL"), word(75, 260, "4059", 18), word(95, 260, "01", 10),
              word(108, 260, "051", 15), word(125, 260, "AL", 12)]
    words += [word(x, 260, v) for x, v in zip(xs, work)]
    return words


WORKS_HEADINGS = [("Expenditure", "31-3-2026"), ("Budget", "2026-27"), ("Revised", "2026-27"), ("Budget", "2027-28")]


class WorksBooks(unittest.TestCase):
    def setUp(self):
        self.parser = script("works-books/parse_works.py")
        self.parser.configure(budgetyears.load("2027-28", "works-books"))
        self.keys = ["estimate", "spent_to_2025_26", "be_2026_27", "re_2026_27", "be_2027_28"]

    def read(self, headings):
        report = {"skipped": [], "pages": {}}
        book = self.parser.Book("58")
        for line in self.parser.page_rows({1: works_page(headings)}, report):
            book.feed(*line)
        book.close_item()
        return book, report

    def test_columns_come_from_the_year(self):
        book, report = self.read(WORKS_HEADINGS)
        self.assertEqual(report, {"skipped": [], "pages": {1: ""}})
        works = self.parser.finish(book, False)
        self.assertEqual(works[0]["values"], dict(zip(self.keys, [100, 20, 30, 40, 50])))
        self.assertNotIn("rbe2026", works[0])
        self.assertTrue(book.heads[0]["reconciles"])
        self.assertEqual(book.heads[0]["printedTotal"], [100, 20, 30, 40, 50])

    def test_another_years_book_stops(self):
        _, report = self.read([(a, b.replace("2027-28", "2028-29")) for a, b in WORKS_HEADINGS])
        with self.assertRaisesRegex(SystemExit, "do not print the years"):
            self.parser.check_headings("58", report)

    def test_other_column_order_stops(self):
        headings = [WORKS_HEADINGS[i] for i in (0, 2, 1, 3)]  # Revised before Budget
        with self.assertRaisesRegex(SystemExit, "not in the order"):
            self.read(headings)


# --- Publication 60 ----------------------------------------------------------

class CentralEstimates(unittest.TestCase):
    def test_columns_come_from_the_year(self):
        builder = script("central-funds/build_transfers.py")
        cfg = budgetyears.load("2027-28", "central-estimates")
        headers = [c["header"] for c in cfg["columns"]]
        values = lambda v: dict(zip(headers, v))
        row = lambda code, level, name, parent: {"code": code, "level": level, "name": name, "parentCode": parent,
                                                 "values": values([10, 20, 30, 40]), "pdfPage": 1}
        extract = {
            "source": {"title": "t", "url": "u", "publicationNumber": 60, "edition": "e", "publicationsIndex": "i"},
            "unit": "Rupees in Thousands", "columns": headers, "caveats": [],
            "totals": {"taxShare": {"values": values([1, 2, 3, 4]), "pdfPage": 1},
                       "grants": {"values": values([10, 20, 30, 40])}},
            "taxShare": [{"code": "0005", "name": "tax", "values": values([1, 2, 3, 4]), "pdfPage": 1}],
            "grants": [row("1601", "major_head", "Grants", None),
                       row("1601.06.101.AA", "sub_head", "A scheme [04201]", "1601")],
        }
        with tempfile.TemporaryDirectory() as d:
            src, over = os.path.join(d, "extract.json"), os.path.join(d, "overrides.json")
            for path, obj in ((src, extract), (over, {})):
                with open(path, "w", encoding="utf-8") as f:
                    json.dump(obj, f)
            out, mapped, unmapped = builder.build_estimates(src, over, {42: ["rural"]}, {"rural"}, cfg)
        self.assertEqual((mapped, unmapped), (1, 0))
        self.assertEqual(out["years"], {"accounts": "2025-26", "revised": "2026-27", "budget": "2027-28"})
        self.assertEqual([c["key"] for c in out["columns"]], KEYS)
        self.assertEqual(out["mapping"]["byMethod"], {"demandNumber": {"rows": 1, "budgetThousand": 40}})


if __name__ == "__main__":
    unittest.main()
