package mystery

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
)

// The cards by name, for the cases.
const (
	cook, mate, stoker, deckhand, radio                        = 0, 1, 2, 3, 4
	bridge, galley, engine, cargo, cabin, lifeboat             = 5, 6, 7, 8, 9, 10
	kettle, bucket, boot, barrel, lifering, toolbox, net, sack = 11, 12, 13, 14, 15, 16, 17, 18
)

// fixed: a game with a known deal. The answer is the cook, in the galley, in the kettle.
// Four seats: 0 mate bridge bucket boot; 1 stoker engine barrel life ring; 2 deckhand cargo toolbox net;
// 3 radio cabin lifeboat sack. Three seats: 0 mate bridge bucket boot barrel; 1 stoker engine life ring
// toolbox net; 2 deckhand cargo cabin lifeboat sack; the radio operator lies open.
func fixed(t *testing.T, opts string) *state {
	t.Helper()
	gg, err := newGame([]byte(opts), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	g := gg.(*state)
	if g.Places == 4 {
		g.Hands = [][]int{{mate, bridge, bucket, boot}, {stoker, engine, barrel, lifering},
			{deckhand, cargo, toolbox, net}, {radio, cabin, lifeboat, sack}}
		g.Open = []int{}
	} else {
		g.Hands = [][]int{{mate, bridge, bucket, boot, barrel}, {stoker, engine, lifering, toolbox, net},
			{deckhand, cargo, cabin, lifeboat, sack}}
		g.Open = []int{radio}
	}
	g.Key = [3]int{cook, galley, kettle}
	g.Start = 0
	g.reset()
	if err := g.valid(); err != nil {
		t.Fatal(err)
	}
	return g
}

const (
	tab4    = `{"mode":"tablet","level":2,"places":4}`
	tab3    = `{"mode":"tablet","level":2,"places":3}`
	linked4 = `{"mode":"linked","level":2,"places":4}`
	linked3 = `{"mode":"linked","level":2,"places":3}`
)

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

func refuse(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	before, _ := g.Save()
	if err := g.ActFor(seat, json.RawMessage(a)); err == nil {
		t.Fatalf("%s: taken", a)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s: refused, yet the game changed", a)
	}
}

// pass: the place on turn asks a plain question of the next seat, two cards it holds itself.
func pass(t *testing.T, g *state) {
	t.Helper()
	p := g.d.turn
	if err := g.ask(p, g.Hands[p][:2], (p+1)%g.Places, false); err != nil {
		t.Fatal(err)
	}
}

// think plays the tablet's turn now, as the helper does.
func think(g *state) bool {
	job := g.Think()
	if job == nil {
		return false
	}
	if apply := job(context.Background()); apply != nil {
		apply()
	}
	return true
}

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

func lastLine(t *testing.T, g *state, seat int) string {
	t.Helper()
	v := viewOf(t, g, seat)
	if len(v.Lines) == 0 {
		t.Fatal("no line")
	}
	return v.Lines[len(v.Lines)-1]
}

type ruleCase struct {
	place, name string
	f           func(t *testing.T)
}

var ruleCases = []ruleCase{
	{"setup", "four seats hold four cards each and nothing lies open", func(t *testing.T) {
		g := newRandom(t, tab4, 3)
		for _, h := range g.Hands {
			if len(h) != 4 {
				t.Fatal(h)
			}
		}
		if len(g.Open) != 0 {
			t.Fatal(g.Open)
		}
	}},
	{"setup", "three seats hold five cards each and one card lies open", func(t *testing.T) {
		g := newRandom(t, tab3, 4)
		for _, h := range g.Hands {
			if len(h) != 5 {
				t.Fatal(h)
			}
		}
		if len(g.Open) != 1 {
			t.Fatal(g.Open)
		}
	}},
	{"setup", "the answer holds one crew role, one ship part and one thing", func(t *testing.T) {
		for seed := range uint64(50) {
			g := newRandom(t, tab4, seed)
			for k, c := range g.Key {
				if kindOf(c) != k {
					t.Fatal(g.Key)
				}
			}
		}
	}},
	{"setup", "every card is in exactly one place", func(t *testing.T) {
		for seed := range uint64(50) {
			g := newRandom(t, tab3, seed)
			if err := g.valid(); err != nil {
				t.Fatal(err)
			}
		}
	}},
	{"setup", "each card is the answer of its kind often enough, and the hands differ from deal to deal", func(t *testing.T) {
		const deals = 1200
		var key [nCards]int
		var in [maxPlaces][nCards]int
		seen := map[string]bool{}
		for seed := range uint64(deals) {
			g := newRandom(t, tab4, seed+1)
			for _, c := range g.Key {
				key[c]++
			}
			for p, h := range g.Hands {
				for _, c := range h {
					in[p][c]++
				}
			}
			b, _ := json.Marshal(g.Hands)
			seen[string(b)] = true
		}
		for c := range nCards {
			size := firsts[kindOf(c)+1] - firsts[kindOf(c)]
			if key[c]*2*size < deals {
				t.Errorf("%s is the answer %d of %d times", names[c], key[c], deals)
			}
			for p := range 4 {
				if in[p][c] < deals/12 {
					t.Errorf("%s is in hand %d only %d of %d times", names[c], p, in[p][c], deals)
				}
			}
		}
		if len(seen) < deals-5 {
			t.Errorf("%d different deals of %d", len(seen), deals)
		}
	}},
	{"setup", "there are five crew roles, six ship parts and eight things", func(t *testing.T) {
		if firsts[1]-firsts[0] != 5 || firsts[2]-firsts[1] != 6 || firsts[3]-firsts[2] != 8 || len(names) != 19 {
			t.Fatal(firsts)
		}
	}},
	{"setup", "my seat asks first in the first game", func(t *testing.T) {
		g := newRandom(t, tab4, 1)
		if g.d.turn != 0 || !viewOf(t, g, 0).MyTurn {
			t.Fatal(g.d.turn)
		}
	}},
	{"setup", "the person asks first at every deal, alone and on two tablets, and never a seat by chance", func(t *testing.T) {
		for _, opts := range []string{tab4, tab3, linked4, linked3} {
			for seed := range uint64(50) {
				g := newRandom(t, opts, seed)
				if g.Start != 0 || g.d.turn != 0 || g.order(0) != 0 || !viewOf(t, g, 0).MyTurn {
					t.Fatal(opts, seed, g.Start, g.d.turn)
				}
			}
		}
	}},
	{"setup", "each seat has two lanterns, at three and at four seats, whoever starts", func(t *testing.T) {
		for _, opts := range []string{tab4, tab3, linked4, linked3} {
			g := fixed(t, opts)
			for start := range g.Places {
				g.Start = start
				g.reset()
				for p := range maxPlaces {
					want := 2
					if p >= g.Places {
						want = 0
					}
					if g.d.lanterns[p] != want {
						t.Fatal(opts, start, g.d.lanterns)
					}
				}
				if v := viewOf(t, g, 0); len(v.Players) != g.Places || v.Players[g.Places-1].Lanterns != 2 {
					t.Fatal(opts, start, v.Players)
				}
			}
		}
	}},
	{"setup", "the second person sits across the table, or next with three seats", func(t *testing.T) {
		if g := fixed(t, linked4); g.place(1) != 2 || !g.person(2) || g.person(1) || g.person(3) {
			t.Fatal("four")
		}
		if g := fixed(t, linked3); g.place(1) != 1 || g.person(2) {
			t.Fatal("three")
		}
	}},
	{"setup", "the sheet fills itself at Gentle and Fair, at Strong not", func(t *testing.T) {
		for level, want := range map[int]bool{1: true, 2: true, 3: false} {
			g := newRandom(t, `{"mode":"tablet","places":4,"level":`+string(rune('0'+level))+`}`, 1)
			if g.Fill[0] != want {
				t.Fatal(level)
			}
		}
	}},
	{"setup", "the sheet option wins over the level", func(t *testing.T) {
		if g := newRandom(t, `{"mode":"tablet","level":3,"places":4,"fill":true}`, 1); !g.Fill[0] {
			t.Fatal("on")
		}
		if g := newRandom(t, `{"mode":"tablet","level":1,"places":4,"fill":false}`, 1); g.Fill[0] {
			t.Fatal("off")
		}
	}},
	{"setup", "two or five seats are refused", func(t *testing.T) {
		for _, o := range []string{`{"places":2}`, `{"places":5}`, `{"mode":"same"}`, `{"level":4}`, `{"seats":4}`} {
			if _, err := newGame([]byte(o), kit.Rand(1, 1)); err == nil {
				t.Fatal(o)
			}
		}
	}},
	{"setup", "two tablets: two seats, the rest tablet seats", func(t *testing.T) {
		g := fixed(t, linked4)
		if g.Seats() != 2 || g.seatAt(1) != -1 || g.seatAt(3) != -1 {
			t.Fatal(g.Seats())
		}
	}},
	{"question", "a question names two cards", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[0,2],"to":1}`)
	}},
	{"question", "a question names three cards", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[0,7,14],"to":1}`)
		if g.Log[0].Count != 2 {
			t.Fatal(g.Log[0])
		}
	}},
	{"question", "one card is not a question", func(t *testing.T) {
		refuse(t, fixed(t, tab4), 0, `{"ask":[0],"to":1}`)
	}},
	{"question", "four cards are too many", func(t *testing.T) {
		refuse(t, fixed(t, tab4), 0, `{"ask":[0,2,7,14],"to":1}`)
	}},
	{"question", "the same card twice is refused", func(t *testing.T) {
		refuse(t, fixed(t, tab4), 0, `{"ask":[2,2],"to":1}`)
	}},
	{"question", "the cards may be of one kind", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[0,2,3],"to":1}`)
		if g.Log[0].Count != 1 {
			t.Fatal(g.Log[0])
		}
	}},
	{"question", "the answer is how many of the named cards the seat holds", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[3,8,16],"to":2}`)
		if g.Log[0].Count != 3 || !strings.Contains(lastLine(t, g, 0), "holds 3") {
			t.Fatal(g.Log[0], lastLine(t, g, 0))
		}
	}},
	{"question", "a count of none", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[0,6,11],"to":3}`)
		if g.Log[0].Count != 0 {
			t.Fatal(g.Log[0])
		}
	}},
	{"question", "a seat does not ask itself", func(t *testing.T) {
		g := fixed(t, tab4)
		refuse(t, g, 0, `{"ask":[0,6],"to":0}`)
		refuse(t, g, 0, `{"ask":[0,6],"to":4}`)
		refuse(t, g, 0, `{"ask":[0,6]}`)
	}},
	{"question", "a seat that is out still answers", func(t *testing.T) {
		g := fixed(t, tab4)
		g.d.wrong[1] = outAfter
		act(t, g, 0, `{"ask":[2,7],"to":1}`)
		if g.Log[0].Count != 2 {
			t.Fatal(g.Log[0])
		}
	}},
	{"question", "a seat may name its own cards", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[1,5],"to":1}`)
		if g.Log[0].Count != 0 {
			t.Fatal(g.Log[0])
		}
	}},
	{"question", "the count is told to every seat", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 0, `{"ask":[2,7,0],"to":1}`)
		for s := range 2 {
			if l := lastLine(t, g, s); !strings.Contains(l, "asked tablet 1 about ") || !strings.HasSuffix(l, ": holds 2.") {
				t.Fatal(lastLine(t, g, s))
			}
		}
	}},
	{"question", "a card that does not exist is refused", func(t *testing.T) {
		g := fixed(t, tab4)
		refuse(t, g, 0, `{"ask":[0,19],"to":1}`)
		refuse(t, g, 0, `{"ask":[-1,3],"to":1}`)
	}},
	{"question", "a question with a show or an answer in it is refused", func(t *testing.T) {
		g := fixed(t, tab4)
		refuse(t, g, 0, `{"ask":[0,3],"to":1,"show":3}`)
		refuse(t, g, 0, `{"ask":[0,3],"to":1,"answer":[0,6,11]}`)
		refuse(t, g, 0, `{"to":1}`)
		refuse(t, g, 0, `{"lantern":true}`)
	}},
	{"lantern", "with a count of one the card is shown to the asker at once", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[0,2],"to":1,"lantern":true}`)
		if g.Log[0].Shown != stoker || g.d.lanterns[0] != 1 || g.d.step != stepAsk {
			t.Fatal(g.Log[0], g.d.lanterns)
		}
		if !strings.Contains(lastLine(t, g, 0), "You saw the stoker") {
			t.Fatal(lastLine(t, g, 0))
		}
	}},
	{"lantern", "with a count of none the lantern stays", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[0,6],"to":1,"lantern":true}`)
		if g.d.lanterns[0] != 2 || !strings.Contains(lastLine(t, g, 0), "The lantern stays") {
			t.Fatal(g.d.lanterns)
		}
	}},
	{"lantern", "with a count of two the asked person picks the card", func(t *testing.T) {
		g := fixed(t, tab4)
		g.d.turn = 1
		if err := g.ask(1, []int{mate, bridge, kettle}, 0, true); err != nil {
			t.Fatal(err)
		}
		v := viewOf(t, g, 0)
		if g.d.step != stepShow || !v.MyTurn || !slices.Equal(v.CanShow, []int{mate, bridge}) {
			t.Fatal(g.d.step, v.CanShow)
		}
		act(t, g, 0, `{"show":5}`)
		if g.Log[0].Shown != bridge || g.d.lanterns[1] != 1 || g.d.turn != 2 {
			t.Fatal(g.Log[0], g.d.turn)
		}
	}},
	{"lantern", "a card the seat does not hold can not be shown", func(t *testing.T) {
		g := fixed(t, tab4)
		g.d.turn = 1
		_ = g.ask(1, []int{mate, bridge, kettle}, 0, true)
		refuse(t, g, 0, `{"show":11}`)
	}},
	{"lantern", "a card that was not named can not be shown", func(t *testing.T) {
		g := fixed(t, tab4)
		g.d.turn = 1
		_ = g.ask(1, []int{mate, bridge, kettle}, 0, true)
		refuse(t, g, 0, `{"show":12}`)
	}},
	{"lantern", "only the asked seat shows", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 0, `{"ask":[3,8,0],"to":2,"lantern":true}`)
		if g.d.step != stepShow {
			t.Fatal(g.d.step)
		}
		refuse(t, g, 0, `{"show":3}`)
		act(t, g, 1, `{"show":8}`)
	}},
	{"lantern", "without a lantern left none is used", func(t *testing.T) {
		g := fixed(t, tab4)
		g.d.lanterns[0] = 0
		refuse(t, g, 0, `{"ask":[0,2],"to":1,"lantern":true}`)
	}},
	{"lantern", "a lantern is spent only when a card is shown", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 0, `{"ask":[3,8,0],"to":2,"lantern":true}`)
		if g.d.lanterns[0] != 2 {
			t.Fatal(g.d.lanterns)
		}
		act(t, g, 1, `{"show":3}`)
		if g.d.lanterns[0] != 1 {
			t.Fatal(g.d.lanterns)
		}
	}},
	{"lantern", "a tablet seat shows at once, a card it showed the asker before", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[3,8,0],"to":2,"lantern":true}`)
		first := g.Log[0].Shown
		for g.d.turn != 0 {
			pass(t, g)
		}
		act(t, g, 0, `{"ask":[3,8,0],"to":2,"lantern":true}`)
		if first < 0 || g.Log[len(g.Log)-1].Shown != first {
			t.Fatal(first, g.Log)
		}
	}},
	{"lantern", "the shown card is in no other seat's view", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 0, `{"ask":[2,7,0],"to":1,"lantern":true}`)
		shown := names[g.Log[0].Shown]
		b, _ := json.Marshal(g.ViewFor(1))
		if strings.Contains(strings.ToLower(string(b)), "you saw") || viewOf(t, g, 1).Last.Shown != -2 {
			t.Fatal(string(b))
		}
		if !strings.Contains(lastLine(t, g, 0), strings.ToLower(shown)) {
			t.Fatal(lastLine(t, g, 0))
		}
	}},
	{"lantern", "while a card is to show nobody asks", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 0, `{"ask":[3,8,0],"to":2,"lantern":true}`)
		refuse(t, g, 0, `{"ask":[3,8],"to":1}`)
		refuse(t, g, 0, `{"answer":[0,6,11]}`)
	}},
	{"answer", "the right answer wins and ends the game", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"answer":[0,6,11]}`)
		if over, w := g.Outcome(); !over || w != 0 || viewOf(t, g, 0).Result != "win" || g.Wins[0] != 1 {
			t.Fatal(over, w)
		}
	}},
	{"answer", "a wrong answer is told to all", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 0, `{"answer":[0,6,12]}`)
		if !strings.Contains(lastLine(t, g, 1), "named Cook · Galley · Bucket: wrong") {
			t.Fatal(lastLine(t, g, 1))
		}
	}},
	{"answer", "a wrong answer puts the seat in the brig for two turns", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"answer":[0,6,12]}`)
		if g.d.brig[0] != 2 || g.over() {
			t.Fatal(g.d.brig)
		}
		for range 3 {
			pass(t, g)
		}
		if g.d.turn != 1 || g.d.brig[0] != 1 {
			t.Fatal(g.d.turn, g.d.brig)
		}
		for range 3 {
			pass(t, g)
		}
		if g.d.turn != 1 || g.d.brig[0] != 0 {
			t.Fatal(g.d.turn, g.d.brig)
		}
		for range 3 {
			pass(t, g)
		}
		if g.d.turn != 0 {
			t.Fatal(g.d.turn)
		}
	}},
	{"answer", "a second wrong answer puts the seat out", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"answer":[0,6,12]}`)
		for g.d.turn != 0 {
			pass(t, g)
		}
		act(t, g, 0, `{"answer":[0,6,13]}`)
		if !g.out(0) || g.d.brig[0] != 0 || !strings.Contains(lastLine(t, g, 0), "You are out") {
			t.Fatal(g.d.wrong, lastLine(t, g, 0))
		}
		for range 8 {
			if g.d.turn == 0 {
				t.Fatal("out, yet on turn")
			}
			pass(t, g)
		}
	}},
	{"answer", "a seat that is out still answers; the tablet shows its card at once", func(t *testing.T) {
		g := fixed(t, linked4)
		putOut(t, g, 2, 0)
		act(t, g, 0, `{"ask":[3,8],"to":2,"lantern":true}`)
		e := g.Log[len(g.Log)-1]
		if g.d.step != stepAsk || e.Count != 2 || (e.Shown != deckhand && e.Shown != cargo) || g.d.lanterns[0] != 1 {
			t.Fatal(g.d.step, e)
		}
		refuse(t, g, 1, `{"show":8}`)
		if l := lastLine(t, g, 1); !strings.HasSuffix(l, "They saw the "+low(e.Shown)+".") {
			t.Fatal(l)
		}
		if l := lastLine(t, g, 0); !strings.HasSuffix(l, "You saw the "+low(e.Shown)+".") {
			t.Fatal(l)
		}
	}},
	{"answer", "the page of a person who is out says which card the tablet showed, and to whom", func(t *testing.T) {
		g := fixed(t, linked4)
		putOut(t, g, 2, 1)
		if err := g.ask(1, []int{deckhand, cargo, kettle}, 2, true); err != nil {
			t.Fatal(err)
		}
		e := g.Log[len(g.Log)-1]
		if g.d.step != stepAsk || e.Shown < 0 {
			t.Fatal(g.d.step, e)
		}
		if l := lastLine(t, g, 1); !strings.HasSuffix(l, "Tablet 1 saw the "+low(e.Shown)+".") {
			t.Fatal(l)
		}
		l := lastLine(t, g, 0)
		if strings.Contains(l, "saw the") || !strings.HasSuffix(l, "One card shown.") {
			t.Fatal(l)
		}
		if v := viewOf(t, g, 0); v.Last == nil || v.Last.Shown != -2 || len(v.CanShow) != 0 {
			t.Fatal(v.Last)
		}
	}},
	{"answer", "an answer names who, where and in what, in that order", func(t *testing.T) {
		g := fixed(t, tab4)
		refuse(t, g, 0, `{"answer":[6,0,11]}`)
		refuse(t, g, 0, `{"answer":[0,1,11]}`)
		refuse(t, g, 0, `{"answer":[0,6,19]}`)
	}},
	{"answer", "an answer of two cards is refused", func(t *testing.T) {
		refuse(t, fixed(t, tab4), 0, `{"answer":[0,6]}`)
	}},
	{"answer", "an answer in another seat's turn is refused", func(t *testing.T) {
		g := fixed(t, linked4)
		refuse(t, g, 1, `{"answer":[0,6,11]}`)
		pass(t, g)
		refuse(t, g, 0, `{"answer":[0,6,11]}`)
	}},
	{"answer", "after a wrong answer with two cards sure, the third is not the answer", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"answer":[0,6,12]}`)
		k := g.knowFor(1)
		m := k.start()
		m[cook], m[galley] = ansBit, ansBit
		m, _ = k.deduce(m, true)
		if m[bucket]&ansBit != 0 {
			t.Fatal(m[bucket])
		}
	}},
	{"turn", "the turn passes round the table", func(t *testing.T) {
		g := fixed(t, tab4)
		for want := 1; want <= 5; want++ {
			pass(t, g)
			if g.d.turn != want%4 {
				t.Fatal(g.d.turn)
			}
		}
	}},
	{"turn", "a question out of turn is refused", func(t *testing.T) {
		g := fixed(t, linked4)
		refuse(t, g, 1, `{"ask":[0,3],"to":1}`)
		pass(t, g)
		refuse(t, g, 0, `{"ask":[0,3],"to":1}`)
	}},
	{"turn", "the last seat left plays on alone", func(t *testing.T) {
		g := fixed(t, tab4)
		g.d.wrong = [maxPlaces]int{0, outAfter, outAfter, outAfter}
		pass(t, g)
		if g.over() || g.d.turn != 0 {
			t.Fatal(g.d.turn)
		}
	}},
	{"turn", "when every seat is out nobody wins", func(t *testing.T) {
		g := fixed(t, tab4)
		g.d.wrong = [maxPlaces]int{1, outAfter, outAfter, outAfter}
		act(t, g, 0, `{"answer":[0,6,12]}`)
		if !g.over() || g.d.end != endOut || viewOf(t, g, 0).Result != "draw" {
			t.Fatal(g.d.end)
		}
	}},
	{"turn", "a seat in the brig is skipped and the turn goes on", func(t *testing.T) {
		g := fixed(t, tab4)
		g.d.brig[1] = 1
		pass(t, g)
		if g.d.turn != 2 || g.d.brig[1] != 0 {
			t.Fatal(g.d.turn)
		}
	}},
	{"end", "the tide ends the game after ten rounds", func(t *testing.T) {
		g := fixed(t, tab4)
		for range tide*4 - 1 {
			pass(t, g)
		}
		if k := g.knowFor(g.d.turn); g.over() || !k.lastChance() {
			t.Fatal("over early")
		}
		pass(t, g)
		if !g.over() || g.d.end != endTide || g.d.winner != -1 || len(g.Log) != 40 {
			t.Fatal(g.d.end, len(g.Log))
		}
		if !strings.Contains(viewOf(t, g, 0).Status, "tide") {
			t.Fatal(viewOf(t, g, 0).Status)
		}
	}},
	{"end", "at the end every seat sees the answer and each sheet", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 0, `{"answer":[0,6,11]}`)
		for s := range 2 {
			v := viewOf(t, g, s)
			if !slices.Equal(v.Key, []int{0, 6, 11}) || len(v.Ends) != 4 || !strings.HasPrefix(v.Status, "The answer: Cook · Galley · Kettle.") {
				t.Fatal(v.Key, v.Status)
			}
		}
	}},
	{"end", "before the end the answer is in no view", func(t *testing.T) {
		g := fixed(t, linked4)
		for s := range 2 {
			if len(viewOf(t, g, s).Key) != 0 {
				t.Fatal(s)
			}
		}
	}},
	{"end", "a new game deals again and the next seat asks first", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"answer":[0,6,11]}`)
		act(t, g, 0, `{"again":true}`)
		if g.over() || g.Start != 1 || g.d.turn != 1 || len(g.Log) != 0 || g.Wins[0] != 1 {
			t.Fatal(g.Start, g.d.turn)
		}
		if g.d.lanterns != [maxPlaces]int{2, 2, 2, 2} {
			t.Fatal(g.d.lanterns)
		}
	}},
	{"end", "a new game before the end is refused", func(t *testing.T) {
		refuse(t, fixed(t, tab4), 0, `{"again":true}`)
	}},
	{"end", "on two tablets a new game needs both", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 0, `{"answer":[0,6,11]}`)
		act(t, g, 0, `{"again":true}`)
		if !g.over() || !viewOf(t, g, 1).TheyAgain {
			t.Fatal("dealt")
		}
		act(t, g, 1, `{"again":true}`)
		if g.over() {
			t.Fatal("not dealt")
		}
	}},
	{"end", "a tablet seat's win counts for the tablet", func(t *testing.T) {
		g := fixed(t, tab4)
		pass(t, g)
		if err := g.guess(1, []int{cook, galley, kettle}); err != nil {
			t.Fatal(err)
		}
		g.won()
		if over, w := g.Outcome(); !over || w != 1 || g.Wins[1] != 1 || viewOf(t, g, 0).Result != "loss" {
			t.Fatal(over, w)
		}
	}},
	{"end", "on two tablets a tablet seat's win is no person's", func(t *testing.T) {
		g := fixed(t, linked4)
		pass(t, g)
		_ = g.guess(1, []int{cook, galley, kettle})
		if over, w := g.Outcome(); !over || w != -1 {
			t.Fatal(over, w)
		}
	}},
	{"sheet", "a tap marks holds, not, maybe or nothing", func(t *testing.T) {
		g := fixed(t, `{"mode":"tablet","level":3,"places":4}`)
		for _, m := range []int{1, 2, 3, 0} {
			act(t, g, 0, `{"mark":[11,2,`+string(rune('0'+m))+`]}`)
			if v := viewOf(t, g, 0); v.Sheet[kettle][2] != m {
				t.Fatal(v.Sheet[kettle])
			}
		}
	}},
	{"sheet", "a bad mark is refused", func(t *testing.T) {
		g := fixed(t, tab4)
		refuse(t, g, 0, `{"mark":[19,1,1]}`)
		refuse(t, g, 0, `{"mark":[1,4,1]}`)
		refuse(t, g, 0, `{"mark":[1,1,4]}`)
		refuse(t, g, 0, `{"mark":[1,1]}`)
	}},
	{"sheet", "the sheet fills in my own cards and that the others do not hold them", func(t *testing.T) {
		v := viewOf(t, fixed(t, tab4), 0)
		if !slices.Equal(v.Sheet[mate], []int{4, 5, 5, 5}) || v.Sheet[cook][0] != 5 || v.Sheet[cook][1] != 0 {
			t.Fatal(v.Sheet[mate], v.Sheet[cook])
		}
	}},
	{"sheet", "with the sheet by hand nothing fills in", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"fill":false}`)
		v := viewOf(t, g, 0)
		for _, row := range v.Sheet {
			for _, x := range row {
				if x != 0 {
					t.Fatal(row)
				}
			}
		}
	}},
	{"sheet", "a count of none fills in that the seat holds none of them", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[0,6,11],"to":3}`)
		v := viewOf(t, g, 0)
		for _, c := range []int{cook, galley, kettle} {
			if v.Sheet[c][3] != 5 {
				t.Fatal(c, v.Sheet[c])
			}
		}
	}},
	{"sheet", "a count of all fills in that the seat holds them all", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[3,8,16],"to":2}`)
		v := viewOf(t, g, 0)
		for _, c := range []int{deckhand, cargo, toolbox} {
			if !slices.Equal(v.Sheet[c], []int{5, 5, 4, 5}) {
				t.Fatal(c, v.Sheet[c])
			}
		}
	}},
	{"sheet", "a seat whose whole hand is known holds no other card", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[3,8,16],"to":2}`)
		for g.d.turn != 0 {
			pass(t, g)
		}
		act(t, g, 0, `{"ask":[17,0],"to":2,"lantern":true}`)
		v := viewOf(t, g, 0)
		if v.Sheet[net][2] != 4 || v.Sheet[cook][2] != 5 || v.Sheet[kettle][2] != 5 {
			t.Fatal(v.Sheet[net], v.Sheet[cook])
		}
	}},
	{"sheet", "the open card's row stays empty", func(t *testing.T) {
		v := viewOf(t, fixed(t, tab3), 0)
		if !slices.Equal(v.Sheet[radio], []int{0, 0, 0}) || !slices.Equal(v.Open, []int{radio}) {
			t.Fatal(v.Sheet[radio])
		}
	}},
	{"sheet", "marks go in out of turn and at the end", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 1, `{"mark":[0,1,2]}`)
		act(t, g, 0, `{"answer":[0,6,11]}`)
		act(t, g, 1, `{"mark":[0,1,1]}`)
	}},
	{"sheet", "marks and the fill switch do not stop a tablet seat's move", func(t *testing.T) {
		g := fixed(t, tab4)
		pass(t, g)
		job := g.Think()
		act(t, g, 0, `{"mark":[0,1,2]}`)
		act(t, g, 0, `{"fill":false}`)
		job(context.Background())()
		if g.d.turn != 2 {
			t.Fatal(g.d.turn)
		}
	}},
	{"sheet", "the sheet sees the answer card when every seat is ruled out", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[0,1],"to":3}`)
		pass(t, g)
		pass(t, g)
		pass(t, g)
		act(t, g, 0, `{"ask":[0,1],"to":1}`)
		pass(t, g)
		pass(t, g)
		pass(t, g)
		act(t, g, 0, `{"ask":[0,1],"to":2}`)
		if v := viewOf(t, g, 0); !slices.Equal(v.Sheet[cook], []int{5, 5, 5, 5}) {
			t.Fatal(v.Sheet[cook])
		}
	}},
	{"view", "the first game shows its lines until they are closed", func(t *testing.T) {
		g := fixed(t, tab4)
		if !viewOf(t, g, 0).Teach {
			t.Fatal("no lines")
		}
		act(t, g, 0, `{"taught":true}`)
		if viewOf(t, g, 0).Teach {
			t.Fatal("lines")
		}
	}},
	{"view", "the invitation says the seats, the level and the sheet", func(t *testing.T) {
		got := HomeRules(json.RawMessage(`{"mode":"linked","level":3,"places":3,"fill":false}`))
		if got != "Rules: 3 seats · tablet seats at Strong · sheet by hand" {
			t.Fatal(got)
		}
	}},
	{"view", "the seats are counted from me", func(t *testing.T) {
		g := fixed(t, linked4)
		v := viewOf(t, g, 1)
		if v.Players[0].Name != "You" || v.Players[2].Name != "They" || v.Players[1].Name != "Tablet 2" || v.Turn != 2 {
			t.Fatal(v.Players)
		}
	}},
	{"view", "my hand and the open cards are on my screen", func(t *testing.T) {
		v := viewOf(t, fixed(t, tab3), 0)
		if !slices.Equal(v.Mine, []int{mate, bridge, bucket, boot, barrel}) || len(v.Hand) != 0 {
			t.Fatal(v.Mine)
		}
	}},
	{"save", "a save loads to the same views", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 0, `{"ask":[3,8,0],"to":2,"lantern":true}`)
		act(t, g, 1, `{"mark":[0,1,2]}`)
		b, _ := g.Save()
		h, err := load(b)
		if err != nil {
			t.Fatal(err)
		}
		for s := range 2 {
			x, _ := json.Marshal(g.ViewFor(s))
			y, _ := json.Marshal(h.(*state).ViewFor(s))
			if string(x) != string(y) {
				t.Fatal(string(x), string(y))
			}
		}
	}},
	{"save", "a save with a false count is refused", func(t *testing.T) {
		g := fixed(t, tab4)
		act(t, g, 0, `{"ask":[3,8,0],"to":2}`)
		b, _ := g.Save()
		b = []byte(strings.Replace(string(b), `"count":2`, `"count":1`, 1))
		if _, err := load(b); err == nil {
			t.Fatal("loaded")
		}
	}},
	{"save", "a save with a card twice is refused", func(t *testing.T) {
		g := fixed(t, tab4)
		b, _ := g.Save()
		b = []byte(strings.Replace(string(b), `"key":[0,6,11]`, `"key":[1,6,11]`, 1))
		if _, err := load(b); err == nil {
			t.Fatal("loaded")
		}
	}},
	{"tablet", "a tablet seat plays its turn", func(t *testing.T) {
		g := fixed(t, tab4)
		pass(t, g)
		if !think(g) || g.d.turn != 2 || len(g.Log) != 2 {
			t.Fatal(g.d.turn)
		}
	}},
	{"tablet", "the tablet does not move in a person's turn", func(t *testing.T) {
		if g := fixed(t, tab4); g.Think() != nil {
			t.Fatal("moved")
		}
	}},
	{"tablet", "a tablet seat's move is dropped when the game moved meanwhile", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 0, `{"ask":[1,5],"to":2}`)
		job := g.Think()
		g.Moves++
		job(context.Background())()
		if g.d.turn != 1 || len(g.Log) != 1 {
			t.Fatal(g.d.turn)
		}
	}},
}

// putOut: place p names two wrong answers in its turns, the others pass, until p is out; then the turn passes
// on to place next.
func putOut(t *testing.T, g *state, p, next int) {
	t.Helper()
	for i := 0; !g.out(p); i++ {
		if i > 40 {
			t.Fatal("not out")
		}
		if g.d.turn != p {
			pass(t, g)
			continue
		}
		w := slices.Clone(g.Key[:])
		w[0] = (w[0] + 1) % nWho
		if err := g.guess(p, w); err != nil {
			t.Fatal(err)
		}
	}
	for g.d.turn != next {
		pass(t, g)
	}
}

// newRandom: a new game from options and a seed.
func newRandom(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame([]byte(opts), kit.Rand(seed, 99))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

// TestRules plays the rule table: each case is one rule in the game's own words.
func TestRules(t *testing.T) {
	if len(ruleCases) < 50 {
		t.Fatalf("%d cases, want 50 or more", len(ruleCases))
	}
	seen := map[string]bool{}
	for _, c := range ruleCases {
		if seen[c.name] {
			t.Fatalf("twice: %s", c.name)
		}
		seen[c.name] = true
		t.Run(c.place+"/"+c.name, c.f)
	}
}
