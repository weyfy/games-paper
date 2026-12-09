package canasta

import (
	"strings"
	"testing"
)

// The rule table: each case names its place on the rules page the brief names, as "page/<section>", where the
// section is the page's heading: Cards, Deal, Melds (Melds in Classic Canasta), Play, Frozen (Frozen Discard
// Pile), Minimum (Initial Meld Requirement), Threes, Out (End of the hand: Going Out), Scoring (Classic
// Canasta Scoring), Two (Canasta for two players) and OneCard (its One-card Draw). Points the page does not
// settle are not cases; the report lists them. A case of the app's own (the form of an action, not a rule of the
// page) is "app/<part>", so the page's cases count apart.

type ruleCase struct {
	place, name string
	f           func(t *testing.T)
}

func TestRules(t *testing.T) {
	cs := ruleCases()
	if len(cs) < 60 {
		t.Fatalf("%d rule cases", len(cs))
	}
	seen, page, app := map[string]bool{}, 0, 0
	for _, c := range cs {
		n := c.place + " " + c.name
		if seen[n] || c.place == "" {
			t.Fatalf("case %q twice or without its place", n)
		}
		switch {
		case strings.HasPrefix(c.place, "page/"):
			page++
		case strings.HasPrefix(c.place, "app/"):
			app++
		default:
			t.Fatalf("case %q: its place is neither page/ nor app/", n)
		}
		seen[n] = true
		t.Run(n, c.f)
	}
	t.Logf("%d cases: %d rules of the page, %d of the app", len(cs), page, app)
}

// deck: a pack that deals hands h0 (the first player, seat 0) and h1, turns up the cards up, and then gives
// next from the stock; the rest of the pack lies below.
func deck(t *testing.T, h0, h1, up, next string) []card {
	t.Helper()
	a, b := cs(h0), cs(h1)
	if len(a) != handSize || len(b) != handSize {
		t.Fatal("deck: 15 cards a hand")
	}
	var top []card // from the top down
	for i := range handSize {
		top = append(top, a[i], b[i])
	}
	top = append(append(top, cs(up)...), cs(next)...)
	rest := pack()
	for _, c := range top {
		if !remove(&rest, c) {
			t.Fatalf("deck: %v too often", c)
		}
	}
	for i := len(top) - 1; i >= 0; i-- {
		rest = append(rest, top[i])
	}
	return rest
}

func dealt(t *testing.T, d []card) *state {
	t.Helper()
	g := mk(t, `{"mode":"linked","level":1}`, 1)
	g.Dealer = 1
	g.dealFrom(d)
	if err := g.valid(); err != nil {
		t.Fatalf("the deal is not valid: %v", err)
	}
	return g
}

func valueOf(t *testing.T, s string, want int) {
	t.Helper()
	for _, c := range cs(s) {
		if c.value() != want {
			t.Fatalf("%v is worth %d, want %d", c, c.value(), want)
		}
	}
}

// last: the count of the hand just ended, for side p.
func last(t *testing.T, g *state, p int) count {
	t.Helper()
	if g.Step != stepCount || len(g.List) == 0 {
		t.Fatalf("the hand did not end: step %s", g.Step)
	}
	return g.List[len(g.List)-1].T[p]
}

func meldOf(t *testing.T, g *state, p int, k string) meld {
	t.Helper()
	kk, _ := parseKind(k)
	i := findMeld(g.Melds[p], kk)
	if i < 0 {
		t.Fatalf("no meld of %s", k)
	}
	return g.Melds[p][i]
}

func wantErr(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v, want %q", err, want)
	}
}

// Two canastas for a side that may go out, and a plain side with one meld.
const (
	twoCanastas = "K:KS KS KH KH KD KD KC|Q:QS QS QH QH QD QD 2C"
	oneCanasta  = "K:KS KS KH KH KD KD KC"
	aMeld       = "A:AS AH AD"
)

func ruleCases() []ruleCase {
	return []ruleCase{
		// The cards and their values.
		{"page/Cards", "two packs and four jokers make 108 cards", func(t *testing.T) {
			if err := checkPack(pack()); err != nil || len(pack()) != packSize || packSize != 108 {
				t.Fatal(err, len(pack()))
			}
			if n := tally(pack())[joker]; n != 4 {
				t.Fatalf("%d jokers", n)
			}
		}},
		{"page/Cards", "jokers and twos are wild", func(t *testing.T) {
			for _, c := range cs("JK 2S 2H 2D 2C") {
				if !c.wild() || c.natural() {
					t.Fatalf("%v not wild", c)
				}
			}
			for _, c := range cs("AS KH 4D") {
				if c.wild() {
					t.Fatalf("%v wild", c)
				}
			}
		}},
		{"page/Scoring", "a joker is worth 50", func(t *testing.T) { valueOf(t, "JK", 50) }},
		{"page/Scoring", "aces and twos are worth 20", func(t *testing.T) { valueOf(t, "AS AH AD AC 2S 2H 2D 2C", 20) }},
		{"page/Scoring", "kings down to eights are worth 10", func(t *testing.T) { valueOf(t, "KS QH JD TC 9S 8H", 10) }},
		{"page/Scoring", "sevens down to fours are worth 5", func(t *testing.T) { valueOf(t, "7S 6H 5D 4C", 5) }},
		{"page/Scoring", "a black three is worth 5", func(t *testing.T) { valueOf(t, "3S 3C", 5) }},

		// The deal.
		{"page/Two", "each player gets 15 cards", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1}`, 7)
			for p := range 2 {
				if n := len(g.Hands[p]) + len(g.Red[p]); n != 15 && len(g.Hands[p]) != 15 {
					t.Fatalf("seat %d holds %d", p, len(g.Hands[p]))
				}
			}
		}},
		{"page/Deal", "a wild upcard: the next card goes on it, and the pile is frozen", func(t *testing.T) {
			g := dealt(t, deck(t, "4S 4H 5S 5H 6S 6H 7S 7H 8S 8H 9S 9H TS TH JS",
				"4D 4C 5D 5C 6D 6C 7D 7C 8D 8C 9D 9C TD TC JD", "JK KS", ""))
			if len(g.Pile) != 2 || g.Pile[1] != cs("KS")[0] || !g.frozen() {
				t.Fatalf("pile %v frozen %v", g.Pile, g.frozen())
			}
		}},
		{"page/Deal", "a red three upcard: the next card goes on it, and the pile is frozen", func(t *testing.T) {
			g := dealt(t, deck(t, "4S 4H 5S 5H 6S 6H 7S 7H 8S 8H 9S 9H TS TH JS",
				"4D 4C 5D 5C 6D 6C 7D 7C 8D 8C 9D 9C TD TC JD", "3H 2C 9S", ""))
			if len(g.Pile) != 3 || !g.frozen() || pileBlock(g.spot(0)) != "" {
				t.Fatalf("pile %v", g.Pile)
			}
		}},
		{"page/Threes", "a red three dealt is laid out at once and replaced", func(t *testing.T) {
			g := dealt(t, deck(t, "3H 4H 5S 5H 6S 6H 7S 7H 8S 8H 9S 9H TS TH JS",
				"4D 3D 5D 5C 6D 6C 7D 7C 8D 8C 9D 9C TD TC JD", "KS", "AS AH"))
			for p, want := range []string{"AS", "AH"} {
				if len(g.Red[p]) != 1 || len(g.Hands[p]) != 15 || countKind(g.Hands[p], kAce) != 1 {
					t.Fatalf("seat %d (wants %s): red %v hand %v", p, want, g.Red[p], g.Hands[p])
				}
			}
		}},

		// A turn.
		{"page/Two", "a draw takes two cards", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S 7S", "5H 6H 7H"}, pile: "4C", stockTop: "9S 8S"})
			act(t, g, 0, `{"draw":true}`)
			if len(g.Hands[0]) != 5 || g.Step != stepMeld || len(g.Got) != 2 {
				t.Fatalf("hand %v", g.Hands[0])
			}
		}},
		{"page/Play", "no meld or discard before the draw", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S 7S", "5H 6H 7H"}, pile: "4C"})
			refused(t, g, 0, `{"discard":"5"}`, "draw first")
			refused(t, g, 0, `{"meld":[{"k":"5","n":3}]}`, "draw first")
		}},
		{"page/Play", "one draw a turn", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S 7S", "5H 6H 7H"}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"draw":true}`, "drew already")
			refused(t, g, 0, `{"take":[]}`, "drew already")
		}},
		{"page/Play", "the discard ends the turn", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S 7S", "5H 6H 7H"}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"6"}`)
			if g.Turn != 1 || g.Step != stepDraw || g.Pile[len(g.Pile)-1].kind() != 6 {
				t.Fatal(g.Turn, g.Step)
			}
		}},
		{"page/Play", "a discard must be a card held", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S 7S", "5H 6H 7H"}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"discard":"K"}`, "not in your hand")
		}},
		{"page/Threes", "a red three drawn is laid out and replaced", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S 7S", "5H 6H 7H"}, pile: "4C", stockTop: "9S 8S 3H"})
			act(t, g, 0, `{"draw":true}`)
			if len(g.Red[0]) != 1 || len(g.Hands[0]) != 5 || countKind(g.Hands[0], 8) != 1 || countKind(g.Hands[0], 9) != 1 {
				t.Fatalf("red %v hand %v", g.Red[0], g.Hands[0])
			}
		}},

		// Melds.
		{"page/Melds", "three natural cards of a rank make a meld", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 5D 6S 7S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"meld":[{"k":"5","n":3}]}`)
			if m := meldOf(t, g, 0, "5"); len(m.Cards) != 3 {
				t.Fatal(m)
			}
		}},
		{"page/Melds", "two natural cards and a wild card make a meld", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 2D 6S 7S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"meld":[{"k":"5","n":2,"two":1}]}`)
		}},
		{"page/Melds", "one natural card and two wild cards are no meld", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 2H JK 6S 7S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"meld":[{"k":"5","n":1,"two":1,"joker":1}]}`, "")
		}},
		{"page/Melds", "two cards are no meld", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 6S 7S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"meld":[{"k":"5","n":2}]}`, "")
		}},
		{"page/Melds", "wild cards alone are no meld", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"2S 2H JK 6S 7S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"meld":[{"k":"2","n":3}]}`, "")
			refused(t, g, 0, `{"meld":[{"k":"X","n":3}]}`, "")
		}},
		{"page/Melds", "three wild cards in a meld are the most", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 5D 5C 2S 2H JK JK 7S 7H", "6H 7D"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"meld":[{"k":"5","n":4,"two":2,"joker":2}]}`, "")
			act(t, g, 0, `{"meld":[{"k":"5","n":4,"two":2,"joker":1}]}`)
			refused(t, g, 0, `{"meld":[{"k":"5","joker":1}]}`, "")
		}},
		{"page/Melds", "a side has one meld of a rank: more cards join it", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"AC AC 6S 7S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"meld":[{"k":"A","n":2}]}`)
			if len(g.Melds[0]) != 1 || len(meldOf(t, g, 0, "A").Cards) != 5 {
				t.Fatal(g.Melds[0])
			}
		}},
		{"app/Action", "one action names a rank once", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 5D 5C 5S 5H 7S", "6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"meld":[{"k":"5","n":3},{"k":"5","n":3}]}`, "one meld of each rank")
		}},
		{"page/Melds", "a wild card may join a meld already down", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"2S 6S 7S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"meld":[{"k":"A","two":1}]}`)
			if meldOf(t, g, 0, "A").wilds() != 1 {
				t.Fatal(g.Melds[0])
			}
		}},
		{"page/Melds", "seven natural cards are a natural canasta", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"AS AH AC AC 6S 7S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"meld":[{"k":"A","n":4}]}`)
			if m := meldOf(t, g, 0, "A"); !m.canasta() || !m.pure() {
				t.Fatal(m)
			}
		}},
		{"page/Melds", "seven cards with a wild card are a mixed canasta", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"AS AH AC JK 6S 7S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"meld":[{"k":"A","n":3,"joker":1}]}`)
			if m := meldOf(t, g, 0, "A"); !m.canasta() || m.pure() {
				t.Fatal(m)
			}
		}},
		{"page/Melds", "a wild card added to a natural canasta makes it mixed", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"2S 6S 7S", "5C 6H 7H"}, melds: [2]string{oneCanasta}, pile: "4C", step: stepMeld})
			if !meldOf(t, g, 0, "K").pure() {
				t.Fatal("not natural before")
			}
			act(t, g, 0, `{"meld":[{"k":"K","two":1}]}`)
			if m := meldOf(t, g, 0, "K"); m.pure() || !m.canasta() {
				t.Fatal(m)
			}
		}},

		// The first-meld minimum.
		{"page/Minimum", "below 0 the minimum is 15", func(t *testing.T) {
			if need(-5) != 15 || need(-3000) != 15 {
				t.Fatal(need(-5))
			}
		}},
		{"page/Minimum", "from 0 to 1495 the minimum is 50", func(t *testing.T) {
			if need(0) != 50 || need(1495) != 50 {
				t.Fatal(need(0), need(1495))
			}
		}},
		{"page/Minimum", "from 1500 to 2995 the minimum is 90", func(t *testing.T) {
			if need(1500) != 90 || need(2995) != 90 {
				t.Fatal(need(1500), need(2995))
			}
		}},
		{"page/Minimum", "from 3000 the minimum is 120", func(t *testing.T) {
			if need(3000) != 120 || need(4995) != 120 {
				t.Fatal(need(3000))
			}
		}},
		{"page/Minimum", "a first meld under 50 is refused at a score of 0", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"8S 8H 8D 6S 7S", "5C 6H 7H"}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"meld":[{"k":"8","n":3}]}`, "first meld: 50 points or more; these are 30")
		}},
		{"page/Minimum", "several melds together meet the minimum", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"8S 8H 8D KS KH KD 6S 7S", "5C 6H 7H"}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"meld":[{"k":"8","n":3},{"k":"K","n":3}]}`)
		}},
		{"page/Minimum", "at a score of -100 a meld of 15 is enough", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 5D 6S 7S", "5C 6H 7H"}, pile: "4C", step: stepMeld, score: [2]int{-100, 0}})
			act(t, g, 0, `{"meld":[{"k":"5","n":3}]}`)
		}},
		{"page/Minimum", "at 1500 a meld of 60 is refused and 90 is enough", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"AS AH AD KS KH KD 6S 7S", "5C 6H 7H"}, pile: "4C", step: stepMeld, score: [2]int{1500, 0}})
			refused(t, g, 0, `{"meld":[{"k":"A","n":3}]}`, "first meld: 90")
			act(t, g, 0, `{"meld":[{"k":"A","n":3},{"k":"K","n":3}]}`)
		}},
		{"page/Minimum", "at 3000 a meld of 90 is refused", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"AS AH AD KS KH KD 6S 7S", "5C 6H 7H"}, pile: "4C", step: stepMeld, score: [2]int{3000, 0}})
			refused(t, g, 0, `{"meld":[{"k":"A","n":3},{"k":"K","n":3}]}`, "first meld: 120 points or more; these are 90")
		}},
		{"page/Minimum", "the top card of the pile counts toward the minimum", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"KS KH 8S 8H 8D 6S", "5C 6H 7H"}, pile: "4C KD"})
			refused(t, g, 0, `{"take":[{"k":"K","n":2}]}`, "first meld: 50 points or more; these are 30 with the top card")
			act(t, g, 0, `{"take":[{"k":"K","n":2},{"k":"8","n":3}]}`)
		}},
		{"page/Minimum", "the cards under the top do not count toward the minimum", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"KS KH 6S 7S", "5C 6H 7H"}, pile: "AS AH JK KD"})
			refused(t, g, 0, `{"take":[{"k":"K","n":2}]}`, "first meld")
		}},
		{"page/Threes", "red threes do not count toward the minimum", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"8S 8H 8D 6S 7S", "5C 6H 7H"}, red: [2]string{"3H 3D"}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"meld":[{"k":"8","n":3}]}`, "these are 30")
		}},
		{"page/Minimum", "a side with a meld down has no minimum", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 5D 6S 7S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", step: stepMeld, score: [2]int{3000, 0}})
			act(t, g, 0, `{"meld":[{"k":"5","n":3}]}`)
		}},

		// Taking the pile.
		{"page/Play", "two natural cards of its rank take the pile", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"KS KH 5S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C 6C KD"})
			act(t, g, 0, `{"take":[{"k":"K","n":2}]}`)
			if len(g.Pile) != 0 || len(g.Hands[0]) != 3 || len(meldOf(t, g, 0, "K").Cards) != 3 {
				t.Fatal(g.Hands[0], g.Pile)
			}
		}},
		{"page/Play", "one natural card and a wild card take an open pile", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"KS 2C 5S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C KD"})
			act(t, g, 0, `{"take":[{"k":"K","n":1,"two":1}]}`)
		}},
		{"page/Play", "the top card may go on the side's own meld", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S", "5C 6H 7H"}, melds: [2]string{aMeld + "|K:KS KH KC"}, pile: "4C KD"})
			act(t, g, 0, `{"take":[]}`)
			if len(meldOf(t, g, 0, "K").Cards) != 4 || len(g.Hands[0]) != 3 {
				t.Fatal(g.Melds[0])
			}
		}},
		{"page/Play", "the pile is taken only by melding its top card", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"QS QH QD 5S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C KD"})
			refused(t, g, 0, `{"take":[]}`, "to take the pile, meld its top")
			refused(t, g, 0, `{"take":[{"k":"Q","n":3}]}`, "to take the pile, meld its top")
		}},
		{"page/Play", "the whole pile is taken", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"KS KH 5S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C 6C 9H JK 8D KD"})
			act(t, g, 0, `{"take":[{"k":"K","n":2}]}`)
			if len(g.Pile) != 0 || len(g.Hands[0]) != 6 {
				t.Fatal(g.Hands[0])
			}
		}},
		{"page/Frozen", "a wild card on top: no one takes the pile", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"2S 2H 5S", "5C 6H 7H"}, melds: [2]string{aMeld + "|K:KS KH KC"}, pile: "4C 2D"})
			refused(t, g, 0, `{"take":[]}`, "a wild card on top")
			refused(t, g, 0, `{"take":[{"k":"2","n":2}]}`, "a wild card on top")
		}},
		{"page/Threes", "a black three on top blocks the next player", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"3S 3C 5S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C 3S"})
			refused(t, g, 0, `{"take":[{"k":"3","n":2}]}`, "a black three on top blocks")
		}},
		{"page/Frozen", "a wild card in the pile freezes it", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"KS 2C 5S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "JK 4C KD"})
			if !g.frozen() {
				t.Fatal("not frozen")
			}
			refused(t, g, 0, `{"take":[{"k":"K","n":1,"two":1}]}`, "frozen for you: take it with two natural kings")
		}},
		{"page/Frozen", "two natural cards of the top's rank take a frozen pile", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"KS KH 5S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "JK 4C KD"})
			act(t, g, 0, `{"take":[{"k":"K","n":2}]}`)
			if len(g.Pile) != 0 {
				t.Fatal(g.Pile)
			}
		}},
		{"page/Frozen", "a frozen pile does not go on a meld without two natural cards", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"KS 5S", "5C 6H 7H"}, melds: [2]string{aMeld + "|K:KS KH KC"}, pile: "2D 4C KD"})
			refused(t, g, 0, `{"take":[]}`, "frozen for you")
		}},
		{"page/Frozen", "the pile is frozen for a side with no meld", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"KS 2C 8S 8H 8D", "5C 6H 7H"}, pile: "4C KD", score: [2]int{-100, 0}})
			if g.frozen() {
				t.Fatal("frozen for all")
			}
			refused(t, g, 0, `{"take":[{"k":"K","n":1,"two":1},{"k":"8","n":3}]}`, "frozen for you")
		}},
		{"page/Frozen", "a red three turned at the start freezes the pile", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"7S 2C 5S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "3H 7C"})
			if !g.frozen() {
				t.Fatal("not frozen")
			}
			refused(t, g, 0, `{"take":[{"k":"7","n":1,"two":1}]}`, "frozen")
		}},
		{"page/Frozen", "a red three in the pile goes to the taker's red threes with no new card", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"7S 7H 5S 6S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "3H 7C"})
			stock := len(g.Stock)
			act(t, g, 0, `{"take":[{"k":"7","n":2}]}`)
			if len(g.Red[0]) != 1 || len(g.Stock) != stock || len(g.Hands[0]) != 2 {
				t.Fatal(g.Red[0], g.Hands[0])
			}
		}},
		{"page/Frozen", "a taken pile starts again open", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"KS KH 5S 6S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "JK 4C KD"})
			act(t, g, 0, `{"take":[{"k":"K","n":2}]}`)
			act(t, g, 0, `{"discard":"6"}`)
			if g.frozen() {
				t.Fatal("still frozen")
			}
		}},

		// Black threes.
		{"page/Threes", "black threes do not meld while the player stays in", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"3S 3S 3C 5S 6S", "5C 6H 7H"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"meld":[{"k":"3","n":3}]}`, "black threes meld only when you go out")
		}},
		{"page/Threes", "black threes meld when the player goes out", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"3S 3S 3C 5S", "5C 6H 7H"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"meld":[{"k":"3","n":3}]}`)
			act(t, g, 0, `{"discard":"5"}`)
			if g.List[len(g.List)-1].Out != 0 {
				t.Fatal("not out")
			}
		}},
		{"page/Threes", "black threes meld with no wild card", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"3S 3C 2D", "5C 6H 7H"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"meld":[{"k":"3","n":2,"two":1}]}`, "")
		}},

		// Going out.
		{"page/Two", "going out needs two canastas", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 5D", "5C 6H 7H"}, melds: [2]string{oneCanasta}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"meld":[{"k":"5","n":3}]}`, "going out needs two canastas")
		}},
		{"page/Out", "with too few canastas no one melds all cards but one", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 5D 6S", "5C 6H 7H"}, melds: [2]string{oneCanasta}, pile: "4C", step: stepMeld})
			refused(t, g, 0, `{"meld":[{"k":"5","n":3}]}`, "keep a card to discard")
		}},
		{"page/Out", "with too few canastas a take may not leave one card", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"QS QH", "5C 6H 7H"}, melds: [2]string{oneCanasta}, pile: "4C QD"})
			refused(t, g, 0, `{"take":[{"k":"Q","n":2}]}`, "keep a card to discard")
		}},
		{"page/Out", "going out by melding every card", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 5D", "5C 6H 7H"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"meld":[{"k":"5","n":3}]}`)
			if r := g.List[len(g.List)-1]; r.Out != 0 || r.End != endOut || r.T[0].Out != 100 {
				t.Fatal(r)
			}
		}},
		{"page/Out", "going out by discarding the last card", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 5D 9S", "5C 6H 7H"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"meld":[{"k":"5","n":3}]}`)
			act(t, g, 0, `{"discard":"9"}`)
			if r := g.List[len(g.List)-1]; r.Out != 0 || r.End != endOut || last(t, g, 0).Out != 100 {
				t.Fatal(r)
			}
		}},
		{"page/Minimum", "going out concealed after a draw needs no minimum and earns 200", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5S 5H 5H 5D 5D 5C 6S 6S 6H 6H 6D 6D 6C 9S", "4C 7H"}, pile: "4D", step: stepMeld, score: [2]int{3000, 0}})
			act(t, g, 0, `{"meld":[{"k":"5","n":7},{"k":"6","n":7}]}`)
			act(t, g, 0, `{"discard":"9"}`)
			if r := g.List[len(g.List)-1]; r.End != endConcealed || r.T[0].Out != 200 {
				t.Fatal(r)
			}
		}},
		{"page/Out", "a side that melded on an earlier turn earns 100, not 200", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C 6H 7H"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"9"}`)
			if r := g.List[len(g.List)-1]; r.End != endOut || r.T[0].Out != 100 {
				t.Fatal(r)
			}
		}},
		{"page/Out", "going out concealed with the pile meets the minimum", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 5H 5D 5C 5S 5H 6S 6S 6H 6H 6D 6D 6C", "4C 7H"}, pile: "9D 5D", score: [2]int{3000, 0}})
			refused(t, g, 0, `{"take":[{"k":"5","n":6},{"k":"6","n":7}]}`, "first meld: 120")
		}},

		// The end of the stock.
		{"page/OneCard", "a last single card is a full draw", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S 7S", "5H 6H 7H"}, pile: "4C", stock: -1, stockTop: "9S"})
			act(t, g, 0, `{"draw":true}`)
			if len(g.Hands[0]) != 4 || g.Step != stepMeld || len(g.Stock) != 0 {
				t.Fatal(g.Hands[0], g.Step)
			}
		}},
		{"page/OneCard", "a red three among the last two cards: one card is drawn", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S 7S", "5H 6H 7H"}, pile: "4C", stock: -1, stockTop: "9S 3H"})
			act(t, g, 0, `{"draw":true}`)
			if len(g.Hands[0]) != 4 || len(g.Red[0]) != 1 || g.Step != stepMeld {
				t.Fatal(g.Hands[0], g.Red[0])
			}
		}},
		{"page/OneCard", "a red three drawn as the last card ends the hand at once", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S 7S", "5H 6H 7H"}, melds: [2]string{aMeld}, pile: "4C", stock: -1, stockTop: "3H"})
			act(t, g, 0, `{"draw":true}`)
			if r := g.List[len(g.List)-1]; r.End != endStock || len(g.Red[0]) == 0 || r.T[0].Red != len(g.Red[0]) {
				t.Fatal(r)
			}
		}},
		{"page/Two", "with the stock empty a discard that fits a meld must be taken", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S", "5H 6H 7H"}, melds: [2]string{aMeld + "|K:KS KH KC"}, pile: "4C KD", stock: -1})
			refused(t, g, 0, `{"draw":true}`, "you must take the pile")
			act(t, g, 0, `{"take":[]}`)
		}},
		{"page/Two", "with the stock empty a player who would draw ends the hand", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S", "5H 6H 7H"}, melds: [2]string{aMeld}, pile: "4C KD", stock: -1})
			act(t, g, 0, `{"draw":true}`)
			if r := g.List[len(g.List)-1]; r.End != endStock || r.Out != -1 {
				t.Fatal(r)
			}
		}},
		{"page/Two", "with the stock empty a frozen pile need not be taken", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"KS KH 6S", "5H 6H 7H"}, melds: [2]string{aMeld + "|K:KS KH KC"}, pile: "2D 4C KD", stock: -1})
			act(t, g, 0, `{"draw":true}`)
			if g.Step != stepCount {
				t.Fatal(g.Step)
			}
		}},
		{"page/Two", "with the stock empty play goes on while the discard is taken", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S 9S", "5H 6H 7H"}, melds: [2]string{aMeld + "|K:KS KH KC"}, pile: "4C KD", stock: -1})
			act(t, g, 0, `{"take":[]}`)
			act(t, g, 0, `{"discard":"9"}`)
			if g.Step != stepDraw || g.Turn != 1 {
				t.Fatal(g.Step)
			}
		}},

		// The count.
		{"page/Scoring", "going out earns 100", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas, aMeld}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"9"}`)
			if c := last(t, g, 0); c.Out != 100 || last(t, g, 1).Out != 0 {
				t.Fatal(c)
			}
		}},
		{"page/Scoring", "a natural canasta earns 500", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas, "A:AS AS AH AH AD AD AC"}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"9"}`)
			if c := last(t, g, 1); c.Natural != 1 || c.Mixed != 0 || c.Total != 500+140-5 {
				t.Fatal(c)
			}
		}},
		{"page/Scoring", "a mixed canasta earns 300", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas, "A:AS AS AH AH AD AD JK"}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"9"}`)
			if c := last(t, g, 1); c.Natural != 0 || c.Mixed != 1 || c.Total != 300+170-5 {
				t.Fatal(c)
			}
		}},
		{"page/Scoring", "melded cards count their values", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas, "A:AS AH JK|5:5S 5H 5D"}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"9"}`)
			if c := last(t, g, 1); c.Melded != 20+20+50+15 {
				t.Fatal(c)
			}
		}},
		{"page/Scoring", "cards left in hand count against the side", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "JK AC 5C"}, melds: [2]string{twoCanastas, aMeld}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"9"}`)
			if c := last(t, g, 1); c.Left != 75 || c.Total != 60-75 {
				t.Fatal(c)
			}
		}},
		{"page/Scoring", "each red three earns 100", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas, aMeld}, red: [2]string{"3H", "3D 3H"}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"9"}`)
			if a, b := last(t, g, 0), last(t, g, 1); a.RedPts != 100 || b.RedPts != 200 {
				t.Fatal(a, b)
			}
		}},
		{"page/Scoring", "all four red threes earn 800", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas, aMeld}, red: [2]string{"3H 3H 3D 3D"}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"9"}`)
			if c := last(t, g, 0); c.Red != 4 || c.RedPts != 800 {
				t.Fatal(c)
			}
		}},
		{"page/Scoring", "red threes count against a side that has not melded", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas}, red: [2]string{"", "3D 3H"}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"9"}`)
			if c := last(t, g, 1); c.RedPts != -200 || c.Total != -205 {
				t.Fatal(c)
			}
		}},
		{"page/Scoring", "all four red threes count -800 without a meld", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas}, red: [2]string{"", "3D 3H 3D 3H"}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"9"}`)
			if c := last(t, g, 1); c.RedPts != -800 {
				t.Fatal(c)
			}
		}},
		{"page/Scoring", "every bonus together", func(t *testing.T) {
			// Out 100, natural kings 500, mixed queens 300, two red threes 200, melded 70+80 (kings, queens
			// with a two at 20) = 150 + aces 60.
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas + "|" + aMeld, ""}, red: [2]string{"3H 3D"}, pile: "4C", step: stepMeld})
			act(t, g, 0, `{"discard":"9"}`)
			c := last(t, g, 0)
			if c.Out != 100 || c.Natural != 1 || c.Mixed != 1 || c.RedPts != 200 || c.Melded != 70+80+60 || c.Left != 0 ||
				c.Total != 100+500+300+200+210 {
				t.Fatal(c)
			}
		}},
		{"page/Scoring", "at the stock's end no one earns the going-out bonus", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"5S 6S", "5H 6H 7H"}, melds: [2]string{aMeld, aMeld}, pile: "4C KD", stock: -1})
			act(t, g, 0, `{"draw":true}`)
			if a, b := last(t, g, 0), last(t, g, 1); a.Out != 0 || b.Out != 0 {
				t.Fatal(a, b)
			}
		}},

		// The end of the game.
		{"page/Two", "a side that reaches 5000 wins", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld, score: [2]int{4200, 1000}})
			act(t, g, 0, `{"discard":"9"}`)
			if !g.Over || g.Wins != [2]int{1, 0} {
				t.Fatal(g.score(), g.Over, g.Wins)
			}
		}},
		{"page/Two", "both sides over 5000: the higher score wins", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas, "A:AS AS AH AH AD AD AC|J:JS JS JK"}, pile: "4C", step: stepMeld, score: [2]int{4000, 4600}})
			act(t, g, 0, `{"discard":"9"}`)
			s := g.score()
			if !g.Over || s[0] < 5000 || s[1] < 5000 || s[1] <= s[0] || g.Wins != [2]int{0, 1} {
				t.Fatal(s, g.Over, g.Wins)
			}
		}},
		{"page/Two", "below 5000 a new hand is dealt", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld, score: [2]int{1000, 1000}})
			act(t, g, 0, `{"discard":"9"}`)
			if g.Over {
				t.Fatal("over")
			}
			d := g.Dealer
			act(t, g, 0, `{"next":true}`)
			act(t, g, 1, `{"next":true}`)
			if g.Step != stepDraw || g.Dealer == d || len(g.Hands[0])+len(g.Hands[1]) < 30 {
				t.Fatal(g.Step, g.Dealer)
			}
		}},
		{"page/Minimum", "the next hand's minimum follows the new score", func(t *testing.T) {
			g := build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld, score: [2]int{1000, 1000}})
			act(t, g, 0, `{"discard":"9"}`)
			if g.need(0) != 90 || g.need(1) != 50 {
				t.Fatal(g.score(), g.need(0), g.need(1))
			}
		}},
	}
}
