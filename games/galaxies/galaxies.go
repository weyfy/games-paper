// Package galaxies is the galaxies puzzle: a grid with dots. The player draws walls along the cell sides so that
// the grid falls into galaxies: every galaxy holds one dot and looks the same after a half turn round it.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a set of dots only when the
// solver (solver.go) gives every cell its dot with sure steps. The level is the score of the steps it needs.
//
// Rules source: the traditional galaxies puzzle (also printed as "spiral galaxies"), in many puzzle collections.
package galaxies

import (
	"encoding/json"
	"hash/fnv"
	"math/rand/v2"
	"strconv"
	"time"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "galaxies", Title: "Galaxies", Blurb: "Draw walls so each galaxy holds one dot and turns round it.", New: newGame, Load: load}
}

var sizes = map[int]bool{7: true, 10: true}

var levels = map[string]bool{"easy": true, "hard": true}

// cut: the score from which a puzzle is hard, about the middle of the scores the generator gives (measured over
// 200 boards a size).
var cut = map[int]int{7: 10, 10: 33}

// band: the lowest and the highest score of a level on an n x n board.
func band(n int, level string) [2]int {
	if level == "easy" {
		return [2]int{0, cut[n] - 1}
	}
	return [2]int{cut[n], 1 << 20}
}

const maxUndo = 2000

// maxCount: the most hints or mistakes a save may hold; the counters stop there, so the own save always loads.
const maxCount = 1_000_000

var now = time.Now

type state struct {
	Size     int     `json:"size"`
	Level    string  `json:"level"`
	Day      string  `json:"day,omitempty"` // today's puzzle: its date
	Dots     []int   `json:"dots"`          // places on the half grid (solver.go), in order
	Walls    []int8  `json:"walls"`         // per cell side inside the board (wall numbers below): 1 a wall
	Undo     [][]int `json:"undo"`          // per move the walls it turned over
	Mistakes int     `json:"mistakes"`
	Hints    int     `json:"hints"`
	p        *puzzle
	owner    []int
	steps    []Step
	hint     int // the cell of the last hint plus one, until the next move
	why      string
}

// Walls: the side right of cell (r, c) is r*(n-1)+c; the side below it is n*(n-1)+r*n+c.
func wallCount(n int) int { return 2 * n * (n - 1) }

// cells gives the two cells a wall lies between.
func cells(n, k int) (int, int) {
	if k < n*(n-1) {
		r, c := k/(n-1), k%(n-1)
		return r*n + c, r*n + c + 1
	}
	k -= n * (n - 1)
	return k, k + n
}

// wallOf gives the wall between two cells side by side.
func wallOf(n, a, b int) int {
	if a > b {
		a, b = b, a
	}
	if b == a+1 {
		return a/n*(n-1) + a%n
	}
	return n*(n-1) + a
}

type opts struct {
	Size  int    `json:"size"`
	Level string `json:"level"`
	Today bool   `json:"today"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Size: 7, Level: "easy"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if !sizes[o.Size] {
		return nil, kit.Errorf("the size is 7 or 10")
	}
	if !levels[o.Level] {
		return nil, kit.Errorf("unknown level")
	}
	g := &state{Size: o.Size, Level: o.Level, Undo: [][]int{}}
	if o.Today {
		g.Day = now().Format("2006-01-02")
		rnd = daySource(g.Day, o.Size, o.Level)
	}
	var err error
	if g.p, _, err = Generate(rnd, o.Size, o.Level); err != nil {
		return nil, err
	}
	g.Dots = g.p.dots
	g.Walls = make([]int8, wallCount(o.Size))
	if err := g.solve(); err != nil {
		return nil, err
	}
	return g, nil
}

// daySource: the same puzzle on every tablet on one date, from the date alone.
func daySource(day string, size int, level string) *rand.Rand {
	h := fnv.New64a()
	h.Write([]byte("galaxies " + day + " " + strconv.Itoa(size) + " " + level))
	a := h.Sum64()
	h.Write([]byte("again"))
	return kit.Rand(a, h.Sum64())
}

func (g *state) solve() error {
	owner, steps, _, ok := Solve(g.p)
	if !ok {
		return kit.Errorf("the puzzle has no single answer")
	}
	g.owner, g.steps = owner, steps
	return nil
}

// blocked: the wall would cut through a dot (both its cells touch one dot).
func (g *state) blocked(k int) bool {
	a, b := cells(g.Size, k)
	for d := range g.Dots {
		in := 0
		for _, i := range g.p.core(d) {
			if i == a || i == b {
				in++
			}
		}
		if in == 2 {
			return true
		}
	}
	return false
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if !sizes[g.Size] || !levels[g.Level] {
		return nil, kit.Errorf("bad size or level")
	}
	if g.Day != "" {
		if _, err := time.Parse("2006-01-02", g.Day); err != nil {
			return nil, kit.Errorf("bad day")
		}
	}
	n := g.Size
	w := 2*n + 1
	if len(g.Dots) < 1 || len(g.Dots) > maxDots || len(g.Walls) != wallCount(n) || len(g.Undo) > maxUndo ||
		g.Mistakes < 0 || g.Mistakes > maxCount || g.Hints < 0 || g.Hints > maxCount {
		return nil, kit.Errorf("bad file")
	}
	for k, d := range g.Dots {
		y, x := d/w, d%w
		if d < 0 || y < 1 || y > 2*n-1 || x < 1 || x > 2*n-1 || (k > 0 && d <= g.Dots[k-1]) {
			return nil, kit.Errorf("bad dot")
		}
	}
	g.p = &puzzle{n: n, dots: g.Dots}
	for k, v := range g.Walls {
		if v < 0 || v > 1 || (v == 1 && g.blocked(k)) {
			return nil, kit.Errorf("bad wall")
		}
	}
	for _, u := range g.Undo {
		if len(u) < 1 || len(u) > 4 {
			return nil, kit.Errorf("bad step")
		}
		for _, k := range u {
			if k < 0 || k >= len(g.Walls) || g.blocked(k) {
				return nil, kit.Errorf("bad step")
			}
		}
	}
	if err := g.solve(); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// right: wall k of the answer.
func (g *state) right(k int) int8 {
	a, b := cells(g.Size, k)
	if g.owner[a] != g.owner[b] {
		return 1
	}
	return 0
}

// Solved: the walls are those of the answer.
func (g *state) Solved() bool {
	for k, v := range g.Walls {
		if v != g.right(k) {
			return false
		}
	}
	return true
}

// Act applies one action. A refused action changes nothing: the mark of the last hint stays.
func (g *state) Act(raw json.RawMessage) error {
	hint, why := g.hint, g.why
	err := g.act(raw)
	if err != nil {
		g.hint, g.why = hint, why
	}
	return err
}

func (g *state) act(raw json.RawMessage) error {
	var a struct {
		Wall *int `json:"wall"` // draw this wall, or take it away
		Undo bool `json:"undo"`
		Hint bool `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Undo:
		if len(g.Undo) == 0 {
			return kit.Errorf("nothing to undo")
		}
		for _, k := range g.Undo[len(g.Undo)-1] {
			g.Walls[k] ^= 1
		}
		g.Undo = g.Undo[:len(g.Undo)-1]
	case a.Hint:
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		i, flip, why := g.nextHint()
		g.flip(flip)
		g.Hints = min(g.Hints+1, maxCount)
		g.hint, g.why = i+1, why
		return nil
	case a.Wall != nil:
		k := *a.Wall
		if k < 0 || k >= len(g.Walls) {
			return kit.Errorf("no such wall")
		}
		if g.blocked(k) {
			return kit.Errorf("a wall never cuts through a dot")
		}
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		if g.Walls[k] == 0 && g.right(k) == 0 {
			g.Mistakes = min(g.Mistakes+1, maxCount) // a wall the answer does not have
		}
		g.flip([]int{k})
	default:
		return kit.Errorf("unknown action")
	}
	g.hint, g.why = 0, ""
	return nil
}

func (g *state) flip(ks []int) {
	for _, k := range ks {
		g.Walls[k] ^= 1
	}
	g.Undo = append(g.Undo, ks)
	if len(g.Undo) > maxUndo {
		g.Undo = g.Undo[1:]
	}
}

// sides: the walls round cell i.
func sides(n, i int) []int {
	var out []int
	orth(n, i, func(j int) { out = append(out, wallOf(n, i, j)) })
	return out
}

// nextHint: a wrong wall first (it goes); else the first step of the solver whose cell does not show its walls
// yet: its walls as in the answer.
func (g *state) nextHint() (cell int, flip []int, why string) {
	for k, v := range g.Walls {
		if v == 1 && g.right(k) == 0 {
			a, _ := cells(g.Size, k)
			return a, []int{k}, "This wall does not fit the answer, so it goes."
		}
	}
	for _, s := range g.steps {
		var ks []int
		for _, k := range sides(g.Size, s.I) {
			if g.Walls[k] != g.right(k) {
				ks = append(ks, k)
			}
		}
		if len(ks) > 0 {
			return s.I, ks, reasons[s.Why]
		}
	}
	// Every cell is a step, so a missing wall is round one of them. Not reached.
	for k, v := range g.Walls {
		if v != g.right(k) {
			a, _ := cells(g.Size, k)
			return a, []int{k}, "This wall is part of the answer."
		}
	}
	return 0, nil, ""
}

type dotView struct {
	Y    int  `json:"y"` // on the half grid: 1 is the middle of the first row
	X    int  `json:"x"`
	Done bool `json:"done"`
}

type view struct {
	Size     int       `json:"size"`
	Level    string    `json:"level"`
	Day      string    `json:"day"`
	Dots     []dotView `json:"dots"`
	Walls    []int8    `json:"walls"`
	Fill     []bool    `json:"fill"` // the cell lies in a finished galaxy
	Done     int       `json:"done"` // finished galaxies
	Solved   bool      `json:"solved"`
	CanUndo  bool      `json:"canUndo"`
	Mistakes int       `json:"mistakes"` // walls the answer does not have, and hints: the record counts them
	Hints    int       `json:"hints"`
	Status   string    `json:"status"`
	Hint     int       `json:"hint"` // the cell of the last hint, or -1
	Why      string    `json:"why"`  // the reason of the last hint
}

// finished: the dots whose galaxy is closed by walls, holds no other dot and no wall inside, and turns round its dot.
func (g *state) finished() []bool {
	n := g.Size
	region := make([]int, n*n)
	for i := range region {
		region[i] = -1
	}
	var parts [][]int
	for s := 0; s < n*n; s++ {
		if region[s] >= 0 {
			continue
		}
		id := len(parts)
		region[s] = id
		part := []int{s}
		for k := 0; k < len(part); k++ {
			orth(n, part[k], func(j int) {
				if region[j] < 0 && g.Walls[wallOf(n, part[k], j)] == 0 {
					region[j] = id
					part = append(part, j)
				}
			})
		}
		parts = append(parts, part)
	}
	// The dots in each part: a dot belongs where all its cells are, else to no part.
	inPart := make([][]int, len(parts))
	for d := range g.Dots {
		core := g.p.core(d)
		r := region[core[0]]
		for _, i := range core {
			if region[i] != r {
				r = -1
			}
		}
		if r >= 0 {
			inPart[r] = append(inPart[r], d)
		}
	}
	done := make([]bool, len(g.Dots))
	for r, part := range parts {
		if len(inPart[r]) != 1 {
			continue
		}
		d := inPart[r][0]
		ok := true
		for _, i := range part {
			m := g.p.mirror(i, d)
			ok = ok && m >= 0 && region[m] == r
			orth(n, i, func(j int) { ok = ok && (region[j] != r || g.Walls[wallOf(n, i, j)] == 0) })
		}
		// A dot whose cells are split by a wall is in no part; one part with two such dots is not done either.
		for dd := range g.Dots {
			if dd != d {
				for _, i := range g.p.core(dd) {
					ok = ok && region[i] != r
				}
			}
		}
		done[d] = ok
	}
	return done
}

func (g *state) View() any {
	n := g.Size
	v := view{Size: n, Level: g.Level, Day: g.Day, Dots: make([]dotView, len(g.Dots)),
		Walls: append([]int8(nil), g.Walls...), Fill: make([]bool, n*n), Solved: g.Solved(), CanUndo: len(g.Undo) > 0,
		Mistakes: g.Mistakes + g.Hints, Hints: g.Hints, Hint: g.hint - 1, Why: g.why}
	done := g.finished()
	w := 2*n + 1
	for d, place := range g.Dots {
		v.Dots[d] = dotView{Y: place / w, X: place % w, Done: done[d]}
		if done[d] {
			v.Done++
		}
	}
	// Fill: the cells of each finished galaxy, found from its dot through cells without a wall between.
	for d := range g.Dots {
		if !done[d] {
			continue
		}
		core := g.p.core(d)
		for _, i := range core {
			v.Fill[i] = true
		}
		for k := 0; k < len(core); k++ {
			orth(n, core[k], func(j int) {
				if !v.Fill[j] && g.Walls[wallOf(n, core[k], j)] == 0 {
					v.Fill[j] = true
					core = append(core, j)
				}
			})
		}
	}
	if v.Solved {
		v.Status = "Solved."
	} else {
		v.Status = strconv.Itoa(v.Done) + " of " + strconv.Itoa(len(g.Dots)) + " galaxies done."
	}
	return v
}
