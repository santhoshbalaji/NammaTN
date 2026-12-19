#!/usr/bin/env python3
"""Rebuild backend/internal/policedata/police_ps_official.json — the official
police-station lists per police district / commissionerate / railway district,
from the TN Police citizen portal (no auth, no coordinates):

  https://www.police.tn.gov.in/digigov/services/getPSListFromDistrict?distId=<ORGANIZATION_ID>

The ORGANIZATION_IDs are the `digigov_org_ids` of the territorial nodes in
structure_2026_27.json. Run offline (the production VPS may be firewalled from
government sites); the server applies the snapshot at boot.

  python3 -I scripts/police-structure/build_ps_snapshot.py
"""
import datetime, json, pathlib, time, urllib.request

ROOT = pathlib.Path(__file__).resolve().parents[2]
DATA = ROOT / "backend/internal/policedata"
URL = "https://www.police.tn.gov.in/digigov/services/getPSListFromDistrict?distId={}"
UA = "NammaTN-civic-data-sync/1.0 (public police station directory)"
KINDS = {"district", "commissionerate", "railway_district"}

structure = json.loads((DATA / "structure_2026_27.json").read_text())
lists = []
for u in structure["units"]:
    if u["kind"] not in KINDS:
        continue
    for org in u.get("digigov_org_ids", []):
        req = urllib.request.Request(URL.format(org), headers={"User-Agent": UA})
        with urllib.request.urlopen(req, timeout=30) as r:
            data = json.load(r)["responseObject"]["data"] or []
        stations = sorted(({"org_id": str(int(s["orgId"])), "name": " ".join(s["orgName"].split())} for s in data),
                          key=lambda s: s["name"])
        lists.append({"dist_org_id": org, "unit": u["slug"], "stations": stations})
        print(org, u["slug"], len(stations))
        time.sleep(0.3)

out = {
    "source": "https://www.police.tn.gov.in/digigov/services/getPSListFromDistrict",
    "retrieved": datetime.date.today().isoformat(),
    "lists": lists,
}
(DATA / "police_ps_official.json").write_text(json.dumps(out, ensure_ascii=False, separators=(",", ":")) + "\n")
