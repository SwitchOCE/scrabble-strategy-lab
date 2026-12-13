"""Paired performance against a fixed anchor. No account updates, RD or Elo labels."""
import argparse
import csv
import json
import math
from statistics import mean, stdev


def expected(target=2000, anchor=2050):
    return 1 / (1 + math.exp((anchor-target)/315))


def credit(spread, target=2000, anchor=2050):
    """Woogles V2 result term, evaluated at a specified rating with bot RD zero."""
    if spread == 0:
        return 0.5
    boost = 1/3 + (0.5-1/3)/(1+math.exp(-0.00276*((target+anchor)/2-1500)))
    # Simplify 1/(2*125 + k(boost)) to (0.5-boost)/125.
    magnitude = boost + (0.5-boost)*min(abs(spread),125)/125
    return 0.5 + math.copysign(magnitude, spread)


def pairs(rows):
    by_seed = {}
    for row in rows:
        key, seat = row['pair'].strip(), int(row['seat'])
        seats = by_seed.setdefault(key, {})
        if not key or seat not in (0,1) or seat in seats:
            raise ValueError('Invalid pair or repeated seat')
        seats[seat] = int(row['spread'])
    if not by_seed or any(len(v)!=2 for v in by_seed.values()):
        raise ValueError('Require complete seat-swapped pairs')
    return [(v[0],v[1]) for v in by_seed.values()]


def stats(values):
    estimate = mean(values)
    # Fixed-sample, large-sample paired interval. Do not certify tiny or degenerate sets.
    half = 1.96*stdev(values)/math.sqrt(len(values)) if len(values) >= 30 else 0
    return dict(mean=estimate, ci95=[estimate-half,estimate+half] if half else None)


def performance(deals, anchor=2050):
    """Fixed-anchor rating at which signed expected credit error is zero.

    Invert the paired uncertainty band as a descriptive interval. Return no
    estimate if the anchor cannot be bracketed or the sample is too small.
    """
    if len(deals) < 30:
        return None
    def gap(rating, direction):
        x = [0.5*(credit(a, rating, anchor)+credit(b, rating, anchor)) for a,b in deals]
        return mean(x)-expected(rating,anchor)+direction*1.96*stdev(x)/math.sqrt(len(x))
    def root(direction):
        lo, hi = anchor-2000, anchor+2000
        if gap(lo,direction) <= 0 or gap(hi,direction) >= 0:
            return None
        for _ in range(20):
            mid = (lo+hi)/2
            if gap(mid,direction) < 0:
                hi = mid
            else:
                lo = mid
        return round((lo+hi)/2, 1)
    if not stats([(credit(a)+credit(b))/2 for a,b in deals])['ci95']:
        return None
    return dict(local_estimate=root(0), ci95=[root(-1),root(1)])


def report(deals, target=2000, anchor=2050):
    def metric(fn):
        return stats([(fn(a)+fn(b))/2 for a,b in deals])
    spreads = [s for p in deals for s in p]
    result = metric(lambda s: (1 if s>0 else 0 if s<0 else 0.5))
    adjusted = metric(lambda s: credit(s,target,anchor))
    threshold = expected(target,anchor)
    return dict(pairs=len(deals), games=len(spreads), wins=sum(s>0 for s in spreads),
                ties=spreads.count(0), losses=sum(s<0 for s in spreads),
                score=result, spread=metric(float), anchor=anchor, test_rating=target,
                expected_credit=threshold, observed_credit=adjusted,
                credit_gap=adjusted['mean']-threshold, performance=performance(deals,anchor))


if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('csv')
    p.add_argument('--target', type=int, default=2000)
    p.add_argument('--anchor', type=int, default=2050)
    args = p.parse_args()
    with open(args.csv, encoding='utf-8-sig', newline='') as f:
        print(json.dumps(report(pairs(csv.DictReader(f)), args.target, args.anchor), indent=2))
