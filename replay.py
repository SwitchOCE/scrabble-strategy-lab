"""Replay the published development games or reconstruct one public v4 turn."""
import argparse
import csv
import hashlib
import json
from pathlib import Path
import subprocess

import actions
import catalog
import compact

ROOT = Path(__file__).resolve().parent / "data"


def request(row, wires, view=False):
    return dict(op="replay", master=int(row["master"]), pair=int(row["pair"]),
                seat=int(row["seat"]), actions=wires, audit=False, verify=True,
                want_actions=view)


def ask(p, req):
    p.stdin.write(json.dumps(req) + "\n")
    p.stdin.flush()
    answer = json.loads(p.stdout.readline())
    if not answer["ok"]:
        raise ValueError(answer["error"])
    return answer


def check(row, game, result):
    final = result["final"]
    assert result["over"] and final["history"] == game["history"]
    assert final["spread"] == int(row["spread"])
    assert final["standard"] == [int(row["score"]), int(row["opponent"])]


def make_view(row, turn, reply):
    assert not reply["over"] and int(row["display"]) == 4
    key = "/".join([row["master"], row["pair"], row["seat"], str(turn - 1)])
    seed = hashlib.sha256(key.encode()).hexdigest()
    return actions.player_view(reply["state"], actions.to_actions(reply["actions"]), seed)


def main(args):
    with (ROOT / "games.csv").open(encoding="utf8", newline="") as f:
        rows = {r["game"]: r for r in csv.DictReader(f)}
    games = json.loads((ROOT / "moves.json").read_text(encoding="utf8"))
    assert rows.keys() == games.keys()
    with subprocess.Popen([args.engine], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                          encoding="utf8") as p:
        try:
            assert json.loads(p.stdout.readline())["ready"]
            if args.game:
                name, turn = args.game, args.turn
                row, game = rows[name], games[name]
                if int(row["display"]) != 4 or not 1 <= turn <= len(game["actions"]):
                    raise ValueError("Select a display-4 game and a valid 1-based player turn")
                reply = ask(p, request(row, game["actions"][:turn-1], True))
                view = make_view(row, turn, reply)
                pages = compact.build(view, catalog.parse(args.query or ["index"]))
                for page, _, _ in pages:
                    print(page)
            else:
                for name, game in games.items():
                    row = rows[name]
                    result = ask(p, request(row, game["actions"]))
                    check(row, game, result)
                print(f"Verified {len(games)} histories and final results.")
        finally:
            p.stdin.close()


if __name__ == "__main__":
    if not __debug__:
        raise RuntimeError("Enable assertions")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("engine", help="Path to the built native bridge")
    parser.add_argument("--game")
    parser.add_argument("--turn", type=int, default=1)
    parser.add_argument("--query", nargs="+")
    main(parser.parse_args())
