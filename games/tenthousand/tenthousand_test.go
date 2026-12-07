package tenthousand

import (
	"context"
	"encoding/json"
	"math"
	"math/rand/v2"
	"sync"
	"testing"
	"time"

	"gamespaper/games/dicecore"
	"gamespaper/kit"
	"gamespaper/kit/table"
)

func init() { table.Pause = 0 }

func c(d ...int) Counts { return countsOf(d) }

// Every combination of the table in rules.md, alone and together.
func TestScoringTable(t *testing.T) {
	cases := []struct {
		d    []int
		want int
	}{
		{[]int{1}, 100}, {[]int{5}, 50}, {[]int{1, 1}, 200}, {[]int{5, 5}, 100}, {[]int{1, 5}, 150},
		{[]int{1, 1, 1}, 1000}, {[]int{2, 2, 2}, 200}, {[]int{3, 3, 3}, 300}, {[]int{4, 4, 4}, 400},
		{[]int{5, 5, 5}, 500}, {[]int{6, 6, 6}, 600},
		{[]int{2, 2, 2, 2}, 1000}, {[]int{6, 6, 6, 6, 6}, 2000}, {[]int{3, 3, 3, 3, 3, 3}, 3000},
		{[]int{1, 1, 1, 1}, 1100}, // three 1s and a 1 beat four alike
		{[]int{1, 1, 1, 1, 1}, 2000}, {[]int{1, 1, 1, 1, 1, 1}, 3000},
		{[]int{5, 5, 5, 5}, 1000}, {[]int{5, 5, 5, 5, 5}, 2000},
		{[]int{1, 2, 3, 4, 5, 6}, 2500},
		{[]int{2, 2, 3, 3, 4, 4}, 1500}, {[]int{1, 1, 5, 5, 6, 6}, 1500}, {[]int{2, 2, 2, 2, 3, 3}, 1500},
		{[]int{1, 1, 1, 5, 5, 5}, 1500}, {[]int{2, 2, 2, 3, 3, 3}, 500}, {[]int{4, 4, 4, 1, 5}, 550},
		{[]int{6, 6, 6, 6, 1, 1}, 1500}, {[]int{1, 1, 1, 1, 1, 5}, 2050},
		// Dice that do not score make the set worthless.
		{[]int{2}, -1}, {[]int{1, 2}, -1}, {[]int{2, 2}, -1}, {[]int{1, 2, 3, 4, 5}, -1}, {[]int{2, 3, 4, 6, 6, 2}, -1},
		{[]int{}, 0},
	}
	for _, x := range cases {
		if got := Score(c(x.d...)); got != x.want {
			t.Errorf("%v: %d, want %d", x.d, got, x.want)
		}
	}
	// A throw scores or loses the turn.
	if Scoring(c(2, 3, 4, 6, 6, 2)) || !Scoring(c(2, 3, 4, 6, 6, 5)) || !Scoring(c(2, 2, 3, 3, 4, 4)) || Scoring(c(3, 4)) {
		t.Error("scoring throws")
	}
}

// The chance that six dice score nothing: 2.31 % by the known count (1080 of 46656 throws).
func TestNothingChance(t *testing.T) {
	p := 0.0
	for _, o := range outcomes[6] {
		if len(o.keeps) == 0 {
			p += o.p
		}
	}
	if math.Abs(p*46656-1080) > 1e-6 {
		t.Errorf("six dice score nothing in %.3f of 46656 throws, want 1080", p*46656)
	}
}

// brute is an independent check of the stop rule: every throw as an ordered row of dice (6^n), every subset of
// it by index, memo by (k, n). top is the turn total from which the player stops.
func brute(top int) map[[2]int]float64 {
	memo := map[[2]int]float64{}
	var w func(k, n int) float64
	w = func(k, n int) float64 {
		if k >= top {
			return float64(k)
		}
		key := [2]int{k, n}
		if v, ok := memo[key]; ok {
			return v
		}
		total, rows := 0.0, 0
		d := make([]int, n)
		var each func(i int)
		each = func(i int) {
			if i == n {
				rows++
				best := 0.0
				for m := 1; m < 1<<n; m++ {
					var cc Counts
					for j := 0; j < n; j++ {
						if m&(1<<j) != 0 {
							cc[d[j]]++
						}
					}
					if s := Score(cc); s > 0 {
						best = max(best, w(k+s, diceLeft(n, onesIn(m))))
					}
				}
				total += best
				return
			}
			for f := 1; f <= 6; f++ {
				d[i] = f
				each(i + 1)
			}
		}
		each(0)
		v := total / float64(rows)
		if k > 0 {
			v = max(v, float64(k))
		}
		memo[key] = v
		return v
	}
	for k := 0; k < top; k += step {
		for n := 1; n <= 6; n++ {
			if k == 0 && n < 6 {
				continue
			}
			w(k, n)
		}
	}
	return memo
}

// The stop rule's table equals the brute-force values on small turns (stop at 400 at the latest).
func TestStopRuleMatchesBruteForce(t *testing.T) {
	const top = 400
	stop := func(k int) float64 { return float64(k) }
	w := fill(top, stop, func(k int) bool { return k > 0 })
	b := brute(top)
	for key, want := range b {
		got := w[key[0]/step][key[1]]
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("W(%d, %d) = %.6f, brute force %.6f", key[0], key[1], got, want)
		}
	}
	if len(b) < 30 {
		t.Errorf("only %d positions checked", len(b))
	}
}

// At the cap, stopping is right for every number of dice, so the cap changes no choice below it.
func TestCapIsSafe(t *testing.T) {
	w := expectPlan()
	stop := func(k int) float64 { return float64(k) }
	for n := 1; n <= 6; n++ {
		if r := throwOn(w, kCap, stop, kCap-step, n); r >= kCap-step {
			t.Errorf("at %d with %d dice throwing on is worth %.1f", kCap-step, n, r)
		}
	}
	// Known values of the expected-points rule: a turn is worth about 530 points on average.
	if v := w[0][6]; v < 450 || v > 650 {
		t.Errorf("a turn is worth %.1f points", v)
	}
	t.Logf("a whole turn is worth %.1f points at level 3", w[0][6])
}

// The tablet's slowest choice: the table on first use, and the last-round table for a large need.
func TestThinkTime(t *testing.T) {
	t0 := time.Now()
	planOnce = sync.Once{}
	stopNow(situation{level: 3, total: 300, n: 3})
	first := time.Since(t0)
	t0 = time.Now()
	keepMask(situation{level: 3, total: 0, n: 6, throw: []int{1, 5, 5, 2, 3, 4}, need: 9950})
	last := time.Since(t0)
	t.Logf("first choice (table) %v, last-round choice for 9950 points %v", first, last)
	if first > time.Second || last > time.Second {
		t.Errorf("too slow: %v %v", first, last)
	}
}

func newT(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 3))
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

func reload(t *testing.T, g *state) *state {
	t.Helper()
	b, _ := g.Save()
	h, err := load(b)
	if err != nil {
		t.Fatalf("load: %v\n%s", err, b)
	}
	b2, _ := h.Save()
	if string(b) != string(b2) {
		t.Fatalf("save after load differs")
	}
	return h.(*state)
}

// A turn with real dice, saved and loaded at every step, with a wrong keep, undo, hot dice and a lost turn.
func TestTurnRealDice(t *testing.T) {
	g := newT(t, `{"players":[{"colour":0},{"colour":1}]}`, 1)
	act(t, g, `{"enter":[1,1,1,5,2,3]}`)
	g = reload(t, g)
	if g.Now.Phase != dicecore.PhChoose {
		t.Fatal("no choice after a scoring throw")
	}
	if err := g.Act(json.RawMessage(`{"keep":[0,4]}`)); err == nil {
		t.Fatal("kept a 2")
	}
	if err := g.Act(json.RawMessage(`{"bank":true}`)); err == nil {
		t.Fatal("stopped before keeping")
	}
	act(t, g, `{"keep":[0,1,2,3]}`) // 1000 + 50
	g = reload(t, g)
	if g.Now.Total != 1050 || g.Now.Left != 2 {
		t.Fatalf("total %d left %d", g.Now.Total, g.Now.Left)
	}
	act(t, g, `{"enter":[5,1]}`)
	act(t, g, `{"keep":[0,1]}`) // hot dice
	if g.Now.Left != 6 || g.Now.Total != 1200 || len(g.Now.Kept) != 0 {
		t.Fatalf("hot dice: left %d total %d", g.Now.Left, g.Now.Total)
	}
	act(t, g, `{"undo":true}`)
	if g.Now.Phase != dicecore.PhChoose || g.Now.Total != 1050 {
		t.Fatal("undo")
	}
	act(t, g, `{"keep":[1]}`)
	g = reload(t, g)
	act(t, g, `{"bank":true}`)
	if g.Now.Score[0] != 1150 || g.Now.Turn != 1 {
		t.Fatalf("bank: %v turn %d", g.Now.Score, g.Now.Turn)
	}
	act(t, g, `{"enter":[1,2,3,4,6,6]}`)
	act(t, g, `{"keep":[0]}`)
	act(t, g, `{"enter":[2,3,4,6,6]}`)
	if g.Now.Turn != 0 || g.Now.Score[1] != 0 || g.Now.Last[1] != 0 {
		t.Fatalf("a throw with nothing must lose the turn: %+v", g.Now)
	}
}

// The last round: when one seat reaches the goal, each other seat has one more turn.
func TestLastRound(t *testing.T) {
	g := newT(t, `{"players":[{"colour":0},{"colour":1},{"colour":2}],"goal":5000}`, 1)
	g.Now.Score = []int{4900, 4000, 100}
	act(t, g, `{"enter":[1,2,3,4,6,6]}`)
	act(t, g, `{"keep":[0]}`)
	act(t, g, `{"bank":true}`)
	if g.Now.Final != 0 || g.Now.Over() {
		t.Fatal("no last round")
	}
	act(t, g, `{"enter":[2,2,3,3,4,4]}`) // three pairs, 1500: 5500
	act(t, g, `{"keep":[0,1,2,3,4,5]}`)
	act(t, g, `{"bank":true}`)
	act(t, g, `{"enter":[2,3,4,6,6,2]}`)
	if !g.Now.Over() || g.Now.Won != 1 {
		t.Fatalf("over %v won %d", g.Now.Over(), g.Now.Won)
	}
	if err := g.Act(json.RawMessage(`{"enter":[1,1,1,1,1,1]}`)); err == nil {
		t.Fatal("a throw after the end")
	}
}

// play runs a game to its end; person is the people's policy (nil: every seat is the tablet).
func play(t *testing.T, opts string, seed uint64, person func(g *state, r *rand.Rand) string) *state {
	t.Helper()
	g := newT(t, opts, seed)
	r := rand.New(rand.NewPCG(seed, 5))
	for steps := 0; !g.Now.Over(); steps++ {
		if steps > 20000 {
			t.Fatal("no end")
		}
		if steps%50 == 0 {
			g = reload(t, g)
			g.rnd = kit.Rand(seed, uint64(steps))
		}
		if job := g.Think(); job != nil {
			job(context.Background())()
			continue
		}
		if err := g.Act(json.RawMessage(person(g, r))); err != nil {
			t.Fatalf("%v", err)
		}
		if err := g.check(g.Now); err != nil {
			t.Fatalf("invariant: %v", err)
		}
	}
	return g
}

// child is a child's play: it keeps every die that scores, and it stops at a turn total it picks at random
// for each turn (200 to 600), or by a coin with two dice or fewer left.
func child(g *state, r *rand.Rand) string {
	c := g.Now
	if c.Phase == dicecore.PhThrow && g.Real() && (c.Ask || !mayStop(c) || !childStops(c, r)) {
		return `{"enter":` + js(dicecore.RollN(r, c.Left)) + `}`
	}
	switch {
	case c.Phase == dicecore.PhChoose:
		m := keepMask(situation{level: 1, throw: c.Throw})
		var xs []int
		for i := range c.Throw {
			if m&(1<<i) != 0 {
				xs = append(xs, i)
			}
		}
		return `{"keep":` + js(xs) + `}`
	case mayStop(c) && (g.Real() || childStops(c, r)):
		return `{"bank":true}`
	}
	return `{"roll":true}`
}

func childStops(c core, r *rand.Rand) bool {
	return c.Total >= 200+50*r.IntN(9) || c.Left <= 2 && r.IntN(2) == 0
}

func js(v any) string { b, _ := json.Marshal(v); return string(b) }

// Random games keep the invariants and end; the tablet at each level plays them to the end.
func TestRandomGames(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		play(t, `{"players":[{"colour":0},{"colour":1},{"colour":2,"tablet":true,"level":3}],"dice":"tablet","goal":5000}`, seed, child)
		play(t, `{"players":[{"colour":0},{"colour":3,"tablet":true,"level":1}],"dice":"real","goal":5000}`, seed, child)
	}
}

func winRate(t *testing.T, a, b string, games int) float64 {
	wins := 0.0
	for seed := uint64(1); seed <= uint64(games); seed++ {
		first, second := a, b
		if seed%2 == 0 {
			first, second = b, a
		}
		g := play(t, `{"players":[`+first+`,`+second+`],"dice":"tablet"}`, seed, child)
		w := g.Now.Won
		if seed%2 == 0 {
			w = 1 - w
		}
		switch {
		case g.Now.Won == -1:
			wins += 0.5
		case w == 0:
			wins++
		}
	}
	return wins / float64(games)
}

// Level 3 beats level 1 and level 2 more often than not; a child wins some games against level 1.
func TestLevels(t *testing.T) {
	const n = 200
	p := `{"colour":0}`
	l1 := `{"colour":1,"tablet":true,"level":1}`
	l2 := `{"colour":1,"tablet":true,"level":2}`
	l3 := `{"colour":0,"tablet":true,"level":3}`
	kid := winRate(t, p, l1, n)
	vs1 := winRate(t, l3, l1, n)
	vs2 := winRate(t, l3, l2, n)
	t.Logf("child vs level 1: %.2f; level 3 vs level 1: %.2f; level 3 vs level 2: %.2f", kid, vs1, vs2)
	if kid < 0.15 || vs1 < 0.55 || vs2 < 0.5 {
		t.Errorf("levels out of order: child %.2f, 3 vs 1 %.2f, 3 vs 2 %.2f", kid, vs1, vs2)
	}
}
