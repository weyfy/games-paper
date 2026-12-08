// Package foxgeese is the old hunt game on the cross of 33 points: one fox against thirteen geese. The geese step
// forward or sideways along the lines and try to shut the fox in; the fox steps any way along
// a line or jumps a goose to take it, also several geese in a row. Rules: docs/board-rules.md. The tablet
// searches with negamax and alpha-beta pruning under a fixed count of positions (own code).
package foxgeese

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
	return duo.Def(kit.Def{ID: "foxgeese", Title: "Fox and geese", Blurb: "Thirteen geese try to shut in one fox.",
		New: newGame, Load: load}, link)
}

const (
	levels = 4
	geese  = 13
	// The fox wins when fewer geese than this are left: too few to shut it in.
	minGeese = 6
	maxPlies = 600 // then the game is a draw
)

// Sides: 1 the geese (they start), 2 the fox. On the board: 0 empty, 1 a goose, 2 the fox.
const (
	goose int8 = 1
	fox   int8 = 2
)

var bd = points.Cross()

// forward[d]: geese may step in direction d (not back, down the screen).
var forward = func() []bool {
	f := make([]bool, len(bd.Dirs))
	for d, dir := range bd.Dirs {
		f[d] = dir[1] <= 0 && (dir[0] == 0 || dir[1] == 0)
	}
	return f
}()

// pos is a position. chain is the fox's point while it is in the middle of a row of jumps, else -1.
type pos struct {
	b     [33]int8
	fox   int
	geese int
	turn  int8
	chain int
}

func newPos() pos {
	p := pos{turn: goose, chain: -1, geese: geese}
	for q := 0; q < bd.N(); q++ {
		if _, r := bd.At(q); r >= 4 {
			p.b[q] = goose
		}
	}
	p.fox = bd.Index(3, 3)
	p.b[p.fox] = fox
	return p
}

// mv is one turn: a goose's step [from, to]; the fox's step [from, to] or its jumps [from, to, to, ...]. stop
// ends the fox's row of jumps (only while chain >= 0).
type mv struct {
	path []int
	stop bool
}

func (m mv) eq(o mv) bool {
	if m.stop != o.stop || len(m.path) != len(o.path) {
		return false
	}
	for i := range m.path {
		if m.path[i] != o.path[i] {
			return false
		}
	}
	return true
}

// jumpTo: the point the fox reaches from f jumping the goose in direction d, or -1.
func (p *pos) jumpTo(f, d int) int {
	over := bd.Step(f, d)
	if over < 0 || p.b[over] != goose {
		return -1
	}
	to := bd.Step(over, d)
	if to < 0 || p.b[to] != 0 {
		return -1
	}
	return to
}

// steps: the single steps of the side to move, as [from, to]; for the fox while it jumps, the next jumps.
func (p *pos) steps() [][2]int {
	var out [][2]int
	if p.turn == fox {
		if p.chain < 0 {
			for _, q := range bd.Near(p.fox) {
				if p.b[q] == 0 {
					out = append(out, [2]int{p.fox, q})
				}
			}
		}
		for d := range bd.Dirs {
			if t := p.jumpTo(p.fox, d); t >= 0 {
				out = append(out, [2]int{p.fox, t})
			}
		}
		return out
	}
	for q := 0; q < bd.N(); q++ {
		if p.b[q] != goose {
			continue
		}
		for d, ok := range forward {
			if t := bd.Step(q, d); ok && t >= 0 && p.b[t] == 0 {
				out = append(out, [2]int{q, t})
			}
		}
	}
	return out
}

// moves lists every whole turn of the side to move: for the fox each row of jumps and each part of it that
// starts at its start.
func (p *pos) moves() []mv {
	var out []mv
	if p.turn == goose {
		for _, s := range p.steps() {
			out = append(out, mv{path: []int{s[0], s[1]}})
		}
		return out
	}
	if p.chain >= 0 {
		out = append(out, mv{stop: true})
	} else {
		for _, q := range bd.Near(p.fox) {
			if p.b[q] == 0 {
				out = append(out, mv{path: []int{p.fox, q}})
			}
		}
	}
	q := *p
	q.jumps([]int{p.fox}, &out)
	return out
}

// jumps adds every row of jumps that continues path (the fox stands at its end on p).
func (p *pos) jumps(path []int, out *[]mv) {
	at := path[len(path)-1]
	for d := range bd.Dirs {
		t := p.jumpTo(at, d)
		if t < 0 {
			continue
		}
		over := bd.Step(at, d)
		q := *p
		q.b[over], q.b[at], q.b[t] = 0, 0, fox
		q.geese--
		next := append(append([]int{}, path...), t)
		*out = append(*out, mv{path: next})
		if q.geese >= minGeese {
			q.jumps(next, out)
		}
	}
}

// step plays one step or jump of a turn; it tells whether the turn goes on (the fox may jump again).
func (p *pos) step(f, t int) bool {
	if p.b[f] == fox {
		if _, n := bd.DirOf(f, t); n == 2 {
			d, _ := bd.DirOf(f, t)
			p.b[bd.Step(f, d)] = 0
			p.geese--
			p.b[f], p.b[t], p.fox = 0, fox, t
			if p.geese >= minGeese {
				for d := range bd.Dirs {
					if p.jumpTo(t, d) >= 0 {
						p.chain = t
						return true
					}
				}
			}
			p.chain = -1
			p.turn = goose
			return false
		}
		p.b[f], p.b[t], p.fox = 0, fox, t
		p.turn = goose
		return false
	}
	p.b[f], p.b[t] = 0, goose
	p.turn = fox
	return false
}

// do plays a whole turn.
func (p *pos) do(m mv) {
	if m.stop {
		p.chain, p.turn = -1, goose
		return
	}
	for i := 1; i < len(m.path); i++ {
		p.step(m.path[i-1], m.path[i])
	}
	if p.chain >= 0 { // a row of jumps that stops early
		p.chain, p.turn = -1, goose
	}
}

// done tells the winner of a position where the side to move has no move or the geese are too few: 1 the geese,
// 2 the fox, 0 while the game runs.
func (p *pos) done() int8 {
	if p.geese < minGeese {
		return fox
	}
	if p.chain >= 0 {
		return 0
	}
	if len(p.steps()) == 0 {
		return 3 - p.turn
	}
	return 0
}

// ---- the game ----

type state struct {
	Mode  string        `json:"mode"`  // "tablet" or "two"
	Level int           `json:"level"` // 1..4, only for "tablet"
	Human int           `json:"human"` // 1 the geese, 2 the fox: the player's side against the tablet
	Plies []points.Move `json:"plies"` // [from, to]: a step or a jump; [-1, -1]: the fox stops jumping
	p     pos
	win   int8 // 1 the geese, 2 the fox
	draw  string
	seen  map[pos]int
	last  []int // the points of the last turn: from, to, to, ...
	took  []int // the geese the last turn took
	turnN []int // the ply where each turn began
	hint  mv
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
	g := &state{Mode: o.Mode, Level: o.Level, Human: o.Human, Plies: []points.Move{}, rnd: rnd}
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
	g.win, g.draw = 0, ""
	g.seen = map[pos]int{g.p: 1}
	g.last, g.took, g.turnN = []int{}, []int{}, []int{0}
	g.hint = mv{}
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
		if err := g.play(pl); err != nil {
			return nil, err
		}
	}
	g.rnd = kit.Rand(uint64(len(g.Plies)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) over() bool { return g.win != 0 || g.draw != "" }

// play plays one ply: a step, a jump, or [-1, -1] to stop jumping.
func (g *state) play(pl points.Move) error {
	p := &g.p
	if g.over() {
		return kit.Errorf("the game is over")
	}
	if len(g.Plies) >= maxPlies {
		return kit.Errorf("too many moves")
	}
	if pl == (points.Move{-1, -1}) {
		if p.chain < 0 {
			return kit.Errorf("there is no jump to stop")
		}
		p.chain, p.turn = -1, goose
	} else {
		ok := false
		for _, s := range p.steps() {
			ok = ok || s == [2]int(pl)
		}
		if !ok {
			switch {
			case p.chain >= 0:
				return kit.Errorf("jump again with the fox, or stop")
			case p.turn == goose:
				return kit.Errorf("geese step forward or sideways to a free point")
			}
			return kit.Errorf("the fox steps to a free point or jumps a goose")
		}
		if len(g.Plies) == g.turnN[len(g.turnN)-1] {
			g.last, g.took = []int{pl[0]}, []int{}
		}
		if _, n := bd.DirOf(pl[0], pl[1]); p.b[pl[0]] == fox && n == 2 {
			d, _ := bd.DirOf(pl[0], pl[1])
			g.took = append(g.took, bd.Step(pl[0], d))
		}
		g.last = append(g.last, pl[1])
		p.step(pl[0], pl[1])
	}
	g.Plies = append(g.Plies, pl)
	g.hint = mv{}
	if p.chain >= 0 {
		return nil
	}
	g.turnN = append(g.turnN, len(g.Plies))
	g.win = p.done()
	g.seen[*p]++
	if g.win == 0 && g.seen[*p] >= 3 {
		g.draw = "repeat"
	}
	if g.win == 0 && len(g.Plies) >= maxPlies {
		g.draw = "long"
	}
	return nil
}

func (g *state) humanToMove() bool { return g.Mode == "two" || int(g.p.turn) == g.Human }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Move []int `json:"move"`
		Stop bool  `json:"stop"`
		Undo bool  `json:"undo"`
		Hint bool  `json:"hint"`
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
		g.hint = bestMove(context.Background(), g.p, 0, g.seen, kit.Rand(uint64(len(g.Plies)), 9))
		return nil
	case a.Stop:
		return g.play(points.Move{-1, -1})
	case len(a.Move) == 2 && bd.Valid(a.Move[0]) && bd.Valid(a.Move[1]):
		return g.play(points.Move{a.Move[0], a.Move[1]})
	case len(a.Move) == 2:
		return kit.Errorf("not a point of the board")
	}
	return kit.Errorf("unknown action")
}

// undo takes back the last turn (or the jumps of the turn that is going on); against the tablet, back to the
// player's own turn.
func (g *state) undo() error {
	if len(g.Plies) == 0 {
		return kit.Errorf("nothing to undo")
	}
	g.back()
	for g.Mode == "tablet" && len(g.Plies) > 0 && !g.humanToMove() {
		g.back()
	}
	return nil
}

// back goes back to the start of the turn that is going on, or of the last turn.
func (g *state) back() {
	n := g.turnN[len(g.turnN)-1]
	if n == len(g.Plies) {
		n = g.turnN[len(g.turnN)-2]
	}
	plies := append([]points.Move{}, g.Plies[:n]...)
	g.Plies = []points.Move{}
	g.reset()
	for _, pl := range plies {
		g.play(pl)
	}
}

// Think: the tablet's turn, played ply by ply.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.humanToMove() {
		return nil
	}
	p, lv, seed, n := g.p, g.Level, g.rnd.Uint64(), len(g.Plies)
	seen := make(map[pos]int, len(g.seen))
	for k, c := range g.seen {
		seen[k] = c
	}
	return func(ctx context.Context) func() {
		start := time.Now()
		m := bestMove(ctx, p, lv, seen, kit.Rand(seed, 1))
		if (!m.stop && len(m.path) < 2) || ctx.Err() != nil {
			return nil
		}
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
			g.playTurn(m)
		}
	}
}

// playTurn plays a whole turn: each step, then a stop when the fox could jump on.
func (g *state) playTurn(m mv) {
	for i := 1; i < len(m.path); i++ {
		g.play(points.Move{m.path[i-1], m.path[i]})
	}
	if g.p.chain >= 0 && !g.over() {
		g.play(points.Move{-1, -1})
	}
}

// ---- the tablet's search ----

// Levels: the deepest search (turns), the share of random moves, and the count of positions one search may look
// at. The count, not the clock, ends a search. Level 0 is the hint.
var (
	depth = [levels + 1]int{4, 1, 2, 4, 10}
	slip  = [levels + 1]int{0, 50, 15, 0, 0}
	Nodes = [levels + 1]int{20_000, 400, 3_000, 20_000, 80_000}
)

const winScore = 10_000

// advance: what one row forward is worth for a goose (tuned by self-play: less and the geese stall at the
// back, more and they run ahead of their line).
const advance = 8

// circle: what a turn back to a position of the game costs, each time it was there.
const circle = 60

// pause: the shortest time before the tablet answers, so the player sees the own move first.
var pause = 500 * time.Millisecond

func bestMove(ctx context.Context, p pos, lv int, seen map[pos]int, rnd *rand.Rand) mv {
	m, _ := search(ctx, p, lv, seen, rnd)
	return m
}

// search returns the turn at level lv and the count of positions it looked at. seen counts the positions of the
// game so far: a turn back to one of them scores lower, so the tablet does not go in circles.
func search(ctx context.Context, p pos, lv int, seen map[pos]int, rnd *rand.Rand) (mv, int) {
	moves := p.moves()
	if len(moves) == 0 {
		return mv{}, 0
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
			q := p
			q.do(m)
			sc := -s.negamax(&q, d-1, -2*winScore, -alpha+1, 1)
			if n := seen[q]; n > 0 && sc < winScore-100 {
				sc -= circle * n
			}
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
	if w := p.done(); w != 0 {
		if w == p.turn {
			return winScore - ply
		}
		return -winScore + ply
	}
	if d <= 0 {
		return evaluate(p)
	}
	for _, m := range p.moves() {
		q := *p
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

// evaluate scores a quiet position for the side to move: geese left, the fox's room (the free points it can
// reach), the geese it could reach and jump, and how far the geese have come.
func evaluate(p *pos) int {
	var reach [33]bool
	stack := [33]int{p.fox}
	n, room := 1, 0
	reach[p.fox] = true
	for n > 0 {
		n--
		at := stack[n]
		for _, q := range bd.Near(at) {
			if !reach[q] && p.b[q] == 0 {
				reach[q] = true
				room++
				stack[n] = q
				n++
			}
		}
	}
	sc := 100*(p.geese-minGeese) - 4*room
	for q := 0; q < bd.N(); q++ {
		if p.b[q] != goose {
			continue
		}
		_, r := bd.At(q)
		sc += advance * (6 - r)
		// Open: the fox can reach one side of this goose on a line while the other side is free.
		for d := 0; d < len(bd.Dirs); d += 2 { // Dirs come in opposite pairs
			a, b := bd.Step(q, d), bd.Step(q, d+1)
			if a < 0 || b < 0 {
				continue
			}
			if (reach[a] && p.b[b] == 0) || (reach[b] && p.b[a] == 0) {
				sc -= 25
				break
			}
		}
	}
	if p.turn == fox {
		return -sc
	}
	return sc
}

// ---- the view ----

type view struct {
	Cells   []int8   `json:"cells"` // 0 empty, 1 a goose, 2 the fox
	Turn    int8     `json:"turn"`  // 1 the geese, 2 the fox
	Moves   [][2]int `json:"moves"` // legal steps and jumps [from, to] now
	Chain   bool     `json:"chain"` // the fox is jumping and may stop
	Last    []int    `json:"last"`  // the last turn: from, to, to, ...
	Took    []int    `json:"took"`  // the geese the last turn took
	Hint    []int    `json:"hint"`  // a turn [from, to, ...]; [-1] stop; [] none
	Geese   int      `json:"geese"` // geese on the board
	Need    int      `json:"need"`  // the fox wins when fewer geese than this are left
	Mode    string   `json:"mode"`
	Level   int      `json:"level"`
	Human   int      `json:"human"`
	Over    bool     `json:"over"`
	Winner  int8     `json:"winner"` // 1 the geese, 2 the fox, 0 none or a draw
	Draw    bool     `json:"draw"`
	CanUndo bool     `json:"canUndo"`
	Status  string   `json:"status"`
}

func (g *state) View() any {
	p := &g.p
	v := view{Cells: append([]int8{}, p.b[:]...), Turn: p.turn, Moves: [][2]int{}, Chain: p.chain >= 0,
		Last: append([]int{}, g.last...), Took: append([]int{}, g.took...), Hint: []int{}, Geese: p.geese,
		Need: minGeese, Mode: g.Mode, Level: g.Level, Human: g.Human, Over: g.over(), Winner: g.win,
		Draw: g.draw != "", CanUndo: len(g.Plies) > 0}
	if len(v.Last) < 2 {
		v.Last = []int{}
	}
	if !v.Over {
		for _, s := range p.steps() {
			v.Moves = append(v.Moves, s)
		}
	}
	switch {
	case g.hint.stop:
		v.Hint = []int{-1}
	case len(g.hint.path) > 1:
		v.Hint = append(v.Hint, g.hint.path...)
	}
	v.Status = g.status()
	return v
}

var sideName = [3]string{"", "the geese", "the fox"}

func (g *state) status() string {
	p := &g.p
	switch {
	case g.draw == "repeat":
		return "A draw: the same position came back a third time."
	case g.draw == "long":
		return "A draw: the game ran too long."
	case g.win != 0:
		why := "The fox is shut in."
		if g.win == fox {
			why = "The geese cannot move."
			if p.geese < minGeese {
				why = "Too few geese are left."
			}
		}
		return g.winWord() + " " + why
	case g.Mode == "tablet" && !g.humanToMove():
		return "The tablet thinks."
	}
	who := "Your turn: "
	if g.Mode == "two" {
		who = [3]string{"", "Geese: ", "Fox: "}[p.turn]
	}
	switch {
	case p.chain >= 0:
		return who + "jump again with the fox, or stop."
	case p.turn == goose:
		return who + "move one goose forward or sideways."
	}
	return who + "step with the fox, or jump a goose."
}

func (g *state) winWord() string {
	if g.Mode == "tablet" {
		if int(g.win) == g.Human {
			return "You win."
		}
		return "The tablet wins."
	}
	return [3]string{"", "The geese win.", "The fox wins."}[g.win]
}
