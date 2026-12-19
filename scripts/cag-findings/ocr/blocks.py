from pathlib import Path
import re, sys
rid, *pages = sys.argv[1:]
for ps in pages:
 p = Path(rid, f'p{int(ps):03}.txt')
 if not p.exists():
  continue
 print(f'===== {rid} {ps}')
 blocks = re.split(r'\n\s*\n', p.read_text().strip())
 for i, block in enumerate(blocks):
  if len(block) < 620 or re.match(r'[^a-z\d]*[2345]\.',block) or i < 3:
   print(f'{i:2} {block.replace(chr(10)," / ")[:550]}')
