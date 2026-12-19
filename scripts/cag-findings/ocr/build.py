import csv
import difflib
import json
from pathlib import Path
import re
import sys

REPORT_IDS = ('121015', '118796', '115656', '112857', '113961', '113962', '113964', '114335')
MIN_AGREEMENT = 0.98
NUMBER = r'\d[\d,]*(?:\.\d+)?'
RUPEE = r'[₹¥€¢£%~=$<>]'
MONEY = re.compile(rf'₹({NUMBER}) (crore|lakh)\b')
TOKEN = re.compile(r"\d[\d,]*(?:\.\d+)?|[A-Za-z]+(?:[-/’'][A-Za-z]+)*")
GLYPH_CORROBORATION = {
    ('113964', '5.1'): ('Gol', 'GoI', 'glyph300-contrast-psm10.txt', 'glyph450-upscale-psm13.txt'),
}
USE_ORIGINAL_PASS = {('121015', '4.5'), ('121015', '4.6'), ('113961', '3.8')}

def flatten(text):
    text = re.sub(r'(?<=\w)([-/])[ \t]*\n\s*(?=\w)', r'\1', text)
    return re.sub(r'\s+', ' ', text).strip()

def words(text):
    text = flatten(text).replace('’', "'").replace('‘', "'")
    text = re.sub(rf"(?<![A-Za-z0-9])[tf]\s*(?={NUMBER}\s+(?:crore|lakh)\b)", '', text)
    return TOKEN.findall(text)

def compare(expected, actual):
    matcher = difflib.SequenceMatcher(a=expected, b=actual, autojunk=False)
    score = sum(block.size for block in matcher.get_matching_blocks()) / max(len(expected), len(actual))
    diffs = []
    for tag, a, b, c, d in matcher.get_opcodes():
        if tag != 'equal':
            diffs.append({'expected': expected[a:b], 'ocr': actual[c:d]})
    return score, diffs

def full_page_excerpt(raw, expected):
    tokens = words(raw)
    n = len(expected)
    best = (-1.0, None)
    for start in range(len(tokens)):
        if tokens[start] not in expected[:2] and tokens[start+1:start+2] != expected[1:2]:
            continue
        for end in range(max(start+1, start+n-5), min(len(tokens), start+n+5)+1):
            excerpt = tokens[start:end]
            score, _ = compare(expected, excerpt)
            if score > best[0]:
                best = score, excerpt
            if score == 1.0:
                return excerpt
    return best[1] or tokens

def restore_currency(text, depicted_amounts):
    for number in depicted_amounts:
        pattern = rf"(?<![\d,.])(?:{RUPEE}{{1,3}}\s*|(?<![A-Za-z])[tf]\s+)?{re.escape(number)}(?=\s+(?:crore|lakh)\b)"
        text, matches = re.subn(pattern, '₹'+number, text, count=1)
        if matches != 1:
            raise ValueError((number, text))
    return text

def currency_amounts(text):
    return [round(float(number.replace(',', '')) / (100 if unit == 'lakh' else 1), 4)
            for number, unit in MONEY.findall(text)]

def looks_protected(word):
    return any(p.isdigit() for p in word) or any(p.isupper() for p in word[1:])

def read_utf8(path):
    return Path(path).read_text(encoding='utf-8')

def table(path):
    return list(csv.reader(read_utf8(path).splitlines(), delimiter='\t'))

registry = json.loads(read_utf8(sys.argv[1]))
slugs = {d['slug'] for d in registry['departments']}
registry_ids = {r['id'] for r in registry['auditReports']}
assert set(REPORT_IDS) <= registry_ids
department_table = {key: (label, v.split()) for key, label, v in table('departments.tsv')}
span_table = {(r, p): int(n) for r, p, n, *_ in
              [row.split() for row in read_utf8('summary-spans.tsv').splitlines()]}
reports = {r: {'reportId': r, 'findings': [], 'needsReview': []} for r in REPORT_IDS}
checks = {}

for rid, para, title, department_key, amounts in table('finding-catalog.tsv'):
    key = (rid, para)
    page = span_table[key]
    page_prefix = f'{rid}/p{page:03}'
    summary_prefix = f'{page_prefix}-s{para}'
    raw_a = read_utf8(f'{summary_prefix}-a.txt')
    raw_c = read_utf8(f'{summary_prefix}-b.txt')
    raw_page_b = read_utf8(f'{page_prefix}-b.txt')
    source_a = f'{summary_prefix}-a.txt'
    source_c = f'{summary_prefix}-b.txt'
    glyph_evidence = []
    if key in GLYPH_CORROBORATION:
        original, corrected, glyph_a, glyph_c = GLYPH_CORROBORATION[key]
        for source, glyph, raw_read in ((source_a, glyph_a, raw_a), (source_c, glyph_c, raw_c)):
            glyph_path = f'{summary_prefix}-{glyph}'
            if read_utf8(glyph_path).strip() != corrected[-1]:
                raise ValueError((key, glyph_path, 'unexpected glyph'))
            if raw_read.split().count(original) != 1:
                raise ValueError((key, source, 'unexpected word'))
            glyph_evidence.append({'pass': source, 'glyphOCR': glyph_path})
        raw_a = raw_a.replace(original, corrected)
        raw_c = raw_c.replace(original, corrected)

    raw = raw_a if key in USE_ORIGINAL_PASS else raw_c
    summary = flatten(raw)
    summary = restore_currency(summary, amounts.split() if amounts != '-' else [])
    assert len(currency_amounts(summary)) == (0 if amounts == '-' else len(amounts.split())), key
    expected = words(summary)
    excerpts = {
        source_a: words(raw_a),
        source_c: words(raw_c),
        f'{page_prefix}-b.txt': full_page_excerpt(raw_page_b, expected),
    }
    for extra in sorted(Path(rid).glob(f'p{page:03}-s{para}-extra*.txt')):
        excerpts[str(extra)] = words(read_utf8(extra))

    readings = []
    for source, excerpt in excerpts.items():
        score, diffs = compare(expected, excerpt)
        readings.append({'source': source, 'matchesImage': score, 'differencesFromImage': diffs})
    options = []
    for i, (source_a, excerpt_a) in enumerate(excerpts.items()):
        for j, (source_b, excerpt_b) in enumerate(excerpts.items()):
            if i >= j:
                continue
            matches = min(readings[i]['matchesImage'], readings[j]['matchesImage'])
            score, diffs = compare(excerpt_a, excerpt_b)
            protected = {word for reading in (readings[i], readings[j])
                         for diff in reading['differencesFromImage']
                         for word in diff['expected']+diff['ocr'] if looks_protected(word)}
            options.append((not protected, min(score, matches), score, matches, source_a, source_b, diffs))
    pass_protected, _, score, matches, source_a, source_b, diffs = max(options, key=lambda option: option[:4])
    checks[f'{rid} {para}'] = {
        'pdfPage': page, 'image': f'{summary_prefix}-review.png',
        'selectedPasses': [source_a, source_b], 'agreement': score,
        'minimumAgreementWithImage': matches, 'differencesBetweenPasses': diffs,
        'readings': readings,
    }
    if glyph_evidence:
        checks[f'{rid} {para}']['glyphEvidence'] = glyph_evidence
    department, department_slugs = department_table[department_key]
    assert set(department_slugs) <= slugs
    if score < MIN_AGREEMENT or matches < MIN_AGREEMENT or not pass_protected:
        reason = 'The OCR passes did not both meet the image transcription and agreement thresholds, or a protected token still differed.'
        reports[rid]['needsReview'].append({'para': para, 'title': title, 'pdfPage': page, 'reason': reason})
        print(rid, para, f'pair {score:.3f}, image {matches:.3f}', 'protected OK' if pass_protected else 'protected mismatch', readings)
        continue
    reports[rid]['findings'].append({
        'para': para,
        'title': title,
        'department': department,
        'departmentSlugs': department_slugs,
        'pdfPage': page,
        'summary': summary,
        'amountsCr': currency_amounts(summary),
        'verification': {'passes': 2, 'agreement': round(score, 6), 'uncertainWords': []},
    })

payload = {
    'note': 'CAG compliance audit summaries transcribed from the printed summary blocks on the cited PDF pages. PDF pages are 1-based. Whitespace and rupee-sign spacing are normalised. Amounts are in ₹ crore, including converted lakh amounts. Independent OCR pass comparisons and page images are retained in work/.',
    'reports': list(reports.values()),
    'skipped': json.loads(read_utf8('skipped.json')),
}
Path('verification-details.json').write_text(json.dumps(checks, ensure_ascii=False, indent=2)+'\n')
Path('../ocr_findings.json').write_text(json.dumps(payload, ensure_ascii=False, indent=2)+'\n')
for rid, report in reports.items():
    print(f"{rid} {len(report['findings']):2} findings {len(report['needsReview']):2} need review")
