package oldmaid

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

func mk(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func refused(t *testing.T, g *state, seat int, a, want string) {
	t.Helper()
	before, _ := g.Save()
	err := g.ActFor(seat, json.RawMessage(a))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("seat %d %.80s: got %v, want an error with %q", seat, a, err, want)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%.80s changed the game although it was refused", a)
	}
}

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

func parse(s string) []cards.Card {
	out := []cards.Card{}
	for _, f := range strings.Fields(s) {
		c, err := cards.Parse(f)
		if err != nil {
			panic(f)
		}
		out = append(out, c)
	}
	return out
}

func viewOf(t *testing.T, g *state, seat int) view {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckView(b); err != nil {
		t.Fatalf("seat %d: the view fails its own check: %v\n%s", seat, err, b)
	}
	var v view
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// set gives two known hands; every other card of the deck lies down as pairs of seat 0, so a save loads.
func set(g *state, h0, h1 string) {
	g.Hands = [2][]cards.Card{parse(h0), parse(h1)}
	g.Pairs = [2][]cards.Card{{}, {}}
	byRank := map[int][]cards.Card{}
	for _, c := range deck() {
		if !cards.Has(g.Hands[0], c) && !cards.Has(g.Hands[1], c) {
			byRank[c.Rank()] = append(byRank[c.Rank()], c)
		}
	}
	for r := cards.Ace; r <= cards.King; r++ {
		g.Pairs[0] = append(g.Pairs[0], byRank[r]...)
	}
	g.Turn, g.Over, g.Winner, g.Moves, g.Last = 0, false, -1, 0, draw{Seat: -1, At: -1}
}

func TestDeal(t *testing.T) {
	for seed := range uint64(30) {
		g := mk(t, `{"mode":"linked","level":1}`, seed)
		if err := cards.Check(deck(), true, g.Hands[0], g.Hands[1], g.Pairs[0], g.Pairs[1]); err != nil {
			t.Fatal(err)
		}
		all := append(append(append(append([]cards.Card{}, g.Hands[0]...), g.Hands[1]...), g.Pairs[0]...), g.Pairs[1]...)
		if len(all) != 51 || cards.Has(all, parse("QC")[0]) {
			t.Fatalf("seed %d: %d cards, the queen of clubs in: %v", seed, len(all), cards.Has(all, parse("QC")[0]))
		}
		// No pair stays in a hand; the cards of a rank are split so that each hand holds at most one; every rank
		// but the queens is whole across the two hands.
		for s := range 2 {
			if g.pairsIn(s) {
				t.Fatalf("seed %d: seat %d keeps a pair: %v", seed, s, g.Hands[s])
			}
		}
		queens := 0
		for _, c := range append(append([]cards.Card{}, g.Hands[0]...), g.Hands[1]...) {
			if c.Rank() == cards.Queen {
				queens++
			}
		}
		if queens%2 != 1 {
			t.Fatalf("seed %d: %d queens in the hands, want an odd number", seed, queens)
		}
		// The dealer starts as seat 1: seat 0 draws first, and the next deal turns it round.
		// A linked game deals from the secure source, so a seed fixes nothing here. A deal that leaves only the
		// old maid is shuffled again (TestRedeal), so no deal is over at once.
		if g.Over || g.Turn != 0 || g.Dealer != 1 {
			t.Fatalf("seed %d: turn %d dealer %d", seed, g.Turn, g.Dealer)
		}
	}
}

// stacked is a deck that pairs out at the deal: the first hand gets two queens and two cards of every other rank,
// the dealer the third queen and the other two of every rank. Only the old maid is left.
func stacked() []cards.Card {
	var a, b []cards.Card
	for _, c := range deck() {
		switch {
		case c.Rank() == cards.Queen && c.Suit() == cards.Diamonds:
			b = append(b, c)
		case c.Suit() == cards.Spades || c.Suit() == cards.Hearts:
			a = append(a, c)
		default:
			b = append(b, c)
		}
	}
	var d []cards.Card
	for i := range a {
		d = append(d, a[i])
		if i < len(b) {
			d = append(d, b[i])
		}
	}
	return d
}

// TestRedeal: a deal that leaves only the old maid is shuffled again, so that somebody draws a card. When every
// try pairs out, the deal stands and is over at once, with the dealer turned round.
func TestRedeal(t *testing.T) {
	defer func() { shuffle = cards.Shuffle }()
	for _, bad := range []int{1, 3, redeals - 1, redeals} {
		n := 0
		shuffle = func(d []cards.Card, rnd *rand.Rand) {
			if n++; n <= bad {
				copy(d, stacked())
				return
			}
			cards.Shuffle(d, rnd)
		}
		g := mk(t, `{"mode":"tablet","level":1}`, 5)
		if err := cards.Check(deck(), true, g.Hands[0], g.Hands[1], g.Pairs[0], g.Pairs[1]); err != nil {
			t.Fatalf("%d stacked decks: %v", bad, err)
		}
		left := len(g.Hands[0]) + len(g.Hands[1])
		if bad < redeals {
			if n != bad+1 || g.Over || left < 3 || g.Turn != 0 || g.Dealer != 1 || g.Wins != [2]int{} {
				t.Fatalf("%d stacked decks: %d shuffles, over %v, %d cards left, turn %d dealer %d wins %v", bad, n, g.Over, left, g.Turn, g.Dealer, g.Wins)
			}
			continue
		}
		if n != redeals || !g.Over || left != 1 || g.Winner != 0 || g.Dealer != 0 {
			t.Fatalf("%d stacked decks: %d shuffles, over %v, %d cards left, winner %d dealer %d", bad, n, g.Over, left, g.Winner, g.Dealer)
		}
	}
}

func TestDrawMakesAPair(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 1)
	set(g, "7S 3H QS", "3D 7H")
	refused(t, g, 1, `{"draw":true,"at":0}`, "your turn")
	act(t, g, 0, `{"draw":true,"at":1}`) // 7H pairs with 7S
	if len(g.Hands[0]) != 2 || len(g.Hands[1]) != 1 || g.Turn != 1 || !g.Last.Pair || g.Last.Card != parse("7H")[0] {
		t.Fatalf("after the draw: hands %v last %+v", g.Hands, g.Last)
	}
	if p := g.Pairs[0]; p[len(p)-2] != parse("7S")[0] || p[len(p)-1] != parse("7H")[0] {
		t.Fatalf("the pair is not down: %v", p[len(p)-2:])
	}
	v0, v1 := viewOf(t, g, 0), viewOf(t, g, 1)
	if v0.LastWho != 1 || v0.LastCard != "7H" || v1.LastWho != 2 || v1.LastCard != "7H" || v1.LastAt != 1 || !strings.HasPrefix(v0.Status, "A pair!") {
		t.Fatalf("the views of the pair: %+v / %+v", v0, v1)
	}
	if g.Hands[0][0] != parse("3H")[0] || g.Hands[0][1] != parse("QS")[0] {
		t.Fatalf("the fan lost its order: %v", g.Hands[0])
	}
}

func TestQueenMovesAndEnds(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 2)
	set(g, "QS 3H", "3D")
	act(t, g, 0, `{"mix":true}`)
	g.Hands[0] = parse("QS 3H")
	g.Turn = 1
	act(t, g, 1, `{"draw":true,"at":0}`) // seat 1 takes the queen: no pair
	if !g.Last.Queen || g.Last.Pair || len(g.Hands[1]) != 2 || g.Over {
		t.Fatalf("the queen moved: %+v hands %v", g.Last, g.Hands)
	}
	v0 := viewOf(t, g, 0)
	if v0.LastCard != "" || !v0.LastQueen || v0.IHaveQueen || v0.Status != "They took the old maid! Take a card from them." {
		t.Fatalf("the giver's view: %+v", v0)
	}
	if v1 := viewOf(t, g, 1); v1.LastCard != "QS" || !v1.IHaveQueen {
		t.Fatalf("the taker's view: %+v", v1)
	}
	// Seat 0 takes 3D's partner: all pairs are down, seat 1 keeps the queen and loses.
	at := cards.Index(g.Hands[1], parse("3D")[0])
	act(t, g, 0, `{"draw":true,"at":`+string(rune('0'+at))+`}`)
	if !g.Over || g.Winner != 0 || g.Wins != [2]int{1, 0} || g.Dealer != 0 {
		t.Fatalf("the end: over %v winner %d wins %v dealer %d", g.Over, g.Winner, g.Wins, g.Dealer)
	}
	v0, v1 := viewOf(t, g, 0), viewOf(t, g, 1)
	if v0.Result != "win" || v1.Result != "loss" || !strings.Contains(v1.Status, "Next time") || len(v0.Shown) != 1 {
		t.Fatalf("the end views: %+v / %+v", v0, v1)
	}
	refused(t, g, 0, `{"draw":true,"at":0}`, "over")
	refused(t, g, 0, `{"mix":true}`, "over")
	act(t, g, 0, `{"again":true}`)
	act(t, g, 1, `{"again":true}`)
	if g.Over || g.Turn != 1 || len(g.Hands[1])+len(g.Hands[0])+len(g.Pairs[0])+len(g.Pairs[1]) != 51 {
		t.Fatalf("the next deal: over %v turn %d", g.Over, g.Turn)
	}
}

// The hostile seat: wrong turn, wrong type, huge text, a move for the other seat, places off the fan.
func TestHostileActions(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1}`, 3)
	n := len(g.Hands[1])
	refused(t, g, 1, `{"draw":true,"at":0}`, "no such seat")
	refused(t, g, 2, `{"draw":true,"at":0}`, "no such seat")
	refused(t, g, -1, `{"mix":true}`, "no such seat")
	refused(t, g, 0, `{"draw":"yes","at":0}`, "unknown action")
	refused(t, g, 0, `{"draw":true,"at":"0"}`, "unknown action")
	refused(t, g, 0, `{"draw":true,"at":1.5}`, "unknown action")
	refused(t, g, 0, `{"draw":true,"at":-1}`, "no card there")
	refused(t, g, 0, `{"draw":true,"at":`+itoa(n)+`}`, "no card there")
	refused(t, g, 0, `{"draw":true,"at":99999999999999999999}`, "unknown action")
	refused(t, g, 0, `{"draw":true,"mix":true}`, "unknown action")
	refused(t, g, 0, `{"mix":true,"at":3}`, "unknown action")
	refused(t, g, 0, `{}`, "unknown action")
	refused(t, g, 0, `{"again":true}`, "not over")
	refused(t, g, 0, `{"draw":true,"at":0,"x":"`+strings.Repeat("x", 200000)+`"}`, "unknown action")
	refused(t, g, 0, `{"seat":1,"draw":true}`, "unknown action")
	g2 := mk(t, `{"mode":"linked","level":1}`, 3)
	refused(t, g2, 1, `{"draw":true,"at":0}`, "your turn")
	g2.Hands[1] = g2.Hands[1][:1]
	g2.Hands[0] = append(g2.Hands[0], g2.Hands[1]...)
	if _, err := newGame(json.RawMessage(`{"mode":"same","level":1}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("two on one tablet accepted: the hands are secret")
	}
	if _, err := newGame(json.RawMessage(`{"mode":"tablet","level":2}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("level 2 accepted: Old maid has no levels")
	}
}

// The secrecy test: linked games played to the end and into the next deal, random draws and mixes; after each
// action no view holds a face of the other fan. After the end the old maid shows (Shown).
func TestSecrecy(t *testing.T) {
	queens := 0
	for n := range 60 {
		g := mk(t, `{"mode":"linked","level":1}`, uint64(n))
		r := kit.Rand(uint64(n), 9)
		check := func(stage string) {
			for seat := range 2 {
				b, _ := json.Marshal(g.ViewFor(seat))
				if err := CheckView(b); err != nil {
					t.Fatalf("game %d %s: seat %d view fails its check: %v\n%s", n, stage, seat, err, b)
				}
				if g.Over {
					continue
				}
				if leak := cards.Leaks(b, g.Hands[1-seat]); len(leak) > 0 {
					t.Fatalf("game %d %s: seat %d sees %v\n%s", n, stage, seat, leak, b)
				}
			}
		}
		check("deal")
		for deals := 0; deals < 2; {
			if g.Over {
				act(t, g, 0, `{"again":true}`)
				act(t, g, 1, `{"again":true}`)
				deals++
				check("again")
				continue
			}
			s := g.Turn
			if r.IntN(4) == 0 && len(g.Hands[1-s]) > 1 {
				act(t, g, 1-s, `{"mix":true}`)
				check("mix")
			}
			act(t, g, s, `{"draw":true,"at":`+itoa(r.IntN(len(g.Hands[1-s])))+`}`)
			if g.Last.Queen {
				queens++
			}
			check("draw")
			if err := cards.Check(deck(), true, g.Hands[0], g.Hands[1], g.Pairs[0], g.Pairs[1]); err != nil {
				t.Fatal(err)
			}
		}
	}
	if queens == 0 {
		t.Fatal("the queen never moved in 120 deals")
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// Against the tablet: its draw is legal, changes the game, and waits; it mixes its fan after it drew. A deal
// played by the tablet's draws to its end, many times, never breaks a rule.
func TestTablet(t *testing.T) {
	cards.Pause = 0
	ends := 0
	for seed := range uint64(200) {
		g := mk(t, `{}`, seed)
		if g.Seats() != 1 || g.Mode != cards.Tablet {
			t.Fatal("the default is not against the tablet")
		}
		if g.Think() != nil {
			t.Fatal("the tablet thinks at the person's turn")
		}
		r := kit.Rand(seed, 2)
		for !g.Over {
			if g.Turn == 0 {
				act(t, g, 0, `{"draw":true,"at":`+itoa(r.IntN(len(g.Hands[1])))+`}`)
				continue
			}
			job := g.Think()
			if job == nil {
				t.Fatal("no move from the tablet at its turn")
			}
			before := g.Moves
			job(context.Background())()
			if g.Moves != before+1 || g.Turn != 0 && !g.Over {
				t.Fatalf("seed %d: the tablet's draw did nothing", seed)
			}
			if _, err := load(must(g.Save())); err != nil {
				t.Fatalf("seed %d: the save after the tablet's draw: %v", seed, err)
			}
		}
		ends++
	}
	// A move that came after the tablet chose: the tablet's draw is dropped.
	g := mk(t, `{}`, 5)
	g.Turn = 1
	job := g.Think()
	g.Moves++
	job(context.Background())()
	if g.Turn != 1 {
		t.Fatal("a stale tablet draw was applied")
	}
	t.Logf("%d deals against the tablet played to the end", ends)
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

func TestMaxDraws(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 4)
	set(g, "QS 3H", "3D")
	g.Turn, g.Moves = 1, maxDraws-1
	act(t, g, 1, `{"draw":true,"at":0}`)
	if !g.Over || g.Winner != -1 || viewOf(t, g, 0).Result != "draw" {
		t.Fatalf("the last stop: over %v winner %d", g.Over, g.Winner)
	}
}

func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 7)
	act(t, g, 0, `{"draw":true,"at":0}`)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	for _, bad := range []struct{ from, to string }{
		{`"turn":1`, `"turn":2`},
		{`"turn":1`, `"turn":-1`},
		{`"dealer":1`, `"dealer":5`},
		{`"winner":-1`, `"winner":2`},
		{`"winner":-1`, `"winner":0`},
		{`"mode":"linked"`, `"mode":"same"`},
		{`"level":1`, `"level":2`},
		{`"moves":1`, `"moves":301`},
		{`"moves":1`, `"moves":-1`},
		{`"over":false`, `"over":true`},
		{`"wins":[0,0]`, `"wins":[-1,0]`},
		{`"seat":0`, `"seat":2`},
		{`"at":0`, `"at":51`},
		{`"at":0`, `"at":-2`},
		{`"hands":[[`, `"hands":[["QC",`},
		{`"hands":[[`, `"hands":[["ZZ",`},
		{`"pairs":[[`, `"pairs":[["2S","3S",`},
		{`"pairs":[[`, `"pairs":[["2S",`},
	} {
		s := strings.Replace(string(good), bad.from, bad.to, 1)
		if s == string(good) {
			t.Fatalf("the save holds no %s:\n%s", bad.from, good)
		}
		if _, err := load([]byte(s)); err == nil {
			t.Fatalf("a save with %s loaded", bad.to)
		}
	}
	// A hand that keeps a pair, a card lost, or a hand of one card that is not the end.
	var m map[string]json.RawMessage
	for _, hands := range []string{`[["2S","2H"],["3S"]]`, `[[],[]]`, `[["2C"],[]]`} {
		json.Unmarshal(good, &m)
		m["hands"] = json.RawMessage(hands)
		b, _ := json.Marshal(m)
		if _, err := load(b); err == nil {
			t.Fatalf("hands %s loaded", hands)
		}
	}
	if _, err := load([]byte(`{"hands":` + strings.Repeat("[", 100000) + `}`)); err == nil {
		t.Fatal("a deep save loaded")
	}
}

// Every card is in its place once, but the pairs put down are an odd list, or a hand keeps a pair.
func TestHostileSavePairs(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 7)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	from := func(change func(h *state) bool) []byte {
		h := &state{}
		if err := json.Unmarshal(good, h); err != nil {
			t.Fatal(err)
		}
		if !change(h) {
			t.Fatal("the deal has no pair the test can use")
		}
		b, _ := json.Marshal(h)
		return b
	}
	holds := func(h *state, s int, c cards.Card) bool {
		for _, x := range h.Hands[s] {
			if x.Rank() == c.Rank() {
				return true
			}
		}
		return false
	}
	// take: the first pair put down whose rank a hand does not hold; it comes out of the list.
	take := func(h *state) (cards.Card, cards.Card, int, bool) {
		p := h.Pairs[0]
		for i := 0; i+1 < len(p); i += 2 {
			for s := range 2 {
				if !holds(h, s, p[i]) {
					a, b := p[i], p[i+1]
					h.Pairs[0] = append(p[:i:i], p[i+2:]...)
					return a, b, s, true
				}
			}
		}
		return 0, 0, 0, false
	}
	for name, change := range map[string]func(h *state) bool{
		"an odd list of pairs": func(h *state) bool {
			a, b, s, ok := take(h)
			h.Pairs[0], h.Hands[s] = append(h.Pairs[0], a), append(h.Hands[s], b)
			return ok
		},
		"a hand keeps a pair": func(h *state) bool {
			a, b, s, ok := take(h)
			h.Hands[s] = append(h.Hands[s], a, b)
			return ok
		},
	} {
		if _, err := load(from(change)); err == nil {
			t.Errorf("%s: a hostile save loads", name)
		}
	}
}

func TestCheckView(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 8)
	act(t, g, 0, `{"draw":true,"at":0}`)
	good, _ := json.Marshal(g.ViewFor(0))
	if err := CheckView(good); err != nil {
		t.Fatalf("a good view: %v\n%s", err, good)
	}
	var m map[string]json.RawMessage
	for _, bad := range []struct{ key, val string }{
		{"stockCount", `3`},
		{"theirCount", `-1`},
		{"theirCount", `60`},
		{"myPairs", `["2C","2C"]`},
		{"myPairs", `["2C"]`},
		{"theirPairs", `["ZZ","2S"]`},
		{"lastWho", `3`},
		{"lastAt", `-2`},
		{"lastAt", `51`},
		{"lastCard", `"QQ"`},
		{"lastCard", `"` + strings.Repeat("x", 400) + `"`},
		{"status", `"` + strings.Repeat("x", 400) + `"`},
		{"level", `2`},
		{"extra", `1`},
	} {
		json.Unmarshal(good, &m)
		m[bad.key] = json.RawMessage(bad.val)
		b, _ := json.Marshal(m)
		if err := CheckView(b); err == nil {
			t.Fatalf("a view with %s=%s passed", bad.key, bad.val)
		}
	}
	if err := CheckView([]byte(`{"x":` + strings.Repeat(" ", 70000) + `1}`)); err == nil {
		t.Fatal("a huge view passed")
	}
}
