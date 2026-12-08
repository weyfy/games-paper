// Package pipes is the pipes puzzle: a grid of pipe pieces, each turned at random. A tap turns one piece a quarter
// clockwise. The goal is one net that joins every cell, with no loop and no pipe that ends in the open. The water
// comes from the source in the middle; a piece joined to it shows that by colour and by weight.
//
// Every puzzle has exactly one answer, and logic alone finds it: the generator keeps a net only when the solver
// (solver.go) fixes every piece with sure steps. The level is the score of the steps the solver needs.
//
// Rules source: the traditional pipe-turning puzzle (also printed as "net"), in many puzzle collections.
package pipes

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
	return kit.Def{ID: "pipes", Title: "Pipes", Blurb: "Turn the pieces until one net reaches every cell.", New: newGame, Load: load}
}

var sizes = map[int]bool{5: true, 7: true, 9: true}

// The levels.
var levels = map[string]bool{"easy": true, "medium": true, "hard": true}

// band: the lowest and the highest score of a level on an n x n board (Solve gives the score). Easy needs the
// pieces beside a cell only; hard needs the most steps that look further, about one puzzle in four.
func band(n int, level string) [2]int {
	switch level {
	case "easy":
		return [2]int{0, 0}
	case "medium":
		return [2]int{1, n / 2}
	}
	return [2]int{n/2 + 1, 999}
}

const maxUndo = 2000

// maxCount: the most hints or mistakes a save may hold; the counters stop there, so the own save always loads.
const maxCount = 1_000_000

var now = time.Now

type step struct {
	I   int `json:"i"`
	Was int `json:"was"`
}

type state struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day,omitempty"` // today's puzzle: its date
	Masks    []int  `json:"masks"`         // per cell: the sides its pipes open to now (1 north, 2 east, 4 south, 8 west)
	Undo     []step `json:"undo"`
	Mistakes int    `json:"mistakes"`
	Hints    int    `json:"hints"`
	sol      []int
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
	o := opts{Size: 5, Level: "easy"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if !sizes[o.Size] {
		return nil, kit.Errorf("the size is 5, 7 or 9")
	}
	if !levels[o.Level] {
		return nil, kit.Errorf("unknown level")
	}
	g := &state{Size: o.Size, Level: o.Level, Undo: []step{}}
	if o.Today {
		g.Day = now().Format("2006-01-02")
		rnd = daySource(g.Day, o.Size, o.Level)
	}
	sol, err := Generate(rnd, o.Size, o.Level)
	if err != nil {
		return nil, err
	}
	if g.Masks, _, err = scramble(rnd, sol); err != nil {
		return nil, err
	}
	if err := g.solve(); err != nil {
		return nil, err
	}
	return g, nil
}

// daySource: the same puzzle on every tablet on one date, from the date alone.
func daySource(day string, size int, level string) *rand.Rand {
	h := fnv.New64a()
	h.Write([]byte("pipes " + day + " " + strconv.Itoa(size) + " " + level))
	a := h.Sum64()
	h.Write([]byte("again"))
	return kit.Rand(a, h.Sum64())
}

// source: the cell the water comes from, in the middle.
func source(n int) int { return n / 2 * (n + 1) }

func (g *state) solve() error {
	sol, steps, _, ok := Solve(g.Size, g.Masks)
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
	if !sizes[g.Size] || !levels[g.Level] {
		return nil, kit.Errorf("bad size or level")
	}
	if g.Day != "" {
		if _, err := time.Parse("2006-01-02", g.Day); err != nil {
			return nil, kit.Errorf("bad day")
		}
	}
	n := g.Size
	if len(g.Masks) != n*n || len(g.Undo) > maxUndo || g.Mistakes < 0 || g.Mistakes > maxCount || g.Hints < 0 || g.Hints > maxCount {
		return nil, kit.Errorf("bad file")
	}
	for _, m := range g.Masks {
		if m < 1 || m > 15 {
			return nil, kit.Errorf("bad piece")
		}
	}
	for _, s := range g.Undo {
		// An undo step gives a piece back a way it had: the same piece, turned.
		if s.I < 0 || s.I >= n*n || s.Was < 1 || s.Was > 15 || ways(s.Was) != ways(g.Masks[s.I]) {
			return nil, kit.Errorf("bad step")
		}
	}
	if err := g.solve(); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Solved: every piece faces the way of the answer.
func (g *state) Solved() bool {
	for i, m := range g.Masks {
		if m != g.sol[i] {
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
		Turn *int `json:"turn"` // turn this piece a quarter clockwise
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
		s := g.Undo[len(g.Undo)-1]
		g.Undo = g.Undo[:len(g.Undo)-1]
		g.Masks[s.I] = s.Was
	case a.Hint:
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		i, why := g.nextHint()
		g.set(i, g.sol[i])
		g.Hints = min(g.Hints+1, maxCount)
		g.hint, g.why = i+1, why
		return nil
	case a.Turn != nil:
		i := *a.Turn
		if i < 0 || i >= g.Size*g.Size {
			return kit.Errorf("no such piece")
		}
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		if ways(g.Masks[i]) == 1<<g.Masks[i] {
			return kit.Errorf("this piece looks the same every way")
		}
		m := turn(g.Masks[i])
		if g.Masks[i] == g.sol[i] && m != g.sol[i] {
			g.Mistakes = min(g.Mistakes+1, maxCount) // a piece that faced the right way does not any more
		}
		g.set(i, m)
	default:
		return kit.Errorf("unknown action")
	}
	g.hint, g.why = 0, ""
	return nil
}

func (g *state) set(i, m int) {
	g.Undo = append(g.Undo, step{I: i, Was: g.Masks[i]})
	if len(g.Undo) > maxUndo {
		g.Undo = g.Undo[1:]
	}
	g.Masks[i] = m
}

// nextHint: the first step of the solver whose piece does not face its way yet.
func (g *state) nextHint() (int, string) {
	for _, s := range g.steps {
		if g.Masks[s.I] != g.sol[s.I] {
			return s.I, reasons[s.Why]
		}
	}
	// The steps name every piece that has more than one way, so this is not reached.
	for i, m := range g.Masks {
		if m != g.sol[i] {
			return i, "This piece faces the other way in the answer."
		}
	}
	return 0, ""
}

type view struct {
	Size     int    `json:"size"`
	Level    string `json:"level"`
	Day      string `json:"day"`
	Cells    []int  `json:"cells"`  // the sides each piece opens to now
	Joined   []bool `json:"joined"` // the piece is joined to the source
	Source   int    `json:"source"`
	Count    int    `json:"count"` // pieces joined to the source
	Solved   bool   `json:"solved"`
	CanUndo  bool   `json:"canUndo"`
	Mistakes int    `json:"mistakes"` // turns that took a right piece off its way, and hints: the record counts them
	Hints    int    `json:"hints"`
	Status   string `json:"status"`
	Hint     int    `json:"hint"` // the cell of the last hint, or -1
	Why      string `json:"why"`  // the reason of the last hint
}

func (g *state) View() any {
	n := g.Size
	v := view{Size: n, Level: g.Level, Day: g.Day, Cells: append([]int(nil), g.Masks...), Joined: make([]bool, n*n),
		Source: source(n), Solved: g.Solved(), CanUndo: len(g.Undo) > 0, Mistakes: g.Mistakes + g.Hints,
		Hints: g.Hints, Hint: g.hint - 1, Why: g.why}
	for _, i := range joined(n, g.Masks, v.Source) {
		v.Joined[i] = true
		v.Count++
	}
	if v.Solved {
		v.Status = "Solved."
	} else {
		v.Status = strconv.Itoa(v.Count) + " of " + strconv.Itoa(n*n) + " pieces connected."
	}
	return v
}
