#!/usr/bin/env python3
"""Build backend/internal/budgetdata/scheme_districts_wdc_pmksy.json (WDC-PMKSY 2.0).

    python3 -I scripts/scheme-districts/wdc/build.py [--save-dir DIR | --from-dir DIR]
                                                     [--out PATH] [--as-of YYYY-MM-DD]

Live (default): reads the Department of Land Resources' public WDC-PMKSY MIS at
wdcpmksy.dolr.gov.in (no login; it needs only the JSESSIONID cookie a first page
sets, and answers slowly, so each request is retried):

  P1  POST displayProject                      projects sanctioned (district, area, cost)
  PF3 GET  distwiseExpenditure?stcode=33       PFMS expenditure by district and level
      GET  statewiseExpenditure                the state row it must add up to
  PF4 POST getStateExpenditureReport (year=22..26)   release treasury -> SLNA and expenditure by year
  PF1 GET  getGoiReleaseToStateTreasury        every Union release order
  PF2 GET  expandtreasure?stcode=33            treasury receipts to the State Level Nodal Agency
  O1  GET  getDistWiseStatusAdditionalParameter      person-days and farmers by district
  A3  POST getphysicalTarAchReport             physical target vs achievement, state and each district

--save-dir keeps every response; --from-dir rebuilds the same file from such a
directory without the network. The script exits non-zero (and writes nothing)
unless every reconciliation holds:

  - sum of the projects (area, cost, central, state) = P1's printed Grand Total, and
    central + state = cost for every project (within Rs 0.02 lakh of rounding)
  - district sets of P1, PF3 and O1 are the same, every dcode is in the geojson,
    and each source name is that LGD district
  - PF3: the district rows add up to the state row at block, gram and village level;
    the remainder at district level is the "state-level" spend (not in any district)
  - the PF4 years add up to the PF3 state total (within Rs 2,000)
  - PF2's per-year central and state receipts equal PF4's wherever PF4 has the year
  - O1 and A3: district rows add up to the printed Grand Total / the state report
"""
import argparse
import datetime
import os
import re
import sys
import urllib.parse

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))
from common import Fail, Http, Source, check, geojson_districts, near, norm, num, table_rows, write_json  # noqa: E402

BASE = "https://wdcpmksy.dolr.gov.in"
INDEX = BASE + "/reports?roleId=1"
STATE = "33"
ALIASES = {"kancheepuram": "kanchipuram"}
A3_SECTIONS = {
    "1": ("Afforestation and agriculture area", "ha"),
    "2": ("Horticulture area", "ha"),
    "3": ("Soil and moisture conservation area", "ha"),
    "4": ("Water harvesting structures built (new)", "nos"),
    "5": ("Water harvesting structures renovated", "nos"),
    "6": ("Protective irrigation, new structures", "ha"),
    "7": ("Protective irrigation, renovated structures", "ha"),
}
A3_KEYWORDS = {"1": "Afforestation", "2": "Horticulture", "3": "Soil and Moisture", "4": "New created",
               "5": "Renovated", "6": "Command area - New", "7": "Command area - Renovated"}


def fy_long_to_short(y):
    return "%s-%s" % (y[:4], y[7:]) if len(y) == 9 else y


def iso(d):  # 19/01/2022
    m = re.fullmatch(r"(\d\d)/(\d\d)/(\d{4})", d)
    check(m, "bad date %r" % d)
    return "%s-%s-%s" % (m.group(3), m.group(2), m.group(1))


def fetch_all(src, h):
    k = {}
    def start():
        h.get(INDEX)  # sets JSESSIONID
    started = []
    def once(fn):
        def run():
            if not started:
                start()
                started.append(1)
            return fn()
        return run

    k["p1"] = src.get("p1.html", once(lambda: h.post(BASE + "/displayProject", {
        "stcode": "", "distcode": "", "finyear": "", "iwmpDistrict.iwmpState.stCode": STATE,
        "iwmpDistrict.dcode": "0", "iwmpMFinYear.finYrCd": "0", "go": "Go"})))
    k["pf3"] = src.get("pf3_district.html", once(lambda: h.get(BASE + "/distwiseExpenditure?stcode=33&stname=" + urllib.parse.quote("TAMIL NADU"))))
    k["pf3s"] = src.get("pf3_state.html", once(lambda: h.get(BASE + "/statewiseExpenditure")))
    for y in ("22", "23", "24", "25", "26"):
        k["pf4_" + y] = src.get("pf4_%s.html" % y, once(lambda y=y: h.post(BASE + "/getStateExpenditureReport",
                                                                          {"stName": "", "finName": "", "year": y})))
    k["pf1"] = src.get("pf1.html", once(lambda: h.get(BASE + "/getGoiReleaseToStateTreasury")))
    k["pf2"] = src.get("pf2.html", once(lambda: h.get(BASE + "/expandtreasure?stcode=33")))
    k["o1"] = src.get("o1.html", once(lambda: h.get(BASE + "/getDistWiseStatusAdditionalParameter?stcode=33&fyear=&fyrname=")))
    return k


def parse_p1(t):
    opts = {}
    m = re.search(r'<select id="district" name="iwmpDistrict.dcode">(.*?)</select>', t, re.S)
    check(m, "P1 has no district list")
    for v, n in re.findall(r'<option value="(\d+)">([^<]*)</option>', m.group(1)):
        if v != "0":
            opts[norm(n)] = int(v)
    projects, total = [], None
    for c in table_rows(t):
        if len(c) == 10 and re.fullmatch(r"\d+", c[0]) and c[1] == "TAMIL NADU":
            projects.append({"district": c[2], "fy": c[3], "name": c[4], "sanctioned": iso(c[5]),
                             "areaHa": num(c[6]), "costLakh": num(c[7]), "centralLakh": num(c[8]), "stateLakh": num(c[9])})
        elif c[0] == "Grand Total" and len(c) == 5:
            total = [num(x) for x in c[1:]]
    check(projects and total, "P1 has no project table")
    return opts, projects, total


def parse_levels(c):
    return {"district": int(num(c[0])), "block": int(num(c[1])), "gram": int(num(c[2])), "village": int(num(c[3]))}


def parse_pf3_districts(t):
    out = {}
    for c in table_rows(t):
        if len(c) == 9 and re.fullmatch(r"\d+", c[0]) and re.search("[A-Za-z]", c[1]):
            out[norm(c[1])] = parse_levels(c[2:6])
    check(out, "PF3 has no districts")
    return out


def parse_pf3_state(t):
    for c in table_rows(t):
        if len(c) == 9 and c[1] == "TAMIL NADU":
            return parse_levels(c[2:6])
    raise Fail("PF3 state page has no Tamil Nadu row")


def parse_pf4(t):
    for c in table_rows(t):
        if len(c) == 6 and c[1] == "TAMIL NADU":
            return {"sanctionedLakh": num(c[2]), "centralLakh": num(c[3]), "stateLakh": num(c[4]), "expenditureLakh": num(c[5])}
    raise Fail("PF4 has no Tamil Nadu row")


def parse_pf1(t):
    out = []
    for c in table_rows(t):
        if len(c) == 7 and c[1] == "TAMIL NADU" and re.fullmatch(r"\d+", c[0]):
            out.append({"fy": fy_long_to_short(c[2]), "sanctionNo": c[3], "date": iso(c[5]), "amountRs": int(num(c[6]))})
    check(out, "PF1 has no Tamil Nadu orders")
    return out


def parse_pf2(t):
    rows, total = [], None
    for c in table_rows(t):
        if len(c) == 7 and c[1] == "TAMIL NADU" and re.fullmatch(r"\d+", c[0]):
            rows.append({"fy": fy_long_to_short(c[2]), "centralRs": int(num(c[5])), "stateRs": int(num(c[6]))})
        elif len(c) == 7 and c[3] == "Grand Total":
            total = (int(num(c[5])), int(num(c[6])))
    check(rows and total, "PF2 has no receipts")
    check((sum(r["centralRs"] for r in rows), sum(r["stateRs"] for r in rows)) == total, "PF2 rows differ from the printed Grand Total")
    return rows


def parse_o1(t):
    rows, total = {}, None
    for c in table_rows(t):
        if len(c) == 12 and re.fullmatch(r"\d+", c[0]) and re.search("[A-Za-z]", c[1]):
            rows[norm(c[1])] = [int(num(x)) for x in c[2:]]
        elif len(c) == 13 and c[1] == "Grand Total":
            total = [int(num(x)) for x in c[2:]]
        elif len(c) == 12 and c[1] == "Grand Total":
            total = [int(num(x)) for x in c[2:]]
    check(rows and total, "O1 has no district table")
    return rows, total


def parse_a3(t):
    """section code -> (unit, target, achieved) from the Sub-Total rows."""
    out, sec, unit = {}, None, None
    for c in table_rows(t):
        if len(c) == 1:
            m = re.match(r"^(\d)\.(?!\d)\s*(.*)", c[0])
            if m:
                sec, unit = m.group(1), None
                check(sec not in A3_KEYWORDS or A3_KEYWORDS[sec].lower() in m.group(2).lower(),
                      "A3 section %s is %r, expected %r" % (sec, m.group(2), A3_KEYWORDS.get(sec)))
        elif len(c) == 5 and sec and unit is None and re.match(r"^%s\.\d" % sec, c[0]):
            unit = c[1]
        elif len(c) == 4 and c[0] == "Sub-Total" and sec:
            out[sec] = (unit or "", num(c[1]), num(c[2]))
    check(out, "A3 has no sub-totals")
    return out


def build(src, h, as_of):
    geo = geojson_districts()
    by = {norm(n): c for c, n in geo.items()}
    def lgd(name):
        k = norm(name)
        k = ALIASES.get(k, k)
        check(k in by, "district %r does not map to a LGD code" % name)
        return by[k]

    k = fetch_all(src, h)
    opts, projects, p1_total = parse_p1(k["p1"])
    for p in projects:
        code = opts.get(norm(p["district"]))
        check(code is not None, "P1 district %s has no dcode" % p["district"])
        check(code == lgd(p["district"]), "P1 dcode %d is not LGD district %s" % (code, p["district"]))
        p["lgd"] = code
        check(near(p["centralLakh"] + p["stateLakh"], p["costLakh"], 0.02), "%s: central + state != cost" % p["name"])
    area = sum(p["areaHa"] for p in projects)
    cost, cen, sta = (sum(p[x] for p in projects) for x in ("costLakh", "centralLakh", "stateLakh"))
    check(near(area, p1_total[0], 0.5) and near(cost, p1_total[1], 0.02) and near(cen, p1_total[2], 0.02) and near(sta, p1_total[3], 0.02),
          "projects add up to %.2f/%.2f/%.2f/%.2f, P1 prints %s" % (area, cost, cen, sta, p1_total))

    names = {p["lgd"]: p["district"] for p in projects}
    keys = {c: norm(n) for c, n in names.items()}
    pf3 = parse_pf3_districts(k["pf3"])
    o1, o1_total = parse_o1(k["o1"])
    check(set(pf3) == set(keys.values()), "PF3 districts %s differ from P1 %s" % (sorted(pf3), sorted(keys.values())))
    check(set(o1) == set(keys.values()), "O1 districts differ from P1")

    # PF3: districts vs the state row, level by level.
    st = parse_pf3_state(k["pf3s"])
    summed = {lv: sum(v[lv] for v in pf3.values()) for lv in st}
    for lv in ("block", "gram", "village"):
        check(summed[lv] == st[lv], "PF3 %s level: districts %d vs state %d" % (lv, summed[lv], st[lv]))
    state_level = st["district"] - summed["district"]
    check(state_level >= 0, "PF3 districts spend more at district level than the state row")
    state_total = sum(st.values())

    # PF4 years, PF2 receipts, PF1 orders.
    years = {}
    for y in ("22", "23", "24", "25", "26"):
        years["20%s-%d" % (y, int(y) + 1)] = parse_pf4(k["pf4_" + y])
    pf4_sum = sum(v["expenditureLakh"] for v in years.values())
    check(abs(pf4_sum * 100000 - state_total) <= 2000, "PF4 years add up to %.2f lakh, PF3 state row is %d Rs" % (pf4_sum, state_total))
    pf2 = parse_pf2(k["pf2"])
    pf1 = parse_pf1(k["pf1"])
    fys = sorted({r["fy"] for r in pf2} | {r["fy"] for r in pf1} | {y for y, v in years.items() if v["centralLakh"] or v["stateLakh"] or v["expenditureLakh"]})
    out_years = []
    for fy in fys:
        c = sum(r["centralRs"] for r in pf2 if r["fy"] == fy)
        s = sum(r["stateRs"] for r in pf2 if r["fy"] == fy)
        row = {"fy": fy, "goiReleaseRs": sum(r["amountRs"] for r in pf1 if r["fy"] == fy),
               "centralToSlnaRs": c, "stateToSlnaRs": s, "expenditureLakh": None}
        if fy in years:
            p = years[fy]
            check(abs(p["centralLakh"] * 100000 - c) <= 2000 and abs(p["stateLakh"] * 100000 - s) <= 2000,
                  "PF2 %s receipts (%d / %d Rs) differ from PF4 (%s / %s lakh)" % (fy, c, s, p["centralLakh"], p["stateLakh"]))
            row["expenditureLakh"] = p["expenditureLakh"]
        out_years.append(row)

    # O1.
    check(near(sum(v[0] for v in o1.values()), o1_total[0], 0.5) and sum(v[4] for v in o1.values()) == o1_total[4],
          "O1 districts do not add up to the Grand Total")
    for v in o1.values():
        check(v[1] + v[2] + v[3] == v[4], "O1 farmers: SC + ST + others != total")

    # A3: state report and each district.
    a3_state = parse_a3(src.get("a3_0.html", lambda: a3_fetch(h, "0")))
    a3 = {}
    for c in sorted(names):
        a3[c] = parse_a3(src.get("a3_%d.html" % c, lambda c=c: a3_fetch(h, str(c))))
    for sec, (unit, tgt, ach) in a3_state.items():
        st_t = sum(a3[c].get(sec, (unit, 0, 0))[1] for c in a3)
        st_a = sum(a3[c].get(sec, (unit, 0, 0))[2] for c in a3)
        check(near(st_t, tgt, 0.05) and near(st_a, ach, 0.05), "A3 section %s: districts %.2f/%.2f vs state %.2f/%.2f" % (sec, st_t, st_a, tgt, ach))

    districts = []
    for c in sorted(names, key=lambda c: geo[c]):
        ps = [p for p in projects if p["lgd"] == c]
        lv = pf3[keys[c]]
        o = o1[keys[c]]
        districts.append({
            "lgdCode": c, "name": geo[c], "sourceName": names[c],
            "projects": len(ps), "areaHa": sum(p["areaHa"] for p in ps),
            "costLakh": round(sum(p["costLakh"] for p in ps), 2),
            "centralLakh": round(sum(p["centralLakh"] for p in ps), 2),
            "stateLakh": round(sum(p["stateLakh"] for p in ps), 2),
            "expenditureRs": sum(lv.values()), "expenditureByLevel": lv,
            "personDays": o[0], "farmers": o[4], "farmersWomen": o[5],
            "projectList": [{"name": p["name"], "fy": p["fy"], "sanctioned": p["sanctioned"], "areaHa": p["areaHa"],
                             "costLakh": p["costLakh"], "centralLakh": p["centralLakh"], "stateLakh": p["stateLakh"]} for p in ps],
            "outputs": [{"code": sec, "label": A3_SECTIONS[sec][0], "unit": a3[c][sec][0] or A3_SECTIONS[sec][1],
                         "target": a3[c][sec][1], "achieved": a3[c][sec][2]} for sec in sorted(A3_SECTIONS) if sec in a3[c]],
        })
    return {
        "scheme": "wdc-pmksy", "departmentSlugs": ["agriculture"], "asOf": as_of,
        "source": {"portal": INDEX, "reports": [
            {"id": "P1", "title": "Projects sanctioned", "url": BASE + "/rptProjectStatus"},
            {"id": "PF3", "title": "PFMS expenditure by district", "url": BASE + "/distwiseExpenditure?stcode=33"},
            {"id": "PF4", "title": "Expenditure by year", "url": BASE + "/getStateExpenditureReport"},
            {"id": "PF1", "title": "Union release orders", "url": BASE + "/getGoiReleaseToStateTreasury"},
            {"id": "PF2", "title": "Treasury receipts to the State Level Nodal Agency", "url": BASE + "/pfmstrerecipt"},
            {"id": "O1", "title": "Person-days and farmers benefitted", "url": BASE + "/getDistWiseStatusAdditionalParameter?stcode=33"},
            {"id": "A3", "title": "Physical targets and achievements", "url": BASE + "/getPhysicalTarAchReport"},
        ]},
        "state": {
            "projects": len(projects), "areaHa": area, "costLakh": round(cost, 2), "centralLakh": round(cen, 2), "stateLakh": round(sta, 2),
            "expenditureRs": state_total, "stateLevelExpenditureRs": state_level,
            "personDays": o1_total[0], "farmers": o1_total[4], "farmersWomen": o1_total[5],
            "outputs": [{"code": sec, "label": A3_SECTIONS[sec][0], "unit": a3_state[sec][0] or A3_SECTIONS[sec][1],
                         "target": a3_state[sec][1], "achieved": a3_state[sec][2]} for sec in sorted(A3_SECTIONS) if sec in a3_state],
        },
        "years": out_years,
        "goiReleases": sorted(pf1, key=lambda r: (r["date"], r["sanctionNo"])),
        "districts": districts,
    }


def a3_fetch(h, district):
    return h.post(BASE + "/getphysicalTarAchReport", {"state": STATE, "district": district, "project": "0", "fromYear": "0"})


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--from-dir")
    ap.add_argument("--save-dir")
    ap.add_argument("--out")
    ap.add_argument("--as-of")
    a = ap.parse_args()
    repo = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", ".."))
    out_path = a.out or os.path.join(repo, "backend", "internal", "budgetdata", "scheme_districts_wdc_pmksy.json")
    src = Source(a.from_dir, a.save_dir)
    try:
        as_of = a.as_of or src.get("asof.txt", lambda: datetime.date.today().isoformat()).strip()
        out = build(src, Http(), as_of)
    except Fail as e:
        print("FAIL: %s" % e, file=sys.stderr)
        sys.exit(1)
    write_json(out_path, out)
    s = out["state"]
    print("wrote %s (as of %s): %d projects in %d districts, %.0f ha, Rs %.2f lakh sanctioned, Rs %.2f crore spent" % (
        out_path, out["asOf"], s["projects"], len(out["districts"]), s["areaHa"], s["costLakh"], s["expenditureRs"] / 1e7))


if __name__ == "__main__":
    main()
