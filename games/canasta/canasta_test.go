package canasta

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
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
	if err := doErr(g, seat, a); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

// refused: seat's action is refused with want and changes nothing.
func refused(t *testing.T, g *state, seat int, a, want string) {
	t.Helper()
	before, _ := g.Save()
	err := doErr(g, seat, a)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("seat %d %.120s: got %v, want an error with %q", seat, a, err, want)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%.80s changed the game although it was refused", a)
	}
}

// doErr: seat acts, a person through ActFor, the tablet's seat straight on the game (tests steer it).
func doErr(g *state, seat int, a string) error {
	if g.person(seat) {
		return g.ActFor(seat, json.RawMessage(a))
	}
	var x action
	if err := kit.Decode(json.RawMessage(a), &x); err != nil {
		return err
	}
	if g.Over || g.Step == stepCount || g.Turn != seat {
		return kit.Errorf("wait for your turn")
	}
	if err := g.apply(seat, x); err != nil {
		return err
	}
	g.Moves++
	return nil
}

func actionJSON(a action) string {
	b, err := json.Marshal(a)
	if err != nil {
		panic(err)
	}
	// Drop the empty fields, so the action names one thing.
	var m map[string]any
	json.Unmarshal(b, &m)
	for k, v := range m {
		switch x := v.(type) {
		case bool:
			if !x {
				delete(m, k)
			}
		case string:
			if x == "" {
				delete(m, k)
			}
		case nil:
			delete(m, k)
		}
	}
	b, _ = json.Marshal(m)
	return string(b)
}

// cs parses cards: "KS KH JK".
func cs(s string) []card {
	out := []card{}
	for _, f := range strings.Fields(s) {
		var c card
		if err := c.UnmarshalJSON([]byte(`"` + f + `"`)); err != nil {
			panic(f)
		}
		out = append(out, c)
	}
	return out
}

// ms parses melds: "K:KS KH KD|7:7S 7H 2C".
func ms(s string) []meld {
	out := []meld{}
	for _, part := range strings.Split(s, "|") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		kv := strings.SplitN(part, ":", 2)
		k, ok := parseKind(strings.TrimSpace(kv[0]))
		if !ok {
			panic(part)
		}
		out = append(out, meld{K: k, Cards: cs(kv[1])})
	}
	sortMelds(out)
	return out
}

// setup: a position for a rule case. The cards not named go to the stock, with stockTop on its top (the
// last one drawn first); stock, when set, keeps only that many of them.
type setup struct {
	hands    [2]string
	melds    [2]string
	red      [2]string
	pile     string // bottom to top
	stockTop string // drawn first: its last card is the top
	stock    int    // 0: all the rest; n > 0: n of them; -1: none (see build)
	score    [2]int // the game score before this hand
	turn     int
	step     string // "" draw
	down     [2]bool
	took     bool
	now      bool // the player on turn laid its melds this turn (it was not down before)
	mode     string
}

func build(t *testing.T, s setup) *state {
	t.Helper()
	mode := s.mode
	if mode == "" {
		mode = cards.Linked
	}
	g := &state{Match: cards.Match{Mode: mode, Level: 2}, Goal: 5000, rnd: kit.Rand(1, 1)}
	g.List = scoreRows(s.score)
	g.Dealer = 1 - len(g.List)%2
	for p := range 2 {
		g.Hands[p] = cs(s.hands[p])
		sortHand(g.Hands[p])
		g.Melds[p] = ms(s.melds[p])
		g.Red[p] = cs(s.red[p])
	}
	g.Pile = cs(s.pile)
	top := cs(s.stockTop)
	used := tally(g.Hands[0], g.Hands[1], meldCards(g.Melds[0]), meldCards(g.Melds[1]), g.Red[0], g.Red[1], g.Pile, top)
	var rest []card
	all := tally(pack())
	for c := range card(faces) {
		if used[c] > all[c] {
			t.Fatalf("setup uses %v %d times", c, used[c])
		}
		for range all[c] - used[c] {
			rest = append(rest, c)
		}
	}
	// A short or empty stock: the cards beyond it go to the hand (red threes: the laid-out threes) of the
	// side not on turn.
	if s.stock != 0 {
		keep := max(s.stock, 0)
		o := 1 - s.turn
		for _, c := range rest[:len(rest)-keep] {
			if c.red3() {
				g.Red[o] = append(g.Red[o], c)
			} else {
				g.Hands[o] = append(g.Hands[o], c)
			}
		}
		sortHand(g.Hands[o])
		rest = rest[len(rest)-keep:]
	}
	g.Stock = append(append([]card{}, rest...), top...)
	g.Turn, g.Step, g.Down, g.Took, g.Got = s.turn, s.step, s.down, s.took, []card{}
	if g.Step == "" {
		g.Step = stepDraw
	}
	// A side with melds melded on an earlier turn, unless the setup says the player on turn melded now.
	for p := range 2 {
		if g.Step == stepDraw || p != g.Turn || !s.now {
			g.Down[p] = len(g.Melds[p]) > 0
		}
	}
	if err := g.valid(); err != nil {
		t.Fatalf("the setup is no legal position: %v", err)
	}
	return g
}

// scoreRows: rows of the list that give the scores (stock ends, cards melded or left).
func scoreRows(sc [2]int) []row {
	rows := []row{}
	left := sc
	for left != [2]int{} {
		r := row{Out: -1, End: endStock}
		for p := range 2 {
			x := max(-1500, min(1500, left[p]))
			if x >= 0 {
				r.T[p].Melded = x
			} else {
				r.T[p].Left = -x
			}
			r.T[p].Total = x
			left[p] -= x
		}
		rows = append(rows, r)
	}
	return rows
}

// roundTrip: the save loads and saves the same.
func roundTrip(t *testing.T, g *state) {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := load(b)
	if err != nil {
		t.Fatalf("the save does not load: %v (%v)\n%s", err, g.valid(), b)
	}
	c, _ := h.Save()
	if string(c) != string(b) {
		t.Fatal("the save changed on a load")
	}
}

// playGame: the tablet at the levels lv plays both seats until the game ends or f says stop; f sees each
// position before an action.
func playGame(t *testing.T, g *state, r *rand.Rand, lv [2]int, f func(g *state) bool) {
	t.Helper()
	for steps := 0; !g.Over; steps++ {
		if steps > 200_000 {
			t.Fatal("the game does not end")
		}
		if f != nil && !f(g) {
			return
		}
		if g.Step == stepCount {
			act(t, g, 0, `{"next":true}`)
			if g.Mode == cards.Linked && g.Step == stepCount {
				act(t, g, 1, `{"next":true}`)
			}
			continue
		}
		p := g.Turn
		a := decide(g.knowFor(p), lv[p], r, nil)
		if err := doErr(g, p, actionJSON(a)); err != nil {
			b, _ := g.Save()
			t.Fatalf("level %d at seat %d: %s refused: %v\n%s", lv[p], p, actionJSON(a), err, b)
		}
	}
}

// The fuzz: the tablet's every action at each level over many games is allowed, every position it reaches is a
// valid save, and every phase comes up: each kind of take, going out and concealed, the stock's end, hands
// small and large.
func TestTabletLegal(t *testing.T) {
	games := 150
	if testing.Short() {
		games = 30
	}
	if n, err := strconv.Atoi(os.Getenv("CANASTA_FUZZ")); err == nil {
		games = n
	}
	seen := map[string]int{}
	sizes := map[int]int{}
	r := rand.New(rand.NewPCG(41, 41))
	for i := range games {
		g := mk(t, `{"mode":"tablet","level":1,"goal":1500}`, uint64(i))
		if i%3 == 1 {
			g.Mode = cards.Linked // the deal stays seeded, so the run repeats
		}
		lv := [2]int{1 + r.IntN(3), 1 + r.IntN(3)}
		playGame(t, g, r, lv, func(g *state) bool {
			if g.Step != stepCount {
				sizes[len(g.Hands[g.Turn])/10*10]++
				seen["step "+g.Step]++
				if g.frozen() {
					seen["frozen"]++
				}
				if len(g.Stock) == 0 {
					seen["stock empty"]++
				}
			}
			if r.IntN(20) == 0 {
				roundTrip(t, g)
			}
			return true
		})
		for _, row := range g.List {
			seen["end "+row.End]++
		}
	}
	t.Logf("seen %v; hand sizes by tens %v", seen, sizes)
	for _, k := range []string{"end out", "end stock", "frozen", "step meld"} {
		if seen[k] == 0 {
			t.Errorf("no %s", k)
		}
	}
}

// hoard: a player who never melds while it can help it: draws and throws a random card, so hands grow to 40
// and more. Before each of its actions, each level's choice for this position is tried on a copy.
func hoard(t *testing.T, g *state, r *rand.Rand, sizes map[int]int) {
	t.Helper()
	p := g.Turn
	sizes[len(g.Hands[p])/10*10]++
	b, _ := g.Save()
	for lv := 1; lv <= levels; lv++ {
		c, err := load(b)
		if err != nil {
			t.Fatal(err)
		}
		h := c.(*state)
		a := decide(h.knowFor(p), lv, r, nil)
		if err := doErr(h, p, actionJSON(a)); err != nil {
			t.Fatalf("level %d, hand of %d: %s refused: %v\n%s", lv, len(g.Hands[p]), actionJSON(a), err, b)
		}
	}
	try := []string{}
	if g.Step == stepDraw {
		try = append(try, `{"draw":true}`)
	} else {
		for k := kTwo; k <= kJoker; k++ {
			if countKind(g.Hands[p], k) > 0 {
				try = append(try, fmt.Sprintf(`{"discard":%q}`, kindName(k)))
			}
		}
		r.Shuffle(len(try), func(i, j int) { try[i], try[j] = try[j], try[i] })
	}
	for _, a := range try {
		if doErr(g, p, a) == nil {
			return
		}
	}
	act(t, g, p, actionJSON(decide(g.knowFor(p), 2, r, nil)))
}

// Hands of every size: one seat hoards, the other plays at a level; every level's choice for the hoarder's
// position is legal too.
func TestTabletLegalBigHands(t *testing.T) {
	games := 30
	if testing.Short() {
		games = 8
	}
	if n, err := strconv.Atoi(os.Getenv("CANASTA_FUZZ")); err == nil {
		games = n // a longer search by hand
	}
	sizes := map[int]int{}
	r := rand.New(rand.NewPCG(43, 43))
	for i := range games {
		g := mk(t, `{"mode":"tablet","level":1,"goal":1500}`, uint64(100+i))
		g.Mode = cards.Linked
		lv := 1 + i%3
		for hands := 0; hands < 3 && !g.Over; {
			switch {
			case g.Step == stepCount:
				act(t, g, 0, `{"next":true}`)
				act(t, g, 1, `{"next":true}`)
				hands++
			case g.Turn == 1:
				hoard(t, g, r, sizes)
			default:
				a := decide(g.knowFor(0), lv, r, nil)
				if err := doErr(g, 0, actionJSON(a)); err != nil {
					b, _ := g.Save()
					t.Fatalf("level %d: %s refused: %v\n%s", lv, actionJSON(a), err, b)
				}
			}
			if r.IntN(10) == 0 {
				roundTrip(t, g)
			}
		}
	}
	t.Logf("hoarder hand sizes by tens %v", sizes)
	if sizes[40] == 0 {
		t.Error("no hand of 40 or more")
	}
}

// Hostile seats: each refused with a plain reason, the game unchanged.
func TestHostileActions(t *testing.T) {
	g := build(t, setup{hands: [2]string{"KS KH 8S 8H 8D 6S 9C", "5C 6H 7H QS QH"}, pile: "4C KD", score: [2]int{0, 0}})
	refused(t, g, 1, `{"draw":true}`, "wait for your turn")                          // the wrong turn
	refused(t, g, 2, `{"draw":true}`, "no such seat")                                // no such seat
	refused(t, g, -1, `{"draw":true}`, "no such seat")                               // no such seat
	refused(t, g, 0, `{"draw":1}`, "unknown action")                                 // a wrong type
	refused(t, g, 0, `{"draw":"yes"}`, "unknown action")                             // a wrong type
	refused(t, g, 0, `{"take":{"k":"K"}}`, "unknown action")                         // a wrong type
	refused(t, g, 0, `{"meld":[{"k":"K","n":"2"}]}`, "unknown action")               // a wrong type
	refused(t, g, 0, `{"draw":true,"discard":"6"}`, "unknown action")                // two actions at once
	refused(t, g, 0, `{}`, "unknown action")                                         // no action
	refused(t, g, 0, `{"draw":true,"seat":1}`, "unknown action")                     // a move for the other seat
	refused(t, g, 0, `{"fly":true}`, "unknown action")                               // an unknown field
	refused(t, g, 0, `[1,2]`, "unknown action")                                      // no object
	refused(t, g, 0, `{"discard":"`+strings.Repeat("K", 100_000)+`"}`, "draw first") // a huge text
	refused(t, g, 0, `{"discard":"6"}`, "draw first")                                // a discard before a draw
	refused(t, g, 0, `{"meld":[{"k":"8","n":3}]}`, "draw first")                     // a meld before a draw
	refused(t, g, 0, `{"next":true}`, "the hand is not over")
	refused(t, g, 0, `{"again":true}`, "the game is not over")
	refused(t, g, 0, `{"take":[{"k":"K","n":2}]}`, "first meld: 50 points or more")    // under the minimum
	refused(t, g, 0, `{"take":[{"k":"K","n":2,"joker":1}]}`, "not in your hand")       // a card not held
	refused(t, g, 0, `{"take":[{"k":"K","n":3},{"k":"8","n":3}]}`, "not in your hand") // a second copy of a card held once
	refused(t, g, 0, `{"take":[{"k":"K","n":-2},{"k":"8","n":3}]}`, "")                // a negative count
	refused(t, g, 0, `{"take":[{"k":"K","n":2000000000},{"k":"8","n":3}]}`, "")        // a huge count
	refused(t, g, 0, `{"take":[{"k":"Z","n":2}]}`, "")                                 // no such rank
	act(t, g, 0, `{"draw":true}`)
	refused(t, g, 0, `{"draw":true}`, "drew already")
	refused(t, g, 1, `{"discard":"5"}`, "wait for your turn") // the other seat's card
	refused(t, g, 0, `{"discard":"A"}`, "not in your hand")   // unless the draw brought one
	refused(t, g, 0, `{"discard":"Z"}`, "no such card")
	refused(t, g, 0, `{"discard":""}`, "unknown action")
	refused(t, g, 0, `{"meld":[]}`, "pick cards to meld")
	refused(t, g, 0, `{"meld":[{"k":"8","n":3}]}`, "first meld")
	refused(t, g, 0, `{"meld":[{"k":"8","n":4}]}`, "not in your hand") // a second copy
	refused(t, g, 0, `{"meld":[`+strings.Repeat(`{"k":"8","n":3},`, 40)+`{"k":"8","n":3}]}`, "")

	// A frozen take without two naturals; a black three on top; going out with one canasta.
	g = build(t, setup{hands: [2]string{"KS 2C 5S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "JK 4C KD"})
	refused(t, g, 0, `{"take":[{"k":"K","n":1,"two":1}]}`, "frozen for you")
	g = build(t, setup{hands: [2]string{"3S 3C 5S", "5C 6H 7H"}, melds: [2]string{aMeld}, pile: "4C 3S"})
	refused(t, g, 0, `{"take":[{"k":"3","n":2}]}`, "black three on top")
	refused(t, g, 0, `{"take":[]}`, "black three on top")
	g = build(t, setup{hands: [2]string{"5S 5H 5D 9S", "5C 6H 7H"}, melds: [2]string{oneCanasta}, pile: "4C", step: stepMeld})
	refused(t, g, 0, `{"meld":[{"k":"5","n":3}]}`, "going out needs two canastas")
	g = build(t, setup{hands: [2]string{"5S 5H 5D", "5C 6H 7H"}, melds: [2]string{oneCanasta}, pile: "4C", step: stepMeld})
	refused(t, g, 0, `{"meld":[{"k":"5","n":3}]}`, "going out needs two canastas")

	// After the hand: only Next; after the game: only Again.
	g = build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld})
	act(t, g, 0, `{"discard":"9"}`)
	refused(t, g, 1, `{"draw":true}`, "the hand is over: tap Next")
	refused(t, g, 0, `{"again":true}`, "the game is not over")
	g = build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld, score: [2]int{4500, 0}})
	act(t, g, 0, `{"discard":"9"}`)
	refused(t, g, 1, `{"next":true}`, "the game is over")
	refused(t, g, 1, `{"draw":true}`, "the game is over")
}

// hidden: the faces seat me may not see: the other hand, the stock and the pile under its top, less the faces
// it sees anyway (a copy in its hand, on a meld, among the red threes or on top).
func (g *state) hidden(me int) []cards.Card {
	seen := tally(g.Hands[me], meldCards(g.Melds[0]), meldCards(g.Melds[1]), g.Red[0], g.Red[1])
	if len(g.Pile) > 0 {
		seen[g.Pile[len(g.Pile)-1]]++
	}
	var pile []card
	if len(g.Pile) > 1 {
		pile = g.Pile[:len(g.Pile)-1]
	}
	out := []cards.Card{}
	for _, c := range append(append(append([]card{}, g.Hands[1-me]...), g.Stock...), pile...) {
		if !c.isJoker() && seen[c] == 0 && !slicesHas(out, cards.Card(c)) {
			out = append(out, cards.Card(c))
		}
	}
	return out
}

func slicesHas(cs []cards.Card, c cards.Card) bool {
	for _, d := range cs {
		if d == c {
			return true
		}
	}
	return false
}

// Secrecy over whole hands: no view names a hidden card, and no view changes when the hidden cards do.
func TestSecrecy(t *testing.T) {
	r := rand.New(rand.NewPCG(22, 22))
	checks, swaps, hands := 0, 0, 0
	for i, mode := range []string{"linked", "tablet", "linked", "tablet", "linked", "tablet", "linked", "tablet"} {
		g := mk(t, `{"mode":"tablet","level":1,"goal":5000}`, uint64(40+i))
		g.Mode = mode
		playGame(t, g, r, [2]int{1 + i%3, 2}, func(g *state) bool {
			for seat := range g.Seats() {
				before, _ := json.Marshal(g.ViewFor(seat))
				if err := CheckView(before); err != nil {
					t.Fatalf("seat %d's view fails its check: %v\n%s", seat, err, before)
				}
				if l := cards.Leaks(before, g.hidden(seat)); len(l) > 0 {
					t.Fatalf("seat %d sees hidden %v in step %s:\n%s", seat, l, g.Step, before)
				}
				if bytes.Contains(before, []byte(`"stock":`)) || bytes.Contains(before, []byte(`"hands":[`)) {
					t.Fatal("a field of the save in the view")
				}
				h, _ := load(must(g.Save()))
				o := h.(*state)
				hideSwap(o, 1-seat, true, r)
				after, _ := json.Marshal(o.ViewFor(seat))
				if string(before) != string(after) {
					t.Fatalf("seat %d's view changes with the hidden cards:\n%s\n%s", seat, before, after)
				}
				checks++
				swaps++
			}
			if g.Step == stepCount && !g.Ready[0] && !g.Ready[1] {
				hands++
			}
			return true
		})
	}
	t.Logf("%d views, %d swaps, %d hands", checks, swaps, hands)
	if checks < 3000 || hands < 8 {
		t.Fatal("too few checks")
	}
}

// Two tablets: each seat sees its own hand; no seat acts for the other; Next waits for both.
func TestLinked(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 30)
	v0, v1 := viewOf(t, g, 0), viewOf(t, g, 1)
	if !sameCards(v0.Hand, g.Hands[0]) || !sameCards(v1.Hand, g.Hands[1]) || v0.TheirCount != len(g.Hands[1]) {
		t.Fatal("the hands")
	}
	if !v0.MyTurn || v1.MyTurn {
		t.Fatal("whose turn")
	}
	if g.Think() != nil {
		t.Fatal("the tablet plays a person")
	}
	refused(t, g, 1, `{"draw":true}`, "wait for your turn")
	act(t, g, 0, `{"draw":true}`)
	if v := viewOf(t, g, 1); len(v.Got) != 0 || v.TheirCount != 17 {
		t.Fatal("seat 1 sees the draw", v.Got)
	}
	if v := viewOf(t, g, 0); len(v.Got) != 2 {
		t.Fatal("seat 0 does not see its draw")
	}
	g = build(t, setup{hands: [2]string{"9S", "5C"}, melds: [2]string{twoCanastas}, pile: "4C", step: stepMeld})
	act(t, g, 0, `{"discard":"9"}`)
	if !viewOf(t, g, 0).MyTurn || !viewOf(t, g, 1).MyTurn {
		t.Fatal("at the count both seats owe a Next")
	}
	act(t, g, 0, `{"next":true}`)
	if g.Step != stepCount || !viewOf(t, g, 1).TheyReady {
		t.Fatal("one Next dealt again")
	}
	if viewOf(t, g, 0).MyTurn || !viewOf(t, g, 1).MyTurn {
		t.Fatal("after one Next only the other seat owes one")
	}
	act(t, g, 1, `{"next":true}`)
	if g.Step != stepDraw || len(g.List) != 1 {
		t.Fatal("the next hand")
	}
}

func viewOf(t *testing.T, g *state, seat int) view {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckView(b); err != nil {
		t.Fatalf("the view of seat %d fails its check: %v\n%s", seat, err, b)
	}
	var v view
	json.Unmarshal(b, &v)
	return v
}

func sameCards(a, b []card) bool {
	return tally(a) == tally(b) && len(a) == len(b)
}

// The same seed plays the same game.
func TestRepeat(t *testing.T) {
	run := func() string {
		g := mk(t, `{"mode":"tablet","level":2,"goal":1500}`, 21)
		playGame(t, g, rand.New(rand.NewPCG(21, 21)), [2]int{2, 3}, nil)
		b, _ := g.Save()
		return string(b)
	}
	if a, b := run(), run(); a != b {
		t.Fatal("the same seed, another run")
	}
}

// Through Think, the tablet's seat plays its turns to the end; a person always has an action while the game is
// not over; Again starts a new game.
func TestThinkPlays(t *testing.T) {
	for lv := 1; lv <= levels; lv++ {
		g := mk(t, fmt.Sprintf(`{"mode":"tablet","level":%d,"goal":1500}`, lv), uint64(60+lv))
		r := rand.New(rand.NewPCG(60, uint64(lv)))
		for steps := 0; !g.Over; steps++ {
			if steps > 100_000 {
				t.Fatal("no end")
			}
			if f := g.Think(); f != nil {
				f(context.Background())()
				continue
			}
			v := viewOf(t, g, 0)
			if !v.MyTurn && g.Step != stepCount {
				t.Fatalf("no one acts: step %s turn %d", g.Step, g.Turn)
			}
			if g.Step == stepCount {
				act(t, g, 0, `{"next":true}`)
				continue
			}
			act(t, g, 0, actionJSON(decide(g.knowFor(0), 1, r, nil)))
		}
		if v := viewOf(t, g, 0); v.Phase != "over" || v.Result == "" || v.Status == "" {
			t.Fatalf("the end: %+v", v.Result)
		}
		act(t, g, 0, `{"again":true}`)
		if g.Over || len(g.List) != 0 || g.Step != stepDraw || g.Wins[0]+g.Wins[1] != 1 {
			t.Fatal("again")
		}
	}
}

// A hostile save: each broken copy of a good save is refused.
func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":2}`, 23)
	r := rand.New(rand.NewPCG(23, 23))
	// Play until each side has a meld and seat 0 is to meld.
	playGame(t, g, r, [2]int{2, 2}, func(g *state) bool {
		return !(len(g.Melds[0]) > 0 && len(g.Melds[1]) > 0 && g.Step == stepMeld && g.Turn == 0 && len(g.List) > 0)
	})
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	bad := func(name string, f func(g *state)) {
		t.Helper()
		h, _ := load(good)
		x := h.(*state)
		f(x)
		b, _ := json.Marshal(x)
		if _, err := load(b); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
	text := func(name, from, to string) {
		t.Helper()
		b := strings.Replace(string(good), from, to, 1)
		if b == string(good) {
			t.Fatalf("%s: %q not in the save", name, from)
		}
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
	text("an unknown field", `"goal":`, `"bogus":1,"goal":`)
	text("a wrong type", `"goal":5000`, `"goal":"5000"`)
	text("no such card", `"stock":["`, `"stock":["ZZ","`)
	if _, err := load([]byte(`{}`)); err == nil {
		t.Error("an empty save")
	}
	if _, err := load([]byte(strings.Repeat(" ", 10) + "null")); err == nil {
		t.Error("null")
	}
	// The 108 cards, each exactly once.
	bad("a card twice", func(x *state) { x.Stock[0] = x.Hands[0][0]; x.Stock = append(x.Stock, x.Stock[1]) })
	bad("a card missing", func(x *state) { x.Stock = x.Stock[1:] })
	bad("a card too many", func(x *state) { x.Stock = append(x.Stock, joker) })
	bad("a third copy", func(x *state) { x.Stock[0], x.Stock[1] = x.Hands[0][0], x.Hands[0][0] })
	bad("a fifth joker", func(x *state) {
		for i, c := range x.Stock {
			if !c.isJoker() {
				x.Stock[i] = joker
				return
			}
		}
	})
	// The meld rules.
	bad("a meld of two cards", func(x *state) { x.Melds[0] = append(x.Melds[0], meld{K: 9, Cards: []card{}}) })
	bad("a meld of mixed ranks", func(x *state) {
		m := &x.Melds[0][0]
		m.Cards[0] = card((m.Cards[0].rank() % 12)) // another rank, the same pack: then a card twice too
	})
	bad("a meld with four wild cards", func(x *state) {
		x.Melds[0] = append(x.Melds[0], meld{K: 9, Cards: cs("9S 9H 2S 2H 2D 2C")})
	})
	bad("two melds of one rank", func(x *state) { x.Melds[0] = append(x.Melds[0], x.Melds[0][0]) })
	bad("a meld of wild cards", func(x *state) { x.Melds[0] = append(x.Melds[0], meld{K: kTwo, Cards: cs("2S 2H 2D")}) })
	bad("black threes laid while the player stays in", func(x *state) {
		x.Melds[0] = append(x.Melds[0], meld{K: kThree, Cards: cs("3S 3S 3C")})
	})
	bad("a red three in a hand", func(x *state) { x.Hands[0][0] = cs("3H")[0] })
	bad("a black three among the red ones", func(x *state) { x.Red[0] = append(x.Red[0], cs("3S")[0]) })
	// The score.
	bad("a list total that is not its sum", func(x *state) { x.List[0].T[0].Total++ })
	bad("a list line out of range", func(x *state) { x.List[0].T[0].Melded = 1_000_000 })
	bad("five red threes in a hand's count", func(x *state) { x.List[0].T[0].Red, x.List[0].T[1].Red = 3, 2 })
	bad("red threes counted as a minus beside a meld", func(x *state) {
		x.List[0].T[0].RedPts = -x.List[0].T[0].RedPts - 100
	})
	bad("an out bonus for a side that did not go out", func(x *state) {
		p := 0
		if x.List[0].Out == 0 {
			p = 1
		}
		x.List[0].T[p].Out += 100
		x.List[0].T[p].Total += 100
	})
	bad("a goal not on offer", func(x *state) { x.Goal = 4000 })
	bad("a game not over at the goal", func(x *state) {
		x.List = append(x.List, row{Out: -1, End: endStock, T: [2]count{{Melded: 2000, Total: 2000}, {Melded: 2000, Total: 2000}}})
	})
	bad("over before the goal", func(x *state) { x.Over = true })
	bad("wins out of range", func(x *state) { x.Wins[0] = -1 })
	// The phase fits the cards.
	bad("no such step", func(x *state) { x.Step = "fly" })
	bad("no such turn", func(x *state) { x.Turn = 2 })
	bad("the wrong dealer", func(x *state) { x.Dealer = 1 - x.Dealer })
	bad("a pile taken but not empty", func(x *state) { x.Took = true })
	bad("drawn cards not in the hand", func(x *state) { x.Got = []card{joker} })
	bad("a draw step after a draw", func(x *state) { x.Step = stepDraw; x.Got = x.Hands[0][:1] })
	bad("an empty hand on turn", func(x *state) {
		x.Stock = append(x.Stock, x.Hands[0]...)
		x.Hands[0] = []card{}
	})
	bad("a count step with no hand over", func(x *state) { x.Step = stepCount })
	bad("ready outside the count", func(x *state) { x.Ready[0] = true })
	bad("again before the end", func(x *state) { x.Again[0] = true })
	bad("a nil hand", func(x *state) { x.Stock = append(x.Stock, x.Hands[1]...); x.Hands[1] = nil })
	bad("a long note", func(x *state) { x.Note[0] = strings.Repeat("x", 400) })
	bad("a red three in the pile out of the start", func(x *state) {
		i := slicesIndex(x.Stock, cs("3H")[0])
		if i < 0 {
			x.Pile = append(x.Pile, cs("3H")[0]) // a third red three of hearts: refused anyway
			return
		}
		x.Stock[i], x.Pile[len(x.Pile)-1] = x.Pile[len(x.Pile)-1], x.Stock[i]
	})
	bad("a meld count off its row", func(x *state) {
		x.Step = stepCount
		x.List = append(x.List, row{Out: -1, End: endStock})
	})
}

func slicesIndex(cs []card, c card) int {
	for i, d := range cs {
		if d == c {
			return i
		}
	}
	return -1
}

// Saves from every step of whole games load and save the same.
func TestSavedGamesLoad(t *testing.T) {
	r := rand.New(rand.NewPCG(26, 26))
	n := 0
	for _, opts := range []string{`{"mode":"tablet","level":1,"goal":1500}`, `{"mode":"tablet","level":3,"goal":3000}`} {
		g := mk(t, opts, 26)
		playGame(t, g, r, [2]int{2, 3}, func(g *state) bool { roundTrip(t, g); n++; return true })
		roundTrip(t, g)
	}
	t.Logf("%d saves", n)
}

func TestCheckView(t *testing.T) {
	g := build(t, setup{hands: [2]string{"9S 9H 5S", "5C 6H"}, melds: [2]string{twoCanastas, aMeld}, red: [2]string{"3H"}, pile: "4C QC", score: [2]int{1200, 300}})
	act(t, g, 0, `{"take":[]}`)
	v := viewOf(t, g, 0)
	for i, f := range []func(*view){
		func(v *view) { v.Phase = "x" },
		func(v *view) { v.Step = "x" },
		func(v *view) { v.Mode = "same" },
		func(v *view) { v.Level = 9 },
		func(v *view) { v.Seat = 2 },
		func(v *view) { v.Hand = append(v.Hand, joker, joker, joker, joker, joker) },
		func(v *view) { v.Hand = make([]card, 200) },
		func(v *view) { v.Hand[0] = 99 },
		func(v *view) { v.TheirCount = -1 },
		func(v *view) { v.TheirCount = 500 },
		func(v *view) { v.StockCount = 200 },
		func(v *view) { v.PileCount = -3 },
		func(v *view) { v.Top = cs("KS KH") },
		func(v *view) { v.Need = [2]int{60, 50} },
		func(v *view) { v.Red = [2]int{3, 3} },
		func(v *view) { v.Canastas = [2]int{40, 0} },
		func(v *view) { v.Points = [2]int{2_000_000, 0} },
		func(v *view) { v.Goal = 7 },
		func(v *view) { v.Melds[0] = make([]meldView, 40) },
		func(v *view) { v.Melds[0][0].K = "Z" },
		func(v *view) { v.Melds[0][0].Kind = "golden" },
		func(v *view) { v.Melds[0][0].Wild = 4 },
		func(v *view) { v.Melds[0][0].Nat = -1 },
		func(v *view) { v.Melds[0][0].Face = "ZZZ" },
		func(v *view) { v.Status = strings.Repeat("x", 400) },
		func(v *view) { v.PileLine = strings.Repeat("x", 400) },
		func(v *view) { v.Mine = strings.Repeat("x", 400) },
		func(v *view) { v.Count = &viewCount{End: "x", Out: 5} },
		func(v *view) { v.Count = &viewCount{End: endOut, T: [2]count{{Total: 7}}, Need: [2]int{50, 50}} },
		func(v *view) { v.Hands = -1 },
	} {
		w := v
		w.Melds = [2][]meldView{append([]meldView{}, v.Melds[0]...), append([]meldView{}, v.Melds[1]...)}
		w.Hand = append([]card{}, v.Hand...)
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
