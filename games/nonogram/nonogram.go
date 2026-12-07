// Package nonogram is a picture logic puzzle: the numbers give the runs of filled cells in each row and column.
// The generator keeps only pictures that line-by-line logic solves completely: one solution, no guessing.
package nonogram

import (
	"encoding/json"
	"math/rand/v2"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "nonogram", Title: "Nonogram", Blurb: "Fill cells by the numbers to find a picture.", New: newGame, Load: load}
}

var sizes = map[int]bool{5: true, 10: true, 15: true}

const maxUndo = 1000

type step struct {
	Cells []int  `json:"cells"`
	Old   []int8 `json:"old"`
}

type state struct {
	Size  int    `json:"size"`
	Sol   []bool `json:"sol"`
	Marks []int8 `json:"marks"` // 0 empty, 1 filled, 2 crossed out
	Undo  []step `json:"undo"`
	Hints int    `json:"hints,omitempty"`
	hint  int    // the cell of the last hint plus one, until the next move
	rows  [][]int
	cols  [][]int
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Size int `json:"size"`
	}{Size: 10}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if !sizes[o.Size] {
		return nil, kit.Errorf("unknown size")
	}
	g := &state{Size: o.Size, Sol: Generate(rnd, o.Size), Marks: make([]int8, o.Size*o.Size)}
	g.clues()
	return g, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	n := g.Size
	if !sizes[n] || len(g.Sol) != n*n || len(g.Marks) != n*n || len(g.Undo) > maxUndo {
		return nil, kit.Errorf("bad size")
	}
	for _, m := range g.Marks {
		if m < 0 || m > 2 {
			return nil, kit.Errorf("bad mark")
		}
	}
	for _, s := range g.Undo {
		if len(s.Cells) != len(s.Old) || len(s.Cells) > n {
			return nil, kit.Errorf("bad step")
		}
		for k, c := range s.Cells {
			if c < 0 || c >= n*n || s.Old[k] < 0 || s.Old[k] > 2 {
				return nil, kit.Errorf("bad step")
			}
		}
	}
	g.clues()
	if !Solvable(g.rows, g.cols) {
		return nil, kit.Errorf("the puzzle does not solve")
	}
	return g, nil
}

func (g *state) clues() {
	n := g.Size
	g.rows, g.cols = make([][]int, n), make([][]int, n)
	for i := 0; i < n; i++ {
		r, c := make([]bool, n), make([]bool, n)
		for j := 0; j < n; j++ {
			r[j], c[j] = g.Sol[i*n+j], g.Sol[j*n+i]
		}
		g.rows[i], g.cols[i] = runs(r), runs(c)
	}
}

func runs(line []bool) []int {
	out := []int{}
	k := 0
	for _, f := range line {
		if f {
			k++
		} else if k > 0 {
			out = append(out, k)
			k = 0
		}
	}
	if k > 0 {
		out = append(out, k)
	}
	return out
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) Solved() bool {
	for i, s := range g.Sol {
		if s != (g.Marks[i] == 1) {
			return false
		}
	}
	return true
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
	var a struct {
		Set *struct {
			Cells []int `json:"cells"`
			V     int8  `json:"v"`
		} `json:"set"`
		Undo  bool `json:"undo"`
		Reset bool `json:"reset"`
		Hint  bool `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	n := g.Size
	g.hint = 0
	switch {
	case a.Hint:
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		c := g.hintCell()
		want := int8(2)
		if g.Sol[c] {
			want = 1
		}
		g.Undo = append(g.Undo, step{Cells: []int{c}, Old: []int8{g.Marks[c]}})
		if len(g.Undo) > maxUndo {
			g.Undo = g.Undo[1:]
		}
		g.Marks[c] = want
		g.Hints++
		g.hint = c + 1
	case a.Undo:
		if len(g.Undo) == 0 {
			return kit.Errorf("nothing to undo")
		}
		s := g.Undo[len(g.Undo)-1]
		g.Undo = g.Undo[:len(g.Undo)-1]
		for k, c := range s.Cells {
			g.Marks[c] = s.Old[k]
		}
	case a.Reset:
		g.Marks = make([]int8, n*n)
		g.Undo = nil
	case a.Set != nil:
		if g.Solved() {
			return kit.Errorf("the puzzle is solved")
		}
		if a.Set.V < 0 || a.Set.V > 2 || len(a.Set.Cells) == 0 || len(a.Set.Cells) > n {
			return kit.Errorf("bad marks")
		}
		// One straight run of cells: one row or one column.
		c0 := a.Set.Cells[0]
		sameRow, sameCol := true, true
		s := step{}
		for _, c := range a.Set.Cells {
			if c < 0 || c >= n*n {
				return kit.Errorf("no such cell")
			}
			sameRow = sameRow && c/n == c0/n
			sameCol = sameCol && c%n == c0%n
		}
		if !sameRow && !sameCol {
			return kit.Errorf("marks go along one line")
		}
		for _, c := range a.Set.Cells {
			if g.Marks[c] != a.Set.V {
				s.Cells, s.Old = append(s.Cells, c), append(s.Old, g.Marks[c])
				g.Marks[c] = a.Set.V
			}
		}
		if len(s.Cells) > 0 {
			g.Undo = append(g.Undo, s)
			if len(g.Undo) > maxUndo {
				g.Undo = g.Undo[1:]
			}
		}
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// wrong: filled cells that the picture leaves empty, and crossed cells that it fills.
func (g *state) wrong() []int {
	out := []int{}
	for i, m := range g.Marks {
		if (m == 1 && !g.Sol[i]) || (m == 2 && g.Sol[i]) {
			out = append(out, i)
		}
	}
	return out
}

// hintCell: a wrong mark first; else a cell that line logic finds from the right marks so far; else the
// first filled cell of the picture that is still open.
func (g *state) hintCell() int {
	if w := g.wrong(); len(w) > 0 {
		return w[0]
	}
	n := g.Size
	grid := make([]int8, n*n)
	for i, m := range g.Marks {
		if m == 1 {
			grid[i] = 1
		} else if m == 2 {
			grid[i] = 2
		}
	}
	for k := 0; k < 2*n; k++ {
		line, idx := make([]int8, n), make([]int, n)
		clue := g.rows[k%n]
		if k >= n {
			clue = g.cols[k-n]
		}
		for j := 0; j < n; j++ {
			idx[j] = k*n + j
			if k >= n {
				idx[j] = j*n + (k - n)
			}
			line[j] = grid[idx[j]]
		}
		if out, ok := solveLine(line, clue); ok {
			for j := 0; j < n; j++ {
				if line[j] == 0 && out[j] == 1 {
					return idx[j]
				}
			}
		}
	}
	for i, s := range g.Sol {
		if s && g.Marks[i] != 1 {
			return i
		}
	}
	return 0
}

type view struct {
	Size    int     `json:"size"`
	Rows    [][]int `json:"rows"`
	Cols    [][]int `json:"cols"`
	Marks   []int8  `json:"marks"`
	RowOK   []bool  `json:"rowOk"` // the filled cells of this line match its numbers
	ColOK   []bool  `json:"colOk"`
	Solved  bool    `json:"solved"`
	CanUndo bool    `json:"canUndo"`
	Status  string  `json:"status"`
	Wrong   []int   `json:"wrong"` // marks that differ from the picture; the page shows them when asked to
	Hint    int     `json:"hint"`  // the cell of the last hint, or -1
	Hints   int     `json:"hints"`
	Left    int     `json:"left"` // filled cells of the picture that are still open
}

func (g *state) View() any {
	n := g.Size
	v := view{Size: n, Rows: g.rows, Cols: g.cols, Marks: g.Marks, RowOK: make([]bool, n), ColOK: make([]bool, n),
		Solved: g.Solved(), CanUndo: len(g.Undo) > 0, Wrong: g.wrong(), Hint: g.hint - 1, Hints: g.Hints}
	for i, s := range g.Sol {
		if s && g.Marks[i] != 1 {
			v.Left++
		}
	}
	rowsDone := 0
	for i := 0; i < n; i++ {
		r, c := make([]bool, n), make([]bool, n)
		for j := 0; j < n; j++ {
			r[j], c[j] = g.Marks[i*n+j] == 1, g.Marks[j*n+i] == 1
		}
		v.RowOK[i] = equal(runs(r), g.rows[i])
		v.ColOK[i] = equal(runs(c), g.cols[i])
		if v.RowOK[i] {
			rowsDone++
		}
		if v.ColOK[i] {
			rowsDone++
		}
	}
	if v.Solved {
		v.Status = "Solved."
	} else {
		v.Status = itoa(rowsDone) + " of " + itoa(2*n) + " lines done. " + itoa(v.Left) + " cells left."
	}
	return v
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Generate draws random pictures until line logic solves one completely. Neighbouring cells lean towards
// the same state, so the pictures have shapes rather than noise.
func Generate(rnd *rand.Rand, n int) []bool {
	for {
		sol := make([]bool, n*n)
		for i := range sol {
			p := 0.55
			if i%n > 0 && sol[i-1] {
				p += 0.15
			}
			if i >= n && sol[i-n] {
				p += 0.1
			}
			sol[i] = rnd.Float64() < p-0.12
		}
		g := &state{Size: n, Sol: sol}
		g.clues()
		if Solvable(g.rows, g.cols) {
			return sol
		}
	}
}

// Solvable runs line logic to a fixed point: each line keeps only what all of its placements agree on.
// True when every cell is known; then the solution is unique.
func Solvable(rows, cols [][]int) bool {
	n := len(rows)
	grid := make([]int8, n*n) // 0 unknown, 1 filled, 2 empty
	for changed := true; changed; {
		changed = false
		for k := 0; k < 2*n; k++ {
			line := make([]int8, n)
			idx := func(j int) int {
				if k < n {
					return k*n + j
				}
				return j*n + (k - n)
			}
			clue := rows
			ci := k
			if k >= n {
				clue, ci = cols, k-n
			}
			for j := 0; j < n; j++ {
				line[j] = grid[idx(j)]
			}
			out, ok := solveLine(line, clue[ci])
			if !ok {
				return false
			}
			for j := 0; j < n; j++ {
				if out[j] != line[j] {
					grid[idx(j)] = out[j]
					changed = true
				}
			}
		}
	}
	for _, x := range grid {
		if x == 0 {
			return false
		}
	}
	return true
}

// solveLine: for each cell, can it be filled or empty in some placement that fits the known cells?
func solveLine(line []int8, clue []int) ([]int8, bool) {
	n, m := len(line), len(clue)
	// fit[i][k]: cells i.. can hold runs k.. (memoised).
	memo := make([][]int8, n+2)
	for i := range memo {
		memo[i] = make([]int8, m+1)
	}
	canFill, canEmpty := make([]bool, n), make([]bool, n)
	var fit func(i, k int) bool
	fit = func(i, k int) bool {
		if i >= n {
			return k == m
		}
		if memo[i][k] != 0 {
			return memo[i][k] == 1
		}
		ok := false
		// Cell i empty.
		if line[i] != 1 && fit(i+1, k) {
			ok = true
		}
		// Run k starts at i.
		if k < m && i+clue[k] <= n {
			l := clue[k]
			can := true
			for j := i; j < i+l; j++ {
				if line[j] == 2 {
					can = false
					break
				}
			}
			if can && i+l < n && line[i+l] == 1 {
				can = false
			}
			if can && fit(i+l+1, k+1) {
				ok = true
			}
		}
		memo[i][k] = 2
		if ok {
			memo[i][k] = 1
		}
		return ok
	}
	if !fit(0, 0) {
		return nil, false
	}
	// Walk the placements again forwards, marking what each reachable choice allows.
	reach := make([][]bool, n+2)
	for i := range reach {
		reach[i] = make([]bool, m+1)
	}
	reach[0][0] = true
	for i := 0; i < n; i++ {
		for k := 0; k <= m; k++ {
			if !reach[i][k] {
				continue
			}
			if line[i] != 1 && fit(i+1, k) {
				canEmpty[i] = true
				reach[i+1][k] = true
			}
			if k < m && i+clue[k] <= n {
				l := clue[k]
				can := true
				for j := i; j < i+l; j++ {
					if line[j] == 2 {
						can = false
						break
					}
				}
				if can && i+l < n && line[i+l] == 1 {
					can = false
				}
				if can && fit(i+l+1, k+1) {
					for j := i; j < i+l; j++ {
						canFill[j] = true
					}
					if i+l < n {
						canEmpty[i+l] = true
						reach[i+l+1][k+1] = true
					} else {
						reach[n][k+1] = true
					}
				}
			}
		}
	}
	out := make([]int8, n)
	for i := 0; i < n; i++ {
		switch {
		case canFill[i] && !canEmpty[i]:
			out[i] = 1
		case canEmpty[i] && !canFill[i]:
			out[i] = 2
		}
	}
	return out, true
}
