package dominosa

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

// countAnswers counts the ways to cut the grid into dominoes so that each domino of the set is there once, up to
// limit, by plain search: the first free cell joins its right or its lower neighbour when that domino is still
// unused. It shares no code with the solver.
func countAnswers(k int, nums []int, limit int) (int, []int) {
	R, C := k+1, k+2
	mate := make([]int, R*C)
	for i := range mate {
		mate[i] = -1
	}
	used := map[[2]int]bool{}
	key := func(a, b int) [2]int {
		if a > b {
			a, b = b, a
		}
		return [2]int{a, b}
	}
	count := 0
	var first []int
	var rec func(i int)
	rec = func(i int) {
		if count >= limit {
			return
		}
		for i < R*C && mate[i] >= 0 {
			i++
		}
		if i == R*C {
			if count == 0 {
				first = append([]int(nil), mate...)
			}
			count++
			return
		}
		for _, j := range []int{i + 1, i + C} {
			if (j == i+1 && i%C == C-1) || j >= R*C || mate[j] >= 0 {
				continue
			}
			d := key(nums[i], nums[j])
			if used[d] {
				continue
			}
			used[d] = true
			mate[i], mate[j] = j, i
			rec(i + 1)
			mate[i], mate[j] = -1, -1
			used[d] = false
		}
	}
	rec(0)
	return count, first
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

// solMates: the answer as the other cell of each cell's domino.
func solMates(g *state) []int {
	m := make([]int, len(g.Nums))
	for q, ok := range g.sol {
		if ok {
			a, b := g.p.cells(q)
			m[a], m[b] = b, a
		}
	}
	return m
}

// TestEveryPuzzleHasOneAnswer: 200 puzzles a set (the levels in turn): the plain search finds exactly one tiling,
// the same the solver found, and the solver needs the level's count of what-if steps.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	lvs := []string{"easy", "hard"}
	for _, k := range []int{3, 4, 6} {
		t.Run(fmt.Sprint(k), func(t *testing.T) {
			t.Parallel()
			for seed := uint64(1); seed <= 200; seed++ {
				lv := lvs[seed%2]
				g := newOf(t, fmt.Sprintf(`{"set":%d,"level":%q}`, k, lv), seed)
				c, first := countAnswers(k, g.Nums, 2)
				if c != 1 {
					t.Fatalf("set %d seed %d: %d answers", k, seed, c)
				}
				if fmt.Sprint(first) != fmt.Sprint(solMates(g)) {
					t.Fatalf("set %d seed %d: the solver's answer differs", k, seed)
				}
				_, _, hard, ok := Solve(g.p)
				if r := levels[lv]; !ok || hard < r[0] || hard > r[1] {
					t.Fatalf("set %d seed %d %s: solved %v with %d what-if steps", k, seed, lv, ok, hard)
				}
			}
		})
	}
}

// TestSolverNeverClaimsTwo: most raw drafts have more than one tiling; the plain search sees that, and the solver
// claims none of them.
func TestSolverNeverClaimsTwo(t *testing.T) {
	many := 0
	for seed := uint64(1); seed <= 200; seed++ {
		k := []int{3, 4}[seed%2]
		p, _ := draft(kit.Rand(seed, 3), k)
		c, _ := countAnswers(k, p.nums, 2)
		if c == 0 {
			t.Fatalf("seed %d: the search misses the draft's own tiling", seed)
		}
		_, _, _, ok := Solve(p)
		if c > 1 {
			many++
			if ok {
				t.Fatalf("seed %d: two tilings, but the solver says one", seed)
			}
		}
	}
	if many < 100 {
		t.Fatalf("only %d of 200 drafts with two tilings: the search does not see them", many)
	}
}

// TestGeneratorTime: the largest set at the hardest level stays far under 2 s a puzzle on this machine.
func TestGeneratorTime(t *testing.T) {
	var worst time.Duration
	for seed := uint64(1); seed <= 30; seed++ {
		t0 := time.Now()
		Generate(kit.Rand(seed, 9), 6, "hard")
		if d := time.Since(t0); d > worst {
			worst = d
		}
	}
	t.Logf("double six hard: slowest of 30 puzzles %v", worst)
	if worst > 2*time.Second {
		t.Fatalf("a puzzle took %v", worst)
	}
}

// TestPlayToTheEnd: the answer's dominoes solve the puzzle and fill the list; then a mark is refused, Undo works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"set":4}`, 4)
	wrong := -1
	for q, ok := range g.sol {
		if !ok {
			wrong = q
			break
		}
	}
	act(t, g, fmt.Sprintf(`{"pair":%d}`, wrong))
	act(t, g, fmt.Sprintf(`{"pair":%d}`, wrong)) // away again: no new mistake
	if g.Mistakes != 1 || g.Marks[wrong] != 0 {
		t.Fatalf("a wrong domino: mistakes %d", g.Mistakes)
	}
	for q, ok := range g.sol {
		if ok {
			if g.Solved() {
				t.Fatal("solved before the last domino")
			}
			act(t, g, fmt.Sprintf(`{"pair":%d}`, q))
		}
	}
	if !g.Solved() {
		t.Fatal("every domino lies, not solved")
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Found != 15 || v.Mistakes != 1 {
		t.Fatalf("view at the end: %+v", v)
	}
	refuse(t, g, fmt.Sprintf(`{"pair":%d}`, wrong))
	refuse(t, g, `{"hint":true}`)
	act(t, g, `{"undo":true}`)
	if g.Solved() {
		t.Fatal("undo of the last domino: still solved")
	}
}

// TestNewMarkTakesOld: a domino on a cell of another takes that one away, and one Undo brings both back.
func TestNewMarkTakesOld(t *testing.T) {
	g := newOf(t, `{"set":3}`, 6)
	// Place 0 is cells 0-1; place 1 is cells 1-2.
	act(t, g, `{"pair":0}`)
	act(t, g, `{"pair":1}`)
	if g.Marks[0] != 0 || g.Marks[1] != 1 {
		t.Fatalf("marks %v", g.Marks[:2])
	}
	act(t, g, `{"undo":true}`)
	if g.Marks[0] != 1 || g.Marks[1] != 0 {
		t.Fatalf("after undo %v", g.Marks[:2])
	}
}

// TestTwiceShows: the same domino in two places is named in the list and on the board.
func TestTwiceShows(t *testing.T) {
	g := newOf(t, `{"set":6}`, 3)
	seen := map[int]int{}
	for q := range g.Marks {
		kd := g.p.kindOf(q)
		if o, ok := seen[kd]; ok {
			a, b := g.p.cells(q)
			c, d := g.p.cells(o)
			if a == c || a == d || b == c || b == d {
				continue
			}
			act(t, g, fmt.Sprintf(`{"pair":%d}`, o))
			act(t, g, fmt.Sprintf(`{"pair":%d}`, q))
			v := g.View().(view)
			if !v.Twice[q] || !v.Twice[o] || v.Kinds[kd].Count != 2 || v.Status != "A domino is there twice." {
				t.Fatalf("twice: %v %v %d %q", v.Twice[q], v.Twice[o], v.Kinds[kd].Count, v.Status)
			}
			return
		}
		seen[kd] = q
	}
	t.Fatal("no domino shows in two places apart")
}

// TestIllegal: a place off the board, an unknown action, undo of nothing.
func TestIllegal(t *testing.T) {
	g := newOf(t, `{}`, 2)
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, `{"pair":-1}`)
	refuse(t, g, fmt.Sprintf(`{"pair":%d}`, g.p.places()))
	refuse(t, g, `{"pair":"1"}`)
	refuse(t, g, `{"jump":1}`)
	refuse(t, g, `{}`)
	for _, o := range []string{`{"set":5}`, `{"set":9}`, `{"level":"wild"}`, `{"set":"4"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestHintsSolve: hints alone solve every set; each names a cell and a reason in one sentence, and counts in the
// record. A wrong domino goes first.
func TestHintsSolve(t *testing.T) {
	for _, k := range []int{3, 4, 6} {
		g := newOf(t, fmt.Sprintf(`{"set":%d,"level":"hard"}`, k), uint64(k))
		wrong := -1
		for q, ok := range g.sol {
			if !ok {
				wrong = q
				break
			}
		}
		act(t, g, fmt.Sprintf(`{"pair":%d}`, wrong))
		act(t, g, `{"hint":true}`)
		v := g.View().(view)
		if a, _ := g.p.cells(wrong); v.Hint != a || g.Marks[wrong] != 0 || !strings.Contains(v.Why, "does not fit") {
			t.Fatalf("the first hint: cell %d why %q, want the wrong domino %d taken away", v.Hint, v.Why, wrong)
		}
		ifs := 0
		for n := 0; !g.Solved(); n++ {
			if n > len(g.Nums) {
				t.Fatalf("set %d: no end after %d hints", k, n)
			}
			act(t, g, `{"hint":true}`)
			v := g.View().(view)
			if v.Hint < 0 || v.Why == "" || strings.Count(v.Why, ".") != 1 {
				t.Fatalf("hint %d: cell %d why %q", n, v.Hint, v.Why)
			}
			if v.Why == reasons[whyIf] {
				ifs++
			}
		}
		if ifs == 0 {
			t.Fatalf("set %d hard: no hint names a what-if", k)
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
	a := newOf(t, `{"set":6,"level":"hard","today":true}`, 1)
	b := newOf(t, `{"set":6,"level":"hard","today":true}`, 99)
	if a.Day != "2026-12-08" || fmt.Sprint(a.Nums) != fmt.Sprint(b.Nums) {
		t.Fatalf("today on two tablets: %s %v / %v", a.Day, a.Nums, b.Nums)
	}
	now = func() time.Time { return time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC) }
	c := newOf(t, `{"set":6,"level":"hard","today":true}`, 1)
	if fmt.Sprint(a.Nums) == fmt.Sprint(c.Nums) {
		t.Fatal("the next day gives the same puzzle")
	}
	if v := c.View().(view); v.Day != "2026-12-09" {
		t.Fatalf("the view's day %q", v.Day)
	}
}

// TestSaveLoad: a game in play loads back the same; the hint mark is not kept.
func TestSaveLoad(t *testing.T) {
	g := newOf(t, `{"set":6,"level":"hard"}`, 5)
	act(t, g, `{"hint":true}`)
	act(t, g, `{"hint":true}`)
	act(t, g, `{"pair":0}`)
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
	g := newOf(t, `{"set":4}`, 7)
	act(t, g, `{"pair":0}`)
	b, _ := g.Save()
	var m map[string]any
	json.Unmarshal(b, &m)
	cases := map[string]func(m map[string]any){
		"set":        func(m map[string]any) { m["set"] = 6 },
		"big set":    func(m map[string]any) { m["set"] = 1e9 },
		"level":      func(m map[string]any) { m["level"] = "wild" },
		"day":        func(m map[string]any) { m["day"] = "yesterday" },
		"nums":       func(m map[string]any) { m["nums"] = []int{1, 2} },
		"num value":  func(m map[string]any) { m["nums"].([]any)[0] = 9 },
		"negative":   func(m map[string]any) { m["nums"].([]any)[0] = -1 },
		"not a set":  func(m map[string]any) { n := m["nums"].([]any); n[0] = (int(n[0].(float64)) + 1) % 5 },
		"marks":      func(m map[string]any) { m["marks"] = []int{1} },
		"mark value": func(m map[string]any) { m["marks"].([]any)[0] = 2 },
		"overlap":    func(m map[string]any) { m["marks"].([]any)[1] = 1 },
		"undo place": func(m map[string]any) { m["undo"] = [][]int{{999}} },
		"undo empty": func(m map[string]any) { m["undo"] = [][]int{{}} },
		"undo long":  func(m map[string]any) { m["undo"] = [][]int{{1, 2, 3, 4}} },
		"many undo": func(m map[string]any) {
			u := make([][]int, maxUndo+1)
			for k := range u {
				u[k] = []int{0}
			}
			m["undo"] = u
		},
		"mistakes": func(m map[string]any) { m["mistakes"] = -3 },
		"hints":    func(m map[string]any) { m["hints"] = 1e12 },
		"extra":    func(m map[string]any) { m["sol"] = []int{1} },
	}
	for name, f := range cases {
		var c map[string]any
		json.Unmarshal(b, &c)
		f(c)
		bad, _ := json.Marshal(c)
		if _, err := load(bad); err == nil {
			t.Errorf("%s: the hostile save loaded", name)
		}
	}
	// Two numbers swapped still make a full set; the save loads only when that grid has one answer.
	var c map[string]any
	json.Unmarshal(b, &c)
	n := c["nums"].([]any)
	for i := 1; i < len(n); i++ {
		if n[i] != n[0] {
			n[0], n[i] = n[i], n[0]
			break
		}
	}
	bad, _ := json.Marshal(c)
	if h, err := load(bad); err == nil {
		if cnt, _ := countAnswers(4, h.(*state).Nums, 2); cnt != 1 {
			t.Errorf("a swapped grid with %d answers loaded", cnt)
		}
	}
	for _, s := range []string{``, `null`, `[]`, `{"set":4`, strings.Repeat(`[`, 3000), `{"set":4,"nums":[` + strings.Repeat(`1,`, 200000) + `1]}`} {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%.30q loaded", s)
		}
	}
}
