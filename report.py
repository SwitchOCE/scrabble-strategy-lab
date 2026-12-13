"""Recompute the public tables, with no engine, network, model or dictionary."""
from collections import defaultdict
from pathlib import Path
from statistics import mean, variance, stdev, covariance
import csv
import json
import math
import random
import rating

DATA = Path(__file__).resolve().parent / "data"


def table(name):
    with (DATA / (name + ".csv")).open(encoding="utf8", newline="") as f:
        return list(csv.DictReader(f))


def pair_values(pairs):
    return [mean(map(rating.credit, p)) for p in pairs]


def show(label, pairs):
    r = rating.report(pairs)
    print(f"{label:20} {r['games']:5} games  {r['wins']}-{r['ties']}-{r['losses']} W-T-L"
          f"  {r['observed_credit']['mean']:.2%} credit  {r['spread']['mean']:+.2f} spread")
    if r["performance"]:
        print(" " * 20, r["performance"])
    return r


def benchmarks():
    rows = table("benchmarks")
    groups = defaultdict(list)
    for r in rows:
        groups[r["policy"], r["master"]].append(r)
    assert len(rows) == 10000 and len(groups) == 5
    pool = []
    for (policy, master), group in groups.items():
        pairs = rating.pairs(group)
        assert len(pairs) == 1000
        show(policy + " " + master, pairs)
        if policy == "rule":
            pool += pairs
    assert len(pool) == 2000
    show("rule pooled", pool)
    return pool


def development(pool):
    games = table("games")
    history = json.loads((DATA / "moves.json").read_text(encoding="utf8"))
    assert len(games) == len(history) == 46
    groups = defaultdict(list)
    for r in games:
        g = history[r["game"]]
        assert len(g["actions"]) == len(g["ids"]) == int(r["decisions"])
        assert sum(x[0] == "You" for x in g["history"]) == int(r["decisions"])
        assert int(r["score"]) - int(r["opponent"]) == int(r["spread"])
        groups[r["variant"]].append(dict(r, pair=r["master"] + "/" + r["pair"]))
    print("Totals", {k: sum(int(r[k]) for r in games)
                     for k in ("decisions", "requests", "rejected", "response_chars")})
    for key, rows in groups.items():
        pairs = rating.pairs(rows)
        result = show(key, pairs)
        assert result["performance"] is None
        if key != "astra-v4":
            continue
        assert len(pairs) == 10
        for col in ("greedy_spread", "rule_spread"):
            show("matched " + col, rating.pairs([dict(r, spread=r[col]) for r in rows]))
        vals = pair_values(pairs)
        print("Credit SE over ten deals", stdev(vals)/math.sqrt(len(vals)))
        # Illustration of noise under a known policy. No model confidence interval.
        rng = random.Random(4417)
        baseline = pair_values(pool)
        threshold = mean(vals)
        hits = sum(sum(rng.choices(baseline, k=10))/10 >= threshold for _ in range(100000))
        print("Rule C resamples reaching the observed Astra credit", hits, "/ 100000")


def decisions():
    rows = table("decisions")
    assert len(rows) == 113 and len({(r["game"],r["ply"]) for r in rows}) == 113
    dx = []
    for r in rows:
        assert int(r["bag"]) > 0
        if r["model"] == r["rule"]:
            d = 0
        else:
            d = round(float(r["model_win"]) - float(r["rule_win"]), 2)
        assert d == float(r["delta_pp"])
        dx.append(d)
    same = sum(r["model"] == r["rule"] for r in rows)
    print("Same, better, worse, different but tied", same, sum(x>0 for x in dx),
          sum(x<0 for x in dx), dx.count(0)-same)
    print("Mean pp, without largest", mean(dx), mean(sorted(dx)[:-1]))
    prompt = table("prompt")
    assert len(prompt) == 12
    for model in ("sonnet", "opus"):
        print(model, "mean gain in pp", mean(float(r[model+"_guided"]) -
                                            float(r[model+"_plain"]) for r in prompt))
    cases = table("refill")
    for model in ("Sonnet", "Opus", "Script"):
        for group, seed in (("short","907"),("short","908"),("controls",None)):
            delta = [float(r[model+"_delta_pp"]) for r in cases
                     if r["group"] == group and (seed is None or r["seed"] == seed)]
            assert len(delta) == (10 if seed else 20)
            print(model, group, seed or "both", "mean pp", round(mean(delta), 3))


def draw_luck():
    rows = table("luck")
    assert [int(r["pair"]) for r in rows] == list(range(1000))
    for metric in ("credit", "spread"):
        for timing in ("x_now", "x_next"):
            x = [float(r[timing]) for r in rows]
            y = [float(r[metric]) for r in rows]
            beta = covariance(x[:160], y[:160]) / variance(x[:160])
            adjusted = [a - beta*b for a,b in zip(y[160:], x[160:], strict=True)]
            print(metric, timing, "variance ratio", round(variance(adjusted)/variance(y[160:]), 3))


def ending():
    d = json.loads((DATA / "ending.json").read_text(encoding="utf8"))
    branches = d["replies"]["5F EVADiNG"]
    assert set(branches) == set(d["position"]["unseen"]) == set("ABCHIKLR")
    assert all(b["total"] == b["certified"] and b["lowest"] >= 1 for b in branches.values())
    assert sum(b["total"] for b in branches.values()) == 4618
    assert min(b["lowest"] for b in branches.values()) == 370 + 22 - 314 - 73 - 2*2 == 1
    assert len(d["trap"]["paths"]) == 41 and max(p["margin"] for p in d["trap"]["paths"]) == -7
    print("Ending summary checked across all eight draws.")


if __name__ == "__main__":
    if not __debug__:
        raise RuntimeError("Run with assertions enabled")
    development(benchmarks())
    decisions()
    draw_luck()
    ending()
