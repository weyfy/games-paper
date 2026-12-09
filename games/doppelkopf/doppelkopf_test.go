package doppelkopf

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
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

// swapHidden swaps one card between two hands other than me's, as if they had been dealt so. It keeps the swap
// only when the open facts allow it: the game stays valid, each place that announced stays in its party, and the
// cards place me knows by the wedding or by poverty stay in their hands. It never reads me's knowledge: the test
// compares that before and after.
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
	if h.valid() != nil {
		return nil, false
	}
	for q := range places {
		if g.Says[q] > 0 && h.re(q) != g.re(q) || !cards.HasAll(h.Hands[q], g.openCards(me, q)) {
			return nil, false
		}
	}
	return h, true
}

// openCards: the cards place me knows from the table to be in q's hand: the wedding's queens of clubs, and in a
// poverty game the cards the poor player and the taker passed each other, as far as they are not played.
func (g *state) openCards(me, q int) []cards.Card {
	poverty := g.Type == typePoverty && g.Step == stepPlay && len(g.Back) == 3
	switch {
	case q == me:
		return nil
	case g.Type == typeWedding && q == g.Holder:
		return unplayed(g, q, []cards.Card{queenClubs, queenClubs})
	case poverty && me == g.Taker && q == g.Poor:
		return unplayed(g, q, g.Back)
	case poverty && me == g.Poor && q == g.Taker:
		return unplayed(g, q, minus(g.Gave, g.Back))
	}
	return nil
}

// blindKind: the kind of game as the blind-seat tally counts it for place me.
func (g *state) blindKind(me int) string {
	switch {
	case g.Type == typePoverty && me == g.Poor:
		return "poverty as poor"
	case g.Type == typePoverty && me == g.Taker:
		return "poverty as taker"
	case g.Type == typePoverty:
		return "poverty as other"
	case g.Type == typeNormal && g.Silent:
		return "silent wedding"
	case g.Type == "":
		return "before the game"
	}
	return g.Type
}

// knowDiff names the first part of two knowledges that differs, "" when they are the same.
func knowDiff(a, b know) string {
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	for i := range va.NumField() {
		x, y := fmt.Sprintf("%+v", va.Field(i)), fmt.Sprintf("%+v", vb.Field(i))
		if x != y {
			return fmt.Sprintf("%s: %s; after the swap %s", va.Type().Field(i).Name, x, y)
		}
	}
	return ""
}

// blind: the blind-seat checks and their tally per kind of game (blindKind).
type blind struct {
	r                               *rand.Rand
	swaps, parties, silent, choices int
	kinds                           map[string]int
}

// check swaps unseen cards for place me up to n times. Each swap the open facts allow must leave me's knowledge
// the same; with choice (me is to act), the first one must also leave its choice at each level the same. It
// returns the swaps it kept.
func (b *blind) check(t *testing.T, g *state, me, n int, choice bool) []*state {
	t.Helper()
	kind, before := g.blindKind(me), g.knowFor(me)
	kept := []*state{}
	for range n {
		h, ok := g.swapHidden(me, b.r)
		if !ok {
			continue
		}
		kept = append(kept, h)
		if d := knowDiff(before, h.knowFor(me)); d != "" {
			t.Fatalf("place %d (%s, step %s) learns from cards it never saw: its %s", me, kind, g.Step, d)
		}
		b.swaps++
		b.kinds[kind]++
		for q := range places {
			if h.Step == stepPlay && h.re(q) != g.re(q) {
				b.parties++
				break
			}
		}
		if h.Silent != g.Silent {
			b.silent++
		}
		if !choice {
			continue
		}
		choice = false // one swap per position: level 3 is slow
		b.choices++
		for lv := 1; lv <= levels; lv++ {
			seed := uint64(b.choices)
			x := decide(g.knowFor(me), lv, kit.Rand(seed, uint64(lv)), nil)
			y := decide(h.knowFor(me), lv, kit.Rand(seed, uint64(lv)), nil)
			if actionJSON(x) != actionJSON(y) {
				t.Fatalf("place %d (%s, step %s): the level %d choice changes with cards it never saw: %s, %s", me,
					kind, g.Step, lv, actionJSON(x), actionJSON(y))
			}
		}
	}
	return kept
}

// dealPoor deals the hands anew so that one place, at random, holds three trumps at most and may name poverty.
func dealPoor(t *testing.T, g *state, r *rand.Rand) {
	t.Helper()
	pack := fullPack(g.Set.NoNines)
	cards.Shuffle(pack, r)
	n, q := g.Set.handSize(), r.IntN(places)
	var hands [places][]cards.Card
	rest := []cards.Card{}
	want := r.IntN(4)
	for _, c := range pack {
		if tr := isTrump(kindNormal, c); len(hands[q]) < n && (tr && want > 0 || !tr && len(hands[q]) < n-want) {
			hands[q] = append(hands[q], c)
			if tr {
				want--
			}
			continue
		}
		rest = append(rest, c)
	}
	for p := range places {
		if p != q {
			hands[p], rest = rest[:n], rest[n:]
		}
	}
	dealHands(t, g, hands)
}

// blindEvenings: steered tablet evenings with poverty, one deal in two made poor (dealPoor), so that poverty
// comes up in number; at each turn in the play the place to act gets the blind-seat check, at one in four with
// its choice.
func blindEvenings(t *testing.T, b *blind, opts string, games int) {
	t.Helper()
	g := mk(t, opts, 61)
	for range games {
		if b.r.IntN(2) == 0 {
			dealPoor(t, g, b.r)
		}
		for i := 0; g.Step != stepPlay; i++ {
			if i > 200 {
				t.Fatal("no game")
			}
			if p := g.turn(); g.Step == stepName && g.canPoor(p) && doErr(g, p, `{"poverty":true}`) == nil {
				continue
			}
			steer(t, g, b.r)
		}
		for g.Step == stepPlay {
			p := g.turn()
			b.check(t, g, p, 3, b.r.IntN(4) == 0)
			do(t, g, p, actionJSON(decide(g.knowFor(p), 1, b.r, nil)))
		}
		if g.Over {
			g = mk(t, opts, uint64(b.r.IntN(1000)))
			continue
		}
		act(t, g, 0, `{"next":true}`)
	}
}

// The secrecy test over whole evenings of every kind: a seat's view names no card it never saw. Unseen cards
// swapped between two other hands, as far as the open facts allow (swapHidden), change neither a seat's view nor
// a place's knowledge nor the tablet's choice at any level, also when the swap changes who is Re (a hidden party)
// or makes a silent wedding. Steered evenings bring poverty in number, from each of its three places.
func TestSecrecy(t *testing.T) {
	r := rand.New(rand.NewPCG(22, 22))
	b := &blind{r: r, kinds: map[string]int{}}
	views := 0
	for _, opts := range []string{`"poverty":true`, `"second":true`, `"noNines":true,"poverty":true`,
		`"deals":24,"duty":true`} {
		for _, mode := range []string{"linked", "tablet"} {
			for seed := range uint64(3) {
				g := mk(t, `{"mode":"`+mode+`","level":2,`+opts+`}`, seed+40)
				for i := 0; i < 400 && !g.Over; i++ {
					for seat := range g.Seats() {
						me := place(seat)
						before, _ := json.Marshal(g.ViewFor(seat))
						// the line of options names "Second ten of hearts": fixed words, no card of a hand
						open := before
						if r := g.Set.rules(); r != "" {
							open = bytes.ReplaceAll(before, []byte(r), nil)
						}
						if l := cards.Leaks(open, g.hiddenFrom(me)); len(l) > 0 {
							t.Fatalf("seat %d sees hidden %v in step %s", seat, l, g.Step)
						}
						for _, h := range b.check(t, g, me, 6, false) {
							after, _ := json.Marshal(h.ViewFor(seat))
							if string(before) != string(after) {
								t.Fatalf("seat %d's view changes with the hidden cards:\n%s\n%s", seat, before, after)
							}
						}
						views++
					}
					if p := g.turn(); p >= 0 && (!g.person(p) || i%3 == 0) {
						b.check(t, g, p, 3, true)
					}
					step(t, g, r, [places]int{1, 1, 1, 1})
				}
			}
		}
	}
	b.r = rand.New(rand.NewPCG(23, 23)) // the linked games above vary from run to run; these do not
	for _, opts := range []string{`{"mode":"tablet","level":1,"poverty":true,"deals":24}`,
		`{"mode":"tablet","level":1,"noNines":true,"poverty":true,"second":true,"deals":24,"duty":true}`} {
		blindEvenings(t, b, opts, 90)
	}
	t.Logf("%d views, %d swaps, %d of them change a hidden party, %d a silent wedding, %d choices at %d levels; "+
		"swaps by kind %v", views, b.swaps, b.parties, b.silent, b.choices, levels, b.kinds)
	floors := map[string]int{typeNormal: 9000, typeWedding: 2500, "silent wedding": 60, typeSolo: 2000,
		"poverty as other": 300, "poverty as poor": 250, "poverty as taker": 150}
	for k, n := range floors {
		if b.kinds[k] < n {
			t.Errorf("too few swaps in %s: %d, at least %d", k, b.kinds[k], n)
		}
	}
	if views < 3000 || b.parties < 300 || b.silent < 5 || b.choices < 500 {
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
	calls := 0 // saves whose announcements are said again on load
	for _, opts := range []string{`{"mode":"tablet","level":1,"poverty":true,"second":true}`,
		`{"mode":"linked","level":2,"deals":24,"duty":true}`, `{"mode":"tablet","level":1,"noNines":true,"poverty":true}`} {
		g := mk(t, opts, 26)
		for i := 0; i < 2000 && !g.Over; i++ {
			b, _ := g.Save()
			if _, err := load(b); err != nil {
				t.Fatalf("step %s: %v\n%s", g.Step, err, b)
			}
			if len(g.Calls) > 0 {
				calls++
			}
			step(t, g, r, [places]int{1, 1, 1, 1})
		}
		b, _ := g.Save()
		if _, err := load(b); err != nil || !g.Over {
			t.Fatalf("the end: %v", err)
		}
	}
	if calls < 100 {
		t.Fatalf("%d saves with announcements", calls)
	}
}

// edited: g's save with f applied to its fields.
func edited(t *testing.T, g *state, f func(m map[string]any)) []byte {
	t.Helper()
	b, _ := g.Save()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	f(m)
	b, _ = json.Marshal(m)
	return b
}

// An announcement is said again on load where the save says it was made: one made too late, or a late reply
// whose flag is cleared, does not load, as the live game refuses both.
func TestSavedAnnouncements(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1}`, 74)
	healthy(t, g)
	do(t, g, 0, `{"say":1}`)
	playAny(t, g, 8) // two tricks: 10 cards each
	q := 1
	for g.party(q) == g.party(0) {
		q++
	}
	do(t, g, q, `{"say":1}`)
	if !g.Late[g.party(q)] || len(g.Calls) != 2 || g.Calls[1] != (call{P: q, K: 1, At: 8}) {
		t.Fatalf("the late reply: late %v, calls %v", g.Late, g.Calls)
	}
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	// the late flag cleared: the party could say more
	if _, err := load(edited(t, g, func(m map[string]any) { m["late"] = []bool{false, false} })); err == nil {
		t.Error("a cleared late flag loads")
	}
	// black at three cards, with and without its call
	for len(g.Hands[0]) > 3 {
		playAny(t, g, 1)
	}
	if _, err := g.sayCheck(0, 5); err == nil {
		t.Fatal("the live game allows black at three cards")
	}
	at := float64(len(g.Tricks)*places + len(g.Trick))
	black := func(m map[string]any) {
		ann, says := m["ann"].([]any), m["says"].([]any)
		ann[g.party(0)], says[0] = 5, 5
	}
	for name, f := range map[string]func(m map[string]any){
		"black at three cards": func(m map[string]any) {
			black(m)
			m["calls"] = append(m["calls"].([]any), map[string]any{"p": 0, "k": 5, "at": at})
		},
		"black without its call": black,
		"a call out of order": func(m map[string]any) {
			c := m["calls"].([]any)
			c[0], c[1] = c[1], c[0]
		},
		"a call twice":         func(m map[string]any) { m["calls"] = append(m["calls"].([]any), m["calls"].([]any)[1]) },
		"a call of no place":   func(m map[string]any) { m["calls"].([]any)[0].(map[string]any)["p"] = 7 },
		"a call missing":       func(m map[string]any) { m["calls"] = m["calls"].([]any)[1:] },
		"a call made earlier":  func(m map[string]any) { m["calls"].([]any)[1].(map[string]any)["at"] = 0 },
		"a call in the future": func(m map[string]any) { m["calls"].([]any)[1].(map[string]any)["at"] = 200 },
	} {
		if _, err := load(edited(t, g, f)); err == nil {
			t.Errorf("%s loads", name)
		}
	}
}

// A save that 0.7.3 wrote (no calls; three games on the list, Re and Kontra said in the fourth) loads with its
// list; its announcements pass by the checks of 0.7.3, and from the next game on each one is kept.
func TestSave073(t *testing.T) {
	b, err := os.ReadFile("testdata/save-0.7.3.json")
	if err != nil {
		t.Fatal(err)
	}
	x, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	g := x.(*state)
	if len(g.List) != 3 || g.Calls != nil || g.Ann != [2]int{1, 1} {
		t.Fatalf("list %d, calls %v, ann %v", len(g.List), g.Calls, g.Ann)
	}
	playOut(t, g)
	act(t, g, 0, `{"next":true}`)
	if len(g.List) != 4 || g.Calls == nil {
		t.Fatalf("the next game: list %d, calls %v", len(g.List), g.Calls)
	}
	healthy(t, g)
	do(t, g, 1, `{"say":1}`)
	if len(g.Calls) != 1 {
		t.Fatal(g.Calls)
	}
	b, _ = g.Save()
	if _, err := load(b); err != nil {
		t.Fatal(err)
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

// Both seats read the options picked for the evening: the view names them in one line from the first health
// step on, also on the tablet alone; with none picked the line is empty. The invite card says the same.
func TestRulesLine(t *testing.T) {
	for _, c := range []struct{ opts, want string }{
		{`{"mode":"linked","level":2,"poverty":true,"second":true}`, "Rules on: Poverty · Second ten of hearts"},
		{`{"mode":"linked","level":2,"deals":24,"duty":true,"noNines":true,"poverty":true,"second":true}`,
			"Rules on: Compulsory solos · Without nines · Poverty · Second ten of hearts"},
		{`{"mode":"linked","level":2}`, ""},
		{`{"mode":"tablet","level":1,"noNines":true}`, "Rules on: Without nines"},
	} {
		g := mk(t, c.opts, 5)
		if g.Step != stepHealth || len(g.List) != 0 {
			t.Fatalf("%s: step %s", c.opts, g.Step)
		}
		for s := range g.Seats() {
			if v := viewOf(t, g, s); v.Rules != c.want {
				t.Fatalf("%s seat %d: rules %q, want %q", c.opts, s, v.Rules, c.want)
			}
		}
		if g.Mode == cards.Linked {
			if v := viewOf(t, g, 1); v.Rules != c.want || v.Step != stepHealth {
				t.Fatalf("%s seat 1 at %s: rules %q", c.opts, v.Step, v.Rules)
			}
		}
		if n := HomeRules(json.RawMessage(c.opts)); n != c.want {
			t.Fatalf("%s: the invite's line %q, want %q", c.opts, n, c.want)
		}
	}
	g := mk(t, `{"mode":"linked","level":2,"poverty":true,"second":true}`, 5)
	v := viewOf(t, g, 1)
	v.Rules = "Rules on: Poverty"
	if b, _ := json.Marshal(v); CheckView(b) == nil {
		t.Fatal("CheckView takes a line that does not match the options")
	}
}
