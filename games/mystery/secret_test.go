package mystery

import (
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"gamespaper/kit"
)

// twin: a copy of g where everything place p cannot see is dealt again from one deal that fits what p knows:
// the other hands, the answer, the cards shown to other seats, and the other person's sheet and switches.
func twin(t *testing.T, g *state, p int, w *world, rnd *rand.Rand) *state {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	var c state
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	for q := range c.Places {
		c.Hands[q] = c.Hands[q][:0]
	}
	for card, at := range w {
		switch {
		case at == maxPlaces:
			c.Key[kindOf(card)] = card
		case at >= 0:
			c.Hands[at] = append(c.Hands[at], card)
		}
	}
	for i, e := range c.Log {
		if !e.question() || e.Shown < 0 || e.By == p || e.To == p {
			continue
		}
		var held []int
		for _, card := range e.Ask {
			if int(w[card]) == e.To {
				held = append(held, card)
			}
		}
		if len(held) == 0 {
			t.Fatalf("a shown card without a held one: %+v", e)
		}
		c.Log[i].Shown = held[rnd.IntN(len(held))]
	}
	for s := range 2 {
		if c.place(s) == p && (s == 0 || c.Mode == "linked") {
			continue
		}
		for i := range c.Sheets[s] {
			c.Sheets[s][i] = rnd.IntN(4)
		}
		c.Fill[s], c.Taught[s] = rnd.IntN(2) == 0, rnd.IntN(2) == 0
	}
	b, err = json.Marshal(&c)
	if err != nil {
		t.Fatal(err)
	}
	gg, err := load(b)
	if err != nil {
		t.Fatalf("the twin does not load: %v", err)
	}
	return gg.(*state)
}

// secretCheck: for each place, a few deals that fit what it knows give the same knowledge, and for a person's
// seat the same view to the byte. So no view and no tablet seat learns more than its seat may know.
func secretCheck(t *testing.T, g *state, rnd *rand.Rand) int {
	t.Helper()
	if g.over() {
		return 0
	}
	n := 0
	for p := range g.Places {
		k := g.knowFor(p)
		var worlds []world
		m, _ := k.deduce(k.start(), true)
		k.walk(m, 200_000, rnd, func(w *world) bool {
			worlds = append(worlds, *w)
			return len(worlds) < 3
		})
		if len(worlds) == 0 {
			u, nn, done := k.exact(k.start(), 2_000_000)
			_, ok := k.deduce(k.start(), true)
			t.Fatalf("place %d: no deal fits what it knows; exact %v %d %v deduce %v\nknow %+v\nhands %v key %v", p, u, nn, done, ok, k, g.Hands, g.Key)
		}
		for _, w := range worlds {
			c := twin(t, g, p, &w, rnd)
			if !reflect.DeepEqual(c.knowFor(p), k) {
				t.Fatalf("place %d knows different things in a twin deal", p)
			}
			for s := range g.Seats() {
				if g.place(s) != p {
					continue
				}
				a, _ := json.Marshal(g.ViewFor(s))
				b, _ := json.Marshal(c.ViewFor(s))
				if string(a) != string(b) {
					t.Fatalf("seat %d sees the hidden deal:\n%s\n%s", s, a, b)
				}
			}
			n++
		}
	}
	return n
}

// TestSecrecy plays games of two persons on two tablets and of one person, with tablet seats at mixed levels,
// and checks every state, the show step of a person included.
func TestSecrecy(t *testing.T) {
	games := 12
	if testing.Short() {
		games = 4
	}
	twins := 0
	for _, opts := range []string{linked4, linked3, tab4, tab3} {
		for i := range games {
			gg, err := newGame(json.RawMessage(opts), kit.Rand(uint64(i), 99))
			if err != nil {
				t.Fatal(err)
			}
			g := gg.(*state)
			rnd := kit.Rand(uint64(i), 5)
			for j := 0; !g.over(); j++ {
				if j > 200 {
					t.Fatal("no end")
				}
				// sheets of the persons get a few marks, so the twins change them
				act(t, g, 0, `{"mark":[3,1,2]}`)
				twins += secretCheck(t, g, rnd)
				p := g.d.turn
				m := decide(g.knowFor(p), 1+(i+p)%3, kit.Rand(uint64(j), uint64(p)), nil)
				if m.guess != nil {
					err = g.guess(p, m.guess)
				} else {
					err = g.ask(p, m.ask, m.to, m.lantern)
				}
				if err != nil {
					t.Fatal(err)
				}
				if g.d.step == stepShow {
					twins += secretCheck(t, g, rnd)
					e := g.Log[len(g.Log)-1]
					held := g.heldOf(e)
					if err := g.show(e.To, held[len(held)-1]); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
	t.Logf("%d twin deals compared", twins)
}

// TestViewHidesHands: no view lists a card of another hand or the answer as the seat's own, and the answer
// is empty until the end.
func TestViewHidesHands(t *testing.T) {
	g := fixed(t, linked4)
	for s := range 2 {
		v := viewOf(t, g, s)
		if !slices.Equal(v.Mine, g.Hands[g.place(s)]) || len(v.Key) != 0 || len(v.CanShow) != 0 || len(v.Ends) != 0 {
			t.Fatalf("seat %d: %+v", s, v)
		}
	}
}

// TestShowStreamRepeat: a tablet seat that shows a card again still draws once from the game's stream, so the
// stream stands at the same place whether or not it showed one of the named cards before.
func TestShowStreamRepeat(t *testing.T) {
	for seed := range uint64(40) {
		a, b := newRandom(t, tab4, 700+seed), newRandom(t, tab4, 700+seed)
		h := a.Hands[1]
		// a: the tablet seat shows one of its first two cards; b: one of its last two. One draw each.
		if err := a.ask(0, h[:2], 1, true); err != nil {
			t.Fatal(err)
		}
		if err := b.ask(0, h[2:4], 1, true); err != nil {
			t.Fatal(err)
		}
		before := a.Log[len(a.Log)-1].Shown
		for a.d.turn != 0 {
			pass(t, a)
			pass(t, b)
		}
		// the same question in both: a shows its card again, b picks a new one
		if err := a.ask(0, h[:2], 1, true); err != nil {
			t.Fatal(err)
		}
		if err := b.ask(0, h[:2], 1, true); err != nil {
			t.Fatal(err)
		}
		if got := a.Log[len(a.Log)-1].Shown; got != before {
			t.Fatalf("seed %d: shown %d before, %d now", seed, before, got)
		}
		if x, y := a.rnd.Uint64(), b.rnd.Uint64(); x != y {
			t.Fatalf("seed %d: the stream stands elsewhere after a card shown again", seed)
		}
	}
}
