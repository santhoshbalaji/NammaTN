"""Text helpers shared by more_pick.py and more_build.py (OCR route)."""
import re

NUMBER = r'\d[\d,]*(?:\.\d+)?'
# glyphs tesseract returns for the rupee sign
RUPEE_GLYPHS = '¥%€®~=¢£<>&$*'
TOKEN = re.compile(r"\d[\d,]*(?:\.\d+)?|[A-Za-z]+(?:[-/'][A-Za-z]+)*")
BULLET = re.compile(r"^(?:Recommendation:\s*|[>«•»]\s+|(?:[e«>*•»+¢~—-]|\(?[a-e]\)|\(?[ivx]{1,4}\)|\d{1,2}\.|[a-e]\.|[ivx]{1,4}\.)\s+(?=[A-Z‘“\"(])|(?:[ea])\s+(?=[A-Z]))")
# "(Paragraph 3.4)", "{Paragraph No.2.4.2.2(f)}" or "[ Paragraph 2.2.1 ]" (tesseract reads a square bracket as | or [|)
REF = re.compile(r'\s*[\(\{\[\|]\|?\s*(Paragraphs?)\s*(?:No\.?)?\s*(.*)[\)\}\]\|]\s*\.?\s*$')


def flatten(raw):
    """Lines to one string: a line that ends in a hyphen is joined to the next
    one without a space (the printed compound keeps its hyphen)."""
    raw = re.sub(r'(?<=\w)-[ \t]*\n\s*(?=[a-z0-9])', '-', raw)
    raw = re.sub(r'[ \t]*\n\s*', ' ', raw)
    return re.sub(r'\s+', ' ', raw).strip()


def strip_bullet(text):
    prev = None
    while prev != text:
        prev = text
        text = BULLET.sub('', text, count=1)
    return text


def split_ref(text):
    m = REF.search(text)
    if not m:
        return text, []
    refs = []
    for r in re.findall(r'\d{1,2}(?:\.\d{1,2}){1,4}', m.group(2)):
        if r not in refs:
            refs.append(r)
    return text[:m.start()].rstrip(), refs


def fold(text):
    text = text.replace('’', "'").replace('‘', "'").replace('“', '"').replace('”', '"')
    # a rupee sign (or what tesseract made of it) before an amount is not a word
    text = re.sub(rf'(?<![\w.,])[{re.escape(RUPEE_GLYPHS)}tfz₹]{{1,3}}\s?(?={NUMBER}\s+(?:crore|lakh)\b)', '', text)
    return text


def tokens(text):
    return TOKEN.findall(fold(flatten(text)))
