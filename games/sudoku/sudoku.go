// Package sudoku is a 9 x 9 Sudoku with a generator. Every puzzle has exactly one solution: the generator
// removes a given only while the solver still finds one solution, and Load checks the same again.
package sudoku

import (
	"encoding/json"
	"math/bits"
	"math/rand/v2"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "sudoku", Title: "Sudoku", Blurb: "New puzzles at three levels, with notes.", New: newGame, Load: load}
}

// Givens per level: the generator stops at this count or when no further given can go.
var levelGivens = map[string]int{"easy": 38, "medium": 30, "hard": 24}

const maxUndo = 2000

type step struct {
	I    int    `json:"i"`
	Val  int8   `json:"val"`
	Note uint16 `json:"note"`
}

type state struct {
	Level   string     `json:"level"`
	Givens  [81]int8   `json:"givens"`
	Cells   [81]int8   `json:"cells"` // the player's numbers; 0 = empty
	Notes   [81]uint16 `json:"notes"` // bit n = note n (1..9)
	Undo    []step     `json:"undo"`
	Checked bool       `json:"checked"` // show wrong numbers until the next change
	Hints   int        `json:"hints,omitempty"`
	sol     [81]int8
	hint    int // the cell of the last hint plus one, until the next move
}

type opts struct {
	Level string `json:"level"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Level: "easy"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	n, ok := levelGivens[o.Level]
	if !ok {
		return nil, kit.Errorf("unknown level")
	}
	g := &state{Level: o.Level}
	g.Givens, g.sol = Generate(rnd, n)
	return g, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if _, ok := levelGivens[g.Level]; !ok {
		return nil, kit.Errorf("unknown level")
	}
	for i := 0; i < 81; i++ {
		if g.Givens[i] < 0 || g.Givens[i] > 9 || g.Cells[i] < 0 || g.Cells[i] > 9 || g.Notes[i]&^0x3fe != 0 {
			return nil, kit.Errorf("bad cell")
		}
		if g.Givens[i] != 0 && (g.Cells[i] != 0 || g.Notes[i] != 0) {
			return nil, kit.Errorf("a given cell holds a number")
		}
	}
	if len(g.Undo) > maxUndo {
		return nil, kit.Errorf("too many steps")
	}
	for _, s := range g.Undo {
		if s.I < 0 || s.I > 80 || s.Val < 0 || s.Val > 9 || s.Note&^0x3fe != 0 {
			return nil, kit.Errorf("bad step")
		}
	}
	sol, n := Solve(g.Givens, 2)
	if n != 1 {
		return nil, kit.Errorf("the puzzle has no single solution")
	}
	g.sol = sol
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type action struct {
	Set   *struct{ I, N int } `json:"set"`  // N 0 erases
	Note  *struct{ I, N int } `json:"note"` // toggles note N
	Undo  bool                `json:"undo"`
	Check bool                `json:"check"`
	Hint  *int                `json:"hint"` // a cell, or -1: the tablet picks one
}

// Act applies one action. A refused action changes nothing: the mark of the last hint stays.
func (g *state) Act(raw json.RawMessage) error {
	hint := g.hint
	err := g.act(raw)
	if err != nil {
		g.hint = hint
	}
	return err
}

func (g *state) act(raw json.RawMessage) error {
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	g.hint = 0
	switch {
	case a.Hint != nil:
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		i := *a.Hint
		if i < -1 || i > 80 {
			return kit.Errorf("no such cell")
		}
		if i >= 0 && (g.Givens[i] != 0 || g.Cells[i] == g.sol[i]) {
			i = -1 // this cell is right already: help elsewhere
		}
		if i < 0 {
			i = g.hintCell()
		}
		g.Undo = append(g.Undo, step{i, g.Cells[i], g.Notes[i]})
		if len(g.Undo) > maxUndo {
			g.Undo = g.Undo[1:]
		}
		g.Cells[i] = g.sol[i]
		g.clearNotes(i, int(g.sol[i]))
		g.Hints++
		g.hint = i + 1
		g.Checked = false
	case a.Undo:
		if len(g.Undo) == 0 {
			return kit.Errorf("nothing to undo")
		}
		s := g.Undo[len(g.Undo)-1]
		g.Undo = g.Undo[:len(g.Undo)-1]
		g.Cells[s.I], g.Notes[s.I] = s.Val, s.Note
		g.Checked = false
	case a.Check:
		g.Checked = true
	case a.Set != nil || a.Note != nil:
		p := a.Set
		if p == nil {
			p = a.Note
		}
		if p.I < 0 || p.I > 80 || p.N < 0 || p.N > 9 {
			return kit.Errorf("no such cell or number")
		}
		if g.Givens[p.I] != 0 {
			return kit.Errorf("that number is given")
		}
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		old := step{p.I, g.Cells[p.I], g.Notes[p.I]}
		if a.Set != nil {
			g.Cells[p.I] = int8(p.N)
			if p.N != 0 {
				g.clearNotes(p.I, p.N)
			} else {
				g.Notes[p.I] = 0
			}
		} else {
			if p.N == 0 || g.Cells[p.I] != 0 {
				return kit.Errorf("notes go in empty cells")
			}
			g.Notes[p.I] ^= 1 << p.N
		}
		g.Undo = append(g.Undo, old)
		if len(g.Undo) > maxUndo {
			g.Undo = g.Undo[1:]
		}
		g.Checked = false
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// hintCell: a wrong number first; else the empty cell with the fewest candidates, the next step a person
// would find.
func (g *state) hintCell() int {
	best, bestN := -1, 10
	for i := 0; i < 81; i++ {
		if g.Givens[i] != 0 {
			continue
		}
		if g.Cells[i] != 0 {
			if g.Cells[i] != g.sol[i] {
				return i
			}
			continue
		}
		var used uint16
		for j := 0; j < 81; j++ {
			if peers(i, j) {
				used |= 1 << g.value(j)
			}
		}
		if n := bits.OnesCount16(0x3fe &^ used); n < bestN {
			best, bestN = i, n
		}
	}
	return best
}

// clearNotes removes note n from cell i (it now holds n) and from its row, column and box. The undo step
// restores only cell i: the notes of the other cells stay cleared.
func (g *state) clearNotes(i, n int) {
	g.Notes[i] = 0
	for j := 0; j < 81; j++ {
		if peers(i, j) {
			g.Notes[j] &^= 1 << n
		}
	}
}

func peers(i, j int) bool {
	return i != j && (i/9 == j/9 || i%9 == j%9 || box(i) == box(j))
}

func box(i int) int { return (i/27)*3 + (i%9)/3 }

func (g *state) value(i int) int8 {
	if g.Givens[i] != 0 {
		return g.Givens[i]
	}
	return g.Cells[i]
}

// Solved: every cell holds the solution's number.
func (g *state) Solved() bool {
	for i := 0; i < 81; i++ {
		if g.value(i) != g.sol[i] {
			return false
		}
	}
	return true
}

type view struct {
	Level    string     `json:"level"`
	Givens   [81]int8   `json:"givens"`
	Cells    [81]int8   `json:"cells"`
	Notes    [81]uint16 `json:"notes"`
	Clash    []int      `json:"clash"` // cells whose number repeats in a row, column or box
	Wrong    []int      `json:"wrong"` // after Check: cells that differ from the solution
	Solved   bool       `json:"solved"`
	Left     int        `json:"left"`
	CanUndo  bool       `json:"canUndo"`
	Status   string     `json:"status"`
	Checked  bool       `json:"checked"`
	Complete []int      `json:"complete"` // numbers placed nine times
	Mistakes []int      `json:"mistakes"` // the player's numbers that differ from the solution, always
	Hint     int        `json:"hint"`     // the cell of the last hint, or -1
	Hints    int        `json:"hints"`
}

func (g *state) View() any {
	v := view{Level: g.Level, Givens: g.Givens, Cells: g.Cells, Notes: g.Notes, Clash: []int{}, Wrong: []int{},
		Solved: g.Solved(), CanUndo: len(g.Undo) > 0, Checked: g.Checked, Complete: []int{},
		Mistakes: []int{}, Hint: g.hint - 1, Hints: g.Hints}
	var count [10]int
	for i := 0; i < 81; i++ {
		x := g.value(i)
		count[x]++
		if x == 0 {
			v.Left++
			continue
		}
		for j := 0; j < 81; j++ {
			if peers(i, j) && g.value(j) == x {
				v.Clash = append(v.Clash, i)
				break
			}
		}
		if g.Givens[i] == 0 && x != g.sol[i] {
			v.Mistakes = append(v.Mistakes, i)
			if g.Checked {
				v.Wrong = append(v.Wrong, i)
			}
		}
	}
	for n := 1; n <= 9; n++ {
		if count[n] >= 9 {
			v.Complete = append(v.Complete, n)
		}
	}
	switch {
	case v.Solved:
		v.Status = "Solved."
	case g.Checked && len(v.Wrong) == 0:
		v.Status = "No wrong numbers so far."
	case g.Checked:
		v.Status = "Wrong numbers are crossed out."
	default:
		v.Status = map[string]string{"easy": "Easy", "medium": "Medium", "hard": "Hard"}[g.Level] + ". " + itoa(v.Left) + " cells to fill."
	}
	return v
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// Solve counts solutions up to limit and returns the first one found.
func Solve(grid [81]int8, limit int) ([81]int8, int) {
	var rows, cols, boxes [9]uint16
	for i, x := range grid {
		if x == 0 {
			continue
		}
		bit := uint16(1) << x
		if rows[i/9]&bit != 0 || cols[i%9]&bit != 0 || boxes[box(i)]&bit != 0 {
			return grid, 0
		}
		rows[i/9] |= bit
		cols[i%9] |= bit
		boxes[box(i)] |= bit
	}
	var first [81]int8
	count := 0
	var rec func() bool
	rec = func() bool {
		// The empty cell with the fewest candidates.
		best, bestFree := -1, uint16(0)
		bestN := 10
		for i := 0; i < 81; i++ {
			if grid[i] != 0 {
				continue
			}
			free := 0x3fe &^ (rows[i/9] | cols[i%9] | boxes[box(i)])
			n := bits.OnesCount16(free)
			if n < bestN {
				best, bestFree, bestN = i, free, n
				if n <= 1 {
					break
				}
			}
		}
		if best < 0 {
			if count == 0 {
				first = grid
			}
			count++
			return count >= limit
		}
		for x := int8(1); x <= 9; x++ {
			bit := uint16(1) << x
			if bestFree&bit == 0 {
				continue
			}
			grid[best] = x
			rows[best/9] |= bit
			cols[best%9] |= bit
			boxes[box(best)] |= bit
			stop := rec()
			grid[best] = 0
			rows[best/9] &^= bit
			cols[best%9] &^= bit
			boxes[box(best)] &^= bit
			if stop {
				return true
			}
		}
		return false
	}
	rec()
	return first, count
}

// Generate makes a full random grid, then removes givens in random order while the solution stays single.
func Generate(rnd *rand.Rand, target int) (puzzle, sol [81]int8) {
	// A full grid: the first row shuffled, then the solver fills the rest; relabel and shuffle to vary it.
	var g [81]int8
	perm := rnd.Perm(9)
	for i := 0; i < 9; i++ {
		g[i] = int8(perm[i] + 1)
	}
	sol, _ = Solve(g, 1)
	sol = shuffle(rnd, sol)
	puzzle = sol
	order := rnd.Perm(81)
	givens := 81
	for _, i := range order {
		if givens <= target {
			break
		}
		x := puzzle[i]
		puzzle[i] = 0
		if _, n := Solve(puzzle, 2); n != 1 {
			puzzle[i] = x
			continue
		}
		givens--
	}
	return puzzle, sol
}

// shuffle keeps a valid grid valid: rows within a band, bands, columns within a stack, stacks, and the digits.
func shuffle(rnd *rand.Rand, s [81]int8) [81]int8 {
	var rowMap, colMap [9]int
	bands, stacks := rnd.Perm(3), rnd.Perm(3)
	for b := 0; b < 3; b++ {
		r, c := rnd.Perm(3), rnd.Perm(3)
		for k := 0; k < 3; k++ {
			rowMap[b*3+k] = bands[b]*3 + r[k]
			colMap[b*3+k] = stacks[b]*3 + c[k]
		}
	}
	digits := rnd.Perm(9)
	var out [81]int8
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			out[r*9+c] = int8(digits[s[rowMap[r]*9+colMap[c]]-1] + 1)
		}
	}
	if rnd.IntN(2) == 1 { // transpose
		var t [81]int8
		for r := 0; r < 9; r++ {
			for c := 0; c < 9; c++ {
				t[c*9+r] = out[r*9+c]
			}
		}
		out = t
	}
	return out
}
