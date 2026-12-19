#!/usr/bin/env python3
"""Extract CAG's own recommendations, chapter conclusions and revenue-report
overview findings from text-layer reports, verbatim, and merge them into
cag_audit_findings.json next to the audit paragraphs extract_findings.py reads.

Usage:
  python3 -I extract_more.py <work-dir> <department_sources.json> <findings.json> [--digital search_index.json]

<work-dir> holds, for every report id in REPORTS:
  <id>.xml  made with  pdftohtml -xml -i -q -stdout <id>.pdf > <id>.xml
  <id>.txt  made with  pdftotext -layout <id>.pdf <id>.txt

Kinds written (field `kind`; rows without it are the audit paragraphs):
  recommendation  a chapter-end "x.y Recommendations" bullet or "(i)" item, a
                  boxed "Recommendation N:" or an SFAR "Recommendation:" line
  conclusion      a performance audit's "x.y Conclusion" paragraph
  overview        a revenue report's Overview bullet that ends "(Paragraph x.y)"

The file is rewritten idempotently: rows of these kinds already in it are
dropped first, audit paragraphs are left as they are. Every check below stops
the run (exit 1) rather than guess; an item that cannot be mapped to a
department, or a report whose printed recommendation count disagrees with
its body, is left out and printed under "EXCLUDED".
"""
import collections
import json
import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import extract_findings as EF  # noqa: E402
import xml.etree.ElementTree as ET  # noqa: E402

CH = re.compile(r'^CHAPTER\s*[-–—:]?\s*([IVXL]+|\d+)\b\s*[-–—:]?\s*(.*)$')
NUM = r'\d{1,2}(?:\.\d{1,2}){1,3}'
HEAD = re.compile(r'^(' + NUM + r')\.?\s+(Conclusions?|Recommendations?|Conclusion and [Rr]ecommendations?)\s*$')
TOC_ENTRY = re.compile(r'^(Conclusions?|Recommendations?|Conclusion and [Rr]ecommendations?)\s+(' + NUM + r')\s+\d{1,3}$')
BOX = re.compile(r'^Recommendation\s+(\d{1,2})\s*:\s*(.*)$')
PRINTED_COUNT = re.compile(r'We have made (\d+) recommendations')
ENUM = re.compile(r'^\((i{1,3}|iv|vi{0,3}|ix|x{1,2}|[a-h])\)$')
ROMAN = {'i': 1, 'ii': 2, 'iii': 3, 'iv': 4, 'v': 5, 'vi': 6, 'vii': 7, 'viii': 8, 'ix': 9, 'x': 10}
BACKREF = re.compile(r'^\(Paragraphs?\s+(.*)\)$')
ROMAN_HEAD = re.compile(r'^(I{1,3}|IV|V|VI{0,3}|IX|X)\s{1,}([A-Z][A-Za-z ,&\-]+)$')
SIGN = re.compile(r'^\([A-Z][A-Z .]+\)$|^Countersigned$|^Chennai$|^New Delhi$|^APPENDI|^Appendix')
NUMBERED = re.compile(r'^' + NUM + r'\.?\s+[A-Z‘\'"(]')

# --- what is read, and how ------------------------------------------------
# mode: how the report prints its recommendations
#   bullets  chapter-end "x.y Recommendations" bullet lists (+ "x.y Conclusion")
#   boxed    "Recommendation N:" boxes after the paragraph they follow
#   sfar     "(i)" lists after "x.y Recommendations", or "Recommendation:"
#            lines inside "x.y Conclusion and recommendations"
#   revenue  Overview bullets ending "(Paragraph x.y)" (+ boxed recommendations)
# dept: 'registry' = every slug the registry lists for the report;
#       'heading'  = the printed department heading above (mixed reports);
#       'tax'      = the tax heading of the overview (REVENUE_DEPT)
REPORTS = {
    '121067': {'mode': 'boxed', 'dept': 'registry'},
    '119757': {'mode': 'bullets', 'dept': 'registry'},
    '119744': {'mode': 'bullets', 'dept': 'registry'},
    '119489': {'mode': 'boxed', 'dept': 'registry'},
    '118795': {'mode': 'bullets', 'dept': 'registry'},
    '118797': {'mode': 'bullets', 'dept': 'registry'},
    '117921': {'mode': 'bullets', 'dept': 'registry'},
    '113965': {'mode': 'bullets', 'dept': 'heading'},
    '113963': {'mode': 'bullets', 'dept': 'heading'},
    '123411': {'mode': 'revenue', 'dept': 'tax'},
    '119773': {'mode': 'revenue', 'dept': 'tax'},
    '118799': {'mode': 'revenue', 'dept': 'tax'},
    '122036': {'mode': 'sfar', 'dept': 'registry'},
    '121041': {'mode': 'sfar', 'dept': 'registry'},
    '118794': {'mode': 'sfar', 'dept': 'registry'},
    '115403': {'mode': 'sfar', 'dept': 'registry'},
    'sep-sfar': {'mode': 'sfar', 'dept': 'registry'},
}

# Printed tax heading of a revenue report's Overview -> app department slugs.
# Hand-checked against the department_sources.json registry (commercial-taxes
# holds the Commercial Taxes and Registration departments; State Excise is the
# Prohibition and Excise wing of Home).
REVENUE_DEPT = {
    'goods and services tax': ['commercial-taxes'],
    'value added tax': ['commercial-taxes'],
    'central sales tax': ['commercial-taxes'],
    'stamp duty and registration fee': ['commercial-taxes'],
    'stamp duty and registration fees': ['commercial-taxes'],
    'state excise': ['home'],
    'taxes on vehicles': ['transport'],
    'motor vehicles tax': ['transport'],
    'land revenue': ['revenue-disaster-management'],
    'mines and minerals': ['natural-resources'],
}

# Sections the table of contents or the numbering shows that carry no list of
# CAG recommendations (a sentence about recommendations in general).
NO_LIST = {('113965', '1.8'), ('113963', '1.6')}

# The contents of these mixed reports list chapters and the introductory
# "Recommendations" paragraph only, not the sections of each audit.
TOC_PARTIAL = {'113965', '113963'}

# Mixed reports: printed department heading above a section -> app slugs,
# checked by hand against the heading and the registry (filled in below).
HEADING_SLUGS = {
    # 113965 (Report 1 of 2020)
    ('113965', '2.1.13'): ['health', 'home', 'highways'],  # Road safety: Health & Family Welfare, Highways & Minor Ports, Home
    ('113965', '2.1.14'): ['health', 'home', 'highways'],
    ('113965', '2.2.13'): ['health'],
    ('113965', '2.2.14'): ['health'],
    ('113965', '2.3.10'): ['municipal-admin'],
    ('113965', '2.3.11'): ['municipal-admin'],
    ('113965', '2.4.13'): ['municipal-admin', 'housing-urban'],
    ('113965', '2.4.14'): ['municipal-admin', 'housing-urban'],
    ('113965', '3.1.8'): ['municipal-admin'],
    # 113963 (Report 4 of 2020)
    ('113963', '2.1.15'): ['municipal-admin'],
    ('113963', '2.1.16'): ['municipal-admin'],
    ('113963', '3.1.9'): ['health'],
    ('113963', '3.1.10'): ['health'],
    ('113963', '3.2.5'): ['municipal-admin'],
    ('113963', '3.2.6'): ['municipal-admin'],
}

# Reports whose printed total disagrees with their chapters, read by hand:
# report -> (total printed, recommendations listed). 119744's Executive Summary
# says "We have made 17 recommendations" and lists 17; Chapters II-V list 18
# distinct ones (the third item of 5.9 is not in the summary).
REVIEWED_COUNT = {'119744': (17, 18)}

# Contents entry -> number the body prints (a numbering slip in the report).
TOC_ALIAS = {('119744', '4.5', 'Recommendations'): '4.4'}

# Rupee signs the text layer drops, restored where the page image shows them
# (checked one by one): (report, as extracted, as printed).
RUPEE_FIX = [
    ('118795', 'total outlay of 2,400.63 crore', 'total outlay of ₹2,400.63 crore'),
    ('118797', 'release of 294.46 crore', 'release of ₹294.46 crore'),
    ('118797', 'diversion of 45 crore', 'diversion of ₹45 crore'),
]
# Counts that happen to be in lakh/crore (not money), as extracted.
NOT_MONEY = {'118797': ['1.13 lakh', '5.09 lakh'], '117921': ['6.25 lakh', '23.25 lakh', '2.27 lakh', '15.89 lakh', '3.22 lakh', '1.42 crore']}

# Reviewed exclusions: (report, kind, anchor) -> reason. Everything else that
# fails a check stops the run.
EXCLUDE = {
    ('123411', 'overview', '2.5.7'): 'the Overview total (Rs 101.86 crore) is not printed in paragraph 2.5.7',
    ('123411', 'overview', '3.4.1'): 'the Overview total (Rs 9.53 crore) is a sum of 3.4.1 (a) and (b), not printed in the body',
    ('119773', 'overview', '3.3.8.1'): 'the Overview amount (Rs 30.50 crore) differs from the body figure of paragraph 3.3.8.1',
}


class Stop(Exception):
    pass


def fail(msg):
    print('STOP: ' + msg, file=sys.stderr)
    sys.exit(1)


# --- lines ----------------------------------------------------------------
def is_glyph(t):
    return len(t) == 1 and (ord(t) >= 0xE000 or t in '•●▪■➢➤◆○*●◦')


def load2(path):
    """extract_findings.load with one change: text items join a line when their
    baselines (top + height) agree, as well as their tops, so an italic word
    set a few pixels lower stays in its line."""
    tree = ET.parse(path)
    root = tree.getroot()
    fonts = {}
    pages = []
    for page in root.iter('page'):
        for fs in page.iter('fontspec'):
            fonts[fs.get('id')] = {'size': int(fs.get('size')), 'family': fs.get('family'), 'color': fs.get('color')}
        items = []
        for t in page.iter('text'):
            txt = EF.clean(''.join(t.itertext()))
            if not txt:
                continue
            items.append({'top': int(t.get('top')), 'left': int(t.get('left')), 'height': int(t.get('height')),
                          'width': int(t.get('width')), 'font': t.get('font'), 'text': txt})
        items.sort(key=lambda i: (i['top'], i['left']))
        items = EF.attach_rupee(items)
        items.sort(key=lambda i: (i['top'] + i['height'], i['left']))
        lines = []
        for it in items:
            base = it['top'] + it['height']
            if lines and (abs(lines[-1]['base'] - base) <= 3 or abs(lines[-1]['top'] - it['top']) <= 3):
                lines[-1]['parts'].append(it)
            else:
                lines.append({'top': it['top'], 'base': base, 'parts': [it]})
        out = []
        for ln in lines:
            parts = sorted(ln['parts'], key=lambda p: p['left'])
            weight = collections.Counter()
            for p in parts:
                weight[p['font']] += len(p['text'])
            out.append({'top': min(p['top'] for p in parts), 'left': parts[0]['left'], 'font': weight.most_common(1)[0][0],
                        'fonts': [p['font'] for p in parts], 'parts': [p['text'] for p in parts],
                        'text': EF.clean(' '.join(p['text'] for p in parts))})
        out.sort(key=lambda l: l['top'])
        pages.append({'number': int(page.get('number')), 'height': int(page.get('height')), 'lines': out})
    return pages, fonts


def drop_footnote_marks(ln, fonts):
    """Superscript footnote references ("houses7") are not part of CAG's sentence."""
    size = fonts[ln['font']]['size']
    keep = [i for i, (t, f) in enumerate(zip(ln['parts'], ln['fonts']))
            if not (re.fullmatch(r'\d{1,2}', t) and fonts[f]['size'] <= 0.75 * size and len(ln['parts']) > 1)]
    if len(keep) == len(ln['parts']):
        return ln
    ln = dict(ln)
    ln['parts'] = [ln['parts'][i] for i in keep]
    ln['fonts'] = [ln['fonts'][i] for i in keep]
    ln['text'] = EF.clean(' '.join(ln['parts']))
    return ln


def flat_lines(path):
    pages, fonts = load2(path)
    EF.mark_body(pages, fonts)
    out = []
    for pg in pages:
        cnt = collections.Counter()
        for ln in pg['lines']:
            cnt[ln['font']] += len(ln['text'])
        bf = fonts[cnt.most_common(1)[0][0]] if cnt else None
        toc = any(EF.TOC_PAGE.search(ln['text']) for ln in pg['lines'])
        for ln in pg['lines']:
            if EF.is_running(ln, pg) or (ln['top'] > pg['height'] - 150 and re.fullmatch(r'\d{1,3}|[ivxlc]{1,6}', ln['text'])):
                continue
            ln = drop_footnote_marks(ln, fonts)
            d = dict(ln, page=pg['number'], toc=toc, size=fonts[ln['font']]['size'])
            d['has_body'] = bool(bf) and any(fonts[f]['family'] == bf['family'] and fonts[f]['size'] == bf['size'] for f in ln['fonts'])
            parts = ln['parts']
            d['glyph'] = bool(parts) and is_glyph(parts[0])
            if d['glyph']:
                d['rest'] = EF.clean(' '.join(parts[1:]))
                d['rest_left'] = ln['left']  # refined below
            out.append(d)
    return out, pages, fonts


def text_left(ln):
    """Left edge of the text after a bullet glyph / enumerator: the left of
    the second part of the line (parts are merged in left order)."""
    return ln.get('text_left')


def prep(L, path):
    """Attach the left edge of the text that follows a leading glyph."""
    import xml.etree.ElementTree as ET
    root = ET.parse(path).getroot()
    lefts = {}
    for page in root.iter('page'):
        n = int(page.get('number'))
        for t in page.iter('text'):
            txt = EF.clean(''.join(t.itertext()))
            if txt:
                lefts.setdefault((n, int(t.get('top')) // 4), []).append((int(t.get('left')), txt))
    # a glyph set a few pixels above the first word is its own line: join them
    merged = []
    for k, ln in enumerate(L):
        if ln['glyph'] and not ln['rest'] and k + 1 < len(L):
            nx = L[k + 1]
            if nx['page'] == ln['page'] and 0 <= nx['top'] - ln['top'] <= 10 and nx['left'] > ln['left'] and not nx['glyph']:
                nx['glyph'], nx['rest'], nx['text_left'] = True, nx['text'], nx['left']
                continue
        merged.append(ln)
    L[:] = merged
    for ln in L:
        if ln.get('text_left') is not None:
            continue
        if ln['glyph'] or (ln['parts'] and (ENUM.match(ln['parts'][0]) or ITEM_NO.match(ln['parts'][0]))):
            cand = []
            for dt in (-1, 0, 1):
                cand += lefts.get((ln['page'], ln['top'] // 4 + dt), [])
            cand = sorted(c for c in cand if c[0] > ln['left'] + 3 and abs(c[0] - ln['left']) < 400)
            ln['text_left'] = cand[0][0] if cand else ln['left'] + 20
    return L


def join(texts):
    out = ''
    for t in texts:
        if out.endswith('-') and out[-2:-1].isalnum() and t[:1].isalpha():
            out += t
        else:
            out = (out + ' ' + t) if out else t
    return out


def close_quotes(text):
    """A quote mark that stands alone between spaces is an opening one when
    nothing is open and a closing one otherwise; take the space off its inside."""
    out = []
    open_ = False
    i = 0
    while i < len(text):
        c = text[i]
        lone = c == "'" and (i == 0 or text[i - 1] in ' (') and text[i + 1:i + 2] == ' '
        lone_close = c == "'" and text[i - 1:i] == ' ' and (i + 1 == len(text) or text[i + 1] in ' .,;:)')
        if open_ and lone_close:
            while out and out[-1] == ' ':
                out.pop()
            out.append(c)
            open_ = False
        elif not open_ and lone:
            out.append(c)
            i += 1
            while i < len(text) and text[i] == ' ':
                i += 1
            open_ = True
            continue
        else:
            out.append(c)
        i += 1
    return ''.join(out)


def finish(text, vocab):
    text = EF.rupee(EF.clean(text))
    text = EF.join_split_words(text, vocab)
    text = re.sub(r'\s+([.,;:)])', r'\1', text)
    text = re.sub(r'\(\s+', '(', text)
    # quotes set in a different font come out spaced ("under ' Janani Yojana '")
    text = close_quotes(text)
    return re.sub(r'\s+', ' ', text).strip()


# --- chapters and departments --------------------------------------------
def annotate(L):
    """Add the chapter title and the department heading in force to each line."""
    chapter = dept = chapter_no = ''
    best = {}
    i = 0
    while i < len(L):
        ln = L[i]
        t = ln['text']
        cm = CH.match(t)
        if cm and not ln['toc'] and ln['page'] > 4:
            title = cm.group(2)
            j = i + 1
            while j < len(L) and L[j]['page'] == ln['page'] and EF.is_caps(L[j]['text']) and j - i <= 3 \
                    and not EF.DEPT.search(L[j]['text']) and L[j]['top'] - L[j - 1]['top'] < 130:
                title += ' ' + L[j]['text']
                j += 1
            num = cm.group(1).upper()
            new = EF.clean(re.sub('[\ue000-\uf8ff]', '', title))
            if re.match(r'^(\S ){5}', new):  # letter-spaced divider page
                new = ''
            if len(new) > len(best.get(num, '')):
                best[num] = new
            for k in range(i, j):
                L[k]['chapter_no'], L[k]['dept'], L[k]['is_chapter'] = num, '', True
            chapter_no, dept = num, ''
            i = j
            continue
        if not ln['body'] and EF.is_caps(t) and not EF.PARA_INLINE.match(t) and not ln['toc']:
            j = i
            parts = []
            while j < len(L) and L[j]['font'] == ln['font'] and L[j]['page'] == ln['page'] \
                    and EF.is_caps(L[j]['text']) and not EF.PARA_INLINE.match(L[j]['text']) \
                    and (j == i or L[j]['top'] - L[j - 1]['top'] < 32):
                parts.append(L[j]['text'])
                j += 1
            name = EF.clean(' '.join(parts))
            if EF.DEPT.search(name) and len(name) < 200:
                dept = name
                for k in range(i, j):
                    L[k]['chapter_no'], L[k]['dept'] = chapter_no, dept
                i = j
                continue
        ln['chapter_no'], ln['dept'] = chapter_no, dept
        i += 1
    for ln in L:
        ln['chapter'] = best.get(ln.get('chapter_no', ''), '')
    return L


# --- blocks ---------------------------------------------------------------
def stops(ln):
    t = ln['text']
    return bool(ln.get('is_chapter') or CH.match(t) or SIGN.match(t) or HEAD.match(t) or BOX.match(t)
                or (NUMBERED.match(t) and not ln['body']))


def collect(L, i, left, first_text, first_size, font=None, max_gap=1.75):
    """Continuation lines of a block whose text starts at `left`: same left,
    body font (or `font`), tight line pitch (or the top of the next page)."""
    texts = [first_text]
    pitches = []
    j = i + 1
    last = L[i]
    while j < len(L):
        ln = L[j]
        if ln['size'] <= first_size - 2 and ln['page'] == last['page'] and not stops(ln):
            j += 1  # a footnote at the foot of the page, between the block and its continuation
            continue
        if stops(ln) or BACKREF.match(ln['text']) or item_start(ln):
            break
        if font == 'nonbody':
            if ln['body'] and not (set(ln['fonts']) & set(L[i]['fonts'])):
                break
        elif not (ln['body'] or ln['has_body'] or ln['font'] == (font or L[i]['font']) or set(ln['fonts']) & set(L[i]['fonts'])):
            break
        dx = ln['left'] - left
        if abs(dx) > 4 and not (4 < dx <= 14 and re.match(r'\d', ln['text'])):
            break
        if ln['page'] == last['page']:
            limit = max_gap * first_size
            if len(pitches) >= 2:  # lines seen so far fix the leading; a bigger step is a paragraph break
                limit = min(limit, 1.3 * sorted(pitches)[len(pitches) // 2])
            if ln['top'] - last['top'] > limit:
                break
            pitches.append(ln['top'] - last['top'])
        if ln['page'] != last['page'] and ln['page'] != last['page'] + 1:
            break
        texts.append(ln['text'])
        last = ln
        j += 1
    return texts, last, j


def sections(L):
    """(index, number, title) of every section heading outside the contents."""
    out = []
    for i, ln in enumerate(L):
        m = None if ln['toc'] else HEAD.match(ln['text'])
        if m:
            out.append((i, m.group(1), m.group(2)))
    return out


def toc_entries(L, first_chapter_page):
    out = []
    for ln in L:
        if ln['page'] >= first_chapter_page:
            break
        m = TOC_ENTRY.match(ln['text'])
        if m:
            out.append((m.group(2), m.group(1)))
        else:
            m2 = re.match(r'^(' + NUM + r')\s+(Conclusions?|Recommendations?|Conclusion and [Rr]ecommendations?)\s+\d{1,3}$', ln['text'])
            if m2:
                out.append((m2.group(1), m2.group(2)))
    return out


def kind_of(title):
    t = title.lower()
    return 'recommendation' if 'recommend' in t and 'conclusion' not in t else \
        ('conclusion' if t.startswith('conclusion') and 'recommend' not in t else 'both')


def first_chapter_page(L):
    for ln in L:
        if ln.get('is_chapter') and not ln['toc'] and ln['page'] > 5:
            return ln['page']
    return 10


# --- readers --------------------------------------------------------------
ITEM_NO = re.compile(r'^\d{1,2}\.$')


def item_start(ln):
    """(label, text) when the line opens a list item: a bullet glyph, "(i)" or "1."."""
    parts = ln['parts']
    if not parts:
        return None
    if ln['glyph']:
        return ('', ln['rest'])
    if (ENUM.match(parts[0]) or ITEM_NO.match(parts[0])) and len(parts) > 1:
        return (parts[0], EF.clean(' '.join(parts[1:])))
    return None


def label_no(label):
    inner = label.strip('().')
    return ROMAN.get(inner) or (int(inner) if inner.isdigit() else None)


def list_items(L, h):
    """Items of the list under the heading at index h:
    [(label, texts, first, last, lead)]. A lead-in sentence ("Government may
    consider:") is kept apart from the items."""
    j = h + 1
    lead = []
    while j < len(L) and not item_start(L[j]) and not stops(L[j]) and len(lead) < 3 \
            and L[j]['page'] - L[h]['page'] <= 1 and not L[j]['toc']:
        lead.append(L[j]['text'])
        j += 1
    if not (lead and lead[-1].endswith(':') and j < len(L) and item_start(L[j])):
        lead = []
        j = h + 1
    items = []
    while j < len(L):
        st = item_start(L[j])
        if not st:
            break
        ln = L[j]
        texts, last, j2 = collect(L, j, ln['text_left'], st[1], ln['size'])
        items.append((st[0], texts, ln, last, ' '.join(lead)))
        j = j2
    return items


def inline_recs(L, h, end):
    """"Recommendation: ..." paragraphs between h and end (SFAR, merged
    sections), with the "(Paragraphs ...)" back-reference that follows."""
    out = []
    j = h + 1
    while j < end:
        ln = L[j]
        if re.match(r'^Recommendations?\s*:', ln['text']):
            texts, last, j2 = collect(L, j, ln['left'], ln['text'], ln['size'], font='nonbody')
            ref = ''
            if j2 < end and BACKREF.match(L[j2]['text']):
                ref = L[j2]['text']
                j2 += 1
            out.append((texts, ln, last, ref))
            j = j2
        else:
            j += 1
    return out


def conclusion_block(L, h):
    """The paragraph(s) under a "Conclusion" heading: body lines at the left
    of the first line (or of its bullets), tight enough to belong together."""
    j = h + 1
    first = L[j]
    texts = []
    left = None
    last = first
    while j < len(L):
        ln = L[j]
        if ln['size'] <= first['size'] - 2 and ln['page'] == last['page'] and not stops(ln):
            j += 1
            continue
        if stops(ln) or BACKREF.match(ln['text']) or not (ln['body'] or ln['has_body'] or ln['font'] == first['font']):
            break
        if ln['page'] == last['page'] and ln['top'] - last['top'] > 2.6 * first['size']:
            break
        if ln['page'] not in (last['page'], last['page'] + 1):
            break
        if ln['glyph']:
            left = ln['text_left']
            texts.append(ln['rest'])
        elif left is None:
            left = ln['left']
            texts.append(ln['text'])
        elif abs(ln['left'] - left) <= 4 or (texts and abs(ln['left'] - first['left']) <= 4) \
                or (4 < ln['left'] - left <= 14 and re.match(r'\d', ln['text'])):
            texts.append(ln['text'])
        else:
            break
        last = ln
        j += 1
    return texts, first, last


def box_items(L):
    """Boxed "Recommendation N:" items: [(n, texts, first, last)]."""
    out = []
    for i, ln in enumerate(L):
        if ln['toc']:
            continue
        m = BOX.match(ln['text'])
        if not m or ln['glyph']:
            continue
        n = int(m.group(1))
        if m.group(2):
            texts, last, _ = collect(L, i, ln['left'], m.group(2), ln['size'], font=ln['font'])
            out.append((n, texts, ln, last))
            continue
        if i + 1 >= len(L):
            continue
        nx = L[i + 1]
        if nx['page'] > ln['page'] + 1:
            continue
        texts, last, _ = collect(L, i + 1, nx['left'], nx['text'], nx['size'], font=nx['font'])
        out.append((n, texts, ln, last))
    return out


def ref_numbers(text):
    """Paragraph numbers named in a back-reference "(Paragraphs 3.4.1 (a) and 3.4.1(b))"."""
    out = []
    for m in re.finditer(r'\b(\d{1,2}(?:\.\d{1,2}){1,4})', text):
        if m.group(1) not in out:
            out.append(m.group(1))
    return out


def overview_items(L):
    """Bullets of a revenue report's Overview that end "(Paragraph x.y)":
    [(heading, texts, first, last, refs_text)]."""
    start = None
    for i, ln in enumerate(L):
        if not ln['toc'] and ln['text'].upper() == 'OVERVIEW' and ln['page'] > 3 and ln['text'] == 'OVERVIEW':
            start = i
            break
    if start is None:
        return []
    end = len(L)
    for i in range(start + 1, len(L)):
        if L[i].get('is_chapter'):
            end = i
            break
    out = []
    heading = ''
    j = start + 1
    while j < end:
        ln = L[j]
        parts = ln['parts']
        hm = ROMAN_HEAD.match(ln['text']) if not ln['glyph'] else None
        if hm:
            heading = EF.clean(re.sub('[\ue000-\uf8ff]', '', ln['text']))
            j += 1
            continue
        st = item_start(ln) if ln['glyph'] else None
        if st:
            texts, last, j2 = collect(L, j, ln['text_left'], st[1], ln['size'], max_gap=2.2)
            ref = ''
            k = j2
            if k < end and L[k]['text'].startswith('(Paragraph'):
                ref = L[k]['text']
                while not ref.rstrip().endswith(')') and k + 1 < end:
                    k += 1
                    ref += ' ' + L[k]['text']
                k += 1
            out.append((heading, texts, ln, last, ref))
            j = k
            continue
        j += 1
    return out


# --- checks ---------------------------------------------------------------
def words_on_pages(text, pages_txt, p0, p1):
    hay = ' '.join(pages_txt[p0 - 1:p1])
    return EF.on_page(text, hay)


QUANTITY = {'cubic', 'metric', 'tonnes', 'mt', 'litres', 'units', 'households', 'persons', 'people', 'beneficiaries',
            'students', 'trees', 'saplings', 'inter-state', 'migrant', 'workers', 'cases', 'farmers', 'hectares'}
BARE_AMOUNT = re.compile(r'(?<![₹\d.,])(\d[\d,]*(?:\.\d+)?)\s(crore|lakh)\b(?:\s+([A-Za-z-]+))?')


def bare_amounts(text):
    return [m for m in BARE_AMOUNT.finditer(text) if (m.group(3) or '').lower() not in QUANTITY]


def restore_all(text):
    """Revenue reports: every crore/lakh figure is a rupee amount, and one
    report's text layer drops the rupee sign altogether."""
    return BARE_AMOUNT.sub(lambda m: ('' if (m.group(3) or '').lower() in QUANTITY else '₹') + m.group(0), text)


def audit_title(L, h, num):
    """Title of the audit a section belongs to in a mixed report: the
    two-level heading ("2.1 Road Safety System in Tamil Nadu") above it."""
    prefix = '.'.join(num.split('.')[:2])
    pat = re.compile(r'^' + re.escape(prefix) + r'\s+(\S.*)$')
    for i in range(h, -1, -1):
        ln = L[i]
        m = pat.match(ln['text'])
        if m and not ln['toc'] and not ln['body'] and not ln['glyph'] and not re.search(r'\s\d{1,3}$', ln['text']):
            parts = [m.group(1)]
            j = i + 1
            while j < h and L[j]['font'] == ln['font'] and L[j]['page'] == ln['page'] and L[j]['top'] - L[j - 1]['top'] < 32 \
                    and not NUMBERED.match(L[j]['text']):
                parts.append(L[j]['text'])
                j += 1
            return EF.clean(' '.join(parts))
    return ''


def para_heading(L, ref, after):
    pat = re.compile(r'^' + re.escape(ref) + r'[A-Z]?\.?\s+\S')
    for i in range(after, len(L)):
        if not L[i]['toc'] and pat.match(L[i]['text']) and not L[i]['glyph']:
            return i
    return None


def para_pages(L, i, ref):
    depth = len(ref.split('.'))
    p0 = L[i]['page']
    last = p0
    for k in range(i + 1, len(L)):
        if L[k]['page'] > p0 + 15:
            break
        m = re.match(r'^(\d{1,2}(?:\.\d{1,2}){1,4})[A-Z]?\.?\s+[A-Z]', L[k]['text'])
        if m and len(m.group(1).split('.')) <= depth and m.group(1) != ref and not L[k]['glyph']:
            break
        last = L[k]['page']
    return p0, last


def amount_tokens(text):
    return [m.group(1).replace(',', '') for m in re.finditer(r'₹\s?(\d[\d,]*(?:\.\d+)?)\s(?:crore|lakh)', text)]


def tax_slugs(heading):
    key = re.sub(r'^(?:[IVX]+|\d+)\s+', '', heading).strip().lower().replace('goods and service tax', 'goods and services tax')
    return REVENUE_DEPT.get(key)


# --- per report -------------------------------------------------------------
def read_report(rid, cfg, work, meta, log):
    path = os.path.join(work, rid + '.xml')
    L, _, _ = flat_lines(path)
    prep(L, path)
    annotate(L)
    txt = open(os.path.join(work, rid + '.txt'), encoding='utf-8', errors='replace').read()
    pages_txt = txt.split('\f')
    vocab = EF.vocabulary(txt)
    mode = cfg['mode']
    reg_slugs = meta['departmentSlugs']
    items = []
    problems = []

    def add(kind, texts, a, b, section, para='', title='', refs=None, ref_page=None, slugs=None, department='', raw_fix=None,
            chapter=None):
        text = finish(join(texts), vocab)
        for r_, old, new in RUPEE_FIX:
            if r_ == rid:
                text = text.replace(old, new)
        if raw_fix:
            text = raw_fix(text)
        if kind == 'recommendation':
            text = re.sub(r'^Recommendations?\s*:\s*', '', text)
        it = {'kind': kind, 'para': para, 'title': title, 'section': section, 'chapter': a.get('chapter', '') if chapter is None else chapter,
              'department': department, 'pdfPage': a['page'], 'summary': text, 'amountsCr': EF.amounts(text),
              'departmentSlugs': slugs if slugs is not None else list(reg_slugs)}
        if b['page'] > a['page']:
            it['pdfPageEnd'] = b['page']
        if refs:
            it['refParas'] = refs
        if ref_page:
            it['refPdfPage'] = ref_page
        items.append(it)
        return it

    def slugs_for(ln, num):
        if cfg['dept'] == 'registry':
            return list(reg_slugs), ''
        slugs = HEADING_SLUGS.get((rid, num))
        if slugs is None:
            problems.append(f'{rid} {num}: no department mapping for heading {ln["dept"]!r} (auto: {EF.department_slugs(ln["dept"])})')
            return None, ln['dept']
        return slugs, ln['dept']

    toc = toc_entries(L, first_chapter_page(L))
    secs = sections(L)
    printed = PRINTED_COUNT.search(txt)
    printed = int(printed.group(1)) if printed else None

    if mode in ('bullets', 'sfar'):
        body_secs = set()
        for k, (h, num, title) in enumerate(secs):
            body_secs.add((num, title.lower()))
            low = title.lower()
            sec_name = f'{num} {title}'
            if (rid, num) in NO_LIST:
                continue
            slugs, dept = slugs_for(L[h], num)
            if low.startswith('conclusion') and 'recommend' not in low:
                if mode == 'sfar':
                    continue
                texts, a, b = conclusion_block(L, h)
                if not texts:
                    problems.append(f'{rid} {num}: empty conclusion')
                elif slugs is not None:
                    add('conclusion', texts, a, b, sec_name, para=num, slugs=slugs, department=dept,
                        chapter=audit_title(L, h, num) if cfg['dept'] == 'heading' else None)
                continue
            if 'recommend' in low and 'conclusion' not in low:
                lst = list_items(L, h)
                if not lst:
                    if (rid, num) not in NO_LIST:
                        problems.append(f'{rid} {num}: "{title}" has no list items')
                    continue
                labels = [label_no(x[0]) for x in lst if x[0]]
                if labels and labels != list(range(1, len(lst) + 1)):
                    problems.append(f'{rid} {num}: item labels {[x[0] for x in lst]} are not 1..{len(lst)}')
                if slugs is None:
                    continue
                for label, texts, a, b, lead in lst:
                    add('recommendation', texts, a, b, sec_name, para=num, title=lead, slugs=slugs, department=dept,
                        chapter=audit_title(L, h, num) if cfg['dept'] == 'heading' else None)
            else:  # "Conclusion and recommendations" (SFAR)
                end = len(L)
                starts = {s_[0] for s_ in secs}
                for j in range(h + 1, len(L)):
                    if L[j].get('is_chapter') or j in starts:
                        end = j
                        break
                for texts, a, b, ref in inline_recs(L, h, end):
                    refs = ref_numbers(ref) if ref else None
                    rp = None
                    if refs:
                        hi = para_heading(L, refs[0], 0)
                        rp = L[hi]['page'] if hi is not None else None
                    add('recommendation', texts, a, b, sec_name, para=num, slugs=slugs, department=dept, refs=refs, ref_page=rp)
        # table of contents <-> body
        for n, t in toc:
            if (rid, n, t) in TOC_ALIAS:
                log.append(f'{rid}: contents print "{n} {t}", the body prints "{TOC_ALIAS[(rid, n, t)]} {t}" (CAG numbering slip)')
        if toc:
            tset = {(TOC_ALIAS.get((rid, n, t), n), t.lower()) for n, t in toc}
            missing = tset - body_secs
            extra = body_secs - tset
            if missing:
                problems.append(f'{rid}: contents list {sorted(missing)} but the body has no such section')
            if extra and rid not in TOC_PARTIAL:
                problems.append(f'{rid}: body has {sorted(extra)} not in the contents')
        else:
            log.append(f'{rid}: contents list no Conclusion/Recommendations entries; sections taken from the body ({len(body_secs)})')
        recs = [i for i in items if i['kind'] == 'recommendation']
        if printed is not None and len(recs) != printed and REVIEWED_COUNT.get(rid) == (printed, len(recs)):
            log.append(f'{rid}: prints "We have made {printed} recommendations"; the chapters list {len(recs)} distinct ones, all kept (reviewed)')
        elif printed is not None and len(recs) != printed:
            log.append(f'EXCLUDED {rid}: prints "We have made {printed} recommendations" but the chapters list {len(recs)}; its recommendations are left out')
            items[:] = [i for i in items if i['kind'] != 'recommendation']
        elif printed is not None:
            log.append(f'{rid}: {len(recs)} recommendations = printed count {printed}')
    if mode in ('boxed', 'revenue'):
        boxes = box_items(L)
        runs = []
        recs = []
        for n, texts, a, b in boxes:
            if n == 1:
                runs.append([])
            if not runs:
                problems.append(f'{rid}: recommendation {n} before recommendation 1')
                runs.append([])
            runs[-1].append(n)
            ch = a.get('chapter', '')
            if cfg['dept'] == 'tax':
                slugs = tax_slugs(ch)
                if not slugs:
                    problems.append(f'{rid} Recommendation {n} (page {a["page"]}): no department for tax heading {ch!r}')
                    continue
            else:
                slugs = list(reg_slugs)
            recs.append((texts, a, b, f'Recommendation {n}', slugs))
        for r in runs:
            if r != list(range(1, len(r) + 1)):
                problems.append(f'{rid}: recommendation numbers {r} are not 1..{len(r)}')
        if printed is not None and len(boxes) != printed:
            log.append(f'EXCLUDED {rid}: prints {printed} recommendations but the body has {len(boxes)}')
        else:
            for texts, a, b, sec, slugs in recs:
                add('recommendation', texts, a, b, sec, slugs=slugs)
            log.append(f'{rid}: {len(boxes)} boxed recommendations in {len(runs)} run(s)' + (f' = printed count {printed}' if printed else ''))
    if mode == 'revenue':
        ov = overview_items(L)
        start_after = max((a['page'] for _, _, a, _, _ in ov), default=0)
        after = next((i for i, ln in enumerate(L) if ln['page'] > start_after and not ln['toc']), 0)
        for heading, texts, a, b, ref in ov:
            refs = ref_numbers(ref)
            slugs = tax_slugs(heading)
            if not refs:
                problems.append(f'{rid}: overview item on page {a["page"]} has no paragraph reference')
                continue
            if not slugs:
                problems.append(f'{rid}: overview item on page {a["page"]}: no department for tax heading {heading!r}')
                continue
            idx = [para_heading(L, r, after) for r in refs]
            if None in idx:
                problems.append(f'{rid}: overview item on page {a["page"]}: paragraph {refs[idx.index(None)]} not found in the body')
                continue
            it = add('overview', texts, a, b, heading, para=refs[0], refs=refs, ref_page=L[idx[0]]['page'], slugs=slugs,
                     raw_fix=restore_all)
            hay = ''
            for i_, r in zip(idx, refs):
                p0, p1 = para_pages(L, i_, r)
                hay += ' ' + ' '.join(pages_txt[p0 - 1:p1])
            hay = hay.replace(',', '')
            for tok in amount_tokens(it['summary']):
                if not re.search(r'(?<![\d.])' + re.escape(tok) + r'(?![\d])', hay):
                    why = EXCLUDE.get((rid, 'overview', refs[0]))
                    if why:
                        log.append(f'EXCLUDED {rid} overview item on page {a["page"]} ({heading}, paragraph {refs[0]}): {why}')
                        items.remove(it)
                    else:
                        problems.append(f'{rid}: overview item on page {a["page"]}: amount ₹{tok} not on paragraph(s) {refs}')
                    break
    for it in items:
        p1 = it.get('pdfPageEnd', it['pdfPage'])
        share = words_on_pages(it['summary'] + ' ' + it['title'], pages_txt, it['pdfPage'], p1)
        if share < 0.97:
            problems.append(f'{rid} {it["kind"]} {it["section"]} p{it["pdfPage"]}: only {share:.0%} of its words are on the cited page(s)')
        if mode != 'revenue':
            for m in bare_amounts(it['summary']):
                if m.group(0).rsplit(' ', 1)[0] in NOT_MONEY.get(rid, []) or any(
                        m.group(0).startswith(x) for x in NOT_MONEY.get(rid, [])):
                    continue
                problems.append(f'{rid} {it["kind"]} {it["section"]} p{it["pdfPage"]}: amount without rupee sign: {m.group(0)!r}')
    return items, problems


# --- second read of the 2024-25 State Finances Audit Report -------------------
def web_recommendations(work, section):
    """The recommendations CAG publishes as web pages for the same report: the
    list under <h2 id="section-X-Y"> in the chapter page saved as sep-chX.html."""
    import html as _html
    chapter = section.split('.')[0]
    path = os.path.join(work, f'sep-ch{chapter}.html')
    if not os.path.exists(path):
        return None
    page = open(path, encoding='utf-8', errors='replace').read()
    m = re.search(r'id="section-' + section.replace('.', '-') + r'">[^<]*</h2>\s*<[ou]l[^>]*>(.*?)</[ou]l>', page, re.S)
    if not m:
        return None
    out = []
    for li in re.findall(r'<li[^>]*>(.*?)</li>', m.group(1), re.S):
        t = _html.unescape(re.sub(r'<[^>]+>', '', li))
        t = re.sub(r'^\s*(\([ivx]+\)|\d+\.)\s*', '', t)
        out.append(norm_web(t))
    return out


def norm_web(t):
    t = t.replace('\u2019', "'").replace('\u2018', "'").replace('\u201c', '"').replace('\u201d', '"').replace('\xa0', ' ')
    return re.sub(r'\s+', ' ', t).strip()


def check_web(work, items, problems, log):
    by_sec = collections.OrderedDict()
    for it in items:
        if it['kind'] == 'recommendation':
            by_sec.setdefault(it['para'], []).append(norm_web(it['summary']))
    for sec, ours in by_sec.items():
        theirs = web_recommendations(work, sec)
        if theirs is None:
            problems.append(f'sep-sfar {sec}: web page of the report has no such recommendations list')
        elif theirs != ours:
            problems.append(f'sep-sfar {sec}: PDF and web page differ:\n    pdf: {ours}\n    web: {theirs}')
        else:
            log.append(f'sep-sfar {sec}: {len(ours)} recommendations identical in the PDF and on the published web page')


# --- merge ----------------------------------------------------------------
FIELDS = ['kind', 'para', 'title', 'section', 'chapter', 'department', 'departmentSlugs', 'pdfPage', 'pdfPageEnd',
          'summary', 'amountsCr', 'refParas', 'refPdfPage']


def main():
    args = [a for a in sys.argv[1:] if not a.startswith('--')]
    work, sources_path, out = args[:3]
    dry = '--dry' in sys.argv
    sources = json.load(open(sources_path))
    meta = {r['id']: r for r in sources['auditReports']}
    known = {d['slug'] for d in sources['departments']}
    doc = json.load(open(out))
    # idempotent: drop what an earlier run added
    for rep in doc['reports']:
        if rep.get('scanned'):  # rows of scanned reports come from ocr/more_build.py
            continue
        rep['findings'] = [f for f in rep['findings'] if f.get('kind', 'paragraph') == 'paragraph']
    by_id = {r['reportId']: r for r in doc['reports']}
    log, problems, counts = [], [], collections.OrderedDict()
    for rid, cfg in REPORTS.items():
        if rid not in meta:
            fail(f'{rid}: not in the registry')
        items, probs = read_report(rid, cfg, work, meta[rid], log)
        problems += probs
        if rid == 'sep-sfar':
            check_web(work, items, problems, log)
        for it in items:
            for s in it['departmentSlugs']:
                if s not in known:
                    problems.append(f'{rid}: unknown department {s}')
                if s not in meta[rid]['departmentSlugs']:
                    problems.append(f'{rid} {it["section"]}: {s} is not one of the registry slugs of the report')
        items = [it for _, it in sorted(enumerate(items), key=lambda p: (p[1]['pdfPage'], p[0]))]
        counts[rid] = collections.Counter(it['kind'] for it in items)
        if items:
            rep = by_id.get(rid)
            if rep is None:
                rep = {'reportId': rid, 'findings': []}
                doc['reports'].append(rep)
                by_id[rid] = rep
            for it in items:
                row = {k: it[k] for k in FIELDS if k in it and it[k] not in ('', None, [])}
                row.setdefault('amountsCr', [])
                rep['findings'].append(row)
    for line in log:
        print(line, file=sys.stderr)
    print('\nper report (recommendation / conclusion / overview):', file=sys.stderr)
    tot = collections.Counter()
    for rid, c in counts.items():
        tot.update(c)
        print(f'  {rid:9} {c["recommendation"]:3} {c["conclusion"]:3} {c["overview"]:3}', file=sys.stderr)
    print(f'  total     {tot["recommendation"]:3} {tot["conclusion"]:3} {tot["overview"]:3}', file=sys.stderr)
    if problems:
        print('\nPROBLEMS:', file=sys.stderr)
        for p in problems:
            print('  ' + p, file=sys.stderr)
        sys.exit(1)
    if dry:
        return
    doc['note'] = NOTE
    with open(out, 'w', encoding='utf-8') as fh:
        json.dump(doc, fh, ensure_ascii=False, indent=1)
        fh.write('\n')


NOTE = ("Audit findings from CAG reports on Tamil Nadu, as printed. Rows without a kind are compliance audit paragraphs: the "
        "paragraph title and the summary CAG prints at its head (rupee signs restored where the PDF font drops them; amounts "
        "are ₹ crore). Rows of kind recommendation, conclusion and overview are CAG's own recommendations, chapter conclusions "
        "of performance audits and the Overview findings of revenue and IT audit reports, copied verbatim and checked against the page they "
        "cite (scripts/cag-findings/extract_more.py). Reports marked scanned have no usable text layer: their summaries were "
        "read by OCR (two independent passes that agree word for word and number for number) and checked against the page image.")

if __name__ == '__main__':
    main()
