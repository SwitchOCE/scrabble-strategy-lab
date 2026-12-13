// Delayed-luck logger (DELAYED.md): luck.go with a second timing. For each counted
// draw the same real rack and the same 8 redraws (luck.go's aux stream and key) are
// scored twice: on the board just after the drawer's play (as luck.go) and on the
// board after the opponent's actual reply. A draw counts only if at least
// minBagAfter tiles stay in the bag after it, so the reply is never an endgame
// position. -turnlog writes one row per draw.
//
// Luck logger (LUCK.md): rules.go unchanged in play, plus a measurement of each
// player's tile-draw luck that no player sees. -turnlog writes one row per draw
// instead of rules.go's per-turn log. The luck code only reads the game (bag
// copy before PlayMove, rack and board after it), uses its own move generator and
// its own random stream (math/rand/v2 ChaCha8 keyed by a fixed label, pair, half and
// turn, never the pair seed or the game RNG), and runs after the move was chosen.
// luck_trial.py proves the game rows equal the saved Rule C run.
//
// Rules screen: four fixed, model-free move policies against the stock Macondo
// HASTY_BOT, on the floor.go harness (same seeds, paired bags, seat swap, legality
// and enumeration checks). Derived from floor.go, which is not edited; policy A
// reproduces floor.go exactly (rules_run.py regress proves it). Built in a temporary
// directory against the pinned Macondo checkout (see rules_run.py).
//
//	rules -master N -start I -pairs K -out file.csv -policy A|B|C|D [-mode floor|mirror]
//	rules -mode selftest < lines of "POLICY SCORE BAG LEAVE"   (no engine, prints keys)
//
// Policies (all deterministic; ties broken as floor.go: uniform over the canonical
// move-key order, index from sha256(pair seed, decision counter)):
//
//	A  maximise immediate score
//	B  maximise score, then the full leave heuristic (bag empty: minus 2x face value)
//	C  maximise score + heuristic, scaled by min(1, bag/14) (bag empty: minus 2x face value)
//	D  as C with the premium bonus only (+23 blank, +8 S)
//
// Scores are compared in exact integers: C and D use 14*score + min(14,bag)*adjustment.
//
// Each pair i plays seed DeriveSeed(master, i) twice with paired bags
// (game/pairedbag.go). Seat 0 moves first and draws from the back of the bag,
// seat 1 from the front. Half 0 puts the score-only player in seat 0, half 1
// in seat 1. Everything is a pure function of (master, pair index): no clock,
// no global RNG, no dependence on other pairs or on worker count.
//
// mode=mirror plays HASTY_BOT on both seats (A in seat 0 for half 0, seat 1 for
// half 1) so the harness can be compared line by line with native
// "autoplay -gamepairs -seed N".
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"flag"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/domino14/word-golib/tilemapping"
	"github.com/rs/zerolog"

	"github.com/domino14/macondo/ai/bot"
	aiturnplayer "github.com/domino14/macondo/ai/turnplayer"
	"github.com/domino14/macondo/automatic"
	"github.com/domino14/macondo/board"
	"github.com/domino14/macondo/config"
	"github.com/domino14/macondo/equity"
	"github.com/domino14/macondo/game"
	pb "github.com/domino14/macondo/gen/api/proto/macondo"
	"github.com/domino14/macondo/move"
	"github.com/domino14/macondo/movegen"
)

const lexicon = "CSW24"

type env struct {
	g      *game.Game
	hasty  [2]*bot.BotTurnPlayer // one HASTY_BOT per seat, like native autoplay
	scorer *bot.BotTurnPlayer    // used only for its move generator (all plays)
	feat   *movegen.GordonGenerator // luck feature only: top static play, leave-table equity
}

const luckAlts = 8 // alternative draws per real draw, fixed before any result

const minBagAfter = 14 // a draw counts only if this many tiles remain after it

// pending is a counted draw waiting for the opponent's reply.
type pending struct {
	seat        int
	head        string // pair,half,turn,seat,who,on,bag,ndraw,leave,drawn
	real, alt   []tilemapping.MachineLetter
	altRacks    [luckAlts][]tilemapping.MachineLetter
	nowReal     float64
	nowAlts     [luckAlts]float64
}

type row struct {
	pair, seat, spread, a, b, turns int
	aBingos, bBingos                int
	aExch, bExch, aPass, bPass      int
	decisions, tied, zeroDecisions  int
	dupes                           int
	dev, devPts, blankUsed, sUsed   int
	end                             string
	deal                            string
}

func newEnv(cfg *config.Config) (*env, error) {
	ld, err := tilemapping.ProbableLetterDistributionName(lexicon)
	if err != nil {
		return nil, err
	}
	rules, err := game.NewBasicGameRules(cfg, lexicon, board.CrosswordGameLayout, ld, game.CrossScoreAndSet, game.VarClassic)
	if err != nil {
		return nil, err
	}
	g, err := game.NewGame(rules, []*pb.PlayerInfo{{Nickname: "p1", RealName: "p1"}, {Nickname: "p2", RealName: "p2"}})
	if err != nil {
		return nil, err
	}
	e := &env{g: g}
	mk := func(code pb.BotRequest_BotCode) (*bot.BotTurnPlayer, error) {
		conf := &bot.BotConfig{Config: *cfg}
		p, err := bot.NewBotTurnPlayerFromGame(g, conf, code)
		if err != nil {
			return nil, err
		}
		p.MoveGenerator().(*movegen.GordonGenerator).SetGame(g)
		return p, nil
	}
	for i := range e.hasty {
		if e.hasty[i], err = mk(pb.BotRequest_HASTY_BOT); err != nil {
			return nil, err
		}
	}
	if e.scorer, err = mk(pb.BotRequest_NO_LEAVE_BOT); err != nil {
		return nil, err
	}
	leaves, err := equity.NewExhaustiveLeaveCalculator(lexicon, cfg, "")
	if err != nil {
		return nil, err
	}
	fp, err := aiturnplayer.NewAIStaticTurnPlayerFromGame(g, cfg, []equity.EquityCalculator{leaves})
	if err != nil {
		return nil, err
	}
	e.feat = fp.MoveGenerator().(*movegen.GordonGenerator)
	e.feat.SetBestMoveCarry(false)
	e.feat.SetPlayRecorderTopPlay()
	e.feat.SetGame(g)
	return e, nil
}

// moveKey identifies a move by what it does to the board / rack, independent of
// generation order and of orientation (a one-tile play is the same move in
// either direction).
func moveKey(m *move.Move) string {
	switch m.Action() {
	case move.MoveTypePass:
		return "0pass"
	case move.MoveTypeExchange:
		t := append([]byte(nil), toBytes(m.Tiles())...)
		sort.Slice(t, func(i, j int) bool { return t[i] < t[j] })
		return fmt.Sprintf("1x%v", t)
	case move.MoveTypePlay:
		r, c, v := m.CoordsAndVertical()
		var sb strings.Builder
		sb.WriteString("2p")
		for i, t := range m.Tiles() {
			if t == 0 {
				continue
			}
			rr, cc := r, c
			if v {
				rr += i
			} else {
				cc += i
			}
			fmt.Fprintf(&sb, "%d,%d,%d;", rr, cc, t)
		}
		return sb.String()
	}
	panic("unexpected move type")
}

func toBytes(w tilemapping.MachineWord) []byte {
	b := make([]byte, len(w))
	for i, t := range w {
		b[i] = byte(t)
	}
	return b
}

// enumerate returns every distinct legal move for seat (plays, exchanges when
// allowed, pass when nothing else exists), deduplicated by moveKey.
func (e *env) enumerate(seat int) (moves map[string]*move.Move, maxScore, dupes int) {
	g := e.g
	gen := e.scorer.MoveGenerator().(*movegen.GordonGenerator)
	gen.SetPlayRecorder(movegen.AllPlaysRecorder)
	unseen := int(g.RackFor(1-seat).NumTiles()) + g.Bag().TilesRemaining()
	exchAllowed := unseen-game.RackTileLimit >= g.ExchangeLimit()
	gen.SetMaxCanExchange(game.MaxCanExchange(unseen-game.RackTileLimit, g.ExchangeLimit()))
	gen.GenAll(g.RackFor(seat), exchAllowed)
	moves = map[string]*move.Move{}
	maxScore = math.MinInt
	for _, m := range gen.Plays() {
		k := moveKey(m)
		if old, ok := moves[k]; ok {
			if old.Score() != m.Score() {
				panic("same move scored twice differently: " + k)
			}
			dupes++
			continue
		}
		moves[k] = m
		if m.Score() > maxScore {
			maxScore = m.Score()
		}
	}
	if len(moves) == 0 {
		panic("no legal move generated")
	}
	return
}

// ---- policies ---------------------------------------------------------------

// Standard English tile values; the blank ('?') is worth 0.
var tileValue = map[byte]int{'A': 1, 'B': 3, 'C': 3, 'D': 2, 'E': 1, 'F': 4, 'G': 2, 'H': 4, 'I': 1, 'J': 8,
	'K': 5, 'L': 1, 'M': 3, 'N': 1, 'O': 1, 'P': 3, 'Q': 10, 'R': 1, 'S': 1, 'T': 1, 'U': 1, 'V': 4, 'W': 4,
	'X': 8, 'Y': 4, 'Z': 10, '?': 0}

func isVowel(c byte) bool { return c == 'A' || c == 'E' || c == 'I' || c == 'O' || c == 'U' }

func faceValue(leave string) int {
	v := 0
	for i := 0; i < len(leave); i++ {
		v += tileValue[leave[i]]
	}
	return v
}

// premium is the blank/S part of the heuristic: +23 per retained blank, +8 per retained S.
func premium(leave string) int {
	h := 0
	for i := 0; i < len(leave); i++ {
		switch leave[i] {
		case '?':
			h += 23
		case 'S':
			h += 8
		}
	}
	return h
}

// fullHeur is the whole human-readable leave heuristic, in whole points.
func fullHeur(leave string) int {
	var cnt [128]int
	for i := 0; i < len(leave); i++ {
		cnt[leave[i]]++
	}
	h := premium(leave)
	if cnt['Q'] > 0 && cnt['U'] == 0 {
		h -= 5 * cnt['Q']
	}
	vow, con := 0, 0
	for c := byte('A'); c <= 'Z'; c++ {
		if cnt[c] == 0 {
			continue
		}
		if c != 'S' && cnt[c] > 1 {
			h -= 3 * (cnt[c] - 1)
		}
		if isVowel(c) {
			vow += cnt[c]
		} else {
			con += cnt[c]
		}
	}
	d := vow - con
	if d < 0 {
		d = -d
	}
	if d > 1 {
		h -= 2 * (d - 1)
	}
	if vow+con >= 3 && (vow == 0 || con == 0) {
		h -= 3
	}
	if cnt['E'] > 0 {
		h += 2
	}
	if cnt['R'] > 0 {
		h += 2
	}
	return h
}

// policyKeys returns the lexicographic objective (larger is better) of a move that
// scores `score` and keeps `leave`, with `bag` tiles in the bag before the move.
func policyKeys(policy string, score int, leave string, bag int) (int, int) {
	switch policy {
	case "A":
		return score, 0
	case "B":
		if bag > 0 {
			return score, fullHeur(leave)
		}
		return score, -2 * faceValue(leave)
	case "C", "D":
		if bag == 0 {
			return 14 * (score - 2*faceValue(leave)), 0
		}
		s := bag
		if s > 14 {
			s = 14
		}
		h := fullHeur(leave)
		if policy == "D" {
			h = premium(leave)
		}
		return 14*score + s*h, 0
	}
	panic("unknown policy " + policy)
}

type cand struct {
	key    string
	m      *move.Move
	k1, k2 int
	leave  string
}

func better(a, b cand) bool { return a.k1 > b.k1 || (a.k1 == b.k1 && a.k2 > b.k2) }

// pick returns a uniform choice among the moves with the best objective. Candidates
// are put in canonical (moveKey) order and the index comes from a hash of the pair
// seed and the policy seat's decision counter (the same hash as floor.go, so policy
// A is floor.go), never touching equity, generator order, or the clock.
func pick(moves map[string]*move.Move, policy string, bag int, alph *tilemapping.TileMapping, seed [32]byte, k int) (cand, int) {
	all := make([]cand, 0, len(moves))
	for key, m := range moves {
		l := m.Leave().UserVisible(alph)
		k1, k2 := policyKeys(policy, m.Score(), l, bag)
		all = append(all, cand{key, m, k1, k2, l})
	}
	best := all[0]
	for _, c := range all[1:] {
		if better(c, best) {
			best = c
		}
	}
	var tied []cand
	for _, c := range all {
		if c.k1 == best.k1 && c.k2 == best.k2 {
			tied = append(tied, c)
		}
	}
	sort.Slice(tied, func(i, j int) bool { return tied[i].key < tied[j].key })
	h := sha256.New()
	h.Write([]byte("floor-score-only-tiebreak"))
	h.Write(seed[:])
	var kb [8]byte
	binary.BigEndian.PutUint64(kb[:], uint64(k))
	h.Write(kb[:])
	u := binary.BigEndian.Uint64(h.Sum(nil)[:8])
	hi, _ := bits.Mul64(u, uint64(len(tied)))
	return tied[hi], len(tied)
}

// checkLeave verifies that rack = tiles used by the move + the move's leave, as multisets.
func checkLeave(rack string, m *move.Move, alph *tilemapping.TileMapping) error {
	var cnt [128]int
	for i := 0; i < len(rack); i++ {
		cnt[rack[i]]++
	}
	for _, t := range m.Tiles() {
		var c byte
		switch {
		case t.IsBlanked():
			c = '?'
		case t == 0 && m.Action() == move.MoveTypeExchange:
			c = '?'
		case t == 0:
			continue
		default:
			c = alph.Letter(t)[0]
		}
		cnt[c]--
	}
	l := m.Leave().UserVisible(alph)
	for i := 0; i < len(l); i++ {
		cnt[l[i]]--
	}
	for c, n := range cnt {
		if n != 0 {
			return fmt.Errorf("rack %q != tiles used + leave %q for %s (letter %c off by %d)", rack, l, m.ShortDescription(), rune(c), n)
		}
	}
	return nil
}

func usesBlankOrS(m *move.Move, alph *tilemapping.TileMapping) (blank, s bool) {
	if m.Action() != move.MoveTypePlay {
		return
	}
	for _, t := range m.Tiles() {
		if t.IsBlanked() {
			blank = true
		} else if t != 0 && alph.Letter(t) == "S" {
			s = true
		}
	}
	return
}

func (e *env) check(m *move.Move) error {
	words, err := e.g.ValidateMove(m)
	if err != nil {
		return fmt.Errorf("illegal move %s: %w", m.ShortDescription(), err)
	}
	if m.Action() == move.MoveTypePlay {
		if err := e.g.ValidateWords(e.g.Lexicon(), words); err != nil {
			return fmt.Errorf("invalid word in %s: %w", m.ShortDescription(), err)
		}
	}
	return nil
}

// feature is the best static equity (score + leave-table value; score only once
// the bag is empty) for a rack on the current board, from the drawing seat's
// side: board after its play, before any reply. It depends on the board, the
// rack and the tile counts only, which are the same for the real draw and every
// alternative draw.
func (e *env) feature(seat int, tiles []tilemapping.MachineLetter) float64 {
	g := e.g
	rack := tilemapping.NewRack(g.Alphabet())
	rack.Set(tiles)
	unseen := int(g.RackFor(1-seat).NumTiles()) + g.Bag().TilesRemaining()
	exch := unseen-game.RackTileLimit >= g.ExchangeLimit()
	e.feat.SetMaxCanExchange(game.MaxCanExchange(unseen-game.RackTileLimit, g.ExchangeLimit()))
	plays := e.feat.GenAll(rack, exch)
	return plays[0].Equity()
}

func counts(t []tilemapping.MachineLetter) map[tilemapping.MachineLetter]int {
	c := map[tilemapping.MachineLetter]int{}
	for _, x := range t {
		c[x]++
	}
	return c
}

func sameTiles(a, b []tilemapping.MachineLetter) bool {
	if len(a) != len(b) {
		return false
	}
	ca, cb := counts(a), counts(b)
	for k, v := range ca {
		if cb[k] != v {
			return false
		}
	}
	return true
}

// auxRNG is the evaluator's own stream: a fixed label, pair, half and turn.
// It never sees the pair seed or the game RNG that shuffled the bag.
func auxRNG(pair, half, turn int) *rand.Rand {
	h := sha256.New()
	fmt.Fprintf(h, "scrabble-lab-luck-aux-v1|%d|%d|%d", pair, half, turn)
	var k [32]byte
	copy(k[:], h.Sum(nil))
	return rand.New(rand.NewChaCha8(k))
}

// sample draws n physical tiles without replacement, each subset equally likely
// (repeated letters weigh by how many copies are in the bag).
func sample(rng *rand.Rand, bag []tilemapping.MachineLetter, n int) []tilemapping.MachineLetter {
	b := append([]tilemapping.MachineLetter(nil), bag...)
	for i := 0; i < n; i++ {
		j := i + rng.IntN(len(b)-i)
		b[i], b[j] = b[j], b[i]
	}
	return b[:n]
}

type luckState struct {
	active bool     // false from the first exchange in the game onward
	wait   *pending // counted draw whose reply has not been played yet
}

func meanSD(v [luckAlts]float64) (float64, float64) {
	sum := 0.0
	for _, a := range v {
		sum += a
	}
	m := sum / luckAlts
	ss := 0.0
	for _, a := range v {
		ss += (a - m) * (a - m)
	}
	return m, math.Sqrt(ss / (luckAlts - 1))
}

// delayed scores a waiting draw on the board after the opponent's reply, with the
// same real rack and the same redraws, and writes the draw's row.
func (e *env) delayed(tl *strings.Builder, st *luckState, replier int, reply string) error {
	w := st.wait
	if w == nil {
		return nil
	}
	st.wait = nil
	if replier == w.seat {
		return fmt.Errorf("reply by the drawing seat")
	}
	if e.g.Bag().TilesRemaining() == 0 {
		return fmt.Errorf("bag empty after the reply")
	}
	nextReal := e.feature(w.seat, w.real)
	var next [luckAlts]float64
	for j := range next {
		next[j] = e.feature(w.seat, w.altRacks[j])
	}
	nowMean, nowSD := meanSD(w.nowAlts)
	nextMean, nextSD := meanSD(next)
	fmt.Fprintf(tl, "%s,%.4f,%.4f,%.4f,%.4f,%.4f,%.4f,%.4f,%.4f,%d,%s\n", w.head,
		w.nowReal, nowMean, nowSD, w.nowReal-nowMean, nextReal, nextMean, nextSD, nextReal-nextMean,
		e.g.Bag().TilesRemaining(), reply)
	return nil
}

// luck logs one draw: real feature minus the mean over luckAlts alternative draws
// of the same count from the bag as it was before the draw.
func (e *env) luck(tl *strings.Builder, st *luckState, pair, half, turn, seat int, who string,
	bagBefore, leave []tilemapping.MachineLetter, wasExch bool) error {
	g := e.g
	alph := g.Alphabet()
	if wasExch {
		st.active = false
		fmt.Fprintf(tl, "%d,%d,%d,%d,%s,exch,%d,,,,,,0,,,,0,,\n", pair, half, turn, seat, who, len(bagBefore))
		return nil
	}
	if g.Playing() != pb.PlayState_PLAYING {
		return nil // the player went out (or the game ended): no draw
	}
	want := game.RackTileLimit - len(leave)
	if want > len(bagBefore) {
		want = len(bagBefore)
	}
	after := g.RackFor(seat).TilesOn()
	if len(after) != len(leave)+want {
		return fmt.Errorf("rack %d tiles, leave %d, expected draw %d", len(after), len(leave), want)
	}
	rest := counts(after)
	for _, t := range leave {
		rest[t]--
	}
	var drawn []tilemapping.MachineLetter
	for _, t := range after {
		if rest[t] > 0 {
			drawn = append(drawn, t)
			rest[t]--
		}
	}
	for _, v := range rest {
		if v != 0 {
			return fmt.Errorf("rack after the draw does not contain the leave")
		}
	}
	// The draw must be this seat's end of the fixed bag order, and the bag must
	// now be the old bag minus the draw.
	var end []tilemapping.MachineLetter
	if seat == 0 { // seat 0 starts every game here and owns the back
		end = bagBefore[len(bagBefore)-want:]
	} else {
		end = bagBefore[:want]
	}
	left := append(append([]tilemapping.MachineLetter(nil), g.Bag().Tiles()...), drawn...)
	if !sameTiles(end, drawn) || !sameTiles(left, bagBefore) {
		return fmt.Errorf("draw is not the seat's end of the bag")
	}
	if want == 0 {
		return nil
	}
	status := "on"
	if !st.active {
		status = "off"
	}
	if st.active && want == len(bagBefore) {
		status = "all" // the whole bag: no chance, luck 0
	} else if st.active && len(bagBefore)-want < minBagAfter {
		status = "late" // fewer than minBagAfter tiles left after the draw: not counted
	}
	if status != "on" {
		fmt.Fprintf(tl, "%d,%d,%d,%d,%s,%s,%d,%d,%s,%s,,,,0,,,,0,,\n", pair, half, turn, seat, who, status, len(bagBefore), want,
			tilemapping.MachineWord(leave).UserVisible(alph), tilemapping.MachineWord(drawn).UserVisible(alph))
		return nil
	}
	w := &pending{seat: seat, real: append(append([]tilemapping.MachineLetter(nil), leave...), drawn...)}
	w.nowReal = e.feature(seat, w.real)
	rng := auxRNG(pair, half, turn) // luck.go's stream and key: the same redraws
	for j := range w.nowAlts {
		alt := sample(rng, bagBefore, want)
		w.altRacks[j] = append(append([]tilemapping.MachineLetter(nil), leave...), alt...)
		w.nowAlts[j] = e.feature(seat, w.altRacks[j])
	}
	w.head = fmt.Sprintf("%d,%d,%d,%d,%s,on,%d,%d,%s,%s", pair, half, turn, seat, who, len(bagBefore), want,
		tilemapping.MachineWord(leave).UserVisible(alph), tilemapping.MachineWord(drawn).UserVisible(alph))
	st.wait = w
	return nil
}

func (e *env) playGame(pair, half int, seed [32]byte, mode, policy string, tl *strings.Builder) (r row, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("pair %d half %d: panic: %v", pair, half, p)
		}
	}()
	g := e.g
	scoreSeat := half // half 0: score-only (A) moves first; half 1: second
	for i := range e.hasty {
		e.hasty[i].SetLastMoves(nil)
		e.hasty[i].MoveGenerator().(*movegen.GordonGenerator).SetGame(g) // forget carried state
	}
	e.scorer.MoveGenerator().(*movegen.GordonGenerator).SetGame(g)
	g.SetPairedBagMode(true)
	g.SeedBag(seed)
	g.StartGame()
	if g.PlayerOnTurn() != 0 {
		return r, fmt.Errorf("seat 0 does not start")
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%v", g.RackLettersFor(0), g.RackLettersFor(1), g.Bag().Tiles())
	r = row{pair: pair, seat: scoreSeat, deal: fmt.Sprintf("%x", h.Sum(nil)[:4])}
	scored := [2]int{}
	st := &luckState{active: true}
	for g.Playing() == pb.PlayState_PLAYING {
		seat := g.PlayerOnTurn()
		rack := g.RackLettersFor(seat)
		var m *move.Move
		var nlegal, nties, maxS, objK1, objK2, bagS int
		var leaveS string
		who := "H"
		if mode == "floor" && seat == scoreSeat {
			who = "S"
			bag := g.Bag().TilesRemaining()
			moves, mx, d := e.enumerate(seat)
			r.dupes += d
			for _, em := range moves {
				if err := checkLeave(rack, em, g.Alphabet()); err != nil {
					return r, err
				}
			}
			c, ties := pick(moves, policy, bag, g.Alphabet(), seed, r.decisions)
			m = c.m
			for _, o := range moves {
				l := o.Leave().UserVisible(g.Alphabet())
				k1, k2 := policyKeys(policy, o.Score(), l, bag)
				if k1 > c.k1 || (k1 == c.k1 && k2 > c.k2) {
					return r, fmt.Errorf("chose objective (%d,%d), but %s has (%d,%d)", c.k1, c.k2, o.ShortDescription(), k1, k2)
				}
			}
			if policy == "A" && m.Score() != mx {
				return r, fmt.Errorf("chose %d, max %d", m.Score(), mx)
			}
			nlegal, nties, maxS = len(moves), ties, mx
			r.decisions++
			if ties > 1 {
				r.tied++
			}
			if mx == 0 {
				r.zeroDecisions++
			}
			if m.Score() < mx {
				r.dev++
				r.devPts += mx - m.Score()
			}
			if b, s := usesBlankOrS(m, g.Alphabet()); b || s {
				if b {
					r.blankUsed++
				}
				if s {
					r.sUsed++
				}
			}
			objK1, objK2, leaveS, bagS = c.k1, c.k2, c.leave, bag
			// HASTY's own pick on this position must be a legal move we enumerated
			// and cannot beat the maximum score.
			hm := aiturnplayer.GenBestStaticTurn(g, e.hasty[seat], seat)
			if em, ok := moves[moveKey(hm)]; !ok || em.Score() != hm.Score() || hm.Score() > mx {
				return r, fmt.Errorf("enumeration disagrees with HASTY on %s", hm.ShortDescription())
			}
		} else {
			m = aiturnplayer.GenBestStaticTurn(g, e.hasty[seat], seat)
			moves, mx, d := e.enumerate(seat)
			r.dupes += d
			if em, ok := moves[moveKey(m)]; !ok || em.Score() != m.Score() || m.Score() > mx {
				return r, fmt.Errorf("enumeration disagrees with HASTY on %s", m.ShortDescription())
			}
			nlegal, maxS = len(moves), mx
		}
		if err := e.check(m); err != nil {
			return r, err
		}
		isA := seat == scoreSeat
		switch m.Action() {
		case move.MoveTypeExchange:
			if isA {
				r.aExch++
			} else {
				r.bExch++
			}
		case move.MoveTypePass:
			if isA {
				r.aPass++
			} else {
				r.bPass++
			}
		}
		_, _, _, _, _, _, _ = leaveS, bagS, nlegal, nties, maxS, objK1, objK2
		_ = rack
		var bagBefore, leave []tilemapping.MachineLetter
		if tl != nil {
			bagBefore = g.Bag().Peek()
			leave = append(leave, m.Leave()...)
		}
		scored[seat] += m.Score()
		if err := g.PlayMove(m, false, 0); err != nil {
			return r, fmt.Errorf("PlayMove %s: %w", m.ShortDescription(), err)
		}
		if tl != nil {
			kind := map[move.MoveType]string{move.MoveTypePlay: "play", move.MoveTypeExchange: "exch", move.MoveTypePass: "pass"}[m.Action()]
			if err := e.delayed(tl, st, seat, kind); err != nil {
				return r, fmt.Errorf("delayed: %w", err)
			}
		}
		if tl != nil && m.Action() != move.MoveTypePass {
			if err := e.luck(tl, st, pair, half, r.turns, seat, who, bagBefore, leave, m.Action() == move.MoveTypeExchange); err != nil {
				return r, fmt.Errorf("luck: %w", err)
			}
		}
		r.turns++
		if r.turns > 400 {
			return r, fmt.Errorf("game does not end")
		}
	}
	_ = scored
	if tl != nil && st.wait != nil {
		return r, fmt.Errorf("a counted draw got no reply")
	}
	if g.Playing() != pb.PlayState_GAME_OVER {
		return r, fmt.Errorf("unexpected end state %v", g.Playing())
	}
	r.a, r.b = g.PointsFor(scoreSeat), g.PointsFor(1-scoreSeat)
	r.spread = r.a - r.b
	r.aBingos = g.BingosForNick(fmt.Sprintf("p%d", scoreSeat+1))
	r.bBingos = g.BingosForNick(fmt.Sprintf("p%d", 2-scoreSeat))
	r.end = "out"
	if g.RackFor(0).NumTiles() > 0 && g.RackFor(1).NumTiles() > 0 {
		r.end = "scoreless"
	}
	return r, nil
}

func main() {
	master := flag.Uint64("master", 20261213, "master seed")
	start := flag.Int("start", 0, "first pair index")
	pairs := flag.Int("pairs", 10, "number of pairs")
	out := flag.String("out", "", "csv output path")
	turnlog := flag.String("turnlog", "", "optional per-turn log path")
	mode := flag.String("mode", "floor", "floor, mirror or selftest")
	policy := flag.String("policy", "A", "A, B, C or D")
	workers := flag.Int("workers", 2, "concurrent games")
	flag.Parse()
	if *mode == "selftest" {
		selftest()
		return
	}
	if *out == "" || (*mode != "floor" && *mode != "mirror") || strings.Index("ABCD", *policy) < 0 || len(*policy) != 1 {
		fmt.Fprintln(os.Stderr, "need -out, mode floor|mirror and policy A|B|C|D")
		os.Exit(2)
	}
	zerolog.SetGlobalLevel(zerolog.Disabled)
	runtime.GOMAXPROCS(*workers)
	cfg := config.DefaultConfig()
	cfg.Set(config.ConfigTtableMemFraction, 0.001)

	type result struct {
		rows [2]row
		log  [2]strings.Builder
		err  error
	}
	results := make([]result, *pairs)
	jobs := make(chan int)
	var wg sync.WaitGroup
	t0 := time.Now()
	var mu sync.Mutex
	done := 0
	for w := 0; w < *workers; w++ {
		e, err := newEnv(cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, "init:", err)
			os.Exit(1)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				pair := *start + i
				seed := automatic.DeriveSeed(*master, pair)
				for half := 0; half < 2; half++ {
					var tl *strings.Builder
					if *turnlog != "" {
						tl = &results[i].log[half]
					}
					r, err := e.playGame(pair, half, seed, *mode, *policy, tl)
					if err != nil && results[i].err == nil {
						results[i].err = err
					}
					results[i].rows[half] = r
				}
				mu.Lock()
				done++
				if done%100 == 0 {
					fmt.Fprintf(os.Stderr, "%d/%d pairs, %.0fs\n", done, *pairs, time.Since(t0).Seconds())
				}
				mu.Unlock()
			}
		}()
	}
	for i := 0; i < *pairs; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	var sb strings.Builder
	sb.WriteString("pair,seat,spread,so_score,hasty_score,turns,so_bingos,hasty_bingos,so_exch,hasty_exch,so_pass,hasty_pass,decisions,tied,zero_decisions,dupes,end,deal,dev,dev_pts,blank_used,s_used\n")
	var tlb strings.Builder
	if *turnlog != "" {
		tlb.WriteString("pair,half,turn,seat,who,status,bag,ndraw,leave,drawn,now_real,now_altmean,now_altsd,now_luck,next_real,next_altmean,next_altsd,next_luck,bag_after_reply,reply\n")
	}
	fail := 0
	var sum, sumsq float64
	var decisions, tied int
	for i := range results {
		res := &results[i]
		if res.err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", res.err)
			fail++
			continue
		}
		if res.rows[0].deal != res.rows[1].deal {
			fmt.Fprintf(os.Stderr, "ERROR: pair %d halves were dealt differently\n", res.rows[0].pair)
			fail++
		}
		ps := 0
		for _, r := range res.rows {
			fmt.Fprintf(&sb, "%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%s,%s,%d,%d,%d,%d\n", r.pair, r.seat, r.spread, r.a, r.b,
				r.turns, r.aBingos, r.bBingos, r.aExch, r.bExch, r.aPass, r.bPass, r.decisions, r.tied, r.zeroDecisions, r.dupes, r.end, r.deal,
				r.dev, r.devPts, r.blankUsed, r.sUsed)
			ps += r.spread
			decisions += r.decisions
			tied += r.tied
		}
		m := float64(ps) / 2
		sum += m
		sumsq += m * m
		tlb.WriteString(res.log[0].String())
		tlb.WriteString(res.log[1].String())
	}
	if fail > 0 {
		fmt.Fprintf(os.Stderr, "%d failures; not writing output\n", fail)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, []byte(sb.String()), 0o644); err != nil {
		panic(err)
	}
	if *turnlog != "" {
		if err := os.WriteFile(*turnlog, []byte(tlb.String()), 0o644); err != nil {
			panic(err)
		}
	}
	n := float64(*pairs)
	mean := sum / n
	sd := math.Sqrt((sumsq - n*mean*mean) / (n - 1))
	fmt.Printf("policy=%s mode=%s master=%d pairs=%d..%d games=%d mean_pair_spread=%.2f se=%.2f decisions=%d tied=%d elapsed=%.0fs\n",
		*policy, *mode, *master, *start, *start+*pairs-1, 2**pairs, mean, sd/math.Sqrt(n), decisions, tied, time.Since(t0).Seconds())
}

// selftest reads "POLICY SCORE BAG LEAVE" lines and prints "k1 k2 face prem full" so
// rules_run.py can compare the Go policy code with its own reference on many leaves.
func selftest() {
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 3 {
			continue
		}
		leave := ""
		if len(f) > 3 {
			leave = f[3]
		}
		score, _ := strconv.Atoi(f[1])
		bag, _ := strconv.Atoi(f[2])
		k1, k2 := policyKeys(f[0], score, leave, bag)
		fmt.Printf("%d %d %d %d %d\n", k1, k2, faceValue(leave), premium(leave), fullHeur(leave))
	}
}
