// Package mancala is the sowing game with two rows of six pits, four seeds in each, and a store at each end.
// Rules and sources: docs/board-rules.md. The tablet searches with negamax and alpha-beta pruning (own code).
package mancala

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "mancala", Title: "Mancala", Blurb: "Sow seeds, fill your store. Against the tablet, a friend or two tablets.",
		New: newGame, Load: load}, link)
}

const (
	levels   = 4
	seeds    = 4    // per pit at the start
	maxPlies = 1000 // a longer game is a draw; real games take some 30 to 60 turns
)

// ---- the board ----

// The places run counter-clockwise: 0..5 the first player's pits from their left, 6 their store, 7..12 the second
// player's pits from their left, 13 their store. The pit opposite pit i is 12-i.
type pos struct {
	b    [14]int8
	turn int8 // 1 or 2
}

func store(s int8) int { return 6 + 7*int(s-1) }
func first(s int8) int { return 7 * int(s-1) }
func owner(i int) int8 {
	if i <= 6 {
		return 1
	}
	return 2
}

func newPos() pos {
	p := pos{turn: 1}
	for i := 0; i < 6; i++ {
		p.b[i], p.b[7+i] = seeds, seeds
	}
	return p
}

// sown tells what one sowing did.
type sown struct {
	from, to int  // the pit sown and the place of the last seed
	caught   int  // the pit emptied by a capture, or -1
	again    bool // the last seed fell in the own store: the same side moves again
	swept    bool // the game ended and the seeds left went to their side's store
}

func (p *pos) legal(i int) bool {
	return i >= first(p.turn) && i < first(p.turn)+6 && p.b[i] > 0
}

func (p *pos) moves(out []int8) []int8 {
	for i := first(p.turn); i < first(p.turn)+6; i++ {
		if p.b[i] > 0 {
			out = append(out, int8(i))
		}
	}
	return out
}

func (p *pos) sideEmpty(s int8) bool {
	for i := first(s); i < first(s)+6; i++ {
		if p.b[i] > 0 {
			return false
		}
	}
	return true
}

func (p *pos) over() bool { return p.sideEmpty(1) || p.sideEmpty(2) }

// sow plays pit i for the side to move, which must be legal.
func (p *pos) sow(i int) sown {
	me := p.turn
	skip := store(3 - me)
	n, j := p.b[i], i
	p.b[i] = 0
	for n > 0 {
		j = (j + 1) % 14
		if j == skip {
			continue
		}
		p.b[j]++
		n--
	}
	r := sown{from: i, to: j, caught: -1}
	if j != store(me) && owner(j) == me && p.b[j] == 1 && p.b[12-j] > 0 {
		p.b[store(me)] += p.b[12-j] + 1
		p.b[j], p.b[12-j] = 0, 0
		r.caught = 12 - j
	}
	r.again = j == store(me)
	if p.over() {
		for s := int8(1); s <= 2; s++ {
			for k := first(s); k < first(s)+6; k++ {
				p.b[store(s)] += p.b[k]
				p.b[k] = 0
			}
		}
		r.swept, r.again = true, false
	}
	if !r.again {
		p.turn = 3 - me
	}
	return r
}

// ---- the game ----

type state struct {
	Mode  string `json:"mode"`  // "tablet" or "two"
	Level int    `json:"level"` // 1..4, only for "tablet"
	Human int    `json:"human"` // 1 or 2: the player's side against the tablet (1 moves first)
	Plies []int  `json:"plies"` // the pits sown, in turn
	p     pos
	last  sown
	end   string // "", "empty" (a side ran out of seeds), "long"
	win   int8
	hint  int
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
		Human int    `json:"human"`
	}{Mode: "tablet", Level: 2, Human: 1}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Human: o.Human, Plies: []int{}, rnd: rnd}
	if err := g.check(); err != nil {
		return nil, err
	}
	g.reset()
	return g, nil
}

func (g *state) check() error {
	if (g.Mode != "tablet" && g.Mode != "two") || g.Level < 1 || g.Level > levels || (g.Human != 1 && g.Human != 2) {
		return kit.Errorf("bad settings")
	}
	return nil
}

func (g *state) reset() {
	g.p = newPos()
	g.last = sown{from: -1, to: -1, caught: -1}
	g.end, g.win, g.hint = "", 0, -1
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	if len(g.Plies) > maxPlies {
		return nil, kit.Errorf("too many moves")
	}
	plies := g.Plies
	g.Plies = []int{}
	g.reset()
	for _, i := range plies {
		if err := g.play(i); err != nil {
			return nil, err
		}
	}
	g.rnd = kit.Rand(uint64(len(g.Plies)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) play(i int) error {
	if g.end != "" {
		return kit.Errorf("the game is over")
	}
	if i < 0 || i > 13 || owner(i) != g.p.turn || i == store(g.p.turn) {
		return kit.Errorf("sow from one of your own pits")
	}
	if g.p.b[i] == 0 {
		return kit.Errorf("this pit is empty")
	}
	g.last = g.p.sow(i)
	g.Plies = append(g.Plies, i)
	g.hint = -1
	switch {
	case g.last.swept:
		g.end = "empty"
		a, b := g.p.b[store(1)], g.p.b[store(2)]
		switch {
		case a > b:
			g.win = 1
		case b > a:
			g.win = 2
		}
	case len(g.Plies) >= maxPlies:
		g.end = "long"
	}
	return nil
}

func (g *state) humanToMove() bool { return g.Mode == "two" || int(g.p.turn) == g.Human }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Sow  *int `json:"sow"`
		Undo bool `json:"undo"`
		Hint bool `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	if !a.Undo && g.end == "" && !g.humanToMove() {
		return kit.Errorf("wait for the tablet")
	}
	switch {
	case a.Undo:
		return g.undo()
	case a.Hint:
		if g.end != "" {
			return kit.Errorf("the game is over")
		}
		g.hint = int(bestMove(context.Background(), g.p, 0, 0, g.rnd))
		return nil
	case a.Sow != nil:
		return g.play(*a.Sow)
	}
	return kit.Errorf("unknown action")
}

// undo takes back the last sowing; against the tablet, back to the player's own turn.
func (g *state) undo() error {
	if len(g.Plies) == 0 {
		return kit.Errorf("nothing to undo")
	}
	g.rebuild(len(g.Plies) - 1)
	for g.Mode == "tablet" && len(g.Plies) > 0 && !g.humanToMove() {
		g.rebuild(len(g.Plies) - 1)
	}
	return nil
}

func (g *state) rebuild(n int) {
	plies := g.Plies[:n]
	g.Plies = []int{}
	g.reset()
	for _, i := range plies {
		g.play(i)
	}
}

// Think: the tablet's turn. After a sowing into its store the helper asks again, and the tablet sows once more.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.end != "" || g.humanToMove() {
		return nil
	}
	p, lv, seed, n := g.p, g.Level, g.rnd.Uint64(), len(g.Plies)
	return func(ctx context.Context) func() {
		start := time.Now()
		i := bestMove(ctx, p, lv, budget[lv], kit.Rand(seed, 1))
		if i < 0 || ctx.Err() != nil {
			return nil
		}
		if d := 600*time.Millisecond - time.Since(start); d > 0 {
			select {
			case <-time.After(d):
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if len(g.Plies) != n || g.end != "" {
				return
			}
			g.play(int(i))
		}
	}
}

// ---- the tablet's search ----

// Levels: the deepest search (sowings), the share of random moves, and the time limit of one search. The limits
// are short on purpose: the processor's work is the battery's cost. The search stops at once when the player leaves.
var (
	depth  = [levels + 1]int{8, 1, 3, 7, 20} // [0]: the hint
	slip   = [levels + 1]int{0, 55, 15, 0, 0}
	budget = [levels + 1]time.Duration{0, time.Second / 2, time.Second / 2, time.Second, 2 * time.Second}
)

const winScore = 100_000

// bestMove returns the tablet's pit at level lv (0: the hint), or -1 when there is none.
func bestMove(ctx context.Context, p pos, lv int, limit time.Duration, rnd *rand.Rand) int8 {
	moves := p.moves(nil)
	if len(moves) == 0 {
		return -1
	}
	if len(moves) == 1 {
		return moves[0]
	}
	if rnd.IntN(100) < slip[lv] {
		return moves[rnd.IntN(len(moves))]
	}
	s := &searcher{ctx: ctx}
	if limit > 0 {
		var cancel context.CancelFunc
		s.ctx, cancel = context.WithTimeout(ctx, limit)
		defer cancel()
	}
	scores := make([]int, len(moves))
	best := []int8{moves[0]}
	for d := 1; d <= depth[lv]; d++ {
		sortBy(moves, scores)
		alpha := -2 * winScore
		var ties []int8
		done := true
		s.armed = d > 1 // the first depth always ends: it gives a move
		for k, m := range moves {
			q := p
			q.sow(int(m))
			var sc int
			if q.turn == p.turn && !q.over() {
				sc = s.negamax(&q, d-1, alpha-1, 2*winScore)
			} else {
				sc = -s.negamax(&q, d-1, -2*winScore, -alpha+1)
			}
			if d > 1 && s.stopped() {
				done = false
				break
			}
			scores[k] = sc
			switch {
			case sc > alpha:
				alpha, ties = sc, []int8{m}
			case sc == alpha:
				ties = append(ties, m)
			}
		}
		if !done {
			break
		}
		best = ties
		if alpha >= winScore-50 || alpha <= -winScore+50 {
			break // a forced end is found
		}
	}
	return best[rnd.IntN(len(best))]
}

func sortBy(moves []int8, scores []int) {
	for i := 1; i < len(moves); i++ {
		for j := i; j > 0 && scores[j] > scores[j-1]; j-- {
			moves[j], moves[j-1] = moves[j-1], moves[j]
			scores[j], scores[j-1] = scores[j-1], scores[j]
		}
	}
}

type searcher struct {
	ctx   context.Context
	nodes int
	stop  bool
	armed bool
}

func (s *searcher) stopped() bool {
	if s.armed && !s.stop && s.ctx.Err() != nil {
		s.stop = true
	}
	return s.stop
}

// negamax scores the position for the side to move. A sowing into the own store keeps the turn, so that child
// is scored for the same side, without the change of sign.
func (s *searcher) negamax(p *pos, d, alpha, beta int) int {
	s.nodes++
	if s.nodes&1023 == 0 && s.stopped() || s.stop {
		return 0
	}
	if p.over() {
		diff := int(p.b[store(p.turn)]) - int(p.b[store(3-p.turn)])
		switch {
		case diff > 0:
			return winScore + diff
		case diff < 0:
			return -winScore + diff
		}
		return 0
	}
	if d <= 0 {
		return evaluate(p)
	}
	var buf [6]int8
	for _, m := range p.moves(buf[:0]) {
		q := *p
		q.sow(int(m))
		var sc int
		if q.turn == p.turn && !q.over() {
			sc = s.negamax(&q, d-1, alpha, beta)
		} else {
			sc = -s.negamax(&q, d-1, -beta, -alpha)
		}
		if sc > alpha {
			alpha = sc
		}
		if alpha >= beta {
			break
		}
	}
	return alpha
}

// evaluate: the stores, and a little for the seeds still on the own side, for the side to move.
func evaluate(p *pos) int {
	me, them := p.turn, 3-p.turn
	sc := 4 * (int(p.b[store(me)]) - int(p.b[store(them)]))
	for k := 0; k < 6; k++ {
		sc += int(p.b[first(me)+k]) - int(p.b[first(them)+k])
	}
	return sc
}

// ---- the view ----

type view struct {
	Pits    []int8 `json:"pits"` // 14 places, see pos
	Turn    int8   `json:"turn"`
	Legal   []int  `json:"legal"`
	From    int    `json:"from"`   // the last pit sown, -1 at the start
	To      int    `json:"to"`     // where its last seed fell
	Caught  int    `json:"caught"` // the pit a capture emptied, or -1
	Again   bool   `json:"again"`  // the last sowing ended in the store: the same side again
	Hint    int    `json:"hint"`
	Mode    string `json:"mode"`
	Level   int    `json:"level"`
	Human   int    `json:"human"`
	Over    bool   `json:"over"`
	Winner  int8   `json:"winner"`
	CanUndo bool   `json:"canUndo"`
	Status  string `json:"status"`
}

func (g *state) View() any {
	v := view{Pits: g.p.b[:], Turn: g.p.turn, Legal: []int{}, From: g.last.from, To: g.last.to, Caught: g.last.caught,
		Again: g.last.again, Hint: g.hint, Mode: g.Mode, Level: g.Level, Human: g.Human, Over: g.end != "",
		Winner: g.win, CanUndo: len(g.Plies) > 0}
	if !v.Over {
		for _, m := range g.p.moves(nil) {
			v.Legal = append(v.Legal, int(m))
		}
	}
	v.Status = g.status()
	return v
}

// name: in two-player games "{1}" or "{2}"; the page puts in the side's name.
func (g *state) name(s int8) string {
	if g.Mode == "tablet" {
		if int(s) == g.Human {
			return "You"
		}
		return "The tablet"
	}
	return [3]string{"", "{1}", "{2}"}[s]
}

func (g *state) status() string {
	a, b := int(g.p.b[store(1)]), int(g.p.b[store(2)])
	switch g.end {
	case "empty":
		if g.win == 0 {
			return "Draw: " + strconv.Itoa(a) + " to " + strconv.Itoa(b) + "."
		}
		w, l := a, b
		if g.win == 2 {
			w, l = b, a
		}
		score := strconv.Itoa(w) + " to " + strconv.Itoa(l) + "."
		switch {
		case g.Mode == "tablet" && int(g.win) == g.Human:
			return "You win, " + score
		case g.Mode == "tablet":
			return "The tablet wins, " + score
		}
		return g.name(g.win) + " wins, " + score
	case "long":
		return "Draw: the game is too long."
	}
	pre := ""
	if g.last.caught >= 0 {
		pre = g.name(owner(g.last.from)) + " captured. "
		if g.Mode == "tablet" && int(owner(g.last.from)) == g.Human {
			pre = "You captured. "
		}
	}
	if g.last.again {
		if g.Mode == "tablet" && int(g.p.turn) == g.Human {
			return "The last seed fell in your store: play again."
		}
		if g.Mode == "tablet" {
			return "The tablet's last seed fell in its store: it plays again."
		}
		return "The last seed fell in the store: " + g.name(g.p.turn) + " plays again."
	}
	if g.Mode == "tablet" {
		if !g.humanToMove() {
			return pre + "The tablet thinks."
		}
		return pre + "Your turn."
	}
	return pre + g.name(g.p.turn) + " to move."
}
