"""Extract the line items of the Finance Department works books.

Publication 58 (Public Works — Buildings), 59 (Highways) and 67 (Water
Resources) list every capital work in the budget: estimate, spending to the
last audited year and the year's budget columns, in ₹ thousand. The columns,
their printed headings and the publication URLs for each fiscal year come from
../budget-rollover/years.json. This reads each PDF's word positions
(`pdftotext -tsv`, poppler) and assigns every amount to its column by where it
sits under the page's own column headings, so blank cells stay blank.

Every work is checked against the book: the works under each account head
must add up to the head's printed TOTAL row. The result records, per head,
whether it reconciles and by how much it differs when it does not.

Usage: python3 -I parse_works.py --year 2026-27 <pdf-dir> [<out.json or dir>]
  <pdf-dir> holds p58.pdf, p59.pdf and p67.pdf (see README.md).
  Writes works_books_<yyyy>_<yy>.json, by default into backend/internal/budgetdata.
"""
import argparse
import csv
import io
import json
import os
import re
import subprocess
import sys
from collections import defaultdict

sys.path.append(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "budget-rollover"))
import budgetyears

# The year's money columns and publications, set by configure().
COLUMNS = []  # [{key, fiscalYear, stage, header, legacyField?}] in print order
KEYS = []     # their keys
BOOKS = {}    # publication number -> {department, title, url}

AMT = re.compile(r"^,{0,2}\d+(,\d{2,3})*(\.\.\.)?$")
BLANKS = {"...", "…", ",,", "-", "..", "....", ",,,"}
HEAD = r"(\d{4})\s*(\d\d)\s*(\d{3})\s*([A-Z]{2})"
TOTAL = re.compile(r"^(?:(?:TOTAL|Total)\s*-?\s*" + HEAD + r"|" + HEAD + r"(?:\s+\d{5})?\s+(?:TOTAL|Total))\s*$")
HEAD_RE = re.compile(r"^" + HEAD + r"$")
SUBTOTAL = re.compile(r"\bTotal\b")
SANCTION = re.compile(r"^\(?\s*(G\.?\s?O|GO\s*\(|AS awaited|RAS\s+G\.?O)", re.I)
AS_LINE = re.compile(r"^AS\s*/\s*TS\s*/\s*RAS\s*:?\s*(\d+)?\s*(.*)$")
DPC = re.compile(r"\(\s*DPC\s+([\dA-Z ]+?)\s*\)")
DIVISION59 = re.compile(r"\b(Division|Divison)\s*(-?\s*[IVX]+)?\s*(\([^)]*\))?\.?\s*$")
DEMAND = re.compile(r"DEMAND\s+NO\.?\s*(\d+)", re.I)

# Expenditure to date is the rounded audited figure; a printed head total can
# differ from its lines by a few thousand rupees of rounding.
ROUNDING = 5
# Share of table pages whose heading may misprint a year before the book is refused.
ODD_PAGES = 0.25


def configure(cfg):
    """Take the columns and publications of one year from years.json."""
    stages = [c["stage"] for c in cfg["columns"]]
    if stages[:2] != ["estimate", "spentToDate"] or len(stages) < 3:
        raise budgetyears.YearError("works books: the columns must start with estimate, spentToDate")
    COLUMNS[:] = cfg["columns"]
    KEYS[:] = [c["key"] for c in cfg["columns"]]
    BOOKS.clear()
    for p in cfg["publications"]:
        BOOKS[p["publication"]] = {"department": p["department"], "title": p["title"], "url": p.get("url", "")}


def words_by_page(pdf):
    out = subprocess.run(["pdftotext", "-tsv", pdf, "-"], check=True, capture_output=True).stdout.decode("utf-8")
    pages = defaultdict(list)
    r = csv.reader(io.StringIO(out), delimiter="\t", quoting=csv.QUOTE_NONE)
    next(r)
    for row in r:
        if row[0] != "5":
            continue
        x, y, w, h = map(float, row[6:10])
        pages[int(row[1])].append((x, y, x + w, y + h, row[11]))
    return pages


def lines_of(words, tol=3.5):
    out = []
    for wd in sorted(words, key=lambda t: (t[1], t[0])):
        if out and abs(wd[1] - out[-1]["y"]) <= tol:
            out[-1]["w"].append(wd)
        else:
            out.append({"y": wd[1], "w": [wd]})
    for ln in out:
        ln["w"].sort(key=lambda t: t[0])
    return out


def header(words, page=0):
    """Column centres from the page's own header words, the header's bottom edge,
    and whether the heading's years are the ones in years.json (a list of what
    differs; empty when they match).

    A page is a table page when it prints the first heading word of every column
    after the estimate ("Expenditure", "Revised", "Interim", …); those columns
    must stand in the left-to-right order years.json lists. The years are left
    to the caller to judge over the whole book: books misprint them on some pages.
    """
    top = [w for w in words if w[1] < 215 and w[0] > 230]

    def c(w):
        return (w[0] + w[2]) / 2
    anchors = [col["header"].split()[0] for col in COLUMNS[1:]]
    found = {}
    for word in set(anchors):
        hits = [w for w in top if w[4] == word]
        n = anchors.count(word)
        if len(hits) < n:
            return None
        if n > 1:  # one heading word starts several columns: left to right, the last one rightmost
            hits = sorted(hits, key=lambda w: w[0])
            hits = hits[:n - 1] + [hits[-1]]
        found[word] = hits
    first = {word: iter(hits) for word, hits in found.items()}
    marks = [next(first[word]) for word in anchors]
    centres = [c(w) for w in marks]
    spent = marks[0]
    amount = [w for w in top if w[4] in ("Amount", "Estimat", "AS") and w[2] < spent[0] + 2]
    est = c(amount[-1]) if amount else centres[0] - (centres[1] - centres[0])
    cols = [est] + centres

    years = [w for w in top if re.match(r"^20\d\d-(20)?\d\d$", w[4])]
    printed = {w[4][:5] + w[4][-2:] for w in years}  # "2026-2027" -> "2026-27"
    ends = {m.group(1) for w in top for m in [re.match(r"^31[-./]0?3[-./](\d{4})$", w[4])] if m}
    if cols != sorted(cols):
        raise SystemExit(f"page {page}: the columns are not in the order years.json lists: "
                         f"positions {[round(x) for x in cols]}")
    odd = []
    want = {col["fiscalYear"] for col in COLUMNS[2:]}
    if not want <= printed:
        odd.append("years " + ", ".join(sorted(printed)))
    end = str(int(COLUMNS[1]["fiscalYear"][:4]) + 1)  # spent up to 31 March of this year
    if end not in ends:
        odd.append("spent up to 31 March " + (", ".join(sorted(ends)) or "?"))
    bottom = max([w[3] for w in years] + [spent[3]])
    return cols, bottom, "; ".join(odd)


def classify(line, cols):
    left = cols[0] - 45
    cells, text = {}, []
    for w in line["w"]:
        t = w[4]
        cx = (w[0] + w[2]) / 2
        if w[0] >= left and (AMT.match(t) or t in BLANKS):
            i = min(range(len(cols)), key=lambda k: abs(cols[k] - cx))
            if w[2] >= cols[i] - 2:  # amounts are right-aligned past the column centre
                cells[KEYS[i]] = None if t in BLANKS else int(t.replace(",", "").rstrip("."))
                continue
        text.append(t)
    return " ".join(text).strip(), cells


def page_rows(pages, report=None):
    """Yield (page, kind, text, cells) for every body line, in reading order.

    report collects the pages skipped for want of column headings, and what
    each table page's heading years differ by.
    """
    for p in sorted(pages):
        hc = header(pages[p], p)
        if not hc:
            if report is not None:
                report["skipped"].append(p)
            continue
        cols, bottom, odd = hc
        if report is not None:
            report["pages"][p] = odd
        lns = lines_of(pages[p])
        maxy = max(l["y"] for l in lns)
        top_text = " ".join(w[4] for l in lns if l["y"] <= bottom + 1 for w in l["w"])
        dm = DEMAND.search(top_text)
        hm = re.search(HEAD, top_text)
        yield p, "page", {"demand": int(dm.group(1)) if dm else 0,
                          "head": " ".join(hm.groups()) if hm else ""}, {}
        for ln in lns:
            if ln["y"] <= bottom + 1:
                continue
            txt, cells = classify(ln, cols)
            if ln["y"] == maxy and ((not txt and len(cells) == 1) or (re.fullmatch(r"\d+", txt) and not cells)):
                continue  # page number
            nums = [v for v in cells.values() if v is not None]
            if cells and not nums and len(cells) < 2:
                cells = {}  # a lone dash in running text, not an empty row
            yield p, "line", txt, cells


def amounts(cells):
    return [cells.get(c) for c in KEYS]


def addv(a, b):
    return [None if (x is None and y is None) else (x or 0) + (y or 0) for x, y in zip(a, b)]


def vec(cells):
    return [cells.get(c) or 0 for c in KEYS]


def clean(s):
    s = re.sub(r"\s+", " ", s).strip()
    return s.replace("!", "l") if re.search(r"[a-z]![a-z]", s) else s


class Book:
    def __init__(self, pub):
        self.pub = pub
        self.works = []
        self.heads = []
        self.open_rows = []   # amount rows of the current head (for reconciliation)
        self.head_works = []  # works of the current head
        self.item = None
        self.division = ""
        self.subhead = ""
        self.group = []
        self.page_head = ""
        self.head_titles = {}
        self.in_block = True
        self.demand = 0
        self.div_open = False

    # -- works ----------------------------------------------------------
    def new_item(self, page, **kw):
        self.close_item()
        self.item = {"page": page, "lines": [], "sanction": [], "amounts": [None] * len(KEYS), "rows": 0,
                     "division": self.division, "subHead": self.subhead, "demand": self.demand,
                     "group": " ".join(self.group).strip(), **kw}
        self.group = []
        self.div_open = False

    def close_item(self):
        it = self.item
        if it is None:
            return
        self.item = None
        self.head_works.append(it)

    def add_amounts(self, cells, electrical=False):
        it = self.item
        v = amounts(cells)
        if electrical:
            it["electrical"] = v
        else:
            it["rows"] += 1
        it["amounts"] = addv(it["amounts"], v)
        self.open_rows.append((v, False))

    # -- heads ----------------------------------------------------------
    def close_head(self, code, cells, page):
        self.close_item()
        got = [sum((r[0][i] or 0) for r in self.open_rows) for i in range(len(KEYS))]
        want = vec(cells)
        diff = [g - w for g, w in zip(got, want)]
        tol = [ROUNDING if c["stage"] == "spentToDate" else 0 for c in COLUMNS]
        ok = all(abs(d) <= t for d, t in zip(diff, tol))
        key = f"P{self.pub}-H{len(self.heads) + 1:03d}"
        head = {"key": key, "head": code, "title": self.head_titles.get(code, ""), "lastPage": page,
                "printedTotal": want, "linesTotal": got, "reconciles": ok,
                "difference": {field_name(i): diff[i] for i in range(len(KEYS)) if diff[i]}}
        if not ok and want[0] == 0 and got[0] and all(d == 0 for d in diff[1:]):
            head["note"] = "The printed total leaves the estimate column blank."
            head["reconciles"] = True
        for w in self.head_works:
            w["head"], w["headKey"] = code, key
        self.works.extend(self.head_works)
        self.heads.append(head)
        self.head_works, self.open_rows = [], []
        self.division, self.subhead, self.group = "", "", []
        self.in_block = True

    def subtotal_of_previous(self, cells, has_text):
        """WRD prints unlabelled group subtotals: a row equal to the rows just above it."""
        v = vec(cells)
        if sum(1 for x in v if x) < 2:
            return False
        rows = self.open_rows
        for k in range(1 if not has_text else 2, len(rows) + 1):
            tail = rows[-k:]
            if any(r[1] for r in tail):
                return False
            if [sum((r[0][i] or 0) for r in tail) for i in range(len(KEYS))] == v:
                for i in range(len(rows) - k, len(rows)):
                    rows[i] = (rows[i][0], True)
                return True
        return False

    # -- driver ---------------------------------------------------------
    def feed(self, page, kind, txt, cells):
        if kind == "page":
            self.demand = txt["demand"] or self.demand
            self.page_head = txt["head"]
            self.in_block = True
            return
        t = TOTAL.match(txt)
        if t:
            code = " ".join(g for g in t.groups() if g)
            self.close_head(code, cells, page)
            return
        if self.in_block:
            hm = HEAD_RE.match(txt)
            if hm:
                return
            suffix = self.page_head[-2:] if self.page_head else ""
            if suffix and txt.startswith(suffix + " ") and self.page_head not in self.head_titles:
                self.head_titles[self.page_head] = txt[3:].strip()
        d = DPC.search(txt)
        if d:
            self.in_block = False
            self.subhead = clean(DPC.sub("", txt))
            return
        getattr(self, "feed" + self.pub)(page, txt, cells)

    def feed58(self, page, txt, cells):
        m = re.match(r"^(\d+)\s*\.\s*(C\d*)\s*:\s*(.*)$", txt)
        if m:
            self.in_block = False
            self.new_item(page, serial=int(m.group(1)), code=m.group(2))
            self.item["lines"].append(m.group(3))
            if cells:
                self.add_amounts(cells)
            return
        it = self.item
        a = AS_LINE.match(txt)
        if a and it is not None:
            if a.group(1):
                it["asAmount"] = int(a.group(1))
            it["electricalDivision"] = clean(a.group(2))
            if cells:
                self.add_amounts(cells, electrical=True)
            it["closed"] = True
            return
        if self.in_block and not cells and not re.search(r"\bDivision\b", txt):
            return
        if it is not None and not it.get("closed"):
            if cells:
                self.add_amounts(cells)
            if SANCTION.match(txt) or it["sanction"]:
                it["sanction"].append(txt)
            elif txt:
                it["lines"].append(txt)
            return
        if cells:
            # amounts outside a work (e.g. a lump sum line): its own work
            self.new_item(page, serial=0, code="")
            self.item["lines"].append(txt)
            self.add_amounts(cells)
            self.item["closed"] = True
            return
        if txt:
            # executing division, printed on one or two lines between works
            self.in_block = False
            self.close_item()
            self.division = clean(self.division + " " + txt) if self.div_open else txt
            self.div_open = True

    def feed59(self, page, txt, cells):
        m = re.match(r"^(\d+)\s*\.\s*AS\s*/\s*TS\s*/\s*RAS\s*:?\s*(\d+)?\s*(.*)$", txt)
        if m:
            self.in_block = False
            self.new_item(page, serial=int(m.group(1)), code="")
            if m.group(2):
                self.item["asAmount"] = int(m.group(2))
            if m.group(3):
                self.item["lines"].append(m.group(3))
            if cells:
                self.add_amounts(cells)
            return
        if not cells and DIVISION59.search(txt) and txt[:1].isupper() and len(txt) < 48 and \
                not re.search(r"\b(in|of|at|for|to|on)\b", txt):
            self.in_block = False
            self.close_item()
            self.division = clean(txt)
            return
        if self.in_block and not cells:
            return
        it = self.item
        if it is None:
            if cells:
                self.new_item(page, serial=0, code="")
                self.item["lines"].append(txt)
                self.add_amounts(cells)
            return
        if cells:
            self.add_amounts(cells)
        if re.match(r"^New Work\s+\d{4}", txt):
            it["kind"] = clean(txt)
        elif SANCTION.match(txt) or it["sanction"]:
            it["sanction"].append(txt)
        elif txt:
            it["lines"].append(txt)

    def feed67(self, page, txt, cells):
        if SUBTOTAL.search(txt):
            return
        it = self.item
        if cells:
            self.in_block = False
            if self.subtotal_of_previous(cells, bool(txt)):
                if txt:
                    a = AS_LINE.match(txt)
                    if a and a.group(1) and self.head_works:
                        self.head_works[-1].setdefault("asAmount", int(a.group(1)))
                return
            self.new_item(page, serial=0, code="")
            if txt:
                a = AS_LINE.match(txt)
                if a:
                    self.item["asAmount"] = int(a.group(1) or 0) or None
                else:
                    self.item["lines"].append(txt)
            self.add_amounts(cells)
            return
        if self.in_block:
            return
        a = AS_LINE.match(txt)
        if a:
            if it is not None:
                if a.group(1):
                    it.setdefault("asAmount", int(a.group(1)))
                it["closed"] = True
            elif self.head_works and a.group(1):
                self.head_works[-1].setdefault("asAmount", int(a.group(1)))
            return
        if SANCTION.match(txt):
            if it is not None:
                it["sanction"].append(txt)
            elif self.head_works:
                self.head_works[-1]["sanction"].append(txt)
            return
        if it is not None and not it.get("closed") and not it["sanction"]:
            it["lines"].append(txt)
            return
        if it is not None and it["sanction"] and not it.get("closed") and re.match(r"^[\d.(/]|^dt|^Dated|^Date", txt):
            it["sanction"].append(txt)
            return
        # between works: an executing office or a group title
        self.close_item()
        if re.search(r"(Division|Region|Circle|Unit\b|Project Management|EIC|CE\s*/)", txt):
            self.division = clean(txt)
            self.group = []
        else:
            self.group.append(txt)


# District names and the division towns the books use, as printed (several
# spellings each), mapped to the app's district slugs.
DISTRICTS = {
    "ariyalur": ["Ariyalur", "Ariyallur"],
    "chengalpattu": ["Chengalpattu", "Chenglepet", "Chengalpet", "Chengelpet", "Tambaram"],
    "chennai": ["Chennai", "Madras"],
    "coimbatore": ["Coimbatore", "Pollachi", "Parambikulam", "Mettupalayam"],
    "cuddalore": ["Cuddalore", "Chidambaram", "Virudhachalam", "Vriddhachalam", "Kurinjipadi", "Kattumannarkoil", "Kattumannarkovil"],
    "dharmapuri": ["Dharmapuri"],
    "dindigul": ["Dindigul", "Dindigual", "Palani", "Kodaikanal"],
    "erode": ["Erode", "Gobichettipalayam", "Bhavani"],
    "kallakurichi": ["Kallakurichi", "Kallakkurichi"],
    "kanchipuram": ["Kancheepuram", "Kanchipuram", "Kanchepuram", "Sriperumbudur", "Sriperumbuthur"],
    "kanniyakumari": ["Kanniyakumari", "Kanyakumari", "Nagercoil", "Nagarcoil"],
    "karur": ["Karur"],
    "krishnagiri": ["Krishnagiri", "Hosur"],
    "madurai": ["Madurai"],
    "mayiladuthurai": ["Mayiladuthurai"],
    "nagapattinam": ["Nagapattinam", "Vedaranyam"],
    "namakkal": ["Namakkal"],
    "perambalur": ["Perambalur"],
    "pudukkottai": ["Pudukkottai", "Pudukottai", "Pudukkotai"],
    "ramanathapuram": ["Ramanathapuram", "Ramnad", "Paramakudi"],
    "ranipet": ["Ranipet", "Arcot", "Walajah"],
    "salem": ["Salem", "Mettur", "Mattur", "Omalur", "Attur"],
    "sivaganga": ["Sivaganga", "Sivagangai", "Karaikudi"],
    "tenkasi": ["Tenkasi", "Sankarankovil", "Kadayanallur"],
    "thanjavur": ["Thanjavur", "Kumbakonam", "Pattukottai"],
    "theni": ["Theni", "Periyakulam", "Cumbum", "Cumbam"],
    "the-nilgiris": ["Nilgiris", "Ooty", "Udhagamandalam", "Gudalur", "Coonoor"],
    "thiruvallur": ["Thiruvallur", "Tiruvallur", "Thiuvallur", "Ponneri"],
    "thiruvarur": ["Thiruvarur", "Tiruvarur", "Mannargudi"],
    "tiruchirappalli": ["Tiruchirappalli", "Tiruchirapalli", "Tiruchi", "Trichy", "Srirangam"],
    "tirunelveli": ["Tirunelveli", "Thirunelveli", "Nanguneri", "Palayamkottai"],
    "tirupathur": ["Tirupathur", "Tiruppattur", "Tirupattur", "Thirupathur", "Vaniyambadi"],
    "tiruppur": ["Tiruppur", "Tirupur", "Dharapuram", "Udumalpet", "Udumalaipettai"],
    "tiruvannamalai": ["Tiruvannamalai", "Thiruvannamalai", "TV Malai", "Cheyyar", "Vandavasi", "Chengam"],
    "tuticorin": ["Thoothukudi", "Tuticorin", "Vilathikulam", "Tiruchendur"],
    "vellore": ["Vellore", "Katpadi", "Gudiyatham", "Gudiyattam"],
    "villupuram": ["Villupuram", "Viluppuram", "Tindivanam"],
    "virudhunagar": ["Virudhunagar", "Rajapalayam", "Sivakasi", "Aruppukottai"],
}
_ALIASES = sorted(((a, slug) for slug, names in DISTRICTS.items() for a in names), key=lambda t: -len(t[0]))
_NAMED = [(re.compile(r"\b" + re.escape(a) + r"\s*(District|Dist\.?|Dt\.?|Districts)\b", re.I), slug) for a, slug in _ALIASES]
_TOWN = [(re.compile(r"\b" + re.escape(a) + r"\b", re.I), slug) for a, slug in _ALIASES]


def named_districts(text):
    """Districts the work's own text names as districts ("… in Vellore District")."""
    found = []
    for rx, slug in _NAMED:
        if rx.search(text) and slug not in found:
            found.append(slug)
    return found


def division_district(division):
    """The district of the executing division's headquarters town, when it names one."""
    found = {slug for rx, slug in _TOWN if rx.search(division)}
    return found.pop() if len(found) == 1 else ""


def field_name(i):
    """How the output names column i: the 2026-27 files use their own field names, later years the key."""
    return COLUMNS[i].get("legacyField") or KEYS[i]


def figures(values, legacy):
    if legacy:
        return {field_name(i): v for i, v in enumerate(values)}
    return {"values": dict(zip(KEYS, values))}


def finish(book, legacy):
    meta = BOOKS[book.pub]
    out = []
    for i, w in enumerate(book.works, 1):
        title = clean(" ".join(w["lines"]))
        division = clean(re.sub(r"^.*\b\d{2}\s+(Lands|Major Works|Minor Works)\s+", "", w["division"]))
        a = w["amounts"]
        named = named_districts(" ".join([title, w.get("group", "")]))
        if named:
            districts, basis = named, "named"
        else:
            d = division_district(division)
            districts, basis = ([d], "division") if d else ([], "")
        rec = {
            "id": f"P{book.pub}-{i:05d}",
            "publication": book.pub,
            "departmentSlug": meta["department"],
            "demand": w["demand"],
            "head": w.get("head", ""),
            "headKey": w.get("headKey", ""),
            "subHead": w["subHead"],
            "serial": w.get("serial") or 0,
            "code": w.get("code", ""),
            "title": title or book.head_titles.get(w.get("head", ""), "") or w["subHead"],
            "titleFromHead": not title,
            "group": clean(w.get("group", "")),
            "division": division,
            "districts": districts,
            "districtBasis": basis,
            "sanction": clean(" ".join(w["sanction"])),
            "asAmount": w.get("asAmount"),
            "kind": w.get("kind", ""),
            "page": w["page"],
            **figures(a, legacy),
        }
        if "electrical" in w:
            rec["electrical"] = figures(w["electrical"], legacy)
            rec["electricalDivision"] = w.get("electricalDivision", "")
        out.append(rec)
    return out


def check_headings(pub, report):
    """Stop when the book's headings are not this year's; list the odd pages otherwise.

    A few pages with a misprinted year are normal (2026-27, Publication 67:
    "2026-26", "31.03.2024"). A book of another year differs on every page.
    """
    odd = defaultdict(list)
    for p, what in report["pages"].items():
        if what:
            odd[what].append(p)
    n = sum(len(v) for v in odd.values())
    if n > len(report["pages"]) * ODD_PAGES:
        raise SystemExit(f"pub {pub}: {n} of {len(report['pages'])} table pages do not print the years in "
                         f"years.json ({'; '.join(sorted(odd)[:3])}): wrong book, or years.json is wrong")
    for what, pages in odd.items():
        print(f"Publication {pub}: heading prints {what} on pages {pages}; check them", file=sys.stderr)
    skipped = report["skipped"]
    if skipped:
        print(f"Publication {pub}: {len(skipped)} pages without the column headings skipped: "
              f"{skipped[:20]}{' …' if len(skipped) > 20 else ''}", file=sys.stderr)


def parse(pub, pdf, legacy):
    book = Book(pub)
    report = {"skipped": [], "pages": {}}
    for page, kind, txt, cells in page_rows(words_by_page(pdf), report):
        book.feed(page, kind, txt, cells)
    book.close_item()
    if book.head_works:
        raise SystemExit(f"pub {pub}: {len(book.head_works)} works after the last TOTAL")
    if not book.heads:
        raise SystemExit(f"pub {pub}: no account heads found; check the column headings in years.json")
    check_headings(pub, report)
    return book, finish(book, legacy)


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--year", required=True)
    ap.add_argument("pdf_dir")
    ap.add_argument("out", nargs="?")
    args = ap.parse_args()
    try:
        cfg = budgetyears.load(args.year, "works-books")
        configure(cfg)
    except budgetyears.YearError as e:
        sys.exit(str(e))
    legacy = budgetyears.is_legacy(cfg)
    result = {"fiscalYear": args.year, "unit": "thousand",
              **({} if legacy else {"columns": budgetyears.output_columns(cfg)}),
              "publications": [], "heads": [], "works": []}
    for pub in BOOKS:
        if not hasattr(Book, "feed" + pub):
            sys.exit(f"no reader for publication {pub}")
        book, works = parse(pub, f"{args.pdf_dir}/p{pub}.pdf", legacy)
        ok = sum(1 for h in book.heads if h["reconciles"])
        print(f"Publication {pub}: {len(works)} works, {len(book.heads)} heads, {ok} reconcile", file=sys.stderr)
        for h in book.heads:
            h["publication"] = pub
            if not h["reconciles"]:
                print(f"  {h['head']} p{h['lastPage']} differs {h['difference']}", file=sys.stderr)
        result["publications"].append({"publication": pub, **BOOKS[pub]})
        result["heads"].extend(book.heads)
        result["works"].extend(works)
    with open(budgetyears.output_path("works-books", args.year, args.out), "w") as f:
        json.dump(result, f, ensure_ascii=False, separators=(",", ":"))
        f.write("\n")


if __name__ == "__main__":
    main()
