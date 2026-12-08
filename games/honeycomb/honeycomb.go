// Package honeycomb is the connection game of 1942 on a rhombus of six-sided cells. Two players place stones in
// turn; the first joins the top and bottom edges with a chain of own stones, the second the left and right edges.
// After the first stone the second player may swap: take that stone over as their own (mirrored across the long
// diagonal) instead of placing one. The board never fills without a winner. Rules: docs/board-rules.md.
// The tablet plays random games to the end from the position (playouts) under a fixed count, and keeps for each
// free cell how often the games where it held that cell were won (own code).
package honeycomb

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
	return duo.Def(kit.Def{ID: "honeycomb", Title: "Honeycomb", Blurb: "Connect your two edges with a chain of cells.",
		New: newGame, Load: load}, link)
}

const (
	levels = 4
	swap   = -1 // the swap in the plies
)

var boards = map[int]*points.Board{7: points.Hex(7), 9: points.Hex(9), 11: points.Hex(11)}

// pos is a position. Sides: 1 joins top and bottom and starts, 2 joins left and right.
type pos struct {
	n    int
	b    []int8
	turn int8
	ply  int // stones placed or swapped so far
}

func newPos(n int) pos { return pos{n: n, b: make([]int8, n*n), turn: 1} }

func (p *pos) clone() pos {
	q := *p
	q.b = append([]int8(nil), p.b...)
	return q
}

func (p *pos) canSwap() bool { return p.ply == 1 }

func (p *pos) place(i int) {
	p.b[i] = p.turn
	p.turn = 3 - p.turn
	p.ply++
}

// doSwap: the first stone becomes the second player's, mirrored (column and row trade places); side 1 moves on.
func (p *pos) doSwap() {
	for i, s := range p.b {
		if s == 1 {
			p.b[i] = 0
			c, r := i%p.n, i/p.n
			p.b[c*p.n+r] = 2
			break
		}
	}
	p.turn = 1
	p.ply++
}

// joined tells whether side s joins its two edges; when path is not nil it gets one chain that does.
func (p *pos) joined(s int8, path *[]int) bool {
	n := p.n
	bd := boards[n]
	from := make([]int, n*n)
	for i := range from {
		from[i] = -2
	}
	queue := make([]int, 0, n*n)
	for k := 0; k < n; k++ {
		i := k // the top row for side 1
		if s == 2 {
			i = k * n // the left column for side 2
		}
		if p.b[i] == s {
			from[i] = -1
			queue = append(queue, i)
		}
	}
	for h := 0; h < len(queue); h++ {
		i := queue[h]
		c, r := i%n, i/n
		if (s == 1 && r == n-1) || (s == 2 && c == n-1) {
			if path != nil {
				for at := i; at >= 0; at = from[at] {
					*path = append(*path, at)
				}
			}
			return true
		}
		for _, j := range bd.Near(i) {
			if p.b[j] == s && from[j] == -2 {
				from[j] = i
				queue = append(queue, j)
			}
		}
	}
	return false
}

// ---- the game ----

type state struct {
	Mode  string `json:"mode"`  // "tablet" or "two"
	Level int    `json:"level"` // 1..4, only for "tablet"
	Human int    `json:"human"` // 1 or 2: the player's side against the tablet (1 starts)
	Size  int    `json:"size"`  // 7, 9 or 11
	Plies []int  `json:"plies"` // cells; -1 the swap
	p     pos
	win   int8
	path  []int
	hint  int // a cell, swap, or -2 for none
	rnd   *rand.Rand
}

const noHint = -2

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
		Human int    `json:"human"`
		Size  int    `json:"size"`
	}{Mode: "tablet", Level: 2, Human: 1, Size: 9}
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
		boards[g.Size] == nil {
		return kit.Errorf("bad settings")
	}
	return nil
}

func (g *state) reset() {
	g.p = newPos(g.Size)
	g.win, g.path, g.hint = 0, []int{}, noHint
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	if g.Plies == nil || len(g.Plies) > g.Size*g.Size+1 {
		return nil, kit.Errorf("bad file")
	}
	plies := g.Plies
	g.Plies = []int{}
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

func (g *state) over() bool { return g.win != 0 }

func (g *state) play(i int) error {
	p := &g.p
	switch {
	case g.over():
		return kit.Errorf("the game is over")
	case i == swap && !p.canSwap():
		return kit.Errorf("a swap is only allowed right after the first stone")
	case i == swap:
		p.doSwap()
	case i < 0 || i >= len(p.b):
		return kit.Errorf("not a cell of the board")
	case p.b[i] != 0:
		return kit.Errorf("that cell is taken")
	default:
		s := p.turn
		p.place(i)
		if p.joined(s, &g.path) {
			g.win = s
		}
	}
	g.Plies = append(g.Plies, i)
	g.hint = noHint
	return nil
}

func (g *state) humanToMove() bool { return g.Mode == "two" || int(g.p.turn) == g.Human }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Play *int `json:"play"`
		Swap bool `json:"swap"`
		Undo bool `json:"undo"`
		Hint bool `json:"hint"`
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
		g.hint, _ = bestMove(context.Background(), g.p, 0, kit.Rand(uint64(len(g.Plies)), 9))
		return nil
	case a.Swap && a.Play == nil:
		return g.play(swap)
	case a.Play != nil && !a.Swap:
		if *a.Play < 0 {
			return kit.Errorf("not a cell of the board")
		}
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
	plies := append([]int{}, g.Plies[:n]...)
	g.Plies = []int{}
	g.reset()
	for _, pl := range plies {
		g.play(pl)
	}
}

// pause: the shortest time before the tablet answers, so the player sees the own stone first.
var pause = 500 * time.Millisecond

// Think: the tablet's stone.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.humanToMove() {
		return nil
	}
	p, lv, seed, n := g.p.clone(), g.Level, g.rnd.Uint64(), len(g.Plies)
	return func(ctx context.Context) func() {
		start := time.Now()
		m, _ := bestMove(ctx, p, lv, kit.Rand(seed, 1))
		if m == noHint || ctx.Err() != nil {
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
			g.play(m)
		}
	}
}

// ---- the tablet ----

// Playouts: the count of random games one move may play, per level (0 is the hint). The count, not the clock,
// ends the work: the same position gives the same work on every tablet.
var Playouts = [levels + 1]int{8000, 60, 400, 3000, 20000}

// bestMove returns the tablet's cell (or swap) and the count of playouts it used; noHint when the game is over.
func bestMove(ctx context.Context, p pos, lv int, rnd *rand.Rand) (int, int) {
	n := p.n
	var free []int
	for i, s := range p.b {
		if s == 0 {
			free = append(free, i)
		}
	}
	if len(free) == 0 {
		return noHint, 0
	}
	me := p.turn
	if p.canSwap() {
		// Swap a first stone near the middle: it is worth more than any answer.
		for i, s := range p.b {
			if s == 1 {
				c, r := i%n, i/n
				if dist(c, r, n) <= n/3 {
					return swap, 0
				}
			}
		}
	}
	if p.ply == 0 {
		// The first stone: off the middle, so a swap does not pay well (a cell of the second column).
		edge := []int{1, n - 2}[rnd.IntN(2)]
		return (1+rnd.IntN(n-2))*n + edge, 0
	}
	// A win in one, then a block of the other side's win in one.
	for _, s := range []int8{me, 3 - me} {
		for _, i := range free {
			p.b[i] = s
			won := p.joined(s, nil)
			p.b[i] = 0
			if won {
				return i, 0
			}
		}
	}
	// Playouts: fill the free cells at random, the sides in turn; count for each free cell the games won when the
	// tablet's side held it.
	wins := make([]int, n*n)
	held := make([]int, n*n)
	fill := append([]int(nil), free...)
	q := p.clone()
	count := Playouts[lv]
	for k := 0; k < count; k++ {
		if k&63 == 63 && ctx.Err() != nil {
			break
		}
		rnd.Shuffle(len(fill), func(a, b int) { fill[a], fill[b] = fill[b], fill[a] })
		s := me
		for _, i := range fill {
			q.b[i] = s
			s = 3 - s
		}
		won := q.joined(me, nil)
		for _, i := range fill {
			if q.b[i] == me {
				held[i]++
				if won {
					wins[i]++
				}
			}
			q.b[i] = 0
		}
	}
	best, score := free[0], -1.0
	for _, i := range free {
		if held[i] == 0 {
			continue
		}
		// A little noise breaks ties.
		sc := float64(wins[i])/float64(held[i]) + rnd.Float64()*1e-6
		if sc > score {
			best, score = i, sc
		}
	}
	return best, count
}

// dist is the cell's distance in steps from the middle cell.
func dist(c, r, n int) int {
	dc, dr := c-n/2, r-n/2
	return (abs(dc) + abs(dr) + abs(dc+dr)) / 2
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// ---- the view ----

type view struct {
	Size    int    `json:"size"`
	Cells   []int8 `json:"cells"`
	Turn    int8   `json:"turn"`
	CanSwap bool   `json:"canSwap"`
	Swapped bool   `json:"swapped"` // the second player took the first stone over
	Last    int    `json:"last"`    // the last stone's cell, -1 none
	Path    []int  `json:"path"`    // the winning chain at the end
	Hint    int    `json:"hint"`    // a cell, -1 swap, -2 none
	Mode    string `json:"mode"`
	Level   int    `json:"level"`
	Human   int    `json:"human"`
	Over    bool   `json:"over"`
	Winner  int8   `json:"winner"`
	CanUndo bool   `json:"canUndo"`
	Status  string `json:"status"`
}

func (g *state) View() any {
	p := &g.p
	v := view{Size: g.Size, Cells: append([]int8{}, p.b...), Turn: p.turn, CanSwap: p.canSwap() && !g.over(),
		Last: -1, Path: append([]int{}, g.path...), Hint: g.hint, Mode: g.Mode, Level: g.Level, Human: g.Human,
		Over: g.over(), Winner: g.win, CanUndo: len(g.Plies) > 0}
	if n := len(g.Plies); n > 0 {
		v.Last = g.Plies[n-1]
		if v.Last == swap {
			for i, s := range p.b {
				if s == 2 {
					v.Last = i
				}
			}
		}
	}
	v.Swapped = len(g.Plies) > 1 && g.Plies[1] == swap
	v.Status = g.status()
	return v
}

var edges = [3]string{"", "top and bottom", "left and right"}

func (g *state) status() string {
	p := &g.p
	if g.over() {
		if g.Mode == "tablet" {
			if int(g.win) == g.Human {
				return "You win: your chain connects " + edges[g.win] + "."
			}
			return "The tablet wins: its chain connects " + edges[g.win] + "."
		}
		return [3]string{"", "{1}", "{2}"}[g.win] + " wins: the chain connects " + edges[g.win] + "."
	}
	if g.Mode == "tablet" && !g.humanToMove() {
		return "The tablet thinks."
	}
	who := "Your turn: connect " + edges[p.turn]
	if g.Mode == "two" {
		who = [3]string{"", "{1}", "{2}"}[p.turn] + " to move: connect " + edges[p.turn]
	}
	if p.canSwap() {
		return who + ". Place a stone, or swap: take the first stone over."
	}
	return who + "."
}
