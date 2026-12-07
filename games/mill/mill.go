// Package mill is the old board game of nine men each (mill, merels): 24 points on three squares joined at their
// middles. First each player places nine pieces, then moves them along the lines. Three of one's own pieces on a line
// (a mill) take one piece of the other side. A player with two pieces, or with no move, loses.
// Rules: docs/board-rules.md. The tablet searches with negamax and alpha-beta pruning (own code).
package mill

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
	return duo.Def(kit.Def{ID: "mill", Title: "Mill", Blurb: "Mills take pieces. Against the tablet, a friend or two tablets.",
		New: newGame, Load: load}, link)
}

const (
	N      = 24 // points
	men    = 9  // pieces per player
	levels = 4
	// A draw: this many turns without a take after all pieces are placed (50 of each player).
	quietLimit = 100
	maxPlies   = 2000
)

// The points, row by row from the top left; each point's place on a 7 x 7 grid (column, row).
var grid = [N][2]int{
	{0, 0}, {3, 0}, {6, 0},
	{1, 1}, {3, 1}, {5, 1},
	{2, 2}, {3, 2}, {4, 2},
	{0, 3}, {1, 3}, {2, 3}, {4, 3}, {5, 3}, {6, 3},
	{2, 4}, {3, 4}, {4, 4},
	{1, 5}, {3, 5}, {5, 5},
	{0, 6}, {3, 6}, {6, 6},
}

// The 16 lines of three points. Two neighbours on a line are joined.
var mills = [16][3]int{
	{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, {9, 10, 11}, {12, 13, 14}, {15, 16, 17}, {18, 19, 20}, {21, 22, 23},
	{0, 9, 21}, {3, 10, 18}, {6, 11, 15}, {1, 4, 7}, {16, 19, 22}, {8, 12, 17}, {5, 13, 20}, {2, 14, 23},
}

var (
	adj     [N][]int
	millsOf [N][]int
)

func init() {
	for mi, m := range mills {
		for _, p := range m {
			millsOf[p] = append(millsOf[p], mi)
		}
		for k := 0; k < 2; k++ {
			adj[m[k]] = append(adj[m[k]], m[k+1])
			adj[m[k+1]] = append(adj[m[k+1]], m[k])
		}
	}
}

// pos is a position. Sides are 1 and 2; 1 places first.
type pos struct {
	b    [N]int8
	hand [3]int8 // pieces still to place
	on   [3]int8 // pieces on the board
	turn int8
	take bool // the side to move has closed a mill and takes a piece now
	fly  bool // the rule: a side with three pieces left may move to any free point
}

func newPos(fly bool) pos { return pos{hand: [3]int8{0, men, men}, turn: 1, fly: fly} }

func (p *pos) total(s int8) int { return int(p.hand[s]) + int(p.on[s]) }

// inMill: the piece on q is part of a closed line of its side.
func (p *pos) inMill(q int) bool { return p.millAt(q) != nil }

// millAt returns the three points of a closed line through q, or nil.
func (p *pos) millAt(q int) []int {
	s := p.b[q]
	if s == 0 {
		return nil
	}
	for _, mi := range millsOf[q] {
		m := mills[mi]
		if p.b[m[0]] == s && p.b[m[1]] == s && p.b[m[2]] == s {
			return m[:]
		}
	}
	return nil
}

func (p *pos) flying(s int8) bool { return p.fly && p.hand[s] == 0 && p.on[s] == 3 }

// steps returns the legal placements and moves of the side to move as [from, to]; from is -1 for a placement.
func (p *pos) steps() [][2]int {
	s := p.turn
	var out [][2]int
	if p.hand[s] > 0 {
		for q := 0; q < N; q++ {
			if p.b[q] == 0 {
				out = append(out, [2]int{-1, q})
			}
		}
		return out
	}
	fly := p.flying(s)
	for f := 0; f < N; f++ {
		if p.b[f] != s {
			continue
		}
		if fly {
			for t := 0; t < N; t++ {
				if p.b[t] == 0 {
					out = append(out, [2]int{f, t})
				}
			}
			continue
		}
		for _, t := range adj[f] {
			if p.b[t] == 0 {
				out = append(out, [2]int{f, t})
			}
		}
	}
	return out
}

// takeable returns the pieces of the other side that the side to move may take: not in a mill, unless every one is.
func (p *pos) takeable() []int {
	o := 3 - p.turn
	var free, all []int
	for q := 0; q < N; q++ {
		if p.b[q] == o {
			all = append(all, q)
			if !p.inMill(q) {
				free = append(free, q)
			}
		}
	}
	if len(free) > 0 {
		return free
	}
	return all
}

// step places (f = -1) or moves a piece of the side to move. A closed line sets take; else the turn passes.
func (p *pos) step(f, t int) {
	s := p.turn
	if f < 0 {
		p.hand[s]--
		p.on[s]++
	} else {
		p.b[f] = 0
	}
	p.b[t] = s
	if p.inMill(t) {
		p.take = true
	} else {
		p.turn = 3 - s
	}
}

func (p *pos) remove(q int) {
	o := 3 - p.turn
	p.b[q] = 0
	p.on[o]--
	p.take = false
	p.turn = o
}

// lost: the side to move has lost (fewer than three pieces, or no move after placing).
func (p *pos) lost() string {
	s := p.turn
	if p.take {
		return ""
	}
	if p.total(s) < 3 {
		return "pieces"
	}
	if p.hand[s] == 0 && len(p.steps()) == 0 {
		return "blocked"
	}
	return ""
}

func (p *pos) key() uint64 {
	var k uint64
	for q := 0; q < N; q++ {
		k = k<<2 | uint64(p.b[q])
	}
	return k<<1 | uint64(p.turn-1)
}

// ---- the game ----

type state struct {
	Mode   string   `json:"mode"`  // "tablet" or "two"
	Level  int      `json:"level"` // 1..4, only for "tablet"
	Human  int      `json:"human"` // 1 or 2: the player's side against the tablet (1 places first)
	Flying bool     `json:"flying"`
	Plies  [][2]int `json:"plies"` // [-1, to] a placement, [from, to] a move, [-2, point] a take
	p      pos
	reps   map[uint64]int
	quiet  int
	end    string // "", "pieces", "blocked", "repeat", "quiet"
	winner int8
	hint   [3]int // a suggested [from, to, take]; to = -1: none
	rnd    *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode   string `json:"mode"`
		Level  int    `json:"level"`
		Human  int    `json:"human"`
		Flying *bool  `json:"flying"`
	}{Mode: "tablet", Level: 2, Human: 1}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Human: o.Human, Flying: o.Flying == nil || *o.Flying, Plies: [][2]int{}, rnd: rnd}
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
	g.p = newPos(g.Flying)
	g.reps = map[uint64]int{}
	g.quiet, g.end, g.winner = 0, "", 0
	g.hint = [3]int{-1, -1, -1}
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
	g.Plies = [][2]int{}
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

func (g *state) over() bool { return g.end != "" }

// play checks and applies one ply.
func (g *state) play(pl [2]int) error {
	if g.over() {
		return kit.Errorf("the game is over")
	}
	if len(g.Plies) >= maxPlies {
		return kit.Errorf("too many moves")
	}
	p := &g.p
	if p.take {
		if pl[0] != -2 {
			return kit.Errorf("take a piece first")
		}
		ok := false
		for _, q := range p.takeable() {
			ok = ok || q == pl[1]
		}
		if !ok {
			return kit.Errorf("this piece cannot be taken")
		}
		p.remove(pl[1])
		g.quiet = 0
	} else {
		ok := false
		for _, st := range p.steps() {
			ok = ok || st == pl
		}
		if !ok {
			return kit.Errorf("not a legal move")
		}
		moving := p.hand[1] == 0 && p.hand[2] == 0
		p.step(pl[0], pl[1])
		if moving && !p.take {
			g.quiet++
		}
	}
	g.Plies = append(g.Plies, pl)
	g.hint = [3]int{-1, -1, -1}
	if p.take {
		return nil
	}
	if r := p.lost(); r != "" {
		g.end, g.winner = r, 3-p.turn
		return nil
	}
	if p.hand[1] == 0 && p.hand[2] == 0 {
		k := p.key()
		g.reps[k]++
		if g.reps[k] >= 3 {
			g.end = "repeat"
		} else if g.quiet >= quietLimit {
			g.end = "quiet"
		}
	}
	return nil
}

func (g *state) humanToMove() bool { return g.Mode == "two" || int(g.p.turn) == g.Human }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Place *int  `json:"place"`
		Move  []int `json:"move"`
		Take  *int  `json:"take"`
		Undo  bool  `json:"undo"`
		Hint  bool  `json:"hint"`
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
		m := bestMove(context.Background(), g.p, 0, 0, g.rnd)
		g.hint = [3]int{m.f, m.t, m.x}
		return nil
	case a.Place != nil:
		return g.play([2]int{-1, *a.Place})
	case len(a.Move) == 2:
		return g.play([2]int{a.Move[0], a.Move[1]})
	case a.Take != nil:
		return g.play([2]int{-2, *a.Take})
	}
	return kit.Errorf("unknown action")
}

// undo takes back the last turn; against the tablet, back to the player's own turn before a move.
func (g *state) undo() error {
	if len(g.Plies) == 0 {
		return kit.Errorf("nothing to undo")
	}
	n := len(g.Plies) - 1
	for n > 0 && g.Plies[n][0] == -2 && g.Mode == "two" {
		n-- // a take goes back together with the move that closed the mill
	}
	g.rebuild(n)
	for g.Mode == "tablet" && len(g.Plies) > 0 && (!g.humanToMove() || g.p.take) {
		g.rebuild(len(g.Plies) - 1)
	}
	return nil
}

func (g *state) rebuild(n int) {
	plies := append([][2]int{}, g.Plies[:n]...)
	g.Plies = [][2]int{}
	g.reset()
	for _, pl := range plies {
		g.play(pl)
	}
}

// Think: the tablet's turn (a move, and the take when it closes a mill).
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.humanToMove() {
		return nil
	}
	p, lv, seed, n := g.p, g.Level, g.rnd.Uint64(), len(g.Plies)
	return func(ctx context.Context) func() {
		start := time.Now()
		m := bestMove(ctx, p, lv, budget[lv], kit.Rand(seed, 1))
		if m.t < 0 && m.x < 0 || ctx.Err() != nil {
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
			if len(g.Plies) != n || g.over() {
				return
			}
			if m.t >= 0 && g.play([2]int{m.f, m.t}) != nil {
				return
			}
			if m.x >= 0 && g.p.take {
				g.play([2]int{-2, m.x})
			}
		}
	}
}

// ---- the tablet's search ----

// mv is one whole turn: a placement (f = -1) or move, and the piece it takes (x, or -1).
// A position that waits for a take has t = -1.
type mv struct{ f, t, x int }

var none = mv{-1, -1, -1}

// Levels: the deepest search (turns), the share of random moves, and the time limit of one search. The limits are
// short on purpose: the processor's work is the battery's cost. The search stops at once when the player leaves.
var (
	depth  = [levels + 1]int{0, 1, 2, 4, 9}
	slip   = [levels + 1]int{0, 55, 15, 0, 0}
	budget = [levels + 1]time.Duration{0, time.Second / 2, time.Second / 2, time.Second, 2 * time.Second}
)

const winScore = 100_000

// gen returns every whole turn of the side to move.
func gen(p *pos) []mv {
	var out []mv
	if p.take {
		for _, q := range p.takeable() {
			out = append(out, mv{-1, -1, q})
		}
		return out
	}
	for _, st := range p.steps() {
		q := *p
		q.step(st[0], st[1])
		if !q.take {
			out = append(out, mv{st[0], st[1], -1})
			continue
		}
		// A mill first: the search looks at it early.
		for _, x := range q.takeable() {
			out = append([]mv{{st[0], st[1], x}}, out...)
		}
	}
	return out
}

func (p *pos) do(m mv) {
	if m.t >= 0 {
		p.step(m.f, m.t)
	}
	if m.x >= 0 && p.take {
		p.remove(m.x)
	}
}

// bestMove returns the tablet's turn at level lv (0: the hint), or none when there is no move.
func bestMove(ctx context.Context, p pos, lv int, limit time.Duration, rnd *rand.Rand) mv {
	moves := gen(&p)
	if len(moves) == 0 {
		return none
	}
	if rnd.IntN(100) < slip[lv] {
		return moves[rnd.IntN(len(moves))]
	}
	maxD := depth[lv]
	if lv == 0 {
		maxD = 2
	}
	s := &searcher{ctx: ctx}
	if limit > 0 {
		var cancel context.CancelFunc
		s.ctx, cancel = context.WithTimeout(ctx, limit)
		defer cancel()
	}
	scores := make([]int, len(moves))
	best := []mv{moves[0]}
	for d := 1; d <= maxD; d++ {
		// The best moves of the last depth first.
		sortBy(moves, scores)
		alpha := -2 * winScore
		var ties []mv
		done := true
		s.armed = d > 1 // the first depth always ends: it gives a move
		for i, m := range moves {
			q := p
			q.do(m)
			sc := -s.negamax(&q, d-1, -2*winScore, -alpha+1, 1)
			if d > 1 && s.stopped() {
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
		best = ties
		if alpha >= winScore-100 || alpha <= -winScore+100 {
			break // a forced end is found
		}
	}
	return best[rnd.IntN(len(best))]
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
	stop  bool
	armed bool
}

func (s *searcher) stopped() bool {
	if s.armed && !s.stop && s.ctx.Err() != nil {
		s.stop = true
	}
	return s.stop
}

// negamax scores the position for the side to move. A sooner win scores higher.
func (s *searcher) negamax(p *pos, d, alpha, beta, ply int) int {
	s.nodes++
	if s.nodes&1023 == 0 && s.stopped() || s.stop {
		return 0
	}
	if p.lost() != "" {
		return -winScore + ply
	}
	if d <= 0 {
		return evaluate(p)
	}
	for _, m := range gen(p) {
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

// evaluate: pieces, closed lines, open twos and room to move, for the side to move.
func evaluate(p *pos) int {
	s, o := p.turn, 3-p.turn
	sc := 120 * (p.total(s) - p.total(o))
	for _, m := range mills {
		var n [3]int
		for _, q := range m {
			n[p.b[q]]++
		}
		switch {
		case n[s] == 3:
			sc += 20
		case n[o] == 3:
			sc -= 20
		case n[s] == 2 && n[0] == 1:
			sc += 12
		case n[o] == 2 && n[0] == 1:
			sc -= 10
		}
	}
	if p.hand[1] == 0 && p.hand[2] == 0 {
		sc += 4 * (mobility(p, s) - mobility(p, o))
	}
	return sc
}

func mobility(p *pos, s int8) int {
	if p.flying(s) {
		return 6
	}
	n := 0
	for f := 0; f < N; f++ {
		if p.b[f] == s {
			for _, t := range adj[f] {
				if p.b[t] == 0 {
					n++
				}
			}
		}
	}
	return n
}

// ---- the view ----

type view struct {
	Cells   []int8   `json:"cells"`
	Turn    int8     `json:"turn"`
	Phase   string   `json:"phase"` // of the side to move: "place", "move", "fly", "take"; "" at the end
	Hand    [2]int8  `json:"hand"`  // pieces still to place, sides 1 and 2
	On      [2]int8  `json:"on"`
	Steps   [][2]int `json:"steps"`  // legal [from, to]; from -1 for a placement
	Takes   []int    `json:"takes"`  // pieces that may be taken now
	Last    []int    `json:"last"`   // the last move: [from, to]; from -1 for a placement; [] at the start
	Taken   int      `json:"taken"`  // the point of the piece taken in the last turn, or -1
	Mill    []int    `json:"mill"`   // the line closed by the last move
	Hint    []int    `json:"hint"`   // [from, to, take] or []
	Mode    string   `json:"mode"`   // "tablet" or "two"
	Level   int      `json:"level"`  // the tablet's level
	Human   int      `json:"human"`  // the player's side against the tablet
	Flying  bool     `json:"flying"` // the rule
	Over    bool     `json:"over"`
	Winner  int8     `json:"winner"`
	End     string   `json:"end"`
	CanUndo bool     `json:"canUndo"`
	Status  string   `json:"status"`
}

func (g *state) View() any {
	p := &g.p
	v := view{Cells: p.b[:], Turn: p.turn, Hand: [2]int8{p.hand[1], p.hand[2]}, On: [2]int8{p.on[1], p.on[2]},
		Steps: [][2]int{}, Takes: []int{}, Last: []int{}, Taken: -1, Mill: []int{}, Hint: []int{}, Mode: g.Mode,
		Level: g.Level, Human: g.Human, Flying: g.Flying, Over: g.over(), Winner: g.winner, End: g.end,
		CanUndo: len(g.Plies) > 0}
	// The last placement or move, and a take after it.
	for i := len(g.Plies) - 1; i >= 0; i-- {
		pl := g.Plies[i]
		if pl[0] == -2 {
			if i == len(g.Plies)-1 {
				v.Taken = pl[1]
			}
			continue
		}
		v.Last = []int{pl[0], pl[1]}
		if m := p.millAt(pl[1]); m != nil && p.b[pl[1]] != 0 && i >= len(g.Plies)-2 {
			v.Mill = m
		}
		break
	}
	if g.hint[1] >= 0 || g.hint[2] >= 0 {
		v.Hint = g.hint[:]
	}
	if !v.Over {
		switch {
		case p.take:
			v.Phase, v.Takes = "take", p.takeable()
		case p.hand[p.turn] > 0:
			v.Phase = "place"
		case p.flying(p.turn):
			v.Phase = "fly"
		default:
			v.Phase = "move"
		}
		if !p.take {
			v.Steps = p.steps()
		}
	}
	v.Status = g.status()
	return v
}

func (g *state) name(s int8) string {
	if g.Mode == "tablet" {
		if int(s) == g.Human {
			return "You"
		}
		return "The tablet"
	}
	return [3]string{"", "Black", "White"}[s]
}

func (g *state) status() string {
	p := &g.p
	switch g.end {
	case "pieces":
		return g.won() + ": " + g.loserName() + " two pieces left."
	case "blocked":
		return g.won() + ": " + g.loserName() + " no move left."
	case "repeat":
		return "Draw: the same position came three times."
	case "quiet":
		return "Draw: 50 moves each without a take."
	}
	if g.Mode == "tablet" && !g.humanToMove() {
		return "The tablet thinks."
	}
	who := g.name(p.turn)
	verb := map[bool]string{true: ": ", false: " to move: "}[g.Mode == "tablet"]
	if g.Mode == "tablet" {
		who = "Your turn"
	}
	switch {
	case p.take:
		return who + verb + "a mill! Take a piece of the other side."
	case p.hand[p.turn] > 0:
		return who + verb + "place a piece (" + itoa(int(p.hand[p.turn])) + " left)."
	case p.flying(p.turn):
		return who + verb + "three pieces left, they may jump to any free point."
	}
	return who + verb + "move a piece along a line."
}

func (g *state) won() string {
	if g.Mode == "tablet" {
		if int(g.winner) == g.Human {
			return "You win"
		}
		return "The tablet wins"
	}
	return g.name(g.winner) + " wins"
}

func (g *state) loserName() string {
	l := 3 - g.winner
	if g.Mode == "tablet" {
		if int(l) == g.Human {
			return "you have"
		}
		return "the tablet has"
	}
	return g.name(l) + " has"
}

func itoa(n int) string {
	if n >= 10 {
		return itoa(n/10) + string(rune('0'+n%10))
	}
	return string(rune('0' + n))
}
