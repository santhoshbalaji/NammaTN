"""Parse TN demand books (English spans only, Tamil font dropped).

Usage: python -I parse_demands.py --year 2026-27 <dbooks_dir> <out_json>
Outputs per demand: gross box (voted/charged x rev/cap/loan/total), net
expenditure by major head in the year's columns (keyed as in
../budget-rollover/years.json), and head-of-department units. Stops unless
each book's printed column headings are the ones years.json lists, in order.
"""
import argparse, json, os, re, sys
import pymupdf as fitz

sys.path.append(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'budget-rollover'))
import budgetyears

# Words a column heading is made of (plus any other word of the year's headings);
# anything else on the heading lines is ignored.
STAGE_WORDS = {'Accounts', 'Actuals', 'Revised', 'Interim', 'Budget', 'Estimate'}

NUM = r'(?:-?\d[\d,]*|\.\.\.)'


def amt(tok):
    if tok == '...':
        return 0.0
    return int(tok.replace(',', '')) / 10000.0  # Rs thousand -> Rs crore


def page_rows(page):
    spans = []
    for b in page.get_text('dict')['blocks']:
        for l in b.get('lines', []):
            for s in l['spans']:
                if s['font'].startswith('TAU') or not s['text'].strip():
                    continue
                x0, y0, x1, y1 = s['bbox']
                spans.append(((y0 + y1) / 2, x0, s['text'].strip()))
    spans.sort()
    rows, cur, cy = [], [], None
    for y, x, t in spans:
        if cy is None or abs(y - cy) > 3:
            if cur:
                rows.append(cur)
            cur, cy = [], y
        cur.append((x, t))
    if cur:
        rows.append(cur)
    return [' '.join(t for x, t in sorted(r)) for r in rows]


def printed_headers(page, vocabulary=STAGE_WORDS):
    """The Net Expenditure table's column headings, left to right, each read top to bottom."""
    words = page.get_text('words')  # x0, y0, x1, y1, text, ...
    title = [w for w in words if w[4] == 'Expenditure'
             and any(v[4] == 'Net' and abs(v[1] - w[1]) < 3 and v[0] < w[0] for v in words)]
    if not title:
        return []
    top = title[0][3] - 2
    first_row = min((w[1] for w in words if w[1] > top and re.fullmatch(r'\d{4}', w[4])), default=top + 80)
    region = [w for w in words if top < w[1] < first_row - 2]
    years = sorted((w for w in region if re.fullmatch(r'20\d\d-20\d\d', w[4])), key=lambda w: w[0])
    if not years:
        return []
    centres = [(w[0] + w[2]) / 2 for w in years]
    cells = [[] for _ in years]
    for w in region:
        if w[4] in vocabulary:
            c = (w[0] + w[2]) / 2
            cells[min(range(len(centres)), key=lambda i: abs(centres[i] - c))].append((round(w[1]), w[0], w[4]))
    return [' '.join([y[4]] + [t for _, _, t in sorted(cell)]) for y, cell in zip(years, cells)]


def check_headers(page, columns, where):
    want = [c['header'] for c in columns]
    got = printed_headers(page, STAGE_WORDS.union(*(h.split()[1:] for h in want)))
    if got != want:
        raise SystemExit(f'{where}: the Net Expenditure columns are not the ones in years.json\n'
                         f'  printed:  {got}\n  expected: {want}')


def parse(path, no, cfg):
    columns = cfg['columns']
    keys = [c['key'] for c in columns]
    head_row = re.compile(r'^(\d{4})\s+(.*?)' + rf'\s+({NUM})' * len(keys) + '$')
    skip = re.compile(r'^(DEMAND|' + re.escape(cfg['pageHeading']) + r'|Rupees|Head of Department|Revenue|Page No)')
    checked = False
    doc = fitz.open(path)
    lines = []
    for i in range(min(len(doc), 20)):
        for r in page_rows(doc[i]):
            lines.append((i + 1, r))
    out = {'demandNo': no, 'title': '', 'gross': {}, 'net': {}, 'netHeads': [], 'units': [], 'grossPage': None}
    for _, r in lines:
        m = re.match(r'^DEMAND\s+(\d+)\s+(.+)$', r) or (re.match(r'^(DEBT CHARGES|PUBLIC DEBT.*)$', r, re.I) and re.match(r'^()(.+)$', r))
        if m and not out['title']:
            out['title'] = m.group(2).strip()
    # A) gross box: the first box; rows of exactly 4 numbers followed by Voted/Charged label row
    state = None
    for idx, (pg, r) in enumerate(lines):
        if 'ESTIMATE OF THE AMOUNTS REQUIRED' in r:
            state = 'box'
            continue
        if state == 'box':
            m = re.fullmatch(rf'({NUM})\s+({NUM})\s+({NUM})\s+({NUM})', r)
            if m:
                nxt = ' '.join(x for _, x in lines[idx + 1: idx + 3])
                kind = 'voted' if 'Voted' in nxt and ('Charged' not in nxt or nxt.index('Voted') < nxt.index('Charged')) else 'charged'
                vals = [amt(g) for g in m.groups()]
                out['gross'][kind] = dict(zip(['revenue', 'capital', 'loan', 'total'], vals))
                out['grossPage'] = pg
            if 'Net Expenditure' in r:
                check_headers(doc[pg - 1], columns, f'{path} p. {pg}')
                checked = True
                state = 'net'
                continue
        if state == 'net':
            m = head_row.match(r)
            if m:
                out['netHeads'].append({'majorHead': m.group(1), 'name': m.group(2).strip(),
                                        **{k: amt(m.group(i)) for i, k in enumerate(keys, 3)}})
            elif out['netHeads'] and re.fullmatch(r'[A-Z][A-Z ,&\-()./]+', r) and len(out['netHeads'][-1]['name']) < 120:
                out['netHeads'][-1]['name'] += ' ' + r.strip()
            if 'Head of Department' in r:
                state = 'hod'
                continue
        if state == 'hod':
            if r.startswith('TOTAL'):
                state = 'done'
                break
            m = re.match(r'^(\d+)\s+(\d{3})\s+(\d{2})\b\s*(.*)$', r)
            rest = r
            if m:
                out['units'].append({'code': f'{m.group(2)} {m.group(3)}', 'name': '', 'voted': None, 'charged': None, 'pages': ''})
                rest = m.group(4)
            if not out['units']:
                continue
            u = out['units'][-1]
            pm = re.search(r'(\d+-\d+)\s*$', rest)
            if pm:
                u['pages'] = pm.group(1)
                rest = rest[:pm.start()].strip()
            am = re.search(rf'\b(Voted|Charged)\s+({NUM})\s+({NUM})\s+({NUM})\s+({NUM})\s*$', rest)
            if am:
                kind = am.group(1).lower()
                vals = [amt(am.group(i)) for i in range(2, 6)]
                gk = out['gross'].get(kind, {}).get('total')
                if u[kind] is not None or (len(out['units']) > 1 and gk is not None and abs(vals[3] - gk) < 1e-6 and not m):
                    state = 'done'
                    break
                u[kind] = dict(zip(['revenue', 'capital', 'loan', 'total'], [amt(am.group(i)) for i in range(2, 6)]))
                rest = rest[:am.start()].strip()
            if rest and re.search(r'[A-Za-z]{2}', rest) and not skip.match(rest):
                u['name'] = (u['name'] + ' ' + rest).strip()
    if not checked:
        raise SystemExit(f'{path}: no Net Expenditure table found')
    for k in keys:
        out['net'][k] = round(sum(h[k] for h in out['netHeads']), 4)
    g = out['gross']
    out['grossTotal'] = round(sum(v['total'] for v in g.values()), 4)
    ut = sum((u['voted'] or {}).get('total', 0) + (u['charged'] or {}).get('total', 0) for u in out['units'])
    out['unitsReconcile'] = abs(ut - out['grossTotal']) < 0.01
    return out


if __name__ == '__main__':
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument('--year', required=True)
    ap.add_argument('dbooks_dir', help='holds d1.pdf ... d57.pdf')
    ap.add_argument('out_json', help='intermediate file for build_budgetdata.py')
    args = ap.parse_args()
    try:
        cfg = budgetyears.load(args.year, 'demand-books')
    except budgetyears.YearError as e:
        sys.exit(str(e))
    res = [parse(f'{args.dbooks_dir}/d{n}.pdf', n, cfg) for n in range(1, 58)]
    json.dump(res, open(args.out_json, 'w'), indent=1, ensure_ascii=False)
    headline = cfg['columns'][-1]['key']
    for r in res:
        print(r['demandNo'], r['title'][:40], r['grossTotal'], r['net'][headline], len(r['netHeads']), len(r['units']), 'OK' if r['unitsReconcile'] else 'UNITS-MISMATCH')
