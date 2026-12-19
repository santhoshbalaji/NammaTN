#!/usr/bin/env python3
"""Build backend/internal/budgetdata/rbi_state_finances.json from the RBI study
"State Finances: A Study of Budgets of <edition>" (Reserve Bank of India).

Every Statement of the Study is also a plain HTML page on www.rbi.org.in
(PublicationsView.aspx?id=...). The XLSX/PDF copies sit behind a bot challenge
and are not used. Statements are found by title on the publication index page,
because the ids change with every edition.

  # fetch from RBI (and keep the pages for a later offline rebuild)
  python3 -I build_snapshot.py --edition 2025-26 --save-html /tmp/rbi-2025-26 \
      --out ../../backend/internal/budgetdata/rbi_state_finances.json
  # rebuild offline from saved pages (index.html + <id>.html)
  python3 -I build_snapshot.py --edition 2025-26 --from-dir /tmp/rbi-2025-26 --out ...

Next edition: run the same command with the new --edition; the index page lists
the latest edition. The script exits non-zero, and writes nothing, unless every
reconciliation holds (see README.md).

Indicators (28 states, 3 UTs with a legislature, and the All-States total):
  gfdGsdp       Statement 3 / implied GSDP                  (computed)
  rdGsdp        Statement 2 / implied GSDP                  (computed)
  liabGsdp      Statement 20                                (as printed)
  interestRr    Statement 1, Interest / Revenue Receipts    (as printed)
  committedRe   Statement 1, Committed / Revenue Expenditure (as printed)
Implied GSDP = Statement 19 (liabilities, Rs crore) / Statement 20 (per cent),
cross-checked against Statement 2 revenue receipts / Statement 33 RR/GSDP.
"""
import argparse
import datetime
import hashlib
import html
import json
import re
import sys
import urllib.request
from html.parser import HTMLParser
from pathlib import Path

BASE = "https://www.rbi.org.in/Scripts/"
INDEX_URL = BASE + "AnnualPublications.aspx?head=State+Finances+%3a+A+Study+of+Budgets"
UA = "NammaTN-budget-build/1.0 (+https://nammatn.in)"

# Statement number -> its title on the index page.
WANT = {
    "1": "Major Fiscal Indicators",
    "2": "Revenue Deficit/Surplus",
    "3": "Gross Fiscal Deficit/Surplus",
    "13": "Interest Payments",
    "19": "Total Outstanding Liabilities of State Governments",
    "20": "Total Outstanding Liabilities - As per cent of GSDP",
    "33": "Revenue Receipts of State Governments and Uts",
}
APPENDIX_1 = "Appendix Table 1: Major Deficit Indicators of State Governments"

STATES = [
    ("AP", "Andhra Pradesh"), ("AR", "Arunachal Pradesh"), ("AS", "Assam"), ("BR", "Bihar"),
    ("CG", "Chhattisgarh"), ("GA", "Goa"), ("GJ", "Gujarat"), ("HR", "Haryana"),
    ("HP", "Himachal Pradesh"), ("JH", "Jharkhand"), ("KA", "Karnataka"), ("KL", "Kerala"),
    ("MP", "Madhya Pradesh"), ("MH", "Maharashtra"), ("MN", "Manipur"), ("ML", "Meghalaya"),
    ("MZ", "Mizoram"), ("NL", "Nagaland"), ("OD", "Odisha"), ("PB", "Punjab"),
    ("RJ", "Rajasthan"), ("SK", "Sikkim"), ("TN", "Tamil Nadu"), ("TG", "Telangana"),
    ("TR", "Tripura"), ("UP", "Uttar Pradesh"), ("UK", "Uttarakhand"), ("WB", "West Bengal"),
]
UTS = [("JK", "Jammu and Kashmir"), ("DL", "NCT Delhi"), ("PY", "Puducherry")]
ALL = "All States and UTs"

# What the repo already shows for Tamil Nadu (Rs crore, as the panels print
# them): backend/internal/store/budget_trend.go for the audited years, and the
# 2025-26 budget (budget_state: revenue receipts 3,31,570 against revenue
# expenditure 3,73,205). Matched on (fiscal year, stage); a pin whose year is
# not in the edition is skipped.
TN_REPO = [
    ("2023-24", "accounts", {"gfd": 90430, "rd": 45121}),
    ("2024-25", "accounts", {"gfd": 101344, "rd": 45840}),
    ("2025-26", "budget", {"rd": 41635}),
]

errors = []


def check(ok, msg):
    if not ok:
        errors.append(msg)
        print("FAIL:", msg, file=sys.stderr)


class Rows(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.rows, self._row, self._cell = [], None, None

    def handle_starttag(self, tag, attrs):
        if tag == "tr":
            self._row = []
        elif tag in ("td", "th") and self._row is not None:
            self._cell = []

    def handle_data(self, data):
        if self._cell is not None:
            self._cell.append(data)

    def handle_endtag(self, tag):
        if tag in ("td", "th") and self._cell is not None and self._row is not None:
            self._row.append(re.sub(r"\s+", " ", "".join(self._cell)).strip())
            self._cell = None
        elif tag == "tr" and self._row is not None:
            if any(self._row):
                self.rows.append(self._row)
            self._row = None


def rows_of(text):
    p = Rows()
    p.feed(text)
    return p.rows


def num(s):
    s = s.replace(",", "").replace("−", "-").replace("–", "-").strip()
    if s in ("", "-", "--"):
        return None
    try:
        return float(s)
    except ValueError:
        return None


def tables(rows):
    """Split a statement at each 'State/UT' header row into
    {header: [rows], states: {name: [values]}, total: [values]}."""
    out = []
    for r in rows:
        if r[0] == "State/UT":
            out.append({"header": [r], "states": {}, "total": None})
        elif not out:
            continue
        elif re.match(r"^\d+\.\s+\S", r[0]) and len(r) > 3:
            name = re.sub(r"^\d+\.\s+", "", r[0]).strip()
            if name not in out[-1]["states"]:
                out[-1]["states"][name] = [num(x) for x in r[1:]]
        elif r[0].startswith(ALL) and out[-1]["total"] is None:
            out[-1]["total"] = [num(x) for x in r[1:]]
        elif not out[-1]["states"] and not r[0].isdigit():
            out[-1]["header"].append(r)
    return out


def stage_of(label):
    l = label.lower()
    if "account" in l:
        return "accounts"
    if "revised" in l or "(re)" in l:
        return "revised"
    if "budget" in l or "(be)" in l:
        return "budget"
    return None


def fy_of(label):
    m = re.match(r"(\d{4}-\d{2})", label.strip())
    return m.group(1) if m else None


def fetch(url):
    req = urllib.request.Request(url, headers={"User-Agent": UA, "Accept": "text/html"})
    last = None
    for _ in range(3):
        try:
            with urllib.request.urlopen(req, timeout=60) as r:
                return r.read()
        except Exception as e:  # noqa: BLE001 - retry any transient failure
            last = e
    raise SystemExit(f"fetch failed: {url}: {last}")


def discover(index_html, edition):
    """Statement number -> (id, title), from the publication index page."""
    check(f"A Study of Budgets of {edition}" in index_html,
          f"the index page does not list the {edition} edition")
    found = {}
    for pid, title in re.findall(r"PublicationsView\.aspx\?id=(\d+)[^>]*>([^<]+)<", index_html):
        title = html.unescape(title).strip()
        m = re.match(r"Statement (\d+):\s*(.*)$", title)
        if m and m.group(1) in WANT:
            check(m.group(2) == WANT[m.group(1)], f"Statement {m.group(1)} is titled {m.group(2)!r}")
            found[m.group(1)] = (pid, title)
        elif title == APPENDIX_1:
            found["A1"] = (pid, title)
    for k in list(WANT) + ["A1"]:
        check(k in found, f"statement {k} not found on the index page")
    return found


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--edition", required=True, help='edition as RBI prints it, e.g. "2025-26"')
    ap.add_argument("--index-url", default=INDEX_URL)
    ap.add_argument("--from-dir", help="read index.html and <id>.html from here instead of fetching")
    ap.add_argument("--save-html", help="write the fetched pages here (index.html + <id>.html)")
    ap.add_argument("--out", required=True)
    a = ap.parse_args()

    def read(name, url):
        if a.from_dir:
            return (Path(a.from_dir) / name).read_bytes()
        b = fetch(url)
        if a.save_html:
            Path(a.save_html).mkdir(parents=True, exist_ok=True)
            (Path(a.save_html) / name).write_bytes(b)
        return b

    index_html = read("index.html", a.index_url).decode("utf-8", "replace")
    found = discover(index_html, a.edition)
    if errors:
        sys.exit(1)

    docs, T = [], {}
    for key, (pid, title) in found.items():
        url = f"{BASE}PublicationsView.aspx?id={pid}"
        raw = read(f"{pid}.html", url)
        rows = rows_of(raw.decode("utf-8", "replace"))
        check(any(r[0].startswith(title.split(" - ")[0][:30]) for r in rows[:8]),
              f"page {pid} does not carry the title {title!r}")
        docs.append({"statement": key, "id": pid, "title": title, "url": url,
                     "sha256": hashlib.sha256(raw).hexdigest(), "bytes": len(raw)})
        T[key] = rows
    dm = re.search(r"Date\s*:\s*([A-Z][a-z]{2} \d{1,2}, \d{4})", " ".join(r[0] for r in T["2"][:4]))
    check(dm is not None, "release date not found")
    released = datetime.datetime.strptime(dm.group(1), "%b %d, %Y").date().isoformat() if dm else ""

    names = [n for _, n in STATES + UTS]
    state_names = [n for _, n in STATES]

    def named(tb, what):
        check(list(tb["states"]) == names, f"{what}: the rows are not the 28 states and 3 UTs in order: {list(tb['states'])[:3]}...")
        check(tb["total"] is not None, f"{what}: no '{ALL}' row")
        return tb

    def pick(tb, ix):
        return {n: [v[i] for i in ix] for n, v in tb["states"].items()}, [tb["total"][i] for i in ix]

    s2 = named(tables(T["2"])[0], "Statement 2")
    hdr = s2["header"][0][1:]
    years = [{"key": fy_of(h), "stage": stage_of(h), "label": h} for h in hdr]
    check([y["stage"] for y in years] == ["accounts", "revised", "budget"] and all(y["key"] for y in years),
          f"Statement 2 years are {hdr}")
    fys = [y["key"] for y in years]
    ends = [int(f[:4]) + 1 for f in fys]  # end-March year of each fiscal year

    s3 = named(tables(T["3"])[0], "Statement 3")
    rr, rr_t = pick(s2, [0, 3, 6])
    rx, rx_t = pick(s2, [1, 4, 7])
    rd, rd_t = pick(s2, [2, 5, 8])
    g_rc, g_rc_t = pick(s3, [0, 3, 6])
    g_ex, g_ex_t = pick(s3, [1, 4, 7])
    gfd, gfd_t = pick(s3, [2, 5, 8])

    s13 = named(tables(T["13"])[0], "Statement 13")  # gross and net per year
    ip, ip_t = pick(s13, [0, 2, 4])

    s19 = named(tables(T["19"])[0], "Statement 19")
    s20 = named(tables(T["20"])[0], "Statement 20")

    def end_cols(tb, what):
        h = [c[:4] for c in tb["header"][0][1:]]
        for e in ends:
            check(str(e) in h, f"{what} has no end-March {e} column")
        return [h.index(str(e)) if str(e) in h else 0 for e in ends]

    lb, lb_t = pick(s19, end_cols(s19, "Statement 19"))
    lp, lp_t = pick(s20, end_cols(s20, "Statement 20"))

    s33 = named(tables(T["33"])[0], "Statement 33")  # 4 columns per year group
    g33 = s33["header"][0][1:]
    at = []
    for y, fy in zip(years, fys):
        label = {"accounts": fy, "revised": f"{fy} (RE)", "budget": f"{fy} (BE)"}[y["stage"]]
        check(label in g33, f"Statement 33 has no group {label!r} (has {g33})")
        at.append(g33.index(label) * 4 if label in g33 else 0)
    rrp, rrp_t = pick(s33, at)

    t1 = tables(T["1"])
    check(len(t1) >= 2, "Statement 1 should hold two tables")
    s1b = named(t1[1], "Statement 1 (second table)")
    hb = s1b["header"][0][1:]
    check(hb[:2] == ["Interest Payment/ Revenue Receipts", "Committed Expenditure/ Revenue Expenditure"],
          f"Statement 1 second table headings are {hb}")
    ipr, ipr_t = pick(s1b, [0, 1, 2])
    cer, cer_t = pick(s1b, [3, 4, 5])

    def close(x, y, tol):
        return x is not None and y is not None and abs(x - y) <= tol

    recon = []

    def total_check(name, by_state, tot, tol=1.0):
        for j in range(3):
            s = sum(by_state[n][j] for n in names if by_state[n][j] is not None)
            check(close(s, tot[j], tol), f"{name} {fys[j]}: states sum to {s:.1f}, printed all-states {tot[j]}")
            recon.append({"name": f"{name}, {fys[j]}: states add up to the printed All States and UTs",
                          "printed": tot[j], "computed": round(s, 1), "tolerance": tol})

    total_check("Statement 2 revenue receipts", rr, rr_t)
    total_check("Statement 2 revenue expenditure", rx, rx_t)
    total_check("Statement 2 revenue deficit", rd, rd_t)
    total_check("Statement 3 gross fiscal deficit", gfd, gfd_t)
    total_check("Statement 13 gross interest payments", ip, ip_t)
    total_check("Statement 19 outstanding liabilities", lb, lb_t)
    for n in names:
        for j in range(3):
            check(close(rx[n][j] - rr[n][j], rd[n][j], 0.15), f"{n} {fys[j]}: RD {rd[n][j]} is not expenditure minus receipts")
            check(close(g_ex[n][j] - g_rc[n][j], gfd[n][j], 0.15), f"{n} {fys[j]}: GFD {gfd[n][j]} is not expenditure minus receipts")

    # Implied GSDP: two independent estimates, each as an interval from the
    # rounding of the printed per cent (+-0.05 percentage point).
    def interval(x, p):
        return x / (p + 0.05) * 100, x / (p - 0.05) * 100

    gsdp, band, gap = {}, {}, {}
    for n in names + [ALL]:
        A, P = (lb_t, lp_t) if n == ALL else (lb[n], lp[n])
        R, Q = (rr_t, rrp_t) if n == ALL else (rr[n], rrp[n])
        gsdp[n], band[n], gap[n] = [], [], []
        for j in range(3):
            lo1, hi1 = interval(A[j], P[j])
            lo2, hi2 = interval(R[j], Q[j])
            a_, b_ = A[j] / P[j] * 100, R[j] / Q[j] * 100
            pct = abs(a_ - b_) / b_ * 100
            meet = max(lo1, lo2) <= min(hi1, hi2)
            if n in state_names:
                check(pct <= 1.0 or meet, f"{n} {fys[j]}: GSDP {a_:.0f} (Statements 19/20) vs {b_:.0f} (2/33) differ {pct:.2f}% and the rounding bands do not meet")
            lo, hi = (max(lo1, lo2), min(hi1, hi2)) if meet else (lo1, hi1)
            gsdp[n].append((lo + hi) / 2)
            band[n].append((lo, hi))
            gap[n].append(pct)
    max_state = max(gap[n][j] for n in state_names for j in range(3))

    def ratio(x, n, j):
        """x / GSDP in per cent, and whether the rounding band straddles a 1-decimal boundary."""
        lo, hi = band[n][j]
        r = sorted([x / hi * 100, x / lo * 100])
        return x / gsdp[n][j] * 100, round(r[0], 1) != round(r[1], 1)

    def build(n, tot=False):
        g = (lambda m, t: t) if tot else (lambda m, t: m[n])
        gv, ga, rv, ra = [], [], [], []
        for j in range(3):
            v, f = ratio(g(gfd, gfd_t)[j], n, j)
            gv.append(round(v, 2))
            ga.append(f)
            v, f = ratio(g(rd, rd_t)[j], n, j)
            rv.append(round(v, 2))
            ra.append(f)
        return {
            "raw": {
                "revenueReceipts": g(rr, rr_t), "revenueExpenditure": g(rx, rx_t), "revenueDeficit": g(rd, rd_t),
                "grossFiscalDeficit": g(gfd, gfd_t), "interestPayments": g(ip, ip_t),
                "outstandingLiabilities": g(lb, lb_t), "impliedGsdp": [round(x) for x in gsdp[n]],
            },
            "values": {
                "gfdGsdp": gv, "rdGsdp": rv, "liabGsdp": list(g(lp, lp_t)),
                "interestRr": list(g(ipr, ipr_t)), "committedRe": list(g(cer, cer_t)),
            },
            "approx": {"gfdGsdp": ga, "rdGsdp": ra},
        }

    # Printed interest/revenue receipts must equal Statement 13 / Statement 2.
    for n in names + [ALL]:
        for j in range(3):
            P = ipr_t[j] if n == ALL else ipr[n][j]
            C = (ip_t[j] / rr_t[j] if n == ALL else ip[n][j] / rr[n][j]) * 100
            check(close(P, C, 0.11), f"{n} {fys[j]}: Statement 1 interest/revenue receipts {P} vs Statement 13 / Statement 2 {C:.2f}")
    recon.append({"name": "Statement 1 interest/revenue receipts equals Statement 13 / Statement 2 for every state, UT and year (within rounding)",
                  "printed": 0, "computed": 0, "tolerance": 0.11})

    # Appendix Table 1: all-states GFD and RD.
    a1 = {}
    for r in T["A1"]:
        if re.match(r"\d{4}-\d{2}", r[0]) and len(r) > 2:
            a1[(fy_of(r[0]), stage_of(r[0]) or "accounts")] = (num(r[1]), num(r[2]))
    for j, y in enumerate(years):
        key = (y["key"], y["stage"])
        check(key in a1, f"Appendix Table 1 has no row for {key}")
        if key in a1:
            for what, got, want in (("gross fiscal deficit", a1[key][0], gfd_t[j]), ("revenue deficit", a1[key][1], rd_t[j])):
                check(close(got, want, 0.05), f"Appendix Table 1 {what} {key}: {got} vs Statements 2/3 {want}")
                recon.append({"name": f"Appendix Table 1 {what}, {y['key']}: equals the All States and UTs total", "printed": got, "computed": want, "tolerance": 0.05})

    # Tamil Nadu against what the repo already shows.
    for fy, stage, pin in TN_REPO:
        for j, y in enumerate(years):
            if (y["key"], y["stage"]) == (fy, stage):
                for k, got in (("gfd", gfd["Tamil Nadu"][j]), ("rd", rd["Tamil Nadu"][j])):
                    if k in pin:
                        check(abs(got - pin[k]) <= 1.0, f"Tamil Nadu {fy} {k}: RBI {got} vs repo {pin[k]}")
                        recon.append({"name": f"Tamil Nadu {fy} {'gross fiscal deficit' if k == 'gfd' else 'revenue deficit'}: equals the figure already on the budget pages",
                                      "printed": pin[k], "computed": got, "tolerance": 1.0})

    for n in names + [ALL]:
        for k, vals in build(n, tot=(n == ALL))["values"].items():
            check(len(vals) == 3 and all(v is not None for v in vals), f"{n}: {k} is missing for a year")

    if errors:
        print(f"\n{len(errors)} check(s) failed; nothing written.", file=sys.stderr)
        sys.exit(1)

    def src(*ks):
        return [{"statement": k, "title": found[k][1], "url": f"{BASE}PublicationsView.aspx?id={found[k][0]}"} for k in ks]

    doc = {
        "edition": a.edition,
        "title": f"State Finances: A Study of Budgets of {a.edition}",
        "publisher": "Reserve Bank of India",
        "released": released,
        "indexUrl": a.index_url,
        "years": years,
        "indicators": [
            {"key": "gfdGsdp", "label": "Gross fiscal deficit, per cent of GSDP", "unit": "pct_gsdp", "derived": True, "sources": src("3", "19", "20", "2", "33")},
            {"key": "rdGsdp", "label": "Revenue deficit (+) or surplus (-), per cent of GSDP", "unit": "pct_gsdp", "derived": True, "sources": src("2", "19", "20", "33")},
            {"key": "liabGsdp", "label": "Outstanding liabilities, per cent of GSDP", "unit": "pct_gsdp", "derived": False, "sources": src("20")},
            {"key": "interestRr", "label": "Interest payments, per cent of revenue receipts", "unit": "pct_revenue_receipts", "derived": False, "sources": src("1")},
            {"key": "committedRe", "label": "Committed expenditure, per cent of revenue expenditure", "unit": "pct_revenue_expenditure", "derived": False, "sources": src("1")},
        ],
        "states": [{"code": c, "name": n, "kind": k, **build(n)} for k, lst in (("state", STATES), ("ut", UTS)) for c, n in lst],
        "allStates": {"name": ALL, "denominator": "GDP", **build(ALL, tot=True)},
        "documents": sorted(docs, key=lambda d: (len(d["statement"]), d["statement"])),
        "checks": recon,
        "gsdpMaxGapPercent": round(max_state, 2),
    }
    Path(a.out).write_text(json.dumps(doc, indent=1, ensure_ascii=False) + "\n", encoding="utf-8")
    print(f"wrote {a.out}: {len(doc['states'])} states and UTs, {len(recon)} reconciliations hold, largest GSDP gap {max_state:.2f}%")


if __name__ == "__main__":
    main()
