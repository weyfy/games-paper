package doppelkopf

import (
	"math/rand/v2"
	"slices"
	"testing"

	"gamespaper/kit/cards"
)

// The rule table: each case names the place of the tournament rules (TSR) or, for a home rule, the English page
// the research names. Points the sources do not settle are not cases; the report lists them.

type ruleCase struct {
	place, name string
	f           func(t *testing.T)
}

func TestRules(t *testing.T) {
	cs := ruleCases()
	if len(cs) < 60 {
		t.Fatalf("%d rule cases", len(cs))
	}
	seen := map[string]bool{}
	for _, c := range cs {
		n := c.place + " " + c.name
		if seen[n] || c.place == "" {
			t.Fatalf("case %q twice or without its place", n)
		}
		seen[n] = true
		t.Run(n, c.f)
	}
}

// descending: the cards of s rank each above the next in kind; trumps says whether all are trumps.
func descending(t *testing.T, kind, s string, trump bool) {
	t.Helper()
	cs := parse(s)
	for i, c := range cs {
		if isTrump(kind, c) != trump {
			t.Fatalf("%s: %v trump %v", kind, c, !trump)
		}
		if i > 0 && !(strength(kind, cs[i-1]) > strength(kind, c)) {
			t.Fatalf("%s: %v not above %v", kind, cs[i-1], c)
		}
		if i > 0 && !beats(kind, false, cs[i-1], c) {
			t.Fatalf("%s: %v does not beat %v", kind, cs[i-1], c)
		}
	}
}

// takes: who takes trick s led by place lead.
func takes(kind string, second bool, lead int, s string) int {
	return taker(kind, second, lead, parse(s))
}

func allowed(kind, hand, trick string) []cards.Card {
	return distinct(legal(kind, parse(hand), parse(trick)))
}

// nrow: a normal game's row; Re are places 0 and 1.
func nrow(rePts, reTricks int, ann [2]int) row {
	return row{Type: typeNormal, Kind: kindNormal, Solo: -1, Re: [places]bool{true, true}, Pts: [2]int{rePts, 240 - rePts},
		Tricks: [2]int{reTricks, 12 - reTricks}, Ann: ann}
}

func wantValue(t *testing.T, r row, win, v int) {
	t.Helper()
	if r.winner() != win || r.value() != v {
		t.Fatalf("winner %d value %d, want %d and %d: %s", r.winner(), r.value(), win, v, countLine(r))
	}
	s := rowScore(r)
	if s[0]+s[1]+s[2]+s[3] != 0 {
		t.Fatalf("scores %v", s)
	}
}

// The test deals for the wedding: place 0 holds both queens of clubs. wedHands: place 3 holds only trumps
// and takes the first spade trick. aloneHands: place 0 takes the first three tricks with the tens of hearts and
// a queen of clubs.
func wedHands() [places][]cards.Card {
	return [places][]cards.Card{parse("QC QC 9S 9S 9C 9C 9H 9H 9D 9D KD KD"),
		parse("AS AS TS TS AC AC TC TC AH AH KH KH"), parse("KS KS QS QS JS JS KC KC JC JC TH TH"),
		parse("QH QH QD QD JH JH JD JD AD AD TD TD")}
}

func aloneHands() [places][]cards.Card {
	h := wedHands()
	h[0] = parse("QC QC TH TH 9S 9S 9C 9C 9H 9H KD KD")
	h[2] = parse("KS KS QS QS JS JS KC KC JC JC 9D 9D")
	return h
}

// wedding: a game where place 0 names the wedding.
func wedding(t *testing.T, hands [places][]cards.Card) *state {
	g := mk(t, `{"mode":"tablet","level":1}`, 50)
	dealHands(t, g, hands)
	reserve(t, g, 0)
	do(t, g, 0, `{"wedding":true}`)
	if g.Type != typeWedding || g.Holder != 0 || g.turn() != 0 {
		t.Fatal("no wedding")
	}
	return g
}

// normal: a normal game where places 0 and 1 hold a queen of clubs each (Re); options as given.
func normal(t *testing.T, opts string) *state {
	g := mk(t, opts, 51)
	dealWith(t, g, map[int]string{0: "QC", 1: "QC"})
	healthy(t, g)
	return g
}

// duty: an evening of 24 with the compulsory solos.
func duty(t *testing.T) *state {
	return mk(t, `{"mode":"tablet","level":1,"deals":24,"duty":true}`, 52)
}

// poor: a game with poverty where place 0 holds two trumps.
func poor(t *testing.T) *state {
	g := mk(t, `{"mode":"tablet","level":1,"poverty":true}`, 53)
	dealWith(t, g, map[int]string{0: "AS AS TS TS KS KS AH AH KH KH QD 9D", 1: "QC QC TH TH AD AD TD TD KD KD QS QS"})
	reserve(t, g, 0)
	do(t, g, 0, `{"poverty":true}`)
	return g
}

func ruleCases() []ruleCase {
	return []ruleCase{
		// The cards.
		{"TSR 2.2.1", "48 cards, each twice", func(t *testing.T) {
			p := fullPack(false)
			if len(p) != 48 || cards.CheckCopies(pack(false), 2, true, p) != nil {
				t.Fatal(len(p))
			}
		}},
		{"TSR 2.2.2", "card points: ace 11, ten 10, king 4, queen 3, jack 2, nine 0; 240 in all", func(t *testing.T) {
			if points(parse("AS TS KS QS JS 9S")) != 30 || points(fullPack(false)) != 240 {
				t.Fatal(points(fullPack(false)))
			}
		}},
		{"TSR 2.3.4", "26 trumps and 22 side cards in the normal game", func(t *testing.T) {
			if n := trumps(kindNormal, fullPack(false)); n != 26 {
				t.Fatal(n)
			}
		}},
		{"TSR 2.3.4", "trump order: ten of hearts, queens, jacks, then diamonds ace ten king nine", func(t *testing.T) {
			descending(t, kindNormal, "TH QC QS QH QD JC JS JH JD AD TD KD 9D", true)
		}},
		{"TSR 2.3.4", "side suits: ace, ten, king, nine; hearts only ace, king, nine", func(t *testing.T) {
			descending(t, kindNormal, "AS TS KS 9S", false)
			descending(t, kindNormal, "AC TC KC 9C", false)
			descending(t, kindNormal, "AH KH 9H", false)
		}},
		{"TSR 2.3.2", "any trump beats any side card", func(t *testing.T) {
			if w := takes(kindNormal, false, 0, "AS 9D TS AS"); w != 1 {
				t.Fatal(w)
			}
		}},
		{"TSR 2.3.5", "heart solo: hearts are trumps under the jacks, diamonds a side suit", func(t *testing.T) {
			descending(t, kindHearts, "TH QC QS QH QD JC JS JH JD AH KH 9H", true)
			descending(t, kindHearts, "AD TD KD 9D", false)
		}},
		{"TSR 2.3.5", "spade and club solos: their suit under the jacks", func(t *testing.T) {
			descending(t, kindSpades, "TH QC JD AS TS KS 9S", true)
			descending(t, kindClubs, "TH QD JD AC TC KC 9C", true)
			descending(t, kindSpades, "AD TD KD 9D", false)
		}},
		{"TSR 2.3.5", "diamond solo: the trumps of the normal game", func(t *testing.T) {
			descending(t, kindDiamonds, "TH QC QS QH QD JC JS JH JD AD TD KD 9D", true)
		}},
		{"TSR 2.3.6", "queen solo: only the queens are trumps; the ten of hearts a side card", func(t *testing.T) {
			descending(t, kindQueens, "QC QS QH QD", true)
			descending(t, kindQueens, "AH TH KH JH 9H", false)
			if n := trumps(kindQueens, fullPack(false)); n != 8 {
				t.Fatal(n)
			}
		}},
		{"TSR 2.3.6", "jack solo: only the jacks are trumps", func(t *testing.T) {
			descending(t, kindJacks, "JC JS JH JD", true)
			descending(t, kindJacks, "AS TS KS QS 9S", false)
		}},
		{"TSR 2.3.7", "fleshless: no trumps; ace ten king queen jack nine", func(t *testing.T) {
			descending(t, kindFleshless, "AC TC KC QC JC 9C", false)
			descending(t, kindFleshless, "AH TH KH QH JH 9H", false)
		}},
		// The deal.
		{"TSR 3.3.7", "the deal: twelve cards each, three at a time from the dealer's left", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1}`, 60)
			d := fullPack(false)
			g.dealFrom(d)
			if !slices.Equal(g.Hands[0][:3], d[:3]) || !slices.Equal(g.Hands[1][:3], d[3:6]) ||
				!slices.Equal(g.Hands[0][3:6], d[12:15]) || len(g.Hands[3]) != 12 {
				t.Fatal(g.Hands)
			}
		}},
		{"TSR 4.1.2", "the query goes round from the dealer's left", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1}`, 61)
			g.Dealer = 1
			g.deal()
			for _, p := range []int{2, 3, 0, 1} {
				if g.turn() != p {
					t.Fatalf("place %d asked, not %d", g.turn(), p)
				}
				do(t, g, p, `{"healthy":true}`)
			}
		}},
		{"TSR 4.1.3", "all healthy: the normal game, led from the dealer's left", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			if g.Type != typeNormal || g.Step != stepPlay || g.turn() != 0 {
				t.Fatal(g.Type, g.turn())
			}
		}},
		{"TSR 4.1.4", "one reservation: its player names the game", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1}`, 62)
			reserve(t, g, 2)
			if g.Step != stepName || g.turn() != 2 || g.Qs[0].Ask != askName {
				t.Fatal(g.Qs)
			}
			do(t, g, 2, `{"solo":"jacks"}`)
			if g.Type != typeSolo || g.Kind != kindJacks || g.Solo != 2 {
				t.Fatal(g.Type)
			}
		}},
		{"TSR 4.1.4", "one reservation: no passing", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1}`, 62)
			reserve(t, g, 2)
			undone(t, g, 2, `{"pass":true}`, "must play")
		}},
		{"TSR 4.1.5", "several reservations: solos asked in turn from the dealer's left", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1}`, 63)
			reserve(t, g, 1, 3)
			if g.turn() != 1 || g.Qs[0].Ask != askSolo || g.Qs[1].P != 3 {
				t.Fatal(g.Qs)
			}
			do(t, g, 1, `{"pass":true}`)
			if g.turn() != 3 {
				t.Fatal(g.turn())
			}
		}},
		{"TSR 4.1.7", "the first yes ends the query", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1}`, 63)
			reserve(t, g, 1, 3)
			do(t, g, 1, `{"solo":"clubs"}`)
			if g.Type != typeSolo || g.Solo != 1 || g.Step != stepPlay {
				t.Fatal(g.Type)
			}
		}},
		{"TSR 4.1.6", "several reservations: a wedding does not come into play", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1}`, 64)
			dealWith(t, g, map[int]string{0: "QC QC"})
			reserve(t, g, 0, 1)
			undone(t, g, 0, `{"wedding":true}`, "both queens")
		}},
		{"TSR 4.1.6", "with the compulsory solos, those who still owe one are asked first", func(t *testing.T) {
			g := duty(t)
			g.Done[0] = true
			reserve(t, g, 0, 1)
			if len(g.Qs) != 2 || g.Qs[0] != (question{1, askDuty}) || g.Qs[1] != (question{0, askSolo}) {
				t.Fatal(g.Qs)
			}
		}},
		{"TSR 4.2.2", "the compulsory soloist leads", func(t *testing.T) {
			g := duty(t)
			reserve(t, g, 2)
			do(t, g, 2, `{"solo":"hearts"}`)
			if !g.Duty || g.turn() != 2 {
				t.Fatal(g.Duty, g.turn())
			}
		}},
		{"TSR 4.3.1", "a solo after one's compulsory solo: the dealer's left leads", func(t *testing.T) {
			g := duty(t)
			g.Done[2] = true
			reserve(t, g, 2)
			do(t, g, 2, `{"solo":"hearts"}`)
			if g.Duty || g.turn() != 0 {
				t.Fatal(g.Duty, g.turn())
			}
		}},
		{"TSR 4.2.5", "after a compulsory solo the same dealer deals again", func(t *testing.T) {
			g := duty(t)
			reserve(t, g, 2)
			do(t, g, 2, `{"solo":"hearts"}`)
			playOut(t, g)
			act(t, g, 0, `{"next":true}`)
			if g.Dealer != 3 || !g.Done[2] || len(g.List) != 1 || !g.List[0].Duty {
				t.Fatal(g.Dealer, g.Done)
			}
		}},
		{"TSR 4.2.3", "at the end of the list a missing compulsory solo is forced on the player next the dealer's left", func(t *testing.T) {
			g := duty(t)
			g.List, g.Done, g.Dealer = make([]row, 22), [places]bool{true, false, true, false}, 2
			g.deal()
			if g.Step != stepName || !g.Forced || g.Qs[0] != (question{3, askForced}) {
				t.Fatal(g.Step, g.Qs)
			}
		}},
		{"TSR 4.1.9", "a forced solo needs no query; its player names the solo and leads", func(t *testing.T) {
			g := duty(t)
			g.List, g.Done, g.Dealer = make([]row, 22), [places]bool{true, false, true, false}, 2
			g.deal()
			undone(t, g, 3, `{"pass":true}`, "must play")
			do(t, g, 3, `{"solo":"queens"}`)
			if !g.Duty || g.turn() != 3 {
				t.Fatal(g.turn())
			}
		}},
		{"TSR 4.2.5", "after a forced solo the next dealer deals", func(t *testing.T) {
			g := duty(t)
			g.List, g.Done, g.Dealer = make([]row, 22), [places]bool{true, false, true, false}, 2
			g.deal()
			do(t, g, 3, `{"solo":"queens"}`)
			playOut(t, g)
			act(t, g, 0, `{"next":true}`)
			if g.Dealer != 3 || g.Qs[0] != (question{1, askForced}) {
				t.Fatal(g.Dealer, g.Qs)
			}
		}},
		{"TSR 4.2.3", "a player plays one compulsory solo only", func(t *testing.T) {
			g := duty(t)
			g.Done[2] = true
			reserve(t, g, 2)
			do(t, g, 2, `{"solo":"spades"}`)
			if g.Duty {
				t.Fatal("a second compulsory solo")
			}
		}},
		{"TSR 8.5.1", "the compulsory solos only with the list of 24", func(t *testing.T) {
			if (settings{Deals: 8, Duty: true}).ok() || (settings{Deals: 16, Duty: true}).ok() || !(settings{Deals: 24, Duty: true}).ok() {
				t.Fatal("duty")
			}
		}},
		// The wedding.
		{"TSR 4.4.1", "a wedding: the first trick another player takes makes it the partner", func(t *testing.T) {
			g := wedding(t, wedHands())
			play(t, g, "9S")
			play(t, g, "AS")
			play(t, g, "KS")
			play(t, g, "QH")
			if g.Clar != 1 || g.Partner != 3 || !g.re(3) || g.re(1) {
				t.Fatal(g.Clar, g.Partner)
			}
		}},
		{"TSR 4.4.3", "a trick the holder takes leaves the wedding open, up to the third", func(t *testing.T) {
			g := wedding(t, wedHands())
			for _, s := range []string{"QC", "AS", "JS", "QH"} {
				play(t, g, s)
			}
			if g.Clar != 0 || g.Partner != -1 {
				t.Fatal(g.Clar)
			}
			for _, s := range []string{"9S", "AS", "KS", "QD"} {
				play(t, g, s)
			}
			if g.Clar != 2 || g.Partner != 3 {
				t.Fatal(g.Clar)
			}
		}},
		{"TSR 4.4.3", "the holder takes the first three tricks: plays alone, scored as a solo", func(t *testing.T) {
			g := wedding(t, aloneHands())
			for _, s := range []string{"TH", "AS", "JS", "QH", "TH", "AS", "JS", "QH", "QC", "TS", "QS", "QD"} {
				play(t, g, s)
			}
			if g.Clar != 3 || g.Partner != -1 || !g.alone() || gameName(g.Type, g.Kind, g.alone()) != "Wedding alone" {
				t.Fatal(g.Clar, g.Partner)
			}
			playOut(t, g)
			r := g.List[0]
			if r.Solo != 0 || r.Score[0] != -3*r.Score[1] || r.Doko != [2]int{} || r.Fox != [2]int{} {
				t.Fatal(r)
			}
		}},
		{"TSR 4.4.4", "no announcement before the clarifying trick", func(t *testing.T) {
			g := wedding(t, wedHands())
			undone(t, g, 0, `{"say":1}`, "no announcement")
			undone(t, g, 1, `{"say":1}`, "no announcement")
		}},
		{"TSR 6.4.2", "clarified in the second trick, the limits fall by one card", func(t *testing.T) {
			g := wedding(t, wedHands())
			for _, s := range []string{"QC", "AS", "JS", "QH", "9S", "AS", "KS", "QD"} {
				play(t, g, s)
			}
			playAny(t, g, 3)
			if len(g.Hands[0]) != 9 || g.need(1) != 10 || g.need(2) != 9 {
				t.Fatal(g.need(1))
			}
			undone(t, g, 0, `{"say":1}`, "too late")
			do(t, g, 2, `{"say":2}`) // place 2, Kontra, still holds ten
			if g.Ann[1] != 2 {
				t.Fatal(g.Ann)
			}
		}},
		{"TSR 4.4.5", "silent wedding: both queens of clubs and healthy; scored as a solo, the table sees a normal game", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1}`, 54)
			dealHands(t, g, wedHands())
			healthy(t, g)
			if g.Type != typeNormal || !g.Silent || viewOf(t, g, 0).GameName != "Normal game" {
				t.Fatal(g.Type)
			}
			playOut(t, g)
			r := g.List[0]
			if r.Solo != 0 || r.Score[0] != -3*r.Score[1] || r.Doko != [2]int{} || r.Karl != [2]int{} {
				t.Fatal(r)
			}
		}},
		// The play.
		{"TSR 5.1.2", "the taker of a trick leads the next", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			playAny(t, g, 4)
			if w := g.Tricks[0].Win; g.turn() != w || w != taker(g.Kind, false, 0, g.Tricks[0].Cards) {
				t.Fatal(g.turn())
			}
		}},
		{"TSR 5.2.2", "follow the side suit led", func(t *testing.T) {
			if a := allowed(kindNormal, "AS 9S QC AH", "KS"); !slices.Equal(a, parse("AS 9S")) {
				t.Fatal(a)
			}
		}},
		{"TSR 5.2.2", "a trump led: play a trump; the diamonds are trumps", func(t *testing.T) {
			if a := allowed(kindNormal, "AS 9D AH", "JC"); !slices.Equal(a, parse("9D")) {
				t.Fatal(a)
			}
		}},
		{"TSR 5.2.2", "the ten of hearts does not follow hearts", func(t *testing.T) {
			if a := allowed(kindNormal, "TH AS", "AH"); len(a) != 2 {
				t.Fatal(a)
			}
			if a := allowed(kindQueens, "TH AS", "AH"); !slices.Equal(a, parse("TH")) {
				t.Fatal(a)
			}
		}},
		{"TSR 5.2.2", "in a queen solo a jack follows its suit", func(t *testing.T) {
			if a := allowed(kindQueens, "JS QS AH", "9S"); !slices.Equal(a, parse("JS")) {
				t.Fatal(a)
			}
		}},
		{"TSR 5.2.3", "with no card of the suit led, any card", func(t *testing.T) {
			if a := allowed(kindNormal, "QC AH 9C", "AS"); len(a) != 3 {
				t.Fatal(a)
			}
		}},
		{"TSR 5.3.3", "the highest trump takes the trick", func(t *testing.T) {
			if w := takes(kindNormal, false, 2, "9D QH JC AD"); w != 3 {
				t.Fatal(w)
			}
		}},
		{"TSR 5.3.3", "no trump: the highest card of the suit led; another suit never", func(t *testing.T) {
			if w := takes(kindNormal, false, 0, "KS AC 9S AH"); w != 0 {
				t.Fatal(w)
			}
		}},
		{"TSR 5.3.3", "of two equal cards the first takes the trick", func(t *testing.T) {
			if w := takes(kindNormal, false, 1, "QC 9D QC 9D"); w != 1 {
				t.Fatal(w)
			}
			if w := takes(kindNormal, false, 1, "9S AS 9S AS"); w != 2 {
				t.Fatal(w)
			}
		}},
		{"TSR 5.3.3", "the first ten of hearts beats the second", func(t *testing.T) {
			if w := takes(kindNormal, false, 0, "TH 9D TH 9D"); w != 0 {
				t.Fatal(w)
			}
		}},
		{"English page, home rule", "the second ten of hearts beats the first", func(t *testing.T) {
			if w := takes(kindNormal, true, 0, "TH 9D TH 9D"); w != 2 {
				t.Fatal(w)
			}
			if w := takes(kindNormal, true, 0, "QC 9D QC 9D"); w != 0 {
				t.Fatal("other equal cards", w)
			}
		}},
		// The parties.
		{"TSR 5.5.1", "normal game: the players with a queen of clubs are Re", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			if !g.re(0) || !g.re(1) || g.re(2) || g.re(3) {
				t.Fatal("parties")
			}
		}},
		{"TSR 5.5.1", "a solo: the soloist alone is Re", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1}`, 65)
			reserve(t, g, 1)
			do(t, g, 1, `{"solo":"fleshless"}`)
			if !g.re(1) || g.re(0) || g.re(2) || g.re(3) {
				t.Fatal("parties")
			}
		}},
		{"TSR 5.5.2", "a party shows to the table once a queen of clubs is played", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			if viewOf(t, g, 0).Players[1].Party != "" || viewOf(t, g, 0).Players[0].Party != "Re" {
				t.Fatal("parties before")
			}
			play(t, g, "QC")
			if viewOf(t, g, 0).Players[0].Party != "Re" {
				t.Fatal("parties after")
			}
		}},
		// Announcements.
		{"TSR 6.2.1", "Re may be said as soon as the game is clear, before the first card", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			do(t, g, 1, `{"say":1}`)
			if g.Ann[0] != 1 || g.Says[1] != 1 {
				t.Fatal(g.Ann)
			}
		}},
		{"TSR 6.2.2", "Re or Kontra up to eleven cards held", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			playAny(t, g, 4)
			do(t, g, 0, `{"say":1}`) // eleven cards
			for len(g.Hands[2]) > 10 || len(g.Hands[1]) > 10 {
				playAny(t, g, 1)
			}
			undone(t, g, 1, `{"say":1}`, "more than before")
			g.Ann, g.Says = [2]int{}, [places]int{}
			undone(t, g, 1, `{"say":1}`, "too late")
			undone(t, g, 2, `{"say":1}`, "too late")
		}},
		{"TSR 6.3.4", "no 90 up to ten cards, no 60 nine, no 30 eight, black seven", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			if g.need(2) != 10 || g.need(3) != 9 || g.need(4) != 8 || g.need(5) != 7 {
				t.Fatal(g.need(2))
			}
			do(t, g, 0, `{"say":1}`)
			for len(g.Hands[0]) > 9 {
				playAny(t, g, 1)
			}
			undone(t, g, 0, `{"say":2}`, "too late")
		}},
		{"TSR 6.4.4", "the reply: Kontra to Re one card later", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			do(t, g, 0, `{"say":1}`)
			for len(g.Hands[2]) > 10 {
				playAny(t, g, 1)
			}
			do(t, g, 2, `{"say":1}`)
			if g.Ann[1] != 1 || !g.Late[1] {
				t.Fatal(g.Ann)
			}
		}},
		{"TSR 6.4.4", "a late reply is Kontra only, and the party says no more", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			do(t, g, 0, `{"say":1}`)
			for len(g.Hands[2]) > 10 {
				playAny(t, g, 1)
			}
			undone(t, g, 2, `{"say":2}`, "late reply")
			do(t, g, 2, `{"say":1}`)
			undone(t, g, 3, `{"say":2}`, "no further")
		}},
		{"TSR 6.4.4", "the reply comes no later than one card under the limit", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			do(t, g, 0, `{"say":1}`)
			for len(g.Hands[2]) > 9 {
				playAny(t, g, 1)
			}
			undone(t, g, 2, `{"say":1}`, "too late")
		}},
		{"TSR 6.4.5", "both parties may say no 90", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			do(t, g, 0, `{"say":2}`)
			do(t, g, 2, `{"say":2}`)
			if g.Ann != [2]int{2, 2} {
				t.Fatal(g.Ann)
			}
		}},
		{"TSR 6.4.7", "an announcement is not said twice", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			do(t, g, 0, `{"say":1}`)
			undone(t, g, 1, `{"say":1}`, "more than before")
		}},
		{"TSR 6.4.1", "an announcement out of turn", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			if g.turn() == 3 {
				t.Fatal("the test")
			}
			do(t, g, 3, `{"say":1}`)
			if g.Ann[1] != 1 {
				t.Fatal(g.Ann)
			}
		}},
		{"TSR 6.3.4", "a further announcement only up to black", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			do(t, g, 0, `{"say":5}`)
			undone(t, g, 1, `{"say":6}`, "more than before")
		}},
		// Winning.
		{"TSR 7.1.1", "no announcement: Re wins with 121", func(t *testing.T) { wantValue(t, nrow(121, 6, [2]int{}), 0, 1) }},
		{"TSR 7.1.2", "no announcement: Kontra wins with 120, and against the club queens", func(t *testing.T) {
			wantValue(t, nrow(120, 6, [2]int{}), 1, -2)
		}},
		{"TSR 7.1.1", "Re and Kontra said: Re wins with 121", func(t *testing.T) { wantValue(t, nrow(121, 6, [2]int{1, 1}), 0, 5) }},
		{"TSR 7.1.1", "only Kontra said: Re wins with 120", func(t *testing.T) { wantValue(t, nrow(120, 6, [2]int{0, 1}), 0, 3) }},
		{"TSR 7.1.2", "only Kontra said: Kontra needs 121", func(t *testing.T) { wantValue(t, nrow(119, 6, [2]int{0, 1}), 1, -4) }},
		{"TSR 7.1.2", "only Re said: Kontra wins with 120", func(t *testing.T) { wantValue(t, nrow(120, 6, [2]int{1, 0}), 1, -4) }},
		{"TSR 7.1.1", "Re said no 90: Re needs 151", func(t *testing.T) {
			wantValue(t, nrow(151, 6, [2]int{2, 0}), 0, 5)
			wantValue(t, nrow(150, 6, [2]int{2, 0}), 1, -5)
		}},
		{"TSR 7.1.1", "Re said black: Re needs every trick", func(t *testing.T) {
			wantValue(t, nrow(240, 12, [2]int{5, 0}), 0, 11)
			wantValue(t, nrow(239, 11, [2]int{5, 0}), 1, -8)
		}},
		{"TSR 7.1.1", "Kontra said no 90 and Re nothing more: Re wins with 90", func(t *testing.T) {
			wantValue(t, nrow(90, 4, [2]int{0, 2}), 0, 4)
		}},
		{"TSR 7.1.1", "Kontra said black: Re wins with one trick", func(t *testing.T) {
			wantValue(t, nrow(0, 1, [2]int{0, 5}), 0, 7)
		}},
		{"TSR 7.1.3", "both miss their announced goal: no winner; only the marks reached count", func(t *testing.T) {
			wantValue(t, nrow(140, 6, [2]int{2, 2}), -1, 1)
			wantValue(t, nrow(120, 6, [2]int{2, 2}), -1, 0)
		}},
		// Game points.
		{"TSR 7.2.2", "won 1, under 90 1, under 60 1", func(t *testing.T) { wantValue(t, nrow(185, 9, [2]int{}), 0, 3) }},
		{"TSR 7.2.2", "under 30 and black", func(t *testing.T) {
			wantValue(t, nrow(215, 11, [2]int{}), 0, 4)
			wantValue(t, nrow(240, 12, [2]int{}), 0, 5)
		}},
		{"TSR 7.2.2", "Kontra said adds two for the winner", func(t *testing.T) { wantValue(t, nrow(121, 6, [2]int{0, 1}), 0, 3) }},
		{"TSR 7.2.2", "each further announcement one", func(t *testing.T) { wantValue(t, nrow(185, 9, [2]int{3, 0}), 0, 7) }},
		{"TSR 7.2.2", "120 against no 90 adds one for that party", func(t *testing.T) {
			wantValue(t, nrow(120, 6, [2]int{2, 0}), 1, -6)
		}},
		{"TSR 7.2.2", "the scores: plus for the winners, minus for the losers", func(t *testing.T) {
			if s := rowScore(nrow(185, 9, [2]int{})); s != [places]int{3, 3, -3, -3} {
				t.Fatal(s)
			}
		}},
		{"TSR 7.2.4", "a solo: three times for the soloist, once against each of the three", func(t *testing.T) {
			r := nrow(185, 9, [2]int{})
			r.Type, r.Kind, r.Solo, r.Re = typeSolo, kindJacks, 2, [places]bool{false, false, true, false}
			if s := rowScore(r); s != [places]int{-3, -3, 9, -3} {
				t.Fatal(s)
			}
		}},
		{"TSR 7.2.4", "a solo has no special points and none for winning against the club queens", func(t *testing.T) {
			r := nrow(100, 4, [2]int{})
			r.Type, r.Kind, r.Solo, r.Re = typeSolo, kindJacks, 0, [places]bool{true}
			r.Doko = [2]int{1, 1}
			if r.value() != -1 {
				t.Fatal(countLine(r))
			}
		}},
		// Special points.
		{"TSR 7.2.3", "a Doppelkopf: a trick of 40 card points or more", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			g.Tricks = []trick{{Lead: 2, Cards: parse("AS TS AS TS"), Win: 2}}
			if r := g.rowNow(); r.Doko != [2]int{0, 1} {
				t.Fatal(r.Doko)
			}
			g.Tricks = []trick{{Lead: 2, Cards: parse("AS TS KS TS"), Win: 2}}
			if r := g.rowNow(); r.Doko != [2]int{} {
				t.Fatal("35 points", r.Doko)
			}
		}},
		{"TSR 7.2.3", "a fox caught: the other party's diamond ace", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			g.Tricks = []trick{{Lead: 0, Cards: parse("QS 9D AD 9D"), Win: 0}}
			if r := g.rowNow(); r.Fox != [2]int{1, 0} {
				t.Fatal(r.Fox)
			}
		}},
		{"TSR 7.2.3", "one's own fox is no point", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			g.Tricks = []trick{{Lead: 0, Cards: parse("QS AD 9D 9D"), Win: 0}}
			if r := g.rowNow(); r.Fox != [2]int{} {
				t.Fatal(r.Fox)
			}
		}},
		{"TSR 7.2.3", "Karlchen: the jack of clubs takes the last trick", func(t *testing.T) {
			g := normal(t, `{"mode":"tablet","level":1}`)
			g.Tricks = []trick{{Lead: 2, Cards: parse("9S 9S AS AS"), Win: 0}, {Lead: 0, Cards: parse("9H JC 9H KH"), Win: 1}}
			if r := g.rowNow(); r.Karl != [2]int{1, 0} {
				t.Fatal(r.Karl)
			}
			g.Tricks[1] = trick{Lead: 0, Cards: parse("QD JC 9H KH"), Win: 0}
			if r := g.rowNow(); r.Karl != [2]int{} {
				t.Fatal("the jack did not take it", r.Karl)
			}
		}},
		{"TSR 7.2.3", "special points count for their party, also for the loser", func(t *testing.T) {
			r := nrow(121, 6, [2]int{})
			r.Doko, r.Fox, r.Karl = [2]int{1, 0}, [2]int{0, 2}, [2]int{1, 0}
			wantValue(t, r, 0, 1)
		}},
		// The list.
		{"TSR 8.5.1", "the evening of 24 with compulsory solos plays 24 games", func(t *testing.T) {
			g := duty(t)
			r := rand.New(rand.NewPCG(70, 70))
			for i := 0; !g.Over; i++ {
				if i > 24*150 {
					t.Fatal("no end")
				}
				step(t, g, r, [places]int{1, 1, 1, 1})
			}
			if len(g.List) != 24 || g.Done != [places]bool{true, true, true, true} {
				t.Fatal(len(g.List), g.Done)
			}
		}},
		{"TSR 7.2.2", "the totals sum to zero", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":2,"deals":16,"poverty":true}`, 71)
			r := rand.New(rand.NewPCG(71, 71))
			for !g.Over {
				step(t, g, r, [places]int{2, 2, 2, 2})
			}
			for _, x := range g.List {
				if x.Score[0]+x.Score[1]+x.Score[2]+x.Score[3] != 0 {
					t.Fatal(x)
				}
			}
		}},
		// Home rules.
		{"English page, home rule", "without the nines: 40 cards, ten each, 240 points", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1,"noNines":true}`, 72)
			if len(fullPack(true)) != 40 || points(fullPack(true)) != 240 || len(g.Hands[2]) != 10 || cards.Has(g.Hands[2], card("9D")) {
				t.Fatal(g.Hands[2])
			}
		}},
		{"English page, home rule", "without the nines: no announcements, the source gives no limits", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1,"noNines":true}`, 72)
			healthy(t, g)
			undone(t, g, 0, `{"say":1}`, "without the nines")
		}},
		{"English page, poverty", "three trumps or fewer", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1,"poverty":true}`, 73)
			dealWith(t, g, map[int]string{0: "AS AS TS TS KS KS AH AH KH KH QD 9D"})
			if !g.canPoor(0) {
				t.Fatal("two trumps")
			}
			dealWith(t, g, map[int]string{0: "AS AS TS TS KS KS AH AH QD QD 9D 9D"})
			reserve(t, g, 0)
			undone(t, g, 0, `{"poverty":true}`, "three trumps")
		}},
		{"English page, poverty", "the three cards laid down hold all the poor player's trumps", func(t *testing.T) {
			g := poor(t)
			undone(t, g, 0, `{"give":["QD","AS","AS"]}`, "all your trumps")
			do(t, g, 0, `{"give":["QD","9D","AS"]}`)
			if g.Step != stepOffer || g.turn() != 1 {
				t.Fatal(g.Step)
			}
		}},
		{"English page, poverty", "offered from the poor player's left; the taker gives any three back; the two are Re", func(t *testing.T) {
			g := poor(t)
			do(t, g, 0, `{"give":["QD","9D","AS"]}`)
			do(t, g, 1, `{"take":true}`)
			if len(g.Hands[1]) != 15 || g.turn() != 1 {
				t.Fatal(g.Step)
			}
			do(t, g, 1, `{"give":["QD","AD","QS"]}`) // trumps may go back
			if g.Step != stepPlay || len(g.Hands[0]) != 12 || !g.re(0) || !g.re(1) || g.re(2) || g.turn() != 0 {
				t.Fatal(g.Step)
			}
		}},
		{"English page, poverty", "no one takes the cards: the same dealer deals again, no game on the list", func(t *testing.T) {
			g := poor(t)
			do(t, g, 0, `{"give":["QD","9D","AS"]}`)
			for _, p := range []int{1, 2, 3} {
				do(t, g, p, `{"pass":true}`)
			}
			if g.Step != stepHealth || g.Dealer != 3 || len(g.List) != 0 || g.Redeals != 1 {
				t.Fatal(g.Step)
			}
		}},
		{"English page, poverty", "with several reservations poverty comes after the solos; no solo is named then", func(t *testing.T) {
			g := mk(t, `{"mode":"tablet","level":1,"poverty":true}`, 74)
			dealWith(t, g, map[int]string{1: "AS AS TS TS KS KS AH AH KH KH QD 9D"})
			reserve(t, g, 1, 2)
			want := []question{{1, askSolo}, {2, askSolo}, {1, askPoverty}}
			if !slices.Equal(g.Qs, want) {
				t.Fatal(g.Qs)
			}
			do(t, g, 1, `{"pass":true}`)
			do(t, g, 2, `{"pass":true}`)
			undone(t, g, 1, `{"solo":"jacks"}`, "not a solo")
			do(t, g, 1, `{"poverty":true}`)
			if g.Step != stepPoor {
				t.Fatal(g.Step)
			}
		}},
	}
}
