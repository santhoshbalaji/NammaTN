#!/usr/bin/env python3
"""Stage 1 of the OCR route for recommendations, conclusions and Overview findings.

Reads the two OCR passes of the pages named in more-specs.tsv and writes
more-reads.json: for every item the text of pass A (the lines the spec names),
the best-matching span of pass B on the same page(s), their agreement and the
differences. Nothing is corrected here; more_build.py applies the reviewed
corrections (more-corrections.tsv) and checks the result.

Usage:  python3 -I more_pick.py <ocr-dir> more-specs.tsv more-reads.json

<ocr-dir>/<report id>/pNNN.txt     pass A: 300 dpi greyscale, tesseract --psm 3
<ocr-dir>/<report id>/pNNN-b.txt   pass B: 450 dpi greyscale, tesseract --psm 4

Spec columns (tab separated): report, kind, loc, section, chapter, para,
department slugs (comma), lead-in, note. `loc` is  PAGE:FIRST-LAST  (1-based
line numbers of the pass A page text; blank lines are skipped), joined with
"+" when the item runs over a page break. Note "lettered" drops a leading "a." to
"i." list marker from the item.
"""
import csv
import difflib
import json
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from more_text import tokens, flatten, strip_bullet, split_ref  # noqa: E402


def read(path):
    p = Path(path)
    return p.read_text(encoding='utf-8') if p.exists() else ''


def page_lines(root, rid, page, suffix=''):
    return read(root / rid / f'p{page:03}{suffix}.txt').split('\n')


def compare(a, b):
    """Share of the tokens of a that b has in the same order, and where it does not."""
    m = difflib.SequenceMatcher(a=a, b=b, autojunk=False)
    score = sum(x.size for x in m.get_matching_blocks()) / max(len(a), 1)
    diffs = [{'a': a[i:j], 'b': b[k:l]} for tag, i, j, k, l in m.get_opcodes() if tag in ('replace', 'delete')]
    return score, diffs


def best_span(expected, hay):
    n = len(expected)
    best = (-1.0, [], [])
    firsts = set(expected[:3])
    for s in range(len(hay)):
        if hay[s] not in firsts:
            continue
        for e in range(max(s + 1, s + n - 8), min(len(hay), s + n + 30) + 1):
            sc, diffs = compare(expected, hay[s:e])
            if sc > best[0] + 1e-9 or (abs(sc - best[0]) < 1e-9 and len(hay[s:e]) < len(best[1])):
                best = (sc, hay[s:e], diffs)
    return best


def npages(root, rid):
    return len([p for p in (root / rid).glob('p[0-9][0-9][0-9].txt')])


def heading_page(root, rid, ref, after):
    """First page after `after` where a body line starts with the paragraph number `ref`
    (a contents line ends with a page number and is skipped), read in either pass."""
    pat = re.compile(r'^\W{0,2}' + re.escape(ref) + r'\.?\s+\W?[A-Z]')
    for p in range(after + 1, npages(root, rid) + 1):
        for suffix in ('', '-b'):
            for line in page_lines(root, rid, p, suffix):
                line = line.strip()
                if pat.match(line) and not re.search(r'\s\d{1,3}$', line):
                    return p
    return None


def ref_pages(root, rid, ref, p0):
    """Pages of paragraph `ref`, which starts on page p0: up to and including the page of the next
    heading of the same or a shallower depth."""
    depth = len(ref.split('.'))
    nxt = re.compile(r'^\W{0,2}(\d{1,2}(?:\.\d{1,2}){1,4})\.?\s+\W?[A-Z]')
    started = False
    for p in range(p0, min(p0 + 60, npages(root, rid)) + 1):
        for line in page_lines(root, rid, p):
            m = nxt.match(line.strip())
            if not m or re.search(r'\s\d{1,3}$', line.strip()):
                continue
            if m.group(1) == ref:
                started = True
            elif started and len(m.group(1).split('.')) <= depth and not m.group(1).startswith(ref + '.'):
                return list(range(p0, p + 1))
    return list(range(p0, min(p0 + 60, npages(root, rid)) + 1))


def amounts(text):
    return [m.group(1).replace(',', '') for m in re.finditer(r'(\d[\d,]*(?:\.\d+)?)\s(?:crore|lakh)\b', text)]


def main():
    root = Path(sys.argv[1])
    out = []
    rows = [r for r in csv.reader(Path(sys.argv[2]).read_text(encoding='utf-8').splitlines(), delimiter='\t')
            if r and not r[0].startswith('#')]
    for row in rows:
        row += [''] * (9 - len(row))
        rid, kind, loc, section, chapter, para, slugs, lead, note = row[:9]
        pages, parts = [], []
        for seg in loc.split('+'):
            page, rng = seg.split(':')
            page = int(page)
            lo, _, hi = rng.partition('-')
            lo, hi = int(lo), int(hi or lo)
            lines = page_lines(root, rid, page)
            parts.append('\n'.join(l.strip() for l in lines[lo - 1:hi] if l.strip()))
            pages.append(page)
        raw = '\n'.join(parts)
        text = flatten(raw)
        text = strip_bullet(text) if kind in ('recommendation', 'overview') else re.sub(r'^Conclusion[:|!]?\s*', '', text)
        text, refs = split_ref(text) if kind in ('overview', 'recommendation') else (text, [])
        if note == 'lettered':  # items printed "a. ensure ...": the marker is not part of the sentence
            text = re.sub(r'^[a-i][.)\-]\s+', '', text)
        hay = []
        for p in range(pages[0], pages[-1] + 1):
            hay += tokens(read(root / rid / f'p{p:03}-b.txt'))
        score, span, diffs = best_span(tokens(text), hay)
        # independent page check: the item's words are on the cited page(s) in pass B
        page_tokens = set()
        for p in range(pages[0], pages[-1] + 1):
            page_tokens |= set(tokens(read(root / rid / f'p{p:03}-b.txt')))
        at = tokens(text)
        share = sum(1 for t in at if t in page_tokens) / max(len(at), 1)
        lead_tokens = set(page_tokens)
        if pages[0] > 1:  # a lead-in can sit at the foot of the page before
            lead_tokens |= set(tokens(read(root / rid / f'p{pages[0] - 1:03}-b.txt')))
        lt = tokens(lead)
        lead_share = sum(1 for t in lt if t in lead_tokens) / len(lt) if lt else 1.0
        ref_info = []
        for r in refs:
            hp = heading_page(root, rid, r, 0 if kind == 'recommendation' else pages[-1])
            ref_info.append({'para': r, 'page': hp})
        ref_ok = True
        if kind == 'overview' and refs:
            hay = ''
            for ri in ref_info:
                if ri['page']:
                    for p in ref_pages(root, rid, ri['para'], ri['page']):
                        hay += ' ' + read(root / rid / f'p{p:03}.txt') + ' ' + read(root / rid / f'p{p:03}-b.txt')
            hay = hay.replace(',', '')
            miss = [a for a in amounts(text) if not re.search(r'(?<![\d.])' + re.escape(a) + r'(?![\d])', hay)]
            ref_ok = not miss
            ref_miss = miss
        else:
            ref_miss = []
        out.append({'report': rid, 'pageShare': round(share, 4), 'leadShare': round(lead_share, 4), 'refInfo': ref_info, 'refAmountsOnPage': ref_ok,
                    'refAmountsMissing': ref_miss, 'kind': kind, 'loc': loc, 'section': section, 'chapter': chapter, 'para': para,
                    'slugs': [s for s in slugs.split(',') if s], 'lead': lead, 'note': note,
                    'pdfPage': pages[0], 'pdfPageEnd': pages[-1] if pages[-1] != pages[0] else 0,
                    'refs': refs, 'a': text, 'b': ' '.join(span), 'agreement': round(score, 4), 'diffs': diffs})
    Path(sys.argv[3]).write_text(json.dumps(out, ensure_ascii=False, indent=1) + '\n', encoding='utf-8')
    bad = [o for o in out if o['agreement'] < 1.0]
    print(f'{len(out)} items, {len(bad)} with pass differences')


if __name__ == '__main__':
    main()
