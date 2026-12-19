#!/usr/bin/env python3
"""Generate Tamil Nadu revenue division -> taluk mapping from Wikipedia."""

import json
import re
import urllib.request
from pathlib import Path

URL = "https://en.wikipedia.org/wiki/List_of_revenue_divisions_of_Tamil_Nadu"
OUT = Path(__file__).resolve().parents[1] / "data" / "lgd" / "tn-revenue-mapping.json"


def clean(value: str) -> str:
    value = re.sub(r"<[^>]+>", "", value)
    value = re.sub(r"\[.*?\]", "", value)
    return re.sub(r"\s+", " ", value).strip()


def main() -> None:
    req = urllib.request.Request(URL, headers={"User-Agent": "NammaTNBot/1.0"})
    html = urllib.request.urlopen(req, timeout=60).read().decode("utf-8", errors="replace")
    idx = html.find("Revenue administrative units")
    chunk = html[idx : idx + 80000]
    rows = re.findall(r"<tr[^>]*>(.*?)</tr>", chunk, re.S)

    records = []
    current_district = None
    current_division = None

    for row in rows:
        cells = [clean(c) for c in re.findall(r"<t[dh][^>]*>(.*?)</t[dh]>", row, re.S)]
        if not cells or cells[0] == "District":
            continue
        if len(cells) >= 7 and cells[1].isdigit():
            current_district = cells[0]
            current_division = cells[3]
            records.append({"district": current_district, "division": current_division, "taluk": cells[4]})
        elif len(cells) == 4 and not cells[1].isdigit():
            current_division = cells[0]
            records.append({"district": current_district, "division": current_division, "taluk": cells[1]})
        elif len(cells) == 3 and cells[1].isdigit():
            records.append({"district": current_district, "division": current_division, "taluk": cells[0]})
        elif len(cells) == 2 and cells[1].isdigit():
            records.append({"district": current_district, "division": current_division, "taluk": cells[0]})

    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text(json.dumps(records, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"Wrote {len(records)} mappings to {OUT}")


if __name__ == "__main__":
    main()
