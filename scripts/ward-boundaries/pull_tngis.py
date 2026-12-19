#!/usr/bin/env python3
"""Pull the two TNGIS ward layers with full attributes + geometry.

Writes TSV (fields..., compact-GeoJSON-geometry) to /tmp/tngis for a
server-side COPY load. Same robust paging as scripts/detailed-boundaries.
"""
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
    for attempt in range(5):
        try:
            with urllib.request.urlopen(url, timeout=180) as r:
                return json.load(r)
        except Exception as e:
            print(f"    retry {attempt+1} ({e})", flush=True)
            time.sleep(3 * (attempt + 1))
    raise RuntimeError(f"failed: {typename} start={start}")


def clean(s):
    return str(s if s is not None else "").replace("\t", " ").replace("\n", " ").replace("\r", " ")


def pull(typename, sortby, fields, outfile, page=500):
    start, total = 0, 0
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


pull("generic_viewer:urban_local_bodies", "object_id",
     ["district_name", "district_code", "ulb_name", "ulb_lgd_code", "ulb_type",
      "ward_number", "ward_lgd_code", "zone_number", "zone_name"],
     f"{OUT}/ulb_full.tsv")
pull("Pm_Gati_Sakthi:ulb_ward_boundaries", "id",
     ["ulbname", "zone", "ward", "wardcode"],
     f"{OUT}/pgs_wards.tsv")
print("ALL DONE", flush=True)
