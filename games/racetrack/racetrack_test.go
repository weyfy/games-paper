package racetrack

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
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

func pickOf(p int) string {
	a := acc(p)
	return fmt.Sprintf(`{"pick":{"dx":%d,"dy":%d}}`, a.X, a.Y)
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
		t.Fatalf("save changed in a round trip:\n%s\n%s", b, b2)
	}
	return h.(*state)
}

// draw prints a track for a failure message.
func draw(t *Track) string { return strings.Join(t.rows(), "\n") }

// Every drawn track: a start, a flag the car can reach, a long enough way, no part that touches another, and a
// way of few moves that the search finds within its cap.
func TestDrawnTracksAreGood(t *testing.T) {
	for n := 1; n <= Hand; n++ {
		tr, err := trackOf(fmt.Sprintf("t%d", n))
		if err != nil {
			t.Fatal(err)
		}
		if !tr.good() {
			t.Errorf("%v is not good (start %v, steps %d, touches %v):\n%s", tr, tr.Start, tr.Dist[idx(tr.Start)], tr.touches(), draw(tr))
			continue
		}
		moves, ok := shortest(tr)
		if !ok || moves < 6 || moves > 35 {
			t.Errorf("%v: fewest moves %d (found %v), want 6..35\n%s", tr, moves, ok, draw(tr))
		}
		t.Logf("%v: %d dots on the way, fewest moves %d", tr, tr.Dist[idx(tr.Start)], moves)
	}
}

// Today's track: 800 days from 2026 on, each good from a draft (the drawn stand-in never needed), different
// from day to day, and the same on a second build.
func TestTodaysTrack(t *testing.T) {
	day := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	seen := map[string]bool{}
	worst, most, few, many := time.Duration(0), 0, 99, 0
	for i := range 800 {
		d := day.AddDate(0, 0, i)
		id := "d" + d.Format("20060102")
		start := time.Now()
		tr, try := dailyTry(id, d)
		worst = max(worst, time.Since(start))
		most = max(most, try)
		if try < 0 || !tr.good() {
			t.Fatalf("%s: no draft stood\n%s", id, draw(tr))
		}
		again, err := trackOf(id)
		if err != nil || strings.Join(again.rows(), "") != strings.Join(tr.rows(), "") {
			t.Fatalf("%s: a second build differs (%v)", id, err)
		}
		seen[strings.Join(tr.rows(), "")] = true
		if i%40 == 0 {
			m, ok := shortest(tr)
			if !ok || m < 5 || m > 40 {
				t.Errorf("%s: fewest moves %d (%v)\n%s", id, m, ok, draw(tr))
			}
			few, many = min(few, m), max(many, m)
		}
	}
	if len(seen) < 790 {
		t.Errorf("only %d different tracks in 800 days", len(seen))
	}
	t.Logf("800 days: slowest build %v, most drafts %d, fewest moves %d..%d (every 40th day)", worst, most+1, few, many)
}

func TestTodayOption(t *testing.T) {
	old := now
	defer func() { now = old }()
	now = func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) }
	g := newOf(t, `{"track":"today"}`, 1)
	if g.Track != "d20261208" || g.trk.Name != "Today's track" {
		t.Fatalf("today: track %q %q", g.Track, g.trk.Name)
	}
	v, _ := viewOf(t, g, 0)
	if v.Track != "d20261208" {
		t.Fatalf("view track %q", v.Track)
	}
}

// A small test track: a corridor three dots high along y = 1..3 from x = 0 to 9, the flag at x = 9.
func corridor() *Track {
	t := &Track{ID: "t1", Name: "Test", W: 1}
	for x := range 10 {
		for y := 1; y <= 3; y++ {
			t.On[idx(pt{x, y})] = true
			t.Fin[idx(pt{x, y})] = x == 9
		}
	}
	t.Start = pt{0, 2}
	t.flood()
	return t
}

// The crash rule: the car stops on the last dot of its line on the track; the speed is 0 then.
func TestCrashRule(t *testing.T) {
	tr := corridor()
	end, crash, fin, _, _ := tr.drive(pt{2, 2}, pt{2, 3})
	if !crash || fin || end != (pt{3, 3}) {
		t.Fatalf("down out of the corridor: end %v crash %v fin %v, want a crash at (3,3)", end, crash, fin)
	}
	end, crash, _, _, _ = tr.drive(pt{2, 2}, pt{0, -2})
	if !crash || end != (pt{2, 1}) {
		t.Fatalf("up out: end %v crash %v, want (2,1)", end, crash)
	}
	end, crash, _, _, _ = tr.drive(pt{2, 2}, pt{3, 1})
	if crash || end != (pt{5, 3}) {
		t.Fatalf("a line on the track: end %v crash %v", end, crash)
	}
	end, _, fin, k, n := tr.drive(pt{6, 2}, pt{4, 0})
	if !fin || end != (pt{9, 2}) || k != 5 || n != 8 {
		t.Fatalf("over the flag: end %v fin %v at %d/%d, want (9,2) at 5/8", end, fin, k, n)
	}
	c := car{P: pt{2, 2}, V: pt{1, 2}, Path: []step{{At: pt{2, 2}}}}
	c.move(tr, 7) // +1 across, +0 down: speed (2, 2)
	if c.P != (pt{3, 3}) || c.V != (pt{}) || c.Crash != 1 || !c.Path[1].Crash || c.Wait != Penalty {
		t.Fatalf("crashed car: %+v", c)
	}
}

// A crash costs three moves. Alone the two missed moves go by at once; with two cars the other car drives
// alone while the crashed one waits, and the waiting seat can not pick.
func TestCrashWait(t *testing.T) {
	g := newOf(t, `{"track":"t1"}`, 1)
	// The start of Big bend faces up; three picks of +1 across run the car into the right edge.
	for g.cars[0].Crash == 0 {
		before := g.moves()
		act(t, g, 0, pickOf(7))
		if g.cars[0].Crash == 0 && g.moves() != before+1 {
			t.Fatalf("a move counted %d", g.moves()-before)
		}
		if g.cars[0].Crash == 1 && g.moves() != before+1+Penalty {
			t.Fatalf("a crash counted %d moves, want %d", g.moves()-before, 1+Penalty)
		}
		g = saved(t, g)
	}
	v, _ := viewOf(t, g, 0)
	if len(v.Rings) != 9 || v.Mine.Wait != 0 || len(v.Mine.Path) != len(g.Picks[0])+1 {
		t.Fatalf("after the crash alone: rings %d wait %d path %d", len(v.Rings), v.Mine.Wait, len(v.Mine.Path))
	}

	l := newOf(t, `{"mode":"linked","track":"t1"}`, 1)
	for l.cars[0].Crash == 0 {
		act(t, l, 0, pickOf(7))
		act(t, l, 1, pickOf(3))
	}
	for w := Penalty; w > 0; w-- {
		v, _ := viewOf(t, l, 0)
		if v.Mine.Wait != w || len(v.Rings) != 0 {
			t.Fatalf("waiting seat: wait %d rings %d, want %d and none", v.Mine.Wait, len(v.Rings), w)
		}
		refuse(t, l, 0, pickOf(4))
		before := l.moves()
		act(t, l, 1, pickOf(4))
		if l.moves() != before+1 {
			t.Fatal("the other car did not move at once")
		}
		l = saved(t, l)
	}
	act(t, l, 0, pickOf(4))
	if l.moves() != len(l.Picks[1]) || l.In[0] != true {
		t.Fatalf("after the wait both pick again: moves %d in %v", l.moves(), l.In)
	}
}

// Halves away from zero, for both signs: the line looks the same both ways.
func TestRoundDiv(t *testing.T) {
	for _, c := range [][3]int{{1, 2, 1}, {-1, 2, -1}, {3, 4, 1}, {-3, 4, -1}, {1, 4, 0}, {-1, 4, 0}, {5, 2, 3}, {-5, 2, -3}} {
		if got := roundDiv(c[0], c[1]); got != c[2] {
			t.Errorf("roundDiv(%d, %d) = %d, want %d", c[0], c[1], got, c[2])
		}
	}
}

func TestSettings(t *testing.T) {
	for _, o := range []string{`{"mode":"x"}`, `{"mode":"tablet","level":4}`, `{"track":"t9"}`,
		`{"track":"t0"}`, `{"track":"d20261341"}`, `{"track":"x"}`, `{"track":"t1","more":1}`, `{"level":"1"}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 2)); err == nil {
			t.Errorf("%s: taken", o)
		}
	}
	g := newOf(t, `{"mode":"tablet","level":0,"track":"t3"}`, 1)
	if g.Mode != "alone" || g.Track != "t3" {
		t.Fatalf("level 0 against the tablet: %s %s", g.Mode, g.Track)
	}
}

// Legal and illegal actions alone, and the race to the flag with the fewest moves.
func TestAloneRace(t *testing.T) {
	g := newOf(t, `{"track":"t2"}`, 5)
	for _, a := range []string{`{}`, `{"pick":{"dx":2,"dy":0}}`, `{"pick":{"dx":0,"dy":-2}}`, `{"pick":{"dx":"1","dy":0}}`,
		`{"pick":{"dx":0,"dy":0},"again":true}`, `{"again":true}`, `{"pick":{"dx":0,"dy":0,"x":1}}`, `{"turn":1}`,
		`{"pick":"` + strings.Repeat("x", 100000) + `"}`} {
		refuse(t, g, 0, a)
	}
	refuse(t, g, 1, pickOf(4))
	for !g.over() {
		p, _ := choose(g.trk, g.cars[0].P, g.cars[0].V, 3, nil)
		act(t, g, 0, pickOf(p))
		g = saved(t, g)
	}
	v, _ := viewOf(t, g, 0)
	if !v.Over || !v.Mine.Done || v.Moves != v.Fewest || v.Moves < 6 || len(v.Rings) != 0 {
		t.Fatalf("end: over %v done %v moves %d fewest %d rings %d", v.Over, v.Mine.Done, v.Moves, v.Fewest, len(v.Rings))
	}
	refuse(t, g, 0, pickOf(4))
	act(t, g, 0, `{"again":true}`)
	if g.over() || g.moves() != 0 || g.Games != 1 {
		t.Fatalf("again: over %v moves %d games %d", g.over(), g.moves(), g.Games)
	}
}

// The rings: nine, one a pick, each at place + speed + change, with the right kind.
func TestRings(t *testing.T) {
	g := newOf(t, `{"track":"t1"}`, 2)
	act(t, g, 0, pickOf(5)) // speed (0, 1)... from the start
	v, _ := viewOf(t, g, 0)
	if len(v.Rings) != 9 {
		t.Fatalf("%d rings", len(v.Rings))
	}
	for p, r := range v.Rings {
		a := acc(p)
		to := g.cars[0].P.add(g.cars[0].V).add(a)
		_, crash, fin, _, _ := g.trk.drive(g.cars[0].P, g.cars[0].V.add(a))
		kind := map[bool]int{true: 1}[crash] + map[bool]int{true: 2}[fin]
		if r.X != to.X || r.Y != to.Y || r.DX != a.X || r.DY != a.Y || r.Kind != kind {
			t.Fatalf("ring %d: %+v, want at %v kind %d", p, r, to, kind)
		}
	}
}

// Two tablets: both pick, then both move; a seat never sees the other pick before both are in, and a seat can
// not move the other car.
func TestLinkedPicksAreHidden(t *testing.T) {
	g := newOf(t, `{"mode":"linked","track":"t4"}`, 3)
	refuse(t, g, 2, pickOf(4))
	refuse(t, g, -1, pickOf(4))
	_, before := viewOf(t, g, 1)
	var seen []string
	for p := range 9 {
		h := saved(t, g)
		act(t, h, 0, pickOf(p))
		refuse(t, h, 0, pickOf(8-p)) // one pick a move
		_, s := viewOf(t, h, 1)
		seen = append(seen, s)
		if h.cars[0].P != g.cars[0].P {
			t.Fatalf("pick %d moved the car before the other picked", p)
		}
		mine, _ := viewOf(t, h, 0)
		if !mine.In || mine.Picked != p || len(mine.Rings) != 0 {
			t.Fatalf("own view after the pick: in %v picked %d rings %d", mine.In, mine.Picked, len(mine.Rings))
		}
	}
	for p := 1; p < 9; p++ {
		if seen[p] != seen[0] {
			t.Fatalf("seat 1 sees a difference between picks 0 and %d", p)
		}
	}
	if seen[0] == before || !strings.Contains(seen[0], `"otherIn":true`) || strings.Contains(seen[0], `"picked":8`) {
		t.Fatalf("seat 1 should see only that the other picked:\n%s", seen[0])
	}
	act(t, g, 0, pickOf(5))
	act(t, g, 1, pickOf(7))
	if g.moves() != 1 || g.cars[0].V != (pt{0, 1}) || g.cars[1].V != (pt{1, 0}) {
		t.Fatalf("after both picks: moves %d speeds %v %v", g.moves(), g.cars[0].V, g.cars[1].V)
	}
	// Play on to the end; both views agree on the result.
	r := rand.New(rand.NewPCG(1, 2))
	for !g.over() {
		for s := range 2 {
			if g.needs(s) && !g.over() {
				p, _ := choose(g.trk, g.cars[s].P, g.cars[s].V, 1+s, r)
				act(t, g, s, pickOf(p))
			}
		}
		g = saved(t, g)
	}
	a, _ := viewOf(t, g, 0)
	b, _ := viewOf(t, g, 1)
	want := map[string]string{"win": "loss", "loss": "win", "draw": "draw"}
	if a.Result == "" || want[a.Result] != b.Result {
		t.Fatalf("results %q and %q", a.Result, b.Result)
	}
	if over, w := g.Outcome(); !over || (w == 0) != (a.Result == "win") {
		t.Fatalf("outcome %v %d, view %q", over, w, a.Result)
	}
	act(t, g, 0, `{"again":true}`)
	refuse(t, g, 0, `{"again":true}`)
	if g.moves() == 0 && !g.over() {
		t.Fatal("one again started a new race")
	}
	act(t, g, 1, `{"again":true}`)
	if g.over() || g.moves() != 0 {
		t.Fatal("both again: no new race")
	}
}

// Both cars on the flag in the same move: the one that needed less of its line wins; the same part: a draw.
func TestSameMoveFinish(t *testing.T) {
	g := newOf(t, `{"mode":"linked","track":"t1"}`, 3)
	g.cars[0] = car{Done: true, K: 3, N: 4}
	g.cars[1] = car{Done: true, K: 5, N: 8}
	if w := g.winner(); w != 1 {
		t.Fatalf("3/4 against 5/8: winner %d, want 1", w)
	}
	g.cars[1] = car{Done: true, K: 6, N: 8}
	if w := g.winner(); w != -1 {
		t.Fatalf("3/4 against 6/8: winner %d, want a draw", w)
	}
}

// Against the tablet: the tablet picks through Think; it waits for nobody, the car moves once both are in.
func TestAgainstTablet(t *testing.T) {
	old := pause
	pause = 0
	defer func() { pause = old }()
	for level := 1; level <= levels; level++ {
		g := newOf(t, fmt.Sprintf(`{"mode":"tablet","level":%d,"track":"t2"}`, level), uint64(level))
		for !g.over() {
			if th := g.Think(); th != nil {
				th(context.Background())()
			}
			if g.Think() != nil && !g.over() {
				t.Fatal("the tablet would pick twice")
			}
			if g.needs(0) && !g.over() {
				p, _ := choose(g.trk, g.cars[0].P, g.cars[0].V, 2, nil)
				act(t, g, 0, pickOf(p))
			}
			g = saved(t, g)
		}
		v, _ := viewOf(t, g, 0)
		t.Logf("level %d: %s after %d moves (me %v, tablet %v)", level, v.Result, v.Moves, v.Mine.Done, v.Theirs.Done)
		if g.Wins[0]+g.Wins[1] > 1 {
			t.Fatal("wins counted twice")
		}
	}
}

// The tablet never picks a ring that is not one of the nine, on random places and speeds of every track.
func TestTabletNeverIllegal(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for n := 1; n <= Hand; n++ {
		tr, _ := trackOf(fmt.Sprintf("t%d", n))
		var dots []pt
		for i, on := range tr.On {
			if on && !tr.Fin[i] {
				dots = append(dots, pt{i % Size, i / Size})
			}
		}
		for range 60 {
			p := dots[r.IntN(len(dots))]
			v := pt{r.IntN(9) - 4, r.IntN(9) - 4}
			for level := 1; level <= levels; level++ {
				pick, nodes := choose(tr, p, v, level, r)
				if pick < 0 || pick > 8 {
					t.Fatalf("%v at %v speed %v level %d: pick %d", tr, p, v, level, pick)
				}
				if nodes > NodeCap {
					t.Fatalf("level %d: %d nodes", level, nodes)
				}
			}
		}
	}
	// And in play: random games against every level, every pick taken by the game.
	old := pause
	pause = 0
	defer func() { pause = old }()
	for i := range 12 {
		g := newOf(t, fmt.Sprintf(`{"mode":"tablet","level":%d,"track":"t%d"}`, 1+i%3, 1+i%Hand), uint64(i))
		for !g.over() {
			if th := g.Think(); th != nil {
				th(context.Background())()
			}
			if g.needs(0) && !g.over() {
				act(t, g, 0, pickOf(r.IntN(9)))
			}
			g = saved(t, g)
		}
	}
}

// The work of one pick stays under the caps; the log gives the time on this machine.
func TestTabletWork(t *testing.T) {
	worst := map[int]time.Duration{}
	nodes := map[int]int{}
	for n := 1; n <= Hand; n++ {
		tr, _ := trackOf(fmt.Sprintf("t%d", n))
		for level := 1; level <= levels; level++ {
			start := time.Now()
			_, k := choose(tr, tr.Start, pt{}, level, rand.New(rand.NewPCG(1, 1)))
			worst[level] = max(worst[level], time.Since(start))
			nodes[level] = max(nodes[level], k)
		}
	}
	if nodes[1] > 9 || nodes[2] > NodeCap || nodes[3] > NodeCap {
		t.Fatalf("nodes over the caps: %v", nodes)
	}
	// Mid-race: random places and speeds on every drawn track.
	r := rand.New(rand.NewPCG(3, 4))
	for n := 1; n <= Hand; n++ {
		tr, _ := trackOf(fmt.Sprintf("t%d", n))
		for range 40 {
			p := pt{r.IntN(Size), r.IntN(Size)}
			if !tr.on(p) || tr.Fin[idx(p)] {
				continue
			}
			v := pt{r.IntN(7) - 3, r.IntN(7) - 3}
			for level := 2; level <= levels; level++ {
				start := time.Now()
				_, k := choose(tr, p, v, level, r)
				worst[level] = max(worst[level], time.Since(start))
				nodes[level] = max(nodes[level], k)
			}
		}
	}
	if nodes[2] > NodeCap || nodes[3] > NodeCap {
		t.Fatalf("nodes over the cap: %v", nodes)
	}
	start := time.Now()
	_, _ = trackOf("d20261208")
	t.Logf("slowest pick: level 1 %v, level 2 %v, level 3 %v; most lines %v (cap %d); today's track built in %v",
		worst[1], worst[2], worst[3], nodes, NodeCap, time.Since(start))
}

// Higher levels drive faster: over every drawn track, the moves alone with each level's picks.
func TestLevelsDriveBetter(t *testing.T) {
	sum := [levels + 1]int{}
	for n := 1; n <= Hand; n++ {
		for level := 1; level <= levels; level++ {
			for s := range 4 {
				g := newOf(t, fmt.Sprintf(`{"track":"t%d"}`, n), uint64(s))
				r := rand.New(rand.NewPCG(uint64(s), uint64(n)))
				for !g.over() {
					p, _ := choose(g.trk, g.cars[0].P, g.cars[0].V, level, r)
					act(t, g, 0, pickOf(p))
				}
				sum[level] += g.moves()
			}
		}
	}
	t.Logf("moves over 6 tracks x 4 races: level 1 %d, level 2 %d, level 3 %d", sum[1], sum[2], sum[3])
	if !(sum[1] > sum[2] && sum[2] > sum[3]) {
		t.Fatalf("levels do not order: %v", sum)
	}
}

// A save is hostile input: every bad number and every pick after the end is refused.
func TestHostileSave(t *testing.T) {
	g := newOf(t, `{"mode":"linked","track":"t2"}`, 4)
	act(t, g, 0, pickOf(5))
	act(t, g, 1, pickOf(5))
	act(t, g, 0, pickOf(5))
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(good, &m)
	for _, c := range []struct{ key, val string }{
		{"mode", `"x"`}, {"level", `2`}, {"track", `"t7"`}, {"track", `"d99999999"`}, {"picks", `["559","55"]`},
		{"picks", `["5","55"]`}, {"picks", `["55","5x"]`}, {"in", `[true,true]`}, {"pick", `[9,0]`}, {"pick", `[-1,0]`},
		{"pick", `[0,3]`}, {"moves", `2`}, {"moves", `4`}, {"moves", `-1`}, {"wins", `[-1,0]`}, {"wins", `[0,1000001]`}, {"games", `-1`}, {"again", `[true,false]`},
		{"picks", `["` + strings.Repeat("4", MaxMoves+1) + `","` + strings.Repeat("4", MaxMoves+1) + `"]`}, {"seed", `-1`}, {"x", `1`},
	} {
		h := map[string]json.RawMessage{}
		for k, v := range m {
			b, _ := json.Marshal(v)
			h[k] = b
		}
		h[c.key] = json.RawMessage(c.val)
		b, _ := json.Marshal(h)
		if _, err := load(b); err == nil {
			t.Errorf("%s = %s: loaded", c.key, c.val)
		}
	}
	// A letter outside 0..8 where the count of picks is right: only the letter check refuses these.
	for _, c := range "9:;<./" {
		for _, picks := range []string{`["` + string(c) + `","5"]`, `["5","` + string(c) + `"]`} {
			b := strings.Replace(string(good), `"picks":["5","5"]`, `"picks":`+picks, 1)
			if b == string(good) {
				t.Fatal("the save has other picks than the test expects")
			}
			if _, err := load([]byte(b)); err == nil {
				t.Errorf("picks %s: loaded", picks)
			}
		}
	}
	// A pick after the flag: drive car 0 to the flag alone, then add one more move.
	a := newOf(t, `{"track":"t1"}`, 5)
	for !a.over() {
		p, _ := choose(a.trk, a.cars[0].P, a.cars[0].V, 3, nil)
		act(t, a, 0, pickOf(p))
	}
	a.Picks[0] += "4"
	b, _ := json.Marshal(a)
	if _, err := load(b); err == nil {
		t.Error("a pick after the flag: loaded")
	}
	// Alone with a second car's picks.
	a.Picks[0] = a.Picks[0][:len(a.Picks[0])-1]
	a.Moves++
	b, _ = json.Marshal(a)
	if _, err := load(b); err == nil {
		t.Error("a move after the flag: loaded")
	}
	a.Moves--
	a.Picks[1] = "4"
	b, _ = json.Marshal(a)
	if _, err := load(b); err == nil {
		t.Error("alone with a second car: loaded")
	}
	if _, err := load([]byte(`{"mode":"alone","track":"t1","picks":["` + strings.Repeat("4", 1<<20) + `",""]}`)); err == nil {
		t.Error("a huge save: loaded")
	}
}

// The view check refuses views a room could send wrong.
func TestCheckViewRefuses(t *testing.T) {
	g := newOf(t, `{"mode":"linked","track":"t3"}`, 6)
	_, s := viewOf(t, g, 0)
	for _, c := range [][2]string{
		{`"mode":"linked"`, `"mode":"x"`}, {`"track":"t3"`, `"track":"zz"`}, {`"moves":0`, `"moves":-1`}, {`"picked":-1`, `"picked":9`},
		{`"rows":["`, `"rows":["#`}, {`"theirs":{`, `"theirs":null,"x":{`}, {`"kind":0`, `"kind":3`}, {`"result":""`, `"result":"won"`},
		{`"max":80`, `"max":81`}, {`"over":false`, `"over":true`},
	} {
		if !strings.Contains(s, c[0]) {
			t.Fatalf("no %s in the view", c[0])
		}
		bad := strings.Replace(s, c[0], c[1], 1)
		if err := CheckView(json.RawMessage(bad)); err == nil {
			t.Errorf("%s -> %s: passed the check", c[0], c[1])
		}
	}
}
