package doppelkopf

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

func init() { cards.Pause = 0 }

func mk(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

// refused: seat's action is refused with want and changes nothing.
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

// do: place p acts, a person through its seat, the tablet's place straight on the game (tests steer it).
func do(t *testing.T, g *state, p int, a string) {
	t.Helper()
	if err := doErr(g, p, a); err != nil {
		t.Fatalf("place %d %s: %v", p, a, err)
	}
}

func doErr(g *state, p int, a string) error {
	if g.person(p) {
		return g.ActFor(p/2, json.RawMessage(a))
	}
	var x action
	if err := kit.Decode(json.RawMessage(a), &x); err != nil {
		return err
	}
	if x.Say != 0 {
		late, err := g.sayCheck(p, x.Say)
		if err != nil {
			return err
		}
		g.say(p, x.Say, late)
		g.Moves++
		return nil
	}
	if g.turn() != p {
		return kit.Errorf("wait for your turn")
	}
	if err := g.apply(p, x); err != nil {
		return err
	}
	g.Moves++
	return nil
}

// undone: place p's action is refused with want and changes nothing.
func undone(t *testing.T, g *state, p int, a, want string) {
	t.Helper()
	before, _ := g.Save()
	err := doErr(g, p, a)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("place %d %.80s: got %v, want an error with %q", p, a, err, want)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%.80s changed the game although it was refused", a)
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

func card(s string) cards.Card { return parse(s)[0] }

func viewOf(t *testing.T, g *state, seat int) view {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckView(b); err != nil {
		t.Fatalf("CheckView: %v\n%s", err, b)
	}
	var v view
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func cardsJSON(cs []cards.Card) string {
	b, _ := json.Marshal(cs)
	return string(b)
}

func actionJSON(a action) string {
	b, _ := json.Marshal(a)
	return string(b)
}

// step: one action of whoever is to act; people act as the tablet would at level lv[p].
func step(t *testing.T, g *state, r *rand.Rand, lv [places]int) {
	t.Helper()
	if g.Step == stepCount {
		for s := range g.Seats() {
			if !g.Ready[s] {
				act(t, g, s, `{"next":true}`)
				return
			}
		}
		t.Fatal("no one to go on")
	}
	p := g.turn()
	if p < 0 {
		t.Fatalf("no one to act in step %s", g.Step)
	}
	if g.person(p) {
		act(t, g, p/2, actionJSON(decide(g.knowFor(p), max(lv[p], 1), r, nil)))
		return
	}
	job := g.Think()
	if job == nil {
		t.Fatal("the tablet does not act at its place")
	}
	n, rd := g.Moves, g.Redeals
	job(context.Background())()
	if g.Moves != n+1 && g.Redeals == rd { // poverty passed round deals anew
		t.Fatalf("the tablet's action at place %d in step %s was refused", p, g.Step)
	}
}

// playDeal: steps until the game is counted.
func playDeal(t *testing.T, g *state, r *rand.Rand, lv [places]int) {
	t.Helper()
	for i := 0; g.Step != stepCount; i++ {
		if i > 400 {
			t.Fatalf("the game does not end: step %s", g.Step)
		}
		step(t, g, r, lv)
	}
}

// dealWith deals given cards to some places; the rest of the pack fills the hands in pack order.
func dealWith(t *testing.T, g *state, want map[int]string) {
	t.Helper()
	n := g.Set.handSize()
	rest := fullPack(g.Set.NoNines)
	var hands [places][]cards.Card
	for p, s := range want {
		hands[p] = parse(s)
		if len(hands[p]) > n || !cards.RemoveAll(&rest, hands[p]) {
			t.Fatalf("place %d: %s does not fit the pack", p, s)
		}
	}
	for p := range places {
		k := n - len(hands[p])
		hands[p] = append(hands[p], rest[:k]...)
		rest = rest[k:]
	}
	dealHands(t, g, hands)
}

// dealHands: the pack the deal turns into these hands.
func dealHands(t *testing.T, g *state, hands [places][]cards.Card) {
	t.Helper()
	n := g.Set.handSize()
	d := []cards.Card{}
	at := [places]int{}
	for at[g.Dealer] < n {
		for i := range places {
			p := (g.Dealer + 1 + i) % places
			k := min(3, n-at[p])
			d = append(d, hands[p][at[p]:at[p]+k]...)
			at[p] += k
		}
	}
	if err := cards.CheckCopies(pack(g.Set.NoNines), copies, true, d); err != nil {
		t.Fatal(err)
	}
	g.dealFrom(d)
	for p := range places {
		if !slices.Equal(g.Hands[p], hands[p]) {
			t.Fatalf("place %d got %v, not %v", p, g.Hands[p], hands[p])
		}
	}
}

// healthy: all say healthy (the normal game).
func healthy(t *testing.T, g *state) {
	t.Helper()
	for g.Step == stepHealth {
		do(t, g, g.turn(), `{"healthy":true}`)
	}
}

// reserve: the places in rs say reservation, the others healthy.
func reserve(t *testing.T, g *state, rs ...int) {
	t.Helper()
	for g.Step == stepHealth {
		p := g.turn()
		if slices.Contains(rs, p) {
			do(t, g, p, `{"reserve":true}`)
		} else {
			do(t, g, p, `{"healthy":true}`)
		}
	}
}

// play: the place to play plays card s.
func play(t *testing.T, g *state, s string) {
	t.Helper()
	do(t, g, g.turn(), `{"play":"`+s+`"}`)
}

// playAny plays n cards, each the first card the place to play may play.
func playAny(t *testing.T, g *state, n int) {
	t.Helper()
	for range n {
		p := g.turn()
		play(t, g, legal(g.Kind, g.Hands[p], g.Trick)[0].String())
	}
}

// playOut plays the game to its end with the first allowed cards.
func playOut(t *testing.T, g *state) {
	t.Helper()
	for g.Step == stepPlay {
		playAny(t, g, 1)
	}
}

func TestDealAndSettings(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1}`, 1)
	if g.Dealer != 3 || g.turn() != 0 || g.Step != stepHealth || g.Set.Deals != 8 {
		t.Fatalf("first game: dealer %d, turn %d, step %s", g.Dealer, g.turn(), g.Step)
	}
	if err := cards.CheckCopies(pack(false), copies, true, g.Hands[:]...); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`{"deals":12}`, `{"deals":8,"duty":true}`, `{"deals":24,"x":1}`, `{"level":4}`,
		`{"mode":"same"}`} {
		if _, err := newGame(json.RawMessage(bad), kit.Rand(1, 1)); err == nil {
			t.Errorf("options %s accepted", bad)
		}
	}
	h := mk(t, `{"mode":"linked","level":2,"deals":24,"duty":true,"noNines":true,"poverty":true,"second":true}`, 2)
	if len(h.Hands[0]) != 10 || !h.Set.Duty {
		t.Fatal("the switches")
	}
	if err := cards.CheckCopies(pack(true), copies, true, h.Hands[:]...); err != nil {
		t.Fatal(err)
	}
}

// End of a game and of an evening: the list grows by one per game; after the last the evening is over and the
// totals decide; Again starts a new evening when both ask.
func TestEvening(t *testing.T) {
	for _, deals := range []int{8, 16, 24} {
		for _, mode := range []string{"tablet", "linked"} {
			g := mk(t, fmt.Sprintf(`{"mode":%q,"level":1,"deals":%d}`, mode, deals), uint64(deals))
			r := rand.New(rand.NewPCG(3, uint64(deals)))
			for i := 0; !g.Over; i++ {
				if i > deals*120 {
					t.Fatal("the evening does not end")
				}
				step(t, g, r, [places]int{1, 1, 1, 1})
			}
			if len(g.List) != deals || g.Step != stepCount {
				t.Fatalf("%d games for %d", len(g.List), deals)
			}
			sum := 0
			for _, x := range g.totals() {
				sum += x
			}
			if sum != 0 {
				t.Fatalf("the totals sum to %d", sum)
			}
			v := viewOf(t, g, 0)
			if v.Phase != "over" || v.Result == "" || len(v.List) != deals {
				t.Fatalf("the end view: %+v", v.Common)
			}
			refused(t, g, 0, `{"next":true}`, "over")
			if mode == "linked" {
				act(t, g, 0, `{"again":true}`)
				if !g.Over {
					t.Fatal("one Again started the evening")
				}
				act(t, g, 1, `{"again":true}`)
			} else {
				act(t, g, 0, `{"again":true}`)
			}
			if g.Over || len(g.List) != 0 || g.Step != stepHealth {
				t.Fatal("Again did not start a new evening")
			}
		}
	}
}

// A seed repeats a run against the tablet.
func TestRepeat(t *testing.T) {
	run := func() string {
		g := mk(t, `{"mode":"tablet","level":2,"poverty":true}`, 21)
		r := rand.New(rand.NewPCG(21, 21))
		for range 3 {
			playDeal(t, g, r, [places]int{2, 2, 2, 2})
			step(t, g, r, [places]int{2, 2, 2, 2})
		}
		b, _ := g.Save()
		return string(b)
	}
	if a, b := run(), run(); a != b {
		t.Fatal("the same seed, another run")
	}
}

// Hostile seats: each refused with a plain reason, the game unchanged.
func TestHostileActions(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 5)
	dealWith(t, g, map[int]string{0: "QC TH QS QH AD JC JS AC TC KC AS KS", 2: "QC JH 9C 9S AH AH KH 9H TS 9D KD JD"})
	refused(t, g, 1, `{"healthy":true}`, "wait")     // place 2: not its turn
	refused(t, g, 0, `{"play":"QC"}`, "healthy")     // a card in the health step
	refused(t, g, 0, `{"say":1}`, "no announcement") // an announcement before the game is clear
	refused(t, g, 0, `{"healthy":1}`, "unknown")     // a wrong type
	refused(t, g, 0, `{"healthy":"yes"}`, "unknown") // a wrong type
	refused(t, g, 0, `{"healthy":true,"reserve":true}`, "unknown")
	refused(t, g, 0, `{}`, "unknown")
	refused(t, g, 0, `{"next":true}`, "not over")
	refused(t, g, 0, `{"again":true}`, "not over")
	refused(t, g, 2, `{"healthy":true}`, "seat")
	refused(t, g, -1, `{"healthy":true}`, "seat")
	refused(t, g, 0, `{"healthy":true,"x":"`+strings.Repeat("x", 1<<20)+`"}`, "unknown") // huge text
	refused(t, g, 0, strings.Repeat("[", 10000), "unknown")
	refused(t, g, 0, `{"give":["QC","QC","QC"]}`, "healthy")
	act(t, g, 0, `{"reserve":true}`)
	do(t, g, 1, `{"healthy":true}`)
	refused(t, g, 0, `{"reserve":true}`, "wait") // place 2 says now
	act(t, g, 1, `{"healthy":true}`)
	do(t, g, 3, `{"healthy":true}`)
	refused(t, g, 1, `{"solo":"queens"}`, "wait")        // place 2 names a solo for place 0
	refused(t, g, 0, `{"wedding":true}`, "both queens")  // one queen of clubs
	refused(t, g, 0, `{"solo":"trumps"}`, "not a solo")  // no such solo
	refused(t, g, 0, `{"solo":"normal"}`, "not a solo")  // the normal game is no solo
	refused(t, g, 0, `{"poverty":true}`, "three trumps") // no home rule poverty
	refused(t, g, 0, `{"pass":true}`, "must play")       // the one reserver must name a game
	refused(t, g, 0, `{"take":true}`, "name your game")  // a wrong answer for the step
	act(t, g, 0, `{"solo":"queens"}`)
	// The queen solo: place 0, at the dealer's left, leads.
	refused(t, g, 1, `{"play":"QC"}`, "wait")             // place 2 plays out of turn
	refused(t, g, 0, `{"play":"9H"}`, "not in your hand") // a card not held
	refused(t, g, 0, `{"play":"ZZ"}`, "unknown")
	refused(t, g, 0, `{"play":"QC","say":1}`, "unknown")
	act(t, g, 0, `{"play":"QC"}`)
	refused(t, g, 0, `{"play":"QS"}`, "wait") // place 0 again, in place 1's turn
	playAny(t, g, 1)
	act(t, g, 1, `{"play":"QC"}`) // place 2 holds one queen of clubs and plays it
	playAny(t, g, 1)
	if g.turn() != 0 {
		t.Fatalf("place %d leads the second trick", g.turn())
	}
	refused(t, g, 0, `{"play":"QC"}`, "not in your hand") // the second copy, when the one held is gone
	playAny(t, g, 1)
	for g.turn() != 2 {
		playAny(t, g, 1)
	}
	refused(t, g, 1, `{"play":"QC"}`, "not in your hand") // the same for place 2
	refused(t, g, 0, `{"say":6}`, "announce")
	refused(t, g, 0, `{"say":-1}`, "announce")
	for len(g.Hands[0]) > 10 || len(g.Hands[2]) > 10 {
		playAny(t, g, 1)
	}
	refused(t, g, 0, `{"say":1}`, "too late") // Re needs eleven cards
	refused(t, g, 1, `{"say":1}`, "too late") // so does Kontra
	if g.Ann != [2]int{} {
		t.Fatal("an announcement got through")
	}
}

// copyState: a deep copy through the save.
func (g *state) copyState() *state {
	b, _ := g.Save()
	h := &state{}
	if err := json.Unmarshal(b, h); err != nil {
		panic(err)
	}
	h.rnd = rand.New(rand.NewPCG(1, 2))
	return h
}

// seenBy: the cards place me has seen: its hand, every card played, and in poverty the cards it laid down or got.
func (g *state) seenBy(me int) []cards.Card {
	out := append([]cards.Card{}, g.Hands[me]...)
	for _, t := range g.Tricks {
		out = append(out, t.Cards...)
	}
	out = append(out, g.Trick...)
	if me == g.Poor || me == g.Taker {
		out = append(append(out, g.Gave...), g.Back...)
	}
	return out
}

// hiddenFrom: the cards held by others that place me has never seen in any copy. (A card of which me saw a copy
// may be named in its view for that copy; the swap test covers those.)
func (g *state) hiddenFrom(me int) []cards.Card {
	seen := g.seenBy(me)
	out := []cards.Card{}
	for q := range places {
		for _, c := range g.Hands[q] {
			if q != me && !cards.Has(seen, c) && !cards.Has(out, c) {
				out = append(out, c)
			}
		}
	}
	return out
}

// swapHidden swaps one card between two hands other than me's, as if they had been dealt so. It reports false
// when the swap does not make a valid game or when place me could tell it (its knowledge changes).
func (g *state) swapHidden(me int, r *rand.Rand) (*state, bool) {
	a, b := r.IntN(places), r.IntN(places)
	if a == me || b == me || a == b || len(g.Hands[a]) == 0 || len(g.Hands[b]) == 0 {
		return nil, false
	}
	h := g.copyState()
	i, j := r.IntN(len(h.Hands[a])), r.IntN(len(h.Hands[b]))
	x, y := h.Hands[a][i], h.Hands[b][j]
	if x == y {
		return nil, false
	}
	h.Hands[a][i], h.Hands[b][j] = y, x
	if !cards.Remove(&h.Dealt[a], x) || !cards.Remove(&h.Dealt[b], y) {
		return nil, false // a card that came by poverty
	}
	h.Dealt[a], h.Dealt[b] = append(h.Dealt[a], y), append(h.Dealt[b], x)
	if h.Type == typeNormal {
		h.Silent = false
		for q := range places {
			h.Silent = h.Silent || h.clubQueens(q) == copies
		}
	}
	if h.valid() != nil || fmt.Sprintf("%+v", h.knowFor(me)) != fmt.Sprintf("%+v", g.knowFor(me)) {
		return nil, false
	}
	return h, true
}

// The secrecy test over whole evenings of every kind: a seat's view names no card it never saw; it does not
// change when two other hands swap cards unseen, also when that changes who is Re (a hidden party) or makes a
// silent wedding; the tablet's choice does not change either.
func TestSecrecy(t *testing.T) {
	r := rand.New(rand.NewPCG(22, 22))
	checks, swaps, parties, silent, thinks := 0, 0, 0, 0, 0
	for _, opts := range []string{`"poverty":true`, `"second":true`, `"noNines":true,"poverty":true`,
		`"deals":24,"duty":true`} {
		for _, mode := range []string{"linked", "tablet"} {
			for seed := range uint64(3) {
				g := mk(t, `{"mode":"`+mode+`","level":2,`+opts+`}`, seed+40)
				for i := 0; i < 400 && !g.Over; i++ {
					for seat := range g.Seats() {
						me := place(seat)
						before, _ := json.Marshal(g.ViewFor(seat))
						if l := cards.Leaks(before, g.hiddenFrom(me)); len(l) > 0 {
							t.Fatalf("seat %d sees hidden %v in step %s", seat, l, g.Step)
						}
						for range 6 {
							h, ok := g.swapHidden(me, r)
							if !ok {
								continue
							}
							after, _ := json.Marshal(h.ViewFor(seat))
							if string(before) != string(after) {
								t.Fatalf("seat %d's view changes with the hidden cards:\n%s\n%s", seat, before, after)
							}
							swaps++
							for q := range places {
								if h.Step == stepPlay && h.re(q) != g.re(q) {
									parties++
									break
								}
							}
							if h.Silent != g.Silent {
								silent++
							}
						}
						checks++
					}
					if p := g.turn(); p >= 0 && !g.person(p) || i%3 == 0 && g.turn() >= 0 {
						p := g.turn()
						if h, ok := g.swapHidden(p, r); ok {
							lv := 2 + i%7/6 // level 3 at one step in seven: it is slow
							a := decide(g.knowFor(p), lv, kit.Rand(uint64(i), 1), nil)
							b := decide(h.knowFor(p), lv, kit.Rand(uint64(i), 1), nil)
							if actionJSON(a) != actionJSON(b) {
								t.Fatalf("the tablet's choice in step %s changes with the hidden cards: %s, %s",
									g.Step, actionJSON(a), actionJSON(b))
							}
							thinks++
						}
					}
					step(t, g, r, [places]int{1, 1, 1, 1})
				}
			}
		}
	}
	t.Logf("%d views, %d swaps, %d of them change a hidden party, %d a silent wedding, %d choices", checks, swaps,
		parties, silent, thinks)
	if checks < 3000 || swaps < 3000 || parties < 300 || silent < 5 || thinks < 500 {
		t.Fatal("too few checks")
	}
}

// Two tablets: each seat sees its own hand; seat 1 plays place 2, across the table; no seat acts for another.
func TestLinked(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 30)
	v0, v1 := viewOf(t, g, 0), viewOf(t, g, 1)
	if !slices.Equal(v0.Hand, sortHand(g.Kind, g.Hands[0])) || !slices.Equal(v1.Hand, sortHand(g.Kind, g.Hands[2])) {
		t.Fatal("the hands")
	}
	if v0.Players[2].Tablet || !v0.Players[1].Tablet || v1.Players[2].Tablet || !v1.Players[3].Tablet {
		t.Fatal("who is a tablet")
	}
	if !v0.MyTurn || v1.MyTurn {
		t.Fatal("whose turn")
	}
	act(t, g, 0, `{"healthy":true}`)
	if g.Think() == nil {
		t.Fatal("the tablet at place 1")
	}
	do(t, g, 1, `{"healthy":true}`)
	if g.Think() != nil {
		t.Fatal("the tablet plays a person")
	}
	act(t, g, 1, `{"healthy":true}`)
	do(t, g, 3, `{"healthy":true}`)
	playOut(t, g)
	act(t, g, 0, `{"next":true}`)
	if g.Step != stepCount {
		t.Fatal("one Next dealt again")
	}
	refused(t, g, 0, `{"play":"AS"}`, "wait")
	act(t, g, 1, `{"next":true}`)
	if g.Step != stepHealth || len(g.List) != 1 || g.Dealer != 0 {
		t.Fatal("the next game")
	}
}

func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":2,"poverty":true}`, 23)
	g.rnd = kit.Rand(23, 1) // a linked game deals from the secure source: this one is seeded, so each run is the same
	g.start()
	r := rand.New(rand.NewPCG(23, 23))
	playDeal(t, g, r, [places]int{1, 1, 1, 1})
	step(t, g, r, [places]int{1, 1, 1, 1})
	step(t, g, r, [places]int{1, 1, 1, 1})
	for len(g.Tricks) < 3 || g.Type != typeNormal {
		if g.Step == stepCount {
			step(t, g, r, [places]int{1, 1, 1, 1})
			step(t, g, r, [places]int{1, 1, 1, 1})
			continue
		}
		step(t, g, r, [places]int{1, 1, 1, 1})
	}
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	hands := func() []any { return m["hands"].([]any) }
	bad := []func(){
		func() { h := hands(); h[0].([]any)[0] = h[1].([]any)[0] },              // a card three times or out of place
		func() { h := hands(); h[0] = h[0].([]any)[1:] },                        // a card missing
		func() { h := hands(); h[0] = append(h[0].([]any), h[0].([]any)[0]) },   // a card too many
		func() { hands()[0].([]any)[0] = "ZZ" },                                 // no card
		func() { hands()[0].([]any)[0] = 7 },                                    // a number for a card
		func() { d := m["dealt"].([]any); d[0].([]any)[0] = d[0].([]any)[1] },   // three copies dealt
		func() { d := m["dealt"].([]any); d[0], d[1] = d[1], d[0] },             // hands not as dealt
		func() { t0 := m["tricks"].([]any)[0].(map[string]any); t0["win"] = 9 }, // a taker out of range
		func() { t0 := m["tricks"].([]any)[0].(map[string]any); t0["win"] = (int(t0["win"].(float64)) + 1) % 4 },
		func() { t0 := m["tricks"].([]any)[0].(map[string]any); t0["lead"] = -1 },       // a leader out of range
		func() { t0 := m["tricks"].([]any)[0].(map[string]any); t0["cards"] = []any{} }, // an empty trick
		func() { m["tricks"] = append(m["tricks"].([]any), make([]any, 20)...) },
		func() { m["over"] = true },
		func() { m["step"] = "count" },
		func() { m["step"] = "deal" },
		func() { m["step"] = 3 },
		func() { m["turn"] = 5 },
		func() { m["turn"] = (int(m["turn"].(float64)) + 1) % 4 },
		func() { m["leader"] = 3.5 },
		func() { m["dealer"] = (int(m["dealer"].(float64)) + 1) % 4 }, // another dealer than the list had
		func() { m["type"] = "solo" },
		func() { m["type"] = "wedding" },
		func() { m["kind"] = "trumps" },
		func() { m["kind"] = "queens" },
		func() { m["solo"] = 2 },
		func() { m["silent"] = !m["silent"].(bool) },
		func() { m["holder"] = 1 },
		func() { m["partner"] = 1 },
		func() { m["poor"] = 1 },
		func() { m["ann"] = []int{6, 0} },
		func() { m["ann"] = []int{2, 0} }, // no one said it
		func() { m["says"] = []int{5, 5, 5, 5} },
		func() { m["late"] = []bool{true, false} },
		func() { m["res"] = []int{2, 1, 1, 1} },
		func() { m["res"] = []int{3, 1, 1, 1} },
		func() { m["said"] = 2 },
		func() { m["qs"] = []any{map[string]any{"p": 0, "ask": "name"}} },
		func() { m["asked"] = 1 },
		func() { m["redeals"] = -1 },
		func() { m["redeals"] = 1 << 40 },
		func() { m["ready"] = []bool{true, false} },
		func() { m["done"] = []bool{true, false, false, false} },
		func() { m["forced"] = true },
		func() { m["duty"] = true },
		func() { m["level"] = 9 },
		func() { m["mode"] = "same" },
		func() { m["set"] = map[string]any{"deals": 1_000_000} },
		func() { m["set"] = map[string]any{"deals": 8, "duty": true} },
		func() { m["set"] = map[string]any{"deals": 8, "noNines": true} },
		func() { m["extra"] = 1 },
		func() { m["trick"] = []string{"AS", "KS", "QS", "JS"} },
		func() { m["gave"] = []string{"AS", "KS", "QS"} },
		func() { m["back"] = []string{"AS"} },
		func() { m["list"] = []any{} },
		func() { m["list"] = make([]any, 40) },
		func() { m["list"] = append(m["list"].([]any), m["list"].([]any)[0]) },
		func() {
			l := m["list"].([]any)[0].(map[string]any)
			l["score"] = []int{1_000_000_000, 0, 0, -1_000_000_000}
		},
		func() { l := m["list"].([]any)[0].(map[string]any); l["pts"] = []int{120, 121} },
		func() { l := m["list"].([]any)[0].(map[string]any); l["type"] = "solo" },
	}
	for i, f := range bad {
		_ = json.Unmarshal(good, &m)
		f()
		b, _ := json.Marshal(m)
		if _, err := load(b); err == nil {
			t.Errorf("bad save %d loaded: %.300s", i, b)
		}
	}
	for _, b := range []string{``, `[]`, `null`, `{}`, `{"hands":"` + strings.Repeat("x", 1<<21) + `"}`,
		`{"tricks":[` + strings.Repeat(`{"lead":0,"cards":["AS","KS","QS","JS"],"win":0},`, 30) + `{}]}`,
		`{"list":[` + strings.Repeat(`{},`, 100) + `{}]}`} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("bad save loaded: %.80s", b)
		}
	}
	// Random bytes and random cuts never load as a game that is not valid, nor crash.
	rr := rand.New(rand.NewPCG(24, 24))
	for range 400 {
		b := []byte(string(good))
		switch rr.IntN(3) {
		case 0:
			b = b[:rr.IntN(len(b))]
		case 1:
			b[rr.IntN(len(b))] = byte(rr.IntN(256))
		default:
			i, j := rr.IntN(len(b)), rr.IntN(len(b))
			b[i], b[j] = b[j], b[i]
		}
		if h, err := load(b); err == nil {
			if err := h.(*state).valid(); err != nil {
				t.Fatalf("a save loaded that is not valid: %v", err)
			}
		}
	}
	// A pack with three copies of a card: the deal and the hands hold a queen of clubs three times.
	q := mk(t, `{"mode":"tablet","level":1}`, 25)
	x, y := slices.Index(q.Hands[1], queenClubs), -1
	for p := range places {
		if p != 1 && !cards.Has(q.Hands[p], queenClubs) {
			y = p
		}
	}
	if x < 0 {
		q.Hands[1][0], q.Dealt[1][0] = queenClubs, queenClubs
	} else {
		q.Hands[y][0], q.Dealt[y][0] = queenClubs, queenClubs
	}
	if b, _ := q.Save(); func() bool { _, err := load(b); return err == nil }() {
		t.Error("a pack with three queens of clubs loaded")
	}
	// A count whose list line does not fit its deal.
	q = mk(t, `{"mode":"tablet","level":1}`, 25)
	playDeal(t, q, r, [places]int{1, 1, 1, 1})
	q.List[0].Score[0]++
	q.List[0].Score[1]--
	if b, _ := q.Save(); func() bool { _, err := load(b); return err == nil }() {
		t.Error("a list score that is not the deal's")
	}
}

// A compulsory solo after two reservations, saved at its count, loads: the questions of the reservations are
// those from before the game, when the soloist still owed the solo (a linked game of a run once refused it).
func TestDutySoloCountLoads(t *testing.T) {
	b, err := os.ReadFile("testdata/duty-solo-count.json")
	if err != nil {
		t.Fatal(err)
	}
	x, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	g := x.(*state)
	if g.Step != stepCount || g.Type != typeSolo || !g.Duty || len(g.Qs) != 2 || g.Qs[0].Ask != askDuty {
		t.Fatalf("the save: step %s type %s duty %v questions %v", g.Step, g.Type, g.Duty, g.Qs)
	}
}

func TestSavedGamesLoad(t *testing.T) {
	r := rand.New(rand.NewPCG(26, 26))
	for _, opts := range []string{`{"mode":"tablet","level":1,"poverty":true,"second":true}`,
		`{"mode":"linked","level":2,"deals":24,"duty":true}`, `{"mode":"tablet","level":1,"noNines":true,"poverty":true}`} {
		g := mk(t, opts, 26)
		for i := 0; i < 2000 && !g.Over; i++ {
			b, _ := g.Save()
			if _, err := load(b); err != nil {
				t.Fatalf("step %s: %v\n%s", g.Step, err, b)
			}
			step(t, g, r, [places]int{1, 1, 1, 1})
		}
		b, _ := g.Save()
		if _, err := load(b); err != nil || !g.Over {
			t.Fatalf("the end: %v", err)
		}
	}
}

func TestCheckView(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":2}`, 27)
	v := viewOf(t, g, 1)
	for i, f := range []func(*view){
		func(v *view) { v.Step = "x" },
		func(v *view) { v.Players[2].Total = 2_000_000 },
		func(v *view) { v.Players[2].Party = "Both" },
		func(v *view) { v.Players[2].Role = "king" },
		func(v *view) { v.Players[1].Cards = 16 }, // the taker holds 15 for a moment
		func(v *view) { v.Playable = []int{40} },
		func(v *view) { v.Trick[1] = "ZZ" },
		func(v *view) { v.Back = parse("AS KS QS JS") },
		func(v *view) { v.Hand = parse("AS AS AS") },
		func(v *view) { v.Lead = 4 },
		func(v *view) { v.Ann = [2]int{6, 0} },
		func(v *view) { v.SayLevel = 7 },
		func(v *view) { v.Ask = "wedding?" },
		func(v *view) { v.Kind = "trumps" },
		func(v *view) { v.Status = strings.Repeat("x", 400) },
		func(v *view) { v.GameName = strings.Repeat("x", 400) },
		func(v *view) { v.List = make([]viewRow, 40) },
		func(v *view) { v.Count = &viewCount{Lines: make([]string, 50)} },
		func(v *view) { v.Deal = 0 },
		func(v *view) { v.Deals = 9 },
	} {
		w := v
		f(&w)
		b, _ := json.Marshal(w)
		if CheckView(b) == nil {
			t.Fatalf("bad view %d passed: %.300s", i, b)
		}
	}
	if CheckView([]byte(`{"phase":"play","bogus":1}`)) == nil {
		t.Fatal("unknown fields")
	}
}
