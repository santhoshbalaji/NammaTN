#!/usr/bin/env python3
"""Pull the complete TNGIS layers needed to dissolve street-accurate AC boundaries:
revenue_villages (finest rural unit) + ulb_ward_boundaries (all urban local body wards).

Writes TSV (name<TAB>district-or-ward<TAB>compact-lon,lat-GeoJSON-geometry) to /tmp/tngis
for a server-side `COPY` load (see dissolve.sh). Robust paging: 1,500 features/page
(large pages drop mid-read over this link), advance by the actual returned count, stop
at an empty page. Run from a host that can reach TNGIS (the prod VPS is firewalled)."""
import json, os, time, urllib.request, urllib.parse

BASE = "https://tngis.tn.gov.in/tngismaps/wfs"
OUT = "/tmp/tngis"
os.makedirs(OUT, exist_ok=True)


def fetch(typename, sortby, count, start):
    q = urllib.parse.urlencode({
        "service": "WFS", "version": "2.0.0", "request": "GetFeature",
        "typeNames": typename, "outputFormat": "application/json",
        "srsName": "EPSG:4326", "sortBy": sortby, "count": count, "startIndex": start,
    })
    url = f"{BASE}?{q}"
    for attempt in range(4):
        try:
            with urllib.request.urlopen(url, timeout=120) as r:
                return json.load(r)
        except Exception as e:
            print(f"    retry {attempt+1} ({e})", flush=True)
            time.sleep(3 * (attempt + 1))
    raise RuntimeError(f"failed: {typename} start={start}")


def clean(s):
    return str(s or "").replace("\t", " ").replace("\n", " ").replace("\r", " ")


def pull(typename, sortby, fields, outfile):
    start, page, total = 0, 1500, 0
    with open(outfile, "w") as f:
        while True:
            feats = fetch(typename, sortby, page, start).get("features", [])
            if not feats:
                break
            for ft in feats:
                g = ft.get("geometry")
                if not g:
                    continue
                p = ft.get("properties", {})
                cols = [clean(p.get(k, "")) for k in fields]
                cols.append(json.dumps(g, separators=(",", ":")))
                f.write("\t".join(cols) + "\n")
            total += len(feats)
            start += len(feats)
            print(f"  {typename}: {total} …", flush=True)
    print(f"DONE {typename}: {total} -> {outfile}", flush=True)


pull("generic_viewer:revenue_villages", "object_id", ["village_name", "district_name"], f"{OUT}/villages.tsv")
pull("Pm_Gati_Sakthi:ulb_ward_boundaries", "id", ["ulbname", "ward"], f"{OUT}/ulbwards.tsv")
print("ALL DONE", flush=True)
