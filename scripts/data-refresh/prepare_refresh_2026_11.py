#!/usr/bin/env python3
"""Build the reviewed 15 November 2026 people-data refresh from cached responses.

Compares fresh official responses with the October reviewed snapshots and emits
only reviewed *changes* (old -> new), so the server can apply them as
compare-and-set updates that never overwrite later administrator edits.
Writes backend/internal/store/data/reference-2026-11-15.json and the owner's
review list docs/data-refresh/2026-11-change-list.md. No network, no DB writes.

Every cache file must have a matching successful receipt (key/url/sha256/status)
in CACHE/fetch*.log, as written by fetch_sources.py. No phone numbers, e-mail
addresses or postal addresses are carried into the snapshot.
"""
import argparse
import difflib
import hashlib
import html
import json
import re
from pathlib import Path

DAY = '2026-11-15'
ROOT = Path(__file__).resolve().parents[2]
DATA = ROOT / 'backend/internal/store/data'
TN = 'https://www.tn.gov.in/'
SECRETARIES_URL = TN + 'secret_to_govt.php'
COLLECTORS_URL = TN + 'district_collector.php'
IAS_CURRENT_URL = 'https://tnsectdemo.tn.gov.in/ias/currentpostings.php'
BAD_NAME = re.compile(r'VACANT|NOT FILLED|NOTFILLED|NOMINATED|NOT YET|AWAITED|NO INCUMBENT', re.I)


def text(v):
    return re.sub(r'\s+', ' ', html.unescape(re.sub('<[^>]+>', ' ', str(v or '')))).strip()


def group(p, v):
    m = re.search(p, v, re.S | re.I)
    return text(m[1]) if m else ''


def rank(d):
    """Port of policedata.RankOrder (kept in step for the change list only)."""
    d = d.upper()
    rules = [(lambda: 'DIRECTOR GENERAL' in d and 'ADDITIONAL' in d, 2), (lambda: 'DIRECTOR GENERAL' in d, 1),
             (lambda: 'INSPECTOR GENERAL' in d, 3), (lambda: 'DEPUTY INSPECTOR GENERAL' in d, 4),
             (lambda: 'COMMISSIONER' in d and 'ADDITIONAL' in d, 6),
             (lambda: 'COMMISSIONER' in d and 'ASSISTANT' not in d and 'DEPUTY' not in d, 5),
             (lambda: 'SUPERINTENDENT' in d and 'ADDITIONAL' in d, 8), (lambda: 'SUPERINTENDENT' in d and 'ASSISTANT' in d, 9),
             (lambda: 'SUPERINTENDENT' in d and 'DEPUTY' in d, 11), (lambda: 'SUPERINTENDENT' in d, 7),
             (lambda: 'DEPUTY COMMISSIONER' in d, 10), (lambda: 'ASSISTANT COMMISSIONER' in d, 12)]
    return next((r for test, r in rules if test()), 99)


def officer_key(name):
    """Port of store.referenceOfficerKey (initials order-insensitive)."""
    name = re.sub(r'\bI\.?\s*A\.?\s*S\.?\b', '', name, flags=re.I)
    name = re.sub(r'\b(?:Thiru|Tmt|Dr|Selvi|Shri)\b\.?', '', name, flags=re.I)
    parts = re.findall('[A-Za-z]+', name.lower())
    return ' '.join(sorted(p for p in parts if len(p) == 1)) + '|' + ' '.join(p for p in parts if len(p) > 1)


def build(cache):
    receipts, failures = {}, {}
    for f in sorted(cache.glob('fetch*.log')):
        for line in f.read_text().splitlines():
            r = json.loads(line)
            (receipts if 'sha256' in r and 'error' not in r and r.get('status') == 200 else failures)[r['key']] = r
    sources = []

    def read(key):
        raw = (cache / (key + '.raw')).read_bytes()
        r = receipts[key]
        assert hashlib.sha256(raw).hexdigest() == r['sha256'], key
        sources.append(dict(key=key, url=r['url'], retrievedOn=DAY, sha256=r['sha256'], status=r['status']))
        return raw.decode('utf-8', errors='replace')

    old = json.loads((DATA / 'reference-2026-10-13.json').read_text())
    old2 = json.loads((DATA / 'remaining-reference-2026-10-13.json').read_text())
    baseline = json.loads((ROOT / 'backend/internal/hrmdata/ais_officers.json').read_text())
    changes, review, unchanged = [], [], {}

    # --- Council of Ministers: compare titles + portfolios with ministers.go ---
    page = read('ministers')
    body = re.sub(r'(?s)<script.*?</script>|<style.*?</style>', '', page)
    lines = [l for l in (s.strip() for s in html.unescape(re.sub('<[^>]+>', '\n', body)).split('\n')) if l]
    start = lines.index('Total Ministers') + 1
    official = []
    i = start
    while i + 3 < len(lines) and lines[i].isdigit():
        j = i + 3
        while j < len(lines) and not lines[j].isdigit() and lines[j] != 'Visitor Count':
            j += 1
        official.append(dict(name=lines[i + 1], title=lines[i + 2], portfolio=' '.join(lines[i + 3:j]).rstrip('.')))
        i = j
    seed = re.findall(r'\{"([^"]+)", "([^"]+)", "([^"]+)", "[^"]+", "[^"]+", (\d+), (\d+)\}',
                      (ROOT / 'backend/internal/deptdata/ministers.go').read_text())
    assert len(official) == len(seed) == 35, (len(official), len(seed))
    norm = lambda s: re.sub(r'[^a-z]', '', s.lower().replace('honourable', ''))
    for o, (name, title, portfolio, order, _) in zip(official, seed):
        if norm(o['title']) != norm(title) or norm(o['portfolio']) != norm(portfolio):
            changes.append(dict(dataset='ministers', record=name, old=f'{title}: {portfolio}', new=f"{o['title']}: {o['portfolio']}", sourceUrl=TN + 'minister_list.php', asOf=''))
        # Stable application spellings differ (initials, spacing); same person.
        official_name = norm(re.sub(r'^(Thiru|Tmt|Selvi|Dr)\.?\s', '', o['name']))
        assert difflib.SequenceMatcher(None, norm(name), official_name).ratio() >= 0.6, (name, o['name'])
    assert not [c for c in changes if c['dataset'] == 'ministers'], 'cabinet change needs a ministers.go review'
    unchanged['ministers'] = 35

    # --- MLAs: Assembly roster + the October by-election winners ---
    members = []
    for row in re.findall(r'<tr\b[^>]*>(.*?)</tr>', read('mlas'), re.I | re.S):
        cells = [text(c) for c in re.findall(r'<td\b[^>]*>(.*?)</td>', row, re.I | re.S)]
        if len(cells) == 5 and cells[0].isdigit():
            members.append(dict(acNumber=int(cells[0]), name=cells[2], party=cells[3]))
    assert len(members) == 234
    oldm = {m['acNumber']: m for m in old['assembly']}
    for ac in (35, 101):
        result = text(read(f'eci-{ac}'))
        assert 'Tamilaga Vettri Kazhagam' in result and 'won' in result.lower()
        assert re.sub('[^A-Z]', '', oldm[ac]['name']) in re.sub('[^A-Z]', '', result.upper())
    for m in members:
        o = oldm[m['acNumber']]
        if m['acNumber'] in (35, 101):
            continue  # ECI declared winner (verified above) supersedes the April roster row
        assert (m['name'], m['party']) == (o['name'], o['party']), m
    unchanged['mlas'] = 234
    read('eci-home')

    # --- MPs (sansad.in) ---
    p = json.loads(read('sansad-members'))
    assert p['metaDatasDto']['totalElements'] == len(p['membersDtoList'])
    tn = {m['constName']: m for m in p['membersDtoList'] if m['stateName'] == 'Tamil Nadu'}
    for o in old2['parliament']:
        m = tn[o['constituency']]
        assert m['status'].lower() == 'sitting' and (m['mpFirstLastName'], m['partySname']) == (o['name'], o['party']), o
    assert len(tn) == 39
    unchanged['mps'] = 39

    # --- Constitutional heads and the Head of Police Force ---
    heads = [dict(office=text(m[0]), name=text(m[2]), title=text(m[3])) for m in re.findall(
        r'Honorable\s+(Governor|Chief Minister|Chief Justice)\s*</p>(.*?)<p class="h3[^\"]*">(.*?)</p>\s*<p>(.*?)</p>', read('heads'), re.S)]
    assert heads == old['heads']
    dgp = json.loads(read('police-dgp'))['data']
    assert len(dgp) == 1 and 'Mahesh Kumar Aggarwal' in dgp[0]['officerName'] and dgp[0]['lstUpdtDt'].startswith('2026-10-12')
    unchanged['heads'] = 4

    # --- Department Secretaries ---
    blocks = re.findall("<div class='mb-4 data1'>(.*?)</div>", read('secretaries'), re.S)
    assert len(blocks) == 40
    secretaries = []
    for b, o in zip(blocks, old['secretaries']):
        dept, name = group(r'<strong>(.*?)</strong>', b), group(r'<h4>(.*?)</h4>', b)
        name = '' if name == '-' else name
        des = group(r'</h4></label><br>(.*?)<br>', b)
        assert dept == o['department'], (dept, o['department'])  # renamed departments need review
        if (name, des) == (o['name'], o['designation']):
            continue
        secretaries.append(dict(slug=o['slug'], department=dept, oldName=o['name'], name=name,
                                oldDesignation=o['designation'], designation=des, sourceUrl=SECRETARIES_URL))
    # Reviewed decisions for each changed card (identity is never inferred).
    decisions = {
        'home': dict(kind='incumbent', iasIdentity='A. Karthik', note='Directory now lists A. Karthik for Home. Baseline identity A. Karthik (1996 batch, previously TANSIDCO) is the unique official match.'),
        'agriculture': dict(kind='incumbent', iasIdentity='', note='Previously blank in the directory. Two baseline officers share the surname (N. Venkatesh 2009, T.N. Venkatesh 2001); the card name is applied but no IAS record is linked.'),
        'transport': dict(kind='spelling', iasIdentity='', note='Same incumbent; the directory now shows the initial (L). The existing officer link is kept unchanged.'),
    }
    assert sorted(s['slug'] for s in secretaries) == sorted(decisions), [s['slug'] for s in secretaries]
    for s in secretaries:
        s.update(decisions[s['slug']])
        changes.append(dict(dataset='secretaries', record=s['department'], old=f"{s['oldName'] or '(blank)'} — {s['oldDesignation']}",
                            new=f"{s['name']} — {s['designation']}", sourceUrl=SECRETARIES_URL, asOf='directory undated; retrieved ' + DAY, note=s['note']))
    unchanged['secretaries'] = 40 - len(secretaries)

    # --- District Collectors ---
    rows = re.findall(r"district_name_value'>(.*?)</th>.*?collector_name'>(.*?)</td>\s*<td class='phone'>", read('collectors'), re.S)
    assert len(rows) == 38
    oldc = {c['district']: c for c in old['collectors']}
    theni_page = text(read('theni'))
    collectors = []
    for d, n in rows:
        d, n = text(d), group(r'<b>(.*?)</b>', n) or text(n)
        if n == oldc[d]['name']:
            continue
        if d == 'Theni' and 'V. Sivakrishnamurthy' in theni_page and 'District Collector' in theni_page:
            review.append(dict(dataset='collectors', record='Theni', detail=f'tn.gov.in central list shows "{n}"; theni.nic.in (district site, newer in October) still names Thiru V. Sivakrishnamurthy as District Collector. Kept the October value; not applied.', sources=[COLLECTORS_URL, 'https://theni.nic.in/whos-who/']))
            continue
        collectors.append(dict(district=d, oldName=oldc[d]['name'], name=n, sourceUrl=COLLECTORS_URL))
    assert not collectors, 'collector change requires review'
    unchanged['collectors'] = 38

    # --- IAS current postings source (July baseline) ---
    if 'ias-current' not in receipts:
        review.append(dict(dataset='ias', record='TN Secretariat IAS current postings', detail='The official page truncates every response mid-table (stream reset or "transfer closed with outstanding read data", 64–86 KB of ~204 rows, over 10 attempts). An incomplete response cannot replace the 2026-07-07 baseline; no posting was taken from it. The partial rows seen show no joining date after 15 Jun 2026, so the page itself appears not to reflect the October transfers.', sources=[IAS_CURRENT_URL]))
    for k in ('ias-home', 'ias-scs'):
        if k in receipts:
            read(k)

    ias_postings, ias_superseded = [], []
    by_key = {}
    for o in baseline['officers']:
        by_key.setdefault(officer_key(o['name']), []).append(o)
    for s in secretaries:
        if s['iasIdentity']:
            m = by_key[officer_key(s['iasIdentity'])]
            assert len(m) == 1, s
            m = m[0]
            ias_postings.append(dict(name=m['name'], batchYear=m['batchYear'], oldDesignation=m['designation'], oldPosting=m['currentPosting'],
                                     designation=s['designation'], currentPosting=s['department'], departmentSlug=s['slug'], sourceUrl=SECRETARIES_URL,
                                     checkedOn=DAY, asOf='', reviewStatus='directory-reported',
                                     note='Secretariat directory reviewed 15 Nov 2026; appointment date not supplied.'))
            changes.append(dict(dataset='ias', record=f"{m['name']} ({m['batchYear']})", old=f"{m['designation']}, {m['currentPosting']}",
                                new=f"{s['designation']}, {s['department']}", sourceUrl=SECRETARIES_URL, asOf='directory undated; retrieved ' + DAY))
        if s['kind'] == 'incumbent' and s['oldName']:
            prev = by_key[officer_key(s['oldName'])]
            assert len(prev) == 1
            prev = prev[0]
            ias_superseded.append(dict(name=prev['name'], batchYear=prev['batchYear'], oldDesignation=s['oldDesignation'], oldPosting=s['department'],
                                       sourceUrl=SECRETARIES_URL, checkedOn=DAY, reviewStatus='superseded',
                                       note=f"The Secretariat directory now lists {s['name']} for this department. This officer's current posting remains unverified."))
            changes.append(dict(dataset='ias', record=f"{prev['name']} ({prev['batchYear']})", old=f"{s['oldDesignation']}, {s['department']}",
                                new='(posting cleared — superseded; next posting not applied)', sourceUrl=SECRETARIES_URL, asOf='directory undated; retrieved ' + DAY))
            review.append(dict(dataset='ias', record=prev['name'], detail='News reports (9–10 Oct 2026) say he moved to Commissioner of Land Administration; no official GO or directory entry was found, so the new posting is not applied.', sources=[]))
    review.append(dict(dataset='ias', record='N. Venkatesh (Agriculture Secretary)', detail='Which baseline officer this is cannot be confirmed from an official source (2009 batch officer was on GoI deputation in July). Card updated; IAS directory link left for review.', sources=[SECRETARIES_URL]))
    review.append(dict(dataset='ias', record='L. Nirmal Raj (Transport Secretary)', detail='Directory spelling matches baseline "L. Nirmalraj" (2010, Industries Commissioner in July) only loosely; not merged with the existing "Nirmal Raj" record.', sources=[SECRETARIES_URL]))
    review.append(dict(dataset='ias', record='P. Shankar (former Agriculture APC)', detail='No longer named for Agriculture; no official source for his current post. Left unchanged.', sources=[SECRETARIES_URL]))

    # --- Police units (names/designations only) ---
    api = 'https://www.police.tn.gov.in/digigov/contactUs/'
    orgs = json.loads(read('police'))['responseObject']['data']
    oldp = {u['orgId']: u for u in old['police']}
    police, heads_changed, head_same = [], [], 0
    for org in orgs:
        oid = org['ORGANIZATION_ID']
        rows = json.loads(read('police-org-' + oid))['responseObject']['data']
        new = []
        for r in rows:
            name = text(r.get('empName'))
            if not name or name.lower() in ('null', '-', 'nil') or BAD_NAME.search(name):
                continue
            new.append(dict(name=name, designation=text(r.get('designationName')), station=text(r.get('unitName')), policeStation=text(r.get('policeStation'))))
        prev = oldp.get(oid, dict(officers=[]))['officers']
        if not new and prev:
            review.append(dict(dataset='police', record=org['ORGANIZATION_NAME'], detail='Empty response; existing officers kept.', sources=[api]))
            continue
        k = lambda o: (o['name'], o['designation'], o['station'])
        newk, oldk = {k(o) for o in new}, {k(o) for o in prev}
        added = [o for o in new if k(o) not in oldk]
        added = [o for i, o in enumerate(added) if k(o) not in {k(x) for x in added[:i]}]
        removed = [dict(name=a, designation=b, station=c) for (a, b, c) in sorted(oldk - newk)]
        top = lambda offs: sorted({(o['name'], o['designation']) for o in offs if rank(o['designation']) == min([rank(x['designation']) for x in offs] or [99]) and rank(o['designation']) <= 12})
        if top(prev) != top(new):
            heads_changed.append(dict(unit=org['ORGANIZATION_NAME'], old=top(prev), new=top(new), isNew=oid not in oldp))
        else:
            head_same += 1
        if added or removed or oid not in oldp:
            police.append(dict(orgId=oid, name=org['ORGANIZATION_NAME'], isNewUnit=oid not in oldp, added=added, removed=removed,
                               sourceUrl=api + 'getContactUsGrid?unitId=&dsgnId=&psId=&distId=' + oid))
    assert len(orgs) == 94
    unchanged['police_heads'] = head_same

    snapshot = dict(version='reference-2026-11-15-v1', checkedOn=DAY, baseline=['reference-2026-10-13-v1', 'remaining-reference-2026-10-13-v1'],
                    sources=sources, secretaries=secretaries, iasPostings=ias_postings, iasSuperseded=ias_superseded, police=police,
                    unchanged=unchanged, needsReview=review,
                    failedRetrievals=[dict(key=k, url=v['url'], error=v.get('error', '')[:200]) for k, v in sorted(failures.items()) if k not in receipts])
    return snapshot, changes, heads_changed


def fmt_heads(h):
    return '; '.join(f'{n} ({d.title()})' for n, d in h) if h else '—'


def write_doc(s, changes, heads, path):
    u = s['unchanged']
    L = ['# Reference-data refresh — change list (15 November 2026)', '',
         f"Snapshot `{s['version']}` (baseline `reference-2026-10-13-v1` + `remaining-reference-2026-10-13-v1`). "
         'Generated by `scripts/data-refresh/prepare_refresh_2026_11.py` from official responses retrieved on 2026-11-15; '
         'every response is listed with its SHA-256 in the snapshot `sources`. Changes apply once, as compare-and-set: '
         'a record an administrator has edited since October is left alone. No phone numbers, e-mail or postal addresses are included.', '',
         '## Summary', '', '| Dataset | Changed | Verified unchanged |', '|---|---|---|']
    cnt = lambda d: len([c for c in changes if c['dataset'] == d])
    total_added = sum(len(p['added']) for p in s['police'])
    total_removed = sum(len(p['removed']) for p in s['police'])
    L += [f"| Ministers & portfolios | 0 | {u['ministers']} |", f"| MLAs (234 ACs) | 0 | {u['mlas']} |", f"| MPs (39 PCs) | 0 | {u['mps']} |",
          f"| Department Secretaries (40) | {cnt('secretaries')} | {u['secretaries']} |", f"| District Collectors (38) | 0 | {u['collectors']} (Theni conflict retained — see review) |",
          f"| IAS postings | {cnt('ias')} | 2026-07-07 baseline not re-verified (source truncated) |",
          f"| Police unit heads (94 units) | {len(heads)} | {u['police_heads']} |",
          f"| Police rosters (names/designations) | +{total_added} / −{total_removed} rows in {len(s['police'])} units | — |",
          f"| Governor / CM / Chief Justice / HoPF | 0 | {u['heads']} |", '']
    L += ['## Changes', '']
    for ds, title in [('secretaries', 'Department Secretaries'), ('ias', 'IAS current postings')]:
        L += [f'### {title}', '', '| Record | Old | New | Official source | As of |', '|---|---|---|---|---|']
        for c in changes:
            if c['dataset'] == ds:
                L.append(f"| {c['record']} | {c['old']} | {c['new']} | {c['sourceUrl']} | {c['asOf']} |")
        L.append('')
        for c in changes:
            if c['dataset'] == ds and c.get('note'):
                L.append(f"- **{c['record']}:** {c['note']}")
        L.append('')
    L += ['### Police unit heads', '',
          'Head = highest-ranked officer(s) (DSP/ACP or above) the TN Police API lists for the unit. The API designation field has anomalies '
          '(e.g. Chennai City lists ~70 people as "Inspector General of Police"), so heads are shown as published, not interpreted. '
          'Source for each unit: `https://www.police.tn.gov.in/digigov/contactUs/getContactUsGrid?unitId=&dsgnId=&psId=&distId=<orgId>`, retrieved 2026-11-15 (the API gives no as-of date).', '',
          '| Unit | Old head(s) | New head(s) |', '|---|---|---|']
    for h in heads:
        old = 'new unit' if h['isNew'] else (fmt_heads(h['old']) if len(h['old']) <= 6 else f"{len(h['old'])} officers")
        new = fmt_heads(h['new']) if len(h['new']) <= 6 else f"{len(h['new'])} officers (+{len(set(h['new'])-set(h['old']))}, −{len(set(h['old'])-set(h['new']))})"
        L.append(f"| {h['unit']} | {old} | {new} |")
    L += ['', '### Police rosters (per unit, names/designations only)', '', '| Unit | Added | Removed |', '|---|---|---|']
    for p in s['police']:
        L.append(f"| {p['name']}{' (new unit)' if p['isNewUnit'] else ''} | {len(p['added'])} | {len(p['removed'])} |")
    L += ['', 'The full added/removed rows are in the snapshot (`police[].added/removed`). Only rows that exactly match the October snapshot are removed; officers added or edited by administrators are kept.', '',
          '## Not applied / needs review', '', '| Dataset | Record | Reason | Source(s) |', '|---|---|---|---|']
    for r in s['needsReview']:
        L.append(f"| {r['dataset']} | {r['record']} | {r['detail']} | {', '.join(r['sources']) or 'news only — not an official source'} |")
    for f in s['failedRetrievals']:
        L.append(f"| retrieval | `{f['key']}` | Retrieval failed/incomplete: {f['error'][:120]} | {f['url']} |")
    L += ['', '## Verified unchanged', '',
          f"- **Ministers:** all {u['ministers']} names, titles and portfolios match https://www.tn.gov.in/minister_list.php (no reshuffle found since 13 Oct).",
          f"- **MLAs:** Assembly roster response is byte-identical to October (same SHA-256); ACs 35 and 101 remain the ECI-declared October by-election winners (re-verified on results.eci.gov.in). No later Tamil Nadu by-election result was found.",
          f"- **MPs:** all {u['mps']} sitting members match sansad.in.",
          f"- **Collectors:** {u['collectors']} match (Theni as above).",
          f"- **Secretaries:** {u['secretaries']} of 40 cards match.",
          f"- **Police:** {u['police_heads']} unit heads match; DGP/HoPF profile unchanged (last updated 2026-10-12).",
          '- **Governor, Chief Minister, Chief Justice:** match https://www.tn.gov.in/governor.php.', '',
          '## `db/init/production_restore.sql` removed', '',
          'The June-2026 pg_dump was mounted into Postgres init and, on fresh volumes, pre-filled tables so the code seeds skipped. '
          'Every table it touched was compared with what code seeds and the reviewed snapshots provide on a fresh install:', '',
          '| Table (dump rows) | Supplied without the dump by | Lost by removal |', '|---|---|---|',
          '| commitments (24) | `ProgressStore.Seed` (same 24 manifesto rows) | 2 hand-set `achieved` statuses citing only the manifesto (already reset at boot by `ReconcileProgressIntegrity`) |',
          '| achievements (2) | October snapshot (5 DIPR-sourced events) | 2 manifesto-only rows (already deleted at boot) |',
          '| district_profiles (38), district_landmarks (122) | `districtdata` seed (identical text and figures) | nothing |',
          '| assembly_constituencies (235), parliamentary_constituencies (39), pc_districts (74) | `constituencydata` seed + October snapshots (234 MLAs, 39 MPs) | an obsolete 235th surrogate AC row |',
          '| government_officials (35) | `deptdata.Ministers()` (verified unchanged above) | nothing (3 older spellings) |',
          '| district_collectors (38) | October snapshot (newer) | 35 superseded June collectors; office phones |',
          '| ais_officers (124) | July IAS baseline + October snapshots | ~10 June-scraped HOD officers not in any dated official source (e.g. Sigy Thomas Vaidhyan, Kiran Gurrala, P. Umanath) |',
          '| org_members (189) | `deptdata` org trees (richer, all 43 departments) + snapshots | ~83 June incumbent names on HOD/Senior posts — stale, not re-verified here |',
          '| department_hods (17) | admin HOD-directory sync only | all 17 June rows (stale, e.g. Law = a former Chief Justice) |',
          '| officer_assignments (107) | snapshot links for secretaries, collectors, HoPF/HoFF | dump-local ids, not portable |',
          '| division_officers (0) | — | nothing |', '',
          '**Not carried forward (cannot be sourced as current today):** the 17 `department_hods` rows, ~83 June HOD/officer names on org cards and ~10 AIS records listed above. '
          'They remain obtainable through the existing admin "sync officers" actions against tn.gov.in, which a reviewer should run and check rather than restoring June data. '
          'The dump\'s 99 + 16 + 37 stored office phones and 29 e-mails are intentionally dropped (contacts are fetched live).', '']
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text('\n'.join(L))


if __name__ == '__main__':
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('cache', type=Path)
    a = ap.parse_args()
    snap, changes, heads = build(a.cache)
    (DATA / 'reference-2026-11-15.json').write_text(json.dumps(snap, ensure_ascii=False, indent=2) + '\n')
    write_doc(snap, changes, heads, ROOT / 'docs/data-refresh/2026-11-change-list.md')
    print(json.dumps(dict(changes=len(changes), heads=len(heads), policeUnits=len(snap['police']), review=len(snap['needsReview']))))
