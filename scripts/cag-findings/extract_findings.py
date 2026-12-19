#!/usr/bin/env python3
"""Extract CAG audit findings (numbered paragraphs with their boxed summary)
from Tamil Nadu CAG audit reports.

Usage:
  python3 -I extract_findings.py <work-dir> <department_sources.json> <out.json>

<work-dir> holds, for each report id in COMPLIANCE_REPORTS:
  <id>.xml  made with  pdftohtml -xml -i -q -stdout <id>.pdf > <id>.xml
  <id>.txt  made with  pdftotext -layout <id>.pdf <id>.txt
(the PDFs are the `pdfUrl` of each report in department_sources.json).

A finding is a numbered heading ("3.2.1  Excess payment of electricity
charges") followed directly by lines set in a different font from the body
text: CAG prints each paragraph's summary in a shaded box in bold/italic, so
the font change marks where the summary ends. Headings without such a summary
(chapter introductions, section headers) are not findings.

The department is the last ALL-CAPS "... DEPARTMENT" heading above the
paragraph, as printed in the report.
"""
import collections
import html
import json
import os
import re
import sys
import xml.etree.ElementTree as ET

PARA = re.compile(r'^(\d{1,2}(?:\.\d{1,2}){1,3})\.?$')
PARA_INLINE = re.compile(r"^(\d{1,2}(?:\.\d{1,2}){1,3})\.?\s+([A-Z‘'\"(].*)$")
DEPT = re.compile(r"\bDEPARTMENTS?\b")
CHAPTER = re.compile(r'^CHAPTER\s*[-–—:]?\s*([IVXL]+|\d+)\b\s*[-–—:]?\s*(.*)$', re.I)
TOC_PAGE = re.compile(r'TABLE OF CONTENTS|\bParagraph\s+(Number\s+)?Page\b', re.I)
INTRO_TITLES = re.compile(r'^(About this Report|Profile of (the )?Audited Entities|Authority for Audit|Planning and conduct of Audit|'
                          r'Response (of the Government )?to Audit|Recommendations|Follow[- ]up on Audit Reports|Introduction|'
                          r'Organisational set ?up|Audit (objectives|criteria|scope and methodology))\b', re.I)
AMOUNT = re.compile(r'(?:₹|Rs\.?)\s*([\d,]+(?:\.\d+)?)\s*(crore|lakh)', re.I)


def clean(s):
    s = html.unescape(s or '')
    s = s.replace(' ', ' ').replace('’', "'").replace('‘', "'")
    return re.sub(r'\s+', ' ', s).strip()


def load(path):
    """Pages of merged lines: [{top, left, font, text}] (font = dominant item font)."""
    tree = ET.parse(path)
    root = tree.getroot()
    fonts = {}
    pages = []
    for page in root.iter('page'):
        for fs in page.iter('fontspec'):
            fonts[fs.get('id')] = {'size': int(fs.get('size')), 'family': fs.get('family'), 'color': fs.get('color')}
        items = []
        for t in page.iter('text'):
            txt = clean(''.join(t.itertext()))
            if not txt:
                continue
            items.append({'top': int(t.get('top')), 'left': int(t.get('left')), 'height': int(t.get('height')),
                          'width': int(t.get('width')),
                          'font': t.get('font'), 'text': txt})
        items.sort(key=lambda i: (i['top'], i['left']))
        items = attach_rupee(items)
        lines = []
        for it in items:
            if lines and abs(lines[-1]['top'] - it['top']) <= 3:
                ln = lines[-1]
                ln['parts'].append(it)
            else:
                lines.append({'top': it['top'], 'parts': [it]})
        out = []
        for ln in lines:
            parts = sorted(ln['parts'], key=lambda p: p['left'])
            weight = collections.Counter()
            for p in parts:
                weight[p['font']] += len(p['text'])
            out.append({'top': ln['top'], 'left': parts[0]['left'], 'font': weight.most_common(1)[0][0],
                        'fonts': [p['font'] for p in parts], 'parts': [p['text'] for p in parts],
                        'text': clean(' '.join(p['text'] for p in parts))})
        pages.append({'number': int(page.get('number')), 'height': int(page.get('height')), 'lines': out})
    return pages, fonts


RUPEE_GLYPHS = {'`', '�', '₹'}


def attach_rupee(items):
    """Older reports set the rupee sign in a symbol font, as its own text item
    a few pixels above the amount ("`" / "�"). Put it in front of the amount it
    belongs to (the nearest item to its right on that line) instead of letting
    it merge into the line above."""
    out = []
    glyphs = [it for it in items if it['text'] in RUPEE_GLYPHS]
    rest = [it for it in items if it['text'] not in RUPEE_GLYPHS]
    for g in glyphs:
        same = [it for it in rest if abs(it['top'] - g['top']) <= 8]
        # the amount starts right after the glyph
        right = [it for it in same if -3 <= it['left'] - g['left'] <= 25]
        if right:
            tgt = min(right, key=lambda it: abs(it['left'] - g['left']))
            tgt['text'] = '₹' + tgt['text'].lstrip()
            continue
        # or the glyph sits inside a run of text: put it before the number at that position
        inside = [it for it in same if it['left'] < g['left'] < it['left'] + it['width']]
        if inside:
            it = inside[0]
            pos = int(len(it['text']) * (g['left'] - it['left']) / max(it['width'], 1))
            m = re.compile(r'\d').search(it['text'], max(pos - 6, 0))
            if m and m.start() - pos < 12:
                k = m.start()
                it['text'] = it['text'][:k].rstrip() + ' ₹' + it['text'][k:]
    out = rest
    out.sort(key=lambda i: (i['top'], i['left']))
    return out


def mark_body(pages, fonts):
    """Flag body-text lines. The body font is worked out per page (the font
    with the most characters there): pdftohtml's family names ("CIDFont+F1")
    are per-page resource names, so the same name can be a different font on
    another page. Every font with the body font's family and size counts as
    body, whatever its colour."""
    for pg in pages:
        count = collections.Counter()
        for ln in pg['lines']:
            count[ln['font']] += len(ln['text'])
        if not count:
            continue
        f = fonts[count.most_common(1)[0][0]]
        for ln in pg['lines']:
            g = fonts[ln['font']]
            ln['body'] = g['family'] == f['family'] and g['size'] == f['size']


def is_caps(t):
    letters = [c for c in t if c.isalpha()]
    return len(letters) >= 3 and all(c.isupper() for c in letters)


def is_running(ln, page):
    """Running header/footer/page number."""
    return ln['top'] < 80 or ln['top'] > page['height'] - 70


MONEY_WORDS = r'(?:expenditure|cost|costing|claims?|assistance|liability|loss|revenue|payment|worth|valuing|blocking|amounting to|benefit|charges|interest|funds?|grant)'


def rupee(text):
    """Restore the rupee sign where the PDF's symbol font loses it.

    Older reports set the rupee in a symbol font that extracts as a backtick,
    a replacement character, or a stray letter glued to "of" ("oft 29.95
    crore", "off 1.33 crore"), or not at all, and split amounts ("10. 70
    crore"). Only amounts in crore/lakh after a money word are touched, so
    counts ("1.64 lakh persons") stay as printed."""
    num = r'\d[\d,]*(?:\.\s?\d+)?\s(?:crore|lakh)'
    text = re.sub(r'(?<![A-Za-z])[`\ufffd]\s?(?=\d)', '₹', text)
    text = re.sub(r'\bof[\ufffdtf`]\s?(?=' + num + ')', 'of ₹', text)
    text = re.sub(r'(?<![A-Za-z])[tf]\s(?=' + num + ')', '₹', text)
    text = re.sub(r'(' + MONEY_WORDS + r'\s(?:of\s|by\s)?)(?=' + num + ')', r'\1₹', text)
    text = re.sub(r'(₹\d[\d,]*)\.\s(\d+\s(?:crore|lakh))', r'\1.\2', text)
    text = re.sub(r'₹\s+(?=\d)', '₹', text)
    text = re.sub(r'\s`(?=\s)', '', text)
    return re.sub(r'\s+', ' ', text)


def plausible(title, summary):
    """Drop chart/table debris and sub-headings that only look like findings."""
    if not re.match(r"^[A-Za-z‘'\"]", title) or len(re.findall(r'[A-Za-z]{3,}', title)) < 2:
        return False
    if INTRO_TITLES.match(title):
        return False
    if not re.match(r'^[A-Z][A-Za-z’\'-]*\s', summary) or re.match(r'^(Table|Appendix|Total|Source)\b', summary):
        return False
    digits = sum(c.isdigit() for c in summary)
    return digits / max(len(summary), 1) < 0.12


def amounts(text):
    out = []
    for m in AMOUNT.finditer(text):
        v = float(m.group(1).replace(',', ''))
        out.append(round(v if m.group(2).lower() == 'crore' else v / 100, 4))
    return out


def extract(path):
    pages, fonts = load(path)
    mark_body(pages, fonts)
    flat = []
    for pg in pages:
        if any(TOC_PAGE.search(ln['text']) for ln in pg['lines']):
            continue
        for ln in pg['lines']:
            if is_running(ln, pg):
                continue
            flat.append(dict(ln, page=pg['number']))
    findings = []
    dept = ''
    chapter = ''
    i = 0
    while i < len(flat):
        ln = flat[i]
        t = ln['text']
        cm = CHAPTER.match(t)
        if cm and not ln['body']:
            title = cm.group(2)
            j = i + 1
            while j < len(flat) and flat[j]['page'] == ln['page'] and not flat[j]['body'] and is_caps(flat[j]['text']) \
                    and not DEPT.search(flat[j]['text']) and flat[j]['top'] - flat[j - 1]['top'] < 60:
                title += ' ' + flat[j]['text']
                j += 1
            chapter = clean(f'{cm.group(1).upper()} {title}')
            dept = ''
            i = j
            continue
        # department heading: consecutive ALL-CAPS lines in one non-body font
        # ("SCHOOL EDUCATION DEPARTMENT AND / HANDLOOMS, ... KHADI / DEPARTMENT")
        if not ln['body'] and is_caps(t) and not PARA_INLINE.match(t):
            j = i
            parts = []
            while j < len(flat) and flat[j]['font'] == ln['font'] and flat[j]['page'] == ln['page'] \
                    and is_caps(flat[j]['text']) and not PARA_INLINE.match(flat[j]['text']) \
                    and (j == i or flat[j]['top'] - flat[j - 1]['top'] < 32):
                parts.append(flat[j]['text'])
                j += 1
            name = clean(' '.join(parts))
            if DEPT.search(name) and len(name) < 200:
                dept = name
                i = j
                continue
        m = None
        if not ln['body']:
            if PARA.match(ln['parts'][0]) and len(ln['parts']) > 1:
                m = (PARA.match(ln['parts'][0]).group(1), clean(' '.join(ln['parts'][1:])))
            else:
                mm = PARA_INLINE.match(t)
                if mm:
                    m = (mm.group(1), mm.group(2))
        if not m:
            i += 1
            continue
        para, title = m
        # table-of-contents lines end with a page number column; skip them
        if re.search(r'\s\d{1,3}$', title) and re.search(r'\d+\.\d+(\.\d+)?\s+\d{1,3}$', t):
            i += 1
            continue
        head_font = ln['font']
        j = i + 1
        # title continues on following lines in the heading font
        while j < len(flat) and flat[j]['font'] == head_font and flat[j]['page'] == ln['page'] \
                and not PARA_INLINE.match(flat[j]['text']) and flat[j]['top'] - flat[j - 1]['top'] < 30:
            title += ' ' + flat[j]['text']
            j += 1
        # summary: lines in a non-body font different from the heading font
        summary = []
        k = j
        while k < len(flat):
            f = flat[k]
            if f['body'] or f['font'] == head_font or PARA_INLINE.match(f['text']):
                break
            if DEPT.search(f['text']) and f['text'].upper() == f['text']:
                break
            summary.append(f['text'])
            k += 1
        text = rupee(clean(' '.join(summary)))
        title = rupee(clean(title))
        # a real summary is a sentence or more and is followed by body text
        if len(text) >= 60 and k < len(flat) and flat[k]['body'] and plausible(title, text):
            findings.append({
                'para': para, 'title': title, 'chapter': chapter, 'department': dept, 'pdfPage': ln['page'],
                'summary': text, 'amountsCr': amounts(text),
            })
            i = k
            continue
        i = j
    return findings, len(pages)


# Compliance audit reports with a text layer whose paragraphs carry CAG's
# boxed summary. Performance audits, State Finances and revenue reports are
# written differently (no per-paragraph summary) and scanned reports need OCR;
# they are listed with their links on the department page, not read here.
COMPLIANCE_REPORTS = ['121536', '121017', '119491', '117577', '114346', '113965', '113963']
SKIP_CHAPTERS = re.compile(r'PERFORMANCE|INTRODUCTION|GENERAL|SUBJECT SPECIFIC|SPECIFIC AREA')

# Printed department name → app department slugs (a paragraph can name two).
DEPARTMENT_KEYWORDS = [
    ('HIGHER EDUCATION', 'higher-education'), ('SCHOOL EDUCATION', 'school-education'),
    ('HEALTH', 'health'), ('FINANCE', 'finance'), ('YOUTH WELFARE', 'youth-sports'),
    ('RURAL DEVELOPMENT', 'rural-development'), ('MUNICIPAL ADMINISTRATION', 'municipal-admin'),
    ('SOCIAL WELFARE', 'social-welfare'), ('REVENUE AND DISASTER', 'revenue-disaster-management'),
    ('REVENUE & DISASTER', 'revenue-disaster-management'), ('WATER RESOURCES', 'water-resources'),
    ('PUBLIC WORKS', 'public-works'), ('FISHERIES', 'fisheries'), ('ANIMAL HUSBANDRY', 'animal-husbandry'),
    ('HANDLOOMS', 'handlooms'), ('CO-OPERATION', 'cooperation-food'), ('COOPERATION', 'cooperation-food'),
    ('LABOUR', 'labour'), ('AGRICULTURE', 'agriculture'), ('ADI DRAVIDAR', 'adi-dravidar'),
    ('HOME', 'home'), ('SPECIAL PROGRAMME', 'special-programme'), ('DIFFERENTLY ABLED', 'differently-abled'),
    ('ENERGY', 'energy'), ('INDUSTRIES', 'industries'), ('ENVIRONMENT', 'environment-forests'),
    ('HINDU RELIGIOUS', 'hr-ce'), ('TOURISM', 'tourism-culture'), ('HIGHWAYS', 'highways'),
    ('HOUSING', 'housing-urban'), ('TRANSPORT', 'transport'), ('INFORMATION TECHNOLOGY', 'it'),
    ('LAW DEPARTMENT', 'law'), ('BACKWARD CLASSES', 'bc-mbc'), ('MICRO, SMALL', 'msme'),
    ('COMMERCIAL TAXES', 'commercial-taxes'), ('NATURAL RESOURCES', 'natural-resources'),
]


def department_slugs(name):
    flat = re.sub(r'\s+', ' ', name.upper())
    squeezed = flat.replace(' ', '')
    out = []
    for kw, slug in DEPARTMENT_KEYWORDS:
        if (kw in flat or kw.replace(' ', '') in squeezed) and slug not in out:
            out.append(slug)
    return out


def vocabulary(txt):
    return collections.Counter(w.lower() for w in re.findall(r'[A-Za-z]+', txt))


def join_split_words(text, vocab):
    """Rejoin words the PDF letter-spaced apart ("A voidable", "HEAL TH",
    "F und"): join a short fragment to the next word when the joined word is
    used in the report and the second fragment never stands alone there."""
    def fix(m):
        a, b = m.group(1), m.group(2)
        joined = (a + b).lower()
        if vocab[joined] >= 2 and vocab[b.lower()] == 0:
            return a + b
        return m.group(0)
    return re.sub(r'\b([A-Za-z]{1,4}) ([A-Za-z]{2,})\b', fix, text)


def norm_words(s):
    return re.findall(r'[a-z]{3,}', s.lower())


def on_page(summary, page_text):
    """Share of the summary's words found, in order, on its PDF page."""
    words = norm_words(summary)
    hay = ' '.join(norm_words(page_text))
    found = sum(1 for w in words if w in hay)
    return found / max(len(words), 1)


def main():
    work, sources_path, out = sys.argv[1], sys.argv[2], sys.argv[3]
    sources = json.load(open(sources_path))
    meta = {r['id']: r for r in sources['auditReports']}
    known = {d['slug'] for d in sources['departments']}
    reports = []
    total = 0
    for rid in COMPLIANCE_REPORTS:
        found, _ = extract(os.path.join(work, rid + '.xml'))
        txt = open(os.path.join(work, rid + '.txt'), encoding='utf-8', errors='replace').read()
        pages_txt = txt.split('\f')
        vocab = vocabulary(txt)
        keep = []
        for f in found:
            if SKIP_CHAPTERS.search(f['chapter']):
                continue
            # a sub-paragraph of a finding already kept is part of that finding
            if any(f['para'].startswith(k['para'] + '.') for k in keep):
                continue
            f['title'] = join_split_words(f['title'], vocab)
            f['summary'] = join_split_words(re.sub(r'(?<=\s)[tf\ufffd](?=\s)', '', f['summary']), vocab)
            f['summary'] = re.sub(r'\s+', ' ', f['summary']).strip()
            # PDF word spacing leaves a space before punctuation ("viz .,")
            f['summary'] = re.sub(r'\s+([.,;:])', r'\1', f['summary'])
            f['title'] = re.sub(r'\s+([.,;:])', r'\1', f['title'])
            f['department'] = join_split_words(f['department'], vocab)
            f['departmentSlugs'] = department_slugs(f['department'])
            if not f['departmentSlugs'] or not set(f['departmentSlugs']) <= known:
                sys.exit(f'{rid} {f["para"]}: no department for {f["department"]!r}')
            share = on_page(f['summary'], pages_txt[f['pdfPage'] - 1] + ' ' + (pages_txt[f['pdfPage']] if f['pdfPage'] < len(pages_txt) else ''))
            if share < 0.97:
                sys.exit(f'{rid} {f["para"]}: only {share:.0%} of the summary is on PDF page {f["pdfPage"]}')
            del f['chapter']
            keep.append(f)
        if rid not in meta or not meta[rid].get('pdfUrl'):
            sys.exit(f'{rid}: not in department_sources.json auditReports with a pdfUrl')
        reports.append({'reportId': rid, 'findings': keep})
        total += len(keep)
        print(f'{rid:8} {len(keep):3} findings', file=sys.stderr)
    with open(out, 'w', encoding='utf-8') as fh:
        json.dump({
            'note': 'Compliance audit paragraphs of CAG reports on Tamil Nadu: the paragraph title and the summary CAG prints '
                    'at its head, as printed (rupee signs restored where the PDF font drops them). Amounts are ₹ crore.',
            'reports': reports,
        }, fh, ensure_ascii=False, indent=1)
        fh.write('\n')
    print(f'{total} findings in {len(reports)} reports', file=sys.stderr)


if __name__ == '__main__':
    main()
