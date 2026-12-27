"""Ordered parallel range download of a URL to stdout. usage: pstream.py URL [workers]"""
import sys, subprocess, re
from concurrent.futures import ThreadPoolExecutor
from collections import deque
url, W = sys.argv[1], int(sys.argv[2]) if len(sys.argv) > 2 else 12
C = 48 << 20
size = int(re.findall(r'(?i)content-length: (\d+)', subprocess.check_output(['curl','-sI',url]).decode())[-1])
def get(o):
    want = min(C, size - o)
    for _ in range(8):
        d = subprocess.run(['curl','-sf','-m','120','-r',f'{o}-{o+want-1}',url], stdout=subprocess.PIPE).stdout
        if len(d) == want: return d
    raise SystemExit(f'range {o} failed')
with ThreadPoolExecutor(W) as ex:
    q, o, n = deque(), 0, 0
    while o < size or q:
        while o < size and len(q) < W + 4: q.append(ex.submit(get, o)); o += C
        d = q.popleft().result(); sys.stdout.buffer.write(d); n += len(d)
        print(f'{n/size:.1%}', file=sys.stderr)
