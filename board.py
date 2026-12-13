"""Public CSW24 state and local checks. Lowercase letters are played blanks."""
from collections import Counter
from functools import cache
from itertools import combinations, permutations
from pathlib import Path
from string import ascii_uppercase as ABC
import os
import re

DIST = dict(zip(ABC+'?', [9,2,2,4,12,2,3,2,9,1,1,4,2,6,8,2,1,6,4,6,4,2,2,1,2,1,2]))
VALUE = dict(zip(ABC, [1,3,3,2,1,4,2,4,1,8,5,1,3,1,1,3,10,1,1,1,1,4,4,8,4,10]))
PREMIUM = {}
for name, cells in dict(TW=[(0,0),(0,7)], DW=[(1,1),(2,2),(3,3),(4,4),(7,7)],
                        TL=[(1,5),(5,5)], DL=[(0,3),(2,6),(3,7),(6,6)]).items():
    for a,b in cells:
        for y,x in [(a,b),(b,a)]:
            for r in {y,14-y}:
                for c in {x,14-x}:
                    PREMIUM[15*r+c] = name

@cache
def words():
    path = Path(os.environ['CSW24_TEXT'])
    with path.open(encoding='utf-8-sig') as f:
        return {l.split()[0] for l in f if l.strip() and not l.startswith('#')}

def value(s):
    return sum(VALUE.get(t,0) for t in s)

def tiles(s):
    return ''.join('?' if t.islower() else t for t in s if t != '.')

def coord(i,d):
    r,c = divmod(i,15)
    return f'{r+1}{ABC[c]}' if d==1 else f'{ABC[c]}{r+1}'

def decode(pos):
    row = int(re.search(r'\d+',pos)[0])
    col = ABC.index(re.search('[A-O]',pos)[0])
    assert 1<=row<=15
    return (row-1)*15+col, 1 if pos[0].isdigit() else 15

def step(i,d):
    j=i+d
    if not 0<=j<225 or abs(d)==1 and i//15!=j//15:
        return None
    return j

def place(board,pos,pattern):
    i,d=decode(pos)
    result={}
    for ch in pattern:
        assert i is not None
        if ch=='.':
            assert board[i]!='.'
        else:
            assert ch.upper() in ABC and board[i]=='.'
            result[i]=ch
        i=step(i,d)
    return result

def apply(board,new):
    b=list(board)
    for i,t in new.items():
        assert b[i]=='.'
        b[i]=t
    return ''.join(b)

def analyse(board,new):
    """Score every word formed exactly once, including crossings and blank premiums."""
    assert new and len(new)<=7
    b=apply(board,new)
    lines={}
    connected=False
    for k in new:
        for d in (1,15):
            start=k
            while (j:=step(start,-d)) is not None and b[j]!='.':
                start=j
            if (start,d) in lines:
                continue
            w=''; score=0; mult=1; i=start; used=0
            while i is not None and b[i]!='.':
                w+=b[i]
                used+=i in new
                p=PREMIUM.get(i) if i in new else None
                score+=value(b[i])*{'DL':2,'TL':3}.get(p,1)
                mult*={'DW':2,'TW':3}.get(p,1)
                i=step(i,d)
            if len(w)>1:
                if w.upper() not in words():
                    raise ValueError(w)
                lines[start,d]=(used,w,score*mult)
                connected |= used<len(w)
    if not lines or max(v[0] for v in lines.values())!=len(new) or not (connected if board!='.'*225 else 112 in new):
        raise ValueError('disconnected or incomplete move')
    main=max(lines,key=lambda k:lines[k][0])
    return coord(*main),lines[main][1],sum(x[2] for x in lines.values())+50*(len(new)==7)

def replay(rows,n):
    """Whitelist only actions before turn n and the current rack. No historical racks."""
    board='.'*225
    history=[]
    total=[0,0]
    streak=0
    bag=86
    for ix in range(n):
        r=rows[ix]
        play=r['play'].strip()
        points=int(r['score'])
        if play.startswith('(exch '):
            assert bag>=7 and points==0
            play=f'Exchange {len(play[6:-1])}'
        elif play.lower()=='(pass)':
            assert points==0
            play='Pass'
        else:
            pos,pat=play.split()
            new=place(board,pos,pat)
            _,word,score=analyse(board,new)
            assert score==points,(play,score,points)
            board=apply(board,new)
            play=pos+' '+pat
            bag=max(0,bag-len(new))
        total[ix%2]+=points
        streak=0 if points else streak+1
        history.append(['You' if ix%2==n%2 else 'Opponent',play,points])
    rack=''.join(sorted(rows[n]['rack']))
    pool=Counter(DIST)
    pool.subtract(tiles(board)+rack)
    assert min(pool.values())>=0 and 0<=sum(pool.values())-bag<=7
    unseen=''.join(sorted(pool.elements()))
    return dict(board=board, rack=rack, bag=bag, unseen=unseen, scores=[total[n%2],total[1-n%2]],
                history=history, scoreless=streak)

def cgp(s):
    board='/'.join(re.sub(r'\.+',lambda m:str(len(m[0])),s['board'][i:i+15]) for i in range(0,225,15))
    opp=s['unseen'] if s['bag']==0 else ''
    return f"{board} {s['rack']}/{opp} {s['scores'][0]}/{s['scores'][1]} {s['scoreless']}"

def short_moves(b,rack):
    """Independent exhaustive generator for short, blank-free endgame racks."""
    assert '?' not in rack and len(rack)<=4
    adjacent={i for i,t in enumerate(b) if t=='.' and any(
        (j:=step(i,d)) is not None and b[j]!='.' for d in (-1,1,-15,15))}
    if len(rack)==1:
        for i in sorted(adjacent):
            new={i:rack}
            try:
                pos,w,sc=analyse(b,new)
            except ValueError:
                continue
            yield dict(pos=pos,word=w,score=sc,leave='',new=new)
        return
    seen=set()
    for d in (1,15):
        for start in range(225):
            if (j:=step(start,-d)) is not None and b[j]!='.':
                continue
            i=start; holes=[]
            while i is not None:
                if b[i]=='.':
                    holes.append(i)
                    if len(holes)>len(rack):
                        break
                i=step(i,d)
                if i is not None and b[i]!='.':
                    continue
                if not adjacent.intersection(holes):
                    continue
                key=tuple(holes)
                if key in seen:
                    continue
                seen.add(key)
                for letters in sorted(set(permutations(rack,len(key)))):
                    new=dict(zip(key,letters))
                    try:
                        pos,w,sc=analyse(b,new)
                    except ValueError:
                        continue
                    rem=''.join(sorted((Counter(rack)-Counter(letters)).elements()))
                    yield dict(pos=pos,word=w,score=sc,leave=rem,new=new)

def finish(s):
    """Maximise final spread with one opposing tile. Nonblank, positive-scoring moves only.

    If they can go out, doing so dominates passing: we can always pass back until
    six scoreless turns, which costs less than their out plus the double rack swing.
    When blocked, they must pass. We may play again or let both racks count against us.
    """
    assert not s['bag'] and len(s['unseen'])==1 and s['scoreless']<4
    assert '?' not in s['rack']+s['unseen']
    lead=s['scores'][0]-s['scores'][1]
    moves=[*short_moves(s['board'],s['rack']),dict(pos='',word='Pass',score=0,leave=s['rack'],new={})]
    for m in moves:
        if not m['leave']:
            m['margin']=lead+m['score']+2*value(s['unseen'])
        else:
            reply=max(short_moves(apply(s['board'],m['new']),s['unseen']),key=lambda x:x['score'],default=None)
            if reply:
                m['reply']=reply
                m['margin']=lead+m['score']-reply['score']-2*value(m['leave'])
            elif not m['new']:
                m['margin']=lead+value(s['unseen'])-value(m['leave'])
                m['stalled']=True
            else:
                child=dict(s,board=apply(s['board'],m['new']),rack=m['leave'],
                           scores=[s['scores'][0]+m['score'],s['scores'][1]],scoreless=1)
                best=finish(child)[0]
                m['again']=best
                m['margin']=best['margin']
    return sorted(moves,key=lambda x:-x['margin'])
