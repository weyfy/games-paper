package spite

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
	"time"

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

func itoa(n int) string { return strconv.Itoa(n) }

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

// table is a known position: stocks (top last), hands, the sides of seat 0 and the builds as their sizes (the
// cards of a build are laid in rank order of spades and clubs). Every other card goes to the draw pile, so a
// save loads.
type table struct {
	stocks [2]string
	hands  [2]string
	sides0 [nSides]string
	builds [nBuilds]int
}

func set(t *testing.T, g *state, tb table) {
	t.Helper()
	left := map[cards.Card]int{}
	for _, c := range deck() {
		left[c]++
	}
	take := func(cs []cards.Card) []cards.Card {
		for _, c := range cs {
			left[c]--
			if left[c] < 0 {
				t.Fatalf("the table uses %v three times", c)
			}
		}
		return cs
	}
	for s := range 2 {
		g.Stocks[s] = take(parse(tb.stocks[s]))
		g.Hands[s] = take(parse(tb.hands[s]))
		for i := range nSides {
			g.Sides[s][i] = []cards.Card{}
		}
	}
	for i := range nSides {
		g.Sides[0][i] = take(parse(tb.sides0[i]))
	}
	for b := range nBuilds {
		g.Builds[b] = []cards.Card{}
		for r := 1; r <= tb.builds[b]; r++ {
			suit := cards.Spades
			if left[cards.Of(r, suit)] == 0 {
				suit = cards.Clubs
			}
			g.Builds[b] = append(g.Builds[b], take([]cards.Card{cards.Of(r, suit)})...)
		}
	}
	g.Draw, g.Spent = []cards.Card{}, []cards.Card{}
	for _, c := range deck() {
		if left[c] > 0 {
			left[c]--
			g.Draw = append(g.Draw, c)
		}
	}
	g.Turn, g.Turns, g.Passes, g.Moves, g.Over, g.Winner = 0, 0, 0, 0, false, -1
	g.Now, g.Prev = turnLog{Seat: 0, Side: -1, LastTo: -1}, turnLog{Seat: -1, Side: -1, LastTo: -1}
	if err := g.valid(); err != nil {
		t.Fatalf("the table does not load: %v", err)
	}
}

func TestDeal(t *testing.T) {
	for seed := range uint64(20) {
		g := mk(t, `{"mode":"linked","level":1}`, seed)
		if len(g.Stocks[0]) != stockSize || len(g.Stocks[1]) != stockSize || len(g.Hands[0]) != handSize ||
			len(g.Hands[1]) != handSize || len(g.Draw) != all-2*stockSize-2*handSize || g.Turn != 0 || g.First != 0 {
			t.Fatalf("seed %d: stocks %d %d hands %d %d draw %d turn %d", seed, len(g.Stocks[0]), len(g.Stocks[1]),
				len(g.Hands[0]), len(g.Hands[1]), len(g.Draw), g.Turn)
		}
		if err := g.valid(); err != nil {
			t.Fatalf("seed %d: a new game is not valid: %v", seed, err)
		}
		v := viewOf(t, g, 1)
		if v.MyTurn || v.TheirCount != handSize || v.DrawN != len(g.Draw) || v.MyStock != g.Stocks[1][stockSize-1].String() {
			t.Fatalf("seed %d: seat 1's view %+v", seed, v)
		}
	}
}

// A turn: the stock's ace, a hand 2, a side pile's 3, a wild king, then a card aside; the other player's hand
// fills up to five.
func TestTurn(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 1)
	set(t, g, table{stocks: [2]string{"9H 5D AH", "8D 7D"}, hands: [2]string{"2H KH 9C 9C 6S", "4D 4H 4C"},
		sides0: [nSides]string{"3D", "", "TS JS", ""}, builds: [nBuilds]int{0, 0, 3, 11}})
	refused(t, g, 1, `{"stock":true,"to":0}`, "your turn")
	refused(t, g, 0, `{"hand":"9C","to":0}`, "does not fit")
	refused(t, g, 0, `{"stock":true,"to":2}`, "does not fit")
	refused(t, g, 0, `{"stock":true,"discard":0}`, "only a hand card")
	refused(t, g, 0, `{"side":1,"to":0}`, "empty")
	act(t, g, 0, `{"stock":true,"to":0}`)
	act(t, g, 0, `{"hand":"2H","to":0}`)
	act(t, g, 0, `{"side":0,"to":0}`)
	if g.need(0) != 4 || len(g.Stocks[0]) != 2 || len(g.Hands[0]) != 4 || len(g.Sides[0][0]) != 0 {
		t.Fatalf("after three cards: need %d stock %d hand %d", g.need(0), len(g.Stocks[0]), len(g.Hands[0]))
	}
	act(t, g, 0, `{"hand":"KH","to":0}`) // the king stands for the 4
	act(t, g, 0, `{"stock":true,"to":0}`)
	if g.need(0) != 6 || g.Now.Builds != 5 || g.Now.Stock != 2 || g.Now.LastTo != 0 {
		t.Fatalf("after the king: need %d log %+v", g.need(0), g.Now)
	}
	v := viewOf(t, g, 0)
	if v.Status != "Go on, or lay a hand card on a side pile to end your turn." || v.Builds[0].Need != 6 || v.Builds[0].Top != "5D" {
		t.Fatalf("the view in the turn: %+v", v)
	}
	act(t, g, 0, `{"hand":"9C","discard":2}`)
	if g.Turn != 1 || len(g.Hands[1]) != handSize || len(g.Hands[0]) != 2 || top(g.Sides[0][2]) != "9C" || g.Prev.Side != 2 {
		t.Fatalf("after the discard: turn %d hands %v prev %+v", g.Turn, g.Hands, g.Prev)
	}
	v1 := viewOf(t, g, 1)
	if v1.Prev.Who != 2 || v1.Prev.Builds != 5 || v1.Prev.Stock != 2 || v1.Prev.Side != 2 || !v1.MyTurn {
		t.Fatalf("seat 1 sees the turn before: %+v", v1.Prev)
	}
	if viewOf(t, g, 0).Status != "Their turn." {
		t.Fatal("seat 0 does not wait")
	}
}

// A king opens an empty build as its ace; a build that reaches the queen goes aside and comes back when the draw
// pile runs out; an empty hand draws five at once.
func TestKingsFullBuildsAndRefill(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 2)
	set(t, g, table{stocks: [2]string{"5S", "8D"}, hands: [2]string{"KD QH", "4D"}, builds: [nBuilds]int{11, 0, 0, 0}})
	act(t, g, 0, `{"hand":"QH","to":0}`)
	if len(g.Builds[0]) != 0 || len(g.Spent) != full {
		t.Fatalf("the full build: %v spent %d", g.Builds[0], len(g.Spent))
	}
	n := len(g.Draw)
	g.Spent = append(g.Spent, g.Draw[:n-3]...) // only three cards left in the draw pile
	g.Draw = g.Draw[n-3:]
	act(t, g, 0, `{"hand":"KD","to":1}`) // the king opens a build; the hand is empty and draws five
	if g.need(1) != 2 || len(g.Hands[0]) != handSize {
		t.Fatalf("after the king: need %d hand %d draw %d spent %d", g.need(1), len(g.Hands[0]), len(g.Draw), len(g.Spent))
	}
	if len(g.Spent) != 0 {
		t.Fatalf("the set-aside cards did not come back: %d", len(g.Spent))
	}
	if err := g.valid(); err != nil {
		t.Fatal(err)
	}
}

// The last stock card wins at once; Again deals a new game that the other player begins.
func TestWinAndAgain(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 3)
	set(t, g, table{stocks: [2]string{"AS", "8D 2D"}, hands: [2]string{"7C", "4D"}})
	refused(t, g, 0, `{"again":true}`, "not over")
	act(t, g, 0, `{"stock":true,"to":3}`)
	if !g.Over || g.Winner != 0 || g.Wins != [2]int{1, 0} {
		t.Fatalf("the end: over %v winner %d wins %v", g.Over, g.Winner, g.Wins)
	}
	if err := g.valid(); err != nil {
		t.Fatal(err)
	}
	v0, v1 := viewOf(t, g, 0), viewOf(t, g, 1)
	if v0.Result != "win" || v1.Result != "loss" || v0.Status != "Your stock is empty. You win!" ||
		v1.Status != "They win: the other stock is empty." || v1.Ended {
		t.Fatalf("the end views: %q / %q", v0.Status, v1.Status)
	}
	refused(t, g, 0, `{"hand":"7C","discard":0}`, "over")
	act(t, g, 1, `{"again":true}`)
	if !g.Over {
		t.Fatal("a linked game dealt again before both asked")
	}
	act(t, g, 0, `{"again":true}`)
	if g.Over || g.Turn != 1 || g.First != 1 || len(g.Stocks[0]) != stockSize {
		t.Fatalf("the new game: over %v turn %d first %d", g.Over, g.Turn, g.First)
	}
}

// Nobody can move: two turns pass, and the smaller stock wins.
func TestStuckEnds(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 4)
	set(t, g, table{stocks: [2]string{"9S 8S", "9D"}, hands: [2]string{"7S", ""}})
	// Every other card lies on seat 1's side piles, aces and kings at the bottom: no hand can fill, no card fits.
	var low, rest []cards.Card
	for _, c := range g.Draw {
		if c.Rank() == cards.Ace || c.Rank() == cards.King {
			low = append(low, c)
		} else {
			rest = append(rest, c)
		}
	}
	for i, c := range append(low, rest...) {
		g.Sides[1][i%nSides] = append(g.Sides[1][i%nSides], c)
	}
	g.Draw = []cards.Card{}
	g.Hands[1] = []cards.Card{}
	if err := g.valid(); err != nil {
		t.Fatal(err)
	}
	if g.canPlay(0) || g.canPlay(1) {
		t.Fatalf("a card still fits: %v / %v", g.canPlay(0), g.canPlay(1))
	}
	act(t, g, 0, `{"hand":"7S","discard":0}`) // seat 1 has no card and passes; seat 0 has no card and passes
	if !g.Over || g.Winner != 1 || g.Passes != 2 {
		t.Fatalf("stuck: over %v winner %d passes %d", g.Over, g.Winner, g.Passes)
	}
	v := viewOf(t, g, 0)
	if !v.Ended || v.Result != "loss" || !strings.HasPrefix(v.Status, "No card can move.") {
		t.Fatalf("the stuck end: %+v", v)
	}
}

// The hostile seat: wrong turn, wrong type, huge text, a move for the other seat, places off the table.
func TestHostileActions(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1}`, 5)
	h := `"` + g.Hands[0][0].String() + `"`
	refused(t, g, 1, `{"hand":`+h+`,"discard":0}`, "no such seat")
	refused(t, g, 2, `{"stock":true,"to":0}`, "no such seat")
	refused(t, g, -1, `{"stock":true,"to":0}`, "no such seat")
	refused(t, g, 0, `{"stock":"yes","to":0}`, "unknown action")
	refused(t, g, 0, `{"stock":true,"to":"0"}`, "unknown action")
	refused(t, g, 0, `{"stock":true,"to":1.5}`, "unknown action")
	refused(t, g, 0, `{"stock":true,"to":99999999999999999999}`, "unknown action")
	refused(t, g, 0, `{"stock":true,"to":-1}`, "no such pile")
	refused(t, g, 0, `{"stock":true,"to":4}`, "no such pile")
	refused(t, g, 0, `{"hand":`+h+`,"discard":4}`, "no such side pile")
	refused(t, g, 0, `{"hand":`+h+`,"discard":-1}`, "no such side pile")
	refused(t, g, 0, `{"side":7,"to":0}`, "empty")
	refused(t, g, 0, `{"side":-1,"to":0}`, "empty")
	refused(t, g, 0, `{"hand":"ZZ","to":0}`, "unknown action")
	refused(t, g, 0, `{"hand":7,"to":0}`, "unknown action")
	refused(t, g, 0, `{"stock":true}`, "unknown action")
	refused(t, g, 0, `{"stock":true,"side":0,"to":0}`, "unknown action")
	refused(t, g, 0, `{"hand":`+h+`,"to":0,"discard":0}`, "unknown action")
	refused(t, g, 0, `{"stock":true,"to":0,"again":true}`, "unknown action")
	refused(t, g, 0, `{}`, "unknown action")
	refused(t, g, 0, `{"stock":true,"to":0,"x":"`+strings.Repeat("x", 200000)+`"}`, "unknown action")
	refused(t, g, 0, `{"seat":1,"stock":true,"to":0}`, "unknown action")
	refused(t, g, 0, `{"again":true}`, "not over")
	for _, c := range deck() { // a card that is not in the hand
		if !cards.Has(g.Hands[0], c) {
			refused(t, g, 0, `{"hand":"`+c.String()+`","discard":0}`, "not in your hand")
			break
		}
	}
	// Two tablets: the seat not on turn cannot move, also not with the other's cards.
	g2 := mk(t, `{"mode":"linked","level":1}`, 5)
	h2 := `"` + g2.Hands[1][0].String() + `"`
	refused(t, g2, 1, `{"hand":`+h2+`,"discard":0}`, "your turn")
	refused(t, g2, 1, `{"stock":true,"to":0}`, "your turn")
	refused(t, g2, 2, `{"stock":true,"to":0}`, "no such seat")
	if _, err := newGame(json.RawMessage(`{"mode":"same","level":1}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("two on one tablet accepted: the hands are secret")
	}
	for _, o := range []string{`{"mode":"tablet","level":4}`, `{"mode":"tablet","level":0}`, `{"mode":"x"}`, `{"mode":"tablet","extra":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Fatalf("options %s accepted", o)
		}
	}
}

// legal lists the actions of the seat on turn, read from its view.
func legal(v view) []string {
	var out []string
	srcs := map[string]string{}
	if v.MyStock != "" {
		srcs[`"stock":true`] = v.MyStock
	}
	for i, p := range v.MySides {
		if len(p) > 0 {
			srcs[`"side":`+itoa(i)] = p[len(p)-1].String()
		}
	}
	for _, c := range v.Mine {
		srcs[`"hand":"`+c.String()+`"`] = c.String()
		for i := range nSides {
			out = append(out, `{"hand":"`+c.String()+`","discard":`+itoa(i)+`}`)
		}
	}
	for k, f := range srcs {
		c, _ := cards.Parse(f)
		for b, bd := range v.Builds {
			if fits(c, bd.Need) {
				out = append(out, `{`+k+`,"to":`+itoa(b)+`}`)
			}
		}
	}
	return out
}

// Many random games: seat 0 plays at random from its legal actions, the tablet at each level. The tablet never
// makes an illegal move; every save loads; games end.
func TestTabletLegal(t *testing.T) {
	cards.Pause = 0
	ended := 0
	for seed := range uint64(90) {
		lv := 1 + int(seed%levels)
		g := mk(t, `{"mode":"tablet","level":`+itoa(lv)+`}`, seed)
		r := kit.Rand(seed, 9)
		for step := 0; step < 5000 && !g.Over; step++ {
			if g.Turn == 0 {
				ls := legal(viewOf(t, g, 0))
				act(t, g, 0, ls[r.IntN(len(ls))])
				continue
			}
			a := choose(viewOf(t, g, 1), lv, r, nil)
			if err := g.do(1, a); err != nil {
				b, _ := json.Marshal(a)
				t.Fatalf("seed %d level %d: the tablet's move %s: %v", seed, lv, b, err)
			}
			g.Moves++
			if s, _ := g.Save(); step%50 == 0 {
				if _, err := load(s); err != nil {
					t.Fatalf("seed %d: a save in play: %v", seed, err)
				}
			}
		}
		if g.Over {
			ended++
		}
	}
	if ended < 85 {
		t.Fatalf("only %d of 90 games ended", ended)
	}
}

// Think: nothing to do at seat 0's turn; at the tablet's turn one move that changes the game.
func TestThink(t *testing.T) {
	cards.Pause = 0
	g := mk(t, `{"mode":"tablet","level":2}`, 6)
	if g.Think() != nil {
		t.Fatal("the tablet thinks at seat 0's turn")
	}
	act(t, g, 0, `{"hand":"`+g.Hands[0][0].String()+`","discard":0}`)
	for g.Turn == 1 && !g.Over {
		job := g.Think()
		if job == nil {
			t.Fatal("no move from the tablet at its turn")
		}
		before, _ := g.Save()
		job(context.Background())()
		if after, _ := g.Save(); string(after) == string(before) {
			t.Fatal("the tablet's move did nothing")
		}
	}
	if g2 := mk(t, `{"mode":"linked","level":2}`, 6); g2.Think() != nil {
		t.Fatal("a linked game has a tablet player")
	}
}

// The tablet plays with sense: its stock first, and at level 3 it keeps a build away from the other's stock top.
func TestTabletSense(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":2}`, 7)
	set(t, g, table{stocks: [2]string{"9H", "8D 3S"}, hands: [2]string{"4H", "2H 2D 9C 9C TH"}})
	g.Turn, g.Now.Seat = 1, 1
	for lv := 2; lv <= 3; lv++ {
		a := choose(viewOf(t, g, 1), lv, kit.Rand(1, 1), nil)
		if a.Discard == nil || a.Hand == nil { // no ace and no king: nothing fits, it lays a card aside
			t.Fatalf("level %d: nothing fits, yet %+v", lv, a)
		}
	}
	set(t, g, table{stocks: [2]string{"9H", "8D 3S"}, hands: [2]string{"4H", "AH 2D 9C 9C TH"}})
	g.Turn, g.Now.Seat = 1, 1
	for lv := 2; lv <= 3; lv++ { // ace, two, then the stock's three: the first move starts that way
		a := choose(viewOf(t, g, 1), lv, kit.Rand(1, 1), nil)
		if a.Hand == nil || *a.Hand != parse("AH")[0] || a.To == nil {
			t.Fatalf("level %d: the way to the stock's 3 starts with the ace, got %+v", lv, a)
		}
	}
	// Seat 0's stock shows a 4; the tablet holds A 2 3 and a king; its stock is a jack. Laying A 2 3 would open the
	// 4 for seat 0: level 3 keeps the 3 back.
	set(t, g, table{stocks: [2]string{"4H", "8D JS"}, hands: [2]string{"5H", "AH 2D 3C 9C TH"}})
	g.Turn, g.Now.Seat = 1, 1
	for step := 0; step < 6 && g.Turn == 1; step++ {
		a := choose(viewOf(t, g, 1), 3, kit.Rand(1, 1), nil)
		if err := g.do(1, a); err != nil {
			t.Fatal(err)
		}
	}
	for b := range nBuilds {
		if g.need(b) == 4 {
			t.Fatalf("level 3 left a build that takes seat 0's 4: %v", g.Builds)
		}
	}
}

// The search holds its cap, and the measured time of the slowest move here is in the log.
func TestThinkTime(t *testing.T) {
	cards.Pause = 0
	slow, worst := time.Duration(0), [levels + 1]int{}
	for seed := range uint64(40) {
		g := mk(t, `{"mode":"tablet","level":3}`, seed)
		r := kit.Rand(seed, 3)
		for step := 0; step < 2000 && !g.Over; step++ {
			if g.Turn == 0 {
				ls := legal(viewOf(t, g, 0))
				act(t, g, 0, ls[r.IntN(len(ls))])
				continue
			}
			v := viewOf(t, g, 1)
			for lv := 1; lv <= levels; lv++ {
				n := 0
				t0 := time.Now()
				choose(v, lv, r, &n)
				slow = max(slow, time.Since(t0))
				worst[lv] = max(worst[lv], n)
				if n > caps[lv] {
					t.Fatalf("level %d searched %d positions, over the cap %d", lv, n, caps[lv])
				}
			}
			if err := g.do(1, choose(v, 3, r, nil)); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Logf("the most positions of one move: level 1 %d (cap %d), level 2 %d (cap %d), level 3 %d (cap %d); slowest move here %v",
		worst[1], caps[1], worst[2], caps[2], worst[3], caps[3], slow)
}

// A seat's view does not change when the hidden cards are shuffled among their places: the other hand, the draw
// pile, the cards under each stock's top and the full builds set aside. So no hidden card is in it.
func TestSecrecy(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for seed := range uint64(12) {
		g := mk(t, `{"mode":"linked","level":1}`, seed)
		for step := 0; step < 400 && !g.Over; step++ {
			for seat := range 2 {
				before, _ := json.Marshal(g.ViewFor(seat))
				h := g.copyState()
				h.mixHidden(seat, r)
				after, _ := json.Marshal(h.ViewFor(seat))
				if string(before) != string(after) {
					t.Fatalf("seed %d step %d: seat %d's view shows a hidden card:\n%s\n%s", seed, step, seat, before, after)
				}
			}
			ls := legal(viewOf(t, g, g.Turn))
			act(t, g, g.Turn, ls[r.IntN(len(ls))])
		}
	}
}

func (g *state) copyState() *state {
	b, _ := g.Save()
	h := &state{}
	if err := json.Unmarshal(b, h); err != nil {
		panic(err)
	}
	return h
}

// mixHidden shuffles the cards a seat cannot see among their places.
func (g *state) mixHidden(seat int, r *rand.Rand) {
	o := 1 - seat
	places := []*[]cards.Card{&g.Hands[o], &g.Draw, &g.Spent}
	var under [2][]cards.Card
	for s := range 2 {
		if n := len(g.Stocks[s]); n > 0 {
			under[s] = g.Stocks[s][:n-1]
			places = append(places, &under[s])
		}
	}
	var pool []cards.Card
	for _, p := range places {
		pool = append(pool, *p...)
	}
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	for _, p := range places {
		n := len(*p)
		*p = append([]cards.Card{}, pool[:n]...)
		pool = pool[n:]
	}
	for s := range 2 {
		if n := len(g.Stocks[s]); n > 0 {
			g.Stocks[s] = append(under[s], g.Stocks[s][n-1])
		}
	}
}

// A stock above twenty cards or a hand above five does not load, also when every card is there twice.
func TestHostileSaveSizes(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 9)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	from := func(change func(h *state)) []byte {
		h := &state{}
		if err := json.Unmarshal(good, h); err != nil {
			t.Fatal(err)
		}
		change(h)
		b, _ := json.Marshal(h)
		return b
	}
	more := func(dst *[]cards.Card, h *state, n int) {
		*dst = append(*dst, h.Draw[len(h.Draw)-n:]...)
		h.Draw = h.Draw[:len(h.Draw)-n]
	}
	for name, change := range map[string]func(h *state){
		"a stock of 21": func(h *state) { more(&h.Stocks[0], h, stockSize+1-len(h.Stocks[0])) },
		"a hand of 6":   func(h *state) { more(&h.Hands[1], h, handSize+1-len(h.Hands[1])) },
	} {
		if _, err := load(from(change)); err == nil {
			t.Errorf("%s: a hostile save loads", name)
		}
	}
}

func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 8)
	set(t, g, table{stocks: [2]string{"9H AS", "8D 7D"}, hands: [2]string{"2H 2H KH", "4D 4H 4C"},
		sides0: [nSides]string{"3D", "", "TS JS", ""}, builds: [nBuilds]int{0, 2, 0, 0}})
	act(t, g, 0, `{"stock":true,"to":0}`)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	for _, bad := range []struct{ from, to string }{
		{`"stocks":[["9H"]`, `"stocks":[["9H","9H"]`},
		{`"stocks":[["9H"]`, `"stocks":[[]`},
		{`"hands":[["2H","2H","KH"]`, `"hands":[["2H","2H","KH","2H"]`},
		{`"hands":[["2H","2H","KH"]`, `"hands":[["2H","KH"]`},
		{`"hands":[["2H","2H","KH"]`, `"hands":[["2H","2H","ZZ"]`},
		{`"hands":[["2H","2H","KH"]`, `"hands":[["2H","2H",7]`},
		{`"builds":[["AS"]`, `"builds":[["2C"]`},
		{`"builds":[["AS"]`, `"builds":[["AS","3C"]`},
		{`"turn":0`, `"turn":2`},
		{`"turn":0`, `"turn":1`},
		{`"first":0`, `"first":-1`},
		{`"winner":-1`, `"winner":0`},
		{`"over":false`, `"over":true`},
		{`"turns":0`, `"turns":400`},
		{`"turns":0`, `"turns":-1`},
		{`"passes":0`, `"passes":2`},
		{`"passes":0`, `"passes":9999999999`},
		{`"now":{"seat":0`, `"now":{"seat":3`},
		{`"builds":1,"stock":1`, `"builds":1,"stock":2`},
		{`"side":-1,"lastTo":0`, `"side":4,"lastTo":0`},
		{`"side":-1,"lastTo":0`, `"side":-1,"lastTo":4`},
		{`"spent":[]`, `"spent":["AS"]`},
		{`"mode":"linked"`, `"mode":"same"`},
		{`"level":1`, `"level":0`},
		{`"moves":1`, `"moves":-1`},
		{`"wins":[0,0]`, `"wins":[-1,0]`},
		{`"draw":[`, `"x":1,"draw":[`},
	} {
		s := strings.Replace(string(good), bad.from, bad.to, 1)
		if s == string(good) {
			t.Fatalf("the save holds no %s:\n%s", bad.from, good)
		}
		if _, err := load([]byte(s)); err == nil {
			t.Fatalf("a save with %s loaded", bad.to)
		}
	}
	// A card moved from one place to another keeps the count right, but a third copy does not.
	var x map[string]any
	_ = json.Unmarshal(good, &x)
	sides := x["sides"].([]any)
	sides[1].([]any)[0] = []any{"9H", "9H", "9H"}
	b, _ := json.Marshal(x)
	if _, err := load(b); err == nil {
		t.Fatal("a save with too many nines of hearts loaded")
	}
	if _, err := load([]byte(`{"hands":` + strings.Repeat("[", 100000) + `}`)); err == nil {
		t.Fatal("a deep save loaded")
	}
	if _, err := load([]byte(`{"draw":["` + strings.Repeat("AS\",\"", 100000) + `AS"]}`)); err == nil {
		t.Fatal("a huge save loaded")
	}
}

func TestCheckView(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 9)
	good, _ := json.Marshal(g.ViewFor(0))
	if err := CheckView(good); err != nil {
		t.Fatalf("a good view: %v", err)
	}
	for _, bad := range []struct{ from, to string }{
		{`"theirCount":5`, `"theirCount":6`},
		{`"theirN":20`, `"theirN":21`},
		{`"need":1`, `"need":13`},
		{`"need":1`, `"need":0`},
		{`"top":""`, `"top":"ZZ"`},
		{`"drawN":54`, `"drawN":105`},
		{`"spent":0`, `"spent":5`},
		{`"stockCount":0`, `"stockCount":3`},
		{`"hand":[]`, `"hand":["AS"]`},
		{`"mine":[`, `"mine":["AS","AS","AS","AS","AS",`},
		{`"myStock":"`, `"myStock":"Z`},
		{`"status":"`, `"status":"` + strings.Repeat("x", 400)},
		{`"who":1`, `"who":3`},
		{`"phase":"play"`, `"phase":"won"`},
		{`"lastTo":-1`, `"lastTo":4`},
	} {
		s := strings.Replace(string(good), bad.from, bad.to, 1)
		if s == string(good) {
			t.Fatalf("the view holds no %s:\n%s", bad.from, good)
		}
		if err := CheckView(json.RawMessage(s)); err == nil {
			t.Fatalf("a view with %s passed", bad.to)
		}
	}
}

// The levels differ: level 3 against level 1 at one table, 100 games with each one first in turn. A linked game
// deals from a secure source, so the test deals again from the game's seed: every run plays the same 100 games, and
// level 3 wins 70 of them. Measured over 2,000 games (20 sets of 100 seeds): level 3 wins 66 % against level 1,
// 58 to 73 per set of 100; the bound of 55 leaves room below the lowest set.
func TestLevelsDiffer(t *testing.T) {
	high := 0
	for seed := range uint64(100) {
		g := mk(t, `{"mode":"linked","level":1}`, seed)
		g.rnd = kit.Rand(seed, 1)
		g.start(0)
		r := kit.Rand(seed, 4)
		lv := [2]int{1, 3}
		if seed%2 == 1 {
			lv = [2]int{3, 1}
		}
		for step := 0; step < 20000 && !g.Over; step++ {
			s := g.Turn
			if err := g.do(s, choose(viewOf(t, g, s), lv[s], r, nil)); err != nil {
				t.Fatal(err)
			}
		}
		if g.Winner >= 0 && lv[g.Winner] == 3 {
			high++
		}
	}
	if high < 55 {
		t.Fatalf("level 3 won %d of 100 games against level 1", high)
	}
	t.Logf("level 3 won %d of 100 games against level 1", high)
}
