import re
BODY = 9000
KEYS = ("min","max","square","word","contains","leave")
def label(i):
    return chr(65 + i % 15) + str(i // 15 + 1)


def key(leave):
    return leave or '-'


def item(m):
    return f"{m['id']}/{m['pos'] or '-'}/{m['word'].replace(' ', ':')}/{m['score']}"


def norm_leave(text):
    if text == '-':
        return ''
    if not re.fullmatch(r'[A-Za-z?]{1,7}', text):
        raise ValueError('Bad leave')
    return ''.join(sorted(text.upper()))


def groups(moves):
    out = {}
    for m in moves:
        out.setdefault(m['leave'], []).append(m)
    return out


def parse(args):
    """Turn command words into a canonical query tuple. Raises ValueError with a player-safe message."""
    if not args:
        raise ValueError('Missing query')
    name, rest = args[0], args[1:]
    if name in ('index', 'all'):
        if rest:
            raise ValueError('Unexpected arguments')
        return (name,)
    if name in ('ties', 'leave'):
        if len(rest) != 1:
            raise ValueError(f'Usage: {name} LEAVE')
        return (name, key(norm_leave(rest[0])))
    if name == 'where':
        found = {}
        for word in rest:
            k, eq, v = word.partition('=')
            if not eq or k not in KEYS or k in found or not v:
                raise ValueError('Bad predicate. Use ' + ' '.join(k + '=' for k in KEYS))
            found[k] = v
        if not found:
            raise ValueError('Give at least one predicate')
        for k in ('min', 'max'):
            if k in found and not re.fullmatch(r'\d{1,4}', found[k]):
                raise ValueError(f'{k} must be a whole number')
        if 'square' in found:
            found['square'] = found['square'].upper()
            if not re.fullmatch(r'[A-O](?:[1-9]|1[0-5])', found['square']):
                raise ValueError('square must look like H8')
        for k in ('word', 'contains'):
            if k in found:
                if not re.fullmatch(r'[A-Za-z]+', found[k]):
                    raise ValueError(f'{k} must be letters')
                found[k] = found[k].upper()
        if 'leave' in found:
            found['leave'] = key(norm_leave(found['leave']))
        return ('where',) + tuple(f'{k}={found[k]}' for k in KEYS if k in found)
    raise ValueError('Unknown command')


def matches(m, preds):
    for p in preds:
        k, v = p.split('=', 1)
        if k == 'min' and m['score'] < int(v):
            return False
        if k == 'max' and m['score'] > int(v):
            return False
        if k == 'square' and v not in {label(int(i)) for i in m['new']}:
            return False
        if k == 'word' and m['word'].upper() != v:
            return False
        if k == 'contains' and v not in m['word'].upper():
            return False
        if k == 'leave' and key(m['leave']) != v:
            return False
    return True


def select(view, query):
    """Actions a query lists, in original order."""
    moves = view['moves']
    if query[0] == 'all':
        return moves
    if query[0] == 'leave':
        return [m for m in moves if key(m['leave']) == query[1]]
    if query[0] == 'ties':
        ms = [m for m in moves if key(m['leave']) == query[1]]
        top = max((m['score'] for m in ms), default=None)
        return [m for m in ms if m['score'] == top]
    assert query[0] == 'where'
    return [m for m in moves if matches(m, query[1:])]


def pack(rows, cap):
    """rows are (text, ids, leaves). Returns pages as (text, ids, leaves)."""
    pages = [['', [], []]]
    for text, ids, leaves in rows:
        if pages[-1][0] and len(pages[-1][0]) + len(text) + 1 > cap:
            pages.append(['', [], []])
        pages[-1][0] += text + '\n'
        pages[-1][1].extend(ids)
        pages[-1][2].extend(leaves)
    return [tuple(p) for p in pages]


def build_pages(view, query, cap=None):
    cap = cap or BODY
    assert query[0] != "index"
    ms = select(view, query)
    rows = []
    for leave, g in groups(ms).items():
        for j in range(0, len(g), 6):
            part = g[j:j + 6]
            rows.append((key(leave) + '  ' + ' '.join(map(item, part)), [m['id'] for m in part], [key(leave)]))
    if not rows:
        rows = [('No matching actions.', [], [])]
    else:
        rows.insert(0, ('Leave  ID/position/word/points, original order.', [], []))
    return pack(rows, cap)
