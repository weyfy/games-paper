package nonogram

import (
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/kit"
)

// Brute force: every row takes each line that fits its numbers; count the grids whose columns fit too.
func countSolutions(rows, cols [][]int) int {
	n := len(rows)
	var cands [][][]bool
	for _, r := range rows {
		var list [][]bool
		for m := 0; m < 1<<n; m++ {
			line := make([]bool, n)
			for j := range line {
				line[j] = m&(1<<j) != 0
			}
			if equal(runs(line), r) {
				list = append(list, line)
			}
		}
		cands = append(cands, list)
	}
	grid := make([][]bool, n)
	count := 0
	var rec func(i int)
	rec = func(i int) {
		if i == n {
			for c := 0; c < n; c++ {
				col := make([]bool, n)
				for r := 0; r < n; r++ {
					col[r] = grid[r][c]
				}
				if !equal(runs(col), cols[c]) {
					return
				}
			}
			count++
			return
		}
		for _, l := range cands[i] {
			grid[i] = l
			rec(i + 1)
		}
	}
	rec(0)
	return count
}

func TestGeneratedPuzzlesHaveOneSolution(t *testing.T) {
	for seed := uint64(1); seed <= 6; seed++ {
		g, _ := newGame(json.RawMessage(`{"size":5}`), kit.Rand(seed, 1))
		s := g.(*state)
		if c := countSolutions(s.rows, s.cols); c != 1 {
			t.Fatalf("seed %d: %d solutions", seed, c)
		}
	}
	for _, size := range []int{10, 15} {
		for seed := uint64(1); seed <= 5; seed++ {
			g, err := newGame(json.RawMessage(`{"size":`+itoa(size)+`}`), kit.Rand(seed, 2))
			if err != nil || !Solvable(g.(*state).rows, g.(*state).cols) {
				t.Fatalf("size %d seed %d", size, seed)
			}
		}
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func TestLineSolver(t *testing.T) {
	out, ok := solveLine(make([]int8, 10), []int{8})
	if !ok || out[2] != 1 || out[7] != 1 || out[0] != 0 {
		t.Fatalf("overlap: %v", out)
	}
	if _, ok := solveLine([]int8{1, 2, 1, 0, 0}, []int{3}); ok {
		t.Fatal("impossible line passed")
	}
}

func TestPlayAndSave(t *testing.T) {
	g, _ := newGame(json.RawMessage(`{"size":5}`), kit.Rand(9, 9))
	s := g.(*state)
	if s.Act(json.RawMessage(`{"set":{"cells":[0,6],"v":1}}`)) == nil {
		t.Fatal("a diagonal passed")
	}
	if err := s.Act(json.RawMessage(`{"set":{"cells":[0,1,2],"v":2}}`)); err != nil {
		t.Fatal(err)
	}
	data, _ := s.Save()
	if err := s.Act(json.RawMessage(`{"undo":true}`)); err != nil || s.Marks[1] != 0 {
		t.Fatal("undo")
	}
	h, err := load(data)
	if err != nil || h.(*state).Marks[1] != 2 {
		t.Fatalf("load: %v", err)
	}
	for i, f := range s.Sol {
		v := int8(2)
		if f {
			v = 1
		}
		s.Act(json.RawMessage(`{"set":{"cells":[` + itoa(i) + `],"v":` + itoa(int(v)) + `}}`))
	}
	if v := s.View().(view); !v.Solved {
		t.Fatal("not solved")
	}
	for k, b := range []string{
		strings.Replace(string(data), `"size":5`, `"size":6`, 1),
		strings.Replace(string(data), `"marks":[`, `"marks":[3,`, 1),
		`{"size":5,"sol":[true],"marks":[]}`,
		`{"size":5,"sol":[` + strings.Repeat("false,", 24) + `false],"marks":[` + strings.Repeat("0,", 24) + `0]}` + "x",
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}

func TestAmbiguousPuzzleIsNotSolvable(t *testing.T) {
	// A 2 x 2 with one cell per row and column has two pictures.
	if Solvable([][]int{{1}, {1}}, [][]int{{1}, {1}}) {
		t.Fatal("two pictures counted as one")
	}
}
