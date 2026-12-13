# When should a language model overrule a leave heuristic?

[Read the five-page brief](scrabble-strategy-lab.pdf) · [Download the interactive exercises](https://github.com/SwitchOCE/scrabble-strategy-lab/raw/refs/heads/main/review.html) · [Methods and reproduction](METHODS.md) · [Game records](data/games.csv)

César, this started with a question about using a language model to explain an engine's choices. What happens if we ask the model to **make the choice first**, before it sees any evaluation?

We gave Macondo the job of finding and scoring plays. The model could inspect the board, the rack, the unseen pool, the public history and every legal action. We gave it a short guide to valuing the tiles it kept and permission to ignore the guide for a concrete reason.

**GPT-6.3 Astra went 10-10 against native HastyBot. So did the arithmetic rule on its own.** The most interesting results were the positions where the two disagreed.

## Try one before reading the results

An earlier pilot game. You lead **370 to 314**. One tile remains in the bag. The unseen pool is **ABCHIKLR**. Which of these three plays wins on every draw, even against best defence?

![Board with ADEGNSV and three plays. 4F GADSMEN for 26 keeps V. 5F EVADiNG for 22 keeps S. N2 VAG for 17 keeps DENS.](position.png)

<details>
<summary><strong>Reveal the choice and the proof</strong></summary>

Astra chose **5F EVADiNG**. The italic I was already on the board as a blank. Draw L and the reply can be 3D BRACKISH. Draw R and it can be 3D BLACKISH. Each scores 73 and goes out, catching SL or SR.

**56 + 22 - 73 - 4 = 1.** You win by one.

Across all eight possible final draws there were 4,618 opposing replies, counting passes. Each of the other 4,616 allowed an immediate winning out. The arithmetic rule preferred GADSMEN. Draw B and the opponent can strand the V through a six-play sequence that works across all 41 paths of defence. The static Macondo choice, VAG, loses to both bingos by 12.

[Inspect the draw table](data/ending.json) or [run the independent proof](ending.py) with a CSW24 text lexicon. This establishes the move's properties. We only recorded the model's choice, so we cannot say whether it found the proof.

</details>

## Can the model explain an exception?

On the same 190 nonempty-bag turns, Astra and native HastyBot disagreed 61 times. Four-ply simulation favoured HastyBot on 37 of those, Astra on 23, and tied once. The average over all 190 was ?0.33 percentage points for Astra. Thirteen differences kept exactly the same letters. In one, both placements of IODISES scored 82. Astra avoided a double triple that HastyBot opened. Four fresh Claude sessions chose the same placement as Astra, and all four mentioned the top row. We checked the risk against the unseen tiles.

We also caught convincing mistakes. Six-ply simulation and every fresh model session preferred GRAVED over DEFRAG. Solving the position to the end reversed that preference. [Try the twelve decisions and inspect the explanations](STRATEGY.md). The original Astra players recorded move IDs only. We cannot attribute later explanations to them.

## What happened over full games?

Each of ten independent CSW24 deals was played from both seats against the same pinned HastyBot. The three players below began with the same deals. Their subsequent draws could diverge.

| Player | Wins | Losses | Mean spread | Adjusted credit |
| --- | ---: | ---: | ---: | ---: |
| Highest immediate score | 6 | 14 | -49.0 | 30.11% |
| Score plus leave rule | 10 | 10 | -16.2 | 49.60% |
| Astra with the rule as guidance | 10 | 10 | -21.3 | 49.69% |

On [the Woogles scale](https://blog.woogles.io/posts/2026-11-30-new-ratings/), HastyBot is fixed at 2,050. A 2,000 player would need 46.04% adjusted credit. Astra's margin over that target was 3.65 percentage points, with a standard error of 7.25. **The games leave 2,000 plausible and unproven.** They tell us little about unaided word finding or human tournament strength.

The rule alone was surprisingly competitive. Across 4,000 scripted games, it scored an estimated **1,981** on the same local scale. In 100,000 resamples of ten paired deals, that policy matched or beat Astra's observed credit about one time in three.

## What changed when the model disagreed?

For the first six guided deals with the compact display, we held each board fixed and used MAGPIE after the game. We counted all 113 decisions with tiles still in the bag.

| Outcome on the same board | Decisions |
| --- | ---: |
| Identical choice | 80 |
| Simulation favoured Astra | 25 |
| Simulation favoured the rule | 7 |
| Different choices with equal estimates at reported precision | 1 |

The mean difference was **+0.50 percentage points of simulated win chance per decision**. Removing the biggest gain reduced it to +0.27. These estimates share games and positions. They cannot be added up to estimate a game win rate.

* **A good exception.** Astra played ONUS for 22, spending an S. The rule played EE for 20 and kept both S tiles. Four-ply simulation favoured ONUS by 26.34 percentage points.
* **A costly exception.** Astra played CAZ for 47, leaving IINY. CYANIZE scored 46 and left I. Four-ply simulation favoured the rule by 6.56 points.

[See every decision](data/decisions.csv) · [See where prompt changes failed to transfer](METHODS.md#prompt-transfer)

## Who did the work?

SwitchOCE proposed the hypothesis, set the goal and the information boundary, suggested testing strategic exceptions and draw luck, and asked for coaching examples useful to club players. The owner stayed hands-off during implementation and play.

GPT-6.3 Astra organised the work, wrote and tested the harness with agent assistance, designed the comparisons, coordinated Claude experiments, checked results and assembled the exercises. Separate model sessions chose the plays. We used existing models with no fine-tuning. The [compute record](METHODS.md#compute-and-scope) separates scripted CPU work, model decisions and session usage.

## Explore the release

* **For players** · Save [review.html](https://github.com/SwitchOCE/scrabble-strategy-lab/raw/refs/heads/main/review.html) and open it locally. Try 36 interactive exercises with selected candidates. Start with the one-tile finish above. The Anderson and Meller pair lets you compare seven and eight in the bag.
* **For researchers** · Run `python report.py` with Python 3.11 or newer. The published tables need no model, engine, network or dictionary. [Reproduction notes](METHODS.md) cover native replay and the separate optional endgame proof.
* **For engine authors** · Inspect the [native Macondo bridge](engine/bridge/main.go), [compact display](compact.py), [leave heuristic](heuristic.py) and [46 recorded games](data/moves.json).

The separate confirmation experiment is paused after 24 games. Its deals and results are excluded. The question I'd most like to hear your take on, César, is how you would test whether the model recognises **when** to override the rule, after controlling for what the move display makes easy to see.
