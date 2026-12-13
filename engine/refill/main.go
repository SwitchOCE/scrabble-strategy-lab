// Temporary single-file tool for comeback.py. Built in a temp dir against the pinned
// Macondo checkout; nothing in the checkout is edited. Reads job lines on stdin.
//
//	scan POOL        lines: id|leave|boardrows  -> JSONL per distinct next rack (leave + draw)
//	reply            lines: boardrows|ourrack|opprack -> JSONL per opponent move
//	bingos           lines: boardrows|rack      -> JSONL per bingo
//
// boardrows is the CGP board field (15 rows joined by '/'). No clock, no RNG.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"sort"
	"strings"

	"github.com/domino14/word-golib/tilemapping"
	"github.com/rs/zerolog"

	"github.com/domino14/macondo/ai/bot"
	"github.com/domino14/macondo/config"
	"github.com/domino14/macondo/cgp"
	"github.com/domino14/macondo/game"
	pb "github.com/domino14/macondo/gen/api/proto/macondo"
	"github.com/domino14/macondo/move"
	"github.com/domino14/macondo/movegen"
)

type world struct {
	g        *game.Game
	our, opp *movegen.GordonGenerator
}

func newWorld(cfg *config.Config, rows string) *world {
	parsed, err := cgp.ParseCGP(cfg, rows+" / 0/0 0 lex CSW24;")
	if err != nil {
		panic(err)
	}
	g := parsed.Game
	g.RecalculateBoard()
	g.SetBackupMode(game.SimulationMode)
	g.SetStateStackLength(4)
	mk := func() *movegen.GordonGenerator {
		p, err := bot.NewBotTurnPlayerFromGame(g, &bot.BotConfig{Config: *cfg}, pb.BotRequest_NO_LEAVE_BOT)
		if err != nil {
			panic(err)
		}
		gen := p.MoveGenerator().(*movegen.GordonGenerator)
		gen.SetGame(g)
		gen.SetPlayRecorder(movegen.AllPlaysRecorder)
		return gen
	}
	return &world{g: g, our: mk(), opp: mk()}
}

func (w *world) rack(s string) *tilemapping.Rack { return tilemapping.RackFromString(s, w.g.Alphabet()) }

type bingo struct {
	Desc  string `json:"d"`
	Score int    `json:"s"`
}

func collect(gen *movegen.GordonGenerator, r *tilemapping.Rack) []bingo {
	gen.GenAll(r, false)
	var out []bingo
	for _, m := range gen.Plays() {
		if m.Action() == move.MoveTypePlay && m.TilesPlayed() == 7 {
			out = append(out, bingo{m.ShortDescription(), m.Score()})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Desc < out[j].Desc
	})
	return out
}

func laneOf(b bingo) string {
	f := strings.Fields(b.Desc)
	return f[0] + ":" + fmt.Sprint(len(f[1]))
}

func subsets(n, k int) []uint {
	var out []uint
	for m := uint(0); m < 1<<uint(n); m++ {
		if bits.OnesCount(m) == k {
			out = append(out, m)
		}
	}
	return out
}

func pick(tiles []byte, mask uint) (chosen, rest []byte) {
	for i, t := range tiles {
		if mask>>uint(i)&1 == 1 {
			chosen = append(chosen, t)
		} else {
			rest = append(rest, t)
		}
	}
	return
}

func key(b []byte) string {
	c := append([]byte(nil), b...)
	sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
	return string(c)
}

type oppStat struct {
	Pairs      float64 `json:"pairs"`
	Zero       float64 `json:"zero"`    // static top reply (ties split evenly) leaves us no bingo
	TopScore   float64 `json:"top"`     // mean top reply score
	BingoAfter float64 `json:"after"`   // mean bingo count after that reply
	BestAfter  float64 `json:"bestaft"` // mean best bingo score after reply, 0 when none
}

type rec struct {
	ID    string   `json:"id"`
	Rack  string   `json:"rack"`
	W     int      `json:"w"`
	N     int      `json:"n"`
	Best  int      `json:"best"`
	Top   []bingo  `json:"top"`
	Lanes []string `json:"lanes"`
	Opp   *oppStat `json:"opp,omitempty"`
}

// replyStats: opponent holds every 7-subset of rest (weights 1 each, physical tiles).
func (w *world) replyStats(ours string, rest []byte) *oppStat {
	g := w.g
	st := &oppStat{}
	tied := 0
	_ = tied
	seen := map[string]int{}
	for _, mk := range subsets(len(rest), 7) {
		o, _ := pick(rest, mk)
		seen[key(o)]++
	}
	for oppRack, wt := range seen {
		if err := g.SetRacksForBoth([]*tilemapping.Rack{w.rack(ours), w.rack(oppRack)}); err != nil {
			panic(err)
		}
		g.SetPlayerOnTurn(1)
		w.opp.GenAll(w.rack(oppRack), false)
		plays := w.opp.Plays()
		top := -1
		for _, m := range plays {
			if m.Action() == move.MoveTypePlay && m.Score() > top {
				top = m.Score()
			}
		}
		var ties []*move.Move
		for _, m := range plays {
			if m.Action() == move.MoveTypePlay && m.Score() == top {
				ties = append(ties, m)
			}
		}
		if len(ties) == 0 {
			continue
		}
		if len(ties) > 24 {
			ties = ties[:24]
		}
		var zero, after, bestaft float64
		for _, m := range ties {
			if err := g.PlayMove(m, false, 0); err != nil {
				panic(err)
			}
			bs := collect(w.our, w.rack(ours))
			g.UnplayLastMove()
			if len(bs) == 0 {
				zero++
			}
			after += float64(len(bs))
			if len(bs) > 0 {
				bestaft += float64(bs[0].Score)
			}
		}
		n := float64(len(ties))
		f := float64(wt)
		st.Pairs += f
		st.Zero += f * zero / n
		st.TopScore += f * float64(top)
		st.BingoAfter += f * after / n
		st.BestAfter += f * bestaft / n
	}
	if st.Pairs > 0 {
		st.TopScore /= st.Pairs
		st.BingoAfter /= st.Pairs
		st.BestAfter /= st.Pairs
	}
	return st
}

func main() {
	zerolog.SetGlobalLevel(zerolog.Disabled)
	cfg := config.DefaultConfig()
	mode := os.Args[1]
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	enc := json.NewEncoder(out)
	worlds := map[string]*world{}
	get := func(rows string) *world {
		if worlds[rows] == nil {
			worlds[rows] = newWorld(cfg, rows)
		}
		return worlds[rows]
	}
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if line == "" {
			continue
		}
		f := strings.Split(line, "|")
		switch mode {
		case "scan":
			pool := []byte(os.Args[2])
			id, leave, rows := f[0], f[1], f[2]
			opp := len(f) > 3 && f[3] == "opp"
			w := get(rows)
			k := 7 - len(leave)
			groups := map[string]*[2]interface{}{}
			var order []string
			for _, mk := range subsets(len(pool), k) {
				d, rest := pick(pool, mk)
				r := key(append([]byte(leave), d...))
				if groups[r] == nil {
					groups[r] = &[2]interface{}{0, rest}
					order = append(order, r)
				}
				groups[r][0] = groups[r][0].(int) + 1
			}
			sort.Strings(order)
			for _, r := range order {
				bs := collect(w.our, w.rack(r))
				rc := rec{ID: id, Rack: r, W: groups[r][0].(int), N: len(bs)}
				lane := map[string]bool{}
				for _, b := range bs {
					lane[laneOf(b)] = true
				}
				for l := range lane {
					rc.Lanes = append(rc.Lanes, l)
				}
				sort.Strings(rc.Lanes)
				if len(bs) > 0 {
					rc.Best = bs[0].Score
					rc.Top = bs[:min(3, len(bs))]
					if opp {
						rc.Opp = w.replyStats(r, groups[r][1].([]byte))
					}
				}
				enc.Encode(rc)
			}
		case "bingos":
			w := get(f[0])
			for _, b := range collect(w.our, w.rack(f[1])) {
				enc.Encode(b)
			}
		case "reply":
			w := get(f[0])
			g := w.g
			if err := g.SetRacksForBoth([]*tilemapping.Rack{w.rack(f[1]), w.rack(f[2])}); err != nil {
				panic(err)
			}
			g.SetPlayerOnTurn(1)
			w.opp.GenAll(w.rack(f[2]), false)
			for _, m := range w.opp.Plays() {
				if m.Action() != move.MoveTypePlay {
					continue
				}
				if err := g.PlayMove(m, false, 0); err != nil {
					panic(err)
				}
				bs := collect(w.our, w.rack(f[1]))
				g.UnplayLastMove()
				best := 0
				if len(bs) > 0 {
					best = bs[0].Score
				}
				enc.Encode(map[string]interface{}{"d": m.ShortDescription(), "s": m.Score(), "n": len(bs), "best": best})
			}
		}
	}
}
