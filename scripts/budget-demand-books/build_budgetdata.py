"""Turn parse_demands.py's output into the embedded demand-books dataset.

Usage: python3 -I build_budgetdata.py --year 2026-27 <parsed.json> [<out.json or dir>]
Writes demand_books_<yyyy>_<yy>.json, by default into backend/internal/budgetdata.
"""
import argparse, json, os, sys

sys.path.append(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'budget-rollover'))
import budgetyears

r4 = lambda v: round(v, 4)


def amt(d):
    return None if not d else {k: r4(d[k]) for k in ('revenue', 'capital', 'loan', 'total')}


def build(rows, cfg):
    columns, legacy = cfg['columns'], budgetyears.is_legacy(cfg)
    keys = [c['key'] for c in columns]

    def figures(src):
        # A legacy (2026-27) file names a field per column; later years key "values" by column.
        if legacy:
            return {c['legacyField']: r4(src[c['key']]) for c in columns}
        return {'values': {k: r4(src[k]) for k in keys}}

    res = []
    for d in rows:
        n = d['demandNo']
        assert d['grossTotal'] > 0
        assert d['unitsReconcile'] or n in (56, 57), n
        units = [{'code': u['code'], 'name': u['name'], 'voted': amt(u['voted']), 'charged': amt(u['charged']), 'pages': u['pages']} for u in d['units']]
        res.append({
            'demandNo': n, 'title': d['title'].strip(), 'sourceUrl': budgetyears.demand_url(cfg, n), 'grossPage': d['grossPage'],
            'voted': amt(d['gross'].get('voted')), 'charged': amt(d['gross'].get('charged')),
            'net': figures(d['net']),
            'majorHeads': [{'code': h['majorHead'], 'name': h['name'], **figures(h)} for h in d['netHeads']],
            'units': units,
        })
    labels = ', '.join(budgetyears.column_label(c) for c in columns)
    return {
        'fiscalYear': cfg['fiscalYear'], 'version': cfg['version'],
        'unitNote': f'Rs crore, converted from the books (Rs thousand / 10,000). Gross amounts from the "Estimate of the amounts required" box; net by major head from the Net Expenditure table ({labels}).',
        **({} if legacy else {'columns': budgetyears.output_columns(cfg)}),
        'generatedBy': 'scripts/budget-demand-books/parse_demands.py',
        'demands': res,
    }


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument('--year', required=True)
    ap.add_argument('parsed')
    ap.add_argument('out', nargs='?')
    args = ap.parse_args()
    try:
        cfg = budgetyears.load(args.year, 'demand-books')
        doc = build(json.load(open(args.parsed)), cfg)
    except budgetyears.YearError as e:
        sys.exit(str(e))
    out = budgetyears.output_path('demand-books', args.year, args.out)
    json.dump(doc, open(out, 'w'), indent=1, ensure_ascii=False)
    print(len(doc['demands']), 'demands ->', out)


if __name__ == '__main__':
    main()
