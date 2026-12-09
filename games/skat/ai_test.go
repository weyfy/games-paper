package skat

import (
	"math/rand/v2"
	"runtime"
	"testing"
	"time"

	"gamespaper/kit/cards"
)

// randomGame: a declaration of any kind, picked at random among those allowed.
func randomGame(r *rand.Rand, picked bool, bid int) game {
	for {
		d := game{Kind: kinds[r.IntN(len(kinds))], Hand: !picked, Ouvert: r.IntN(6) == 0}
		if !picked && d.Kind != kindNull {
			d.Schneider, d.Schwarz = r.IntN(5) == 0, r.IntN(10) == 0
		}
		if d.allowed(picked) && (d.Kind != kindNull || nullValue(d.Hand, d.Ouvert) >= bid) {
			return d
		}
	}
}

// randomPositions plays deals of every kind with random legal steps and calls f at every card to play. Places
// 0 and 1 are people (linked), so the test steers each step itself.
func randomPositions(t *testing.T, n int, f func(g *state, p int)) map[string]int {
	r := rand.New(rand.NewPCG(30, 30))
	seen := map[string]int{}
	for seed := range uint64(n) {
		g := mk(t, `{"mode":"linked","level":1,"ramsch":true}`, seed)
		decl := int(seed % places)
		// The bidding: the chosen place wins at a random game value, or all pass (Ramsch).
		bid := bids[r.IntN(8)]
		for g.Step == stepBid {
			p := g.turn()
			switch {
			case seed%7 == 6:
				do(t, g, p, `{"pass":true}`)
			case p == decl && g.Pending:
				do(t, g, p, `{"hold":true}`)
			case p == decl:
				do(t, g, p, actionJSON(action{Bid: bid}))
			default:
				do(t, g, p, `{"pass":true}`)
			}
		}
		for i := 0; i < 100 && g.Step != stepCount; i++ {
			p := g.turn()
			switch g.Step {
			case stepSkat:
				if r.IntN(3) == 0 {
					do(t, g, p, `{"hand":true}`)
				} else {
					do(t, g, p, `{"take":true}`)
				}
			case stepPut:
				h := g.Hands[p]
				i := r.Perm(len(h))
				do(t, g, p, `{"put":`+cardsJSON([]cards.Card{h[i[0]], h[i[1]]})+`}`)
			case stepDeclare:
				d := randomGame(r, g.Picked, g.Bid)
				do(t, g, p, actionJSON(action{Declare: &d}))
			case stepPush:
				switch {
				case len(g.Hands[p]) > handSize:
					do(t, g, p, `{"put":`+cardsJSON(g.Hands[p][:2])+`}`)
				case r.IntN(2) == 0:
					do(t, g, p, `{"take":true}`)
				default:
					do(t, g, p, `{"push":true}`)
				}
			case stepPlay:
				if len(g.Tricks) == 0 && len(g.Trick) == 0 {
					name := gameName(g.Game)
					if g.Ramsch {
						name = "Ramsch"
					}
					seen[name]++
				}
				f(g, p)
				ok := legal(g.kind(), g.Hands[p], g.Trick)
				do(t, g, p, `{"play":"`+ok[r.IntN(len(ok))].String()+`"}`)
			}
		}
		if g.Step != stepCount {
			t.Fatalf("deal %d did not end", seed)
		}
	}
	return seen
}

// Never an illegal move: over random positions of every kind of game, each level plays a legal card; whole
// evenings against the tablet at each level, with every home rule, end without a refused action.
func TestTabletLegal(t *testing.T) {
	n := 0
	seen := randomPositions(t, 150, func(g *state, p int) {
		ok := legal(g.kind(), g.Hands[p], g.Trick)
		for lv := 1; lv <= levels; lv++ {
			if lv == 3 && n%4 != 0 {
				continue // level 3 is slow; one position in four
			}
			a := decide(g.knowFor(p), lv, rand.New(rand.NewPCG(uint64(n), 3)), nil)
			if a.Play == nil || !cards.Has(ok, *a.Play) {
				t.Fatalf("level %d in %s played %v, legal %v", lv, gameName(g.Game), a.Play, ok)
			}
		}
		n++
	})
	if n < 1000 {
		t.Fatalf("only %d positions", n)
	}
	for _, k := range []string{"Clubs", "Spades", "Hearts", "Diamonds", "Grand", "Null", "Ramsch"} {
		got := 0
		for name, c := range seen {
			if len(name) >= len(k) && name[:len(k)] == k {
				got += c
			}
		}
		if got == 0 {
			t.Fatalf("no %s game among %v", k, seen)
		}
	}
	t.Logf("%d positions; games %v", n, seen)
	r := rand.New(rand.NewPCG(31, 31))
	for lv := 1; lv <= levels; lv++ {
		g := mk(t, `{"mode":"tablet","level":`+string(rune('0'+lv))+`,"kontra":true,"ramsch":true,"bock":true}`, uint64(lv))
		for i := 0; !g.Over; i++ {
			if i > 4000 {
				t.Fatalf("level %d: the evening does not end", lv)
			}
			step(t, g, r, [places]int{lv, lv, lv})
		}
	}
}

// The tablet bids only what a game it can play is worth: when its game falls short of the bid, the Skat held a
// jack that broke its run of matadors (3.6.3), which it could not know.
func TestNoOverbid(t *testing.T) {
	r := rand.New(rand.NewPCG(32, 32))
	games, short := 0, 0
	for lv := 1; lv <= levels; lv++ {
		deals := map[int]int{1: 300, 2: 300, 3: 120}[lv]
		for seed := range uint64(deals) {
			g := mk(t, `{"mode":"tablet","level":`+string(rune('0'+lv))+`}`, seed+100)
			for g.Step != stepCount && g.Step != stepPlay {
				p := g.turn()
				if p == 0 {
					act(t, g, 0, actionJSON(decide(g.knowFor(0), lv, r, nil)))
					continue
				}
				step(t, g, r, [places]int{lv, lv, lv})
			}
			if g.Declarer < 0 {
				continue
			}
			games++
			v := valueAt(g.Game, g.twelve())
			if g.Game.Kind == kindNull || v >= g.Bid {
				continue
			}
			short++
			jack := false
			for _, c := range g.dealtSkat() {
				jack = jack || c.Rank() == cards.Jack
			}
			if !jack {
				t.Fatalf("level %d deal %d: %s is worth %d, bid %d, no jack in the Skat; hand %v", lv, seed,
					gameName(g.Game), v, g.Bid, g.Dealt[g.Declarer])
			}
		}
	}
	t.Logf("%d games declared, %d short by the Skat's jack", games, short)
	if games < 200 {
		t.Fatalf("only %d games", games)
	}
}

// The work is capped by counts; the time is logged for the report.
func TestThinkTime(t *testing.T) {
	for lv := 2; lv <= levels; lv++ {
		var slow, sum time.Duration
		most, n := 0, 0
		r := rand.New(rand.NewPCG(33, uint64(lv)))
		randomPositions(t, map[int]int{2: 40, 3: 16}[lv], func(g *state, p int) {
			work := 0
			t0 := time.Now()
			decide(g.knowFor(p), lv, r, &work)
			d := time.Since(t0)
			if work > capWork(lv) {
				t.Fatalf("level %d: work %d, cap %d", lv, work, capWork(lv))
			}
			slow, sum, most, n = max(slow, d), sum+d, max(most, work), n+1
		})
		t.Logf("level %d on %s/%s: %d plays, mean %v, slowest %v, %d samples a card, most work %d (cap %d)",
			lv, runtime.GOOS, runtime.GOARCH, n, sum/time.Duration(n), slow, capSamples[lv], most, capWork(lv))
	}
	// The put-away (66 pairs) and the bidding.
	g := mk(t, `{"mode":"tablet","level":3}`, 34)
	twelve := append(append([]cards.Card{}, g.Hands[0]...), g.Skat...)
	work := 0
	t0 := time.Now()
	bestPut(twelve, 18, 3, &work)
	t.Logf("put-away: %v, work %d", time.Since(t0), work)
	if work > capWork(3) {
		t.Fatal("the put-away over the cap")
	}
}

// TestLevelsDiffer: over many deals against level 1 tablets, a higher level at place 0 scores more on the list.
func TestLevelsDiffer(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, hi := range []int{2, 3} {
		r := rand.New(rand.NewPCG(35, uint64(hi)))
		n := map[int]int{2: 300, 3: 150}[hi]
		mine, others, deals := 0, 0, 0
		for seed := uint64(0); deals < n; seed++ {
			g := mk(t, `{"mode":"tablet","level":1,"deals":36}`, seed+200)
			lv := [places]int{hi, 1, 1}
			for !g.Over && deals < n {
				playDeal(t, g, r, lv)
				s := g.List[len(g.List)-1].Score
				mine += s[0]
				others += s[1] + s[2]
				deals++
				if !g.Over {
					step(t, g, r, lv)
				}
			}
		}
		a, b := float64(mine)/float64(n), float64(others)/float64(2*n)
		t.Logf("level %d: %.1f a deal on the list, level 1: %.1f (%d deals)", hi, a, b, n)
		if a <= b+2 {
			t.Fatalf("level %d is not better than level 1: %.1f to %.1f", hi, a, b)
		}
	}
}
