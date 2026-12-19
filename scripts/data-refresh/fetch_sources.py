#!/usr/bin/env python3
"""Retrieve official public responses into a local, uncommitted cache.

Writes CACHE/<key>.raw and appends one JSON-lines receipt per request to
CACHE/fetch-<date>.log with key, url, sha256, status, bytes and retrievedOn.
Normal TLS validation is used. A failed or non-200 response is recorded with
an ``error`` field and never overwrites an earlier good cache file.

Usage: fetch_sources.py CACHE --date YYYY-MM-DD KEY=URL [KEY=URL ...]
       fetch_sources.py CACHE --date YYYY-MM-DD --police   (all 93 police units)
"""
import argparse
import hashlib
import json
import time
import subprocess
from pathlib import Path

AGENT = 'Mozilla/5.0 (compatible; NammaTN-reference-refresh)'
POLICE = 'https://www.police.tn.gov.in/digigov/contactUs/'


def fetch(cache, day, key, url, tries=3):
    log = cache / f'fetch-{day}.log'
    receipt = dict(key=key, url=url, retrievedOn=day)
    for attempt in range(tries):
        try:
            # curl validates TLS with the platform trust store (some state
            # portals rely on intermediates Python's bundle does not carry).
            out = subprocess.run(['curl', '-sS', '--http1.1', '--max-time', '120', '-A', AGENT,
                                  '-w', '\n%{http_code}', url], capture_output=True)
            if out.returncode:  # truncated/reset transfers are failures, not data
                raise RuntimeError(f'curl exit {out.returncode}: {out.stderr.decode(errors="replace").strip()}')
            body, _, code = out.stdout.rpartition(b'\n')
            status = int(code)
            receipt.update(status=status, bytes=len(body))
            if status != 200 or not body:
                raise RuntimeError(f'status {status}, {len(body)} bytes')
            receipt['sha256'] = hashlib.sha256(body).hexdigest()
            (cache / (key + '.raw')).write_bytes(body)
            break
        except Exception as exc:  # recorded, never silently replaced
            receipt['error'] = str(exc)
            time.sleep(2 * (attempt + 1))
    if 'sha256' in receipt:
        receipt.pop('error', None)
    with log.open('a') as f:
        f.write(json.dumps(receipt, ensure_ascii=False) + '\n')
    return receipt


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('cache', type=Path)
    p.add_argument('--date', required=True)
    p.add_argument('--police', action='store_true')
    p.add_argument('pairs', nargs='*')
    a = p.parse_args()
    a.cache.mkdir(parents=True, exist_ok=True)
    for pair in a.pairs:
        key, url = pair.split('=', 1)
        print(json.dumps(fetch(a.cache, a.date, key, url)))
    if a.police:
        r = fetch(a.cache, a.date, 'police', POLICE + 'getDistrict')
        orgs = json.loads((a.cache / 'police.raw').read_bytes())['responseObject']['data']
        for org in orgs:
            oid = org['ORGANIZATION_ID']
            r = fetch(a.cache, a.date, 'police-org-' + oid, POLICE + 'getContactUsGrid?unitId=&dsgnId=&psId=&distId=' + oid)
            print(oid, r.get('status'), r.get('error', ''))


if __name__ == '__main__':
    main()
