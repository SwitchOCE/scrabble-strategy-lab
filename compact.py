"""Version 4. Short public board, raw score ordering and one maximum per leave."""
import catalog
from board import PREMIUM

MARK={'TW':'3','DW':'2','TL':'^','DL':'+'}


def heading(v):
    board=v['board']
    printboard=''.join(MARK.get(PREMIUM.get(i),'.') if c=='.' else c for i,c in enumerate(board))
    a,b=v['scores']
    yield f"You {a} vs {b} | rack {v['rack']} bag {v['bag']} unseen {v['unseen']} scoreless {v['scoreless']}"
    yield '3 TW 2 DW ^ TL + DL . empty, lowercase blank. Number first across.'
    yield '   ABCDEFGHIJKLMNO'
    for i in range(15):
        yield f'{i+1:2} '+printboard[i*15:i*15+15]
    if v['history']:
        def entry(who,play,points):
            p=play.replace('Exchange ','swap').replace(' ','/')
            return ('Y' if who=='You' else 'O')+p+'+'+str(points)
        yield 'Past (Y you O opp) '+' '.join(entry(*h) for h in v['history'])


def build(v,query,cap=None):
    if query!=('index',):
        return catalog.build_pages(v,query,cap)
    groups=catalog.groups(v['moves'])
    groups=[(l,sorted(ms,key=lambda m:-m['score'])) for l,ms in groups.items()]
    groups.sort(key=lambda row:-row[1][0]['score'])
    high=groups[0][1][0]['score']
    rows=[(t,[],[]) for t in heading(v)]
    rows.append(('Points leave ID:position/word. One maximum per leave (- empty).',[],[]))
    extras=[]
    exchanges=[]
    for leave,ms in groups:
        l=catalog.key(leave)
        m=ms[0]
        if m['word'].startswith('Exchange '):
            exchanges.append((l,m['id']))
            continue
        def row(m):
            return (f"{m['score']} {l} {m['id']}:{m['pos']}/{m['word']}",[m['id']],[l])
        rows.append(row(m))
        if m['score']>=high-8 or not leave or '?' in leave:
            extras.extend(row(x) for x in ms[1:] if x['score']>=m['score']-1 and x['new'])
    if exchanges:
        rows.append(('Exchange for 0, leave:ID',[],[]))
        for i in range(0,len(exchanges),8):
            chunk=exchanges[i:i+8]
            rows.append((' '.join(l+':'+k for l,k in chunk),[k for l,k in chunk],[l for l,k in chunk]))
    if extras:
        rows.append(('More within 1 per leave (empty, with blank, or within 8 of top score)',[],[]))
    pages=catalog.pack(rows+extras,cap or catalog.BODY)
    if set(pages[0][2])!={catalog.key(l) for l,_ in groups}:
        raise ValueError('Leave coverage failed')
    return pages


def footer(cmd,game,rcpt,query,page,pages):
    more='next | ' if page+1<pages else ''
    return (f'{cmd} {game} submit ID {rcpt}\n'
            f'Or replace submit ID with {more}leave L | ties L | all | where min=N max=N square=H8 word=W contains=S leave=L | index. Keep receipt.')
