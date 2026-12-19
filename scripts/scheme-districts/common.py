"""Shared helpers for the scheme-districts builders (stdlib only).

Every response a builder reads goes through `Source.get(key, fetch)`:

  * live            fetch() runs; the body is saved under --save-dir when given
  * --from-dir DIR  nothing is fetched; DIR/<key> is read instead (a directory
                    written by an earlier --save-dir run), so a review or a test
                    can rebuild the snapshot offline and get the same file

Downloaded pages are untrusted data: they are only parsed with regexes and
`json`, never executed.
"""
import html
import http.cookiejar
import json
import os
import re
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

UA = "Mozilla/5.0 (compatible; NammaTN-data-builder; +https://nammatn.in)"
GEOJSON = os.path.join(os.path.dirname(__file__), "..", "..", "public", "geo", "tn-districts.geojson")


class Fail(Exception):
    """A reconciliation or parse check failed; the snapshot is not written."""


def check(cond, msg):
    if not cond:
        raise Fail(msg)


def near(a, b, tol):
    return abs(a - b) <= tol


class Http:
    def __init__(self, timeout=150, tries=4):
        self.cj = http.cookiejar.CookieJar()
        self.op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.cj))
        self.op.addheaders = [("User-Agent", UA)]
        self.timeout, self.tries = timeout, tries

    def open(self, url, data=None, headers=None):
        last = None
        for i in range(self.tries):
            try:
                req = urllib.request.Request(url, data, headers or {})
                with self.op.open(req, timeout=self.timeout) as r:
                    return r.read().decode("utf-8", "replace")
            except (urllib.error.URLError, TimeoutError, OSError) as e:
                last = e
                print("  retry %d %s: %s" % (i + 1, url, e), file=sys.stderr)
                time.sleep(3 * (i + 1))
        raise Fail("could not fetch %s: %s" % (url, last))

    def get(self, url):
        return self.open(url)

    def post(self, url, fields):
        body = urllib.parse.urlencode(fields).encode()
        return self.open(url, body, {"Content-Type": "application/x-www-form-urlencoded"})


class Source:
    """Live fetch with optional save, or offline read."""

    def __init__(self, from_dir=None, save_dir=None):
        self.from_dir, self.save_dir = from_dir, save_dir
        if save_dir:
            os.makedirs(save_dir, exist_ok=True)

    def get(self, key, fetch):
        if self.from_dir:
            with open(os.path.join(self.from_dir, key), encoding="utf-8") as f:
                return f.read()
        body = fetch()
        if self.save_dir:
            with open(os.path.join(self.save_dir, key), "w", encoding="utf-8") as f:
                f.write(body)
        return body


def clean(x):
    return re.sub(r"\s+", " ", html.unescape(re.sub(r"<[^>]+>", "", x))).strip()


def table_rows(t):
    """Every <tr> as a list of cell texts (empty rows dropped)."""
    out = []
    for r in re.findall(r"<tr[^>]*>(.*?)</tr>", t, re.S | re.I):
        c = [clean(x) for x in re.findall(r"<t[dh][^>]*>(.*?)</t[dh]>", r, re.S | re.I)]
        if c and any(c):
            out.append(c)
    return out


def num(s):
    """'1,25,22,219' / '5,403.0000' / '4.08' -> float; '' and '-' -> 0."""
    s = (s or "").replace(",", "").replace("%", "").strip()
    if s in ("", "-"):
        return 0.0
    return float(s)


def fnum(s, nd=2):
    return round(num(s), nd)


def hidden_fields(t):
    d = {}
    for m in re.finditer(r"<input[^>]*type=\"hidden\"[^>]*>", t):
        n = re.search(r'name="([^"]*)"', m.group(0))
        v = re.search(r'value="([^"]*)"', m.group(0))
        if n:
            d[n.group(1)] = html.unescape(v.group(1)) if v else ""
    return d


def select_values(t):
    """name -> selected option value (first option when none is selected)."""
    d = {}
    for m in re.finditer(r'<select[^>]*name="([^"]+)".*?</select>', t, re.S):
        s = re.search(r'<option[^>]*selected[^>]*value="([^"]*)"', m.group(0)) or re.search(
            r'<option[^>]*value="([^"]*)"', m.group(0))
        d[m.group(1)] = s.group(1) if s else ""
    return d


def aspx_post(h, url, page, **fields):
    """POST an ASP.NET form: hidden fields + current dropdown values + overrides."""
    f = hidden_fields(page)
    f.update(select_values(page))
    f.update(fields)
    return h.post(url, f)


def geojson_districts():
    """lgd code -> geojson district name."""
    with open(GEOJSON, encoding="utf-8") as f:
        g = json.load(f)
    return {int(x["properties"]["lgd_code"]): x["properties"]["district"] for x in g["features"]}


def norm(s):
    return re.sub(r"[^a-z]", "", s.lower())


def write_json(path, obj):
    with open(path, "w", encoding="utf-8") as f:
        json.dump(obj, f, ensure_ascii=False, indent=1)
        f.write("\n")
