// Package dominosa is the dominosa puzzle: a grid of numbers hides one full set of dominoes, each once. The player
// marks pairs of neighbours until every number is in a domino and every domino of the set is there once.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a grid only when the solver
// (solver.go) lays every domino with sure steps. The level is the count of "what if" steps the solver needs.
//
// Rules source: the traditional dominosa puzzle (also printed as "hidden dominoes"), in many puzzle collections.
package dominosa

import (
	"encoding/json"
	"errors"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "dominosa", Title: "Dominosa", Blurb: "Find every domino of the set hidden in the numbers.", New: newGame, Load: load}
}

// The sets: double three, double four, double six.
var sets = map[int]bool{3: true, 4: true, 6: true}

// The levels: the fewest and the most what-if steps a puzzle needs.
var levels = map[string][2]int{"easy": {0, 0}, "hard": {1, 999}}

const maxUndo = 2000

// maxCount: the most hints or mistakes a save may hold; the counters stop there, so the own save always loads.
const maxCount = 1_000_000

var now = time.Now

type state struct {
	Set      int     `json:"set"`
	Level    string  `json:"level"`
	Day      string  `json:"day,omitempty"` // today's puzzle: its date
	Nums     []int   `json:"nums"`          // per cell, row by row
	Marks    []int8  `json:"marks"`         // per place (solver.go): 1 a domino the player marked
	Undo     [][]int `json:"undo"`          // per move the places it turned over
	Mistakes int     `json:"mistakes"`
	Hints    int     `json:"hints"`
	p        *puzzle
	sol      []bool
	steps    []Step
	hint     int // the cell of the last hint plus one, until the next move
	why      string
}

type opts struct {
	Set   int    `json:"set"`
	Level string `json:"level"`
	Today bool   `json:"today"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Set: 4, Level: "easy"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if !sets[o.Set] {
		return nil, kit.Errorf("the set is double three, four or six")
	}
	if _, ok := levels[o.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	g := &state{Set: o.Set, Level: o.Level, Undo: [][]int{}}
	if o.Today {
		g.Day = now().Format("2006-01-02")
		rnd = daySource(g.Day, o.Set, o.Level)
	}
	var err error
	if g.p, err = Generate(rnd, o.Set, o.Level); err != nil {
		return nil, err
	}
	g.Nums = g.p.nums
	g.Marks = make([]int8, g.p.places())
	if err := g.solve(); err != nil {
		return nil, err
	}
	return g, nil
}

// daySource: the same puzzle on every tablet on one date, from the date alone.
func daySource(day string, set int, level string) *rand.Rand {
	h := fnv.New64a()
	h.Write([]byte("dominosa " + day + " " + strconv.Itoa(set) + " " + level))
	a := h.Sum64()
	h.Write([]byte("again"))
	return kit.Rand(a, h.Sum64())
}

func (g *state) solve() error {
	sol, steps, _, ok := Solve(g.p)
	if !ok {
		return kit.Errorf("the puzzle has no single answer")
	}
	g.sol, g.steps = sol, steps
	return nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if _, lv := levels[g.Level]; !sets[g.Set] || !lv {
		return nil, kit.Errorf("bad set or level")
	}
	if g.Day != "" {
		if _, err := time.Parse("2006-01-02", g.Day); err != nil {
			return nil, kit.Errorf("bad day")
		}
	}
	g.p = newPuzzle(g.Set, g.Nums)
	if len(g.Nums) != g.p.rows*g.p.cols || len(g.Marks) != g.p.places() || len(g.Undo) > maxUndo ||
		g.Mistakes < 0 || g.Mistakes > maxCount || g.Hints < 0 || g.Hints > maxCount {
		return nil, kit.Errorf("bad file")
	}
	// The numbers are one full set: each number k+2 times.
	count := make([]int, g.Set+1)
	for _, x := range g.Nums {
		if x < 0 || x > g.Set {
			return nil, kit.Errorf("bad number")
		}
		count[x]++
	}
	for _, c := range count {
		if c != g.Set+2 {
			return nil, kit.Errorf("not one full set")
		}
	}
	// Marked dominoes never share a cell.
	for _, m := range g.Marks {
		if m < 0 || m > 1 {
			return nil, kit.Errorf("bad mark")
		}
	}
	if g.p.overlap(g.Marks) {
		return nil, kit.Errorf("two marks share a cell")
	}
	for _, u := range g.Undo {
		if len(u) < 1 || len(u) > 3 {
			return nil, kit.Errorf("bad step")
		}
		for _, q := range u {
			if q < 0 || q >= len(g.Marks) {
				return nil, kit.Errorf("bad step")
			}
		}
	}
	// Every undo step, played back from the newest, leads to marks that never share a cell: play only makes such
	// steps, so Undo never meets one that breaks the board.
	back := slices.Clone(g.Marks)
	for i := len(g.Undo) - 1; i >= 0; i-- {
		for _, q := range g.Undo[i] {
			back[q] ^= 1
		}
		if g.p.overlap(back) {
			return nil, kit.Errorf("bad step")
		}
	}
	if err := g.solve(); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Solved: the marks are the answer's dominoes.
func (g *state) Solved() bool {
	for q, m := range g.Marks {
		if (m == 1) != g.sol[q] {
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
		Pair *int `json:"pair"` // mark a domino on this place, or take it away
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
		m := slices.Clone(g.Marks)
		for _, q := range g.Undo[len(g.Undo)-1] {
			m[q] ^= 1
		}
		if g.p.overlap(m) {
			return kit.Errorf("this step does not fit the board") // only a broken save holds such a step
		}
		g.Marks = m
		g.Undo = g.Undo[:len(g.Undo)-1]
	case a.Hint:
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		q, why := g.nextHint()
		cell, _ := g.p.cells(q)
		g.toggle(q)
		g.Hints = min(g.Hints+1, maxCount)
		g.hint, g.why = cell+1, why
		return nil
	case a.Pair != nil:
		q := *a.Pair
		if q < 0 || q >= len(g.Marks) {
			return kit.Errorf("no such pair")
		}
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		if g.Marks[q] == 0 && !g.sol[q] {
			g.Mistakes = min(g.Mistakes+1, maxCount) // a domino the answer does not have
		}
		g.toggle(q)
	default:
		return kit.Errorf("unknown action")
	}
	g.hint, g.why = 0, ""
	return nil
}

// overlap: two marked dominoes share a cell.
func (p *puzzle) overlap(marks []int8) bool {
	used := make([]bool, p.rows*p.cols)
	for q, m := range marks {
		if m == 1 {
			a, b := p.cells(q)
			if used[a] || used[b] {
				return true
			}
			used[a], used[b] = true, true
		}
	}
	return false
}

// toggle marks a domino on place q, or takes it away. A new domino takes away the marks on its cells.
func (g *state) toggle(q int) {
	flip := []int{q}
	if g.Marks[q] == 0 {
		a, b := g.p.cells(q)
		for _, cell := range []int{a, b} {
			g.p.around(cell, func(x int) {
				if x != q && g.Marks[x] == 1 {
					flip = append(flip, x)
				}
			})
		}
	}
	for _, x := range flip {
		g.Marks[x] ^= 1
	}
	g.Undo = append(g.Undo, flip)
	if len(g.Undo) > maxUndo {
		g.Undo = g.Undo[1:]
	}
}

// nextHint: a wrong domino first (it goes); else the first step of the solver the board does not show yet.
func (g *state) nextHint() (int, string) {
	for q, m := range g.Marks {
		if m == 1 && !g.sol[q] {
			return q, "This domino does not fit the answer, so it goes."
		}
	}
	for _, s := range g.steps {
		if g.Marks[s.P] == 0 {
			return s.P, reasons[s.Why]
		}
	}
	// Every domino of the answer is a step. Not reached.
	for q, ok := range g.sol {
		if ok && g.Marks[q] == 0 {
			return q, "This domino is part of the answer."
		}
	}
	return 0, ""
}

type kindView struct {
	A     int `json:"a"`
	B     int `json:"b"`
	Count int `json:"count"` // how often the board shows it: 0, 1, or twice and more (a fault)
}

type view struct {
	Set      int        `json:"set"`
	Level    string     `json:"level"`
	Day      string     `json:"day"`
	Rows     int        `json:"rows"`
	Cols     int        `json:"cols"`
	Nums     []int      `json:"nums"`
	Marks    []int8     `json:"marks"` // per place
	Twice    []bool     `json:"twice"` // per place: its domino shows more than once
	Kinds    []kindView `json:"kinds"` // the set, 0-0 first
	Found    int        `json:"found"` // dominoes shown once
	Solved   bool       `json:"solved"`
	CanUndo  bool       `json:"canUndo"`
	Mistakes int        `json:"mistakes"` // dominoes the answer does not have, and hints: the record counts them
	Hints    int        `json:"hints"`
	Status   string     `json:"status"`
	Hint     int        `json:"hint"` // the cell of the last hint, or -1
	Why      string     `json:"why"`  // the reason of the last hint
}

func (g *state) View() any {
	p := g.p
	v := view{Set: g.Set, Level: g.Level, Day: g.Day, Rows: p.rows, Cols: p.cols, Nums: g.Nums,
		Marks: append([]int8(nil), g.Marks...), Twice: make([]bool, len(g.Marks)), Solved: g.Solved(),
		CanUndo: len(g.Undo) > 0, Mistakes: g.Mistakes + g.Hints, Hints: g.Hints, Hint: g.hint - 1, Why: g.why}
	for a := 0; a <= g.Set; a++ {
		for b := a; b <= g.Set; b++ {
			v.Kinds = append(v.Kinds, kindView{A: a, B: b})
		}
	}
	for q, m := range g.Marks {
		if m == 1 {
			v.Kinds[p.kindOf(q)].Count++
		}
	}
	for q, m := range g.Marks {
		v.Twice[q] = m == 1 && v.Kinds[p.kindOf(q)].Count > 1
	}
	twice := false
	for _, k := range v.Kinds {
		if k.Count == 1 {
			v.Found++
		}
		twice = twice || k.Count > 1
	}
	switch {
	case v.Solved:
		v.Status = "Solved."
	case twice:
		v.Status = "A domino is there twice."
	default:
		v.Status = strconv.Itoa(v.Found) + " of " + strconv.Itoa(len(v.Kinds)) + " dominoes found."
	}
	return v
}

// maxTries bounds the drafts a puzzle maker tries before it gives up. Over 2,000 seeds per kind and level the
// most any seed needed was 39 (set 3, hard); the bound stays more than 20 times above it (TRIES_MEASURE=1 in
// tries_test.go measures again). Tests set it lower.
var maxTries = 2_000

// errNoPuzzle: the maker reached maxTries. The page shows it, and New starts a fresh try.
var errNoPuzzle = errors.New("could not make a puzzle, try again")

// Generate makes a puzzle of the level: a random tiling of the board with the set laid on it in a random order
// and turn. Most such grids have more than one answer; then it swaps two dominoes of the tiling (one on a cell the
// solver left open) and keeps the swap unless more cells stay open. It keeps the first grid the solver lays with
// the level's count of what-if steps.
func Generate(rnd *rand.Rand, k int, level string) (*puzzle, error) {
	p, _, err := generate(rnd, k, level)
	return p, err
}

// generate also says how many tilings it drafted.
func generate(rnd *rand.Rand, k int, level string) (*puzzle, int, error) {
	lv := levels[level]
	for tries := 1; tries <= maxTries; tries++ {
		p, mate := draft(rnd, k)
		open := openCells(p)
		for try := 0; try < 40*k; try++ {
			if len(open) == 0 {
				_, _, hard, ok := Solve(p)
				if ok && hard >= lv[0] && hard <= lv[1] {
					return p, tries, nil
				}
				break
			}
			a := open[rnd.IntN(len(open))]
			b := rnd.IntN(len(p.nums))
			x, y := mate[a], mate[b]
			was := append([]int(nil), p.nums...)
			// Domino a-x takes the numbers of b-y and the other way round, each in a random turn.
			p.nums[a], p.nums[x], p.nums[b], p.nums[y] = was[b], was[y], was[a], was[x]
			if rnd.IntN(2) == 0 {
				p.nums[a], p.nums[x] = p.nums[x], p.nums[a]
			}
			if next := openCells(p); len(next) <= len(open) {
				open = next
			} else {
				copy(p.nums, was)
			}
		}
	}
	return nil, maxTries, errNoPuzzle
}

// openCells: the cells the solver leaves without a domino.
func openCells(p *puzzle) []int {
	s := newSolver(p)
	s.solve()
	covered := make([]bool, len(p.nums))
	for q, l := range s.laid {
		if l {
			a, b := p.cells(q)
			covered[a], covered[b] = true, true
		}
	}
	var out []int
	for i, c := range covered {
		if !c {
			out = append(out, i)
		}
	}
	return out
}

// draft: a tiling made of straight rows of dominoes, mixed by many turns of two dominoes that fill a square, then
// the set on it. It gives the puzzle and the tiling (the other cell of each cell's domino).
func draft(rnd *rand.Rand, k int) (*puzzle, []int) {
	p := newPuzzle(k, nil)
	R, C := p.rows, p.cols
	mate := make([]int, R*C)
	for i := range mate {
		r, c := i/C, i%C
		if C%2 == 0 {
			mate[i] = i + 1 - 2*(c%2)
		} else {
			mate[i] = i + C - 2*C*(r%2)
		}
	}
	for t := 0; t < 60*R*C; t++ {
		r, c := rnd.IntN(R-1), rnd.IntN(C-1)
		a, b, x, y := r*C+c, r*C+c+1, (r+1)*C+c, (r+1)*C+c+1
		switch {
		case mate[a] == b && mate[x] == y: // two lying: stand them up
			mate[a], mate[x], mate[b], mate[y] = x, a, y, b
		case mate[a] == x && mate[b] == y: // two standing: lay them down
			mate[a], mate[b], mate[x], mate[y] = b, a, y, x
		}
	}
	var kindsOf [][2]int
	for a := 0; a <= k; a++ {
		for b := a; b <= k; b++ {
			kindsOf = append(kindsOf, [2]int{a, b})
		}
	}
	rnd.Shuffle(len(kindsOf), func(i, j int) { kindsOf[i], kindsOf[j] = kindsOf[j], kindsOf[i] })
	p.nums = make([]int, R*C)
	next := 0
	for i := range mate {
		if mate[i] < i {
			continue
		}
		d := kindsOf[next]
		next++
		if rnd.IntN(2) == 0 {
			d[0], d[1] = d[1], d[0]
		}
		p.nums[i], p.nums[mate[i]] = d[0], d[1]
	}
	return p, mate
}
