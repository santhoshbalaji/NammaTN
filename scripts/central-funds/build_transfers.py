#!/usr/bin/env python3
"""Build the embedded Union-transfer files from the two checked extracts.

    python3 -I scripts/central-funds/build_transfers.py --year 2026-27 <repo> [--out-dir DIR]

Reads the year's centralEstimates entry in scripts/budget-rollover/years.json,
which names the column headings and, under scripts/central-funds/:
  the Publication No. 60 extract       (2026-27: pub60/central_transfers.json)
  the hand-checked estimate overrides  (2026-27: estimate_overrides.json)
  optionally Appendix VI direct transfers and their map
                                       (2026-27: Finance Accounts 2024-25, direct_map.json)
plus backend/internal/budgetdata/department_sources.json (slug -> demand numbers),
and writes, into backend/internal/budgetdata or DIR,
  central_estimates_<yyyy>_<yy>.json
  central_direct_transfers_<accounts year>.json  (when the entry has directTransfers)

Exits non-zero unless every total reconciles again here:
  - the ten tax-share lines add up to the printed "Shares in Central Tax";
  - every grant parent equals the sum of its immediate children, and the
    three sub-major heads add up to the detailed 1601 total;
  - the detailed 1601 total differs from the printed abstract only by the gap
    years.json records (2026-27: the ₹3,000 Accounts gap both books print);
  - the Appendix VI rows add up to the printed section and grand totals for
    both years.
"""
import argparse
import json
import os
import re
import sys
from decimal import Decimal

sys.path.append(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "budget-rollover"))
import budgetyears

COLS = []  # the year's printed column headings, set from years.json


def fail(msg):
    print("build_transfers: " + msg, file=sys.stderr)
    sys.exit(1)


def load_registry(repo):
    """demand number -> department slugs, and the set of slugs, from the department registry.

    A department owns a demand if the registry lists it under demandNumbers or
    cagGrantNumbers2024_25 (the latter is how the renamed Adi Dravidar and Tribal
    Welfare department, which keeps Demand 4, is reached).
    """
    path = os.path.join(repo, "backend", "internal", "budgetdata", "department_sources.json")
    reg = json.load(open(path))["departments"]
    owners, slugs = {}, set()
    for d in reg:
        slugs.add(d["slug"])
        for n in set(d["demandNumbers"]) | set(d["cagGrantNumbers2024_25"]):
            owners.setdefault(n, []).append(d["slug"])
    return owners, slugs


# The book prints a five-digit code in square brackets after each grant
# sub-head: three digits of demand number and two of scheme, "[04202]" = Demand 42.
SCHEME_CODE = re.compile(r"\[(\d{4,5})\]\s*$")
M_DEMAND, M_SCHEME, M_AGENCY = "demandNumber", "schemeName", "agency"


def vals(row):
    return [row["values"].get(c) for c in COLS]


def zeros():
    return [0] * len(COLS)


def add(rows):
    out = zeros()
    for r in rows:
        for i, v in enumerate(vals(r)):
            out[i] += v or 0
    return out


def apply_overrides(placed, sub_heads, over_src, slugs):
    """Move the hand-checked sub-heads to the department that runs the scheme.

    The printed demand number is kept; every entry must match its sub-head's
    printed head and demand number, and change the department.
    """
    over = {k: v for k, v in json.load(open(over_src)).items() if not k.startswith("_")}
    names = {g["code"]: g["name"] for g in sub_heads}
    for code, (guard, demand, slug, basis) in over.items():
        p = placed.get(code)
        if not p:
            fail("estimate_overrides %s: no placed sub-head with that code" % code)
        if not names[code].startswith(guard) or p["demandNo"] != demand:
            fail("estimate_overrides %s: is %r (Demand %d), not %r" % (code, names[code], p["demandNo"], guard))
        if slug not in slugs or [slug] == p["departmentSlugs"]:
            fail("estimate_overrides %s: bad department %s" % (code, slug))
        p.update({"departmentSlugs": [slug], "mappedBy": M_SCHEME, "basis": basis})


def build_estimates(src, over_src, owners, slugs, cfg):
    COLS[:] = [c["header"] for c in cfg["columns"]]
    d = json.load(open(src))
    if d["unit"] != "Rupees in Thousands" or d["columns"] != COLS:
        fail("pub60: unexpected unit or columns: %r, years.json lists %r" % (d["columns"], COLS))
    if cfg.get("url") and d["source"]["url"] != cfg["url"]:
        fail("pub60: the extract cites %s, years.json lists %s" % (d["source"]["url"], cfg["url"]))
    tax_total = vals(d["totals"]["taxShare"])
    if add(d["taxShare"]) != tax_total:
        fail("pub60: tax-share lines do not add up to the printed total")

    grants = d["grants"]
    children = {}
    for g in grants:
        children.setdefault(g.get("parentCode"), []).append(g)
    for g in grants:
        kids = children.get(g["code"])
        if kids and add(kids) != [v or 0 for v in vals(g)]:
            fail("pub60: %s does not equal the sum of its children" % g["code"])
    major = [g for g in grants if g["level"] == "major_head"]
    if len(major) != 1:
        fail("pub60: expected one major head")
    detailed = vals(major[0])
    abstract = vals(d["totals"]["grants"])
    gap = [a - (b or 0) for a, b in zip(abstract, detailed)]
    if gap != cfg["abstractGapThousand"]:
        fail("pub60: abstract vs detailed grants gap changed: %r" % gap)

    # Place every sub-head (the scheme level) in the department(s) that own the
    # demand number printed in its bracketed code. Deeper rows inherit it.
    placed, unmapped, sub_heads = {}, [], [g for g in grants if g["level"] == "sub_head"]
    for g in sub_heads:
        m = SCHEME_CODE.search(g["name"])
        if not m:
            unmapped.append({"code": g["code"], "name": g["name"], "reason": "no bracketed code printed after the name"})
            continue
        demand = int(m.group(1)[:-2])
        if demand not in owners:
            unmapped.append({"code": g["code"], "name": g["name"],
                             "reason": "Demand %d is not in the department registry" % demand})
            continue
        placed[g["code"]] = {"demandNo": demand, "departmentSlugs": sorted(owners[demand]), "mappedBy": M_DEMAND,
                             "basis": "[%s] printed after the name: Demand %d" % (m.group(1), demand)}

    apply_overrides(placed, sub_heads, over_src, slugs)

    def place(g):
        for code, p in placed.items():
            if g["code"] == code or g["code"].startswith(code + "."):
                return p
        return None

    # mapped + unmapped must add up to the statewide figure, in every column.
    tot = zeros()
    mapped_tot = zeros()
    unmapped_codes = {u["code"] for u in unmapped}
    for g in sub_heads:
        for i, v in enumerate(vals(g)):
            tot[i] += v or 0
            if g["code"] not in unmapped_codes:
                mapped_tot[i] += v or 0
    unmapped_tot = zeros()
    for g in sub_heads:
        if g["code"] in unmapped_codes:
            for i, v in enumerate(vals(g)):
                unmapped_tot[i] += v or 0
    if tot != detailed:
        fail("pub60: sub-heads add up to %r, not the 1601 detailed total %r" % (tot, detailed))
    if [a + b for a, b in zip(mapped_tot, unmapped_tot)] != detailed:
        fail("pub60: mapped + unmapped do not reconcile to the statewide total")
    by_method = {}
    for g in sub_heads:
        if g["code"] in placed:
            m = by_method.setdefault(placed[g["code"]]["mappedBy"], {"rows": 0, "budgetThousand": 0})
            m["rows"] += 1
            m["budgetThousand"] += vals(g)[-1] or 0

    def grant_row(g):
        row = {"code": g["code"], "parent": g.get("parentCode") or "", "level": g["level"],
               "name": g["name"], "values": vals(g), "pdfPage": g["pdfPage"]}
        p = place(g)
        if p:
            row.update(p)
        return row

    supplemental = d["source"].get("supplementalSources", {})

    def tax_row(t):
        row = {"code": t["code"], "name": t["name"], "values": vals(t), "pdfPage": t["pdfPage"]}
        if t.get("source") and t["source"] != os.path.basename(d["source"]["localFile"]):
            s = supplemental.get(t["source"])
            if not s:
                fail("pub60: unknown supplemental source " + t["source"])
            row["sourceUrl"] = s["url"]
            row["sourceTitle"] = "Publication No. %d: %s" % (s["publicationNumber"], s["title"])
        return row

    out = {
        "title": d["source"]["title"],
        "publication": d["source"]["publicationNumber"],
        "edition": d["source"]["edition"],
        "url": d["source"]["url"],
        "indexUrl": d["source"]["publicationsIndex"],
        "unit": "INR thousand",
        "years": {"accounts": stage_year(cfg, "accounts"), "revised": stage_year(cfg, "re"),
                  "budget": cfg["fiscalYear"]},
        **({} if budgetyears.is_legacy(cfg) else {"columns": budgetyears.output_columns(cfg)}),
        "abstractPage": d["totals"]["taxShare"]["pdfPage"],
        "taxShareTotal": tax_total,
        "grantsTotal": abstract,
        "grantsDetailedTotal": detailed,
        "taxShare": [tax_row(t) for t in d["taxShare"]],
        "grants": [grant_row(g) for g in grants],
        "supplementalUrls": sorted(s["url"] for s in supplemental.values()),
        "notes": [c["note"] for c in d["caveats"]],
        "mapping": {
            "key": "Demand number: the first three digits of the five-digit code in square brackets after each "
                   "grant sub-head, looked up in backend/internal/budgetdata/department_sources.json; the "
                   "hand-checked exceptions are in scripts/central-funds/estimate_overrides.json.",
            "subHeads": len(sub_heads), "mappedRows": len(placed), "unmappedRows": len(unmapped),
            "byMethod": dict(sorted(by_method.items())),
            "mappedThousand": mapped_tot, "unmappedThousand": unmapped_tot, "totalThousand": tot,
            "unmapped": unmapped,
        },
    }
    return out, len(placed), len(unmapped)


def stage_year(cfg, stage):
    found = [c["fiscalYear"] for c in cfg["columns"] if c["stage"] == stage]
    if len(found) != 1:
        fail("years.json: expected one %s column, got %d" % (stage, len(found)))
    return found[0]


def build_direct(src, map_src, slugs, year, prev_year):
    d = json.load(open(src))
    if d["unit"] != "₹ in lakh":
        fail("appendix vi: unexpected unit")
    rows = d["rows"]
    # Central Sector Schemes run Sl 1..96, then Centrally Sponsored restart at 1.
    section, last = "centralSector", 0
    out_rows = []
    for r in rows:
        if r["sl"] <= last:
            if section == "css":
                fail("appendix vi: a third serial restart")
            section = "css"
        last = r["sl"]
        out_rows.append({"section": section, "sl": r["sl"], "scheme": r["scheme"], "agency": r["agency"],
                         "amountLakh": r["amount"], "amountPrevLakh": r["amountPrev"], "pdfPage": r["pdfPage"]})

    # Hand-checked placement (direct_map.json). Every entry must match a row and
    # its department must exist; rows with no entry stay unmapped.
    hand = {k: v for k, v in json.load(open(map_src)).items() if not k.startswith("_")}
    keys = set()
    for r in out_rows:
        key = "%s-%d" % ("ce" if r["section"] == "centralSector" else "css", r["sl"])
        keys.add(key)
        h = hand.get(key)
        if not h:
            continue
        guard, slug, how, basis = h
        if not r["scheme"].startswith(guard):
            fail("direct_map %s: scheme is %r, not %r" % (key, r["scheme"], guard))
        if slug not in slugs:
            fail("direct_map %s: unknown department %s" % (key, slug))
        if how not in ("agency", "scheme name"):
            fail("direct_map %s: unknown method %s" % (key, how))
        r["departmentSlugs"] = [slug]
        r["mappedBy"] = M_AGENCY if how == "agency" else M_SCHEME
        r["basis"] = basis
    stray = set(hand) - keys
    if stray:
        fail("direct_map has entries with no Appendix VI row: %s" % sorted(stray))

    def total(label):
        for t in d["totals"]:
            if t["label"] == label:
                return t
        fail("appendix vi: no total " + label)

    checks = {c["label"] + "|" + c["fiscalYear"]: c for c in d["reconcile"]["details"]["checks"]}

    def summed(sec, key):
        s = sum((Decimal(str(r[key])) for r in out_rows if (sec is None or r["section"] == sec) and r[key] is not None),
                Decimal(0))
        return float(s)

    totals = {}
    for sec, label in (("centralSector", "Total Central Sector Schemes"),
                       ("css", "Total Centrally Sponsored Schemes"),
                       (None, "Grand Total (Centrally Sponsored and Central Sector Schemes)")):
        cur = checks[label + "|" + year]["printedAmount"]
        prev = checks[label + "|" + prev_year]["printedAmount"]
        if summed(sec, "amountLakh") != cur or summed(sec, "amountPrevLakh") != prev:
            fail("appendix vi: rows do not add up to " + label)
        if total(label)["amount"] != cur:
            fail("appendix vi: totals and checks disagree for " + label)
        totals[sec or "grand"] = [cur, prev]

    # mapped + unmapped must add up to the statewide figure, to the lakh.
    def part(key, mapped):
        return sum((Decimal(str(r[key])) for r in out_rows
                    if r[key] is not None and bool(r.get("departmentSlugs")) == mapped), Decimal(0))

    by_method = {}
    for r in out_rows:
        if r.get("mappedBy"):
            m = by_method.setdefault(r["mappedBy"], {"rows": 0, "amountLakh": Decimal(0)})
            m["rows"] += 1
            m["amountLakh"] += Decimal(str(r["amountLakh"] or 0))
    for key, grand in (("amountLakh", totals["grand"][0]), ("amountPrevLakh", totals["grand"][1])):
        if part(key, True) + part(key, False) != Decimal(str(grand)):
            fail("appendix vi: mapped + unmapped do not reconcile to the statewide total (%s)" % key)
    n_mapped = sum(1 for r in out_rows if r.get("departmentSlugs"))
    unmapped = [{"section": r["section"], "sl": r["sl"], "scheme": r["scheme"], "agency": r["agency"],
                 "reason": "the scheme and the agency named do not identify one department"}
                for r in out_rows if not r.get("departmentSlugs")]
    if n_mapped + len(unmapped) != len(out_rows):
        fail("appendix vi: mapped + unmapped rows do not add up")

    closing = d["reconcile"]["details"]["closingNote"]
    footnote = d["reconcile"]["details"]["exactRupeeFootnote"]
    return {
        "title": d["source"]["title"],
        "url": d["source"]["url"],
        "year": year, "prevYear": prev_year,
        "unit": "INR lakh",
        "firstPage": d["source"]["pdfPages"][0],
        "heading": d["note"],
        "closingNote": closing["text"],
        "closingPage": closing["pdfPage"],
        "exactTotalNote": footnote["text"],
        "centralSectorLakh": totals["centralSector"],
        "cssLakh": totals["css"],
        "totalLakh": totals["grand"],
        "rows": out_rows,
        "mapping": {
            "key": "Hand-checked in scripts/central-funds/direct_map.json: by the agency the source names, or by "
                   "the scheme when Publication No. 60, CAG Appendix V(A), or a department's demand book or Policy "
                   "Note places the same scheme in a department.",
            "mappedRows": n_mapped, "unmappedRows": len(unmapped),
            "byMethod": {k: {"rows": v["rows"], "amountLakh": float(v["amountLakh"])} for k, v in sorted(by_method.items())},
            "mappedLakh": [float(part("amountLakh", True)), float(part("amountPrevLakh", True))],
            "unmappedLakh": [float(part("amountLakh", False)), float(part("amountPrevLakh", False))],
            "totalLakh": totals["grand"],
            "unmapped": unmapped,
        },
    }


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--year", required=True)
    ap.add_argument("repo")
    ap.add_argument("--out-dir", help="default: <repo>/backend/internal/budgetdata")
    args = ap.parse_args()
    try:
        cfg = budgetyears.load(args.year, "central-estimates")
    except budgetyears.YearError as e:
        fail(str(e))
    base = os.path.join(args.repo, "scripts", "central-funds")
    dest = args.out_dir or os.path.join(args.repo, "backend", "internal", "budgetdata")
    owners, slugs = load_registry(args.repo)

    def source(rel):
        path = os.path.join(base, rel)
        if not os.path.exists(path):
            fail("%s has no %s yet; see scripts/central-funds/README.md" % (args.year, path))
        return path

    est, est_mapped, est_unmapped = build_estimates(source(cfg["extract"]), source(cfg["overrides"]),
                                                    owners, slugs, cfg)
    outputs, direct, dc = [est], None, cfg.get("directTransfers")
    if dc:
        direct = build_direct(source(dc["extract"]), source(dc["map"]), slugs,
                              dc["accountsYear"], dc["prevYear"])
        outputs.append(direct)
    for name, obj in zip(budgetyears.output_names("central-estimates", cfg), outputs):
        with open(os.path.join(dest, name), "w", encoding="utf-8") as f:
            json.dump(obj, f, ensure_ascii=False, indent=1)
            f.write("\n")
    print("estimates: %d tax lines, %d grant rows%s" % (
        len(est["taxShare"]), len(est["grants"]),
        "; direct: %d schemes" % len(direct["rows"]) if direct else ""))
    em = est["mapping"]
    print("pub60 sub-heads: %d mapped (Rs %.2f cr in %s), %d unmapped (Rs %.2f cr); by method %s" % (
        em["mappedRows"], em["mappedThousand"][-1] / 1e4, args.year, em["unmappedRows"],
        em["unmappedThousand"][-1] / 1e4, {k: v["rows"] for k, v in em["byMethod"].items()}))
    if direct:
        dm = direct["mapping"]
        print("appendix vi: %d mapped (Rs %.2f cr), %d unmapped (Rs %.2f cr); by method %s" % (
            dm["mappedRows"], dm["mappedLakh"][0] / 100, dm["unmappedRows"], dm["unmappedLakh"][0] / 100,
            {k: v["rows"] for k, v in dm["byMethod"].items()}))
    print("reconciled: mapped + unmapped == statewide totals (pub60 all columns%s)"
          % ("; appendix vi both years" if direct else ""))


if __name__ == "__main__":
    main()
