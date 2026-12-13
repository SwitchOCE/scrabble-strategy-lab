"""Optional lexicon checks. Run with your own CSW24_TEXT. No network or engine."""
from collections import Counter
from itertools import product
from math import comb, prod
from pathlib import Path
import json
from board import apply, analyse, tiles, words, value
from ending import anagrams

ROOT = Path(__file__).resolve().parent
cases = json.loads((ROOT/'data/probe.json').read_text())


def after(v, m):
    new = {int(k):t for k,t in m['new'].items()}
    pos, word, score = analyse(v['board'], new)
    assert (pos+' '+word, score) == (m['play'], m['score'])
    assert Counter(tiles(''.join(new.values()))+m['leave']) == Counter(v['rack'])
    return apply(v['board'], new)


def outs(b, rack):
    """All seven-tile outs. All eight targeted pools are blank-free."""
    assert len(rack) == 7 and '?' not in rack
    for line, step in product(range(15), (1,15)):
        cells = [line*15+j if step == 1 else line+j*15 for j in range(15)]
        for start in range(9):
            if start and b[cells[start-1]] != '.':
                continue
            for end in range(start+7,16):
                if end < 15 and b[cells[end]] != '.':
                    continue
                span = cells[start:end]
                if sum(b[j]=='.' for j in span) != 7:
                    continue
                key = ''.join(sorted(rack+''.join(b[j].upper() for j in span if b[j]!='.')))
                for w in anagrams().get(key, ()):
                    if any(b[j]!='.' and b[j].upper()!=t for j,t in zip(span,w)):
                        continue
                    new = {j:t for j,t in zip(span,w) if b[j]=='.'}
                    try:
                        pos, word, score = analyse(b,new)
                    except ValueError:
                        continue
                    yield score, pos+' '+word


def triple(v):
    """K01 to K15 are column K. Row 1 from H through O needs I in slot four."""
    a,b = [after(v,m) for m in v['moves']]
    assert a[:15]=='.'*15 and b[:15]=='.'*10+'I....'
    pool = Counter(v['unseen'])
    assert pool['?']==1 and pool.total()==66
    ways = {}
    for w in words():
        if len(w)!=8 or w[3]!='I':
            continue
        need = Counter(w[:3]+w[4:])
        for wildcard in [None]+list(need):
            rack = need.copy()
            if wildcard:
                rack[wildcard]-=1
                rack['?']+=1
            if rack <= pool:
                ways[''.join(sorted(rack.elements()))] = prod(comb(pool[t],n) for t,n in rack.items())
    return dict(winning_racks=len(ways), physical=sum(ways.values()), total=comb(pool.total(),7))


def check():
    out = {}
    for k,v in cases.items():
        for m in v['moves']:
            board = after(v,m)
            if v['bag'] != 1:
                continue
            draws = {}
            for tile,n in sorted(Counter(v['unseen']).items()):
                replies = sorted(outs(board, v['unseen'].replace(tile,'',1)), reverse=True)
                lead = v['scores'][0]-v['scores'][1]+m['score']
                cost = 2*value(tile+m['leave'])
                draws[tile] = dict(weight=n, count=len(replies),
                                   best=list(replies[0]) if replies else None,
                                   margin=lead-cost-replies[0][0] if replies else None)
            out.setdefault(k,{})[m['play']] = draws
    out['K03'] = triple(cases['K03'])
    return out


if __name__ == '__main__':
    if not __debug__:
        raise RuntimeError('Enable assertions')
    assert check()==json.loads((ROOT/'data/replies.json').read_text())
    print('Verified the 24 plays, 128 draw branches including repeats, and K03 triple exposure.')
