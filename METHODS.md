# Evidence and reproduction

[Overview](README.md) · [PDF brief](scrabble-strategy-lab.pdf) · [Decision records](data/decisions.csv)

This is a curated research snapshot, 13 December 2026. The public files contain derived measurements, recorded game actions, the player display and native harnesses. The original local experiment driver, account details, tool transcripts, word lists, media, and the separate confirmation archive are excluded. All full-game model play is historical. Running these checks requires no model access.

## Start with the observations

From the root of this repository, use Python 3.11 or newer with assertions enabled. The report uses only the standard library. The optional viewer test needs Node.js.

```sh
python report.py
node test_review.cjs
```

The first command reconstructs results from the published rows. It checks both seats, score arithmetic, game and decision counts, MAGPIE deltas, the summary of the endgame proof and the draw-luck analysis. It resamples the scripted control with a fixed seed. The second uses a minimal DOM to check the lesson logic. Open [review.html](review.html) locally in a browser to use it. The exercise choices are a small teaching selection. The full-game model could query the complete legal set.

## Conditions and information

* Two-player CSW24. [Macondo revision 9c33baa](https://github.com/domino14/macondo/tree/9c33baa636258ce1a2add1e843f9c8ce1a939436) generated and scored moves and ran native HASTY_BOT through its static turn selector. [MAGPIE revision b781018](https://github.com/jvc56/MAGPIE/tree/b78101815898641c5f449a7d8b51101b58a2caf0) was a separate post-play evaluator and move-generation cross-check. No engine preference was delivered to the player.
* The [bridge](engine/bridge/main.go) replays a seeded deal from recorded actions. The player sees its own rack, scores, bag count, unseen multiset, board, scoreless count and public history. Actions carry placement, letters, points and leave. A lowercase letter represents a blank on the board. A question mark represents an unplayed blank. The opponent rack becomes inferable when the bag is empty.
* [Display 4](compact.py) groups by leave and sorts groups by maximum immediate score. It shows one maximum per leave, exchanges and pass. Extra placements within one point of that maximum appear when the leave is empty, includes a blank or scores within eight of the top. The player can query all actions, ties, a leave or filters such as a square. Shuffled IDs break display ties. Model selections must have been displayed. This reduces the attention burden and is a significant part of the assistance.
* A separate session played each main game. It could use only the printed game commands. The harness used receipts, logged access and independently replayed commands. That is an instruction and audit boundary. It cannot prove which text the model attended to. There was no tournament clock. The released replay utility is for analysis and must stay outside a blind player's context.
* The 20 primary development games used GPT-6.3 Astra at medium effort and the cue below. Instructions asked players to maximise winning chances, then final spread. The operator supplied a game-specific start command and prohibited outside assistance. The guide is quoted verbatim.

> As a starting estimate add to the score for the tiles you keep: +23 per blank, +8 per S, +2 each for having E and R, -5 for Q without U, -3 per duplicate beyond the first except S and blank. Ignoring blanks, subtract 2 per vowel/consonant imbalance beyond one (vowels AEIOU), and another 3 for three or more letters all of one kind. Below 14 tiles in the bag multiply the adjustment by bag/14. At zero use score minus twice the face value left. Compare the best few estimates. Overrule this when the board, likely reply or finishing sequence gives a concrete reason.

The deterministic comparator, Rule C, uses [the same arithmetic](heuristic.py) without discretion. The matched controls take the first maximum in the original shuffle. [Large scripted batches](engine/rules/main.go) break ties with a hash of the deal seed and decision counter and only offer a pass when no other play is generated. The native model interface always offers a pass and both opening orientations. This matters when comparing methods.

## Full-game records

Each deal has two seats, one moving first and one moving second. The pair shares the opening racks and paired bag. A difference in how many tiles are used changes the continuation. Exchanges can break an exact mirror. The independent unit is the deal. See [games.csv](data/games.csv) for scores, matched controls, display version and usage. [moves.json](data/moves.json) contains the model actions in bridge format, selected IDs and public histories. Explicit tile placements use zero-based row-major board indices.

| Group | Pairs | W-L | Mean spread | Interpretation |
| --- | ---: | ---: | ---: | --- |
| Astra v4 with cue | 10 | 10-10 | -21.30 | P58, 59, 60, 63, 68, 69, 71-74 |
| Astra earlier displays | 2 | 2-2 | -7.00 | P53, 55. The EVADiNG example comes from P55 |
| Astra plain | 1 | 1-1 | +17.50 | P62 shares P63's deal |
| Sonnet 5.5 fresh sessions | 3 | 3-3 | +7.83 | P66, 67, 70. P70 shares P69's deal |
| Sonnet 5.5 two games per session | 2 | 2-2 | +19.25 | P64, 65 repeat the P66, 67 deals |
| Opus 5.5 initial runs | 4 | 3-5 | -17.50 | P51, 52, 54, 56 across two displays |
| Opus 5.5 compact repeat | 1 | 1-1 | -35.50 | P57 repeats P56's deal |

Models are identified by the session configurations recorded during play. The samples are unequal and the opponents' draws differ. The table cannot rank the models. Four commands were rejected across 46 games. P51 had a failed leave lookup. P62 and P63 had session interruptions and resumed from saved moves in replacement contexts. P63 and P73 had rejected submissions. P68 had a stale index request. No accepted move was replaced. Inspect the per-game rejection column for counts.

## How much does a move list buy?

| Script against HastyBot | Master seed | Games | Adjusted credit | Local performance (paired 95% interval) |
| --- | --- | ---: | ---: | ---: |
| Highest score | 20261213 | 2,000 | 36.07% | 1,870 (1,846 to 1,893) |
| Rule C | 20261213 | 2,000 | 44.50% | 1,980 (1,958 to 2,003) |
| Rule C | 20270102 | 2,000 | 44.51% | 1,981 (1,959 to 2,002) |
| Six more tile values | 20261213 | 2,000 | 46.18% | 2,002 (1,980 to 2,024) |
| Six more tile values | 20270102 | 2,000 | 45.33% | 1,991 (1,970 to 2,012) |

The [six-value script](engine/six/main.go) adds 3 per X and 5 per Z, subtracts 5 per V and 3 per W, and subtracts an additional 5 per Q without U and 3 per U without Q before the bag discount. We kept the original guide for model play. The [10,000 rows](data/benchmarks.csv) reuse the same two sets of 1,000 pairs. There are 2,000 distinct deals across these scripts.

[Woogles' fixed bot ratings](https://blog.woogles.io/posts/2026-11-30-new-ratings/) and [v2 calibration](https://github.com/woogles-io/liwords/blob/a4dccab374cb08cec747a567f1f5d07e6c21ec02/docs/ratings_plan.md) motivate the scale. The [local calculation](rating.py) fixes HastyBot at 2,050 with zero deviation. Expected credit at rating R is 1 / (1 + exp((2050 - R) / 315)). A tie gets half credit. Winning margins increase the weight up to 125 points, with symmetric treatment of losses. At 2,000 a one-point win earns about 0.969 and the expected credit is 0.4604.

For large samples we invert the mean credit gap and its approximate 1.96 standard-error band across paired deals. The resulting interval covers deal sampling only. It cannot account for calibration error, opponent style, model changes or the advantage of automatic word generation. The code withholds performance estimates below 30 pairs. No LLM in this release qualifies. No chronological account update, human title or live site ranking follows from these games.

**Uncertainty check.** The pooled arithmetic script has local performance 1,980.5 (1,965.0 to 1,995.9). From its 2,000 pair averages, sample ten with replacement 100,000 times, Python seed 4417. 33,059 sets equal or exceed Astra's observed credit. This illustrates sampling noise under a known policy. It is neither a model confidence interval nor a paired test of superiority.

## Same-board comparisons

The first six Astra v4 deals contain 131 decisions. We excluded 18 empty-bag turns from this diagnostic. The remaining [113 rows](data/decisions.csv) include identical choices at zero, with empty simulation fields. Ply is one-based across both seats. The paired difference is model minus rule in win percentage points. [MAGPIE input](data/magpie.json) contains the three exact console commands for each disagreement, keyed by game and ply. Run each group from a clean CSW24 position in the pinned engine. Each CGP leaves the opponent rack unspecified. We compared two candidates in round-robin mode at four plies with 2,400 total iterations, one thread and seed 1831.

The observed 25 favourable and seven unfavourable differences include differences smaller than simulation noise. One additional disagreement tied at reported precision. The positions came from games played by Astra. Subsequent engine play estimates opportunity, and cannot tell us how the model would play the continuation. Our independent [endgame proof](ending.py) is separate from this analysis.

## Prompt transfer

* [Twelve positions](data/prompt.csv) with 18 to 60 in the bag, six S racks without a blank, three with neither and three with one blank. A 4,000-action cap excluded six large blank cases before play. We gave each Claude model the same legal list with and without the cue. MAGPIE estimated win percentages at four plies with about 1,500 samples per candidate. Sonnet gained 1.56 percentage points and Opus 1.54 on average. These are selected boards.
* [Forty closing positions](data/refill.csv) with two to six tiles in the bag, a full blank-free rack and a deficit of 15 to 65. In each sample of 20, ten targets required giving up at least two and at most ten points to retain seven tiles. Ten controls allowed a full rack at the top score and a short rack within ten. The experimental prompt added ten points to a placement that would draw back to seven, subject to a concrete override. We compared both prompts for each model on both sets. One session covered each set per model and prompt. The table reports six-ply changes with about 3,000 samples per candidate. The crossover reused these boards.
* Sonnet gained 6.49 and 6.18 points on the two target sets but lost 0.77 across controls. Opus gained 8.18 and lost 0.83 on the targets. The effect did not transfer reliably. We excluded that bonus from the player.

## Draw luck

[Alex Dings's explanation](https://www.youtube.com/watch?v=4cYOtxPAAw8&t=248s) suggested evaluating a draw after the opponent replies. The [scripted replay](engine/draws/main.go) compared the static opportunity on the actual rack to eight random redraws, keeping the leave. We excluded openings, stopped at the first exchange and required 14 or more tiles after drawing. We checked that replay preserved every scripted score.

For each timing, subtract a fitted multiple of net draw opportunity from the result. The coefficient is covariance divided by variance, trained on pairs 0-159 of [the draw data](data/luck.csv). On the other 840 pairs, scoring after the reply reduced the variance of adjusted credit by 21.3% and spread by 45.7%. This finding concerns Rule C games. The primary measurement on Astra uses no luck correction.

## Compute and scope

No fine-tuning, reinforcement learning or model weight updates. Agents used existing subscriptions and CPU engine evaluations. The 46 native development games here account for 503 model decisions, 569 interface requests and 1,790,410 returned characters. These counts omit prompt screens, exploratory simulation-opponent games and confirmation. The four Rule C and six-value batches of 2,000 games ran in 118.6 to 128.0 seconds each with two Go workers. The draw timing replay used about 279 seconds. Such timings exclude the models' reasoning and other engine work.

At the pause the research goal counter read 3,646,793 tokens and 20,572 seconds. These figures include coordination and engineering. They are separate from Claude subscription usage, cover a different scope from the released games and cannot establish total cost or GPU hours. We have no full provider-level bill.

A separate frozen attempt planned 396 paired deals, with futility checks at 50, 100, 200 and 300. It paused after 12 pairs for usage reasons. The 24 games were replay-checked. We disclose no scores or selections from those games here.

## Reproduce with local engine data

**Optional Python proof.** Set `CSW24_TEXT` to your own UTF-8 text lexicon, one word per line, then run `python ending.py`. The [position and reply counts](data/ending.json) cover P55 A ply 25. The verifier indexes words by anagram, enumerates every legal opponent reply including pass, checks immediate finishes, and traverses the GADSMEN counterline. It needs no Macondo binary.

**Optional native replay.** Supply your own clean Macondo checkout at the revision above, Go toolchain (the lab ran Go 1.27.4), and configured Macondo data directory with CSW24 and leave values. The test KWG SHA256 was `62ca7a84f07429a9976f77a4f74b94911aca5d49cce050dce72dd0e032c0566f`. From the release root, with `MACONDO` and `MACONDO_DATA_PATH` exported, a POSIX example follows.

```sh
lab="$PWD"
(cd "$MACONDO" && go build -o "$lab/bridge" "$lab/engine/bridge/main.go")
python replay.py ./bridge
python replay.py ./bridge --game p58-a --turn 5
python replay.py ./bridge --game p58-a --turn 5 --query leave I
(cd "$MACONDO" && go build -o "$lab/rules" "$lab/engine/rules/main.go")
./rules -master 20261213 -start 0 -pairs 1000 -policy C -out rule.csv
python rating.py rule.csv
```

[Replay](replay.py) submits the recorded wire actions, verifies legal play and HastyBot responses, and compares histories and final results. The optional turn view reconstructs v4 from a one-based model decision number. It omits original receipts and operator commands. Queries include `all`, `ties S` and `where min=40`. Keep operator access and the archive away from players. Building the other Go files works the same way. Use policy A for score only and C for the rule, six-value or draw logger harness. Each directory is a standalone executable built against Macondo. Source comments sometimes refer to earlier lab filenames. No engine checkout, proprietary dictionary or training dataset is bundled.

## Post-game strategy audit

[Strategy study](STRATEGY.md) ? [Raw comparison](data/static.json) ? [All twelve positions and paired grades](data/probe.json) ? [Legal reply check](data/replies.json)

The supplementary study added 61 four-ply and 20 six-ply paired simulations, or roughly 303,000 candidate rollouts. The one-tile solves and earlier candidate scans were reused. The supplementary study used the existing Astra development archive. It added six Claude sessions, 64 paired decisions with short explanations, and CPU evaluation. Four sessions chose on 12 boards each and two chose on eight each. These are additional to the counts at the pause. There were no new Astra games or changes to model weights. All information about HastyBot choices, future outcomes and simulation results was withheld from the Claude sessions.

Run the following from the repository root. The first two commands are offline and require only Python. The third requires a local CSW24 text dictionary as described above.

```sh
python strategy.py
python strategy.py --commands > comparisons.in
python probe_check.py
```

The command file is for a configured MAGPIE build, using the same pins as above. Pre-endgame verification is computationally expensive. Each candidate is solved alone and required a completed search with no cut. Here is how to reproduce the post-game HastyBot recommendations in a separate binary using the same Macondo environment as the native replay.

```sh
lab="$PWD"
python strategy.py --offline-source > "$lab/offline.go"
(cd "$MACONDO" && go build -o "$lab/offline" "$lab/offline.go")
python strategy.py --replay ./offline
```

Keep this binary separate from player tools. It calls GenBestStaticTurn in the model seat on the original state, before applying the recorded choice. Game identifiers end with the one-based model turn. We compared the full placement, including which tile was blank. Different orientations of the same opening and equally valued alternatives can therefore count as disagreements. We make no assumption that HastyBot strictly prefers its tie-break. Each difference received a joint four-ply simulation with 1,500 samples per candidate, seed 1831. A second pass used six plies with 3,000 per candidate, seed 423091, on differences of at least two percentage points and on six selected decisions (P58 A 5, P60 A 3, P60 B 9, P71 A 4, P74 A 7 and P68 B 8). The threshold used the original floating-point subtraction. The average includes unchanged choices at zero. These are correlated counterfactual estimates along the model's path.

The targeted sets use a fixed shuffle (Python Random seed 1743) of eight one-tile finishes and four midgame decisions, including the within-board order of A and B. All players saw the same order, apart from the omitted midgames in the card condition. The [base display](data/positions.txt) and [extra information](data/cards.txt) are included. A final draw is assumed uniform. On both displays, lowercase is a blank, a row number first means horizontal, and a column letter first means vertical. Neither the K03 count nor the one-tile solver conditions on opponent history.

For the two rack-versus-board comparisons we selected one large gain and one large loss while trailing with 12 in the bag. The scanner counts a seven-tile rack once whenever it has at least one legal bingo on the frozen board, weighted by physical tile multiplicity. The two crossed combinations in each case are artificial. To recompute all eight counts, use the same Macondo environment.

```sh
lab="$PWD"
(cd "$MACONDO" && go build -o "$lab/refill" "$lab/engine/refill/main.go")
python strategy.py --refill ./refill
```

## Acknowledgements

Thanks to César Del Solar and the Macondo and Woogles contributors, the MAGPIE contributors, and the players who explain difficult decisions publicly. The seven-versus-eight exercise draws on the [official game record](https://event.scrabbleplayers.org/cgi-bin/showgcg.pl?id=/nsc2025/12;turn=gcg) and [Will Anderson and Mack Meller's commentary](https://www.youtube.com/watch?v=oAC0z0d1pJg&t=1125s). The original game was in the North American division. The exercise replays the position under CSW24 and labels its hypothetical change. The speaker's inference and our random-rack calculations answer different questions. The release contains no video or caption transcripts.
