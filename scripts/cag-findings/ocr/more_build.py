#!/usr/bin/env python3
"""Stage 2 of the OCR route for recommendations, conclusions and Overview findings.

Reads more-reads.json (written by more_pick.py), applies the reviewed corrections in
more-corrections.tsv, restores the rupee sign, runs the checks and merges the rows into
cag_audit_findings.json (reports marked "scanned": true).

Usage:  python3 -I more_build.py more-reads.json more-corrections.tsv department_sources.json cag_audit_findings.json [--dry]

more-corrections.tsv columns: report, kind, page, ocr, printed, note
  fix     `ocr` is replaced by `printed` in the pass A text of an item on that page (checked against
          the page image; the note says what the image shows)
  passb   pass B reads `printed` where pass A (and the image) read `ocr`: a pass B error, kept as an
          accepted difference
Every entry must be used.

Checks (the run stops on any failure; items that fail the Overview amount check are excluded and listed):
  - pass A and pass B agree on >= 98 % of the words and every remaining difference is an accepted one
  - >= 97 % of the words are on the cited page in pass B (lead-ins: that page or the one before), not
    counting differences a reviewed entry resolves
  - an Overview item's paragraph exists in the body and every rupee amount in it is printed on that paragraph's pages
    (SAME_FIGURE: printed there in another unit; EXCLUDE_WHY: why each failing item stays out)
  - every amount of crore / lakh carries the rupee sign (a quantity such as "3.44 lakh houses" is not money)
  - the department slugs are known and listed for the report in the registry
"""
import collections
import csv
import json
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from more_text import tokens, RUPEE_GLYPHS, NUMBER  # noqa: E402
from more_pick import compare  # noqa: E402

GLYPH_AMOUNT = re.compile(rf'(?<![\w₹.,])[{re.escape(RUPEE_GLYPHS)}]{{1,2}}\s?(?=({NUMBER})\s(?:crore|lakh)\b)')
# a bullet glyph or dash that tesseract keeps between the paragraphs of a multi-paragraph conclusion
MID_BULLET = re.compile(r'(?<=[.:;]) (?:e|•|-|—) (?=[A-Z])')
MONEY = re.compile(rf'₹({NUMBER}) (crore|lakh)\b')
BARE = re.compile(r'(\S+)\s(crore|lakh)\b(?:\s+([A-Za-z]+|\())?')
QUANTITY = {'cubic', 'metric', 'tonnes', 'mt', 'litres', 'units', 'households', 'inter', '(', 'out', 'houses', 'private',
            'computerised', 'records', 'persons', 'people', 'beneficiaries', 'students', 'trees', 'saplings', 'identified'}
# Overview items whose amount the referenced paragraph prints in another unit, checked on the page
# image: (report, first referenced paragraph, Overview amount) -> what the page prints. They are kept.
SAME_FIGURE = {('114335', '3.3.10.5', '1.03'): '102.70 lakh on PDF page 78'}

# Why each other failing Overview item stays out, read from the page images: (report, first paragraph).
EXCLUDE_WHY = {
    ('112857', '2.4.3.3'): 'printed only in Table 2.1 (PDF page 29), outside paragraph 2.4.3.3, where it is the unprinted sum '
                           '1,379.00 + 2.41 + 69.61 crore (a row cannot cite a table page without mislabelling it as the paragraph)',
    ('112857', '2.6.3'): 'not printed; it is the sum of the illustrative cases, penalties included (PDF pages 58-59)',
    ('112857', '3.4.1'): 'not printed; 27.67 lakh (3.4.1) + 39.66 lakh (3.4.2)',
    ('112857', '5.4.4.4'): 'not printed; Table 5.7 (328.62 crore) + Table 5.8 (220.33 crore)',
    ('117578', '2.4.2.2'): 'not printed; the sum of the four short collections of item (f) (7.78 crore, 2.44 crore, 58.70 lakh, 1.28 crore)',
    ('117578', '2.7'): 'not printed; 6.31 crore (Table 2.6) + 12.34 lakh',
    ('117578', '3.4'): 'not printed; 94.80 lakh + 25.27 lakh',
    ('117578', '3.5'): 'not printed; 40.58 lakh + 68.09 lakh',
    ('114335', '2.4.3.5'): 'not printed; 4.11 crore + 98.26 crore',
    ('114335', '2.5.5'): 'not printed; the sum of tax and penalty of the three cases',
    ('114335', '2.5.6'): 'not printed; the sum of the claims of items (i) to (iv)',
    ('114335', '4.4.1'): 'not printed; 70.70 + 13.36 + 3.72 + 16.51 lakh across 4.4.1, 4.4.2 and 4.4.5',
    ('114335', '4.4.3'): 'not printed and not reconcilable: 4.4.3 and 4.4.4 print 76.66 + 19.65 = 96.31 lakh, Table 4.3 prints 1.07 crore',
}

FIELDS = ['kind', 'para', 'title', 'section', 'chapter', 'departmentSlugs', 'pdfPage', 'pdfPageEnd', 'summary',
          'amountsCr', 'refParas', 'refPdfPage']


def amounts_cr(text):
    return [round(float(n.replace(',', '')) / (100 if u == 'lakh' else 1), 4) for n, u in MONEY.findall(text)]


def main():
    reads = json.load(open(sys.argv[1], encoding='utf-8'))
    corr = [r for r in csv.reader(Path(sys.argv[2]).read_text(encoding='utf-8').splitlines(), delimiter='\t')
            if r and not r[0].startswith('#')]
    reg = json.load(open(sys.argv[3], encoding='utf-8'))
    out_path = sys.argv[4]
    dry = '--dry' in sys.argv
    meta = {r['id']: r for r in reg['auditReports']}
    known = {d['slug'] for d in reg['departments']}
    used = collections.Counter()
    problems, excluded, rows = [], [], collections.defaultdict(list)
    for n, o in enumerate(reads):
        rid, page = o['report'], o['pdfPage']
        tag = f'{rid} {o["kind"]} p{page} {o["section"]} {o["para"]}'
        text, accepted = o['a'], set()
        for k, (crid, ckind, cpage, ocr, printed, *_) in enumerate(corr):
            if crid != rid or not (page <= int(cpage) <= (o['pdfPageEnd'] or page)):
                continue
            if ckind == 'fix' and ocr in text:
                text = text.replace(ocr, printed)
                used[k] += 1
            elif ckind == 'passb' and any(ocr in d['a'] and printed in d['b'] for d in o['diffs']):
                accepted.add((ocr, printed))
                used[k] += 1
        text = MID_BULLET.sub(' ', GLYPH_AMOUNT.sub('₹', text))
        # pass A against pass B
        score, diffs = compare(tokens(text), o['b'].split())
        left = [d for d in diffs if not (len(d['a']) == 1 and len(d['b']) == 1 and (d['a'][0], d['b'][0]) in accepted)]
        score += (len(diffs) - len(left)) / max(len(tokens(text)), 1)
        if score < 0.98 or left:
            problems.append(f'{tag}: pass A and B differ after corrections: {score:.3f} {left}')
        # the page share was measured before the corrections: a reviewed misread does not count against it
        resolved = max(len(o['diffs']) - len(left), 0) / max(len(tokens(text)), 1)
        if o['pageShare'] + resolved < 0.97 or o['leadShare'] < 0.97:
            problems.append(f'{tag}: words not on the cited page: {o["pageShare"]} / lead {o["leadShare"]}')
        for m in BARE.finditer(text):
            if m.group(1).startswith('₹') or (m.group(3) or '').lower() in QUANTITY:
                continue
            problems.append(f'{tag}: amount without a rupee sign: {m.group(0)!r}')
        if o['kind'] == 'overview':
            if not o['refs'] or any(not r['page'] for r in o['refInfo']):
                problems.append(f'{tag}: paragraph reference {o["refs"]} not found in the body')
                continue
            if not o['refAmountsOnPage'] and not all((rid, o['refs'][0], a) in SAME_FIGURE for a in o['refAmountsMissing']):
                why = EXCLUDE_WHY.get((rid, o['refs'][0]))
                if not why:
                    problems.append(f'{tag}: amount(s) {o["refAmountsMissing"]} not on the referenced paragraph(s), not reviewed')
                excluded.append(f'{rid} overview item on page {page} ({o["section"]}, paragraph {o["refs"][0]}): amount(s) '
                                f'{o["refAmountsMissing"]} are not printed on the referenced paragraph(s): {why}')
                continue
        elif o['refs'] and any(not r['page'] for r in o['refInfo']):
            problems.append(f'{tag}: paragraph reference {o["refs"]} not found in the body')
        for s in o['slugs']:
            if s not in known:
                problems.append(f'{tag}: unknown department {s}')
            if s not in meta[rid]['departmentSlugs']:
                problems.append(f'{tag}: {s} is not one of the registry slugs of report {rid}')
        if not o['slugs']:
            problems.append(f'{tag}: no department')
        row = {'kind': o['kind'], 'para': o['refs'][0] if o['kind'] == 'overview' else o['para'], 'title': o['lead'],
               'section': o['section'], 'chapter': o['chapter'], 'departmentSlugs': o['slugs'], 'pdfPage': page,
               'pdfPageEnd': o['pdfPageEnd'], 'summary': text, 'amountsCr': amounts_cr(text),
               'refParas': o['refs'], 'refPdfPage': o['refInfo'][0]['page'] if o['refInfo'] else 0}
        rows[rid].append((n, {k: row[k] for k in FIELDS if row[k] not in ('', None, [], 0) or k == 'amountsCr'}))
    for k, r in enumerate(corr):
        if not used[k]:
            problems.append(f'correction not used: {r}')
    doc = json.load(open(out_path, encoding='utf-8'))
    by_id = {r['reportId']: r for r in doc['reports']}
    for rid, items in rows.items():
        rep = by_id.get(rid)
        if rep is None:
            rep = {'reportId': rid, 'scanned': True, 'findings': []}
            doc['reports'].append(rep)
            by_id[rid] = rep
        if not rep.get('scanned'):
            problems.append(f'{rid}: not a scanned report')
        rep['findings'] = [f for f in rep['findings'] if f.get('kind', 'paragraph') == 'paragraph']
        rep['findings'] += [f for _, f in sorted(items, key=lambda p: (p[1]['pdfPage'], p[0]))]
    for line in excluded:
        print('EXCLUDED ' + line, file=sys.stderr)
    cnt = collections.defaultdict(collections.Counter)
    for rid, items in rows.items():
        for _, f in items:
            cnt[rid][f['kind']] += 1
    tot = collections.Counter()
    for rid in rows:
        tot.update(cnt[rid])
        print(f'  {rid:7} rec {cnt[rid]["recommendation"]:3} conc {cnt[rid]["conclusion"]:3} ovw {cnt[rid]["overview"]:3}', file=sys.stderr)
    print(f'  total   rec {tot["recommendation"]:3} conc {tot["conclusion"]:3} ovw {tot["overview"]:3}; excluded {len(excluded)}', file=sys.stderr)
    if problems:
        print('PROBLEMS:', file=sys.stderr)
        for p in problems:
            print('  ' + p, file=sys.stderr)
        sys.exit(1)
    if not dry:
        with open(out_path, 'w', encoding='utf-8') as fh:
            json.dump(doc, fh, ensure_ascii=False, indent=1)
            fh.write('\n')


if __name__ == '__main__':
    main()
