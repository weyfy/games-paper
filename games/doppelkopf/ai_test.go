package doppelkopf

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"testing"
	"time"

	"gamespaper/kit/cards"
)

// steer: one action before the play, chosen at random among those the rules allow, so every kind of game comes
// up: reservations, each solo, the wedding, poverty. The poor player's and the taker's cards come from the
// tablet's own choice.
func steer(t *testing.T, g *state, r *rand.Rand) {
	t.Helper()
	p := g.turn()
	switch g.Step {
	case stepHealth:
		a := `{"healthy":true}`
		if r.IntN(5) == 0 || g.canWed(p) && r.IntN(5) > 0 || g.canPoor(p) {
			a = `{"reserve":true}`
		}
		do(t, g, p, a)
	case stepName:
		tries := []string{`{"solo":"` + soloKinds[r.IntN(len(soloKinds))] + `"}`, `{"wedding":true}`, `{"poverty":true}`,
			`{"pass":true}`}
		r.Shuffle(len(tries), func(i, j int) { tries[i], tries[j] = tries[j], tries[i] })
		if g.canWed(p) && r.IntN(5) > 0 {
			tries = append([]string{`{"wedding":true}`}, tries...)
		}
		for _, a := range tries {
			if doErr(g, p, a) == nil {
				return
			}
		}
		t.Fatalf("no answer in step %s to %v", g.Step, g.Qs[g.Asked])
	case stepOffer:
		do(t, g, p, []string{`{"take":true}`, `{"pass":true}`}[r.IntN(2)])
	default:
		do(t, g, p, actionJSON(decide(g.knowFor(p), 1, r, nil)))
	}
}

// gameKey names the kind of game for the fuzz's tally.
func (g *state) gameKey() string {
	switch {
	case g.Type == typeSolo:
		return g.Kind
	case g.Type == typeNormal && g.Silent:
		return "silent"
	case g.Type == typeWedding && g.Clar > 0 && g.Partner < 0:
		return "wedding alone"
	}
	return g.Type
}

// randomPositions plays steered games and calls f at each turn in the play with its place; the tablet at
// level lv plays every place. It returns how often each kind of game came up.
func randomPositions(t *testing.T, opts string, games int, lv func() int, f func(g *state, p int)) map[string]int {
	t.Helper()
	seen := map[string]int{}
	r := rand.New(rand.NewPCG(31, uint64(len(opts))))
	g := mk(t, opts, 31)
	for range games {
		for i := 0; g.Step != stepPlay; i++ {
			if i > 200 {
				t.Fatal("no game")
			}
			steer(t, g, r)
		}
		for g.Step == stepPlay {
			p := g.turn()
			if f != nil {
				f(g, p)
			}
			a := decide(g.knowFor(p), lv(), r, nil)
			if err := doErr(g, p, actionJSON(a)); err != nil {
				t.Fatalf("%s, %s: the tablet's %s at place %d is refused: %v", opts, g.gameKey(), actionJSON(a), p, err)
			}
		}
		seen[g.List[len(g.List)-1].key()]++
		if g.Over {
			g = mk(t, opts, uint64(r.IntN(1000)))
			continue
		}
		act(t, g, 0, `{"next":true}`)
		if g.Mode == cards.Linked {
			act(t, g, 1, `{"next":true}`)
		}
	}
	return seen
}

func (r row) key() string {
	switch {
	case r.Type == typeSolo:
		return r.Kind
	case r.Type == typeNormal && r.Solo >= 0:
		return "silent"
	case r.Type == typeWedding && r.Solo >= 0:
		return "wedding alone"
	}
	return r.Type
}

// The fuzz: over every kind of game and each home rule, the tablet's every action at levels 1 to 3 is allowed,
// announcements included. Every kind of game comes up over the four sets together: a linked game deals from the
// secure source (the room deals), so its games differ from run to run; the tablet games are seeded.
func TestTabletLegal(t *testing.T) {
	n := 220
	if testing.Short() {
		n = 60
	}
	all := map[string]int{}
	for _, opts := range []string{`{"mode":"tablet","level":1,"poverty":true,"deals":24}`,
		`{"mode":"linked","level":1,"second":true,"poverty":true,"deals":24}`,
		`{"mode":"tablet","level":1,"noNines":true,"poverty":true,"deals":24}`,
		`{"mode":"tablet","level":1,"deals":24,"duty":true}`} {
		r := rand.New(rand.NewPCG(32, 32))
		seen := randomPositions(t, opts, n, func() int { return 1 + r.IntN(2) + r.IntN(8)/7 }, nil)
		t.Logf("%s: %v", opts, seen)
		for k, x := range seen {
			all[k] += x
		}
		if seen[typeNormal] == 0 || seen[typeWedding] == 0 {
			t.Errorf("%s: %v", opts, seen)
		}
	}
	for _, k := range append([]string{typeNormal, "silent", typeWedding, typePoverty}, soloKinds...) {
		if all[k] == 0 {
			t.Errorf("no %s game", k)
		}
	}
}

// The wedding alone is too rare to come up at random: the fixed deal plays it at each level.
func TestTabletLegalWeddingAlone(t *testing.T) {
	for lv := 1; lv <= levels; lv++ {
		g := wedding(t, aloneHands())
		for _, s := range []string{"TH", "AS", "JS", "QH", "TH", "AS", "JS", "QH", "QC", "TS", "QS", "QD"} {
			play(t, g, s)
		}
		r := rand.New(rand.NewPCG(38, uint64(lv)))
		for g.Step == stepPlay {
			p := g.turn()
			do(t, g, p, actionJSON(decide(g.knowFor(p), lv, r, nil)))
		}
		if g.List[0].key() != "wedding alone" {
			t.Fatal(g.List[0])
		}
	}
}

// The tablet's announcements: it says Re only with a hand to back it, and never at level 1.
func TestTabletSays(t *testing.T) {
	says := [levels + 1]int{}
	for lv := 1; lv <= levels; lv++ {
		g := mk(t, `{"mode":"tablet","level":1,"deals":24}`, 36)
		for range 200 {
			g.deal()
			healthy(t, g)
			for p := range places {
				k := g.knowFor(p)
				if wantSay(k, lv) > 0 {
					says[lv]++
				}
			}
		}
	}
	t.Logf("first-turn announcements in 800 hands by level: %v", says[1:])
	if says[1] != 0 || says[2] == 0 || says[3] == 0 {
		t.Fatal(says)
	}
}

// The samples the search plays on: every hand of the right size, the unseen cards dealt out exactly, each
// fixed card where it is known to be, no trump to a hand known to hold none, no queen of clubs to a known
// Kontra player.
func TestSamples(t *testing.T) {
	r := rand.New(rand.NewPCG(37, 37))
	n, loose := 0, 0
	randomPositions(t, `{"mode":"tablet","level":1,"poverty":true,"deals":24}`, 120, func() int { return 1 }, func(g *state, p int) {
		k := g.knowFor(p)
		for range 3 {
			work := 0
			hs, ok := k.sample(r, &work)
			if !ok {
				continue
			}
			n++
			all := append([]cards.Card{}, g.seenBy(p)...)
			if p == g.Poor || p == g.Taker {
				all = append([]cards.Card{}, g.Hands[p]...)
				for _, t := range g.Tricks {
					all = append(all, t.Cards...)
				}
				all = append(all, g.Trick...)
			}
			for q := range places {
				if len(hs[q]) != len(g.Hands[q]) {
					t.Fatalf("place %d: %d cards, holds %d", q, len(hs[q]), len(g.Hands[q]))
				}
				if !cards.HasAll(hs[q], k.fixed[q]) {
					t.Fatalf("place %d lacks its known cards %v", q, k.fixed[q])
				}
				if q != p {
					all = append(all, hs[q]...)
				}
				if q != p && k.party[q] == 1 && g.Type == typeNormal && cards.Has(hs[q], queenClubs) {
					loose++
				}
			}
			if cards.CheckCopies(pack(g.Set.NoNines), copies, true, all) != nil {
				t.Fatalf("the sample does not make up the pack: %v\nplace %d type %s step %s hands %v\nsample %v\nfixed %v", cards.CheckCopies(pack(g.Set.NoNines), copies, true, all), p, g.Type, g.Step, g.Hands, hs, k.fixed)
			}
		}
	})
	t.Logf("%d samples, %d with a club queen at a known Kontra place", n, loose)
	if n < 1000 || loose > n/50 {
		t.Fatal("samples")
	}
}

// The work is capped by counts; the time is logged for the report.
func TestThinkTime(t *testing.T) {
	for lv := 1; lv <= levels; lv++ {
		var slow, sum time.Duration
		most, n := 0, 0
		r := rand.New(rand.NewPCG(33, uint64(lv)))
		games := map[int]int{1: 20, 2: 20, 3: 10}[lv]
		randomPositions(t, `{"mode":"tablet","level":1,"poverty":true,"deals":24}`, games, func() int { return 1 }, func(g *state, p int) {
			work := 0
			t0 := time.Now()
			decide(g.knowFor(p), lv, r, &work)
			d := time.Since(t0)
			if work > capWork(lv) {
				t.Fatalf("level %d: work %d, cap %d", lv, work, capWork(lv))
			}
			slow, sum, most, n = max(slow, d), sum+d, max(most, work), n+1
		})
		t.Logf("level %d on %s/%s: %d plays, mean %v, slowest %v, %d samples, %d nodes a card, most work %d (cap %d)",
			lv, runtime.GOOS, runtime.GOARCH, n, sum/time.Duration(n), slow, capSamples[lv], capNodes[lv], most, capWork(lv))
	}
}

// TestLevelsDiffer: against level-1 tablets, a higher level at place 0 scores more on the list; level 3 beats
// level 2 the same way.
func TestLevelsDiffer(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, c := range []struct{ hi, lo, n int }{{2, 1, 600}, {3, 1, 300}, {3, 2, 1200}} {
		r := rand.New(rand.NewPCG(35, uint64(c.hi*10+c.lo)))
		mine, others, deals := 0, 0, 0
		for seed := uint64(0); deals < c.n; seed++ {
			g := mk(t, fmt.Sprintf(`{"mode":"tablet","level":%d,"deals":24}`, c.lo), seed+200)
			lv := [places]int{c.hi, c.lo, c.lo, c.lo}
			for !g.Over && deals < c.n {
				playDeal(t, g, r, lv)
				s := g.List[len(g.List)-1].Score
				mine += s[0]
				others += s[1] + s[2] + s[3]
				deals++
				if !g.Over {
					step(t, g, r, lv)
				}
			}
		}
		a, b := float64(mine)/float64(c.n), float64(others)/float64(3*c.n)
		t.Logf("level %d: %+.2f a game on the list, level %d: %+.2f (%d games)", c.hi, a, c.lo, b, c.n)
		if a <= b+0.3 {
			t.Errorf("level %d is not better than level %d: %.2f to %.2f", c.hi, c.lo, a, b)
		}
	}
}

// The search's moves and their take-backs: after any line of play taken back, the deal is as it was, the open
// trick's cards included.
func TestSimBack(t *testing.T) {
	r := rand.New(rand.NewPCG(39, 39))
	n := 0
	randomPositions(t, `{"mode":"tablet","level":1,"poverty":true,"deals":24}`, 60, func() int { return 1 }, func(g *state, p int) {
		k := g.knowFor(p)
		hs, ok := k.sample(r, new(int))
		if !ok {
			return
		}
		s := newSim(k, hs)
		show := func() string { // the trick beyond its cards is scratch
			x := *s
			for i := x.n; i < places; i++ {
				x.trick[i] = 0
			}
			return fmt.Sprintf("%+v", x)
		}
		before := show()
		us := []undo{}
		for !s.over() && r.IntN(30) > 0 {
			ms := legal(s.kind, s.hands[s.turn], s.trick[:s.n])
			us = append(us, s.move(ms[r.IntN(len(ms))]))
		}
		for i := len(us) - 1; i >= 0; i-- {
			s.back(us[i])
		}
		if after := show(); after != before {
			t.Fatalf("taken back:\n%s\n%s", before, after)
		}
		budget := 500
		s.search(-1, 241, 2, &budget)
		if after := show(); after != before {
			t.Fatalf("after the search:\n%s\n%s", before, after)
		}
		n++
	})
	if n < 500 {
		t.Fatal(n)
	}
}
