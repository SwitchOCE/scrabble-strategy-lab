"""Recalculate the paired strategy probes offline. Optional commands and post-game replay."""
from math import comb
import argparse
import json
import csv
from pathlib import Path
import subprocess

DATA = Path(__file__).resolve().parent / 'data'


def read(name):
    return json.loads((DATA/name).read_text(encoding='utf8'))


def credit(m):
    w,t,l = m['wtl']
    assert w+t+l == 8
    return w+t/2


def contrasts():
    cases, picks = read('probe.json'), read('choices.json')
    assert list(cases) == [f'K{i:02}' for i in range(1,13)]
    assert all(len(arm)==12 for arm in picks.values())
    for arm,rows in picks.items():
        total = best = rights = strict = 0
        selected = []
        for (k,v),row in zip(cases.items(), rows, strict=True):
            assert (row is None) == (arm.endswith('cards') and v['bag']!=1)
            if row is None:
                continue
            choice, excerpt = row
            assert choice in ('A','B') and excerpt
            if v['bag']!=1:
                continue
            vals = [credit(x) for x in v['moves']]
            got = vals['AB'.index(choice)]
            total += got
            best += max(vals)
            if max(vals)>min(vals):
                rights += got==max(vals)
                strict += 1
            selected.append(choice)
        print(arm, ''.join(selected), f'{rights}/{strict} strict preferences, {total}/{best} achievable draw credit out of 64')
    for k,v in cases.items():
        if 'scan' in v:
            a,b = v['moves']
            diff = a['scan_win']-b['scan_win']
            actual = credit(a)-credit(b)
            print(k,'scan',round(diff,2),'pp, solved',12.5*actual,'pp', 'REVERSAL' if diff*actual<0 else '')
    x = read('replies.json')['K03']
    print('K03 double triple',x['physical']/x['total'])


def audit():
    rows = read('static.json')
    games = read('moves.json')
    with (DATA/'games.csv').open(encoding='utf8',newline='') as f:
        guided = {r['game'] for r in csv.DictReader(f) if r['variant']=='astra-v4'}
    assert len(guided)==20 and {r['id'][:-3] for r in rows}==guided
    assert len(rows)==len({r['id'] for r in rows})
    for r in rows:
        assert r['bag']>0
        assert (r['category']=='same') == (r['astra']==r['hasty']) == ('four' not in r)
        if 'four' in r:
            assert all(0<=n<=100 for n in r['four'])
            if abs(r['four'][0]-r['four'][1])>=2:
                assert len(r['six'])==2
    print('Decisions',len(rows),'empty bag excluded',sum(len(games[g]['actions']) for g in guided)-len(rows))
    for cat in ['all']+sorted(set(x['category'] for x in rows)):
        subset = [r for r in rows if cat=='all' or r['category']==cat]
        changes = [round(r['four'][0]-r['four'][1],2) for r in subset if 'four' in r]
        print(cat,len(subset),'ahead / behind / level',sum(d>0 for d in changes),sum(d<0 for d in changes),
              changes.count(0),'mean pp',round(sum(changes)/len(subset),3))
    for r in rows:
        if 'six' in r:
            print(r['id'],r['astra']['play'],r['hasty']['play'],*[round(r[z][0]-r[z][1],2) for z in ('four','six')])


def crossed(exe=None):
    for key,results in read('crossed.json').items():
        pool = results[0]['pool']
        assert len(results)==4 and len(pool)==19
        if exe:
            job = ''.join(x['command']+'\n' for x in results)
            run = subprocess.run([exe,'scan',pool],input=job,text=True,capture_output=True,check=True,timeout=180)
            raw = [json.loads(s) for s in run.stdout.splitlines()]
        for x in results:
            assert x['pool']==pool and x['total']==comb(len(pool),7-len(x['keep']))
            if exe:
                rows = [r for r in raw if r['id']==x['command'].split('|')[0]]
                assert x['total']==sum(r['w'] for r in rows)
                assert x['hits']==sum(r['w'] for r in rows if r['n'])
            print(key,x['board'],x['keep'],round(100*x['hits']/x['total'],2))


def commands():
    print('set -lex CSW24 -savesettings false -autosavegcg false -threads 1 -mode sync')
    for v in read('probe.json').values():
        if v['bag']!=1:
            continue
        for m in v['moves']:
            print('cgp',v['cgp'])
            print('peg only',m['play'].replace(' ','.'),'-pegplies end -threads 1 -ttfraction 0.005')
        if 'scan' in v:
            print('cgp',v['cgp'])
            print('addmoves',', '.join(v['scan']))
            print('sim -plies 6 -iterations',1800*len(v['scan']),'-sr rr -scond none -threads 1 -seed 423091')
    for r in read('static.json'):
        for key,depth,n,seed in [('four',4,3000,1831),('six',6,6000,423091)]:
            if key in r:
                print('cgp',r['cgp'])
                print('addmoves',r['addmoves'])
                print('sim -plies',depth,'-iterations',n,'-sr rr -scond none -threads 1 -seed',seed)


def offline_source():
    """Generate a post-game-only executable source. Never use it to serve players."""
    src = (DATA.parent/'engine/bridge/main.go').read_text(encoding='utf8')
    anchor = 'if next == len(req.Actions) {'
    assert src.count(anchor)==1
    src = src.replace('type response struct {','type response struct {\n StaticIndex int')
    print(src.replace(anchor,anchor+'''
                chosen:=e.candFromMove(aiturnplayer.GenBestStaticTurn(g,e.hasty[seat],seat))
                resp.StaticIndex=-1
                for i,m:=range list { if m.key==chosen.key { resp.StaticIndex=i } }
                if resp.StaticIndex<0 { panic("static choice missing") }'''))


def replay_check(exe):
    import replay
    import actions
    rows = {x['id']:x for x in read('static.json')}
    games = read('moves.json')
    with (DATA/'games.csv').open(encoding='utf8',newline='') as f:
        records = [r for r in csv.DictReader(f) if r['variant']=='astra-v4']
    with subprocess.Popen([exe], stdin=subprocess.PIPE, stdout=subprocess.PIPE, encoding='utf8') as p:
        try:
            assert json.loads(p.stdout.readline())['ready']
            for r in records:
                name = r['game']
                g = games[name]
                replay.check(r,g,replay.ask(p,replay.request(r,g['actions'])))
                for i,pick in enumerate(g['ids']):
                    ans = replay.ask(p,replay.request(r,g['actions'][:i],True))
                    view = replay.make_view(r,i+1,ans)
                    if not view['bag']:
                        continue
                    key, = actions.to_actions([ans['actions'][ans['StaticIndex']]])
                    row = rows.pop(f'{name}-{i+1:02d}')
                    model, = [m for m in view['moves'] if m['id']==pick]
                    bot, = [m for m in view['moves'] if move_key(m)==key]
                    assert row['bag']==view['bag']
                    for m,col in [(model,'astra'),(bot,'hasty')]:
                        assert row[col]==dict(play=(m['pos']+' '+m['word']).strip(),score=m['score'],leave=m['leave'])
            assert not rows
        finally:
            p.stdin.close()
    print('Verified the choices and static replies on all 20 trajectories.')


def move_key(m):
    if m['word']=='Pass':
        return 'pass'
    if m['word'].startswith('Exchange '):
        return 'x'+m['word'].split()[1]
    return str(sorted(m['new'].items()))


if __name__ == '__main__':
    if not __debug__:
        raise RuntimeError('Enable assertions')
    parser = argparse.ArgumentParser()
    opts = parser.add_mutually_exclusive_group()
    opts.add_argument('--refill',metavar='PATH')
    opts.add_argument('--commands',action='store_true')
    opts.add_argument('--offline-source',action='store_true')
    opts.add_argument('--replay',metavar='PATH')
    args = parser.parse_args()
    if args.commands:
        commands()
    elif args.refill:
        crossed(args.refill)
    elif args.offline_source:
        offline_source()
    elif args.replay:
        replay_check(args.replay)
    else:
        contrasts()
        crossed()
        audit()
