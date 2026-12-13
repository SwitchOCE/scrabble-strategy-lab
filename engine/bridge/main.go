// Native paired-game bridge: rebuilds one seat of a seeded, paired, native
// Macondo game (CSW24, HASTY_BOT opponent) from its recorded actions and reports
// what the seat may see at its next decision. Built in a temporary directory
// against the pinned Macondo checkout by native_play.py; nothing in the checkout
// is edited and nothing is written to disk.
//
// Protocol (JSON lines on stdin/stdout, one reply per request, exits on EOF):
//
//	{"op":"replay","master":N,"pair":I,"seat":0|1,"actions":[...],
//	 "audit":false,"verify":false,"want_actions":true}
//
// The master seed and pair index give the pair seed DeriveSeed(master, pair),
// exactly as floor.go. seat is the seat the external player occupies (0 moves
// first and draws from the back of the paired bag, 1 from the front); floor.go
// "half" h is seat h. Every other turn is the real GenBestStaticTurn of a real
// HASTY_BOT, one bot per seat, as in floor.go and native autoplay. Exchanges draw
// from the seat's end of the bag and re-insert through the game's seeded RNG in
// game order, so replaying the same recorded actions always reproduces the same
// bag. The whole reply is a pure function of the request: no clock, no global
// RNG, no state kept between requests.
//
// A recorded action is {"k":"pass"}, {"k":"x","t":"AB?"} (tiles exchanged) or
// {"k":"p","new":[[idx,"H"],[idx,"i"]]} (idx = row*15+col of every tile placed,
// lowercase = blank). Each must be in the generated legal set (plus pass, which
// is always legal) and passes Macondo's ValidateMove and a CSW24 word lookup.
// On an empty board both physical orientations of every opening are legal.
//
// The reply for the player's turn carries only public information: the board,
// the player's own rack, the bag count, the unseen pool (opponent rack plus
// bag, never their order), scores, scoreless streak and the move history, in the
// schema of match.py public(); and every legal action. No seed, no equity, no
// opponent rack, no future draw. "audit" adds a private move trace that the
// player layer must never forward.
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/domino14/word-golib/tilemapping"
	"github.com/rs/zerolog"

	"github.com/domino14/macondo/ai/bot"
	aiturnplayer "github.com/domino14/macondo/ai/turnplayer"
	"github.com/domino14/macondo/automatic"
	"github.com/domino14/macondo/board"
	"github.com/domino14/macondo/config"
	"github.com/domino14/macondo/game"
	pb "github.com/domino14/macondo/gen/api/proto/macondo"
	"github.com/domino14/macondo/move"
	"github.com/domino14/macondo/movegen"
)

const lexicon = "CSW24"
const protocol = "native-play/1"

// Standard tile counts and face values (board.py DIST / VALUE); '?' is the blank.
var dist = map[byte]int{'A': 9, 'B': 2, 'C': 2, 'D': 4, 'E': 12, 'F': 2, 'G': 3, 'H': 2, 'I': 9, 'J': 1, 'K': 1, 'L': 4,
	'M': 2, 'N': 6, 'O': 8, 'P': 2, 'Q': 1, 'R': 6, 'S': 4, 'T': 6, 'U': 4, 'V': 2, 'W': 2, 'X': 1, 'Y': 2, 'Z': 1, '?': 2}
var value = map[byte]int{'A': 1, 'B': 3, 'C': 3, 'D': 2, 'E': 1, 'F': 4, 'G': 2, 'H': 4, 'I': 1, 'J': 8, 'K': 5, 'L': 1,
	'M': 3, 'N': 1, 'O': 1, 'P': 3, 'Q': 10, 'R': 1, 'S': 1, 'T': 1, 'U': 1, 'V': 4, 'W': 4, 'X': 8, 'Y': 4, 'Z': 10}

type wireTile [2]any // [idx, "letter"]

type wireAction struct {
	K   string   `json:"k"`
	T   string   `json:"t,omitempty"`
	New [][2]any `json:"new,omitempty"`
}

type request struct {
	Op          string       `json:"op"`
	Master      uint64       `json:"master"`
	Pair        int          `json:"pair"`
	Seat        int          `json:"seat"`
	Actions     []wireAction `json:"actions"`
	Audit       bool         `json:"audit"`
	Verify      bool         `json:"verify"`
	WantActions *bool        `json:"want_actions"`
}

type actionOut struct {
	K     string   `json:"k"`
	T     string   `json:"t,omitempty"`
	Pos   string   `json:"pos,omitempty"`
	Word  string   `json:"word,omitempty"`
	Score int      `json:"score"`
	Leave string   `json:"leave"`
	New   [][2]any `json:"new,omitempty"`
}

type stateOut struct {
	Board     string   `json:"board"`
	Rack      string   `json:"rack"`
	Bag       int      `json:"bag"`
	Unseen    string   `json:"unseen"`
	Scores    [2]int   `json:"scores"`
	Scoreless int      `json:"scoreless"`
	History   [][3]any `json:"history"`
}

type finalOut struct {
	Scores   [2]int   `json:"scores"`   // native Macondo points [player, opponent]
	Standard [2]int   `json:"standard"` // out player +rack, opponent -rack
	Spread   int      `json:"spread"`
	End      string   `json:"end"` // out | scoreless
	Plies    int      `json:"plies"`
	History  [][3]any `json:"history"`
}

type auditRow struct {
	Ply   int    `json:"ply"`
	Seat  int    `json:"seat"`
	Who   string `json:"who"` // P player, H HASTY
	Rack  string `json:"rack"`
	Play  string `json:"play"`
	Score int    `json:"score"`
	Bag   int    `json:"bag"`
	Key   string `json:"key"`
}

type response struct {
	OK      bool        `json:"ok"`
	Error   string      `json:"error,omitempty"`
	Over    bool        `json:"over"`
	Plies   int         `json:"plies"`
	State   *stateOut   `json:"state,omitempty"`
	Actions []actionOut `json:"actions,omitempty"`
	Final   *finalOut   `json:"final,omitempty"`
	Ms      float64     `json:"ms"`
	EnumMs  float64     `json:"enum_ms"`
	HastyMs float64     `json:"hasty_ms"`
	Audit   []auditRow  `json:"audit,omitempty"`
	Deal    string      `json:"deal,omitempty"`
	Secret  *secretOut  `json:"secret,omitempty"` // audit only: what the player must not see
}

type secretOut struct {
	OppRack string `json:"opp_rack"`
	Bag     string `json:"bag"` // tiles still in the bag, sorted (never their order)
}

type env struct {
	g      *game.Game
	hasty  [2]*bot.BotTurnPlayer
	scorer *bot.BotTurnPlayer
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
	e.scorer, err = mk(pb.BotRequest_NO_LEAVE_BOT)
	return e, err
}

// cand is one legal action. key is its identity: "pass", "x"+sorted tiles, or
// "p"+idx+letter;... with tiles sorted by board index (blank = lowercase).
type cand struct {
	key     string
	kind    byte // 'p' play, 'x' exchange, 'z' pass
	m       *move.Move
	new     []wireTile // plays: placed tiles sorted by index
	letters string     // exchanges: sorted tiles
	leave   string
}

func sortedLetters(s string) string {
	b := []byte(s)
	sort.Slice(b, func(i, j int) bool { return b[i] < b[j] })
	return string(b)
}

func playKey(tiles []wireTile) string {
	var sb strings.Builder
	sb.WriteByte('p')
	for _, t := range tiles {
		fmt.Fprintf(&sb, "%d%s;", t[0].(int), t[1].(string))
	}
	return sb.String()
}

func (e *env) letter(t tilemapping.MachineLetter) string {
	return t.UserVisible(e.g.Alphabet(), false)
}

// candFromMove classifies a Macondo move and derives its key.
func (e *env) candFromMove(m *move.Move) *cand {
	c := &cand{m: m, leave: sortedLetters(m.Leave().UserVisible(m.Alphabet()))}
	switch m.Action() {
	case move.MoveTypePass:
		c.kind, c.key = 'z', "pass"
	case move.MoveTypeExchange:
		var sb strings.Builder
		for _, t := range m.Tiles() {
			sb.WriteString(e.letter(t))
		}
		c.kind, c.letters = 'x', sortedLetters(sb.String())
		c.key = "x" + c.letters
	case move.MoveTypePlay:
		r, col, v := m.CoordsAndVertical()
		for i, t := range m.Tiles() {
			if t == 0 {
				continue
			}
			rr, cc := r, col
			if v {
				rr += i
			} else {
				cc += i
			}
			c.new = append(c.new, wireTile{rr*15 + cc, e.letter(t)})
		}
		sort.Slice(c.new, func(i, j int) bool { return c.new[i][0].(int) < c.new[j][0].(int) })
		c.kind, c.key = 'p', playKey(c.new)
	default:
		panic("unexpected move type")
	}
	return c
}

// enumerate returns every distinct legal action for seat in key order: plays,
// exchanges when the bag allows (every multiset of rack tiles) and pass, which is
// always legal. On an empty board both physical orientations of each opening are
// present; Macondo generates only one.
func (e *env) enumerate(seat int) (list []*cand, byKey map[string]*cand) {
	g := e.g
	gen := e.scorer.MoveGenerator().(*movegen.GordonGenerator)
	gen.SetPlayRecorder(movegen.AllPlaysRecorder)
	unseen := int(g.RackFor(1-seat).NumTiles()) + g.Bag().TilesRemaining()
	exchAllowed := unseen-game.RackTileLimit >= g.ExchangeLimit()
	gen.SetMaxCanExchange(game.MaxCanExchange(unseen-game.RackTileLimit, g.ExchangeLimit()))
	gen.GenAll(g.RackFor(seat), exchAllowed)
	empty := g.Board().IsEmpty()
	byKey = map[string]*cand{}
	add := func(c *cand) {
		if old, ok := byKey[c.key]; ok {
			if old.m.Score() != c.m.Score() {
				panic("same action scored twice differently: " + c.key)
			}
			return
		}
		byKey[c.key] = c
		list = append(list, c)
	}
	for _, m := range gen.Plays() {
		c := e.candFromMove(m)
		add(c)
		if empty && c.kind == 'p' {
			tw := make([]wireTile, len(c.new))
			for i, t := range c.new {
				idx := t[0].(int)
				tw[i] = wireTile{(idx%15)*15 + idx/15, t[1]}
			}
			sort.Slice(tw, func(i, j int) bool { return tw[i][0].(int) < tw[j][0].(int) })
			r, col, v := m.CoordsAndVertical()
			tm := &move.Move{}
			tm.Set(append(tilemapping.MachineWord(nil), m.Tiles()...), append(tilemapping.MachineWord(nil), m.Leave()...),
				m.Score(), col, r, m.TilesPlayed(), !v, move.MoveTypePlay, m.Alphabet())
			add(&cand{key: playKey(tw), kind: 'p', m: tm, new: tw, leave: c.leave})
		}
	}
	if _, ok := byKey["pass"]; !ok {
		add(e.candFromMove(move.NewPassMove(g.RackFor(seat).TilesOn(), g.Alphabet())))
	}
	sort.Slice(list, func(i, j int) bool { return list[i].key < list[j].key })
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

// grid is the board as letters ("" empty, lowercase blanks), row-major.
func (e *env) grid() (gr [225]string) {
	b := e.g.Board()
	for r := 0; r < 15; r++ {
		for c := 0; c < 15; c++ {
			if t := b.GetLetter(r, c); t != 0 {
				gr[r*15+c] = e.letter(t)
			}
		}
	}
	return
}

// describe returns the label, main word and history pattern of a play, with the
// conventions of board.analyse and match.advance: main word = the line that uses
// every placed tile, across preferred for one tile; label is 8D (across) / D8.
func describe(gr [225]string, c *cand) (pos, word, pattern string) {
	horiz := true
	first := c.new[0][0].(int)
	if len(c.new) == 1 {
		col := first % 15
		horiz = (col > 0 && gr[first-1] != "") || (col < 14 && gr[first+1] != "")
	} else {
		horiz = first/15 == c.new[1][0].(int)/15
	}
	d := 15
	if horiz {
		d = 1
	}
	placed := map[int]string{}
	for _, t := range c.new {
		placed[t[0].(int)] = t[1].(string)
	}
	at := func(i int) string {
		if l, ok := placed[i]; ok {
			return l
		}
		return gr[i]
	}
	prev := func(i int) int {
		if horiz {
			if i%15 == 0 {
				return -1
			}
			return i - 1
		}
		if i < 15 {
			return -1
		}
		return i - 15
	}
	next := func(i int) int {
		if horiz {
			if i%15 == 14 {
				return -1
			}
			return i + 1
		}
		if i+15 >= 225 {
			return -1
		}
		return i + 15
	}
	s := first
	for p := prev(s); p >= 0 && at(p) != ""; p = prev(s) {
		s = p
	}
	var w, pat strings.Builder
	for i := s; i >= 0 && at(i) != ""; i = next(i) {
		w.WriteString(at(i))
		if _, ok := placed[i]; ok {
			pat.WriteString(at(i))
		} else {
			pat.WriteByte('.')
		}
	}
	_ = d
	r, col := s/15, s%15
	if horiz {
		pos = fmt.Sprintf("%d%c", r+1, 'A'+col)
	} else {
		pos = fmt.Sprintf("%c%d", 'A'+col, r+1)
	}
	return pos, w.String(), pat.String()
}

func (e *env) publicState(seat int, hist [][3]any) *stateOut {
	g := e.g
	gr := e.grid()
	var bd strings.Builder
	pool := map[byte]int{}
	for k, v := range dist {
		pool[k] = v
	}
	for _, l := range gr {
		if l == "" {
			bd.WriteByte('.')
			continue
		}
		bd.WriteString(l)
		ch := l[0]
		if ch >= 'a' && ch <= 'z' {
			ch = '?'
		}
		pool[ch]--
	}
	rack := sortedLetters(g.RackLettersFor(seat))
	for i := 0; i < len(rack); i++ {
		pool[rack[i]]--
	}
	var ub []byte
	for ch := range pool {
		if pool[ch] < 0 {
			panic("tile accounting went negative")
		}
		for i := 0; i < pool[ch]; i++ {
			ub = append(ub, ch)
		}
	}
	return &stateOut{Board: bd.String(), Rack: rack, Bag: g.Bag().TilesRemaining(), Unseen: sortedLetters(string(ub)),
		Scores: [2]int{g.PointsFor(seat), g.PointsFor(1 - seat)}, Scoreless: g.ScorelessTurns(), History: hist}
}

func youOpp(hist []histRow, seat int) [][3]any {
	out := make([][3]any, len(hist))
	for i, h := range hist {
		who := "Opponent"
		if h.seat == seat {
			who = "You"
		}
		out[i] = [3]any{who, h.play, h.score}
	}
	return out
}

type histRow struct {
	seat  int
	play  string
	score int
}

func rackValue(letters string) (v int) {
	for i := 0; i < len(letters); i++ {
		v += value[letters[i]]
	}
	return
}

func wireKey(a wireAction) (string, error) {
	switch a.K {
	case "pass":
		return "pass", nil
	case "x":
		return "x" + sortedLetters(a.T), nil
	case "p":
		tiles := make([]wireTile, len(a.New))
		for i, t := range a.New {
			f, ok := t[0].(float64)
			l, ok2 := t[1].(string)
			if !ok || !ok2 || f != float64(int(f)) || f < 0 || f >= 225 {
				return "", fmt.Errorf("bad play tile %v", t)
			}
			tiles[i] = wireTile{int(f), l}
		}
		sort.Slice(tiles, func(i, j int) bool { return tiles[i][0].(int) < tiles[j][0].(int) })
		return playKey(tiles), nil
	}
	return "", fmt.Errorf("unknown action kind %q", a.K)
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func (e *env) replay(req *request) (resp *response) {
	t0 := time.Now()
	resp = &response{}
	defer func() {
		if p := recover(); p != nil {
			resp = &response{Error: fmt.Sprintf("panic: %v", p)}
		}
		resp.Ms = ms(time.Since(t0))
	}()
	if req.Seat != 0 && req.Seat != 1 {
		return &response{Error: "seat must be 0 or 1"}
	}
	g := e.g
	seed := automatic.DeriveSeed(req.Master, req.Pair)
	for i := range e.hasty {
		e.hasty[i].SetLastMoves(nil)
		e.hasty[i].MoveGenerator().(*movegen.GordonGenerator).SetGame(g) // forget carried state
	}
	e.scorer.MoveGenerator().(*movegen.GordonGenerator).SetGame(g)
	g.SetPairedBagMode(true)
	g.SeedBag(seed)
	g.StartGame()
	if g.PlayerOnTurn() != 0 {
		return &response{Error: "seat 0 does not start"}
	}
	if req.Audit {
		h := sha256.New()
		fmt.Fprintf(h, "%s|%s|%v", g.RackLettersFor(0), g.RackLettersFor(1), g.Bag().Tiles())
		resp.Deal = fmt.Sprintf("%x", h.Sum(nil)[:4])
	}
	want := req.WantActions == nil || *req.WantActions
	var hist []histRow
	next := 0
	var enumD, hastyD time.Duration
	finish := func() {
		resp.Plies = len(hist)
		resp.EnumMs, resp.HastyMs = ms(enumD), ms(hastyD)
	}
	for g.Playing() == pb.PlayState_PLAYING {
		seat := g.PlayerOnTurn()
		gr := e.grid()
		rack := g.RackLettersFor(seat)
		bag := g.Bag().TilesRemaining()
		var c *cand
		who := "H"
		if seat == req.Seat {
			who = "P"
			ts := time.Now()
			list, byKey := e.enumerate(seat)
			enumD += time.Since(ts)
			if next == len(req.Actions) {
				resp.OK = true
				resp.State = e.publicState(seat, youOpp(hist, seat))
				if req.Audit {
					var bt strings.Builder
					for _, t := range g.Bag().Tiles() {
						bt.WriteString(e.letter(t))
					}
					resp.Secret = &secretOut{OppRack: sortedLetters(g.RackLettersFor(1 - seat)), Bag: sortedLetters(bt.String())}
				}
				if want {
					resp.Actions = make([]actionOut, len(list))
					for i, a := range list {
						o := actionOut{K: string(a.kind), Score: a.m.Score(), Leave: a.leave}
						switch a.kind {
						case 'p':
							o.Pos, o.Word, _ = describe(gr, a)
							o.New = make([][2]any, len(a.new))
							for j, t := range a.new {
								o.New[j] = [2]any(t)
							}
						case 'x':
							o.T = a.letters
						case 'z':
							o.K, o.Leave = "pass", sortedLetters(rack)
						}
						resp.Actions[i] = o
					}
				}
				finish()
				return resp
			}
			key, err := wireKey(req.Actions[next])
			if err != nil {
				return &response{Error: fmt.Sprintf("action %d: %v", next, err)}
			}
			var ok bool
			if c, ok = byKey[key]; !ok {
				return &response{Error: fmt.Sprintf("action %d (%s) is not legal on ply %d", next, key, len(hist))}
			}
			next++
		} else {
			ts := time.Now()
			m := aiturnplayer.GenBestStaticTurn(g, e.hasty[seat], seat)
			hastyD += time.Since(ts)
			c = e.candFromMove(m)
			if req.Verify {
				// HASTY's pick must be in the independently enumerated set, same score,
				// and never above the best score available.
				_, byKey := e.enumerate(seat)
				best := -1 << 30
				for _, a := range byKey {
					if a.m.Score() > best {
						best = a.m.Score()
					}
				}
				if a, ok := byKey[c.key]; !ok || a.m.Score() != m.Score() || m.Score() > best {
					return &response{Error: fmt.Sprintf("enumeration disagrees with HASTY on %s", m.ShortDescription())}
				}
			}
		}
		if err := e.check(c.m); err != nil {
			return &response{Error: err.Error()}
		}
		play := "Pass"
		switch c.kind {
		case 'p':
			pos, _, pat := describe(gr, c)
			play = pos + " " + pat
		case 'x':
			play = fmt.Sprintf("Exchange %d", len(c.letters))
		}
		if req.Audit {
			resp.Audit = append(resp.Audit, auditRow{Ply: len(hist), Seat: seat, Who: who, Rack: rack,
				Play: c.m.ShortDescription(), Score: c.m.Score(), Bag: bag, Key: c.key})
		}
		hist = append(hist, histRow{seat, play, c.m.Score()})
		if err := g.PlayMove(c.m, false, 0); err != nil {
			return &response{Error: fmt.Sprintf("PlayMove %s: %v", c.m.ShortDescription(), err)}
		}
		if len(hist) > 400 {
			return &response{Error: "game does not end"}
		}
	}
	if g.Playing() != pb.PlayState_GAME_OVER {
		return &response{Error: fmt.Sprintf("unexpected end state %v", g.Playing())}
	}
	if next < len(req.Actions) {
		return &response{Error: fmt.Sprintf("game over after %d plies; %d recorded actions unused", len(hist), len(req.Actions)-next)}
	}
	me := req.Seat
	f := &finalOut{Scores: [2]int{g.PointsFor(me), g.PointsFor(1 - me)}, End: "scoreless", Plies: len(hist), History: youOpp(hist, me)}
	std := f.Scores
	for s := 0; s < 2; s++ {
		if g.RackFor(s).NumTiles() == 0 {
			f.End = "out"
			r := rackValue(g.RackLettersFor(1 - s))
			std[0] -= r
			std[1] -= r
		}
	}
	f.Standard, f.Spread = std, f.Scores[0]-f.Scores[1]
	resp.OK, resp.Over, resp.Final = true, true, f
	finish()
	return resp
}

func main() {
	zerolog.SetGlobalLevel(zerolog.Disabled)
	runtime.GOMAXPROCS(2)
	debug.SetMemoryLimit(768 << 20)
	cfg := config.DefaultConfig()
	cfg.Set(config.ConfigTtableMemFraction, 0.025)
	e, err := newEnv(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "init:", err)
		os.Exit(1)
	}
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	enc := json.NewEncoder(out)
	enc.Encode(map[string]any{"ready": true, "protocol": protocol, "lexicon": lexicon})
	out.Flush()
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	served := 0
	for {
		line, err := in.ReadBytes('\n')
		if len(strings.TrimSpace(string(line))) > 0 {
			var req request
			var resp *response
			if jerr := json.Unmarshal(line, &req); jerr != nil {
				resp = &response{Error: "bad request: " + jerr.Error()}
			} else if req.Op != "replay" {
				resp = &response{Error: "unknown op " + req.Op}
			} else {
				resp = e.replay(&req)
			}
			enc.Encode(resp)
			out.Flush()
			served++
		}
		if err == io.EOF {
			var ru syscall.Rusage
			syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
			fmt.Fprintf(os.Stderr, "{\"maxrss_kb\":%d,\"requests\":%d}\n", ru.Maxrss, served)
			return
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "read:", err)
			os.Exit(1)
		}
	}
}
