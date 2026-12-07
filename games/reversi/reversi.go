// Package reversi is the old disc-turning game on an 8 by 8 board. Rules and sources: docs/board-rules.md.
// The tablet searches with negamax and alpha-beta pruning (own code).
package reversi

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
	return duo.Def(kit.Def{ID: "reversi", Title: "Reversi", Blurb: "Enclose discs to turn them. Against the tablet, a friend or two tablets.",
		New: newGame, Load: load}, link)
}

const levels = 4

// ---- the board ----

// Squares are r*8+c, row 0 at the top. 0 is empty, 1 the first player (black), 2 the second (white).
type pos struct {
	b    [64]int8
	turn int8
}

var dirs = [8][2]int{{-1, -1}, {-1, 0}, {-1, 1}, {0, -1}, {0, 1}, {1, -1}, {1, 0}, {1, 1}}

func newPos() pos {
	p := pos{turn: 1}
	p.b[3*8+3], p.b[4*8+4] = 2, 2
	p.b[3*8+4], p.b[4*8+3] = 1, 1
	return p
}

// flips appends the discs a disc of the side to move on sq would turn.
func (p *pos) flips(sq int, out []int8) []int8 {
	if p.b[sq] != 0 {
		return out
	}
	me, r0, c0 := p.turn, sq/8, sq%8
	for _, d := range dirs {
		r, c, n := r0+d[0], c0+d[1], 0
		for r >= 0 && r < 8 && c >= 0 && c < 8 && p.b[r*8+c] == 3-me {
			r, c, n = r+d[0], c+d[1], n+1
		}
		if n == 0 || r < 0 || r > 7 || c < 0 || c > 7 || p.b[r*8+c] != me {
			continue
		}
		for k := 1; k <= n; k++ {
			out = append(out, int8((r0+k*d[0])*8+c0+k*d[1]))
		}
	}
	return out
}

// legal reports whether the side to move may play on sq.
func (p *pos) legal(sq int) bool {
	if p.b[sq] != 0 {
		return false
	}
	me, r0, c0 := p.turn, sq/8, sq%8
	for _, d := range dirs {
		r, c, n := r0+d[0], c0+d[1], 0
		for r >= 0 && r < 8 && c >= 0 && c < 8 && p.b[r*8+c] == 3-me {
			r, c, n = r+d[0], c+d[1], n+1
		}
		if n > 0 && r >= 0 && r < 8 && c >= 0 && c < 8 && p.b[r*8+c] == me {
			return true
		}
	}
	return false
}

// moves appends the squares the side to move may play.
func (p *pos) moves(out []int8) []int8 {
	for sq := 0; sq < 64; sq++ {
		if p.legal(sq) {
			out = append(out, int8(sq))
		}
	}
	return out
}

// do plays sq for the side to move, which must be legal, and hands the turn over.
func (p *pos) do(sq int) {
	var buf [24]int8
	for _, f := range p.flips(sq, buf[:0]) {
		p.b[f] = p.turn
	}
	p.b[sq] = p.turn
	p.turn = 3 - p.turn
}

func (p *pos) count() (n [3]int) {
	for _, v := range p.b {
		n[v]++
	}
	return n
}

// ---- the game ----

type state struct {
	Mode  string `json:"mode"`  // "tablet" or "two"
	Level int    `json:"level"` // 1..4, only for "tablet"
	Human int    `json:"human"` // 1 or 2: the player's side against the tablet (1, black, moves first)
	Plies []int  `json:"plies"` // the squares played; passes are not stored, they follow from the rules
	p     pos
	legal []int8
	last  int
	flip  []int8
	pass  int8 // the side that had to pass after the last turn, or 0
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
	g.legal = g.p.moves(nil)
	g.last, g.flip, g.pass, g.end, g.win, g.hint = -1, nil, 0, false, 0, -1
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	if len(g.Plies) > 60 {
		return nil, kit.Errorf("too many moves")
	}
	plies := g.Plies
	g.Plies = []int{}
	g.reset()
	for _, sq := range plies {
		if err := g.play(sq); err != nil {
			return nil, err
		}
	}
	g.rnd = kit.Rand(uint64(len(g.Plies)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// play checks and plays one disc, then passes for a side without a move, and ends the game when neither has one.
func (g *state) play(sq int) error {
	if g.end {
		return kit.Errorf("the game is over")
	}
	if sq < 0 || sq > 63 {
		return kit.Errorf("not a square")
	}
	if g.p.b[sq] != 0 {
		return kit.Errorf("this square is taken")
	}
	if !g.p.legal(sq) {
		return kit.Errorf("a disc must enclose at least one disc of the other side")
	}
	g.flip = g.p.flips(sq, nil)
	g.p.do(sq)
	g.last, g.pass, g.hint = sq, 0, -1
	g.Plies = append(g.Plies, sq)
	g.legal = g.p.moves(nil)
	if len(g.legal) == 0 {
		g.pass = g.p.turn
		g.p.turn = 3 - g.p.turn
		g.legal = g.p.moves(nil)
		if len(g.legal) == 0 {
			g.pass, g.end = 0, true
			n := g.p.count()
			switch {
			case n[1] > n[2]:
				g.win = 1
			case n[2] > n[1]:
				g.win = 2
			}
		}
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
		g.hint = int(bestMove(context.Background(), g.p, 0, 0, g.rnd))
		return nil
	case a.Play != nil:
		return g.play(*a.Play)
	}
	return kit.Errorf("unknown action")
}

// undo takes back the last disc; against the tablet, back to the player's own turn.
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
	for _, sq := range plies {
		g.play(sq)
	}
}

// Think: the tablet's turn.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.end || g.humanToMove() {
		return nil
	}
	p, lv, seed, n := g.p, g.Level, g.rnd.Uint64(), len(g.Plies)
	return func(ctx context.Context) func() {
		start := time.Now()
		sq := bestMove(ctx, p, lv, budget[lv], kit.Rand(seed, 1))
		if sq < 0 || ctx.Err() != nil {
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
			g.play(int(sq))
		}
	}
}

// ---- the tablet's search ----

// Levels: the deepest search (discs), the share of random moves, and the time limit of one search. The limits are
// short on purpose: the processor's work is the battery's cost. The search stops at once when the player leaves.
var (
	depth  = [levels + 1]int{4, 1, 2, 4, 12} // [0]: the hint
	slip   = [levels + 1]int{0, 60, 15, 0, 0}
	budget = [levels + 1]time.Duration{0, time.Second / 2, time.Second / 2, time.Second, 2 * time.Second}
)

const winScore = 100_000

// bestMove returns the tablet's square at level lv (0: the hint), or -1 when the side to move has none.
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
		for i, m := range moves {
			q := p
			q.do(int(m))
			sc := -s.negamax(&q, d-1, -2*winScore, -alpha+1)
			if d > 1 && s.stopped() {
				done = false
				break
			}
			scores[i] = sc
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
		if alpha >= winScore-64 || alpha <= -winScore+64 || d >= empties(&p) {
			break // the search reached the end of the game
		}
	}
	return best[rnd.IntN(len(best))]
}

func empties(p *pos) int { return p.count()[0] }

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

// final scores an ended game for the side to move: a win beats every other score, by the disc margin.
func final(p *pos) int {
	n := p.count()
	diff := n[p.turn] - n[3-p.turn]
	switch {
	case diff > 0:
		return winScore + diff
	case diff < 0:
		return -winScore + diff
	}
	return 0
}

// negamax scores the position for the side to move. A side without a move passes; without a move on both sides
// the game is over.
func (s *searcher) negamax(p *pos, d, alpha, beta int) int {
	s.nodes++
	if s.nodes&1023 == 0 && s.stopped() || s.stop {
		return 0
	}
	var buf [32]int8
	ms := p.moves(buf[:0])
	if len(ms) == 0 {
		q := *p
		q.turn = 3 - q.turn
		var buf2 [32]int8
		if len(q.moves(buf2[:0])) == 0 {
			return final(p)
		}
		return -s.negamax(&q, d, -beta, -alpha)
	}
	if d <= 0 {
		return evaluate(p, len(ms))
	}
	for _, m := range ms {
		q := *p
		q.do(int(m))
		sc := -s.negamax(&q, d-1, -beta, -alpha)
		if sc > alpha {
			alpha = sc
		}
		if alpha >= beta {
			break
		}
	}
	return alpha
}

// weight: corners are worth most; the squares next to an empty corner give it away.
var weight = [64]int{
	100, -20, 10, 5, 5, 10, -20, 100,
	-20, -50, -2, -2, -2, -2, -50, -20,
	10, -2, -1, -1, -1, -1, -2, 10,
	5, -2, -1, -1, -1, -1, -2, 5,
	5, -2, -1, -1, -1, -1, -2, 5,
	10, -2, -1, -1, -1, -1, -2, 10,
	-20, -50, -2, -2, -2, -2, -50, -20,
	100, -20, 10, 5, 5, 10, -20, 100,
}

// near lists, per corner, the squares that lose their penalty once the corner is taken.
var near = [4][4]int{{0, 1, 8, 9}, {7, 6, 15, 14}, {56, 57, 48, 49}, {63, 62, 55, 54}}

// evaluate: square weights and mobility, for the side to move (which has myMoves moves).
func evaluate(p *pos, myMoves int) int {
	sc := 0
	for sq, v := range p.b {
		switch v {
		case p.turn:
			sc += weight[sq]
		case 3 - p.turn:
			sc -= weight[sq]
		}
	}
	for _, c := range near {
		if p.b[c[0]] == 0 {
			continue
		}
		for _, sq := range c[1:] { // the corner is taken: its neighbours are ordinary edge and inner squares
			switch p.b[sq] {
			case p.turn:
				sc -= weight[sq]
			case 3 - p.turn:
				sc += weight[sq]
			}
		}
	}
	q := *p
	q.turn = 3 - q.turn
	var buf [32]int8
	theirs := len(q.moves(buf[:0]))
	return sc + 8*(myMoves-theirs)
}

// ---- the view ----

type view struct {
	Cells   []int8 `json:"cells"`
	Turn    int8   `json:"turn"`
	Legal   []int  `json:"legal"`
	Last    int    `json:"last"`    // the last disc, -1 at the start
	Flipped []int  `json:"flipped"` // the discs it turned
	Pass    int8   `json:"pass"`    // the side that just had to pass, or 0
	Hint    int    `json:"hint"`
	Count   [2]int `json:"count"`
	Mode    string `json:"mode"`
	Level   int    `json:"level"`
	Human   int    `json:"human"`
	Over    bool   `json:"over"`
	Winner  int8   `json:"winner"`
	CanUndo bool   `json:"canUndo"`
	Status  string `json:"status"`
}

func ints(a []int8) []int {
	out := make([]int, len(a))
	for i, q := range a {
		out[i] = int(q)
	}
	return out
}

func (g *state) View() any {
	n := g.p.count()
	v := view{Cells: g.p.b[:], Turn: g.p.turn, Legal: []int{}, Last: g.last, Flipped: ints(g.flip), Pass: g.pass,
		Hint: g.hint, Count: [2]int{n[1], n[2]}, Mode: g.Mode, Level: g.Level, Human: g.Human, Over: g.end,
		Winner: g.win, CanUndo: len(g.Plies) > 0}
	if !g.end {
		v.Legal = ints(g.legal)
	}
	v.Status = g.status()
	return v
}

// name: in two-player games "{1}" or "{2}"; the page puts in the colour's name.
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
	n := g.p.count()
	if g.end {
		if g.win == 0 {
			return "Draw: " + strconv.Itoa(n[1]) + " to " + strconv.Itoa(n[2]) + "."
		}
		score := strconv.Itoa(n[g.win]) + " to " + strconv.Itoa(n[3-g.win]) + "."
		switch {
		case g.Mode == "tablet" && int(g.win) == g.Human:
			return "You win, " + score
		case g.Mode == "tablet":
			return "The tablet wins, " + score
		}
		return g.name(g.win) + " wins, " + score
	}
	pre := ""
	if g.pass != 0 {
		if g.Mode == "tablet" && int(g.pass) == g.Human {
			pre = "You have no move and pass. "
		} else if g.Mode == "tablet" {
			pre = "The tablet has no move and passes. "
		} else {
			pre = g.name(g.pass) + " has no move and passes. "
		}
	}
	if g.Mode == "tablet" {
		if !g.humanToMove() {
			return pre + "The tablet thinks."
		}
		return pre + "Your turn."
	}
	return pre + g.name(g.p.turn) + " to move."
}
