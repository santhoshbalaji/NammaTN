"""The PR body for one run.sh build: what was written, counts, totals,
reconciliation and sources.

Usage: python3 -I summary.py <year> <dataset> <run.sh work dir> <go test result>
"""
import glob
import json
import os
import sys

sys.path.append(os.path.dirname(os.path.abspath(__file__)))
import budgetyears


def figure(row, col):
    """One column of a row, in a legacy (named fields) or columns ("values") file."""
    if "values" in row:
        return row["values"].get(col["key"])
    return row.get(col["legacyField"])


def money(v):
    return "{:,.2f}".format(v)


def totals_table(columns, rows):
    """rows: [(label, [value per column])]"""
    out = ["| Rs crore | " + " | ".join(budgetyears.column_label(c) for c in columns) + " |",
           "|---|" + "---:|" * len(columns)]
    out += ["| %s | %s |" % (label, " | ".join(money(v) for v in values)) for label, values in rows]
    return out


def demand_books(doc, cfg, log):
    cols, demands = cfg["columns"], doc["demands"]
    heads = [h for d in demands for h in d["majorHeads"]]
    broken_down = [d for d in demands if d["units"]]
    split = lambda d: sum((d[k] or {}).get("total", 0) for k in ("voted", "charged"))
    unit_ok = [d for d in broken_down if abs(sum(split(u) for u in d["units"]) - split(d)) < 0.01]
    net_ok = [d for d in demands
              if all(abs(sum(figure(h, c) for h in d["majorHeads"]) - figure(d["net"], c)) < 0.01 for c in cols)]
    out = ["%d demands, %d major-head rows, %d head-of-department rows." %
           (len(demands), len(heads), sum(len(d["units"]) for d in demands)), ""]
    out += totals_table(cols, [("Net expenditure", [sum(figure(d["net"], c) for d in demands) for c in cols])])
    out += ["", "Reconciliation:",
            "- Head-of-department rows add up to the gross box in %d of %d demands that print them; without a "
            "breakdown: %s." % (len(unit_ok), len(broken_down),
                                ", ".join(str(d["demandNo"]) for d in demands if not d["units"]) or "none"),
            "- Major heads add up to the demand's net in every column for %d of %d demands." % (len(net_ok), len(demands)),
            "- Every book's Net Expenditure column headings matched years.json.",
            "- **To check by hand:** the headline column against the budget speech total."]
    return out


def works_books(doc, cfg, log):
    cols = cfg["columns"]
    out = ["| Publication | Works | Account heads | Heads reconciling |", "|---|---:|---:|---:|"]
    for p in doc["publications"]:
        no = p["publication"]
        heads = [h for h in doc["heads"] if h["publication"] == no]
        out.append("| %s %s | %d | %d | %d |" % (
            no, p["title"], sum(w["publication"] == no for w in doc["works"]), len(heads),
            sum(h["reconciles"] for h in heads)))
    money_cols = [c for c in cols if c["stage"] != "estimate"]
    out += [""] + totals_table(money_cols, [
        ("Publication %s works" % p["publication"],
         [sum(figure(w, c) or 0 for w in doc["works"] if w["publication"] == p["publication"]) / 1e4
          for c in money_cols])
        for p in doc["publications"]])
    off = [h for h in doc["heads"] if not h["reconciles"]]
    out += ["", "Heads whose works do not add up to the printed TOTAL (%d):" % len(off)]
    out += ["- P%s %s, p. %d: %s (Rs thousand)" % (h["publication"], h["head"], h["lastPage"], h["difference"])
            for h in off] or ["- none"]
    notes = [l for l in log.splitlines() if "heading prints" in l or "pages without" in l]
    return out + ["", "Parser notes:"] + ["- " + l for l in notes]


def central_estimates(doc, cfg, log):
    cols, m = cfg["columns"], doc["mapping"]
    out = ["%d tax-share lines, %d grant rows, %d grant sub-heads." %
           (len(doc["taxShare"]), len(doc["grants"]), m["subHeads"]), ""]
    crore = lambda values: [v / 1e4 for v in values]
    out += totals_table(cols, [
        ("Share in central taxes", crore(doc["taxShareTotal"])),
        ("Grants (printed abstract)", crore(doc["grantsTotal"])),
        ("Grants (detailed 1601)", crore(doc["grantsDetailedTotal"])),
        ("Sub-heads mapped to departments", crore(m["mappedThousand"])),
        ("Sub-heads unmapped", crore(m["unmappedThousand"]))])
    out += ["", "Reconciliation (build_transfers.py stops otherwise):",
            "- Tax-share lines add up to the printed total; every grant parent equals its children.",
            "- Abstract minus detailed grants, Rs thousand: %s (as recorded in years.json)." % cfg["abstractGapThousand"],
            "- Mapped plus unmapped equals the detailed total: %d sub-heads mapped, %d unmapped." %
            (m["mappedRows"], m["unmappedRows"]),
            "- The downloaded Publication No. 60 has the sha256 the extract was made from. The extract itself "
            "is not re-parsed from the PDF."]
    return out


def embedded(name):
    """Whether the Go package embeds the file, by name or by a <dataset>_*.json glob."""
    stem = name[:-len("_2026_27.json")]
    for path in glob.glob(os.path.join(budgetyears.OUT_DIR, "*.go")):
        with open(path, encoding="utf-8") as f:
            for line in f:
                if line.startswith("//go:embed") and (name in line or stem + "_*.json" in line):
                    return True
    return False


def main():
    if len(sys.argv) != 5:
        sys.exit(__doc__)
    year, dataset, work, tests = sys.argv[1:]
    cfg = budgetyears.load(year, dataset)

    def read(name):
        with open(os.path.join(work, name), encoding="utf-8") as f:
            return f.read()
    changes = [l.split("\t") for l in read("changes.tsv").splitlines()]
    doc = json.loads(read(os.path.join("out", changes[0][0])))
    out = ["## Budget data: %s %s" % (dataset, year), ""]
    if cfg["provisional"]:
        out += ["> **Provisional year:** years.json still marks %s provisional. Check every column heading "
                "against the books before merging." % year, ""]
    out += ["- `backend/internal/budgetdata/%s`: %s" % (name, state) for name, state in changes]
    out += ["- `go test ./internal/budgetdata/ -count=1`: %s" % tests]
    out += ["- **Not covered by the Go tests:** `%s` is not embedded by the package." % name
            for name, _ in changes if not embedded(name)]
    out.append("")
    build = {"demand-books": demand_books, "works-books": works_books, "central-estimates": central_estimates}
    out += build[dataset](doc, cfg, read("parse.log"))
    sources = []
    for line in read("downloads.tsv").splitlines():
        name, url = line.split("\t")
        sources.append("- %s `%s`" % (url, budgetyears.sha256(os.path.join(work, "pdf", name))))
    out += ["", "<details><summary>Sources (%d), with sha256 of the downloaded file</summary>" % len(sources), ""]
    out += sources + ["", "Listing: " + cfg["listingUrl"], "", "</details>"]
    print("\n".join(out))


if __name__ == "__main__":
    main()
