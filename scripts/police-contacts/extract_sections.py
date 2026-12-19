#!/usr/bin/env python3
"""Regenerate backend/internal/livecontacts/data/police_public_sections.json.

police.tn.gov.in's public "Contact Us" pages (citizenportal/contact-us/dist,
/su, /hq) render one hand-maintained content block per district / city /
special unit. The block codes are compiled into the portal's Angular bundle
(contactUsService.distSectionCodeList / specialUnitSectionCodeList and the
HQ servicepath), so re-run this when those pages stop resolving:

    python3 scripts/police-contacts/extract_sections.py [--bundle main.js]

Only the public bundle is read; nothing is written outside the data file.
"""
import argparse
import json
import pathlib
import re
import urllib.request

PORTAL = "https://www.police.tn.gov.in"
UA = {"User-Agent": "Mozilla/5.0 (compatible; NammaTN/1.0; +https://nammatn.in)"}
OUT = pathlib.Path(__file__).resolve().parents[2] / "backend/internal/livecontacts/data/police_public_sections.json"


def fetch(url: str) -> str:
    with urllib.request.urlopen(urllib.request.Request(url, headers=UA), timeout=120) as r:
        return r.read().decode("utf-8", "replace")


def object_literal(src: str, name: str) -> str:
    m = re.search(re.escape(name) + r"=\{", src)
    if not m:
        raise SystemExit(f"{name} not found in bundle")
    i, depth = m.end() - 1, 0
    for j in range(i, len(src)):
        depth += {"{": 1, "}": -1}.get(src[j], 0)
        if depth == 0:
            return src[i : j + 1]
    raise SystemExit(f"{name} is not terminated")


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--bundle", help="a saved copy of the portal's main.*.js")
    args = ap.parse_args()
    if args.bundle:
        src = pathlib.Path(args.bundle).read_text("utf-8", "replace")
    else:
        page = fetch(PORTAL + "/citizenportal/contact-us/dist")
        main_js = re.search(r'src="(main\.[0-9a-f]+\.js)"', page)
        if not main_js:
            raise SystemExit("portal bundle not found")
        src = fetch(PORTAL + "/" + main_js.group(1))
    item = re.compile(r'\d+:\{optionValue:"([^"]+)",optionText:"([^"]+)"')
    sections = [{"name": "Police Headquarters", "code": re.search(r'hq:"(PH-[^"]+)"', src).group(1), "page": "hq"}]
    for var, page in (("distSectionCodeList", "dist"), ("specialUnitSectionCodeList", "su")):
        for code, name in item.findall(object_literal(src, var)):
            sections.append({"name": name, "code": code, "page": page})
    OUT.write_text(json.dumps({"source": PORTAL + "/citizenportal/contact-us", "sections": sections}, indent=1) + "\n")
    print(f"{len(sections)} sections → {OUT}")


if __name__ == "__main__":
    main()
