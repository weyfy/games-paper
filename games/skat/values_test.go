package skat

import (
	"testing"
)

// The value of a game, case by case. Each name begins with its place in the official order (2.x: values,
// 3.6: overbid, SkWO: the list) or "home" for a home rule. Each case gives the declaration, the bid, the
// matadors and how the play ended; it wants the value, won or lost, and the list score.
type valueCase struct {
	name     string
	d        game
	bid, m   int
	without  bool
	pts      int  // the declarer's card points with the Skat
	declNone bool // the declarer took no trick
	defNone  bool // the defenders took no trick
	value    int
	won      bool
	score    int
}

var (
	diamonds = game{Kind: kindDiamonds}
	hearts   = game{Kind: kindHearts}
	spades   = game{Kind: kindSpades}
	clubs    = game{Kind: kindClubs}
	grand    = game{Kind: kindGrand}
	null     = game{Kind: kindNull}
)

func hand(d game) game      { d.Hand = true; return d }
func announced(d game) game { d.Hand, d.Schneider = true, true; return d }
func announcedSchwarz(d game) game {
	d.Hand, d.Schneider, d.Schwarz = true, true, true
	return d
}
func ouvert(d game) game { d.Ouvert = true; return d }

var valueCases = []valueCase{
	// 2.2.1 the base values, game stage, with 1
	{name: "2.2.1 diamonds with 1, game 2: 18", d: diamonds, bid: 18, m: 1, pts: 61, value: 18, won: true, score: 18},
	{name: "2.2.1 hearts with 1, game 2: 20", d: hearts, bid: 18, m: 1, pts: 70, value: 20, won: true, score: 20},
	{name: "2.2.1 spades with 1, game 2: 22", d: spades, bid: 22, m: 1, pts: 80, value: 22, won: true, score: 22},
	{name: "2.2.1 clubs with 1, game 2: 24", d: clubs, bid: 18, m: 1, pts: 61, value: 24, won: true, score: 24},
	{name: "2.2.1 grand with 1, game 2: 48", d: grand, bid: 18, m: 1, pts: 75, value: 48, won: true, score: 48},
	// 2.3 matadors, with and without, in each kind
	{name: "2.3 diamonds without 1: 18", d: diamonds, bid: 18, m: 1, without: true, pts: 61, value: 18, won: true, score: 18},
	{name: "2.3 diamonds with 4: 45", d: diamonds, bid: 18, m: 4, pts: 70, value: 45, won: true, score: 45},
	{name: "2.3 diamonds without 11: 108", d: diamonds, bid: 18, m: 11, without: true, pts: 61, value: 108, won: true, score: 108},
	{name: "2.3 hearts without 4: 50", d: hearts, bid: 18, m: 4, without: true, pts: 65, value: 50, won: true, score: 50},
	{name: "2.3 hearts with 11: 120", d: hearts, bid: 18, m: 11, pts: 85, value: 120, won: true, score: 120},
	{name: "2.3 spades with 3: 44", d: spades, bid: 18, m: 3, pts: 70, value: 44, won: true, score: 44},
	{name: "2.3 spades without 2: 33", d: spades, bid: 33, m: 2, without: true, pts: 66, value: 33, won: true, score: 33},
	{name: "2.3 clubs with 4: 60", d: clubs, bid: 18, m: 4, pts: 88, value: 60, won: true, score: 60},
	{name: "2.3 clubs without 3: 48", d: clubs, bid: 18, m: 3, without: true, pts: 61, value: 48, won: true, score: 48},
	{name: "2.3 grand with 4: 120", d: grand, bid: 18, m: 4, pts: 80, value: 120, won: true, score: 120},
	{name: "2.3 grand without 4: 120", d: grand, bid: 18, m: 4, without: true, pts: 80, value: 120, won: true, score: 120},
	{name: "2.3 grand without 2: 72", d: grand, bid: 18, m: 2, without: true, pts: 70, value: 72, won: true, score: 72},
	{name: "2.5.2 a bid under the value: clubs with 2 at 18: 36", d: clubs, bid: 18, m: 2, pts: 61, value: 36, won: true, score: 36},
	// 2.5.4 to 2.5.6 the stages reached
	{name: "2.5.4 61 card points win", d: clubs, bid: 18, m: 1, pts: 61, value: 24, won: true, score: 24},
	{name: "2.5.4 60 card points lose", d: clubs, bid: 18, m: 1, pts: 60, value: 24, won: false, score: -48},
	{name: "2.5.4 grand with 1 at 61: 48", d: grand, bid: 18, m: 1, pts: 61, value: 48, won: true, score: 48},
	{name: "2.5.5 clubs with 2 schneider at 90: 48", d: clubs, bid: 18, m: 2, pts: 90, value: 48, won: true, score: 48},
	{name: "2.5.5 89 card points are not schneider: 36", d: clubs, bid: 18, m: 2, pts: 89, value: 36, won: true, score: 36},
	{name: "2.5.5 lost schneider at 30: 36 twice", d: clubs, bid: 18, m: 1, pts: 30, value: 36, won: false, score: -72},
	{name: "2.5.5 31 card points are not schneider", d: clubs, bid: 18, m: 1, pts: 31, value: 24, won: false, score: -48},
	{name: "2.5.6 clubs with 2 schwarz: 60", d: clubs, bid: 18, m: 2, pts: 120, defNone: true, value: 60, won: true, score: 60},
	{name: "2.5.6 hearts with 2 schneider and schwarz taken up: 50", d: hearts, bid: 18, m: 2, pts: 120, defNone: true, value: 50, won: true, score: 50},
	{name: "2.5.6 lost schwarz: 48 twice", d: clubs, bid: 18, m: 1, pts: 0, declNone: true, value: 48, won: false, score: -96},
	{name: "2.5.6 all 120 points but a trick to the defenders is not schwarz", d: spades, bid: 18, m: 1, pts: 120, value: 33, won: true, score: 33},
	// 2.5.1 hand and its stages
	{name: "2.5.1 diamonds hand with 1: 27", d: hand(diamonds), bid: 27, m: 1, pts: 61, value: 27, won: true, score: 27},
	{name: "2.5.1 hearts hand with 1: 30", d: hand(hearts), bid: 18, m: 1, pts: 61, value: 30, won: true, score: 30},
	{name: "2.5.1 hearts hand with 1 schneider: 40", d: hand(hearts), bid: 18, m: 1, pts: 95, value: 40, won: true, score: 40},
	{name: "2.5.1 grand hand with 3: 120", d: hand(grand), bid: 18, m: 3, pts: 70, value: 120, won: true, score: 120},
	{name: "2.5.1 grand hand without 1 schneider: 96", d: hand(grand), bid: 18, m: 1, without: true, pts: 92, value: 96, won: true, score: 96},
	{name: "2.5.1 diamonds hand with 1 schwarz not announced: 45", d: hand(diamonds), bid: 18, m: 1, pts: 120, defNone: true, value: 45, won: true, score: 45},
	{name: "2.5.1 spades hand with 1 schneider announced and reached: 55", d: announced(spades), bid: 18, m: 1, pts: 92, value: 55, won: true, score: 55},
	{name: "2.5.1 grand hand with 2 schneider announced: 144", d: announced(grand), bid: 18, m: 2, pts: 90, value: 144, won: true, score: 144},
	{name: "2.5.1 hearts hand with 1 schneider announced, schwarz reached: 60", d: announced(hearts), bid: 18, m: 1, pts: 120, defNone: true, value: 60, won: true, score: 60},
	{name: "2.5.1 clubs hand with 2 schwarz announced: 96", d: announcedSchwarz(clubs), bid: 18, m: 2, pts: 120, defNone: true, value: 96, won: true, score: 96},
	{name: "2.5.8 clubs ouvert with 2: 108", d: ouvert(clubs), bid: 18, m: 2, pts: 120, defNone: true, value: 108, won: true, score: 108},
	{name: "2.5.1 clubs ouvert with 11: 216", d: ouvert(clubs), bid: 18, m: 11, pts: 120, defNone: true, value: 216, won: true, score: 216},
	{name: "2.5.1 grand ouvert with 4: 264", d: ouvert(grand), bid: 264, m: 4, pts: 120, defNone: true, value: 264, won: true, score: 264},
	// 2.5.7 an announced stage not reached
	{name: "2.5.7 spades hand schneider announced at 80: lost 55 twice", d: announced(spades), bid: 18, m: 1, pts: 80, value: 55, won: false, score: -110},
	{name: "2.5.7 grand hand schneider announced at 89: lost 144 twice", d: announced(grand), bid: 18, m: 2, pts: 89, value: 144, won: false, score: -288},
	{name: "2.5.7 schwarz announced, a trick to the defenders: lost 96 twice", d: announcedSchwarz(clubs), bid: 18, m: 2, pts: 110, value: 96, won: false, score: -192},
	{name: "2.5.7 schwarz announced at 100: lost 84 twice", d: announcedSchwarz(clubs), bid: 18, m: 1, pts: 100, value: 84, won: false, score: -168},
	{name: "2.5.7 schwarz announced at 60: lost at the announced stage, not more", d: announcedSchwarz(clubs), bid: 18, m: 1, pts: 60, value: 84, won: false, score: -168},
	{name: "2.5.7 grand ouvert with 1, a trick to the defenders: lost 192 twice", d: ouvert(grand), bid: 18, m: 1, pts: 40, value: 192, won: false, score: -384},
	{name: "2.5.5 spades hand with 2 lost schneider at 25: 55 twice", d: hand(spades), bid: 18, m: 2, pts: 25, value: 55, won: false, score: -110},
	{name: "2.5.6 hearts hand with 1 lost schwarz: 50 twice", d: hand(hearts), bid: 18, m: 1, pts: 0, declNone: true, value: 50, won: false, score: -100},
	// 2.1.2 and 2.5.9 null
	{name: "2.1.2 null: 23", d: null, bid: 18, pts: 0, declNone: true, value: 23, won: true, score: 23},
	{name: "2.1.2 null hand: 35", d: hand(null), bid: 35, pts: 0, declNone: true, value: 35, won: true, score: 35},
	{name: "2.1.2 null ouvert: 46", d: ouvert(null), bid: 46, pts: 0, declNone: true, value: 46, won: true, score: 46},
	{name: "2.1.2 null ouvert hand: 59", d: ouvert(hand(null)), bid: 18, pts: 0, declNone: true, value: 59, won: true, score: 59},
	{name: "2.5.9 null lost: 23 twice", d: null, bid: 23, pts: 4, value: 23, won: false, score: -46},
	{name: "2.5.9 null hand lost: 35 twice", d: hand(null), bid: 18, pts: 10, value: 35, won: false, score: -70},
	{name: "2.5.9 null ouvert lost: 46 twice", d: ouvert(null), bid: 18, pts: 0, value: 46, won: false, score: -92},
	{name: "2.5.11 null ouvert hand lost: 59 twice", d: ouvert(hand(null)), bid: 59, pts: 2, value: 59, won: false, score: -118},
	// 2.5.11 a lost game counts double
	{name: "2.5.11 grand with 2 lost at 50: 72 twice", d: grand, bid: 18, m: 2, pts: 50, value: 72, won: false, score: -144},
	{name: "2.5.11 diamonds hand with 1 lost: 27 twice", d: hand(diamonds), bid: 18, m: 1, pts: 45, value: 27, won: false, score: -54},
	// 3.6 overbid
	{name: "3.6.1 hearts with 1 at a bid of 23: lost at 30", d: hearts, bid: 23, m: 1, pts: 80, value: 30, won: false, score: -60},
	{name: "3.6.1 spades with 1 at a bid of 36: lost at 44", d: spades, bid: 36, m: 1, pts: 70, value: 44, won: false, score: -88},
	{name: "3.6.1 diamonds with 1 at a bid of 20: lost at 27", d: diamonds, bid: 20, m: 1, pts: 75, value: 27, won: false, score: -54},
	{name: "3.6.1 diamonds with 1 at a bid of 27: lost at 27", d: diamonds, bid: 27, m: 1, pts: 75, value: 27, won: false, score: -54},
	{name: "3.6.1 grand with 1 at a bid of 59: lost at 72", d: grand, bid: 59, m: 1, pts: 75, value: 72, won: false, score: -144},
	{name: "3.6.1 grand with 1 at a bid of 59, schneider reaches it: 72", d: grand, bid: 59, m: 1, pts: 95, value: 72, won: true, score: 72},
	{name: "3.6.3 hand game overbid by the Skat's jack: hearts hand with 1 at 40, 70 points: lost at 40", d: hand(hearts), bid: 40, m: 1, pts: 70, value: 40, won: false, score: -80},
	{name: "3.6.3 the same game made schneider reaches the bid: 40", d: hand(hearts), bid: 40, m: 1, pts: 95, value: 40, won: true, score: 40},
	{name: "3.6.3 overbid and lost on points: lost at the multiple", d: hand(clubs), bid: 60, m: 1, pts: 40, value: 60, won: false, score: -120},
}

func TestValues(t *testing.T) {
	if len(valueCases) < 60 {
		t.Fatalf("only %d cases", len(valueCases))
	}
	names := map[string]bool{}
	for _, c := range valueCases {
		if names[c.name] {
			t.Fatalf("two cases named %q", c.name)
		}
		names[c.name] = true
		o := outcome{DeclPts: c.pts, DeclTook: !c.declNone, DefTook: !c.defNone}
		got := valueOf(c.d, c.bid, c.m, !c.without, o)
		if got.Value != c.value || got.Won != c.won || got.Score != c.score {
			t.Errorf("%s: value %d won %v score %d, want %d %v %d (%s)", c.name, got.Value, got.Won, got.Score,
				c.value, c.won, c.score, got.line(c.d.Kind))
		}
		if !isBid(c.bid) {
			t.Errorf("%s: %d is not a game value", c.name, c.bid)
		}
	}
}

// A row of the list: the scores with the home rules.
type rowCase struct {
	name  string
	r     row
	score [places]int
}

func won24() row {
	return row{Decl: 1, Game: clubs, Bid: 18, Mat: 1, With: true, Pts: [places]int{20, 70, 30}, Took: [places]bool{true, true, true}}
}

func rowCases() []rowCase {
	lost := won24()
	lost.Pts = [places]int{40, 50, 30}
	k, re, bock, bockRe := won24(), won24(), won24(), won24()
	k.Kontra, re.Kontra, bock.Bock, bockRe.Bock, bockRe.Kontra = 1, 2, true, true, 2
	kl := lost
	kl.Kontra = 1
	ramsch := func(pts [places]int, took [places]bool) row {
		return row{Decl: -1, Ramsch: true, Game: grand, Pts: pts, Took: took}
	}
	all := [places]bool{true, true, true}
	rb := ramsch([places]int{50, 40, 30}, all)
	rb.Bock = true
	return []rowCase{
		{"SkWO 6.2.2 a won game adds its value", won24(), [places]int{0, 24, 0}},
		{"SkWO 6.2.2 a lost game takes twice its value", lost, [places]int{0, -48, 0}},
		{"3.2.19 a deal thrown in scores nothing", row{Decl: -1}, [places]int{}},
		{"home Kontra doubles a won game", k, [places]int{0, 48, 0}},
		{"home Kontra doubles a lost game", kl, [places]int{0, -96, 0}},
		{"home Re doubles again", re, [places]int{0, 96, 0}},
		{"home Bock doubles", bock, [places]int{0, 48, 0}},
		{"home Bock and Re", bockRe, [places]int{0, 192, 0}},
		{"home Ramsch: the most card points lose them", ramsch([places]int{50, 40, 30}, all), [places]int{-50, 0, 0}},
		{"home Ramsch: equal most points both lose", ramsch([places]int{50, 50, 20}, all), [places]int{-50, -50, 0}},
		{"home Ramsch: a player without a trick doubles", ramsch([places]int{70, 50, 0}, [places]bool{true, true, false}), [places]int{-140, 0, 0}},
		{"home Ramsch in a Bock round", rb, [places]int{-100, 0, 0}},
	}
}

func TestRowScores(t *testing.T) {
	for _, c := range rowCases() {
		if got := rowScore(c.r); got != c.score {
			t.Errorf("%s: %v, want %v", c.name, got, c.score)
		}
	}
}

// SkWO 6.3.1: the tournament points beside the list.
func TestTourPoints(t *testing.T) {
	g := &state{Set: settings{Deals: 12, Tour: true}}
	w := won24()
	w.Score = rowScore(w)
	l := won24()
	l.Decl, l.Pts = 2, [places]int{40, 30, 50}
	l.Score = rowScore(l)
	g.List = []row{w, l}
	if got, want := g.tourTotals(), [places]int{40, 24 + 50 + 40, -48 - 50}; got != want {
		t.Fatalf("tournament totals %v, want %v", got, want)
	}
	if got := g.listTotals(); got != [places]int{0, 24, -48} {
		t.Fatalf("list totals %v", got)
	}
}

func TestCountLine(t *testing.T) {
	for _, c := range []struct {
		d    game
		m    int
		with bool
		pts  int
		bid  int
		want string
	}{
		{hand(clubs), 2, true, 61, 18, "with 2, game 3, hand 4, times clubs 12 = 48"},
		{spades, 1, false, 95, 18, "without 1, game 2, schneider 3, times spades 11 = 33"},
		{hand(null), 0, false, 0, 18, "Null hand = 35"},
		{hearts, 1, true, 80, 23, "with 1, game 2, times hearts 10 = 20; short of the bid, lost at 30"},
	} {
		o := outcome{DeclPts: c.pts, DeclTook: c.d.Kind != kindNull, DefTook: true}
		if got := valueOf(c.d, c.bid, c.m, c.with, o).line(c.d.Kind); got != c.want {
			t.Errorf("%q, want %q", got, c.want)
		}
	}
}

// 3.3.4: every game value from 18 to 264 may be bid, and nothing else.
func TestBidValues(t *testing.T) {
	for _, v := range []int{18, 20, 22, 23, 24, 27, 30, 33, 35, 36, 40, 44, 45, 46, 48, 50, 54, 55, 59, 60, 63, 66, 70, 72, 77, 80, 81, 84, 88, 90, 96, 99, 100, 108, 110, 117, 120, 121, 126, 130, 132, 135, 140, 143, 144, 150, 153, 154, 156, 160, 162, 165, 168, 170, 176, 180, 187, 192, 198, 204, 216, 240, 264} {
		if !isBid(v) {
			t.Errorf("%d is a game value", v)
		}
	}
	for _, v := range []int{0, 1, 17, 19, 21, 25, 26, 28, 29, 31, 32, 34, 37, 228, 252, 265, 288} {
		if isBid(v) {
			t.Errorf("%d is not a game value", v)
		}
	}
	if bids[0] != 18 || bids[len(bids)-1] != maxBid {
		t.Fatalf("bids run %d to %d", bids[0], bids[len(bids)-1])
	}
	if got := nextBids(18, 3); len(got) != 3 || got[0] != 20 || got[1] != 22 || got[2] != 23 {
		t.Fatalf("next bids after 18: %v", got)
	}
}

// 2.3: the matadors counted on the twelve cards.
func TestMatadors(t *testing.T) {
	for _, c := range []struct {
		kind, cs string
		m        int
		with     bool
	}{
		{kindClubs, "JC JS AC 7H", 2, true},
		{kindClubs, "JC JS JH JD AC TC KC QC 9C 8C 7C 7H", 11, true},
		{kindClubs, "JS JH AC", 1, false},
		{kindClubs, "JD AC", 3, false},
		{kindHearts, "JC JS JH JD AH TH 7S", 6, true},
		{kindGrand, "JC JS JH JD", 4, true},
		{kindGrand, "JD AC TC", 3, false},
		{kindGrand, "JC JH", 1, true},
		{kindGrand, "JC JS JD", 2, true},
		{kindDiamonds, "AH TH KH QH 9H 8H 7H AS TS KS QS 9S", 11, false},
	} {
		m, with := matadors(c.kind, parse(c.cs))
		if m != c.m || with != c.with {
			t.Errorf("%s %s: %d %v, want %d %v", c.kind, c.cs, m, with, c.m, c.with)
		}
	}
}
