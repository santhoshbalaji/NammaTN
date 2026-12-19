"""Read years.json: the per-fiscal-year column headers and publication URLs
that the budget ingestion scripts share. Standard library only.

As a command (used by run.sh):
  python3 -I budgetyears.py check <year> <dataset> [--allow-provisional]
  python3 -I budgetyears.py downloads <year> <dataset>   # "file<TAB>url" lines
  python3 -I budgetyears.py outputs <year> <dataset>     # output file names
  python3 -I budgetyears.py verify-pub60 <year> <pdf>    # the PDF the extract was made from?
"""
import hashlib
import json
import os
import re
import sys

PATH = os.path.join(os.path.dirname(os.path.abspath(__file__)), "years.json")
REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
OUT_DIR = os.path.join(REPO, "backend", "internal", "budgetdata")

# run.sh dataset name -> (years.json section, output file stem)
DATASETS = {
    "demand-books": ("demandBooks", "demand_books"),
    "works-books": ("worksBooks", "works_books"),
    "central-estimates": ("centralEstimates", "central_estimates"),
}

# stage -> label prefix; the keys and labels match budgetdata.FigureColumn.
STAGES = {"accounts": "Accounts", "re": "RE", "be": "BE", "ibe": "IBE", "rbe": "RBE",
          "estimate": "Estimate", "spentToDate": "Spent to end of"}


class YearError(Exception):
    pass


def column_key(stage, fy):
    y = fy.replace("-", "_")
    if stage == "estimate":
        return "estimate"
    if stage == "spentToDate":
        return "spent_to_" + y
    return stage + "_" + y


def column_label(col):
    if col["stage"] == "estimate":
        return STAGES["estimate"]
    return "%s %s" % (STAGES[col["stage"]], col["fiscalYear"])


def long_year(fy):
    """"2026-27" -> "2026-2027"."""
    return "%s-%d" % (fy[:4], int(fy[:4]) + 1)


def check_columns(where, cols):
    seen = set()
    for c in cols:
        stage, fy = c.get("stage"), c.get("fiscalYear")
        if stage not in STAGES:
            raise YearError("%s: unknown stage %r" % (where, stage))
        if stage != "estimate" and not (re.fullmatch(r"20\d\d-\d\d", fy or "") and int(fy[5:]) == (int(fy[:4]) + 1) % 100):
            raise YearError("%s: bad fiscal year %r" % (where, fy))
        if c.get("key") != column_key(stage, fy):
            raise YearError("%s: key %r should be %r" % (where, c.get("key"), column_key(stage, fy)))
        if not c.get("header"):
            raise YearError("%s: column %s has no header" % (where, c["key"]))
        if c["key"] in seen:
            raise YearError("%s: column %s listed twice" % (where, c["key"]))
        seen.add(c["key"])


def load(year, dataset, path=PATH):
    """The year's settings for a dataset, with "fiscalYear" and "provisional" added."""
    if dataset not in DATASETS:
        raise YearError("unknown dataset %r (one of %s)" % (dataset, ", ".join(DATASETS)))
    with open(path, encoding="utf-8") as f:
        doc = json.load(f)
    y = doc["years"].get(year)
    if y is None:
        raise YearError("%s has no year %r (it has %s)" % (path, year, ", ".join(sorted(doc["years"]))))
    section = DATASETS[dataset][0]
    cfg = y.get(section)
    if cfg is None:
        raise YearError("year %s has no %s entry" % (year, section))
    check_columns("%s %s" % (year, section), cfg["columns"])
    if cfg["columns"][-1]["fiscalYear"] != year:
        raise YearError("%s %s: the last column must be the year's own budget" % (year, section))
    if cfg.get("format") == "legacy" and section != "centralEstimates":
        if any("legacyField" not in c for c in cfg["columns"]):
            raise YearError("%s %s: a legacy format needs legacyField on every column" % (year, section))
    return dict(cfg, fiscalYear=year, provisional=bool(y.get("provisional")),
                listingUrl=y.get("listingUrl") or doc["listingUrl"])


def is_legacy(cfg):
    """The 2026-27 files carry named fields and no "columns"."""
    return cfg.get("format") == "legacy"


def output_columns(cfg):
    """The "columns" metadata written into a non-legacy output file."""
    return [{"key": c["key"], "fiscalYear": c["fiscalYear"], "stage": c["stage"], "label": column_label(c)}
            for c in cfg["columns"]]


def output_name(dataset, year):
    return "%s_%s.json" % (DATASETS[dataset][1], year.replace("-", "_"))


def output_path(dataset, year, given=None):
    """<dataset>_<yyyy>_<yy>.json in backend/internal/budgetdata, in the given directory, or the given file."""
    if given is None:
        return os.path.join(OUT_DIR, output_name(dataset, year))
    if os.path.isdir(given):
        return os.path.join(given, output_name(dataset, year))
    return given


def output_names(dataset, cfg):
    names = [output_name(dataset, cfg["fiscalYear"])]
    direct = cfg.get("directTransfers")
    if direct:
        names.append("central_direct_transfers_%s.json" % direct["accountsYear"].replace("-", "_"))
    return names


def demand_url(cfg, n):
    for r in cfg.get("urls", []):
        if r["from"] <= n <= r["to"]:
            return r["url"].format(n=n)
    raise YearError("no URL for demand %d of %s: add \"urls\" to years.json from %s"
                    % (n, cfg["fiscalYear"], cfg["listingUrl"]))


def downloads(dataset, cfg):
    """(file name, URL) pairs, with the names the parsers expect."""
    missing = "no URL for %s %s: add it to years.json from %s" % (dataset, cfg["fiscalYear"], cfg["listingUrl"])
    if dataset == "demand-books":
        return [("d%d.pdf" % n, demand_url(cfg, n)) for n in range(1, 58)]
    if dataset == "works-books":
        if any(not p.get("url") for p in cfg["publications"]):
            raise YearError(missing)
        return [("p%s.pdf" % p["publication"], p["url"]) for p in cfg["publications"]]
    if not cfg.get("url"):
        raise YearError(missing)
    return [("p60.pdf", cfg["url"])]


def sha256(path):
    with open(path, "rb") as f:
        return hashlib.sha256(f.read()).hexdigest()


def verify_pub60(year, pdf):
    """Pub 60 is transcribed by hand-checked extract, not parsed here: refuse a different PDF."""
    want, got = load(year, "central-estimates").get("sha256"), sha256(pdf)
    if not want:
        raise YearError("record the Publication No. 60 sha256 in years.json for %s: %s (after checking the "
                        "extract against that file)" % (year, got))
    if got != want:
        raise YearError("Publication No. 60 has changed: sha256 %s, the extract was made from %s. "
                        "Re-check the extract before updating years.json." % (got, want))


def main(argv):
    allow = "--allow-provisional" in argv
    args = [a for a in argv if a != "--allow-provisional"]
    try:
        cmd, year = args[0], args[1]
        if cmd == "verify-pub60":
            verify_pub60(year, args[2])
            return
        dataset = args[2]
        cfg = load(year, dataset)
        if cmd == "check":
            if cfg["provisional"] and not allow:
                raise YearError("%s is provisional (columns and URLs not checked against published books). "
                                "Confirm them in years.json, or pass --allow-provisional." % year)
        elif cmd == "downloads":
            for name, url in downloads(dataset, cfg):
                if not url.startswith("https://financedept.tn.gov.in/"):
                    raise YearError("not a Finance Department URL: " + url)
                print("%s\t%s" % (name, url))
        elif cmd == "outputs":
            print("\n".join(output_names(dataset, cfg)))
        else:
            raise YearError("unknown command " + cmd)
    except IndexError:
        sys.exit(__doc__)
    except YearError as e:
        sys.exit("budgetyears: %s" % e)


if __name__ == "__main__":
    main(sys.argv[1:])
