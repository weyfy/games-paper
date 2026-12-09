package canasta

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"strings"
	"testing"
	"time"
)

// positions: n games between random levels; f sees each position where a seat is to draw or meld, with the
// seat on turn.
func positions(t *testing.T, n int, seed uint64, f func(g *state, p int)) {
	t.Helper()
	r := rand.New(rand.NewPCG(seed, seed))
	for i := range n {
		g := mk(t, `{"mode":"tablet","level":1,"goal":3000}`, seed*1000+uint64(i))
		playGame(t, g, r, [2]int{1 + r.IntN(3), 1 + r.IntN(3)}, func(g *state) bool {
			if g.Step != stepCount {
				f(g, g.Turn)
			}
			return true
		})
	}
}

// TestThinkTime: each level's work stays under its cap; the times go in the report.
func TestThinkTime(t *testing.T) {
	for lv := 1; lv <= levels; lv++ {
		var slow, sum time.Duration
		most, n := 0, 0
		r := rand.New(rand.NewPCG(33, uint64(lv)))
		positions(t, 20, 33, func(g *state, p int) {
			work := 0
			t0 := time.Now()
			decide(g.knowFor(p), lv, r, &work)
			d := time.Since(t0)
			if work > capWork(lv) {
				t.Fatalf("level %d: work %d, cap %d", lv, work, capWork(lv))
			}
			slow, sum, most, n = max(slow, d), sum+d, max(most, work), n+1
		})
		t.Logf("level %d on %s/%s: %d plays, mean %v, slowest %v, most work %d (cap %d)",
			lv, runtime.GOOS, runtime.GOARCH, n, sum/time.Duration(n), slow, most, capWork(lv))
	}
}

// TestWorkCap: a hand of 45 cards with many ways to make a first meld: the search stops at the cap and the
// choice is still legal.
func TestWorkCap(t *testing.T) {
	g := build(t, setup{hands: [2]string{
		"4S 4H 5S 5H 6S 6H 7S 7H 8S 8H 9S 9H TS TH JS JH QS QH KS KH AS AH 2S 2H JK " +
			"4D 4C 5D 5C 6D 6C 7D 7C 8D 8C 9D 9C TD TC JD JC QD QC KD",
		"KC 6S"}, pile: "4C", step: stepMeld, score: [2]int{3000, 0}})
	for lv := 1; lv <= levels; lv++ {
		work := 0
		a := decide(g.knowFor(0), lv, rand.New(rand.NewPCG(1, 1)), &work)
		if work > capWork(lv) {
			t.Fatalf("level %d: work %d, cap %d", lv, work, capWork(lv))
		}
		h, _ := load(must(g.Save()))
		if err := doErr(h.(*state), 0, actionJSON(a)); err != nil {
			t.Fatalf("level %d: %s: %v", lv, actionJSON(a), err)
		}
		t.Logf("level %d: work %d of %d: %s", lv, work, capWork(lv), actionJSON(a))
	}
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

// TestBlind: the tablet's choice does not change when the other hand and the stock change; at levels 1 and 2
// it does not change either when the cards under the pile's top change (only level 3 remembers the pile).
func TestBlind(t *testing.T) {
	checked := 0
	r := rand.New(rand.NewPCG(5, 5))
	positions(t, 12, 5, func(g *state, p int) {
		if r.IntN(4) != 0 {
			return
		}
		for lv := 1; lv <= levels; lv++ {
			h, _ := load(must(g.Save()))
			o := h.(*state)
			hideSwap(o, 1-p, lv < 3, r)
			a := actionJSON(decide(g.knowFor(p), lv, rand.New(rand.NewPCG(9, 9)), nil))
			b := actionJSON(decide(o.knowFor(p), lv, rand.New(rand.NewPCG(9, 9)), nil))
			if a != b {
				t.Fatalf("level %d sees hidden cards: %s, then %s", lv, a, b)
			}
			checked++
		}
	})
	t.Logf("%d choices checked", checked)
}

// hideSwap: the other seat's hand and the stock trade cards at random, the sizes kept; with pile, the natural
// cards under the pile's top trade with natural cards of the stock too.
func hideSwap(g *state, o int, pile bool, r *rand.Rand) {
	all := append(append([]card{}, g.Hands[o]...), g.Stock...)
	var keepRed []card // a red three stays in the stock: a hand holds none
	pool := []card{}
	for _, c := range all {
		if c.red3() {
			keepRed = append(keepRed, c)
		} else {
			pool = append(pool, c)
		}
	}
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	n := len(g.Hands[o])
	g.Hands[o] = append([]card{}, pool[:n]...)
	sortHand(g.Hands[o])
	g.Stock = append(append([]card{}, pool[n:]...), keepRed...)
	r.Shuffle(len(g.Stock), func(i, j int) { g.Stock[i], g.Stock[j] = g.Stock[j], g.Stock[i] })
	if !pile || len(g.Pile) < 2 {
		return
	}
	for i := range g.Pile[:len(g.Pile)-1] {
		if !g.Pile[i].natural() {
			continue
		}
		for j := range g.Stock {
			if g.Stock[j].natural() && r.IntN(3) == 0 {
				g.Pile[i], g.Stock[j] = g.Stock[j], g.Pile[i]
				break
			}
		}
	}
}

// TestLevelsDiffer: over many hands, a higher level scores more than a lower one, seats taken in turn.
func TestLevelsDiffer(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, c := range []struct{ hi, lo, n int }{{2, 1, 600}, {3, 1, 300}, {3, 2, 900}} {
		r := rand.New(rand.NewPCG(35, uint64(c.hi*10+c.lo)))
		hi, lo, hands := 0, 0, 0
		for seed := uint64(0); hands < c.n; seed++ {
			g := mk(t, `{"mode":"tablet","level":1,"goal":5000}`, seed+500)
			seat := int(seed % 2) // the seat of the higher level
			lv := [2]int{c.lo, c.lo}
			lv[seat] = c.hi
			playGame(t, g, r, lv, func(g *state) bool {
				if g.Step == stepCount && !g.Ready[0] {
					row := g.List[len(g.List)-1]
					hi += row.T[seat].Total
					lo += row.T[1-seat].Total
					hands++
				}
				return hands < c.n
			})
		}
		a, b := float64(hi)/float64(c.n), float64(lo)/float64(c.n)
		t.Logf("level %d: %+.0f a hand, level %d: %+.0f (%d hands)", c.hi, a, c.lo, b, c.n)
		if a <= b+50 {
			t.Errorf("level %d does not beat level %d by 50 a hand", c.hi, c.lo)
		}
	}
}

var _ = fmt.Sprint

// choice: level lv's action for the seat on turn.
func choice(g *state, lv int) string {
	return actionJSON(decide(g.knowFor(g.Turn), lv, rand.New(rand.NewPCG(3, 3)), nil))
}

// TestTabletPlays: the play the levels cover: taking the pile, melding or holding back, freezing, safe
// discards, going out and the stock's end.
func TestTabletPlays(t *testing.T) {
	t.Run("every level takes a pile whose top fits its meld", func(t *testing.T) {
		g := build(t, setup{hands: [2]string{"5S 6S 9H", "5C 6H 7H"}, melds: [2]string{aMeld + "|K:KS KH KC"}, pile: "4C 8D KD"})
		for lv := 1; lv <= levels; lv++ {
			if a := choice(g, lv); a != `{"take":[]}` {
				t.Fatalf("level %d: %s", lv, a)
			}
		}
	})
	t.Run("level 1 draws rather than take a pile it can not add to; level 2 takes a rich one", func(t *testing.T) {
		g := build(t, setup{hands: [2]string{"QS QH 6S 9H", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C 8D 9C TD QD"})
		if a := choice(g, 1); a != `{"draw":true}` {
			t.Fatalf("level 1: %s", a)
		}
		if a := choice(g, 2); a != `{"take":[{"k":"Q","n":2}]}` {
			t.Fatalf("level 2: %s", a)
		}
	})
	t.Run("level 3 leaves a small pile of junk it remembers", func(t *testing.T) {
		g := build(t, setup{hands: [2]string{"QS QH 6S 9H", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "3S 3C QD"})
		g.Pile = cs("3S 3C QD")
		if a := choice(g, 3); a != `{"draw":true}` && a != `{"take":[{"k":"Q","n":2}]}` {
			t.Fatalf("level 3: %s", a)
		}
	})
	t.Run("a first meld takes the minimum with few cards at levels 2 and 3, all it can at level 1", func(t *testing.T) {
		g := build(t, setup{hands: [2]string{"AS AH AD KS KH KD 5S 5H 5D 9C", "5C 6H 7H"}, pile: "4C", step: stepMeld})
		if a := choice(g, 2); a != `{"meld":[{"k":"A","n":3}]}` {
			t.Fatalf("level 2: %s", a)
		}
		// All three would leave one card without two canastas.
		if a := choice(g, 1); a != `{"meld":[{"k":"A","n":3},{"k":"K","n":3}]}` {
			t.Fatalf("level 1: %s", a)
		}
	})
	t.Run("levels 2 and 3 hold a pair and a wild card; level 1 melds them", func(t *testing.T) {
		g := build(t, setup{hands: [2]string{"QS QH 2C 9H 6S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
		for lv := 2; lv <= levels; lv++ {
			if a := choice(g, lv); !strings.Contains(a, "discard") {
				t.Fatalf("level %d: %s", lv, a)
			}
		}
		if a := choice(g, 1); !strings.Contains(a, `"k":"Q"`) {
			t.Fatalf("level 1: %s", a)
		}
	})
	t.Run("levels 2 and 3 spend wild cards to finish a canasta", func(t *testing.T) {
		g := build(t, setup{hands: [2]string{"2C JK 9H 6S", "5C 6H 7H"}, melds: [2]string{"A:AS AH AD AC AS"}, pile: "4C", step: stepMeld})
		for lv := 2; lv <= levels; lv++ {
			if a := choice(g, lv); a != `{"meld":[{"joker":1,"k":"A","two":1}]}` {
				t.Fatalf("level %d: %s", lv, a)
			}
		}
	})
	t.Run("levels 2 and 3 throw a black three first", func(t *testing.T) {
		g := build(t, setup{hands: [2]string{"3S 9H 6S 4D", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
		for lv := 2; lv <= levels; lv++ {
			if a := choice(g, lv); a != `{"discard":"3"}` {
				t.Fatalf("level %d: %s", lv, a)
			}
		}
	})
	t.Run("levels 2 and 3 do not feed the other side's meld", func(t *testing.T) {
		g := build(t, setup{hands: [2]string{"5S 9H", "5C 6H 7H"}, melds: [2]string{aMeld, "5:5D 5D 5C"}, pile: "4C", step: stepMeld})
		for lv := 2; lv <= levels; lv++ {
			if a := choice(g, lv); a != `{"discard":"9"}` {
				t.Fatalf("level %d: %s", lv, a)
			}
		}
	})
	t.Run("level 3 freezes a rich open pile the other side could take", func(t *testing.T) {
		g := build(t, setup{hands: [2]string{"2C 9H 9S 6S", "5C 6H 7H"}, melds: [2]string{aMeld, "K:KS KH KD"}, pile: "4C 5D 6D 7D 8D TD", step: stepMeld})
		if a := choice(g, 3); a != `{"discard":"2"}` {
			t.Fatalf("level 3: %s", a)
		}
		if a := choice(g, 2); a == `{"discard":"2"}` {
			t.Fatalf("level 2: %s", a)
		}
	})
	t.Run("every level goes out when it can", func(t *testing.T) {
		g := build(t, setup{hands: [2]string{"5S 5H 5D 2C 9S", "5C 6H 7H"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld})
		for lv := 1; lv <= levels; lv++ {
			h, _ := load(must(g.Save()))
			o := h.(*state)
			act(t, o, 0, choice(o, lv))
			if o.Step == stepMeld {
				act(t, o, 0, choice(o, lv))
			}
			if o.Step != stepCount || o.List[len(o.List)-1].Out != 0 {
				t.Fatalf("level %d did not go out", lv)
			}
		}
	})
	t.Run("every level takes the pile it must at the stock's end", func(t *testing.T) {
		g := build(t, setup{hands: [2]string{"5S 6S", "5H 6H 7H"}, melds: [2]string{aMeld + "|K:KS KH KC"}, pile: "4C KD", stock: -1})
		for lv := 1; lv <= levels; lv++ {
			if a := choice(g, lv); a != `{"take":[]}` {
				t.Fatalf("level %d: %s", lv, a)
			}
		}
	})
}
