// Package konane is the old Hawaiian jumping game: a full board of dark and light stones in a chequer pattern.
// Dark takes one of its stones off the middle or a corner, light one beside the gap; from then on every move is a
// jump over a stone of the other side to the free point behind it, straight across or down, also several jumps
// in one line. Who cannot move loses. Rules: docs/board-rules.md. The tablet searches with negamax and alpha-beta
// pruning under a fixed count of positions (own code).
package konane

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo"
	"gamespaper/kit/points"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "konane", Title: "Konane", Blurb: "Jump the other stones. Who cannot jump loses.",
		New: newGame, Load: load}, link)
}

const (
	levels   = 4
	maxPlies = 200 // a board of 64 stones ends far sooner: each jump takes a stone
)

var boards = map[int]*points.Board{6: points.Square(6, 6), 8: points.Square(8, 8)}

// pos is a position. Sides are 1 (dark, it starts) and 2 (light).
type pos struct {
	bd    *points.Board
	b     []int8
	turn  int8
	taken int // stones taken off at the start: 0, 1 or 2
}

func newPos(n int) pos {
	bd := boards[n]
	p := pos{bd: bd, b: make([]int8, bd.N()), turn: 1}
	for q := range p.b {
		c, r := bd.At(q)
		p.b[q] = int8(1 + (c+r)%2)
	}
	return p
}

func (p *pos) clone() pos {
	q := *p
	q.b = append([]int8(nil), p.b...)
	return q
}

// mv is one move: a stone taken off at the start (from = -1), or a jump from one point to another.
type mv struct{ f, t int }

var none = mv{-1, -1}

// removals: the stones the side to move may take off at the start.
func (p *pos) removals() []int {
	n := p.bd.W
	var out []int
	if p.taken == 0 {
		for _, cr := range [][2]int{{0, 0}, {n/2 - 1, n/2 - 1}, {n / 2, n / 2}, {n - 1, n - 1}} {
			out = append(out, p.bd.Index(cr[0], cr[1]))
		}
		return out
	}
	gap := -1
	for q, s := range p.b {
		if s == 0 {
			gap = q
		}
	}
	for _, q := range p.bd.Near(gap) {
		if p.b[q] == p.turn {
			out = append(out, q)
		}
	}
	return out
}

// moves lists every legal move of the side to move.
func (p *pos) moves() []mv {
	if p.taken < 2 {
		var out []mv
		for _, q := range p.removals() {
			out = append(out, mv{-1, q})
		}
		return out
	}
	return p.jumps(nil)
}

func (p *pos) jumps(out []mv) []mv {
	s, o := p.turn, 3-p.turn
	for f, x := range p.b {
		if x != s {
			continue
		}
		for d := range p.bd.Dirs {
			at := f
			for {
				over := p.bd.Step(at, d)
				if over < 0 || p.b[over] != o {
					break
				}
				to := p.bd.Step(over, d)
				if to < 0 || p.b[to] != 0 {
					break
				}
				out = append(out, mv{f, to})
				at = to
			}
		}
	}
	return out
}

// count of the jumps of side s (the position's own turn is not changed).
func (p *pos) count(s int8) int {
	t := p.turn
	p.turn = s
	n := len(p.jumps(nil))
	p.turn = t
	return n
}

// over lists the stones a jump from f to t takes.
func (p *pos) over(m mv) []int {
	if m.f < 0 {
		return nil
	}
	d, n := p.bd.DirOf(m.f, m.t)
	if d < 0 {
		return nil
	}
	var out []int
	at := m.f
	for i := 0; i < n; i += 2 {
		at = p.bd.Step(at, d)
		out = append(out, at)
		at = p.bd.Step(at, d)
	}
	return out
}

func (p *pos) do(m mv) {
	if m.f < 0 {
		p.b[m.t] = 0
		p.taken++
	} else {
		for _, q := range p.over(m) {
			p.b[q] = 0
		}
		p.b[m.t] = p.b[m.f]
		p.b[m.f] = 0
	}
	p.turn = 3 - p.turn
}

func (p *pos) legal(m mv) bool {
	for _, x := range p.moves() {
		if x == m {
			return true
		}
	}
	return false
}

// ---- the game ----

type state struct {
	Mode  string        `json:"mode"`  // "tablet" or "two"
	Level int           `json:"level"` // 1..4, only for "tablet"
	Human int           `json:"human"` // 1 or 2: the player's side against the tablet (1 starts)
	Size  int           `json:"size"`  // 6 or 8
	Plies []points.Move `json:"plies"` // [-1, point]: a stone taken off at the start; [from, to]: a jump
	p     pos
	end   bool
	hint  mv
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
		Human int    `json:"human"`
		Size  int    `json:"size"`
	}{Mode: "tablet", Level: 2, Human: 1, Size: 6}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Human: o.Human, Size: o.Size, Plies: []points.Move{}, rnd: rnd}
	if err := g.check(); err != nil {
		return nil, err
	}
	g.reset()
	return g, nil
}

func (g *state) check() error {
	if (g.Mode != "tablet" && g.Mode != "two") || g.Level < 1 || g.Level > levels || (g.Human != 1 && g.Human != 2) ||
		boards[g.Size] == nil {
		return kit.Errorf("bad settings")
	}
	return nil
}

func (g *state) reset() {
	g.p = newPos(g.Size)
	g.end = false
	g.hint = none
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	if g.Plies == nil || len(g.Plies) > maxPlies {
		return nil, kit.Errorf("bad file")
	}
	plies := g.Plies
	g.Plies = []points.Move{}
	g.reset()
	for _, pl := range plies {
		if err := g.play(mv{pl[0], pl[1]}); err != nil {
			return nil, err
		}
	}
	g.rnd = kit.Rand(uint64(len(g.Plies)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) over() bool { return g.end }

// winner: the side that made the last move, once the game is over; 0 while it runs.
func (g *state) winner() int8 {
	if !g.end {
		return 0
	}
	return 3 - g.p.turn
}

func (g *state) play(m mv) error {
	if g.end {
		return kit.Errorf("the game is over")
	}
	if len(g.Plies) >= maxPlies {
		return kit.Errorf("too many moves")
	}
	if !g.p.bd.Valid(m.t) || (m.f != -1 && !g.p.bd.Valid(m.f)) || !g.p.legal(m) {
		if g.p.taken < 2 {
			return kit.Errorf("take off one of the marked stones")
		}
		return kit.Errorf("not a legal jump")
	}
	g.p.do(m)
	g.Plies = append(g.Plies, points.Move{m.f, m.t})
	g.hint = none
	g.end = len(g.p.moves()) == 0
	return nil
}

func (g *state) humanToMove() bool { return g.Mode == "two" || int(g.p.turn) == g.Human }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Remove *int  `json:"remove"`
		Jump   []int `json:"jump"`
		Undo   bool  `json:"undo"`
		Hint   bool  `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	if !a.Undo && !g.over() && !g.humanToMove() {
		return kit.Errorf("wait for the tablet")
	}
	switch {
	case a.Undo:
		return g.undo()
	case a.Hint:
		if g.over() {
			return kit.Errorf("the game is over")
		}
		g.hint = bestMove(context.Background(), g.p, 3, kit.Rand(uint64(len(g.Plies)), 9))
		return nil
	case a.Remove != nil:
		if g.p.taken >= 2 {
			return kit.Errorf("jump now: the start is over")
		}
		return g.play(mv{-1, *a.Remove})
	case len(a.Jump) == 2:
		if g.p.taken < 2 {
			return kit.Errorf("take off a stone first")
		}
		return g.play(mv{a.Jump[0], a.Jump[1]})
	}
	return kit.Errorf("unknown action")
}

// undo takes back the last move; against the tablet, back to the player's own turn.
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
	plies := append([]points.Move{}, g.Plies[:n]...)
	g.Plies = []points.Move{}
	g.reset()
	for _, pl := range plies {
		g.play(mv{pl[0], pl[1]})
	}
}

// Think: the tablet's move.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.humanToMove() {
		return nil
	}
	p, lv, seed, n := g.p.clone(), g.Level, g.rnd.Uint64(), len(g.Plies)
	return func(ctx context.Context) func() {
		start := time.Now()
		m := bestMove(ctx, p, lv, kit.Rand(seed, 1))
		if m.t < 0 || ctx.Err() != nil {
			return nil
		}
		// A short pause, so the player sees the own move before the answer comes.
		if d := pause - time.Since(start); d > 0 {
			select {
			case <-time.After(d):
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if len(g.Plies) != n || g.over() {
				return
			}
			g.play(m)
		}
	}
}

// ---- the tablet's search ----

// Levels: the deepest search (moves), the share of random moves, and the count of positions one search may look
// at. The count, not the clock, ends a search: the same position gives the same work on every tablet.
var (
	depth = [levels + 1]int{3, 1, 2, 4, 8}
	slip  = [levels + 1]int{0, 50, 15, 0, 0}
	Nodes = [levels + 1]int{20_000, 400, 3_000, 20_000, 80_000}
)

const winScore = 10_000

// pause: the shortest time before the tablet answers, so the player sees the own move first.
var pause = 500 * time.Millisecond

// bestMove returns the move at level lv (0 is the hint), or none when there is no move.
func bestMove(ctx context.Context, p pos, lv int, rnd *rand.Rand) mv {
	m, _ := search(ctx, p, lv, rnd)
	return m
}

// search is bestMove that also tells how many positions it looked at.
func search(ctx context.Context, p pos, lv int, rnd *rand.Rand) (mv, int) {
	moves := p.moves()
	if len(moves) == 0 {
		return none, 0
	}
	if rnd.IntN(100) < slip[lv] || len(moves) == 1 {
		return moves[rnd.IntN(len(moves))], 0
	}
	s := &searcher{ctx: ctx, cap: Nodes[lv]}
	scores := make([]int, len(moves))
	best := moves
	for d := 1; d <= depth[lv]; d++ {
		sortBy(moves, scores)
		alpha := -2 * winScore
		var ties []mv
		done := true
		for i, m := range moves {
			q := p.clone()
			q.do(m)
			sc := -s.negamax(&q, d-1, -2*winScore, -alpha+1, 1)
			if s.stop {
				done = false
				break
			}
			scores[i] = sc
			switch {
			case sc > alpha:
				alpha, ties = sc, []mv{m}
			case sc == alpha:
				ties = append(ties, m)
			}
		}
		if !done {
			break
		}
		if alpha <= -winScore+100 && d > 1 {
			break // every move loses against best play: keep the moves that looked best before, the other side may slip
		}
		best = ties
		if alpha >= winScore-100 {
			break
		}
	}
	return best[rnd.IntN(len(best))], s.nodes
}

func sortBy(moves []mv, scores []int) {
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
	cap   int
	stop  bool
}

// negamax scores the position for the side to move. A sooner win scores higher.
func (s *searcher) negamax(p *pos, d, alpha, beta, ply int) int {
	if s.stop || s.nodes >= s.cap || s.nodes&1023 == 1023 && s.ctx.Err() != nil {
		s.stop = true
		return 0
	}
	s.nodes++
	moves := p.moves()
	if len(moves) == 0 {
		return -winScore + ply
	}
	if d <= 0 {
		return evaluate(p, len(moves))
	}
	for _, m := range moves {
		q := p.clone()
		q.do(m)
		sc := -s.negamax(&q, d-1, -beta, -alpha, ply+1)
		if sc > alpha {
			alpha = sc
		}
		if alpha >= beta {
			break
		}
	}
	return alpha
}

// evaluate: room to jump, for the side to move (who has n moves): the side with more jumps left lasts longer.
func evaluate(p *pos, n int) int {
	if p.taken < 2 {
		return 0
	}
	return 10 * (n - p.count(3-p.turn))
}

// ---- the view ----

type view struct {
	Size    int      `json:"size"`
	Cells   []int8   `json:"cells"`
	Turn    int8     `json:"turn"`
	Phase   string   `json:"phase"`   // "remove" or "jump"; "" at the end
	Removes []int    `json:"removes"` // the stones that may come off at the start
	Jumps   [][2]int `json:"jumps"`   // legal [from, to]
	Last    []int    `json:"last"`    // the last move [from, to]; from -1 for a stone taken off; [] at the start
	Taken   []int    `json:"taken"`   // the points of the stones the last jump took
	Hint    []int    `json:"hint"`    // [from, to] or []
	Mode    string   `json:"mode"`
	Level   int      `json:"level"`
	Human   int      `json:"human"`
	Left    [2]int   `json:"left"` // stones on the board, sides 1 and 2
	Over    bool     `json:"over"`
	Winner  int8     `json:"winner"`
	CanUndo bool     `json:"canUndo"`
	Status  string   `json:"status"`
}

func (g *state) View() any {
	p := &g.p
	v := view{Size: g.Size, Cells: append([]int8{}, p.b...), Turn: p.turn, Removes: []int{}, Jumps: [][2]int{},
		Last: []int{}, Taken: []int{}, Hint: []int{}, Mode: g.Mode, Level: g.Level, Human: g.Human, Over: g.end,
		Winner: g.winner(), CanUndo: len(g.Plies) > 0}
	for _, s := range p.b {
		if s > 0 {
			v.Left[s-1]++
		}
	}
	if n := len(g.Plies); n > 0 {
		pl := g.Plies[n-1]
		v.Last = []int{pl[0], pl[1]}
		v.Taken = append(v.Taken, p.over(mv{pl[0], pl[1]})...)
	}
	if g.hint.t >= 0 {
		v.Hint = []int{g.hint.f, g.hint.t}
	}
	if !g.end {
		if p.taken < 2 {
			v.Phase, v.Removes = "remove", p.removals()
		} else {
			v.Phase = "jump"
			for _, m := range p.jumps(nil) {
				v.Jumps = append(v.Jumps, [2]int{m.f, m.t})
			}
		}
	}
	v.Status = g.status()
	return v
}

func (g *state) status() string {
	p := &g.p
	if g.end {
		return g.won() + ": " + g.loser() + " no jump left."
	}
	if g.Mode == "tablet" && !g.humanToMove() {
		return "The tablet thinks."
	}
	who := "Your turn: "
	if g.Mode == "two" {
		who = [3]string{"", "{1}", "{2}"}[p.turn] + " to move: "
	}
	switch {
	case p.taken == 0:
		return who + "take off one marked stone, in the middle or a corner."
	case p.taken == 1:
		return who + "take off one marked stone beside the gap."
	}
	return who + "jump over a stone of the other side."
}

func (g *state) won() string {
	w := g.winner()
	if g.Mode == "tablet" {
		if int(w) == g.Human {
			return "You win"
		}
		return "The tablet wins"
	}
	return [3]string{"", "{1}", "{2}"}[w] + " wins"
}

func (g *state) loser() string {
	l := g.p.turn
	if g.Mode == "tablet" {
		if int(l) == g.Human {
			return "you have"
		}
		return "the tablet has"
	}
	return [3]string{"", "{1}", "{2}"}[l] + " has"
}
