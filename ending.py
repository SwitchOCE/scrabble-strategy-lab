"""Rebuild the endgame proofs with your own CSW24_TEXT dictionary. No engine."""
from collections import defaultdict, Counter
from itertools import combinations
from functools import cache
from pathlib import Path
import json

from board import analyse, apply, place, step, tiles, value as face, words, short_moves

DATA = json.loads((Path(__file__).parent / 'data/ending.json').read_text(encoding='utf8'))
V = DATA['position']


def state(label, draw):
    m, = [m for m in V['moves'] if m['pos']+' '+m['word'] == label]
    new = {int(k):t for k,t in m['new'].items()}
    assert analyse(V['board'],new) == (m['pos'],m['word'],m['score'])
    assert Counter(tiles(''.join(new.values()))+m['leave']) == Counter(V['rack'])
    return dict(board=apply(V['board'],new), rack=V['unseen'].replace(draw,''),
                unseen=''.join(sorted(draw+m['leave'])), scores=[V['scores'][1],V['scores'][0]+m['score']])


@cache
def anagrams():
    idx = defaultdict(list)
    for w in words():
        idx[''.join(sorted(w))].append(w)
    return idx


def replies(b, rack):
    """Every nonblank placement has a maximal across or down span. Include a pass."""
    assert '?' not in rack
    yield {}, rack, 0
    seen = set()
    for d in (1,15):
        for start in range(225):
            prev = step(start,-d)
            if prev is not None and b[prev]!='.':
                continue
            cells, fixed, holes = [], '', 0
            i = start
            while i is not None:
                cells.append(i)
                if b[i] == '.':
                    holes += 1
                else:
                    fixed += b[i].upper()
                if holes > len(rack):
                    break
                i = step(i,d)
                if len(cells)<2 or not holes or (i is not None and b[i]!='.'):
                    continue
                for used in set(combinations(rack,holes)):
                    key = ''.join(sorted(fixed+''.join(used)))
                    for w in anagrams().get(key,()):
                        if any(b[j]!='.' and b[j].upper()!=t for j,t in zip(cells,w)):
                            continue
                        new = {j:t for j,t in zip(cells,w) if b[j]=='.'}
                        signature = tuple(sorted(new.items()))
                        if signature in seen:
                            continue
                        seen.add(signature)
                        try:
                            score = analyse(b,new)[2]
                        except ValueError:
                            continue
                        leave = ''.join((Counter(rack)-Counter(used)).elements())
                        yield new,leave,score


def prove_evading():
    total = 0
    for draw in V['unseen']:
        s = state('5F EVADiNG',draw)
        lead = s['scores'][1]-s['scores'][0]
        margins = []
        for new,leave,points in replies(s['board'],s['rack']):
            if not leave:
                margin = lead-points-2*face(s['unseen'])
            else:
                best = max(x['score'] for x in short_moves(apply(s['board'],new),s['unseen'])
                           if not x['leave'])
                margin = lead-points+best+2*face(leave)
            assert margin>0
            margins.append(margin)
        expect = DATA['replies']['5F EVADiNG'][draw]
        assert (len(margins),min(margins)) == (expect['total'],expect['lowest'])
        print(draw,len(margins),'replies, minimum winning margin',min(margins),flush=True)
        total += len(margins)
    assert total==4618


def prove_vag():
    for draw,word in [('L','BRACKISH'),('R','BLACKISH')]:
        s = state('N2 VAG',draw)
        new = place(s['board'],'3D',word.replace('S','.'))
        assert Counter(new.values()) == Counter(s['rack'])
        points = analyse(s['board'],new)[2]
        assert points == 73 and s['scores'][1]-s['scores'][0]-points-2*face(s['unseen']) == -12


LINE=(('3J','.H'),('I3','A.K'),('5I','..R'),('O3','C....'),('A8','...L'),('K9','..I.'))


def prove_gadsmen():
    initial=state('4F GADSMEN','B')
    assert initial['unseen']=='BV' and initial['rack']=='ACHIKLR'
    cases={}
    results=[]
    sequence=[]
    def play(board,ours,theirs,us,them,history,scoreless):
        step=len(history)
        pos,pat=LINE[step]
        move=place(board,pos,pat)
        token=Counter(tiles(''.join(move.values())))
        assert token<=Counter(theirs)
        theirs=''.join(sorted((Counter(theirs)-token).elements()))
        position,word,score=analyse(board,move)
        assert position==pos and score>0 and scoreless<6
        if step==len(sequence):
            sequence.append((position,word,score))
        assert sequence[step]==(position,word,score)
        them+=score
        board=apply(board,move)
        if not theirs:
            assert step==len(LINE)-1
            margin=us-them-2*face(ours)
            assert margin<0
            results.append(dict(history=history,margin=margin))
            return
        key=(board,ours,theirs)
        if key not in cases:
            acts={str(sorted(x['new'].items())):x for x in short_moves(board,ours)}
            acts['pass']=dict(pos='',word='Pass',score=0,new={},leave=ours)
            view=dict(board=board,rack=ours,unseen=theirs,scores=[us,them],bag=0,scoreless=0)
            cases[key]=(view,acts)
        for m in cases[key][1].values():
            assert 'V' in m['leave']
            play(apply(board,m['new']),m['leave'],theirs,us+m['score'],them,
                 history+[(m['pos']+' '+m['word']).strip()],int(not m['new']))
    play(initial['board'],'BV',initial['rack'],*reversed(initial['scores']),[],0)
    return dict(sequence=sequence,positions=len(cases),paths=results,best=max(r['margin'] for r in results))



if __name__=='__main__':
    if not __debug__:
        raise RuntimeError('Enable assertions')
    prove_vag()
    trap=prove_gadsmen()
    assert json.loads(json.dumps(trap))==DATA['trap']
    print('VAG loses on L and R. GADSMEN loses on B across 41 continuations.')
    prove_evading()
