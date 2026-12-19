#!/usr/bin/env python3
"""Read CAG Finance Accounts Vol II, Appendix V(A) — central releases per
Government of India scheme — from `pdftotext -bbox` output.

The appendix pages are rotated, so the text layer's x is the row and y is the
column. Each page prints a "1 2 … 15" column-number row; every word is put in
the column whose number sits nearest it. A scheme block starts at its Sl.No
(column 1); the GoI release (column 8 for the year, column 12 for the year
before) is printed once per block. Totals are checked against the printed
section and grand totals and the script exits non-zero on any mismatch.

Each block is named and given its department from scheme_map.json (hand-read
from the PDF). The receipts from Statements 2 and 3 of Volume I are hand-read
and checked here: the parts add up to the printed totals.

Usage: pdftotext -bbox -f 512 -l 539 <Vol II pdf> va.html
       python3 -I parse_appendix_va.py va.html scheme_map.json <out.json>
"""
import json, re, sys
from collections import defaultdict

WORD = re.compile(r'xMin="([\d.]+)" yMin="([\d.]+)" xMax="([\d.]+)" yMax="([\d.]+)">([^<]*)<')
NUM = re.compile(r'^\d+(?:\.\d{1,2})?\*?$')  # * = not reflected in PFMS (footnote)
SECTIONS = ['I(a)', 'I(b)', 'II', 'III']
FIRST_PAGE = 512  # PDF page of the first appendix page passed to pdftotext
VOL2_URL = ('https://d1jmc0u14z2tmp.cloudfront.net/uploads/state_accounts_report/'
            'account-report-Finnace-Accounts-VOL-II-2024-25-069985791c52995-23338048.pdf')
VOL1_URL = ('https://d1jmc0u14z2tmp.cloudfront.net/uploads/state_accounts_report/'
            'account-report-Finance-Accounts-VOL-I-2024-25-069985766ce7b13-16162327.pdf')
# Finance Accounts 2024-25 Vol I, ₹ crore, [2024-25, 2023-24]. Statement 2
# (PDF p. 24): share of Union taxes and grants from the Centre. Statement 3
# (PDF pp. 34-35): the grant groups, net of refunds — their totals print in a
# broken font, so they are the sums of the lines, checked against Statement 2.
RECEIPTS = {
    'taxShare': [52491.88, 46072.28],
    'grants': [16509.38, 25342.16],
    'css': [10422.79, 13971.64],
    'financeCommission': [5198.01, 6250.76],
    'otherTransfers': [888.58, 5119.76],
    'gstCompensation': [0.0, 4574.20],
}
# Release totals as printed (₹ lakh). (I)(a) is printed in a broken font, so it
# is (I) less (I)(b); the grand total checks the lot.
TOTALS = {'I(b)': 20752.30, 'II': 471155.73, 'III': 88598.19}
TOTAL_I = 1043420.32
GRAND = 1603174.24
PREV_TOTALS = {'I(b)': 19262.94, 'II': 625076.34, 'III': 54412.44}
PREV_GRAND = 1849822.13


def words(page):
    out = []
    for a, b, c, d, t in WORD.findall(page):
        t = t.replace('&amp;', '&').replace('&quot;', '"').replace('&#39;', "'")
        out.append({'row': (float(a) + float(c)) / 2, 'col_y': (float(b) + float(d)) / 2, 't': t})
    return out


def anchors(ws):
    digits = [w for w in ws if re.fullmatch(r'\d{1,2}', w['t'])]
    for seed in digits:
        if seed['t'] != '1':
            continue
        near = [w for w in digits if abs(w['row'] - seed['row']) < 3]
        nums = sorted(near, key=lambda w: -w['col_y'])
        if [w['t'] for w in nums] == [str(i) for i in range(1, 16)]:
            return max(w['row'] for w in nums), [w['col_y'] for w in nums]
    raise SystemExit('no column header on a page')


def column(y, anc):
    return min(range(15), key=lambda i: abs(anc[i] - y)) + 1


def main(src, map_path, dst):
    names = json.load(open(map_path, encoding='utf-8'))
    pages = open(src, encoding='utf-8').read().split('<page ')[1:]
    blocks, section_i, last_sl = [], 0, 0
    for pno, page in enumerate(pages):
        ws = words(page)
        head_row, anc = anchors(ws)
        body = [w for w in ws if w['row'] > head_row + 3]
        # "Total (I)(a)", "Grand Total …" — not "Total Sanitation Campaign" in a name
        total_rows = sorted({round(w['row']) for i, w in enumerate(body) if w['t'] == 'Total'
                             and i + 1 < len(body) and body[i + 1]['t'].startswith('(')})
        stop = total_rows[0] - 2 if total_rows else 1e9
        sls = []
        for w in body:
            if w['row'] < stop and column(w['col_y'], anc) == 1 and re.fullmatch(r'\d{1,3}', w['t']) \
                    and abs(w['col_y'] - anc[0]) < 15:
                sls.append(w)
        sls.sort(key=lambda w: w['row'])
        page_blocks = []
        for w in sls:
            n = int(w['t'])
            if n <= last_sl and n == 1:
                section_i += 1
            elif n != last_sl + 1:
                raise SystemExit(f'page {pno}: Sl.No {n} after {last_sl}')
            last_sl = n
            b = {'section': SECTIONS[section_i], 'sl': n, 'row': w['row'], 'pdfPage': FIRST_PAGE + pno, 'c8': [], 'c12': []}
            blocks.append(b); page_blocks.append(b)
        if not page_blocks and not blocks:
            continue
        for w in body:
            if w['row'] >= stop:
                continue
            c = column(w['col_y'], anc)
            # nearest block on this page; before the first one, the block carried over
            cands = page_blocks or [blocks[-1]]
            if page_blocks and w['row'] < page_blocks[0]['row'] - 30 and len(blocks) > len(page_blocks):
                prev = blocks[len(blocks) - len(page_blocks) - 1]
                # text above the first Sl.No that is far from it belongs to the carried-over block
                b = prev if c >= 4 else page_blocks[0]
            else:
                b = min(cands, key=lambda bl: abs(bl['row'] - w['row'])) if page_blocks else cands[0]
            if c == 8 and NUM.match(w['t']):
                b['c8'].append(float(w['t'].rstrip('*')))
                b['notInPfms'] = w['t'].endswith('*')
            elif c == 12 and NUM.match(w['t']):
                b['c12'].append(float(w['t'].rstrip('*')))
    out, sums, prev_sums = [], defaultdict(float), defaultdict(float)
    for b in blocks:
        if len(b['c8']) > 1 or len(b['c12']) > 1:
            raise SystemExit(f"{b['section']} {b['sl']}: several releases {b['c8']} {b['c12']}")
        rel = b['c8'][0] if b['c8'] else 0.0
        prev = b['c12'][0] if b['c12'] else 0.0
        sums[b['section']] += rel; prev_sums[b['section']] += prev
        key = f"{b['section']}-{b['sl']}"
        if key not in names:
            raise SystemExit(f'{key} is not in the scheme map')
        name, slug, short = names[key]
        out.append({'section': b['section'], 'sl': b['sl'], 'name': name, 'shortName': short, 'departmentSlug': slug,
                    'pdfPage': b['pdfPage'], 'releaseLakh': rel, 'releasePrevLakh': prev,
                    'notInPfms': b.get('notInPfms', False)})
    ok = True
    for s, want in TOTALS.items():
        if abs(sums[s] - want) > 0.05:
            print(f'{s}: release {sums[s]:.2f} ≠ printed {want}', file=sys.stderr); ok = False
        if abs(prev_sums[s] - PREV_TOTALS[s]) > 0.05:
            print(f'{s}: previous release {prev_sums[s]:.2f} ≠ printed {PREV_TOTALS[s]}', file=sys.stderr); ok = False
    if abs(sums['I(a)'] - (TOTAL_I - TOTALS['I(b)'])) > 0.05:
        print(f"I(a): release {sums['I(a)']:.2f} ≠ {TOTAL_I - TOTALS['I(b)']:.2f}", file=sys.stderr); ok = False
    g, pg = sum(sums.values()), sum(prev_sums.values())
    print(f'grand {g:.2f} (printed {GRAND}); previous {pg:.2f} (printed {PREV_GRAND}); {len(out)} schemes', file=sys.stderr)
    if abs(g - GRAND) > 0.05 or abs(pg - PREV_GRAND) > 0.05:
        ok = False
    if not ok:
        raise SystemExit(1)
    check_receipts()
    doc = {
        'year': '2024-25', 'prevYear': '2023-24',
        'releasesUrl': VOL2_URL, 'receiptsUrl': VOL1_URL,
        'statement2Page': 24, 'statement3Page': 34,
        'receipts': RECEIPTS,
        'releaseTotalLakh': GRAND, 'releasePrevTotalLakh': PREV_GRAND,
        'schemes': out,
    }
    with open(dst, 'w', encoding='utf-8') as f:
        json.dump(doc, f, ensure_ascii=False, indent=1)
        f.write('\n')


def check_receipts():
    r = RECEIPTS
    for i in (0, 1):
        parts = r['css'][i] + r['financeCommission'][i] + r['otherTransfers'][i]
        if abs(parts - r['grants'][i]) > 0.005:
            raise SystemExit(f'receipts: grant parts {parts:.2f} ≠ printed {r["grants"][i]}')


if __name__ == '__main__':
    main(*sys.argv[1:4])
