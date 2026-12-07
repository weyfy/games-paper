package sudoku

import (
	"encoding/json"
	"os"
	"testing"

	"gamespaper/kit"
)

// countPlain counts solutions up to limit with plain backtracking on the emptiest cell. It shares no code with
// the game's Solve.
func countPlain(g [81]int8, limit int) int {
	best, bestN := -1, 10
	var bestOK [10]bool
	for i := 0; i < 81; i++ {
		if g[i] != 0 {
			continue
		}
		var used [10]bool
		r, c := i/9, i%9
		for k := 0; k < 9; k++ {
			used[g[r*9+k]] = true
			used[g[k*9+c]] = true
			used[g[(r/3*3+k/3)*9+c/3*3+k%3]] = true
		}
		n := 0
		for d := 1; d <= 9; d++ {
			if !used[d] {
				n++
			}
		}
		if n < bestN {
			best, bestN = i, n
			for d := 1; d <= 9; d++ {
				bestOK[d] = !used[d]
			}
		}
	}
	if best < 0 {
		return 1
	}
	count := 0
	for d := 1; d <= 9 && count < limit; d++ {
		if bestOK[d] {
			g[best] = int8(d)
			count += countPlain(g, limit-count)
		}
	}
	return count
}

// TestManyPuzzlesHaveOneSolution (GAMES_PLAY=long: 100 per level): every puzzle has one solution, and the
// givens agree with it.
func TestManyPuzzlesHaveOneSolution(t *testing.T) {
	seeds := uint64(10)
	if os.Getenv("GAMES_PLAY") == "long" {
		seeds = 100
	}
	var empty [81]int8
	if n := countPlain(empty, 3); n != 3 {
		t.Fatalf("empty grid: %d, want the limit 3", n)
	}
	for _, lv := range []string{"easy", "medium", "hard"} {
		for seed := uint64(1); seed <= seeds; seed++ {
			g, err := newGame(json.RawMessage(`{"level":"`+lv+`"}`), kit.Rand(seed, 101))
			if err != nil {
				t.Fatal(err)
			}
			s := g.(*state)
			if n := countPlain(s.Givens, 2); n != 1 {
				t.Fatalf("%s seed %d: %d solutions", lv, seed, n)
			}
			for i, x := range s.Givens {
				if x != 0 && x != s.sol[i] {
					t.Fatalf("%s seed %d: given %d at %d, solution %d", lv, seed, x, i, s.sol[i])
				}
			}
		}
	}
}
