from collections import Counter
from board import VALUE
VALUES = {**VALUE, '?': 0}
DIST = Counter({**dict(zip('ABCDEFGHIJKLMNOPQRSTUVWXYZ', [9, 2, 2, 4, 12, 2, 3, 2, 9, 1, 1, 4, 2, 6, 8, 2, 1, 6, 4, 6, 4, 2, 2, 1, 2, 1])), '?': 2})


def face(leave):
    return sum(VALUES[c] for c in leave)


def premium(leave):
    return 23 * leave.count('?') + 8 * leave.count('S')


def heuristic(leave):
    c = Counter(leave)
    h = premium(leave)
    if c['Q'] and not c['U']:
        h -= 5 * c['Q']
    h -= sum(3 * (n - 1) for ch, n in c.items() if n > 1 and ch not in 'S?')
    letters = [ch for ch in leave if ch != '?']
    v = sum(ch in 'AEIOU' for ch in letters)
    k = len(letters) - v
    h -= 2 * max(0, abs(v - k) - 1)
    if len(letters) >= 3 and (v == 0 or k == 0):
        h -= 3
    h += 2 * (c['E'] > 0) + 2 * (c['R'] > 0)
    return h


def keys(policy, score, leave, bag):
    """Lexicographic objective, larger is better; exact integers (C and D scaled by 14)."""
    if policy == 'A':
        return score, 0
    if policy == 'B':
        return (score, heuristic(leave)) if bag > 0 else (score, -2 * face(leave))
    if bag == 0:
        return 14 * (score - 2 * face(leave)), 0
    adj = heuristic(leave) if policy == 'C' else premium(leave)
    return 14 * score + min(14, bag) * adj, 0
