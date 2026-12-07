// Package fiverow is five in a row on a 15 by 15 board, and three in a row on 3 by 3 for children.
// Rules and sources: docs/board-rules.md. The tablet searches with negamax and alpha-beta pruning over the most
// promising squares (own code).
package fiverow

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "fiverow", Title: "Five in a row", Blurb: "Five in a line wins; three in a row for children. Also on two tablets.",
		New: newGame, Load: load}, link)
}

const levels = 4

// ---- the geometry: every line of k squares on an n by n board ----

type geo struct {
	n, k    int
	lines   [][]int16 // each line of k squares
	through [][]int32 // the lines through each square
}

var big, small = makeGeo(15, 5), makeGeo(3, 3)

func geoFor(size int) *geo {
	if size == 3 {
		return small
	}
	return big
}

func makeGeo(n, k int) *geo {
	g := &geo{n: n, k: k, through: make([][]int32, n*n)}
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			for _, d := range [4][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}} {
				er, ec := r+(k-1)*d[0], c+(k-1)*d[1]
				if er >= n || ec < 0 || ec >= n {
					continue
				}
				line := make([]int16, k)
				for i := 0; i < k; i++ {
					line[i] = int16((r+i*d[0])*n + c + i*d[1])
				}
				for _, s := range line {
					g.through[s] = append(g.through[s], int32(len(g.lines)))
				}
				g.lines = append(g.lines, line)
			}
		}
	}
	return g
}

// ---- the board ----

type pos struct {
	g      *geo
	b      [225]int8
	turn   int8 // 1 or 2
	filled int
}

func newPos(g *geo) pos { return pos{g: g, turn: 1} }

func (p *pos) place(s int)  { p.b[s] = p.turn; p.turn = 3 - p.turn; p.filled++ }
func (p *pos) remove(s int) { p.b[s] = 0; p.turn = 3 - p.turn; p.filled-- }
func (p *pos) full() bool   { return p.filled == p.g.n*p.g.n }

// counts tells how many stones of side me and of the other side lie on line l.
func (p *pos) counts(l int32, me int8) (own, opp int) {
	for _, s := range p.g.lines[l] {
		switch p.b[s] {
		case 0:
		case me:
			own++
		default:
			opp++
		}
	}
	return
}

// wins: the stone on s completes a line.
func (p *pos) wins(s int) bool {
	me := p.b[s]
	for _, l := range p.g.through[s] {
		if own, _ := p.counts(l, me); own == p.g.k {
			return true
		}
	}
	return false
}

// winLine: every square of the complete lines through s.
func (p *pos) winLine(s int) []int {
	me, seen, out := p.b[s], map[int16]bool{}, []int{}
	for _, l := range p.g.through[s] {
		if own, _ := p.counts(l, me); own == p.g.k {
			for _, q := range p.g.lines[l] {
				if !seen[q] {
					seen[q] = true
					out = append(out, int(q))
				}
			}
		}
	}
	return out
}

// ---- the game ----

type state struct {
	Mode  string `json:"mode"`  // "tablet" or "two"
	Level int    `json:"level"` // 1..4, only for "tablet"
	Human int    `json:"human"` // 1 or 2: the player's side against the tablet (1 moves first)
	Size  int    `json:"size"`  // 15 (five in a row) or 3 (three in a row)
	Plies []int  `json:"plies"` // the squares played, in turn
	p     pos
	last  int
	line  []int
	end   bool
	win   int8
	hint  int
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
		Human int    `json:"human"`
		Size  int    `json:"size"`
	}{Mode: "tablet", Level: 2, Human: 1, Size: 15}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Human: o.Human, Size: o.Size, Plies: []int{}, rnd: rnd}
	if err := g.check(); err != nil {
		return nil, err
	}
	g.reset()
	return g, nil
}

func (g *state) check() error {
	if (g.Mode != "tablet" && g.Mode != "two") || g.Level < 1 || g.Level > levels || (g.Human != 1 && g.Human != 2) ||
		(g.Size != 15 && g.Size != 3) {
		return kit.Errorf("bad settings")
	}
	return nil
}

func (g *state) reset() {
	g.p = newPos(geoFor(g.Size))
	g.last, g.line, g.end, g.win, g.hint = -1, []int{}, false, 0, -1
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	if len(g.Plies) > g.Size*g.Size {
		return nil, kit.Errorf("too many moves")
	}
	plies := g.Plies
	g.Plies = []int{}
	g.reset()
	for _, s := range plies {
		if err := g.play(s); err != nil {
			return nil, err
		}
	}
	g.rnd = kit.Rand(uint64(len(g.Plies)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) play(s int) error {
	if g.end {
		return kit.Errorf("the game is over")
	}
	if s < 0 || s >= g.Size*g.Size {
		return kit.Errorf("not a square")
	}
	if g.p.b[s] != 0 {
		return kit.Errorf("this square is taken")
	}
	me := g.p.turn
	g.p.place(s)
	g.Plies = append(g.Plies, s)
	g.last, g.hint = s, -1
	switch {
	case g.p.wins(s):
		g.end, g.win, g.line = true, me, g.p.winLine(s)
	case g.p.full():
		g.end = true
	}
	return nil
}

func (g *state) humanToMove() bool { return g.Mode == "two" || int(g.p.turn) == g.Human }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Play *int `json:"play"`
		Undo bool `json:"undo"`
		Hint bool `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	if !a.Undo && !g.end && !g.humanToMove() {
		return kit.Errorf("wait for the tablet")
	}
	switch {
	case a.Undo:
		return g.undo()
	case a.Hint:
		if g.end {
			return kit.Errorf("the game is over")
		}
		g.hint = bestMove(context.Background(), g.p, 0, 0, g.rnd)
		return nil
	case a.Play != nil:
		return g.play(*a.Play)
	}
	return kit.Errorf("unknown action")
}

// undo takes back the last stone; against the tablet, back to the player's own turn.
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
	for _, s := range plies {
		g.play(s)
	}
}

// Think: the tablet's turn, with a short time limit; the search stops when the player leaves.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.end || g.humanToMove() {
		return nil
	}
	p, lv, seed, n := g.p, g.Level, g.rnd.Uint64(), len(g.Plies)
	return func(ctx context.Context) func() {
		start := time.Now()
		s := bestMove(ctx, p, lv, budget[lv], kit.Rand(seed, 1))
		if s < 0 || ctx.Err() != nil {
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
			if len(g.Plies) != n || g.end {
				return
			}
			g.play(s)
		}
	}
}

// ---- the tablet's search ----

// Levels: the deepest search (stones), the share of loose moves among the few best-looking squares, and the time
// limit of one search. The limits are short on purpose: the processor's work is the battery's cost.
var (
	depth   = [levels + 1]int{2, 1, 2, 4, 10} // [0]: the hint, on the big board
	slip    = [levels + 1]int{0, 60, 15, 0, 0}
	budget  = [levels + 1]time.Duration{0, time.Second / 2, time.Second / 2, time.Second, 2 * time.Second}
	small3  = [levels + 1]int{9, 1, 2, 9, 9} // the depths on 3 by 3; 9 sees the whole game
	slip3   = [levels + 1]int{0, 50, 25, 0, 0}
	rootK   = 14 // squares tried at the root
	innerK  = 8  // squares tried deeper down
	winMark = 100_000
)

// value of a line by its stones, shifted so that index 4 means "one short of k" on both boards.
var (
	lineW   = [6]int{0, 1, 8, 60, 500, 0}
	attackW = [5]int{1, 12, 120, 1_200, 200_000}
	defendW = [5]int{1, 10, 90, 1_000, 60_000}
)

type cand struct {
	s  int16
	sc int32
}

// candidates fills buf with the k most promising empty squares for the side to move, best first.
func (p *pos) candidates(buf []cand, k int) []cand {
	n := p.g.n
	if p.filled == 0 {
		return append(buf, cand{s: int16(n * n / 2)})
	}
	var near [225]bool
	if n <= 3 {
		for s := 0; s < n*n; s++ {
			near[s] = true
		}
	} else {
		for s := 0; s < n*n; s++ {
			if p.b[s] == 0 {
				continue
			}
			r, c := s/n, s%n
			for dr := -2; dr <= 2; dr++ {
				for dc := -2; dc <= 2; dc++ {
					if rr, cc := r+dr, c+dc; rr >= 0 && rr < n && cc >= 0 && cc < n {
						near[rr*n+cc] = true
					}
				}
			}
		}
	}
	shift := 5 - p.g.k
	buf = buf[:0]
	for s := 0; s < n*n; s++ {
		if !near[s] || p.b[s] != 0 {
			continue
		}
		sc := 0
		for _, l := range p.g.through[s] {
			own, opp := p.counts(l, p.turn)
			switch {
			case opp == 0:
				sc += attackW[own+shift]
			case own == 0:
				sc += defendW[opp+shift]
			}
		}
		c := cand{s: int16(s), sc: int32(sc)}
		// keep the best k, sorted: insertion from the end
		if len(buf) < k {
			buf = append(buf, c)
		} else if c.sc > buf[k-1].sc {
			buf[k-1] = c
		} else {
			continue
		}
		for i := len(buf) - 1; i > 0 && buf[i].sc > buf[i-1].sc; i-- {
			buf[i], buf[i-1] = buf[i-1], buf[i]
		}
	}
	return buf
}

// bestMove returns the tablet's square at level lv (0: the hint), or -1 when the board is full.
func bestMove(ctx context.Context, p pos, lv int, limit time.Duration, rnd *rand.Rand) int {
	var buf [225]cand
	cands := p.candidates(buf[:0], rootK)
	if len(cands) == 0 {
		return -1
	}
	// a winning square is always taken
	for _, c := range cands {
		p.place(int(c.s))
		w := p.wins(int(c.s))
		p.remove(int(c.s))
		if w {
			return int(c.s)
		}
	}
	maxD, sl := depth[lv], slip[lv]
	if p.g.n == 3 {
		maxD, sl = small3[lv], slip3[lv]
	}
	if rnd.IntN(100) < sl {
		k := min(len(cands), 6)
		if p.g.n == 3 {
			k = len(cands)
		}
		return int(cands[rnd.IntN(k)].s)
	}
	s := &searcher{ctx: ctx}
	if limit > 0 {
		var cancel context.CancelFunc
		s.ctx, cancel = context.WithTimeout(ctx, limit)
		defer cancel()
	}
	moves := make([]int16, len(cands))
	scores := make([]int, len(cands))
	for i, c := range cands {
		moves[i] = c.s
	}
	best := []int16{moves[0]}
	for d := 1; d <= maxD; d++ {
		sortBy(moves, scores)
		alpha := -2 * winMark
		var ties []int16
		done := true
		s.armed = d > 1 // the first depth always ends: it gives a move
		for k, m := range moves {
			p.place(int(m))
			var sc int
			if p.full() {
				sc = 0
			} else {
				sc = -s.negamax(&p, d-1, 1, -2*winMark, -alpha+1)
			}
			p.remove(int(m))
			if d > 1 && s.stopped() {
				done = false
				break
			}
			scores[k] = sc
			switch {
			case sc > alpha:
				alpha, ties = sc, []int16{m}
			case sc == alpha:
				ties = append(ties, m)
			}
		}
		if !done {
			break
		}
		best = ties
		if alpha >= winMark-50 || alpha <= -winMark+50 {
			break // a forced end is found
		}
	}
	return int(best[rnd.IntN(len(best))])
}

func sortBy(moves []int16, scores []int) {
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

// negamax scores the position for the side to move; the last stone did not win.
func (s *searcher) negamax(p *pos, d, ply, alpha, beta int) int {
	s.nodes++
	if s.nodes&255 == 0 && s.stopped() || s.stop {
		return 0
	}
	if d <= 0 {
		return evaluate(p, ply)
	}
	var buf [225]cand
	k := innerK
	if p.g.n == 3 {
		k = 9
	}
	for _, c := range p.candidates(buf[:0], k) {
		m := int(c.s)
		p.place(m)
		var sc int
		switch {
		case p.wins(m):
			sc = winMark - ply
		case p.full():
			sc = 0
		default:
			sc = -s.negamax(p, d-1, ply+1, -beta, -alpha)
		}
		p.remove(m)
		if sc > alpha {
			alpha = sc
		}
		if alpha >= beta {
			break
		}
	}
	return alpha
}

// evaluate: the open lines of each side, for the side to move. A line one short of k for the side to move is a
// win next stone; two such lines of the other side with different gaps cannot both be blocked.
func evaluate(p *pos, ply int) int {
	me := p.turn
	shift := 5 - p.g.k
	sc, gap, double := 0, -1, false
	for l, line := range p.g.lines {
		own, opp := p.counts(int32(l), me)
		switch {
		case opp == 0 && own > 0:
			if own == p.g.k-1 {
				return winMark - ply - 1
			}
			sc += lineW[own+shift]
		case own == 0 && opp > 0:
			if opp == p.g.k-1 && !double {
				for _, q := range line {
					if p.b[q] == 0 {
						double = gap >= 0 && gap != int(q)
						gap = int(q)
					}
				}
			}
			sc -= lineW[opp+shift]
		}
	}
	if double {
		return -winMark + ply + 2
	}
	return sc
}

// ---- the view ----

type view struct {
	Cells   []int8 `json:"cells"`
	Size    int    `json:"size"`
	Need    int    `json:"need"` // stones in a row to win
	Turn    int8   `json:"turn"`
	Last    int    `json:"last"`
	Line    []int  `json:"line"` // the winning stones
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
	n := g.Size
	return view{Cells: g.p.b[:n*n], Size: n, Need: g.p.g.k, Turn: g.p.turn, Last: g.last, Line: g.line, Hint: g.hint,
		Mode: g.Mode, Level: g.Level, Human: g.Human, Over: g.end, Winner: g.win, CanUndo: len(g.Plies) > 0,
		Status: g.status()}
}

func (g *state) status() string {
	row := [6]string{"", "", "", "three in a row", "", "five in a row"}[g.p.g.k]
	switch {
	case g.end && g.win == 0:
		return "Draw: the board is full."
	case g.end && g.Mode == "tablet" && int(g.win) == g.Human:
		return "You win: " + row + "."
	case g.end && g.Mode == "tablet":
		return "The tablet wins: " + row + "."
	case g.end:
		return [3]string{"", "{1}", "{2}"}[g.win] + " wins: " + row + "."
	case g.Mode == "tablet" && !g.humanToMove():
		return "The tablet thinks."
	case g.Mode == "tablet":
		return "Your turn."
	}
	return [3]string{"", "{1}", "{2}"}[g.p.turn] + " to move."
}
