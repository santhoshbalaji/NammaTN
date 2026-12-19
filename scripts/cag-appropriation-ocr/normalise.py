#!/usr/bin/env python3
"""Turn tesseract OCR of a scanned CAG Appropriation Accounts volume into
text the strict Go parser (backend/internal/cagappropriation) can read.

    python3 -I normalise.py <ocr.txt[.gz]> <corrections.json> > clean.txt

<ocr.txt> is one page per form feed (tesseract --psm 6, 1-based page order).

Order of operations (deterministic, stdlib only):

 1. Corrections first. Each entry {page, find, replace, why} is applied to
    the RAW OCR text of that page; `find` must occur exactly once on the page
    or the run aborts. Every entry was checked against the page image.
 2. Generic rules, which only touch three kinds of line:
      * summary amount rows ("... Voted|Charged <6 amounts>", "Total ...",
        "Grand Total ...") on the summary pages,
      * grant table lines "Original ...", "Supplementary ...",
        "Amount surrendered during the year ...",
      * the debt headings "Debt Charges(All Charged)".
    In those lines only, tokens in the amount columns are normalised:
      - split Indian-grouped amounts are rejoined ("54,99, 73" -> "54,99,73",
        "4,23 ,08,58" -> "4,23,08,58"): a printed amount never ends or starts
        with a comma, so a token that does is half of one;
      - nil tokens (OCR of ".." : oe ee eo o. o- e° os es .- .e a we ...;
        letters o/e/a/s/w, dots, dashes, degree, plus; no digit) -> "..";
      - I or l inside / as an amount -> 1 ("I", "(-)I", "1,0l"); a lone "|"
        is the brace printed beside Original/Supplementary and is dropped;
      - "(~)", "(—)", "(–)" -> "(-)";
      - a token of digits and commas is kept exactly as printed, even when
        its grouping is odd ("44,713,79" is how CAG printed one figure):
        the parser drops the commas, so only the digits matter;
      - separator tokens made only of = — – _ ~ | - :
        on a summary row (which must hold exactly six amounts) they are
        dropped when the row already has six amounts; when the row has six
        tokens only by counting them, they stand for ".." (a baseline-dotted
        ".." OCRs as "_" or "_—"); otherwise the row is left untouched so the
        parser rejects it and a correction is needed. In a grant table line
        "|", "—", "–" and "=" are dropped, a bare "-" is kept (the parser
        pairs it with the next amount as a sign), and any other dash or
        underscore run ("_", "-_", "--") is a low-printed "..";
      - "Voted." -> "Voted"; a leading "—" or "=" glued to a summary amount
        is dropped (the accounts' sign is "(-)", never a bare dash).
    A grant table line whose first amount token is not an amount or ".."
    (prose such as "Original budget ...") is left untouched.
    Layout fixes: on a summary amount row a grant number OCR'd as "14," or
    without its dot ("38 Public ...") becomes "14." / "38."; after the
    summary, "Debt Charges(All Charged)" gets the space the parser's
    heading regexp wants.
 Older scans (2012-13 to 2015-16) add a few narrow rules, each commented
 where it is applied: on a six-token summary row a short digitless token is
 ".."; on an Original/Supplementary line italic "1"s ("vi", "i", "]"),
 lower-case ".." shapes, full stops or colons inside an amount, a "(-)"
 read as "(", "()" or "C", and a digitless last token in the saving column.
 Every one of these figures is cross-checked by the parser.
 Any amount token left in an invalid shape is left as is: the parser's
 cross-checks then fail and the page goes to the corrections file.
"""
import gzip
import json
import re
import sys

AMOUNT = re.compile(r'^(\([-+]\))?\d{1,2}(,\d\d)*$')
# Digits and commas as printed (CAG itself sometimes misplaces a comma,
# e.g. "44,713,79"); the parser drops the commas, so the value is the digits.
DIGITS = re.compile(r'^(\([-+]\))?\d([\d,]*\d)?$')
NIL = re.compile(r'^(?=.*[oe°a.])[oes°aw.:+«\-]{1,4}$')
# On a summary row (exactly six amount columns) the 2012-13 to 2015-16 scans
# print ".." in shapes like "=.", "=s", "ss", "-—.", "-_.", "==", "=o.":
# any short token made only of dot/dash/equals marks and the letters o, e,
# s, a, w (no digit, no other letter) is a "..". The row must still come out
# with exactly six amounts or it is left for the corrections file.
SUMMARY_NIL = re.compile(r'^[=.\-—–_~:;°«*oesaw]{1,4}$')
JUNK = re.compile(r'^[=—–_~|\-]+$')
SIGN = re.compile(r'^\((?:~|—|–)\)')
CONFUSABLE_ONE = re.compile(r'^(\([-+]\))?[\dIl]{1,2}(,[\dIl]{2})*$')
KIND = re.compile(r'^(.*?)\b(Voted|Charged)\.?(?=\s|$)(.*)$')
TOTAL_ROW = re.compile(r'^(\s*(?:Grand Total|Total Voted|Total Charged))(\s.*)$')
GRANT_LINE = re.compile(r'^(\s*(?:Original|Supplementary|Amount surrendered during the year))(\b.*)$')
DEBT_HEAD = re.compile(r'^(\s*(?:Debt Charges|Public Debt - Repayment))\s*(\(All Charged\).*)$')


def rejoin(toks):
    """Join halves of an Indian-grouped amount split by a space."""
    out = []
    for t in toks:
        if out and out[-1].endswith(',') and re.match(r'^\d\d(,\d\d)*,?$', t):
            out[-1] += t
        elif out and t.startswith(',') and re.match(r'^,\d\d(,\d\d)*$', t) and \
                re.match(r'^(\([-+]\))?\d{1,2}(,\d\d)*$', out[-1]):
            out[-1] += t
        else:
            out.append(t)
    return out


def classify(t, summary):
    """Return (kind, token): kind is 'amt', 'nil', 'junk' or 'raw'."""
    if summary:
        t2 = re.sub(r'^[—=]+(?=\d)', '', t)
        t = t2
    t = SIGN.sub('(-)', t)
    if AMOUNT.match(t) or DIGITS.match(t):
        return 'amt', t
    if t in ('I', 'l'):
        return 'amt', '1'
    if CONFUSABLE_ONE.match(t) and any(c in t for c in 'Il'):
        return 'amt', t.replace('I', '1').replace('l', '1')
    if t == 'Nil':
        return 'amt', t
    if summary and SUMMARY_NIL.match(t) and not JUNK.match(t):
        return 'nil', '..'
    if JUNK.match(t):
        if not summary and t == '-':
            return 'raw', t
        if summary or '|' in t or t in ('—', '–', '='):
            return 'junk', t
        # In a grant table the only separator is the brace "|"; a
        # dash/underscore run there ("_", "-_", "--") is a ".." whose dots
        # OCR'd low. A bare "-" is left alone (the parser may pair it with
        # the next amount as a sign).
        return 'nil', '..'
    if NIL.match(t):
        return 'nil', '..'
    return 'raw', t


def norm_tokens(tail, summary):
    toks = rejoin(tail.split())
    return [classify(t, summary) for t in toks]


def summary_row(prefix, tail):
    """Return the six normalised amounts of a summary row, or None."""
    cl = norm_tokens(tail, True)
    # A row of exactly six tokens whose unreadable ones hold no digit (the
    # 2015-16 scan prints ".." in shapes like "Fe", "PF", "‘i", "aia"):
    # those tokens are "..". A wrong guess cannot pass: the row must still
    # add up to Total Voted/Charged and match the grant's own table.
    if len(cl) == 6 and all(k != 'raw' or (len(v) <= 4 and not re.search(r'\d', v)) for k, v in cl):
        cl = [('nil', '..') if k == 'raw' else (k, v) for k, v in cl]
    if any(k == 'raw' for k, _ in cl):
        return None
    real = [v for k, v in cl if k in ('amt', 'nil')]
    if len(real) == 6:
        return real
    if len(cl) == 6:
        return [v if k != 'junk' else '..' for k, v in cl]
    return None


def fix_summary_line(l):
    m = TOTAL_ROW.match(l)
    if m:
        six = summary_row(m.group(1), m.group(2))
        return l if six is None else m.group(1) + '  ' + '  '.join(six)
    m = KIND.match(l)
    if not m:
        return l
    prefix, kind, tail = m.groups()
    six = summary_row(prefix, tail)
    if six is None:
        return l
    # Grant number printed "14," or with no full stop at all.
    prefix = re.sub(r'^(\s*\d{1,2})[,.]?(\s+[A-Z])', r'\1.\2', prefix)
    return prefix + kind + '  ' + '  '.join(six)


# Original/Supplementary lines only (every figure on them is cross-checked
# against the summary by the parser): the 2012-13 to 2015-16 scans print
# small italic charged figures that OCR as "vi", "vA", "i", "]" (a 1) and
# print ".." in shapes OCR reads as short lower-case "words" ("ce", "c-",
# "ahd", "and", "idid", "ran", "**"); a full stop inside an amount
# ("2,.49,17,55", "8,73,27.48", "5.40") is a comma (the accounts have no
# decimals). A wrong guess cannot pass: the parser rejects any block whose
# figures do not add up and match the summary.
TABLE_ONE = re.compile(r'^(\(-\)|-)?(vi|vA|i|\])$')
TABLE_NEG = re.compile(r'^(?:\(\)?|\(~\)?|C)(\d[\d,]*)$')
TABLE_NIL = re.compile(r'^[a-z\-.=_~:;°«*]{1,4}$')
DOT_COMMA = re.compile(r'^(\([-+]\)|-)?\d[\d,.]*\d$')


def table_token(c):
    k, t = c
    if k != 'raw':
        return c
    # The "(-)" sign of a saving read as "(", "()", "(~" or "C" ("(1",
    # "()7", "C1") — 2015-16 scan.
    m = TABLE_NEG.match(t)
    if m and DIGITS.match(m.group(1)):
        return ('amt', '(-)' + m.group(1))
    # A colon inside an amount ("2:27", "75:53") is a comma.
    if re.match(r'^\d[\d,:]*\d$', t) and ':' in t:
        return ('amt', t.replace(':', ','))
    m = TABLE_ONE.match(t)
    if m:
        return ('amt', ('(-)' if m.group(1) else '') + '1')
    if DOT_COMMA.match(t) and '.' in t:
        t2 = re.sub(r',?\.,?', ',', t)
        if DIGITS.match(t2.lstrip('-')) or DIGITS.match(t2):
            return ('amt', t2 if not t2.startswith('-') else '(-)' + t2[1:])
    if TABLE_NIL.match(t) and t != '-':
        return ('nil', '..')
    return c


def fix_grant_line(l):
    m = GRANT_LINE.match(l)
    if not m:
        return l
    head, tail = m.groups()
    if head.strip().startswith('Amount surrendered'):
        # Only the last token (the amount) is read; any words before it
        # ("(March 2024 )") are kept as printed.
        toks = [t for t in rejoin(tail.split()) if not JUNK.match(t)]
        if not toks:
            return l
        k, v = classify(toks[-1], False)
        if k == 'amt':
            toks[-1] = v
        return head + '  ' + '  '.join(toks)
    cl = [table_token(c) for c in norm_tokens(tail, False) if c[0] != 'junk']
    # A bare "-" directly before a nil token is the first half of one ".."
    # ("- oe"), so the two are one ".."; before a signed amount ("5  -  -5")
    # it is not a sign either (a sign never precedes another sign) but a
    # small italic ".." the OCR read as a dash.
    for i, (k, v) in enumerate(cl[:-1]):
        nk, nv = cl[i + 1]
        if k == 'raw' and v == '-' and nk == 'nil':
            cl[i] = ('drop', '')
        elif k == 'raw' and v == '-' and (nv.startswith('-') or nv.startswith('(')):
            cl[i] = ('nil', '..')
    cl = [c for c in cl if c[0] != 'drop']
    # Original and supplementary are never negative: a leading bare "-" is
    # a ".." whose dots OCR'd as a dash.
    if cl and cl[0] == ('raw', '-') and len(cl) > 1 and cl[1][0] in ('amt', 'nil'):
        cl[0] = ('nil', '..')
    if len(cl) == 1 and cl[0] == ('raw', '-'):
        cl[0] = ('nil', '..')
    # A bare "-" as the last token (the saving column) signs nothing: the
    # saving printed ".." (total equals actual).
    if len(cl) > 1 and cl[-1] == ('raw', '-'):
        cl[-1] = ('nil', '..')
    # Supplementary line, four columns: a digitless last token ("Pr",
    # "Be", "on") in the saving column is a ".." (2015-16 scan).
    if head.strip() == 'Supplementary' and len(cl) == 4 and cl[-1][0] == 'raw' and \
            len(cl[-1][1]) <= 3 and not re.search(r'\d', cl[-1][1]):
        cl[-1] = ('nil', '..')
    if not cl or cl[0][0] not in ('amt', 'nil'):
        return l  # prose ("Original budget ..."), not a table line
    return head + '  ' + '  '.join(v for _, v in cl)


def summary_pages(pages):
    """1-based page numbers from the first 'SUMMARY OF' to 'Grand Total'."""
    start = next(i for i, p in enumerate(pages) if 'SUMMARY OF' in p)
    end = next(i for i in range(start, len(pages)) if 'Grand Total' in pages[i])
    return set(range(start, end + 1))


def main():
    ocr, corr_path = sys.argv[1], sys.argv[2]
    opener = gzip.open if ocr.endswith('.gz') else open
    with opener(ocr, 'rt', encoding='utf-8') as f:
        pages = f.read().split('\f')
    with open(corr_path, encoding='utf-8') as f:
        corrections = json.load(f)
    for c in corrections:
        i = c['page'] - 1
        n = pages[i].count(c['find'])
        if n != 1:
            sys.exit(f"correction on page {c['page']}: {c['find']!r} found {n} times (want 1)")
        pages[i] = pages[i].replace(c['find'], c['replace'])
    summ = summary_pages(pages)
    out = []
    for i, p in enumerate(pages):
        lines = []
        for l in p.split('\n'):
            if i in summ:
                l = fix_summary_line(l)
            elif i > max(summ):
                l = fix_grant_line(l)
                l = DEBT_HEAD.sub(r'\1 \2', l)
            lines.append(l)
        out.append('\n'.join(lines))
    sys.stdout.write('\f'.join(out))


if __name__ == '__main__':
    main()
