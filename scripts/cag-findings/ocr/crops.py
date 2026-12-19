import csv, difflib, re, sys
from pathlib import Path
from PIL import Image, ImageDraw

report_id = sys.argv[1] if len(sys.argv) > 1 else None
for row in Path('summary-spans.tsv').read_text().splitlines():
    rid, para, page, span, *padding = row.split()
    if report_id and rid != report_id:
        continue
    page = int(page)
    prefix = Path(rid, f'p{page:03}')
    prefix_b = Path(f'{prefix}-b.png')
    stem = Path(f'{prefix}-s{para}')
    def file(name):
        return Path(f'{stem}-{name}')
    section = re.split(r'\n\s*\n', Path(f'{prefix}.txt').read_text().strip())
    block, _, lines = span.partition(':')
    block = int(block)
    words_preceding = sum(len(part.split()) for part in section[:block])
    summary = section[block]
    if lines:
        summary = '\n'.join(summary.splitlines()[:int(lines)])
    words = summary.split()
    word_start = words_preceding
    word_end = word_start + len(words)
    with open(f'{prefix}.tsv') as stream:
        tokens = [r for r in csv.DictReader(stream, delimiter='\t')
                  if r['level'] == '5' and r['text'] and r['text'].strip()]
    text_stream = ' '.join(section).split()
    tsv_stream = [t['text'] for t in tokens]
    # TSV and full-page text are two representations of the same OCR pass.
    if text_stream != tsv_stream:
        match = difflib.SequenceMatcher(a=text_stream, b=tsv_stream, autojunk=False)
        indexed = {a+i:b+i for a,b,n in match.get_matching_blocks() for i in range(n)}
        found = [indexed[i] for i in range(word_start, word_end) if i in indexed]
        assert len(found) / len(words) > 0.85, (rid,para,'TSV match',len(found),len(words))
        word_start,word_end = found[0],found[-1]+1
    summary_tokens = tokens[word_start:word_end]
    top = min(int(tok['top']) for tok in summary_tokens)
    bottom = max(int(tok['top']) + int(tok['height']) for tok in summary_tokens)
    left = min(int(tok['left']) for tok in summary_tokens)
    right = max(int(tok['left']) + int(tok['width']) for tok in summary_tokens)
    # Enclose summary text and keep a slightly wider frame for checking the border.
    if padding:
        bottom += int(padding[0])
    with Image.open(prefix_b) as im, Image.open(f'{prefix}.png') as im_a:
        sx,sy=im.width/im_a.width, im.height/im_a.height
        def crop(x,y,w,h):
            return im.crop((max(0,round(x*sx)),max(0,round(y*sy)),
                            min(im.width,round(w*sx)),min(im.height,round(h*sy))))
        summary_crop = crop(left-36,top-12,right+45,bottom+12)
        summary_crop.save(file('crop.png'),dpi=(450,450))
        review = crop(205,top-200,im_a.width-195,bottom+105)
        scaled = review.resize((1200,round(1200*review.height/review.width)))
        canvas = Image.new('L',(1200,scaled.height+26),255)
        canvas.paste(scaled,(0,26))
        ImageDraw.Draw(canvas).text((10,5),f'{rid} | {para} | PDF page {page}',fill=0)
        canvas.save(file('review.png'))
    file('a.txt').write_text(summary+'\n')
