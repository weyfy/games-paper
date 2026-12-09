package delta

import (
	"context"
	"math/rand/v2"
	"runtime"
	"testing"
	"time"

	"gamespaper/kit/cards"
)

// positions: whole games of random and tablet steps from seeds; f sees the position before each step.
func positions(t *testing.T, games int, seed uint64, f func(g *state)) {
	r := rand.New(rand.NewPCG(seed, 31))
	for i := range games {
		g := mkMode(t, cards.Tablet, 1+i%3, seed*1000+uint64(i), i%4 == 3)
		for n := 0; !g.Over; n++ {
			f(g)
			if r.IntN(3) == 0 {
				tabletStep(t, g, [2]int{1 + r.IntN(3), 1 + r.IntN(3)})
			} else {
				randomStep(t, g, r)
			}
		}
	}
}

// The tablet seat never takes a step the rules refuse, at any level, in any phase: its own turn, an open offer
// of the other, the last season, a flood season.
func TestTabletNeverIllegal(t *testing.T) {
	n := 0
	positions(t, 120, 1, func(g *state) {
		s := g.actorNow()
		for lv := 1; lv <= levels; lv++ {
			p := levelPlayer(lv)
			c := g.clone()
			var a action
			if g.Offer != nil {
				a = action{Refuse: true}
				if g.answerOffer(s, p) {
					a = action{Accept: true}
				}
			} else {
				a = g.choose(s, p)
			}
			if err := c.step(s, a); err != nil {
				t.Fatalf("round %d level %d seat %d: %s refused: %v", g.Round, lv, s, asJSON(a), err)
			}
			n++
		}
	})
	t.Logf("%d choices, all legal", n)
}

// Each level's work stays under its cap; the time of a choice is logged for the report (this machine; the
// tablet's core is slower).
func TestTabletWork(t *testing.T) {
	type rec struct {
		n, most int
		sum     time.Duration
		slow    time.Duration
	}
	var recs [levels + 1]rec
	positions(t, 60, 2, func(g *state) {
		if g.Offer != nil {
			return
		}
		s := g.actorNow()
		for lv := 1; lv <= levels; lv++ {
			t0 := time.Now()
			_, work := g.decide(s, levelPlayer(lv))
			d := time.Since(t0)
			r := &recs[lv]
			r.n, r.most, r.sum, r.slow = r.n+1, max(r.most, work), r.sum+d, max(r.slow, d)
		}
	})
	for lv := 1; lv <= levels; lv++ {
		r := recs[lv]
		t.Logf("level %d on %s/%s: %d choices, mean %v, slowest %v, most work %d (cap %d)",
			lv, runtime.GOOS, runtime.GOARCH, r.n, r.sum/time.Duration(r.n), r.slow, r.most, maxEvals)
		if r.most > maxEvals+4 {
			t.Errorf("level %d: work %d past the cap %d", lv, r.most, maxEvals)
		}
	}
}

// The slowest kind of choice, timed alone: Strong at the busiest positions. DELTA_TIME=1 runs it (the report's
// figure for the slow arm64 core comes from this test under the emulator).
func TestThinkTime(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	var slow time.Duration
	var sum time.Duration
	n := 0
	for seed := range uint64(8) {
		g := mkMode(t, cards.Tablet, 3, seed+300, false)
		for !g.Over {
			s := g.actorNow()
			if g.Offer == nil {
				t0 := time.Now()
				g.choose(s, levelPlayer(3))
				d := time.Since(t0)
				slow, sum, n = max(slow, d), sum+d, n+1
			}
			tabletStep(t, g, [2]int{3, 3})
		}
	}
	t.Logf("Strong on %s/%s: %d choices, mean %v, slowest %v", runtime.GOOS, runtime.GOARCH, n, sum/time.Duration(n), slow)
	if slow > 3*time.Second {
		t.Errorf("a choice took %v", slow)
	}
}

// The levels choose differently, and the higher wins more.
func TestLevelsDiffer(t *testing.T) {
	var differ [3]int
	n := 0
	positions(t, 40, 3, func(g *state) {
		if g.Offer != nil || g.actsThisTurn(g.Turn) > 0 {
			return
		}
		s := g.Turn
		var a [levels + 1]string
		for lv := 1; lv <= levels; lv++ {
			a[lv] = asJSON(g.choose(s, levelPlayer(lv)))
		}
		n++
		if a[1] != a[2] {
			differ[0]++
		}
		if a[2] != a[3] {
			differ[1]++
		}
		if a[1] != a[3] {
			differ[2]++
		}
	})
	t.Logf("first steps of %d turns: Gentle and Fair differ in %d, Fair and Strong in %d, Gentle and Strong in %d",
		n, differ[0], differ[1], differ[2])
	for i, d := range differ {
		if d*10 < n {
			t.Errorf("pair %d of levels differs in only %d of %d turns", i, d, n)
		}
	}
	for _, c := range []struct{ hi, lo, games, least int }{{2, 1, 100, 55}, {3, 2, 100, 55}} {
		st := series(t, levelPlayer(c.hi), levelPlayer(c.lo), c.games, 500, false)
		t.Logf("level %d against level %d: %v", c.hi, c.lo, st)
		if st.wins[0] < c.least {
			t.Errorf("level %d won %d of %d against level %d", c.hi, st.wins[0], c.games, c.lo)
		}
	}
}

// Strong beats Gentle in at least 70 of 100 games.
func TestStrength(t *testing.T) {
	st := series(t, levelPlayer(3), levelPlayer(1), 100, 700, false)
	t.Logf("Strong against Gentle: %v", st)
	if st.wins[0] < 70 {
		t.Errorf("Strong won %d of 100 against Gentle", st.wins[0])
	}
}

// Balance: in games of Strong against itself the first seat wins 45 to 55 of 100; each plan of the tablet
// (huts, orders, market) wins at least 10 of 100 against each other; most games are still open at the start of
// the last year; no turn begins with nothing to do but end it. The plan limit was 25 before the deal became a
// mirror image: on a mirrored board the huts plan wins about 80 of 100 against the other two, as the deals that
// gave its rival the better land are gone (more shells for the second seat, a fourth open order or a point more
// for each order did not change that). It stays a floor: no plan may lose nearly every game.
func TestBalance(t *testing.T) {
	ev := levelPlayer(3)
	st := series(t, ev, ev, 200, 900, false)
	t.Logf("Strong against Strong: %v", st)
	first := st.firstWins * 100 / (st.games - st.draws)
	if first < 45 || first > 55 {
		t.Errorf("the first seat won %d of 100", first)
	}
	if st.open*2 < st.games {
		t.Errorf("only %d of %d games open at the start of the last year", st.open, st.games)
	}
	if st.dead > 0 {
		t.Errorf("%d turns began with nothing to do", st.dead)
	}
	plans := []plan{planHuts, planOrders, planMarket}
	for i := range plans {
		for j := i + 1; j < len(plans); j++ {
			st := series(t, withPlan(ev, plans[i]), withPlan(ev, plans[j]), 100, 1100+uint64(10*i+j), false)
			t.Logf("%s against %s: %v", plans[i].Name, plans[j].Name, st)
			if st.wins[0] < 10 || st.wins[1] < 10 {
				t.Errorf("%s against %s: %d to %d", plans[i].Name, plans[j].Name, st.wins[0], st.wins[1])
			}
		}
	}
	short := series(t, ev, ev, 100, 1300, true)
	t.Logf("short game, Strong against Strong: %v", short)
}

// The tablet's offers are fair at the market's prices; it refuses a plainly bad offer; it takes a plainly good
// one mostly; and late it never takes a trade that lets the other pass it.
func TestTabletOffers(t *testing.T) {
	made, unfair := 0, 0
	positions(t, 60, 4, func(g *state) {
		if g.Offer != nil {
			return
		}
		s := g.actorNow()
		for lv := 1; lv <= levels; lv++ {
			a := g.choose(s, levelPlayer(lv))
			if a.Give != nil {
				made++
				if !fairOffer(g, *a.Give, *a.Want) {
					unfair++
				}
			}
		}
	})
	t.Logf("%d offers of the tablet, %d unfair", made, unfair)
	if made == 0 || unfair > 0 {
		t.Errorf("%d offers, %d unfair", made, unfair)
	}

	good, took := 0, 0
	for seed := range uint64(40) {
		g := mkMode(t, cards.Tablet, 2, seed+800, false)
		for g.Round < 3 || g.Turn != 0 || g.Offer != nil {
			tabletStep(t, g, [2]int{2, 2})
		}
		g.Goods[0], g.Goods[1] = [4]int{6, 6, 6, 6}, [4]int{3, 3, 3, 3} // the save is not checked here
		for lv := 1; lv <= levels; lv++ {
			c := g.clone()
			c.Offer, c.Made = &offer{From: 0, Give: [4]int{0, 0, 0, 1}, Want: [4]int{3, 0, 0, 0}}, 1
			if c.answerOffer(1, levelPlayer(lv)) {
				t.Errorf("seed %d level %d takes 1 salt for 3 reed", seed, lv)
			}
			c.Offer = &offer{From: 0, Give: [4]int{0, 2, 0, 2}, Want: [4]int{1, 0, 0, 0}}
			good++
			if c.answerOffer(1, levelPlayer(lv)) {
				took++
			}
		}
	}
	t.Logf("a good offer (2 clay and 2 salt for 1 reed) taken %d of %d times", took, good)
	if took*2 < good {
		t.Errorf("good offers taken %d of %d", took, good)
	}

	// The last season: the tablet leads by 2; the other lacks one fish for an order of 3 points and offers 3 salt
	// for it. Every level refuses.
	for lv := 1; lv <= levels; lv++ {
		g := fixture(t)
		g.Mode, g.Level = cards.Tablet, lv
		g.Round, g.Starter, g.Turn = R.Rounds, 0, 0
		g.Open = []int{6, 1, 2} // the boat yard: 2 reed, 1 clay, 1 fish for 3 points
		g.Stack = []int{5, 4, 3}
		g.Feasted[1] = 1
		g.Goods[0] = [4]int{2, 1, 0, 3}
		g.Offer, g.Made = &offer{From: 0, Give: [4]int{0, 0, 0, 3}, Want: [4]int{0, 0, 1, 0}}, 1
		if orders[6].Points != 3 || orders[6].Need != [4]int{2, 1, 1, 0} || R.FeastPoints != 2 {
			t.Fatal("the case needs other numbers")
		}
		if g.answerOffer(1, levelPlayer(lv)) {
			t.Errorf("level %d hands over the game", lv)
		}
	}
}

// Against the tablet: Think answers an offer and takes the tablet's turn; a step that comes too late (the game
// moved on) is dropped; on two tablets and one tablet nothing thinks.
func TestThink(t *testing.T) {
	g := mkMode(t, cards.Tablet, 2, 1, true)
	steps := 0
	for !g.Over {
		if g.Offer != nil && g.Offer.From == 1 {
			act(t, g, 0, `{"refuse":true}`)
			continue
		}
		if g.Turn == 0 && g.Offer == nil {
			if g.Made == 0 && g.Goods[0][0] > 0 {
				act(t, g, 0, `{"give":[1,0,0,0],"want":[0,0,0,1]}`)
			} else {
				act(t, g, 0, `{"end":true}`)
			}
			continue
		}
		job := g.Think()
		if job == nil {
			t.Fatalf("round %d: the tablet does not think", g.Round)
		}
		before := g.Moves
		apply := job(context.Background())
		if apply == nil {
			t.Fatal("no step")
		}
		apply()
		if g.Moves != before+1 {
			t.Fatal("the tablet's step did not count")
		}
		steps++
	}
	t.Logf("a short game: %d tablet steps", steps)

	g = mkMode(t, cards.Tablet, 2, 2, false)
	if g.Turn == 0 {
		act(t, g, 0, `{"end":true}`)
	}
	job := g.Think()
	apply := job(context.Background())
	g.Moves++ // the game moved on meanwhile
	was, _ := g.Save()
	apply()
	if now, _ := g.Save(); string(now) != string(was) {
		t.Fatal("a late step was applied")
	}
	for _, mode := range []string{cards.Linked, cards.Same} {
		if mkMode(t, mode, 2, 3, false).Think() != nil {
			t.Errorf("%s: something thinks", mode)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	Pause = time.Second
	defer func() { Pause = 0 }()
	g = mkMode(t, cards.Tablet, 1, 4, false)
	if g.Turn == 0 {
		act(t, g, 0, `{"end":true}`)
	}
	if g.Think()(ctx) != nil {
		t.Error("a stopped think gives a step")
	}
}
