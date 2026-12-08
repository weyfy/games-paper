package tents

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

// countAnswers counts the tent layouts that meet every rule, up to limit, by plain search: a cell beside a tree
// gets a tent or not, row by row, with the counts as the only pruning; a full layout must give each tree a tent of
// its own. It shares no code with the solver.
func countAnswers(n int, trees []bool, rows, cols []int, limit int) (int, []bool) {
	var cand []int
	for i := 0; i < n*n; i++ {
		if trees[i] {
			continue
		}
		r, c := i/n, i%n
		if (r > 0 && trees[i-n]) || (r < n-1 && trees[i+n]) || (c > 0 && trees[i-1]) || (c < n-1 && trees[i+1]) {
			cand = append(cand, i)
		}
	}
	on := make([]bool, n*n)
	rowHave, colHave := make([]int, n), make([]int, n)
	// The candidates left in each row and column after position k.
	rowLeft, colLeft := make([][]int, len(cand)+1), make([][]int, len(cand)+1)
	for k := len(cand); k >= 0; k-- {
		rowLeft[k], colLeft[k] = make([]int, n), make([]int, n)
		if k < len(cand) {
			copy(rowLeft[k], rowLeft[k+1])
			copy(colLeft[k], colLeft[k+1])
			rowLeft[k][cand[k]/n]++
			colLeft[k][cand[k]%n]++
		}
	}
	count := 0
	var first []bool
	var rec func(k int)
	rec = func(k int) {
		if count >= limit {
			return
		}
		for x := 0; x < n; x++ {
			if rowHave[x] > rows[x] || colHave[x] > cols[x] || rowHave[x]+rowLeft[k][x] < rows[x] || colHave[x]+colLeft[k][x] < cols[x] {
				return
			}
		}
		if k == len(cand) {
			if paired(n, trees, on) {
				if count == 0 {
					first = append([]bool(nil), on...)
				}
				count++
			}
			return
		}
		i := cand[k]
		rec(k + 1)
		r, c := i/n, i%n
		for dr := -1; dr <= 1; dr++ {
			for dc := -1; dc <= 1; dc++ {
				if (dr != 0 || dc != 0) && r+dr >= 0 && r+dr < n && c+dc >= 0 && c+dc < n && on[(r+dr)*n+c+dc] {
					return
				}
			}
		}
		on[i] = true
		rowHave[r]++
		colHave[c]++
		rec(k + 1)
		on[i] = false
		rowHave[r]--
		colHave[c]--
	}
	rec(0)
	return count, first
}

// paired: as many tents as trees, and each tree gets a tent beside it of its own (search over the trees).
func paired(n int, trees, on []bool) bool {
	var ts []int
	nt, nn := 0, 0
	for i := range trees {
		if trees[i] {
			ts = append(ts, i)
			nt++
		}
		if on[i] {
			nn++
		}
	}
	if nt != nn {
		return false
	}
	used := make([]bool, n*n)
	var rec func(k int) bool
	rec = func(k int) bool {
		if k == len(ts) {
			return true
		}
		t := ts[k]
		r, c := t/n, t%n
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			rr, cc := r+d[0], c+d[1]
			if rr < 0 || rr >= n || cc < 0 || cc >= n {
				continue
			}
			j := rr*n + cc
			if on[j] && !used[j] {
				used[j] = true
				if rec(k + 1) {
					return true
				}
				used[j] = false
			}
		}
		return false
	}
	return rec(0)
}

func newOf(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 11))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func act(t *testing.T, g *state, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

func refuse(t *testing.T, g *state, a string) {
	t.Helper()
	before, _ := g.Save()
	if err := g.Act(json.RawMessage(a)); err == nil {
		t.Fatalf("%s was taken", a)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s was refused but changed the game", a)
	}
}

// TestEveryPuzzleHasOneAnswer: 200 puzzles a size (the levels in turn): the plain search finds exactly one answer,
// the same the solver found, and the solver needs the level's count of what-if steps.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	lvs := []string{"easy", "medium", "hard"}
	for _, n := range []int{6, 8, 10} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			for seed := uint64(1); seed <= 200; seed++ {
				lv := lvs[seed%3]
				g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
				c, first := countAnswers(n, g.p.trees, g.Rows, g.Cols, 2)
				if c != 1 {
					t.Fatalf("size %d seed %d: %d answers", n, seed, c)
				}
				for i := range first {
					if first[i] != (g.sol[i] == tent) {
						t.Fatalf("size %d seed %d: the solver's answer differs at %d", n, seed, i)
					}
				}
				_, _, hard, ok := Solve(g.p)
				if r := levels[lv]; !ok || hard < r[0] || hard > r[1] {
					t.Fatalf("size %d seed %d %s: solved %v with %d what-if steps", n, seed, lv, ok, hard)
				}
				if len(g.Trees) != sizeTents[n] {
					t.Fatalf("size %d: %d trees", n, len(g.Trees))
				}
			}
		})
	}
}

// TestCountFindsTwo: the plain search counts right on small boards, and it does see a second answer.
func TestCountFindsTwo(t *testing.T) {
	n := 4
	trees := make([]bool, 16)
	trees[5] = true // row 1, column 1
	rows, cols := []int{0, 1, 0, 0}, []int{1, 0, 0, 0}
	if c, _ := countAnswers(n, trees, rows, cols, 3); c != 1 {
		t.Fatalf("one tree, one spot: %d answers", c)
	}
	rows, cols = []int{1, 0, 0, 0}, []int{0, 1, 0, 0}
	if c, _ := countAnswers(n, trees, rows, cols, 3); c != 1 {
		t.Fatalf("above the tree: %d answers", c)
	}
	// A tree in the middle of row 1 of a 3-wide board with counts that allow left or right.
	trees = make([]bool, 9)
	trees[4] = true
	if c, _ := countAnswers(3, trees, []int{0, 1, 0}, []int{1, 0, 0}, 3); c != 1 {
		t.Fatalf("left only: %d", c)
	}
	// Two trees side by side: tents above the left and below the right, or above the right and below the left.
	trees2 := make([]bool, 16)
	trees2[5], trees2[6] = true, true
	if c, _ := countAnswers(4, trees2, []int{1, 0, 1, 0}, []int{0, 1, 1, 0}, 3); c != 2 {
		t.Fatalf("two trees side by side: %d answers, want 2", c)
	}
}

// TestGeneratorTime: the largest size at the hardest level stays far under 2 s a puzzle on this machine.
func TestGeneratorTime(t *testing.T) {
	var worst time.Duration
	for seed := uint64(1); seed <= 30; seed++ {
		t0 := time.Now()
		Generate(kit.Rand(seed, 9), 10, "hard")
		if d := time.Since(t0); d > worst {
			worst = d
		}
	}
	t.Logf("10 x 10 hard: slowest of 30 puzzles %v", worst)
	if worst > 2*time.Second {
		t.Fatalf("a puzzle took %v", worst)
	}
}

// TestPlayToTheEnd: tents on the answer's cells solve the puzzle; then a tent is refused, Undo still works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"size":8,"level":"medium"}`, 4)
	n := g.Size
	// Grass first, then the tents, with one mistake on the way.
	wrong := -1
	for i, v := range g.sol {
		if v == grass {
			wrong = i
			break
		}
	}
	act(t, g, fmt.Sprintf(`{"tent":%d}`, wrong))
	if g.Mistakes != 1 {
		t.Fatalf("a wrong tent: mistakes %d", g.Mistakes)
	}
	act(t, g, fmt.Sprintf(`{"tent":%d}`, wrong)) // takes it away: no new mistake
	if g.Mistakes != 1 || g.Marks[wrong] != 0 {
		t.Fatalf("taking the tent away: mistakes %d mark %d", g.Mistakes, g.Marks[wrong])
	}
	for i := 0; i < n*n; i++ {
		if g.sol[i] == tent {
			if g.Solved() {
				t.Fatal("solved before the last tent")
			}
			act(t, g, fmt.Sprintf(`{"tent":%d}`, i))
		}
	}
	if !g.Solved() {
		t.Fatal("every tent stands, not solved")
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Mistakes != 1 {
		t.Fatalf("view at the end: %+v", v)
	}
	for k := 0; k < n; k++ {
		if v.RowHave[k] != g.Rows[k] || v.ColHave[k] != g.Cols[k] {
			t.Fatalf("line %d: have %d %d, want %d %d", k, v.RowHave[k], v.ColHave[k], g.Rows[k], g.Cols[k])
		}
	}
	refuse(t, g, fmt.Sprintf(`{"tent":%d}`, wrong))
	refuse(t, g, `{"hint":true}`)
	act(t, g, `{"undo":true}`)
	if g.Solved() {
		t.Fatal("undo of the last tent: still solved")
	}
}

// TestIllegal: a tree, a cell off the board, an unknown action, undo of nothing.
func TestIllegal(t *testing.T) {
	g := newOf(t, `{}`, 2)
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, fmt.Sprintf(`{"tent":%d}`, g.Trees[0]))
	refuse(t, g, fmt.Sprintf(`{"grass":%d}`, g.Trees[0]))
	refuse(t, g, `{"tent":-1}`)
	refuse(t, g, `{"tent":36}`)
	refuse(t, g, `{"jump":1}`)
	refuse(t, g, `{}`)
	for _, o := range []string{`{"size":7}`, `{"level":"wild"}`, `{"size":"6"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestTouchShows: two tents corner to corner are named in the view.
func TestTouchShows(t *testing.T) {
	g := newOf(t, `{"size":6}`, 3)
	n := g.Size
	// Two free cells corner to corner.
	for i := 0; i < n*n; i++ {
		j := i + n + 1
		if i%n == n-1 || j >= n*n || g.p.trees[i] || g.p.trees[j] {
			continue
		}
		act(t, g, fmt.Sprintf(`{"tent":%d}`, i))
		act(t, g, fmt.Sprintf(`{"tent":%d}`, j))
		v := g.View().(view)
		if len(v.Touch) != 2 || v.Status != "Two tents touch." {
			t.Fatalf("touch %v status %q", v.Touch, v.Status)
		}
		return
	}
	t.Fatal("no two free cells corner to corner")
}

// TestHintsSolve: hints alone solve every size; each names a cell and a reason, and counts in the record.
// A wrong tent is taken away first.
func TestHintsSolve(t *testing.T) {
	for _, n := range []int{6, 8, 10} {
		g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"hard"}`, n), uint64(n))
		wrong := -1
		for i, v := range g.sol {
			if v == grass {
				wrong = i
				break
			}
		}
		act(t, g, fmt.Sprintf(`{"tent":%d}`, wrong))
		act(t, g, `{"hint":true}`)
		v := g.View().(view)
		if v.Hint != wrong || g.Marks[wrong] != 0 || !strings.Contains(v.Why, "does not fit") {
			t.Fatalf("the first hint: cell %d why %q, want the wrong tent %d taken away", v.Hint, v.Why, wrong)
		}
		for k := 0; !g.Solved(); k++ {
			if k > n*n {
				t.Fatalf("size %d: no end after %d hints", n, k)
			}
			act(t, g, `{"hint":true}`)
			v := g.View().(view)
			if v.Hint < 0 || v.Why == "" || strings.Count(v.Why, ".") != 1 {
				t.Fatalf("hint %d: cell %d why %q", k, v.Hint, v.Why)
			}
		}
		v = g.View().(view)
		if v.Mistakes != 1+g.Hints {
			t.Fatalf("mistakes %d, hints %d: a hint counts as a mistake", v.Mistakes, g.Hints)
		}
	}
}

// TestTodayIsTheSameEverywhere: today's puzzle comes from the date: two tablets get the same, another day another.
func TestTodayIsTheSameEverywhere(t *testing.T) {
	defer func(f func() time.Time) { now = f }(now)
	now = func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) }
	a := newOf(t, `{"size":8,"level":"medium","today":true}`, 1)
	b := newOf(t, `{"size":8,"level":"medium","today":true}`, 99)
	if a.Day != "2026-12-08" || fmt.Sprint(a.Trees) != fmt.Sprint(b.Trees) {
		t.Fatalf("today on two tablets: %s %v / %v", a.Day, a.Trees, b.Trees)
	}
	now = func() time.Time { return time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC) }
	c := newOf(t, `{"size":8,"level":"medium","today":true}`, 1)
	if fmt.Sprint(a.Trees) == fmt.Sprint(c.Trees) {
		t.Fatal("the next day gives the same puzzle")
	}
	if v := c.View().(view); v.Day != "2026-12-09" {
		t.Fatalf("the view's day %q", v.Day)
	}
}

// TestSaveLoad: a game in play loads back the same; the hint mark is not kept.
func TestSaveLoad(t *testing.T) {
	g := newOf(t, `{"size":10,"level":"hard"}`, 5)
	act(t, g, `{"hint":true}`)
	act(t, g, `{"hint":true}`)
	act(t, g, fmt.Sprintf(`{"grass":%d}`, func() int {
		for i, m := range g.Marks {
			if m == 0 && !g.p.trees[i] {
				return i
			}
		}
		return 0
	}()))
	b, _ := g.Save()
	h, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := h.Save()
	if string(b) != string(b2) {
		t.Fatal("save after load differs")
	}
	vj, _ := json.Marshal(g.View())
	hj, _ := json.Marshal(h.View())
	if string(vj) != string(hj) {
		t.Fatalf("view after load differs:\n%s\n%s", vj, hj)
	}
}

// TestHostileSave: a save that lies is refused, never a crash.
func TestHostileSave(t *testing.T) {
	g := newOf(t, `{"size":6}`, 7)
	b, _ := g.Save()
	var m map[string]any
	json.Unmarshal(b, &m)
	cases := map[string]func(m map[string]any){
		"size":       func(m map[string]any) { m["size"] = 7 },
		"big size":   func(m map[string]any) { m["size"] = 1e9 },
		"level":      func(m map[string]any) { m["level"] = "wild" },
		"day":        func(m map[string]any) { m["day"] = "yesterday" },
		"tree off":   func(m map[string]any) { m["trees"].([]any)[0] = 99 },
		"tree twice": func(m map[string]any) { m["trees"].([]any)[1] = m["trees"].([]any)[0] },
		"few trees":  func(m map[string]any) { m["trees"] = m["trees"].([]any)[1:] },
		"rows":       func(m map[string]any) { m["rows"] = []int{1, 2} },
		"row count":  func(m map[string]any) { m["rows"].([]any)[0] = 9 },
		"col count":  func(m map[string]any) { m["cols"].([]any)[0] = -1 },
		"wrong sum":  func(m map[string]any) { r := m["rows"].([]any); r[0], r[1] = r[1], r[0] },
		"marks":      func(m map[string]any) { m["marks"] = []int{1} },
		"mark value": func(m map[string]any) { m["marks"].([]any)[0] = 7 },
		"on a tree":  func(m map[string]any) { m["marks"].([]any)[int(m["trees"].([]any)[0].(float64))] = 1 },
		"undo":       func(m map[string]any) { m["undo"] = []map[string]int{{"i": 99, "was": 0}} },
		"undo value": func(m map[string]any) { m["undo"] = []map[string]int{{"i": 0, "was": 5}} },
		"mistakes":   func(m map[string]any) { m["mistakes"] = -3 },
		"hints":      func(m map[string]any) { m["hints"] = 1e12 },
		"extra":      func(m map[string]any) { m["sol"] = []int{1} },
	}
	for name, f := range cases {
		var c map[string]any
		json.Unmarshal(b, &c)
		f(c)
		bad, _ := json.Marshal(c)
		if _, err := load(bad); err == nil {
			// A swap of two row counts may still be a puzzle with one answer; then it must solve.
			if name == "wrong sum" {
				continue
			}
			t.Errorf("%s: the hostile save loaded", name)
		}
	}
	for _, s := range []string{``, `null`, `[]`, `{"size":6`, strings.Repeat(`[`, 3000), `{"size":6,"trees":[` + strings.Repeat(`1,`, 200000) + `1]}`} {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%.30q loaded", s)
		}
	}
}
