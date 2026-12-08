package galaxies

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

// countAnswers counts the ways to split the board into galaxies, up to limit, by plain search: the cell with the
// fewest choices next, each dot whose half turn takes the cell to a cell that is free or already that dot's, both
// cells at once; a split is dropped when a galaxy can no longer be one piece. Places as in solver.go; it shares
// no code with the solver.
func countAnswers(n int, dots []int, limit int) (int, []int) {
	w := 2*n + 1
	owner := make([]int, n*n)
	for i := range owner {
		owner[i] = -1
	}
	mir := func(i, d int) int {
		y, x := dots[d]/w, dots[d]%w
		r, c := y-i/n-1, x-i%n-1
		if r < 0 || r >= n || c < 0 || c >= n {
			return -1
		}
		return r*n + c
	}
	var cores [][]int
	for d := range dots {
		y, x := dots[d]/w, dots[d]%w
		var core []int
		for r := 0; r < n; r++ {
			for c := 0; c < n; c++ {
				if 2*r+1-y <= 1 && y-2*r-1 <= 1 && 2*c+1-x <= 1 && x-2*c-1 <= 1 {
					core = append(core, r*n+c)
				}
			}
		}
		for _, i := range core {
			if owner[i] >= 0 {
				return 0, nil
			}
			owner[i] = d
		}
		cores = append(cores, core)
	}
	near := func(i int) []int {
		r, c := i/n, i%n
		var out []int
		if r > 0 {
			out = append(out, i-n)
		}
		if r < n-1 {
			out = append(out, i+n)
		}
		if c > 0 {
			out = append(out, i-1)
		}
		if c < n-1 {
			out = append(out, i+1)
		}
		return out
	}
	// whole: every galaxy can still be one piece: its cells reach its dot through cells free or its own.
	whole := func() bool {
		for d := range dots {
			seen := make([]bool, n*n)
			q := append([]int(nil), cores[d]...)
			for _, i := range q {
				seen[i] = true
			}
			for k := 0; k < len(q); k++ {
				for _, j := range near(q[k]) {
					if !seen[j] && (owner[j] < 0 || owner[j] == d) {
						seen[j] = true
						q = append(q, j)
					}
				}
			}
			for i, o := range owner {
				if o == d && !seen[i] {
					return false
				}
			}
		}
		return true
	}
	count := 0
	var first []int
	var rec func()
	rec = func() {
		if count >= limit || !whole() {
			return
		}
		best, bestOpts := -1, []int(nil)
		for i, o := range owner {
			if o >= 0 {
				continue
			}
			var opts []int
			for d := range dots {
				if m := mir(i, d); m >= 0 && (owner[m] < 0 || owner[m] == d) {
					opts = append(opts, d)
				}
			}
			if best < 0 || len(opts) < len(bestOpts) {
				best, bestOpts = i, opts
			}
		}
		if best < 0 {
			if count == 0 {
				first = append([]int(nil), owner...)
			}
			count++
			return
		}
		for _, d := range bestOpts {
			m := mir(best, d)
			was := owner[m]
			owner[best], owner[m] = d, d
			rec()
			owner[best], owner[m] = -1, was
		}
	}
	rec()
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

// TestEveryPuzzleHasOneAnswer: 200 puzzles a size (the levels in turn): the plain search finds exactly one split,
// the same the solver found, and the solver's score lies in the level's band.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	lvs := []string{"easy", "hard"}
	for _, n := range []int{7, 10} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			for seed := uint64(1); seed <= 200; seed++ {
				lv := lvs[seed%2]
				g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
				c, first := countAnswers(n, g.Dots, 2)
				if c != 1 {
					t.Fatalf("size %d seed %d: %d answers", n, seed, c)
				}
				if fmt.Sprint(first) != fmt.Sprint(g.owner) {
					t.Fatalf("size %d seed %d: the solver's answer differs", n, seed)
				}
				_, _, score, ok := Solve(g.p)
				if b := band(n, lv); !ok || score < b[0] || score > b[1] {
					t.Fatalf("size %d seed %d %s: solved %v with score %d", n, seed, lv, ok, score)
				}
			}
		})
	}
}

// TestSolverNeverClaimsTwo: on drafts the plain search finds boards with more than one split, and the solver
// claims none of them.
func TestSolverNeverClaimsTwo(t *testing.T) {
	many := 0
	for seed := uint64(1); seed <= 300; seed++ {
		p, own := draft(kit.Rand(seed, 3), 5)
		c, _ := countAnswers(5, p.dots, 2)
		if c == 0 {
			t.Fatalf("seed %d: the search misses the draft's own split %v", seed, own)
		}
		_, _, _, ok := Solve(p)
		if c > 1 {
			many++
			if ok {
				t.Fatalf("seed %d: two splits, but the solver says one", seed)
			}
		}
	}
	if many == 0 {
		t.Fatal("no board with two splits: the search does not see them")
	}
	t.Logf("%d of 300 small drafts have more than one split", many)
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

// TestPlayToTheEnd: the answer's walls solve the puzzle and fill every galaxy; then a wall is refused, Undo works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"size":7}`, 4)
	wrong := -1
	for k := range g.Walls {
		if g.right(k) == 0 && !g.blocked(k) {
			wrong = k
			break
		}
	}
	act(t, g, fmt.Sprintf(`{"wall":%d}`, wrong))
	act(t, g, fmt.Sprintf(`{"wall":%d}`, wrong)) // away again: no new mistake
	if g.Mistakes != 1 {
		t.Fatalf("a wrong wall: mistakes %d", g.Mistakes)
	}
	for k := range g.Walls {
		if g.right(k) == 1 {
			if g.Solved() {
				t.Fatal("solved before the last wall")
			}
			act(t, g, fmt.Sprintf(`{"wall":%d}`, k))
		}
	}
	if !g.Solved() {
		t.Fatal("every wall stands, not solved")
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Done != len(g.Dots) || v.Mistakes != 1 {
		t.Fatalf("view at the end: %+v", v)
	}
	for i, f := range v.Fill {
		if !f {
			t.Fatalf("cell %d not filled at the end", i)
		}
	}
	refuse(t, g, fmt.Sprintf(`{"wall":%d}`, wrong))
	refuse(t, g, `{"hint":true}`)
	act(t, g, `{"undo":true}`)
	if g.Solved() {
		t.Fatal("undo of the last wall: still solved")
	}
}

// TestIllegal: a wall through a dot, a wall off the board, an unknown action, undo of nothing.
func TestIllegal(t *testing.T) {
	g := newOf(t, `{}`, 2)
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, `{"wall":-1}`)
	refuse(t, g, fmt.Sprintf(`{"wall":%d}`, wallCount(7)))
	refuse(t, g, `{"wall":"1"}`)
	refuse(t, g, `{"jump":1}`)
	refuse(t, g, `{}`)
	through := 0
	for k := range g.Walls {
		if g.blocked(k) {
			through++
			refuse(t, g, fmt.Sprintf(`{"wall":%d}`, k))
		}
	}
	// A dot on a side or a corner makes at least one wall that cuts through it, in nearly every puzzle.
	for _, o := range []string{`{"size":8}`, `{"level":"wild"}`, `{"size":"7"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
	t.Logf("%d walls cut through a dot", through)
}

// TestFillShows: a galaxy closed by its walls fills, and its dot says done; a stray wall inside it takes that away.
func TestFillShows(t *testing.T) {
	g := newOf(t, `{"size":7}`, 3)
	n := g.Size
	// The walls of the galaxy of dot 0 only.

	for k := range g.Walls {
		a, b := cells(n, k)
		if g.right(k) == 1 && (g.owner[a] == 0 || g.owner[b] == 0) {
			act(t, g, fmt.Sprintf(`{"wall":%d}`, k))
		}
	}
	v := g.View().(view)
	if !v.Dots[0].Done || v.Done < 1 {
		t.Fatalf("galaxy 0 closed by its walls: done %v", v.Dots[0].Done)
	}
	for i, o := range g.owner {
		if (o == 0) != v.Fill[i] && o == 0 {
			t.Fatalf("cell %d of galaxy 0: fill %v", i, v.Fill[i])
		}
	}
	if v.Status != fmt.Sprintf("%d of %d galaxies done.", v.Done, len(g.Dots)) {
		t.Fatalf("status %q", v.Status)
	}
	// A wall inside the galaxy, if it has two cells side by side that a wall may part.
	for k := range g.Walls {
		a, b := cells(n, k)
		if g.owner[a] == 0 && g.owner[b] == 0 && !g.blocked(k) {
			act(t, g, fmt.Sprintf(`{"wall":%d}`, k))
			if g.View().(view).Dots[0].Done {
				t.Fatal("a wall inside a galaxy, still done")
			}
			return
		}
	}
}

// TestHintsSolve: hints alone solve every size; each names a cell and a reason in one sentence, and counts in the
// record. A wrong wall goes first.
func TestHintsSolve(t *testing.T) {
	for _, n := range []int{7, 10} {
		g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"hard"}`, n), uint64(n))
		wrong := -1
		for k := range g.Walls {
			if g.right(k) == 0 && !g.blocked(k) {
				wrong = k
				break
			}
		}
		act(t, g, fmt.Sprintf(`{"wall":%d}`, wrong))
		act(t, g, `{"hint":true}`)
		v := g.View().(view)
		if a, _ := cells(n, wrong); v.Hint != a || g.Walls[wrong] != 0 || !strings.Contains(v.Why, "does not fit") {
			t.Fatalf("the first hint: cell %d why %q, want the wrong wall %d taken away", v.Hint, v.Why, wrong)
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
			for _, w := range sides(n, v.Hint) {
				if g.Walls[w] != g.right(w) {
					t.Fatalf("hint %d: cell %d still has a wrong side", k, v.Hint)
				}
			}
		}
		v = g.View().(view)
		if v.Mistakes != 1+g.Hints {
			t.Fatalf("mistakes %d, hints %d: a hint counts as a mistake", v.Mistakes, g.Hints)
		}
		act(t, g, `{"undo":true}`)
		if v := g.View().(view); v.Hint != -1 || v.Solved {
			t.Fatalf("undo of the last hint: hint %d solved %v", v.Hint, v.Solved)
		}
	}
}

// TestTodayIsTheSameEverywhere: today's puzzle comes from the date: two tablets get the same, another day another.
func TestTodayIsTheSameEverywhere(t *testing.T) {
	defer func(f func() time.Time) { now = f }(now)
	now = func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) }
	a := newOf(t, `{"size":10,"level":"hard","today":true}`, 1)
	b := newOf(t, `{"size":10,"level":"hard","today":true}`, 99)
	if a.Day != "2026-12-08" || fmt.Sprint(a.Dots) != fmt.Sprint(b.Dots) {
		t.Fatalf("today on two tablets: %s %v / %v", a.Day, a.Dots, b.Dots)
	}
	now = func() time.Time { return time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC) }
	c := newOf(t, `{"size":10,"level":"hard","today":true}`, 1)
	if fmt.Sprint(a.Dots) == fmt.Sprint(c.Dots) {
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
	for k := range g.Walls {
		if !g.blocked(k) && g.Walls[k] == 0 {
			act(t, g, fmt.Sprintf(`{"wall":%d}`, k))
			break
		}
	}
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
	g := newOf(t, `{"size":7}`, 7)
	act(t, g, `{"hint":true}`)
	b, _ := g.Save()
	var m map[string]any
	json.Unmarshal(b, &m)
	blocked := -1
	for k := range g.Walls {
		if g.blocked(k) {
			blocked = k
			break
		}
	}
	cases := map[string]func(m map[string]any){
		"size":      func(m map[string]any) { m["size"] = 10 },
		"big size":  func(m map[string]any) { m["size"] = 1e9 },
		"level":     func(m map[string]any) { m["level"] = "wild" },
		"day":       func(m map[string]any) { m["day"] = "yesterday" },
		"no dots":   func(m map[string]any) { m["dots"] = []int{} },
		"dot off":   func(m map[string]any) { m["dots"].([]any)[0] = 0 },
		"dot far":   func(m map[string]any) { m["dots"].([]any)[len(m["dots"].([]any))-1] = 1e6 },
		"dot twice": func(m map[string]any) { m["dots"].([]any)[1] = m["dots"].([]any)[0] },
		"many dots": func(m map[string]any) {
			d := make([]int, 200)
			for k := range d {
				d[k] = 16 + k
			}
			m["dots"] = d
		},
		"one dot":    func(m map[string]any) { m["dots"] = m["dots"].([]any)[:1] },
		"walls":      func(m map[string]any) { m["walls"] = []int{1} },
		"wall value": func(m map[string]any) { m["walls"].([]any)[0] = 2 },
		"undo wall":  func(m map[string]any) { m["undo"] = [][]int{{999}} },
		"undo empty": func(m map[string]any) { m["undo"] = [][]int{{}} },
		"undo long":  func(m map[string]any) { m["undo"] = [][]int{{1, 2, 3, 4, 5}} },
		"many undo": func(m map[string]any) {
			u := make([][]int, maxUndo+1)
			for k := range u {
				u[k] = []int{0}
			}
			m["undo"] = u
		},
		"mistakes": func(m map[string]any) { m["mistakes"] = -3 },
		"hints":    func(m map[string]any) { m["hints"] = 1e12 },
		"extra":    func(m map[string]any) { m["owner"] = []int{1} },
	}
	if blocked >= 0 {
		cases["through"] = func(m map[string]any) { m["walls"].([]any)[blocked] = 1 }
		cases["undo through"] = func(m map[string]any) { m["undo"] = [][]int{{blocked}} }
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
	for _, s := range []string{``, `null`, `[]`, `{"size":7`, strings.Repeat(`[`, 3000), `{"size":7,"dots":[` + strings.Repeat(`1,`, 200000) + `1]}`} {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%.30q loaded", s)
		}
	}
}
