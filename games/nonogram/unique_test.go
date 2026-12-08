package nonogram

import (
	"encoding/json"
	"os"
	"testing"

	"gamespaper/kit"
)

// countPruned counts the grids that fit the numbers, up to limit, row by row. After each row every column must
// still be able to end as its numbers say. It shares no code with the game's line solver.
func countPruned(rows, cols [][]int, limit int) int {
	n := len(rows)
	lines := make([][][]bool, n)
	for i, r := range rows {
		lines[i] = placements(r, n)
	}
	grid := make([][]bool, n)
	count := 0
	var rec func(i int)
	rec = func(i int) {
		if count >= limit {
			return
		}
		if i == n {
			count++
			return
		}
		for _, l := range lines[i] {
			grid[i] = l
			ok := true
			for c := 0; c < n && ok; c++ {
				ok = colFits(grid[:i+1], c, cols[c], n)
			}
			if ok {
				rec(i + 1)
			}
		}
	}
	rec(0)
	return count
}

// placements lists every line of length n with these runs.
func placements(clue []int, n int) [][]bool {
	var out [][]bool
	var rec func(k, at int, line []bool)
	rec = func(k, at int, line []bool) {
		if k == len(clue) {
			out = append(out, append([]bool{}, line...))
			return
		}
		need := 0
		for _, x := range clue[k:] {
			need += x + 1
		}
		for s := at; s+need-1 <= n; s++ {
			l := append([]bool{}, line...)
			for j := s; j < s+clue[k]; j++ {
				l[j] = true
			}
			rec(k+1, s+clue[k]+1, l)
		}
	}
	rec(0, 0, make([]bool, n))
	return out
}

// colFits: the first rows of column c can still grow into the clue in the remaining rows.
func colFits(g [][]bool, c int, clue []int, n int) bool {
	var done []int
	cur := 0
	for _, row := range g {
		if row[c] {
			cur++
		} else if cur > 0 {
			done, cur = append(done, cur), 0
		}
	}
	if len(done) > len(clue) {
		return false
	}
	for i, x := range done {
		if clue[i] != x {
			return false
		}
	}
	left := n - len(g)
	rest := clue[len(done):]
	if cur > 0 {
		if len(rest) == 0 || cur > rest[0] {
			return false
		}
		need := rest[0] - cur
		for _, x := range rest[1:] {
			need += x + 1
		}
		if cur == rest[0] && len(rest) > 1 {
			need = 0
			for _, x := range rest[1:] {
				need += x + 1
			}
		}
		return need <= left
	}
	need := 0
	for i, x := range rest {
		need += x
		if i > 0 {
			need++
		}
	}
	return need <= left
}

func TestPrunedCounterAgreesWithBruteForce(t *testing.T) {
	for seed := uint64(1); seed <= 30; seed++ {
		g, _ := newGame(json.RawMessage(`{"size":5}`), kit.Rand(seed, 9))
		s := g.(*state)
		if a, b := countPruned(s.rows, s.cols, 1000), countSolutions(s.rows, s.cols); a != b {
			t.Fatalf("seed %d: pruned %d, brute force %d", seed, a, b)
		}
	}
	// Two pictures with the same numbers; 15 x 15 with one cell per line has 15! of them; all blank has one.
	two := [][]int{{1}, {1}}
	if c := countPruned(two, two, 10); c != 2 {
		t.Fatalf("diagonals: %d", c)
	}
	ones, blank := make([][]int, 15), make([][]int, 15)
	for i := range ones {
		ones[i], blank[i] = []int{1}, []int{}
	}
	if c := countPruned(ones, ones, 50); c != 50 {
		t.Fatalf("one cell per line: %d, want the limit 50", c)
	}
	if c := countPruned(blank, blank, 5); c != 1 {
		t.Fatalf("blank: %d", c)
	}
}

// TestManyPuzzlesHaveOneSolution (GAMES_PLAY=long): 200 puzzles of each size, counted by countPruned.
func TestManyPuzzlesHaveOneSolution(t *testing.T) {
	seeds := uint64(15)
	if os.Getenv("GAMES_PLAY") == "long" {
		seeds = 200
	}
	for _, size := range []int{5, 10, 15} {
		for seed := uint64(1); seed <= seeds; seed++ {
			g, err := newGame(json.RawMessage(`{"kind":"random","size":`+itoa(size)+`}`), kit.Rand(seed, 77))
			if err != nil {
				t.Fatal(err)
			}
			s := g.(*state)
			if c := countPruned(s.rows, s.cols, 2); c != 1 {
				t.Fatalf("size %d seed %d: %d solutions", size, seed, c)
			}
		}
	}
}
