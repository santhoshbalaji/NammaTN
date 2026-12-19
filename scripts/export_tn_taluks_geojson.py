#!/usr/bin/env python3
"""Export Tamil Nadu DISTRICT polygons from the LGD subdistrict parquet.

⚠ This no longer writes public/geo/tn-taluks.geojson. The parquet is a 2011 LGD
snapshot: it is missing the post-2011 taluks entirely (300 of our 313) and still
files taluks like Alandur under their pre-reorganisation district, which left 34
taluks unclickable on the map. Taluks now come from TNGIS via the database —
see scripts/geo/export-taluks-from-db.sh. Re-adding the taluk export here would
silently revert that.

The district polygons here are still dissolved from the parquet's taluks, which
keeps district outlines self-consistent.
"""
from pathlib import Path

import geopandas as gpd

ROOT = Path(__file__).resolve().parents[1]
PARQUET = ROOT / "data/geo/LGD_Subdistricts.parquet"
DIST_PUBLIC = ROOT / "public/geo/tn-districts.geojson"


def main() -> None:
    gdf = gpd.read_parquet(PARQUET)
    tn = gdf[gdf["state_lgd"].astype(int) == 33].copy()
    tn["geometry"] = tn.geometry.simplify(0.002, preserve_topology=True)
    taluks = tn[
        ["subdt_lgd", "dist_lgd", "sdtname", "dtname", "geometry"]
    ].rename(
        columns={
            "subdt_lgd": "taluk_lgd",
            "dist_lgd": "district_lgd",
            "sdtname": "taluk",
            "dtname": "district",
        }
    )
    taluks = taluks.to_crs("EPSG:4326")

    # Districts = dissolved taluk boundaries so outlines align on the map.
    districts = taluks.dissolve(by="district_lgd", aggfunc={"district": "first"})
    districts = districts.reset_index().rename(columns={"district_lgd": "lgd_code"})
    districts = districts[["lgd_code", "district", "geometry"]]

    DIST_PUBLIC.parent.mkdir(parents=True, exist_ok=True)
    districts.to_file(DIST_PUBLIC, driver="GeoJSON")
    print(f"Wrote {len(districts)} districts (taluks: see scripts/geo/export-taluks-from-db.sh)")


if __name__ == "__main__":
    main()
