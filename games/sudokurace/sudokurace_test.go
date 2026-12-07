package sudokurace

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"gamespaper/games/sudoku"
	"gamespaper/kit"
)

// clock is a test clock: the game reads it through g.now.
type clock struct{ t time.Time }

func (c *clock) now() time.Time           { return c.t }
func (c *clock) add(d time.Duration)      { c.t = c.t.Add(d) }
func (c *clock) addCells(g *state, n int) { c.add(time.Duration(int64(n)*g.pace()) * time.Millisecond) }
func setAct(i, n int) string              { return fmt.Sprintf(`{"set":{"i":%d,"n":%d}}`, i, n) }
func noteAct(i, n int) string             { return fmt.Sprintf(`{"note":{"i":%d,"n":%d}}`, i, n) }
func viewOf(g *state, s int) view         { return g.ViewFor(s).(view) }
func enc(x any) string                    { b, _ := json.Marshal(x); return string(b) }

func mk(t *testing.T, opts string, seed uint64) (*state, *clock) {
	t.Helper()
	c := &clock{time.Unix(1_800_000_000, 0)}
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 1))
	if err != nil {
		t.Fatal(err)
	}
	s := g.(*state)
	s.now = c.now
	s.started = c.t
	return s, c
}

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

func refused(t *testing.T, g *state, seat int, a, want string) {
	t.Helper()
	before, _ := g.Save()
	err := g.ActFor(seat, json.RawMessage(a))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("seat %d %s: got %v, want an error with %q", seat, a, err, want)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s changed the game although it was refused", a)
	}
}

// fill writes the solution into seat s's grid, all but the last empty cell; it returns that cell.
func fill(t *testing.T, g *state, s int) int {
	t.Helper()
	last := -1
	for i := range 81 {
		if g.Givens[i] == 0 {
			if last >= 0 {
				act(t, g, s, setAct(last, int(g.sol[last])))
			}
			last = i
		}
	}
	return last
}

func TestSettings(t *testing.T) {
	for _, o := range []string{`{"mode":"x"}`, `{"level":"expert"}`, `{"pace":4}`, `{"pace":0}`, `{"mode":"tablet","pace":-1}`,
		`{"level":"easy","extra":1}`, `[]`, `{"level":"easy"}{}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Fatalf("settings %s were taken", o)
		}
	}
	for lv, want := range givens {
		g, _ := mk(t, `{"mode":"linked","level":"`+lv+`","pace":3}`, 5)
		n := 0
		for _, x := range g.Givens {
			if x != 0 {
				n++
			}
		}
		if g.Pace != 0 || g.Seats() != 2 || n < want || n > want+6 || g.Winner != -1 || g.Round != 1 {
			t.Fatalf("level %s: pace %d seats %d givens %d winner %d", lv, g.Pace, g.Seats(), n, g.Winner)
		}
		if _, k := sudoku.Solve(g.Givens, 2); k != 1 {
			t.Fatalf("level %s: the puzzle does not have one solution", lv)
		}
	}
	if g, _ := mk(t, `{}`, 1); g.Mode != "tablet" || g.Level != "easy" || g.Pace != 2 || g.Seats() != 1 {
		t.Fatalf("the defaults: %+v", g)
	}
}

func TestLinkedRace(t *testing.T) {
	g, _ := mk(t, `{"mode":"linked","level":"easy"}`, 2)
	given := 0
	for g.Givens[given] == 0 {
		given++
	}
	refused(t, g, 2, setAct(0, 1), "no such seat")
	refused(t, g, 0, setAct(given, 1), "given")
	refused(t, g, 0, setAct(81, 1), "no such cell")
	refused(t, g, 0, setAct(0, 10), "no such cell")
	refused(t, g, 0, `{"next":true}`, "not over")
	refused(t, g, 0, `{"set":{"i":0,"n":1},"next":true}`, "unknown action")
	refused(t, g, 0, `{"set":{"i":0,"n":1,"x":2}}`, "unknown action")
	refused(t, g, 0, `{"undo":true}`, "unknown action")

	last := fill(t, g, 0)
	// Seat 1 writes a few numbers; neither side sees the other's numbers, both see the counts.
	empties := []int{}
	for i := range 81 {
		if g.Givens[i] == 0 {
			empties = append(empties, i)
		}
	}
	act(t, g, 1, setAct(empties[0], int(g.sol[empties[0]])))
	act(t, g, 1, noteAct(empties[1], 4))
	refused(t, g, 1, noteAct(empties[0], 4), "empty cells")
	v0, v1 := viewOf(g, 0), viewOf(g, 1)
	if v0.Mine != g.empty()-1 || v0.Theirs != 1 || v1.Mine != 1 || v1.Theirs != g.empty()-1 || v0.Phase != "race" {
		t.Fatalf("counts: seat 0 %d/%d, seat 1 %d/%d", v0.Mine, v0.Theirs, v1.Mine, v1.Theirs)
	}
	if v1.Notes[empties[1]] != 1<<4 || v0.Notes[empties[1]] != 0 {
		t.Fatal("the notes belong to their own seat")
	}
	// A wrong last number fills the grid but does not win: a number repeats.
	wrong := int(g.sol[last])%9 + 1
	act(t, g, 0, setAct(last, wrong))
	v0 = viewOf(g, 0)
	if g.Winner != -1 || v0.Mine != g.empty() || len(v0.Clash) == 0 || !strings.Contains(v0.Status, "repeats") {
		t.Fatalf("a wrong full grid: winner %d, %+v", g.Winner, v0.Status)
	}
	act(t, g, 0, setAct(last, int(g.sol[last])))
	v0, v1 = viewOf(g, 0), viewOf(g, 1)
	if g.Winner != 0 || v0.Result != "win" || v1.Result != "loss" || v0.Phase != "over" || v0.MyWins != 1 || v1.TheirWins != 1 {
		t.Fatalf("the end: winner %d, %s %s", g.Winner, v0.Result, v1.Result)
	}
	if v1.Status != "The other player solved it first." || v0.Status != "You solved it first." {
		t.Fatalf("status: %q / %q", v0.Status, v1.Status)
	}
	refused(t, g, 1, setAct(empties[2], 1), "race is over")
	act(t, g, 1, `{"next":true}`)
	if g.Round != 1 || !viewOf(g, 0).TheyNext {
		t.Fatal("one press does not start the next race")
	}
	old := g.Givens
	act(t, g, 0, `{"next":true}`)
	if g.Round != 2 || g.Winner != -1 || g.Givens == old || g.Cells != [2][81]int8{} || g.Wins != [2]int{1, 0} {
		t.Fatalf("the next race: round %d winner %d", g.Round, g.Winner)
	}
}

// The tablet fills one cell per pace on a clock that runs only while the game is open. Its ticks change no
// save: a race against the tablet saves only on the player's own entries and when the game closes.
func TestTabletClock(t *testing.T) {
	g, c := mk(t, `{"level":"medium","pace":3}`, 3)
	if g.pace() != 13_000 {
		t.Fatalf("pace %d", g.pace())
	}
	saved, _ := g.Save()
	c.addCells(g, 5)
	c.add(time.Second)
	if v := viewOf(g, 0); v.Theirs != 5 {
		t.Fatalf("after 5 cells of time the tablet has %d", v.Theirs)
	}
	if now, _ := g.Save(); string(now) != string(saved) {
		t.Fatal("the clock changed the save")
	}
	g.Pause()
	c.add(time.Hour)
	if v := viewOf(g, 0); v.Theirs != 5 {
		t.Fatalf("the clock ran while the game was closed: %d", v.Theirs)
	}
	if g.Think() != nil {
		t.Fatal("the tablet thinks while the game is closed")
	}
	// A loaded game starts paused, with the time so far.
	b, _ := g.Save()
	lg, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	l := lg.(*state)
	l.now = c.now
	if l.running || l.tabletDone() != 5 {
		t.Fatalf("loaded: running %v, done %d", l.running, l.tabletDone())
	}
	l.Resume()
	c.addCells(l, l.empty()-6)
	if v := viewOf(l, 0); v.Theirs != l.empty()-1 || v.Phase != "race" {
		t.Fatalf("near the end the tablet has %d of %d", v.Theirs, l.empty())
	}
	c.addCells(l, 2)
	// The last cell is due: until settle runs the view shows one cell less; an entry of the player settles first.
	if v := viewOf(l, 0); v.Theirs != l.empty()-1 {
		t.Fatalf("the view showed the end before it was settled: %d", v.Theirs)
	}
	i := 0
	for l.Givens[i] != 0 {
		i++
	}
	refused2 := l.ActFor(0, json.RawMessage(setAct(i, 1)))
	if refused2 == nil || l.Winner != 1 || l.Wins[1] != 1 {
		t.Fatalf("an entry after the tablet's end: %v, winner %d", refused2, l.Winner)
	}
	v := viewOf(l, 0)
	if v.Result != "loss" || v.Theirs != l.empty() || v.Status != "The tablet solved it first." {
		t.Fatalf("the tablet's win: %+v", v.Status)
	}
	// After the race the clock stands still; next starts a new race at once against the tablet.
	c.add(time.Hour)
	if l.elapsed() != l.Elapsed {
		t.Fatal("the clock runs after the race")
	}
	act(t, l, 0, `{"next":true}`)
	if l.Round != 2 || l.Winner != -1 || l.tabletDone() != 0 {
		t.Fatalf("the next race: round %d, winner %d, tablet %d", l.Round, l.Winner, l.tabletDone())
	}
}

func TestPlayerBeatsTablet(t *testing.T) {
	g, c := mk(t, `{"level":"easy","pace":1}`, 4)
	last := fill(t, g, 0)
	c.addCells(g, 7)
	act(t, g, 0, setAct(last, int(g.sol[last])))
	v := viewOf(g, 0)
	if g.Winner != 0 || v.Result != "win" || v.Theirs != 7 || v.MyWins != 1 {
		t.Fatalf("the player's win: winner %d, tablet %d", g.Winner, v.Theirs)
	}
	c.add(time.Hour)
	if viewOf(g, 0).Theirs != 7 || g.Think() != nil {
		t.Fatal("the tablet goes on after the race")
	}
}

// Think waits for the next cell on the clock; a cancel drops it. The test clock does not move, so the real
// wait is made short by a fast pace.
func TestThink(t *testing.T) {
	g, c := mk(t, `{"level":"easy","pace":3}`, 6)
	c.add(time.Duration(g.pace()-5) * time.Millisecond)
	job := g.Think()
	if job == nil {
		t.Fatal("no job against the tablet")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	if job(ctx) != nil {
		t.Fatal("a cancelled wait gave a step")
	}
	job = g.Think()
	apply := job(context.Background())
	if apply == nil || time.Since(start) > 2*time.Second {
		t.Fatal("the wait for the next cell did not end")
	}
	c.add(10 * time.Millisecond)
	apply()
	if viewOf(g, 0).Theirs != 1 {
		t.Fatal("the tablet's first cell did not show")
	}
	l, _ := mk(t, `{"mode":"linked"}`, 6)
	if l.Think() != nil {
		t.Fatal("a linked race has no tablet")
	}
}

// TestSecrecy: a seat's view never holds the other seat's numbers or notes, in the race or after it. Two
// proofs, for both seats, at every step of whole races where both write right and wrong numbers and notes:
//
//  1. The search: the other grid and the other notes, written as the view writes them, are not in the
//     encoded view (when they hold something and differ from the seat's own).
//  2. Non-interference: the encoded view stays byte for byte the same when the other seat's numbers and notes
//     are replaced 20 times at each step by others with the same count of filled cells.
func TestSecrecy(t *testing.T) {
	steps := 0
	for seed := uint64(1); seed <= 12; seed++ {
		g, _ := mk(t, `{"mode":"linked","level":"`+[]string{"easy", "medium", "hard"}[seed%3]+`"}`, seed)
		rnd := kit.Rand(seed, 9)
		for races := 0; races < 2; {
			steps++
			for s := range 2 {
				checkSecret(t, g, s, rnd)
			}
			if g.Winner >= 0 {
				races++
				act(t, g, 0, `{"next":true}`)
				act(t, g, 1, `{"next":true}`)
				continue
			}
			// A step of either seat: mostly a right number in a cell that is not right yet, sometimes a wrong
			// number, a note or an erase anywhere.
			s := rnd.IntN(2)
			i := rnd.IntN(81)
			for g.Givens[i] != 0 {
				i = rnd.IntN(81)
			}
			switch r := rnd.IntN(20); {
			case r < 16:
				for g.Givens[i] != 0 || g.Cells[s][i] == g.sol[i] {
					i = (i + 1) % 81
				}
				act(t, g, s, setAct(i, int(g.sol[i])))
			case r < 18:
				act(t, g, s, setAct(i, 1+rnd.IntN(9)))
			case r < 19 && g.Cells[s][i] == 0:
				act(t, g, s, noteAct(i, 1+rnd.IntN(9)))
			default:
				act(t, g, s, setAct(i, 0))
			}
		}
	}
	t.Logf("checked both seats' views at %d steps", steps)
}

func checkSecret(t *testing.T, g *state, s int, rnd *rand.Rand) {
	t.Helper()
	o := 1 - s
	b := enc(g.ViewFor(s))
	// An empty grid or empty notes hold no secret, and they read like any other empty list: search the rest.
	if g.Cells[o] != g.Cells[s] && g.Cells[o] != [81]int8{} && strings.Contains(b, enc(g.Cells[o])) {
		t.Fatalf("seat %d's view holds the other grid: %s", s, b)
	}
	if g.Notes[o] != g.Notes[s] && g.Notes[o] != [81]uint16{} && strings.Contains(b, enc(g.Notes[o])) {
		t.Fatalf("seat %d's view holds the other notes: %s", s, b)
	}
	keepC, keepN := g.Cells[o], g.Notes[o]
	n := g.filled(o)
	for range 20 {
		// Other numbers in other cells, as many as before; other notes in the empty cells.
		g.Cells[o], g.Notes[o] = [81]int8{}, [81]uint16{}
		k := 0
		for _, i := range rnd.Perm(81) {
			if g.Givens[i] == 0 && k < n {
				g.Cells[o][i] = int8(1 + rnd.IntN(9))
				k++
			}
		}
		for i := range 81 {
			if g.Givens[i] == 0 && g.Cells[o][i] == 0 {
				g.Notes[o][i] = uint16(rnd.IntN(1<<9)) << 1
			}
		}
		if after := enc(g.ViewFor(s)); after != b {
			g.Cells[o], g.Notes[o] = keepC, keepN
			t.Fatalf("seat %d's view depends on the other grid:\n%s\n%s", s, b, after)
		}
	}
	g.Cells[o], g.Notes[o] = keepC, keepN
}

func TestHostileSave(t *testing.T) {
	g, _ := mk(t, `{"mode":"linked","level":"hard"}`, 7)
	i := 0
	for g.Givens[i] != 0 {
		i++
	}
	act(t, g, 0, setAct(i, 3))
	act(t, g, 1, noteAct(i, 5))
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("own save: %v", err)
	}
	mut := func(f func(m map[string]any)) string {
		var m map[string]any
		json.Unmarshal(good, &m)
		f(m)
		b, _ := json.Marshal(m)
		return string(b)
	}
	cells := func(m map[string]any) []any { return m["cells"].([]any)[0].([]any) }
	given := 0
	for g.Givens[given] == 0 {
		given++
	}
	bads := []string{
		`{}`, `[]`, string(good) + `{}`, `{"mode":"linked","level":"hard","x":1}`,
		mut(func(m map[string]any) { m["level"] = "expert" }),
		mut(func(m map[string]any) { m["pace"] = 2.0 }),
		mut(func(m map[string]any) { m["givens"] = append(m["givens"].([]any), 1.0) }),
		mut(func(m map[string]any) { m["givens"] = m["givens"].([]any)[:80] }),
		mut(func(m map[string]any) { m["givens"] = make([]any, 81) }),
		mut(func(m map[string]any) { m["cells"] = append(m["cells"].([]any), m["cells"].([]any)[0]) }),
		mut(func(m map[string]any) { m["cells"].([]any)[0] = cells(m)[:80] }),
		mut(func(m map[string]any) { cells(m)[i] = 10.0 }),
		mut(func(m map[string]any) { cells(m)[given] = 1.0 }),
		mut(func(m map[string]any) { m["notes"].([]any)[1].([]any)[i] = 1.0 }),
		mut(func(m map[string]any) { m["winner"] = 0.0 }), // the grid is not solved
		mut(func(m map[string]any) { m["winner"] = 2.0 }),
		mut(func(m map[string]any) { m["next"] = []any{true, false} }),
		mut(func(m map[string]any) { m["round"] = 0.0 }),
		mut(func(m map[string]any) { m["elapsed"] = -1.0 }),
		mut(func(m map[string]any) { m["wins"] = []any{-1.0, 0.0} }),
		mut(func(m map[string]any) {
			gv := m["givens"].([]any)
			gv[0], gv[1] = 5.0, 5.0 // a repeat: no solution
		}),
	}
	for _, b := range bads {
		if _, err := load([]byte(b)); err == nil {
			t.Fatalf("a hostile save loaded: %.300s", b)
		}
	}
	// Against the tablet, its own grid stays empty.
	tg, _ := mk(t, `{"pace":1}`, 7)
	tb, _ := tg.Save()
	if _, err := load(tb); err != nil {
		t.Fatalf("own tablet save: %v", err)
	}
	e := 0
	for tg.Givens[e] != 0 {
		e++
	}
	var m map[string]any
	json.Unmarshal(tb, &m)
	m["notes"].([]any)[1].([]any)[e] = 2.0
	b, _ := json.Marshal(m)
	if _, err := load(b); err == nil {
		t.Fatal("a tablet save with a second grid loaded")
	}
}

func TestCheckView(t *testing.T) {
	g, _ := mk(t, `{"mode":"linked"}`, 8)
	last := fill(t, g, 1)
	for s := range 2 {
		if err := CheckView([]byte(enc(g.ViewFor(s)))); err != nil {
			t.Fatalf("own view refused: %v", err)
		}
	}
	act(t, g, 1, setAct(last, int(g.sol[last])))
	for s := range 2 {
		if err := CheckView([]byte(enc(g.ViewFor(s)))); err != nil {
			t.Fatalf("own view after the race refused: %v", err)
		}
	}
	good := enc(g.ViewFor(0))
	bads := []string{
		`{}`, `[]`, `{"phase":"race"}`, good + `{}`,
		strings.Replace(good, `"status"`, `"extra":1,"status"`, 1),
		strings.Replace(good, `"givens":[`, `"givens":[0,`, 1),
		strings.Replace(good, `"cells":[`, `"cells":[10,`, 1),
		strings.Replace(good, `"cells":[0,`, `"cells":[`, 1),
		strings.Replace(good, `"notes":[`, `"notes":[1,`, 1),
		strings.Replace(good, `"clash":[`, `"clash":[81,`, 1),
		strings.Replace(good, `"clash":[`, `"clash":[`+strings.Repeat("1,", 90), 1),
		strings.Replace(good, `"complete":[`, `"complete":[0,`, 1),
		strings.Replace(good, `"theirs":`, `"theirs":82,"x":`, 1),
		strings.Replace(good, `"level":"easy"`, `"level":"expert"`, 1),
		strings.Replace(good, `"phase":"over"`, `"phase":"lost"`, 1),
		strings.Replace(good, `"status":"`, `"status":"`+strings.Repeat("x", 400), 1),
	}
	for _, x := range bads {
		if x == good {
			t.Fatalf("a mutation did not apply")
		}
		if CheckView([]byte(x)) == nil {
			t.Fatalf("a hostile view passed: %.300s", x)
		}
	}
}
