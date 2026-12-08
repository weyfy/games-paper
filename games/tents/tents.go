// Package tents is the tents puzzle: every tree gets one tent on a cell beside it, across or down. Tents never
// touch, not even corner to corner. The numbers beside the rows and columns say how many tents each holds.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a puzzle only when the solver
// (solver.go) fills every cell with sure steps. The level is the count of "what if" steps the solver needs.
//
// Rules source: the traditional tents and trees puzzle, as printed in many puzzle magazines.
package tents

import (
	"encoding/json"
	"errors"
	"hash/fnv"
	"math/rand/v2"
	"strconv"
	"time"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "tents", Title: "Tents", Blurb: "Pitch one tent beside each tree. Tents never touch.", New: newGame, Load: load}
}

// The sizes and how many tents each holds.
var sizeTents = map[int]int{6: 7, 8: 12, 10: 18}

// The levels: the fewest and the most what-if steps a puzzle needs.
var levels = map[string][2]int{"easy": {0, 0}, "medium": {1, 2}, "hard": {3, 99}}

const maxUndo = 2000

// maxCount: the most hints or mistakes a save may hold; the counters stop there, so the own save always loads.
const maxCount = 1_000_000

var now = time.Now

type step struct {
	I   int  `json:"i"`
	Was int8 `json:"was"`
}

type state struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day,omitempty"` // today's puzzle: its date
	Trees    []int  `json:"trees"`         // the cells with a tree, in order
	Rows     []int  `json:"rows"`
	Cols     []int  `json:"cols"`
	Marks    []int8 `json:"marks"` // per cell: 0 empty, 1 tent, 2 grass (a tree cell stays 0)
	Undo     []step `json:"undo"`
	Mistakes int    `json:"mistakes"`
	Hints    int    `json:"hints"`
	p        *puzzle
	sol      []int8
	steps    []Step
	hint     int // the cell of the last hint plus one, until the next move
	why      string
}

type opts struct {
	Size  int    `json:"size"`
	Level string `json:"level"`
	Today bool   `json:"today"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Size: 6, Level: "easy"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if _, ok := sizeTents[o.Size]; !ok {
		return nil, kit.Errorf("the size is 6, 8 or 10")
	}
	if _, ok := levels[o.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	g := &state{Size: o.Size, Level: o.Level, Undo: []step{}}
	if o.Today {
		g.Day = now().Format("2006-01-02")
		rnd = daySource(g.Day, o.Size, o.Level)
	}
	var err error
	if g.p, err = Generate(rnd, o.Size, o.Level); err != nil {
		return nil, err
	}
	g.fromPuzzle()
	g.Marks = make([]int8, o.Size*o.Size)
	if err := g.solve(); err != nil {
		return nil, err
	}
	return g, nil
}

// daySource: the same puzzle on every tablet on one date, from the date alone.
func daySource(day string, size int, level string) *rand.Rand {
	h := fnv.New64a()
	h.Write([]byte("tents " + day + " " + strconv.Itoa(size) + " " + level))
	a := h.Sum64()
	h.Write([]byte("again"))
	return kit.Rand(a, h.Sum64())
}

func (g *state) fromPuzzle() {
	g.Trees = []int{}
	for i, t := range g.p.trees {
		if t {
			g.Trees = append(g.Trees, i)
		}
	}
	g.Rows, g.Cols = g.p.rows, g.p.cols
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
	want, ok := sizeTents[g.Size]
	if _, lv := levels[g.Level]; !ok || !lv {
		return nil, kit.Errorf("bad size or level")
	}
	if g.Day != "" {
		if _, err := time.Parse("2006-01-02", g.Day); err != nil {
			return nil, kit.Errorf("bad day")
		}
	}
	n := g.Size
	if len(g.Trees) != want || len(g.Rows) != n || len(g.Cols) != n || len(g.Marks) != n*n || len(g.Undo) > maxUndo ||
		g.Mistakes < 0 || g.Mistakes > maxCount || g.Hints < 0 || g.Hints > maxCount {
		return nil, kit.Errorf("bad file")
	}
	g.p = &puzzle{n: n, trees: make([]bool, n*n), rows: g.Rows, cols: g.Cols}
	for k, t := range g.Trees {
		if t < 0 || t >= n*n || (k > 0 && t <= g.Trees[k-1]) {
			return nil, kit.Errorf("bad tree")
		}
		g.p.trees[t] = true
	}
	for k := 0; k < n; k++ {
		if g.Rows[k] < 0 || g.Rows[k] > n || g.Cols[k] < 0 || g.Cols[k] > n {
			return nil, kit.Errorf("bad count")
		}
	}
	for i, m := range g.Marks {
		if m < 0 || m > grass || (m != 0 && g.p.trees[i]) {
			return nil, kit.Errorf("bad mark")
		}
	}
	for _, s := range g.Undo {
		if s.I < 0 || s.I >= n*n || s.Was < 0 || s.Was > grass || g.p.trees[s.I] {
			return nil, kit.Errorf("bad step")
		}
	}
	if err := g.solve(); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Solved: every tent of the answer stands, and no other.
func (g *state) Solved() bool {
	for i, m := range g.Marks {
		if (m == tent) != (g.sol[i] == tent) {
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
		Tent  *int `json:"tent"`  // a tent, or take it away
		Grass *int `json:"grass"` // a grass mark, or take it away
		Undo  bool `json:"undo"`
		Hint  bool `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Undo:
		if len(g.Undo) == 0 {
			return kit.Errorf("nothing to undo")
		}
		s := g.Undo[len(g.Undo)-1]
		g.Undo = g.Undo[:len(g.Undo)-1]
		g.Marks[s.I] = s.Was
	case a.Hint:
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		i, v, why := g.nextHint()
		g.mark(i, v)
		g.Hints = min(g.Hints+1, maxCount)
		g.hint, g.why = i+1, why
		return nil
	case a.Tent != nil || a.Grass != nil:
		i, v := a.Tent, tent
		if i == nil {
			i, v = a.Grass, grass
		}
		if *i < 0 || *i >= g.Size*g.Size {
			return kit.Errorf("no such cell")
		}
		if g.p.trees[*i] {
			return kit.Errorf("a tree stands there")
		}
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		if g.Marks[*i] == v {
			v = 0
		}
		if v != 0 && v != g.sol[*i] {
			g.Mistakes = min(g.Mistakes+1, maxCount)
		}
		g.mark(*i, v)
	default:
		return kit.Errorf("unknown action")
	}
	g.hint, g.why = 0, ""
	return nil
}

func (g *state) mark(i int, v int8) {
	g.Undo = append(g.Undo, step{I: i, Was: g.Marks[i]})
	if len(g.Undo) > maxUndo {
		g.Undo = g.Undo[1:]
	}
	g.Marks[i] = v
}

// nextHint: a wrong mark first (it goes); else the first step of the solver that the board does not show yet.
func (g *state) nextHint() (int, int8, string) {
	for i, m := range g.Marks {
		if m != 0 && m != g.sol[i] {
			return i, 0, "This mark does not fit the answer, so it goes."
		}
	}
	for _, s := range g.steps {
		if g.Marks[s.I] != s.V && (s.V == tent || g.Marks[s.I] == 0) {
			return s.I, s.V, reasons[s.Why]
		}
	}
	// Every step shows: only tents can be missing, and the steps name them all. Not reached.
	for i, v := range g.sol {
		if v == tent && g.Marks[i] != tent {
			return i, tent, "Here stands a tent."
		}
	}
	return 0, 0, ""
}

type view struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day"`
	Cells    []int8 `json:"cells"` // 0 empty, 1 tent, 2 grass, 3 tree
	Rows     []int  `json:"rows"`
	Cols     []int  `json:"cols"`
	RowHave  []int  `json:"rowHave"`
	ColHave  []int  `json:"colHave"`
	Touch    []int  `json:"touch"` // tents that touch another tent
	Solved   bool   `json:"solved"`
	CanUndo  bool   `json:"canUndo"`
	Mistakes int    `json:"mistakes"` // wrong marks and hints: the record counts them
	Hints    int    `json:"hints"`
	Status   string `json:"status"`
	Hint     int    `json:"hint"` // the cell of the last hint, or -1
	Why      string `json:"why"`  // the reason of the last hint
}

func (g *state) View() any {
	n := g.Size
	v := view{Size: n, Level: g.Level, Day: g.Day, Cells: make([]int8, n*n), Rows: g.Rows, Cols: g.Cols,
		RowHave: make([]int, n), ColHave: make([]int, n), Touch: []int{}, Solved: g.Solved(), CanUndo: len(g.Undo) > 0,
		Mistakes: g.Mistakes + g.Hints, Hints: g.Hints, Hint: g.hint - 1, Why: g.why}
	tents := 0
	for i, m := range g.Marks {
		v.Cells[i] = m
		if g.p.trees[i] {
			v.Cells[i] = tree
		}
		if m == tent {
			tents++
			v.RowHave[i/n]++
			v.ColHave[i%n]++
			bad := false
			around(n, i, func(j int) { bad = bad || g.Marks[j] == tent })
			if bad {
				v.Touch = append(v.Touch, i)
			}
		}
	}
	switch {
	case v.Solved:
		v.Status = "Solved."
	case len(v.Touch) > 0:
		v.Status = "Two tents touch."
	default:
		v.Status = strconv.Itoa(tents) + " of " + strconv.Itoa(len(g.Trees)) + " tents."
	}
	return v
}

// maxTries bounds the drafts a puzzle maker tries before it gives up. Over 2,000 seeds per kind and level the
// most any seed needed was 2,278 (size 6, hard; mean 284); the bound stays more than 20 times above it (TRIES_MEASURE=1 in
// tries_test.go measures again). Tests set it lower.
var maxTries = 100_000

// errNoPuzzle: the maker reached maxTries. The page shows it, and New starts a fresh try.
var errNoPuzzle = errors.New("could not make a puzzle, try again")

// Generate makes a puzzle of the level: tents that do not touch, a tree beside each, and the counts; it keeps the
// first that the solver fills with the level's count of what-if steps.
func Generate(rnd *rand.Rand, n int, level string) (*puzzle, error) {
	p, _, err := generate(rnd, n, level)
	return p, err
}

// generate also says how many drafts it tried.
func generate(rnd *rand.Rand, n int, level string) (*puzzle, int, error) {
	lv := levels[level]
	for tries := 1; tries <= maxTries; tries++ {
		p, ok := draft(rnd, n, sizeTents[n])
		if !ok {
			continue
		}
		_, _, hard, ok := Solve(p)
		if ok && hard >= lv[0] && hard <= lv[1] {
			return p, tries, nil
		}
	}
	return nil, maxTries, errNoPuzzle
}

// draft places k tents at random where they touch no other, then a tree beside each on a free cell.
func draft(rnd *rand.Rand, n, k int) (*puzzle, bool) {
	isTent := make([]bool, n*n)
	var tents []int
	for _, i := range rnd.Perm(n * n) {
		free := true
		around(n, i, func(j int) { free = free && !isTent[j] })
		if free {
			isTent[i] = true
			tents = append(tents, i)
			if len(tents) == k {
				break
			}
		}
	}
	if len(tents) < k {
		return nil, false
	}
	p := &puzzle{n: n, trees: make([]bool, n*n), rows: make([]int, n), cols: make([]int, n)}
	for _, t := range tents {
		var spots []int
		orth(n, t, func(j int) {
			if !isTent[j] && !p.trees[j] {
				spots = append(spots, j)
			}
		})
		if len(spots) == 0 {
			return nil, false
		}
		p.trees[spots[rnd.IntN(len(spots))]] = true
		p.rows[t/n]++
		p.cols[t%n]++
	}
	return p, true
}
