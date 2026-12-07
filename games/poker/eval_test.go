package poker

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit/cards"
)

func hand(t testing.TB, s string) []cards.Card {
	t.Helper()
	var out []cards.Card
	for _, f := range strings.Fields(s) {
		c, err := cards.Parse(f)
		if err != nil {
			t.Fatalf("card %q: %v", f, err)
		}
		out = append(out, c)
	}
	return out
}

// ref5 is a second evaluator for exactly five cards, written the plain way (sort, group, compare), to
// check the fast one. It shares nothing with Evaluate but the Score layout.
func ref5(cs []cards.Card) Score {
	v := make([]int, 5)
	flush := true
	for i, c := range cs {
		v[i] = value(c)
		if c.Suit() != cs[0].Suit() {
			flush = false
		}
	}
	slices.Sort(v)
	slices.Reverse(v)
	type group struct{ rank, n int }
	var gs []group
	for _, x := range v {
		if len(gs) > 0 && gs[len(gs)-1].rank == x {
			gs[len(gs)-1].n++
		} else {
			gs = append(gs, group{x, 1})
		}
	}
	slices.SortStableFunc(gs, func(a, b group) int { return b.n - a.n }) // bigger groups first; ranks stay high first
	ranks := make([]int, len(gs))
	for i, g := range gs {
		ranks[i] = g.rank
	}
	straight, high := false, 0
	if len(gs) == 5 {
		if v[0]-v[4] == 4 {
			straight, high = true, v[0]
		} else if slices.Equal(v, []int{14, 5, 4, 3, 2}) {
			straight, high = true, 5
		}
	}
	switch {
	case straight && flush:
		return score(StraightFlush, high)
	case gs[0].n == 4:
		return score(Quads, ranks...)
	case gs[0].n == 3 && gs[1].n == 2:
		return score(FullHouse, ranks...)
	case flush:
		return score(Flush, ranks...)
	case straight:
		return score(Straight, high)
	case gs[0].n == 3:
		return score(Trips, ranks...)
	case gs[0].n == 2 && gs[1].n == 2:
		return score(TwoPair, ranks...)
	case gs[0].n == 2:
		return score(OnePair, ranks...)
	}
	return score(HighCard, ranks...)
}

// Every one of the 2,598,960 five-card hands: both evaluators agree, and the categories have the
// counts every table of poker odds gives.
func TestAllFiveCardHands(t *testing.T) {
	want := [9]int{1302540, 1098240, 123552, 54912, 10200, 5108, 3744, 624, 40}
	var got [9]int
	total := 0
	h := make([]cards.Card, 5)
	for a := 0; a < 52; a++ {
		for b := a + 1; b < 52; b++ {
			for c := b + 1; c < 52; c++ {
				for d := c + 1; d < 52; d++ {
					for e := d + 1; e < 52; e++ {
						h[0], h[1], h[2], h[3], h[4] = cards.Card(a), cards.Card(b), cards.Card(c), cards.Card(d), cards.Card(e)
						s := Evaluate(h)
						if r := ref5(h); s != r {
							t.Fatalf("%v: fast %x, reference %x", h, s, r)
						}
						got[s.Category()]++
						total++
					}
				}
			}
		}
	}
	for i := range want {
		t.Logf("%-16s %9d", CategoryNames[i], got[i])
	}
	t.Logf("%-16s %9d", "all", total)
	if got != want || total != 2598960 {
		t.Fatalf("counts %v, want %v (total %d)", got, want, total)
	}
}

// Seven cards: the score is the best of the 21 five-card hands in them, and Best gives such five cards.
func TestBestOfSeven(t *testing.T) {
	rnd := rand.New(rand.NewPCG(7, 7))
	deck := cards.Deck52()
	for k := 0; k < 100000; k++ {
		cards.Shuffle(deck, rnd)
		seven := deck[:7]
		var best Score
		five := make([]cards.Card, 5)
		for skip1 := 0; skip1 < 7; skip1++ {
			for skip2 := skip1 + 1; skip2 < 7; skip2++ {
				five = five[:0]
				for i, c := range seven {
					if i != skip1 && i != skip2 {
						five = append(five, c)
					}
				}
				best = max(best, ref5(five))
			}
		}
		if s := Evaluate(seven); s != best {
			t.Fatalf("%v: %x, best of 21 %x", seven, s, best)
		}
		b := Best(seven)
		if len(b) != 5 || ref5(b) != best {
			t.Fatalf("%v: Best %v", seven, b)
		}
		for _, c := range b {
			if !cards.Has(seven, c) {
				t.Fatalf("Best gave a card not in the hand: %v", b)
			}
		}
	}
}

func TestWheelIsTheLowestStraight(t *testing.T) {
	wheel := Evaluate(hand(t, "AS 2H 3D 4C 5S"))
	six := Evaluate(hand(t, "2H 3D 4C 5S 6H"))
	if wheel.Category() != Straight || wheel.Name() != "Straight, five high" || !(wheel < six) {
		t.Fatalf("wheel %x %q, six high %x", wheel, wheel.Name(), six)
	}
	if s := Evaluate(hand(t, "AS KS 9D 4C 5S 3H 2D")); s.Category() != Straight || s.kick(0) != 5 {
		t.Fatalf("a wheel in seven cards: %q", s.Name())
	}
	if s := Evaluate(hand(t, "QS KH AD 2C 3S")); s.Category() != HighCard {
		t.Fatalf("a straight does not go round the corner: %q", s.Name())
	}
	sf := Evaluate(hand(t, "AH 2H 3H 4H 5H"))
	if sf.Category() != StraightFlush || !(sf < Evaluate(hand(t, "2H 3H 4H 5H 6H"))) || !(sf > Evaluate(hand(t, "KS KH KD KC AS"))) {
		t.Fatalf("steel wheel %q", sf.Name())
	}
	if n := Evaluate(hand(t, "TS JS QS KS AS")).Name(); n != "Royal straight flush" {
		t.Fatal(n)
	}
}

// Ties are broken by the kickers in order; only five cards count.
func TestKickers(t *testing.T) {
	better := [][2]string{
		{"AS AH KD 7C 2S", "AD AC QS JH TD"}, // pair of aces, king kicker beats queen
		{"AS AH 9D 7C 3S", "AD AC 9S 7H 2D"}, // fourth kicker
		{"KS KH 4D 4C AS", "KD KC 4S 4H QD"}, // two pair, kicker
		{"KS KH 5D 5C 2S", "KD KC 4S 4H AD"}, // second pair beats kicker
		{"7S 7H 7D AC 3S", "7C 7S 7D KC QS"}, // trips kickers
		{"QS QH QD 5C 5S", "JS JH JD AC AS"}, // full house: the three decide
		{"9S 9H 9D QC QS", "9S 9H 9D JC JS"}, // then the pair
		{"AH JH 9H 4H 3H", "AD JD 9D 4D 2D"}, // flush: last card
		{"KS KH KD KC 9S", "KS KH KD KC 8S"}, // quads kicker
		{"6S 7H 8D 9C TS", "5S 6H 7D 8C 9S"}, // straight
		{"2S 2H 3D 3C 4S", "AS KH QD JC 9S"}, // two pair beats high card
	}
	for _, b := range better {
		x, y := Evaluate(hand(t, b[0])), Evaluate(hand(t, b[1]))
		if !(x > y) {
			t.Errorf("%s (%s) should beat %s (%s)", b[0], x.Name(), b[1], y.Name())
		}
	}
	// Seven cards: three pairs play the best two and the best kicker.
	s := Evaluate(hand(t, "AS AH KD KC QS QH 2D"))
	if s != score(TwoPair, 14, 13, 12) {
		t.Errorf("three pairs: %q %x", s.Name(), s)
	}
	// Two threes make a full house of the higher over the lower.
	if s := Evaluate(hand(t, "5S 5H 5D 9C 9S 9H 2D")); s != score(FullHouse, 9, 5) || s.Name() != "Full house, nines over fives" {
		t.Errorf("two threes: %q", s.Name())
	}
	// Six of one suit: the best five play.
	if s := Evaluate(hand(t, "2S 5S 7S 9S JS KS AD")); s != score(Flush, 13, 11, 9, 7, 5) {
		t.Errorf("six spades: %q %x", s.Name(), s)
	}
	// The board plays: a sixth card below the five does not count.
	a, b := Evaluate(hand(t, "AS KH QD JC 9S 3H 2D")), Evaluate(hand(t, "AS KH QD JC 9S 4H 2C"))
	if a != b {
		t.Errorf("only five cards count: %x %x", a, b)
	}
}

func TestNames(t *testing.T) {
	for h, want := range map[string]string{
		"9H 8H 7H 6H 5H": "Straight flush, nine high",
		"KS KH KD KC 2S": "Four kings",
		"QS QH QD 5C 5S": "Full house, queens over fives",
		"AS 9S 7S 4S 2S": "Flush, ace high",
		"TS 9H 8D 7C 6S": "Straight, ten high",
		"7S 7H 7D 2C 3S": "Three sevens",
		"JS JH 4D 4C 2S": "Two pair, jacks and fours",
		"AS AH 9D 4C 2S": "Pair of aces",
		"AS KH 9D 6C 3S": "High card ace",
	} {
		if got := Evaluate(hand(t, h)).Name(); got != want {
			t.Errorf("%s: %q, want %q", h, got, want)
		}
	}
}

func sum(xs []int) int {
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

// Side pots: four seats in, two of them all in for less, one folded.
func TestSidePots(t *testing.T) {
	put := []int{100, 300, 300, 50}
	live := []bool{true, true, false, true}
	pots := layer(put, live)
	want := []Pot{{Amount: 200, Seats: []int{0, 1, 3}}, {Amount: 150, Seats: []int{0, 1}}, {Amount: 400, Seats: []int{1}}}
	if len(pots) != 3 {
		t.Fatalf("pots %+v", pots)
	}
	for i := range want {
		if pots[i].Amount != want[i].Amount || !slices.Equal(pots[i].Seats, want[i].Seats) {
			t.Fatalf("pot %d: %+v, want %+v", i, pots[i], want[i])
		}
	}
	// Seat 3 (all in for 50) holds the best hand, seat 0 the second, seat 1 the worst.
	scores := []Score{score(OnePair, 9), score(HighCard, 14), score(Flush, 14), score(Trips, 2)}
	won := award(pots, scores, 0)
	if !slices.Equal(won, []int{150, 400, 0, 200}) || sum(won) != sum(put) {
		t.Fatalf("won %v", won)
	}
}

// Split pots: equal hands share; the odd chips go from the first seat left of the button.
func TestSplitPots(t *testing.T) {
	pots := layer([]int{0, 33, 34, 33, 0, 0}, []bool{false, true, true, true, false, false})
	// 33 each from three seats, one more from seat 2 (an all-in caller would not leave this; it shows a
	// level above the others: seat 2 alone may win that chip).
	if len(pots) != 2 || pots[0].Amount != 99 || pots[1].Amount != 1 {
		t.Fatalf("pots %+v", pots)
	}
	same := score(Straight, 10)
	won := award(pots, []Score{0, same, same, same, 0, 0}, 0)
	if !slices.Equal(won, []int{0, 33, 34, 33, 0, 0}) {
		t.Fatalf("three-way split of 99: %v", won)
	}
	// Three ways, 100 chips: one odd chip, to the first winner left of the button.
	for button, want := range map[int][]int{
		0: {0, 34, 33, 33, 0, 0},
		1: {0, 33, 34, 33, 0, 0},
		2: {0, 33, 33, 34, 0, 0},
		3: {0, 34, 33, 33, 0, 0},
	} {
		p := []Pot{{Amount: 100, Seats: []int{1, 2, 3}}}
		won := award(p, []Score{0, same, same, same, 0, 0}, button)
		if !slices.Equal(won, want) {
			t.Errorf("button %d: %v, want %v", button, won, want)
		}
	}
	// Two ways, 101: the odd chip to the first left of the button.
	p := []Pot{{Amount: 101, Seats: []int{0, 4}}}
	if won := award(p, []Score{same, 0, 0, 0, same, 0}, 4); won[0] != 51 || won[4] != 50 {
		t.Errorf("two-way split, button 4: %v", won)
	}
	// A better kicker takes it all.
	p = []Pot{{Amount: 100, Seats: []int{0, 1}}}
	if won := award(p, []Score{score(OnePair, 14, 13), score(OnePair, 14, 12), 0, 0, 0, 0}, 0); won[0] != 100 {
		t.Errorf("kicker: %v", won)
	}
}

// Random contributions: the pots hold exactly the chips put in, and the award gives them all out.
func TestPotsConserveChips(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 4))
	for k := 0; k < 100000; k++ {
		n := 2 + rnd.IntN(5)
		put, live, scores := make([]int, n), make([]bool, n), make([]Score, n)
		anyLive := false
		for i := range put {
			put[i] = rnd.IntN(4) * (1 + rnd.IntN(500))
			live[i] = rnd.IntN(3) > 0 && put[i] > 0
			anyLive = anyLive || live[i]
			scores[i] = score(rnd.IntN(9), 2+rnd.IntN(13))
		}
		if !anyLive {
			continue
		}
		pots := layer(put, live)
		in := 0
		for _, p := range pots {
			in += p.Amount
			for _, s := range p.Seats {
				if !live[s] {
					t.Fatalf("a folded seat may win: %v %v %+v", put, live, pots)
				}
			}
		}
		won := award(pots, scores, rnd.IntN(n))
		if in != sum(put) || sum(won) != sum(put) {
			t.Fatalf("put %v live %v: pots %d, won %d", put, live, in, sum(won))
		}
		for i, w := range won {
			if w > 0 && !live[i] {
				t.Fatalf("a folded seat won: %v", won)
			}
		}
	}
}
