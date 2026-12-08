package dicesheets

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func newOf(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 3))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

func refuse(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	before, _ := g.Save()
	if err := g.ActFor(seat, json.RawMessage(a)); err == nil {
		t.Fatalf("seat %d %s: taken, want a refusal", seat, a)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("seat %d %s: refused, but the game changed", seat, a)
	}
}

func write(cell, n int) string { return fmt.Sprintf(`{"write":{"cell":%d,"n":%d}}`, cell, n) }

// free: the first free cell of seat's sheet.
func free(g *state, seat int) int {
	for c, n := range g.Sheet[seat] {
		if n == 0 {
			return c
		}
	}
	return -1
}

func viewOf(t *testing.T, g *state, seat int) (view, string) {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckView(b); err != nil {
		t.Fatalf("seat %d: own view fails the check: %v\n%s", seat, err, b)
	}
	var v view
	if err := kit.Decode(b, &v); err != nil {
		t.Fatal(err)
	}
	return v, string(b)
}

func saved(t *testing.T, g *state) *state {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := load(b)
	if err != nil {
		t.Fatalf("own save does not load: %v\n%s", err, b)
	}
	if b2, _ := h.Save(); string(b) != string(b2) {
		t.Fatalf("save changed on load:\n%s\n%s", b, b2)
	}
	if h.(*state).Dice() != g.Dice() {
		t.Fatal("the roll changed on load")
	}
	return h.(*state)
}

func TestPatterns(t *testing.T) {
	cases := map[[4]int]int{
		{1, 3, 5, 6}: Nothing,
		{2, 5, 2, 6}: Pair,
		{2, 2, 5, 5}: Pair, // two pairs score as one pair
		{4, 2, 3, 6}: RunThree,
		{3, 3, 4, 5}: RunThree, // a run beats a pair
		{6, 1, 6, 6}: ThreeAlike,
		{3, 6, 4, 5}: RunFour,
		{1, 4, 2, 3}: RunFour,
		{5, 5, 5, 5}: FourAlike,
	}
	for ns, want := range cases {
		if got := pattern(ns); got != want {
			t.Errorf("%v: %s, want %s", ns, Names[got], Names[want])
		}
	}
	var sheet [Cells]int
	for c := range sheet {
		sheet[c] = c/4 + 1 // rows 1111, 2222, ...: four alike; columns 1234: run of 4
	}
	if got := total(&sheet); got != 4*Points[FourAlike]+4*Points[RunFour] {
		t.Fatalf("total %d", got)
	}
	sheet[0] = 0
	if got := total(&sheet); got != 3*Points[FourAlike]+3*Points[RunFour] {
		t.Fatalf("open lines score: %d", got)
	}
	// The potential of an empty line is the mean over every fill.
	sum := 0
	for i := range 1296 {
		sum += Points[pattern([4]int{1 + i%6, 1 + i/6%6, 1 + i/36%6, 1 + i/216})]
	}
	if p := potential[0]; math.Abs(p-float64(sum)/1296) > 1e-9 {
		t.Fatalf("potential %f, want %f", p, float64(sum)/1296)
	}
}

// TestAloneFillAndAgain: sixteen rounds fill the sheet; the view counts the total; again starts a new sheet.
func TestAloneFillAndAgain(t *testing.T) {
	g := newOf(t, `{}`, 1)
	if g.Mode != "alone" || g.Seats() != 1 {
		t.Fatal("alone by default")
	}
	seen := map[[3]int]bool{}
	for r := range Rounds {
		d := g.Dice()
		seen[d] = true
		refuse(t, g, 0, `{"again":true}`)
		act(t, g, 0, write(r, d[r%3]))
		if r%5 == 0 {
			g = saved(t, g)
		}
	}
	v, _ := viewOf(t, g, 0)
	if !v.Over || v.Mine.Total != total(&g.Sheet[0]) || v.Result != "" || v.Dice != [3]int{} {
		t.Fatalf("the end: %+v", v)
	}
	if len(seen) < 8 {
		t.Fatalf("the rolls repeat: %v", seen)
	}
	refuse(t, g, 0, write(0, 1))
	act(t, g, 0, `{"again":true}`)
	if v, _ := viewOf(t, g, 0); v.Over || v.Round != 0 || v.Mine.Cells != [Cells]int{} {
		t.Fatalf("again: %+v", v)
	}
	if g.Games != 1 {
		t.Fatal("games")
	}
}

func TestIllegalWrites(t *testing.T) {
	g := newOf(t, `{}`, 2)
	d := g.Dice()
	missing := 0
	for n := 1; n <= 6; n++ {
		if n != d[0] && n != d[1] && n != d[2] {
			missing = n
		}
	}
	refuse(t, g, 0, write(0, missing))
	refuse(t, g, 0, write(0, 0))
	refuse(t, g, 0, write(0, 7))
	refuse(t, g, 0, write(-1, d[0]))
	refuse(t, g, 0, write(16, d[0]))
	refuse(t, g, 0, `{"write":{"cell":"0","n":1}}`)
	refuse(t, g, 0, `{"write":{"cell":0,"n":1},"again":true}`)
	refuse(t, g, 0, `{"roll":true}`)
	refuse(t, g, 0, `{}`)
	refuse(t, g, 0, `[]`)
	act(t, g, 0, write(5, d[1]))
	refuse(t, g, 0, write(5, g.Dice()[0])) // that cell holds a number
}

// TestSameRollAfterLoad: the roll comes from the seed in the save: a load does not give a new roll.
func TestSameRollAfterLoad(t *testing.T) {
	g := newOf(t, `{"mode":"linked"}`, 3)
	act(t, g, 0, write(0, g.Dice()[0]))
	h := saved(t, g)
	act(t, h, 1, write(3, h.Dice()[2]))
	act(t, g, 1, write(3, g.Dice()[2]))
	if g.Dice() != h.Dice() || g.Round != 1 {
		t.Fatal("two copies of one game roll apart")
	}
}

// TestTwoTabletsSecrecy: a seat sees the other sheet only at the end; before that only that the other wrote.
func TestTwoTabletsSecrecy(t *testing.T) {
	g := newOf(t, `{"mode":"linked"}`, 4)
	if g.Seats() != 2 {
		t.Fatal("two seats")
	}
	for r := range Rounds {
		d := g.Dice()
		act(t, g, 0, write(free(g, 0), d[0]))
		v1, b1 := viewOf(t, g, 1)
		if !v1.OtherIn || v1.In || v1.Theirs.Cells != [Cells]int{} || v1.Result != "" {
			t.Fatalf("round %d: seat 1 sees %s", r, b1)
		}
		if !strings.Contains(b1, `"theirs":{"cells":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]`) {
			t.Fatalf("round %d: seat 1 sees seat 0's sheet: %s", r, b1)
		}
		refuse(t, g, 0, write(free(g, 0), d[0])) // one number a round
		if r == Rounds-1 {
			if over, _ := g.Outcome(); over {
				t.Fatal("over with one number missing")
			}
		}
		act(t, g, 1, write(15-r, d[2])) // seat 1 fills from the end
		if r%4 == 1 {
			g = saved(t, g)
		}
	}
	v0, _ := viewOf(t, g, 0)
	v1, _ := viewOf(t, g, 1)
	if !v0.Over || v0.Theirs.Cells != g.Sheet[1] || v1.Theirs.Cells != g.Sheet[0] {
		t.Fatalf("the end hides a sheet: %+v", v0)
	}
	over, w := g.Outcome()
	want := kit.Lead(total(&g.Sheet[0]), total(&g.Sheet[1]))
	if !over || w != want {
		t.Fatalf("outcome %v %d, want %d", over, w, want)
	}
	res := map[int][2]string{0: {"win", "loss"}, 1: {"loss", "win"}, -1: {"draw", "draw"}}[want]
	if v0.Result != res[0] || v1.Result != res[1] {
		t.Fatalf("results %q %q", v0.Result, v1.Result)
	}
	// Again waits for both.
	act(t, g, 0, `{"again":true}`)
	refuse(t, g, 0, `{"again":true}`)
	if v, _ := viewOf(t, g, 1); !v.TheyAgain || !v.Over {
		t.Fatal("again of one")
	}
	act(t, g, 1, `{"again":true}`)
	if v, _ := viewOf(t, g, 0); v.Over || v.Round != 0 {
		t.Fatal("again of both")
	}
}

// TestHostileSeat: seats out of range, a second number in one round, wrong types, huge text; a seat writes only
// on its own sheet.
func TestHostileSeat(t *testing.T) {
	g := newOf(t, `{"mode":"linked"}`, 5)
	d := g.Dice()
	refuse(t, g, 2, write(0, d[0]))
	refuse(t, g, -1, write(0, d[0]))
	refuse(t, g, 0, `{"write":"`+strings.Repeat("x", 100000)+`"}`)
	refuse(t, g, 0, `{"write":{"cell":0,"n":1,"seat":1}}`)
	refuse(t, g, 0, `{"seat":1,"write":{"cell":0,"n":1}}`)
	refuse(t, g, 0, `{"write":{"cell":1e300,"n":1}}`)
	act(t, g, 1, write(7, d[0]))
	if g.Sheet[0] != [Cells]int{} || g.Sheet[1][7] != d[0] {
		t.Fatal("seat 1's number went to the wrong sheet")
	}
	refuse(t, g, 1, write(8, d[0])) // the other has not written: no second number
	refuse(t, g, 1, `{"again":true}`)
	// Against the tablet the tablet's seat is not open to the screen.
	h := newOf(t, `{"mode":"tablet","level":2}`, 6)
	refuse(t, h, 1, write(0, h.Dice()[0]))
}

func TestSettings(t *testing.T) {
	for _, o := range []string{`{"mode":"tablet","level":4}`, `{"mode":"tablet","level":-1}`, `{"mode":"x"}`,
		`{"mode":"tablet","level":"2"}`, `{"evil":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("%s: taken", o)
		}
	}
	// The page sends its level with every way; only against the tablet it counts.
	if g := newOf(t, `{"mode":"linked","level":2}`, 1); g.Level != 0 || g.Seats() != 2 {
		t.Fatal("linked with a level")
	}
	// "Against the tablet" at level "Alone" is the record game.
	if g := newOf(t, `{"mode":"tablet","level":0}`, 1); g.Mode != "alone" || g.Seats() != 1 {
		t.Fatal("tablet level 0")
	}
}

// runThink runs the tablet's job the way the helper does: job outside, apply under the lock.
func runThink(t *testing.T, g *state) bool {
	t.Helper()
	job := g.Think()
	if job == nil {
		return false
	}
	apply := job(context.Background())
	if apply == nil {
		t.Fatal("no apply")
	}
	before, _ := g.Save()
	apply()
	if after, _ := g.Save(); string(after) == string(before) {
		t.Fatal("the tablet's step changed nothing")
	}
	return true
}

// TestAgainstTheTablet plays whole games at each level; the tablet writes once a round, never for the player.
func TestAgainstTheTablet(t *testing.T) {
	keep := pause
	pause = 0
	defer func() { pause = keep }()
	for level := 1; level <= levels; level++ {
		g := newOf(t, fmt.Sprintf(`{"mode":"tablet","level":%d}`, level), uint64(level))
		for r := range Rounds {
			if !runThink(t, g) {
				t.Fatalf("level %d round %d: the tablet does not write", level, r)
			}
			if g.Think() != nil {
				t.Fatal("the tablet writes twice in a round")
			}
			v, b := viewOf(t, g, 0)
			if !v.OtherIn {
				t.Fatal("no tick for the tablet's number")
			}
			if v.Theirs.Cells != [Cells]int{} {
				t.Fatalf("the tablet's sheet shows early: %s", b)
			}
			act(t, g, 0, write(free(g, 0), g.Dice()[1]))
			if r == 7 {
				g = saved(t, g)
			}
		}
		if g.Think() != nil {
			t.Fatal("the tablet thinks after the end")
		}
		v, _ := viewOf(t, g, 0)
		if !v.Over || v.Result == "" || v.Wins[0]+v.Wins[1] > 1 {
			t.Fatalf("level %d: the end %+v", level, v)
		}
	}
	// The player first, the tablet after: the round rolls when the tablet wrote.
	g := newOf(t, `{"mode":"tablet","level":1}`, 9)
	act(t, g, 0, write(0, g.Dice()[0]))
	if g.Round != 0 || !runThink(t, g) || g.Round != 1 {
		t.Fatal("player first")
	}
}

// TestThinkIsDroppedWhenTheGameMoved: a late answer of the tablet does nothing after an again.
func TestThinkIsDroppedWhenTheGameMoved(t *testing.T) {
	keep := pause
	pause = 0
	defer func() { pause = keep }()
	g := newOf(t, `{"mode":"tablet","level":2}`, 10)
	job := g.Think()
	runThink(t, g)
	before, _ := g.Save()
	job(context.Background())()
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatal("a stale answer was written")
	}
}

// TestTabletNeverIllegal: over many random positions every level gives a free cell and a number of the roll.
func TestTabletNeverIllegal(t *testing.T) {
	r := kit.Rand(77, 1)
	for i := range 3000 {
		var sheet [Cells]int
		fill := r.IntN(Cells)
		for _, c := range r.Perm(Cells)[:fill] {
			sheet[c] = 1 + r.IntN(6)
		}
		d := roll3(r)
		level := 1 + i%2
		if i%30 == 0 {
			level = 3
		}
		m, _ := choose(sheet, d, level, r)
		if m.cell < 0 || m.cell >= Cells || sheet[m.cell] != 0 || (m.n != d[0] && m.n != d[1] && m.n != d[2]) {
			t.Fatalf("level %d: %+v on %v with %v", level, m, sheet, d)
		}
	}
}

// TestTabletWork holds the cap of level 3 (a count of playouts, not a clock) and logs its time on the first
// round, the round with the most moves. The tablet has one slow arm64 core: allow 3 s there; here 1 s.
func TestTabletWork(t *testing.T) {
	r := kit.Rand(5, 5)
	var worst time.Duration
	for i := range 5 {
		start := time.Now()
		_, work := choose([Cells]int{}, [3]int{1 + i, 3, 6}, 3, r)
		if took := time.Since(start); took > worst {
			worst = took
		}
		if work > Playouts || work < Playouts*9/10 {
			t.Fatalf("level 3 did %d playouts, cap %d", work, Playouts)
		}
	}
	t.Logf("level 3, empty sheet, worst of 5: %v for %d playouts", worst, Playouts)
	if worst > time.Second {
		t.Errorf("level 3 takes %v here", worst)
	}
}

func TestHostileSave(t *testing.T) {
	g := newOf(t, `{"mode":"linked"}`, 14)
	d := g.Dice()
	act(t, g, 0, write(0, d[0]))
	act(t, g, 1, write(1, d[1]))
	act(t, g, 0, write(2, g.Dice()[0]))
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	s := string(good)
	cases := map[string]string{
		"mode":      strings.Replace(s, `"mode":"linked"`, `"mode":"three"`, 1),
		"level":     strings.Replace(s, `"level":0`, `"level":2`, 1),
		"round":     strings.Replace(s, `"round":1`, `"round":2`, 1),
		"round<0":   strings.Replace(s, `"round":1`, `"round":-1`, 1),
		"round big": strings.Replace(s, `"round":1`, `"round":99999999999`, 1),
		"cell 7":    strings.Replace(s, `"sheet":[[`+itoa(g.Sheet[0][0]), `"sheet":[[7`, 1),
		"cell -1":   strings.Replace(s, `"sheet":[[`+itoa(g.Sheet[0][0]), `"sheet":[[-1`, 1),
		"in":        strings.Replace(s, `"in":[true,false]`, `"in":[false,false]`, 1),
		"in both":   strings.Replace(s, `"in":[true,false]`, `"in":[true,true]`, 1),
		"again":     strings.Replace(s, `"again":[false,false]`, `"again":[true,false]`, 1),
		"wins":      strings.Replace(s, `"wins":[0,0]`, `"wins":[-3,0]`, 1),
		"games":     strings.Replace(s, `"games":0`, `"games":-1`, 1),
		"cells":     strings.Replace(s, `"sheet":[[`, `"sheet":[[1,`, 1),
		"sheets":    strings.Replace(s, `"sheet":[[`, `"sheet":[[0],[`, 1),
		"field":     strings.Replace(s, `{"mode"`, `{"x":1,"mode"`, 1),
		"trailing":  s + "{}",
		"type":      strings.Replace(s, `"round":1`, `"round":"1"`, 1),
		"empty":     `{}`,
	}
	for name, c := range cases {
		if c == s {
			t.Fatalf("%s: the case changed nothing", name)
		}
		if _, err := load([]byte(c)); err == nil {
			t.Errorf("%s: a hostile save loads", name)
		}
	}
	// Alone: the second sheet must stay empty.
	a := newOf(t, `{}`, 15)
	b, _ := a.Save()
	bad := strings.Replace(string(b), `"sheet":[[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0`, `"sheet":[[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[3`, 1)
	if bad == string(b) {
		t.Fatal("alone case changed nothing")
	}
	if _, err := load([]byte(bad)); err == nil {
		t.Error("alone with a second sheet loads")
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func TestCheckViewRejects(t *testing.T) {
	g := newOf(t, `{"mode":"linked"}`, 16)
	_, s := viewOf(t, g, 0)
	cases := map[string]string{
		"early sheet": strings.Replace(s, `"theirs":{"cells":[0`, `"theirs":{"cells":[3`, 1),
		"die":         strings.Replace(s, `"dice":[`, `"dice":[9,`, 1),
		"result":      strings.Replace(s, `"result":""`, `"result":"win"`, 1),
		"mode":        strings.Replace(s, `"mode":"linked"`, `"mode":"x"`, 1),
		"cell":        strings.Replace(s, `"mine":{"cells":[0`, `"mine":{"cells":[8`, 1),
		"line":        strings.Replace(s, `"lines":[-1`, `"lines":[9`, 1),
		"points":      strings.Replace(s, `"points":[0,1`, `"points":[0,100`, 1),
		"field":       strings.Replace(s, `{"mode"`, `{"evil":1,"mode"`, 1),
		"text":        strings.Replace(s, `"result":""`, `"result":"<b>`+strings.Repeat("x", 9000)+`"`, 1),
	}
	for name, c := range cases {
		if c == s {
			t.Fatalf("%s: the case changed nothing", name)
		}
		if err := CheckView(json.RawMessage(c)); err == nil {
			t.Errorf("%s: a bad view passes", name)
		}
	}
}
