# What can the player see?

[Study overview](README.md) · [Blind positions](data/positions.txt) · [Choices and excerpts](data/choices.json) · [Full grades](data/probe.json) · [Reply cards](data/cards.txt)

Two players can choose the same move for different reasons. One can spot an opening, the other can rely on a general rule that happens to work. To separate the two, we held the board fixed and checked specific claims the players made **before seeing any grade**.

## How often did Astra disagree with HastyBot?

We replayed all 20 guided Astra games. On every model turn with at least one tile in the bag, we put native HastyBot in the same seat with the same rack. Astra matched 129 of 190 moves. On the other 61 we simulated both candidates together in MAGPIE. We kept the opponent rack hidden and excluded 28 empty-bag decisions, which need a different judge.

| What Astra changed | Decisions | Astra higher | HastyBot higher | Level | Mean change in win chance |
|---|---:|---:|---:|---:|---:|
| Took more points with a different leave | 34 | 9 | 24 | 1 | ?1.20 pp |
| Took fewer points with a different leave | 8 | 3 | 5 | 0 | ?1.32 pp |
| Same score, different leave | 6 | 2 | 4 | 0 | ?2.24 pp |
| Changed placement or blank assignment, same leave | 13 | 9 | 4 | 0 | +0.13 pp |
| Same play | 129 | ? | ? | ? | 0 |
| **All decisions** | **190** | **23** | **37** | **1** | **?0.33 pp** |

The four-ply estimates favour HastyBot on balance. The columns count the direction of every difference, including tiny ones within sampling noise. The positive placement average is small. These are overlapping positions and the estimates cannot be summed to infer rating or match results. A different comparator explains why the earlier study favoured Astra over the simple arithmetic rule. HastyBot has its own static evaluator.

The categories describe visible choices. The original Astra players submitted IDs only. To test explanations separately, we asked fresh Claude sessions about selected decisions. [All 190 records](data/static.json) ? [Grading commands and checks](METHODS.md#post-game-strategy-audit).

## One letter, two triple words

At 121–122, the rack is DEIIOSS. K1 and K3 both play IODISES for 82, empty the rack and add S to ZOBO. Which would you choose?

All four fresh Claude sessions chose K3. Sonnet identified the difference in its short answer.

> Both score 82, but K1 puts an I on row 1, so an 8-letter word through I on K1 could reach both triple-word squares for 9x.

We checked it. H1 through O1 is eight squares with the I fourth. After K3 the row is empty and disconnected. Under a uniform opponent rack, **16,565,816 of 778,789,440 physical seven-tile racks** can take both triples after K1. That is 2.13%. We counted a rack once even if it fits several words, including blank substitutions. This measures access to one route. It says nothing about the relative cost of all the other replies. The alternative may open a different route. MAGPIE favoured K3 by 1.46 percentage points at four plies and 2.23 at six.

This was also a real disagreement. In development, Astra played K3 and HastyBot would have played K1. We have the original move ID. We do not know whether Astra saw the same danger.

## Where did the comeback chance go?

In P71 B, Astra trailed 325?385 with 12 in the bag. REWORK scored 51 and kept NT. Native HastyBot would have played WORK for 45 in the same corner, keeping ENRT. Four-ply simulation favoured WORK by 10.11 percentage points. At six plies the gap was 12.15.

To distinguish the board from the leave, we enumerated every physical refill from the 19 unseen tiles. Then we put each leave on the other board as a diagnostic. The diagonal cells are real choices. The other two are artificial combinations.

| Board before the opponent replies | Keep NT | Keep ENRT |
|---|---:|---:|
| REWORK | **1,417 / 11,628 (12.2%)** | 292 / 969 (30.1%) |
| WORK | 1,637 / 11,628 (14.1%) | **322 / 969 (33.2%)** |

Holding the board fixed, keeping ENRT instead of NT raises the chance of a playable bingo by about 18?19 percentage points. Changing only the board moves it by 2?3 points. The extra six points came at a real cost to a comeback plan. These are frozen-board opportunities. The opponent may close a lane or create a new one.

**A check against overgeneralising.** In P63 B, Astra took NOON for 18 and kept ESS. HastyBot would have played NON for 15 and kept ENOSS. The same test gives 49.9% after NOON and 57.9% after NON. Yet six-ply simulation favoured NOON by 7.49 points. A higher raw bingo rate cannot settle the choice. [All eight counts and exact board inputs](data/crossed.json).

## A plausible explanation that fails

At 431–415 with one tile in the bag, N10 HEAPER scores 38 and keeps ET. H1 HAET scores 32 and keeps EEP. All four ordinary and prompted sessions took HEAPER. Opus wrote that the threat cancels out, and Sonnet wrote the following.

> The opponent's possible bingo is a risk for both options, so it shouldn't decide the choice.

The risk is real on both boards. **The frequency changes from six draws to two.** If we draw A, our opponent holds EFGINRS and can put FINGERS down column O for 96 beside HEAPER. HAET removes that route. Both models reversed their choice when shown a list of legal immediate outs by draw. Neither list included a recommendation, final margin or solved line.

## When the strongest-looking reply misleads

K11 is the control we wish every lesson had. QAT gives up an immediate losing out on one draw. ROTUNDA gives up three. After seeing those replies both models switched to QAT. The full solve gives QAT one tie and seven losses. ROTUNDA has one win and seven losses. The extra information highlighted the wrong comparison. The player still has to decide what happens on draws where the opponent **cannot** go out immediately.

The same distinction matters for coaching. In K08, Opus originally selected REI, saying that either choice would win. On either A draw, DIATRON for 68 wins against AERO by one. After seeing the reply card, Opus kept REI and gave the correct margin. A move-only test would miss the improvement.

## Eight one-tile positions

Each pair of candidates was solved separately to the end with MAGPIE. Each physical draw has equal weight. The numbers are wins plus half of ties out of eight, from the player's perspective. The simulation column gives estimated win percentages in the same A / B order. It comes from an earlier six-ply candidate scan with about 1,800 samples per play. It uses an unknown opponent rack. The two methods can disagree even with ample sampling because their continuation policies differ.

| ID | A / B | Six plies (%) | Solved credit | What to check |
|---|---|---:|---:|---|
| K01 | FARINAS / AJAR | 61.17 / 37.00 | **5** / 3 | Draw T. ESCALLOP leaves +1 or −1 after rack deductions. |
| K02 | KANT / KENTIA | 100 / 63.17 | **8** / 4 | Draw V. After YRIVD the longer rack can play KNIVE. |
| K04 | OM / MOI | 26.11 / 12.22 | 1 / 1 | A substantial simulation gap disappears. |
| K06 | HEAPER / HAET | 24.94 / 73.11 | 2 / **6** | Parallel bingos on column O. |
| K07 | GRAVED / DEFRAG | 100 / 86.83 | 6 / **7** | The supposedly awkward V can go out in VOL after AQUARIUM on L. |
| K08 | AERO / REI | — | 6 / **8** | Count both copies of A. The same bingo beats only one candidate. |
| K10 | AE / REEN | 100 / 87.78 | **8** / 7 | Drawing Q gives the opponent EPILATES after REEN. |
| K11 | QAT / ROTUNDA | 18.03 / 13.89 | 0.5 / **1** | Surviving the first reply can still leave no way to win. |

K07 and K11 reverse the simulation preference. K04 ties. These were chosen for their teaching value after looking at earlier results. They cannot estimate how often simulation fails in ordinary games. They also illustrate why an engine's full pre-endgame solver is the appropriate reference here. None of the six fresh sessions found DEFRAG.

## How much did the evidence help?

We ran six new Claude sessions through the existing subscription. Each session saw the same two candidate scores, coordinates, leaves, rack, board, scores, unseen pool and bag count. Both alternatives were legal. The model chose one and supplied a short public explanation. These sessions did not play whole games. Four sessions saw all twelve boards, and two saw just the eight one-tile boards with additional reply information. The model did not see a source, label, engine grade, hidden rack or future draw.

| Input | Sonnet 5.5 | Opus 5.5 | Sonnet draw credit | Opus draw credit |
|---|---:|---:|---:|---:|
| Two choices | 2/7 | 2/7 | 32 | 33.5 |
| Plus a request to check a reply | 3/7 | 3/7 | 34 | 34 |
| Plus legal immediate outs by draw | 4/7 | 5/7 | 38.5 | 42.5 |

The first two numeric columns count strict preferences found among the seven non-ties. The last two sum solved credit across all eight boards. Always choosing the better of these two moves earns 44 of 64. We have no guarantee those are the best moves on the board. The last condition gives additional move-generation help and is separate from the original strategy test. Relative to the check prompt, both players gained four wins on K06, gained one on K10 and lost half on K11. Opus gained four more on K02, where neither candidate allowed an immediate out. That last improvement cannot be attributed to a newly identified out. One session per condition leaves session variation, order and selection effects unresolved.

The added prompt read as follows.

> Test each choice against a concrete reply that changes the result. Check lane geometry, the final margin including doubled rack costs, or whether a rack has a usable exit. If the threat fails or applies to both options, discount it.

The cards report the highest-scoring opponent out for each distinct final draw, if one exists. No other continuations are included. The [published excerpts](data/choices.json) are selected verbatim fragments, one per choice in K01–K12 order. Empty entries mark positions outside the card test. Treat the excerpts as claims a player made, with possible errors. The models did not supply their private reasoning.

## A practical way to grade an explanation

* **Placement and access** — Would the named lane still be playable after the other move? K03 tests the geometry and K06 tests the frequency.
* **Rack quality and tempo** — Can the retained letters actually get out? K02 and K07 punish a preference for short or familiar leaves.
* **Score and rack arithmetic** — Calculate the same reply after both choices. A one-point win and a one-point loss can look identical until the final deduction.
* **Uncertainty about unseen tiles** — K10 turns on the one draw where the opponent does not have Q. A seven-in-eight statement can be correct and still miss the decision.
* **Inference from an opponent's behaviour** — Still open. These probes omit move history and use uniform draws. They cannot tell us whether a model reads an exchange, a hesitation or an opponent's decision to avoid an obvious play.

Try asking a student to name a reply, name the draw that permits it and say what would change after the other move. That gives a coach three checkable statements even when the selected move is wrong.
