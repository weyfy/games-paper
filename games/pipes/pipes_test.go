package pipes

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

// countAnswers counts the ways to turn the pieces into one net without a loop or an open end, up to limit, by plain
// search: the pieces row by row, each turn that meets the piece above and the piece to the left, a union of the
// joins so far to drop a loop at once. It shares no rule with the solver.
func countAnswers(n int, shapes []int, limit int) (int, []int) {
	at := make([]int, n*n)
	count := 0
	var first []int
	var rec func(i int, set []int, joins int)
	rec = func(i int, set []int, joins int) {
		if count >= limit {
			return
		}
		if i == n*n {
			if joins == n*n-1 { // no loop and n*n-1 joins: one net
				if count == 0 {
					first = append([]int(nil), at...)
				}
				count++
			}
			return
		}
		r, c := i/n, i%n
		m := shapes[i]
		seen := map[int]bool{}
		for k := 0; k < 4; k++ {
			m = (m<<1 | m>>3) & 15
			if seen[m] {
				continue
			}
			seen[m] = true
			up, left := m&1 != 0, m&8 != 0
			if (r == 0 && up) || (c == 0 && left) || (r == n-1 && m&4 != 0) || (c == n-1 && m&2 != 0) {
				continue
			}
			if r > 0 && up != (at[i-n]&4 != 0) {
				continue
			}
			if c > 0 && left != (at[i-1]&2 != 0) {
				continue
			}
			s := append([]int(nil), set...)
			root := func(x int) int {
				for s[x] != x {
					x = s[x]
				}
				return x
			}
			ok, j := true, joins
			if up {
				a, b := root(i), root(i-n)
				ok = a != b
				s[a] = b
				j++
			}
			if ok && left {
				a, b := root(i), root(i-1)
				ok = a != b
				s[a] = b
				j++
			}
			if !ok {
				continue
			}
			at[i] = m
			rec(i+1, s, j)
		}
	}
	set := make([]int, n*n)
	for i := range set {
		set[i] = i
	}
	rec(0, set, 0)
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

// TestEveryPuzzleHasOneAnswer: 200 puzzles a size (the levels in turn): the plain search finds exactly one answer,
// the same the solver found, and the solver's score lies in the level's band.
func TestEveryPuzzleHasOneAnswer(t *testing.T) {
	lvs := []string{"easy", "medium", "hard"}
	for _, n := range []int{5, 7, 9} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			for seed := uint64(1); seed <= 200; seed++ {
				lv := lvs[seed%3]
				g := newOf(t, fmt.Sprintf(`{"size":%d,"level":%q}`, n, lv), seed)
				c, first := countAnswers(n, g.Masks, 2)
				if c != 1 {
					t.Fatalf("size %d seed %d: %d answers", n, seed, c)
				}
				if fmt.Sprint(first) != fmt.Sprint(g.sol) {
					t.Fatalf("size %d seed %d: the solver's answer differs", n, seed)
				}
				_, _, score, ok := Solve(n, g.Masks)
				if b := band(n, lv); !ok || score < b[0] || score > b[1] {
					t.Fatalf("size %d seed %d %s: solved %v with score %d", n, seed, lv, ok, score)
				}
				if g.Solved() {
					t.Fatalf("size %d seed %d: solved at the start", n, seed)
				}
			}
		})
	}
}

// TestSolverNeverClaimsTwo: on small random nets the plain search finds boards with more than one answer, and
// the solver claims none of them.
func TestSolverNeverClaimsTwo(t *testing.T) {
	many := 0
	for seed := uint64(1); seed <= 400; seed++ {
		n := 3 + int(seed%2)
		masks := tree(kit.Rand(seed, 3), n)
		c, _ := countAnswers(n, masks, 2)
		_, _, _, ok := Solve(n, masks)
		if c == 0 {
			t.Fatalf("seed %d: the search misses the net itself", seed)
		}
		if c > 1 {
			many++
			if ok {
				t.Fatalf("seed %d: two answers, but the solver says one", seed)
			}
		}
	}
	if many == 0 {
		t.Fatal("no board with two answers: the search does not see them")
	}
	t.Logf("%d of 400 small nets have more than one answer", many)
}

// TestGeneratorTime: the largest size at the hardest level stays far under 2 s a puzzle on this machine.
func TestGeneratorTime(t *testing.T) {
	var worst time.Duration
	for seed := uint64(1); seed <= 30; seed++ {
		t0 := time.Now()
		Generate(kit.Rand(seed, 9), 9, "hard")
		if d := time.Since(t0); d > worst {
			worst = d
		}
	}
	t.Logf("9 x 9 hard: slowest of 30 puzzles %v", worst)
	if worst > 2*time.Second {
		t.Fatalf("a puzzle took %v", worst)
	}
}

// turnable: a piece that looks different when turned.
func turnable(m int) bool { return ways(m) != 1<<m }

// TestPlayToTheEnd: turning each piece to its way solves the puzzle; then a turn is refused, Undo still works.
func TestPlayToTheEnd(t *testing.T) {
	g := newOf(t, `{"size":7,"level":"medium"}`, 4)
	// A right piece turned off its way is one mistake; turning it on round is none.
	right := -1
	for i, m := range g.Masks {
		if m == g.sol[i] && turnable(m) {
			right = i
			break
		}
	}
	if right < 0 {
		for i, m := range g.Masks {
			for m != g.sol[i] && turnable(m) {
				act(t, g, fmt.Sprintf(`{"turn":%d}`, i))
				m = g.Masks[i]
				right = i
			}
			if right >= 0 {
				break
			}
		}
	}
	before := g.Mistakes
	act(t, g, fmt.Sprintf(`{"turn":%d}`, right))
	if g.Mistakes != before+1 {
		t.Fatalf("a right piece turned away: mistakes %d", g.Mistakes)
	}
	for g.Masks[right] != g.sol[right] {
		act(t, g, fmt.Sprintf(`{"turn":%d}`, right))
	}
	if g.Mistakes != before+1 {
		t.Fatalf("turning it back: mistakes %d", g.Mistakes)
	}
	last := -1
	for i := range g.Masks {
		for g.Masks[i] != g.sol[i] {
			if g.Solved() {
				t.Fatal("solved before the last turn")
			}
			act(t, g, fmt.Sprintf(`{"turn":%d}`, i))
			last = i
		}
	}
	if !g.Solved() || last < 0 {
		t.Fatal("every piece faces its way, not solved")
	}
	v := g.View().(view)
	if !v.Solved || v.Status != "Solved." || v.Count != 49 || v.Mistakes != before+1 {
		t.Fatalf("view at the end: %+v", v)
	}
	for i, j := range v.Joined {
		if !j {
			t.Fatalf("piece %d not joined at the end", i)
		}
	}
	refuse(t, g, fmt.Sprintf(`{"turn":%d}`, right))
	refuse(t, g, `{"hint":true}`)
	act(t, g, `{"undo":true}`)
	if g.Solved() {
		t.Fatal("undo of the last turn: still solved")
	}
}

// TestIllegal: a piece off the board, a piece that looks the same every way, an unknown action, undo of nothing.
func TestIllegal(t *testing.T) {
	g := newOf(t, `{}`, 2)
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, `{"turn":-1}`)
	refuse(t, g, `{"turn":25}`)
	refuse(t, g, `{"turn":"1"}`)
	refuse(t, g, `{"jump":1}`)
	refuse(t, g, `{}`)
	g.Masks[3] = 15 // a cross looks the same every way
	refuse(t, g, `{"turn":3}`)
	for _, o := range []string{`{"size":6}`, `{"level":"wild"}`, `{"size":"5"}`, `{"colour":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new game %s was taken", o)
		}
	}
}

// TestJoinedShows: the view marks exactly the pieces the water reaches from the source.
func TestJoinedShows(t *testing.T) {
	g := newOf(t, `{"size":5}`, 3)
	src := source(5)
	for i := range g.Masks {
		for g.Masks[i] != g.sol[i] && (i == src || i == src-1 || i == src+1) {
			act(t, g, fmt.Sprintf(`{"turn":%d}`, i))
		}
	}
	v := g.View().(view)
	if !v.Joined[src] || v.Source != 12 {
		t.Fatalf("the source %d: joined %v", v.Source, v.Joined[src])
	}
	want := joined(5, g.Masks, src)
	if v.Count != len(want) {
		t.Fatalf("count %d, want %d", v.Count, len(want))
	}
	for _, i := range want {
		if !v.Joined[i] {
			t.Fatalf("piece %d is joined but not shown", i)
		}
	}
	if v.Status != fmt.Sprintf("%d of 25 pieces connected.", v.Count) {
		t.Fatalf("status %q", v.Status)
	}
}

// TestHintsSolve: hints alone solve every size; each names a piece and a reason in one sentence, and counts in
// the record.
func TestHintsSolve(t *testing.T) {
	for _, n := range []int{5, 7, 9} {
		g := newOf(t, fmt.Sprintf(`{"size":%d,"level":"hard"}`, n), uint64(n))
		for k := 0; !g.Solved(); k++ {
			if k > n*n {
				t.Fatalf("size %d: no end after %d hints", n, k)
			}
			act(t, g, `{"hint":true}`)
			v := g.View().(view)
			if v.Hint < 0 || g.Masks[v.Hint] != g.sol[v.Hint] || v.Why == "" || strings.Count(v.Why, ".") != 1 {
				t.Fatalf("hint %d: piece %d why %q", k, v.Hint, v.Why)
			}
		}
		v := g.View().(view)
		if v.Mistakes != g.Hints || v.Hint < 0 {
			t.Fatalf("mistakes %d, hints %d: a hint counts as a mistake", v.Mistakes, g.Hints)
		}
		act(t, g, `{"undo":true}`)
		if v := g.View().(view); v.Hint != -1 || v.Why != "" {
			t.Fatalf("after a move the hint mark goes: %d %q", v.Hint, v.Why)
		}
	}
}

// TestTodayIsTheSameEverywhere: today's puzzle comes from the date: two tablets get the same, another day another.
func TestTodayIsTheSameEverywhere(t *testing.T) {
	defer func(f func() time.Time) { now = f }(now)
	now = func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) }
	a := newOf(t, `{"size":7,"level":"medium","today":true}`, 1)
	b := newOf(t, `{"size":7,"level":"medium","today":true}`, 99)
	if a.Day != "2026-12-08" || fmt.Sprint(a.Masks) != fmt.Sprint(b.Masks) {
		t.Fatalf("today on two tablets: %s %v / %v", a.Day, a.Masks, b.Masks)
	}
	now = func() time.Time { return time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC) }
	c := newOf(t, `{"size":7,"level":"medium","today":true}`, 1)
	if fmt.Sprint(a.Masks) == fmt.Sprint(c.Masks) {
		t.Fatal("the next day gives the same puzzle")
	}
	if v := c.View().(view); v.Day != "2026-12-09" {
		t.Fatalf("the view's day %q", v.Day)
	}
}

// TestSaveLoad: a game in play loads back the same; the hint mark is not kept.
func TestSaveLoad(t *testing.T) {
	g := newOf(t, `{"size":9,"level":"hard"}`, 5)
	act(t, g, `{"hint":true}`)
	act(t, g, `{"hint":true}`)
	for i, m := range g.Masks {
		if turnable(m) {
			act(t, g, fmt.Sprintf(`{"turn":%d}`, i))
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
	g := newOf(t, `{"size":5}`, 7)
	act(t, g, `{"hint":true}`)
	b, _ := g.Save()
	var m map[string]any
	json.Unmarshal(b, &m)
	cases := map[string]func(m map[string]any){
		"size":       func(m map[string]any) { m["size"] = 7 },
		"big size":   func(m map[string]any) { m["size"] = 1e9 },
		"level":      func(m map[string]any) { m["level"] = "wild" },
		"day":        func(m map[string]any) { m["day"] = "yesterday" },
		"masks":      func(m map[string]any) { m["masks"] = []int{1, 2} },
		"empty cell": func(m map[string]any) { m["masks"].([]any)[0] = 0 },
		"mask value": func(m map[string]any) { m["masks"].([]any)[0] = 16 },
		"no answer":  func(m map[string]any) { m["masks"].([]any)[0] = 15 },
		"undo cell":  func(m map[string]any) { m["undo"] = []map[string]int{{"i": 99, "was": 1}} },
		"undo value": func(m map[string]any) { m["undo"] = []map[string]int{{"i": 0, "was": 0}} },
		"undo piece": func(m map[string]any) {
			i := int(m["undo"].([]any)[0].(map[string]any)["i"].(float64))
			w := 3
			if ways(int(m["masks"].([]any)[i].(float64)))&(1<<3) != 0 {
				w = 1
			}
			m["undo"].([]any)[0].(map[string]any)["was"] = w
		},
		"long undo": func(m map[string]any) {
			u := make([]map[string]int, maxUndo+1)
			for k := range u {
				u[k] = map[string]int{"i": 0, "was": int(m["masks"].([]any)[0].(float64))}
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
	for _, s := range []string{``, `null`, `[]`, `{"size":5`, strings.Repeat(`[`, 3000), `{"size":5,"masks":[` + strings.Repeat(`1,`, 200000) + `1]}`} {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%.30q loaded", s)
		}
	}
}
