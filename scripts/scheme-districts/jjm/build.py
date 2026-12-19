#!/usr/bin/env python3
"""Build backend/internal/budgetdata/scheme_districts_jjm.json (Jal Jeevan Mission).

    python3 -I scripts/scheme-districts/jjm/build.py [--save-dir DIR | --from-dir DIR]
                                                     [--out PATH] [--as-of YYYY-MM-DD]

Live (default): reads the Union Jal Shakti Ministry's public MIS at
ejalshakti.gov.in (no login):

  coverage   POST jjmreport/JJMState.aspx/Bind_table_graph and /Bind_Fhtc_info
             (the dashboard's own JSON feed; parameters are obfuscated by the page's
             script: escape(), every char code +1, escape() again, suffix "1")
  cross-check  JJMRep_FHTCCoverage.aspx (HTML, same households and connections)
  district spend  JJMRep_SchemewiseExpenditure_S.aspx -> _D.aspx (Format C33),
             one run per financial year, ddType=All, drilled into Tamil Nadu
  state finance   JJMRep_StatewiseAllocationReleaseExpenditure.aspx (Format D1)

--save-dir keeps every response; --from-dir rebuilds the same file from such a
directory without touching the network. The script exits non-zero (and writes
nothing) unless every reconciliation below holds:

  - 37 rural districts, each mapped to a LGD code in public/geo/tn-districts.geojson
  - dashboard households and connections equal the FHTC coverage report, per district
  - withTap <= households; district counts, villages and certified agree with the
    dashboard's own per-district fields
  - C33: every district row adds up to the printed Total row (schemes, central,
    state, total) for every year, 37 districts every year
  - D1: closing = opening + central release - central expenditure + interest +
    other deposits, and closing(y) = opening(y+1), within Rs 0.05 crore
  - C33 state total <= D1 total expenditure, and within 5 % of it
  - D1 central release matches CAG Finance Accounts 2024-25 Vol II, Appendix VI
    (central_direct_transfers_2024_25.json, the JJM row) within Rs 1 crore, for
    2024-25 and 2023-24
"""
import argparse
import datetime
import json
import os
import re
import sys
import urllib.parse

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))
from common import (Fail, Http, Source, aspx_post, check, clean, fnum, geojson_districts, near, norm, num,  # noqa: E402
                    select_values, table_rows, write_json)

REPORTS = "https://ejalshakti.gov.in/JJM/JJMReports"
DASH = "https://ejalshakti.gov.in/jjmreport/JJMState.aspx"
URL_COVERAGE = DASH
URL_FHTC = REPORTS + "/Physical/JJMRep_FHTCCoverage.aspx"
URL_C33 = REPORTS + "/Physical/JJMRep_SchemewiseExpenditure_S.aspx"
URL_D1 = REPORTS + "/Financial/JJMRep_StatewiseAllocationReleaseExpenditure.aspx"
YEARS = ["2019-2020", "2020-2021", "2021-2022", "2022-2023", "2023-2024", "2024-2025", "2025-2026"]
ST_DASH, ST_REPORT = "33", "29"  # dashboard state code, report-form state id
# Source spellings that differ from the district names in the geojson.
ALIASES = {"kancheepuram": "kanchipuram", "thoothukkudi": "tuticorin", "viluppuram": "villupuram"}


def enc(s, n=1):
    """The dashboard script's parameter encoding (JJM_Dashboard_State.js)."""
    s = urllib.parse.quote(s, safe="@*_+-./")
    return urllib.parse.quote("".join(chr(ord(c) + n) for c in s), safe="@*_+-./") + str(n)


def dash_call(h, method, **kw):
    body = json.dumps({k: enc(v) for k, v in kw.items()}).encode()
    req_headers = {"Content-Type": "application/json; charset=utf-8"}
    return h.open("%s/%s" % (DASH, method), body, req_headers)


def fy_label(y):  # 2024-2025 -> 2024-25
    return "%s-%s" % (y[:4], y[7:])


def lgd_by_name(geo):
    by = {norm(n): c for c, n in geo.items()}
    def f(name):
        k = norm(name)
        k = norm(ALIASES.get(k, k))
        check(k in by, "district %r does not map to a LGD code" % name)
        return by[k]
    return f


def parse_dash(src):
    d = json.loads(src)["d"]
    return json.loads(d) if isinstance(d, str) else d


def parse_fhtc_html(t):
    """name -> (households, connections, last_updated). Row = name, habitations,
    non-PWS, then six coverage bands of (habitations, households, connections)."""
    out = {}
    for c in table_rows(t):
        if len(c) == 22 and re.fullmatch(r"\d+", c[0]):
            v = [int(num(x)) for x in c[2:]]
            bands = v[2:]
            check(len(bands) == 18, "FHTC row shape: %r" % c)
            out[norm(c[1])] = (sum(bands[1::3]), sum(bands[2::3]))
    m = re.search(r"LastUpdatedOn\s*=\s*'(\d\d)/(\d\d)/(\d{4})'", t)
    check(m, "FHTC page has no LastUpdatedOn")
    return out, "%s-%s-%s" % (m.group(3), m.group(2), m.group(1))


def parse_c33(t):
    rows, total = {}, None
    for c in table_rows(t):
        if c[0] == "Total" and len(c) == 5:
            total = (int(num(c[1])), num(c[2]), num(c[3]), num(c[4]))
        elif re.fullmatch(r"\d+", c[0]) and len(c) == 6:
            rows[c[1]] = (int(num(c[2])), num(c[3]), num(c[4]), num(c[5]))
    check(total and rows, "C33 page has no district table")
    return rows, total


D1_FIELDS = ["opening", "allocation", "centralRelease", "stateRelease", "exp", "expCentral", "expPct",
             "expState", "interest", "other", "closing"]


def parse_d1(t):
    for c in table_rows(t):
        if len(c) >= 12 and c[1] == "Tamil Nadu":
            v = [num(x) for x in c[2:]]
            if len(v) == 10:  # years before 2022-23 print no "State share release" column
                v.insert(3, None)
            check(len(v) == 11, "D1 row shape: %r" % c)
            return dict(zip(D1_FIELDS, v))
    raise Fail("D1 page has no Tamil Nadu row")


def fetch_all(src, h):
    keys = {}
    base = dict(StCode11=ST_DASH, Cat="0", SubCat="0", Param="0")
    keys["table"] = src.get("dash_table_graph.json", lambda: dash_call(h, "Bind_table_graph", **base))
    keys["fhtcinfo"] = src.get("dash_fhtc_info.json", lambda: dash_call(h, "Bind_Fhtc_info", **base))

    def fhtc():
        p = h.get(URL_FHTC)
        return aspx_post(h, URL_FHTC, p, **{"ctl00$CPHPage$ddState": ST_REPORT, "ctl00$CPHPage$btnShow": "Show"})
    keys["fhtc"] = src.get("fhtc.html", fhtc)

    for y in YEARS:
        def c33(y=y):
            p = h.get(URL_C33)
            p = aspx_post(h, URL_C33, p, **{"ctl00$CPHPage$ddFinYear": y, "ctl00$CPHPage$ddType": "All",
                                            "ctl00$CPHPage$btnSearch": "Show"})
            m = re.search(r'href="javascript:__doPostBack\(&#39;([^&]*lnkStatename)&#39;[^>]*>\s*Tamil Nadu\s*</a>', p)
            check(m, "C33 %s: no Tamil Nadu link" % y)
            return aspx_post(h, URL_C33, p, **{"__EVENTTARGET": m.group(1), "__EVENTARGUMENT": ""})
        keys["c33_" + y] = src.get("c33_%s.html" % y, c33)

        def d1(y=y):
            p = h.get(URL_D1)
            return aspx_post(h, URL_D1, p, **{"ctl00$CPHPage$ddFinyear": y, "ctl00$CPHPage$ddState": ST_REPORT,
                                              "ctl00$CPHPage$btnShow": "Show"})
        keys["d1_" + y] = src.get("d1_%s.html" % y, d1)
    return keys


def build(src, h, repo, as_of_override):
    geo = geojson_districts()
    to_lgd = lgd_by_name(geo)
    k = fetch_all(src, h)

    table = parse_dash(k["table"])
    info = {r["Name"]: r for r in parse_dash(k["fhtcinfo"])}
    check(len(table) == 37, "dashboard has %d districts, want 37" % len(table))
    fhtc, updated = parse_fhtc_html(k["fhtc"])
    check(len(fhtc) == 37, "FHTC report has %d districts" % len(fhtc))

    districts = {}
    for r in table:
        lgd = to_lgd(r["Name"])
        check(lgd not in districts, "duplicate district %s" % r["Name"])
        hh, tap, start = int(r["Total"]), int(r["Value"]), int(r["HCPWS_01042019"])
        check(0 < tap <= hh, "%s: withTap %d vs households %d" % (r["Name"], tap, hh))
        check(fhtc.get(norm(r["Name"])) == (hh, tap),
              "%s: dashboard %d/%d differs from the FHTC coverage report %s" % (r["Name"], hh, tap, fhtc.get(norm(r["Name"]))))
        i = info[r["Name"]]
        check(int(i["NoofVillage"]) >= int(i["Village_Coverage"]) >= int(i["Village_Certified"]), r["Name"] + ": villages")
        districts[lgd] = {
            "lgdCode": lgd, "name": geo[lgd], "sourceName": r["Name"], "sourceCode": r["KeyValue"],
            "households": hh, "withTap": tap, "withTapAtStart": start,
            "villages": int(i["NoofVillage"]), "villagesFull": int(i["Village_Coverage"]),
            "villagesCertified": int(i["Village_Certified"]),
            "reportedFull": r["ISHGJReported"] == "1", "certified": r["IsHGJCertified"] == "1",
            "spend": [],
        }
    check(set(geo) - set(districts) == {568}, "districts missing besides Chennai: %s" % (set(geo) - set(districts)))

    state = {
        "households": sum(d["households"] for d in districts.values()),
        "withTap": sum(d["withTap"] for d in districts.values()),
        "withTapAtStart": sum(d["withTapAtStart"] for d in districts.values()),
        "householdsApr2019": sum(int(r["HH_01042019"]) for r in table),
        "householdsApr2020": sum(int(r["HH_01042020"]) for r in table),
        "districtsFull": sum(1 for r in table if abs(float(r["Per"]) - 100.0) < 0.005),
        "districtsCertified": sum(1 for d in districts.values() if d["certified"]),
        "villages": sum(d["villages"] for d in districts.values()),
        "villagesFull": sum(d["villagesFull"] for d in districts.values()),
        "villagesCertified": sum(d["villagesCertified"] for d in districts.values()),
    }
    check(state["districtsFull"] == sum(int(i["District_Coverage"]) for i in info.values()), "districts at 100% disagree")
    check(state["districtsCertified"] == sum(int(i["District_Certified"]) for i in info.values()), "certified districts disagree")
    check(state["withTap"] <= state["households"], "state withTap > households")

    # District spend (Format C33).
    years = []
    c33_state = {}
    for y in YEARS:
        rows, total = parse_c33(k["c33_" + y])
        check(len(rows) == 37, "C33 %s: %d districts" % (y, len(rows)))
        check(sum(r[0] for r in rows.values()) == total[0], "C33 %s: schemes do not add up" % y)
        for j, name in ((1, "central"), (2, "state"), (3, "total")):
            s = sum(r[j] for r in rows.values())
            check(near(s, total[j], 0.02), "C33 %s: %s %.3f vs printed %.3f" % (y, name, s, total[j]))
        for name, (n, c, s, t) in rows.items():
            check(near(c + s, t, 0.01), "C33 %s %s: central + state != total" % (y, name))
            districts[to_lgd(name)]["spend"].append(
                {"fy": fy_label(y), "schemes": n, "centralLakh": round(c, 3), "stateLakh": round(s, 3)})
        c33_state[y] = total

    # State finance (Format D1) and the checks across sources.
    d1 = {y: parse_d1(k["d1_" + y]) for y in YEARS}
    prev = None
    for y in YEARS:
        v = d1[y]
        ident = v["opening"] + v["centralRelease"] - v["expCentral"] + v["interest"] + v["other"]
        check(near(ident, v["closing"], 0.05), "D1 %s: closing %.2f vs %.2f" % (y, v["closing"], ident))
        check(near(v["expCentral"] + v["expState"], v["exp"], 0.02), "D1 %s: expenditure parts" % y)
        if prev:
            check(near(d1[prev]["closing"], v["opening"], 0.05), "D1 %s: opening differs from %s closing" % (y, prev))
        tot_cr = c33_state[y][3] / 100.0
        check(tot_cr <= v["exp"] + 0.005, "C33 %s total %.2f cr above D1 %.2f cr" % (y, tot_cr, v["exp"]))
        check((v["exp"] - tot_cr) / v["exp"] < 0.05, "C33 %s total is %.1f%% below D1" % (y, 100 * (v["exp"] - tot_cr) / v["exp"]))
        prev = y
        years.append({
            "fy": fy_label(y), "openingCr": v["opening"], "allocationCr": v["allocation"],
            "centralReleaseCr": v["centralRelease"], "stateReleaseCr": v["stateRelease"],
            "expCentralCr": v["expCentral"], "expStateCr": v["expState"], "expTotalCr": v["exp"],
            "interestCr": v["interest"], "otherDepositsCr": v["other"], "closingCr": v["closing"],
            "schemeSpendLakh": round(c33_state[y][3], 3), "schemes": c33_state[y][0],
        })

    # CAG Finance Accounts, Appendix VI (already in the repo).
    with open(os.path.join(repo, "backend", "internal", "budgetdata", "central_direct_transfers_2024_25.json"), encoding="utf-8") as f:
        cag = json.load(f)
    jj = [r for r in cag["rows"] if r["scheme"].startswith("Jal Jeevan Mission")]
    check(len(jj) == 1, "CAG file has %d JJM rows" % len(jj))
    for y, key in (("2024-2025", "amountLakh"), ("2023-2024", "amountPrevLakh")):
        cr = jj[0][key] / 100.0
        check(abs(cr - d1[y]["centralRelease"]) <= 1.0, "CAG %s JJM %.2f cr vs D1 %.2f cr" % (y, cr, d1[y]["centralRelease"]))
        print("  CAG Appendix VI %s: %.2f cr vs MIS central release %.2f cr" % (y, cr, d1[y]["centralRelease"]))

    cumulative = {
        "centralReleaseCr": round(sum(d1[y]["centralRelease"] for y in YEARS), 2),
        "expTotalCr": round(sum(d1[y]["exp"] for y in YEARS), 2),
    }
    out = {
        "scheme": "jjm", "departmentSlugs": ["rural-development", "municipal-admin"],
        "asOf": as_of_override or updated,
        "source": {
            "coverage": URL_COVERAGE,
            "coverageReport": URL_FHTC,
            "districtSpend": URL_C33,
            "stateFinance": URL_D1,
            "cag": "Finance Accounts 2024-25 Vol II, Appendix VI (central_direct_transfers_2024_25.json)",
        },
        "state": state, "cumulative": cumulative, "years": years,
        "districts": [districts[c] for c in sorted(districts, key=lambda c: districts[c]["name"])],
    }
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--from-dir")
    ap.add_argument("--save-dir")
    ap.add_argument("--out")
    ap.add_argument("--as-of")
    a = ap.parse_args()
    repo = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", ".."))
    out_path = a.out or os.path.join(repo, "backend", "internal", "budgetdata", "scheme_districts_jjm.json")
    try:
        out = build(Source(a.from_dir, a.save_dir), Http(), repo, a.as_of)
    except Fail as e:
        print("FAIL: %s" % e, file=sys.stderr)
        sys.exit(1)
    write_json(out_path, out)
    s = out["state"]
    print("wrote %s (as of %s): %d districts, %.2f%% with tap (%d of %d), %d at 100%%, central released %.2f cr, spent %.2f cr" % (
        out_path, out["asOf"], len(out["districts"]), 100.0 * s["withTap"] / s["households"], s["withTap"], s["households"],
        s["districtsFull"], out["cumulative"]["centralReleaseCr"], out["cumulative"]["expTotalCr"]))


if __name__ == "__main__":
    main()
