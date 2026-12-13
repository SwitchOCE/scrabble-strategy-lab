import random
def to_actions(raw):
    """Server actions -> {key: dict(pos, word, score, new, leave)}, the actions.normalise schema."""
    out = {}
    for a in raw:
        if a['k'] == 'p':
            new = {int(i): t for i, t in a['new']}
            key = str(sorted(new.items()))
            out[key] = dict(pos=a['pos'], word=a['word'], score=a['score'], new=new, leave=a['leave'])
        elif a['k'] == 'x':
            key = 'x' + a['t']
            out[key] = dict(pos='', word='Exchange ' + a['t'], score=0, new={}, leave=a['leave'])
        else:
            key = 'pass'
            out[key] = dict(pos='', word='Pass', score=0, new={}, leave=a['leave'])
        assert out.get(key) is not None
    return out


def player_view(state,actions,seed):
    order=sorted(actions)
    rng=random.Random(seed)
    rng.shuffle(order)
    ids=rng.sample(range(10000,100000),len(order))
    return {**state,'moves':[dict(id=str(number),**actions[k]) for number,k in zip(ids,order)]}
