package war

import (
	"encoding/json"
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
	s := g.(*state)
	s.rnd = kit.Rand(seed, 2) // a linked game deals from a secure source; tests want the same deal each run
	s.deal()
	return s
}

func refused(t *testing.T, g *state, seat int, a, want string) {
	t.Helper()
	before, _ := g.Save()
	err := g.ActFor(seat, json.RawMessage(a))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("seat %d %s: got %v, want an error with %q", seat, a, err, want)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s changed the game although it was refused", a)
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

// set puts known hands and piles in place (pile tops last). The rest of the deck goes to the won piles, half
// each, so the whole deck is in play and a save loads.
func set(g *state, h0, h1, p0, p1 string) {
	g.Hands = [2][]cards.Card{parse(h0), parse(h1)}
	g.Piles = [2][]cards.Card{parse(p0), parse(p1)}
	rest := []cards.Card{}
	for _, c := range cards.Deck52() {
		in := false
		for s := range 2 {
			in = in || cards.Has(g.Hands[s], c) || cards.Has(g.Piles[s], c)
		}
		if !in {
			rest = append(rest, c)
		}
	}
	g.Won = [2][]cards.Card{rest[: len(rest)/2 : len(rest)/2], append([]cards.Card{}, rest[len(rest)/2:]...)}
	g.Pot, g.Chosen, g.Seen, g.War = [2][]cards.Card{{}, {}}, [2]int{-1, -1}, []cards.Card{}, false
	g.Battles, g.Over, g.Winner, g.Moves = 0, false, -1, 0
	g.Up, g.Down, g.Taker = [2][]cards.Card{{}, {}}, [2]int{}, -1
}

// index finds a card in a side's hand.
func index(g *state, s int, c string) int {
	for i, h := range g.Hands[s] {
		if h == parse(c)[0] {
			return i
		}
	}
	panic(c)
}

func play(t *testing.T, g *state, seat int, c string) {
	t.Helper()
	act(t, g, seat, `{"turn":true,"card":`+string(rune('0'+index(g, seat, c)))+`}`)
}

func deckOK(t *testing.T, g *state) {
	t.Helper()
	var all [][]cards.Card
	for s := range 2 {
		all = append(all, g.Piles[s], g.Hands[s], g.Won[s], g.Pot[s])
	}
	if err := cards.Check(cards.Deck52(), true, all...); err != nil {
		t.Fatal(err)
	}
}

// The secrecy test: in linked games played to the end and into the next game, the encoded view of each seat
// holds no face but its own hand and the cards face up on the table. The other seat's view does not change
// with the card a seat chose, only with the fact that it chose.
func TestSecrecy(t *testing.T) {
	wars, draws := 0, 0
	for n := range 40 {
		g := mk(t, `{"mode":"linked","level":1}`, uint64(n))
		steps, games := 0, 0
		check := func(stage string) {
			for seat := range 2 {
				open := append(append(append([]cards.Card{}, g.Hands[seat]...), g.Up[0]...), g.Up[1]...)
				hidden := []cards.Card{}
				for _, c := range cards.Deck52() {
					if !cards.Has(open, c) {
						hidden = append(hidden, c)
					}
				}
				b, err := json.Marshal(g.ViewFor(seat))
				if err != nil {
					t.Fatal(err)
				}
				if leak := cards.Leaks(b, hidden); len(leak) > 0 {
					t.Fatalf("game %d, %s, step %d: seat %d sees %v\n%s", n, stage, steps, seat, leak, b)
				}
				if err := CheckView(b); err != nil {
					t.Fatalf("game %d step %d: seat %d view fails its own check: %v\n%s", n, steps, seat, err, b)
				}
			}
		}
		check("deal")
		for games < 2 {
			if steps++; steps > 8*half {
				t.Fatalf("game %d does not end", n)
			}
			if g.Over {
				check("end")
				games++
				if g.Winner < 0 {
					draws++
				}
				deckOK(t, g)
				for seat := range 2 {
					act(t, g, seat, `{"again":true}`)
					check("again")
				}
				continue
			}
			// The seats choose in either order; the first one to choose waits. Its choice does not show.
			first := (n + steps) % 2
			var seen []string
			for i := range g.Hands[first] {
				c := *g
				c.Hands = [2][]cards.Card{append([]cards.Card{}, g.Hands[0]...), append([]cards.Card{}, g.Hands[1]...)}
				if err := c.ActFor(first, json.RawMessage(`{"turn":true,"card":`+string(rune('0'+i))+`}`)); err != nil {
					t.Fatal(err)
				}
				b, _ := json.Marshal(c.ViewFor(1 - first))
				seen = append(seen, string(b))
			}
			for _, s := range seen {
				if s != seen[0] {
					t.Fatalf("game %d: the other seat's view shows which card was chosen:\n%s\n%s", n, seen[0], s)
				}
			}
			act(t, g, first, `{"turn":true,"card":`+string(rune('0'+(steps%len(g.Hands[first]))))+`}`)
			check("one chose")
			refused(t, g, first, `{"turn":true}`, "wait for the other")
			act(t, g, 1-first, `{"turn":true,"card":`+string(rune('0'+(n%len(g.Hands[1-first]))))+`}`)
			if g.War {
				wars++
			}
			check("battle")
			deckOK(t, g)
		}
	}
	if wars == 0 {
		t.Fatal("no war in 80 games")
	}
	t.Logf("40 linked games, 2 games each, both views checked after every choice; %d wars, %d draws", wars, draws)
}

// Seats that may not act, and actions that name no card of the hand, change nothing.
func TestHostileSeats(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 1)
	set(g, "2C 9S 5H", "3D 4H 6C", "7C", "8D")
	refused(t, g, 0, `{"side":1,"turn":true}`, "unknown action")
	refused(t, g, 0, `{"turn":true,"again":true}`, "unknown action")
	refused(t, g, 0, `{}`, "unknown action")
	refused(t, g, 0, `{"again":true}`, "not over")
	refused(t, g, 0, `{"turn":true,"card":3}`, "no such card")
	refused(t, g, 0, `{"turn":true,"card":-1}`, "no such card")
	refused(t, g, 0, `{"turn":true,"card":"x"}`, "unknown action")
	refused(t, g, 0, `{"turn":true,"peek":1}`, "unknown action")
	refused(t, g, 2, `{"turn":true}`, "")
	refused(t, g, -1, `{"turn":true}`, "")
	act(t, g, 0, `{"turn":true,"card":1}`)
	refused(t, g, 0, `{"turn":true,"card":0}`, "wait for the other")
	if v := viewOf(t, g, 0); v.IChose != 1 || v.MyTurn {
		t.Fatalf("seat 0 after choosing: %+v", v)
	}
	if v := viewOf(t, g, 1); !v.TheyChose || v.IChose != -1 || !v.MyTurn || len(v.TheirUp) != 0 || len(v.Hand) != 3 {
		t.Fatalf("seat 1 after seat 0 chose: %+v", v)
	}
	// A seat's view holds its own hand only.
	if v := viewOf(t, g, 1); v.Hand[0] != parse("3D")[0] || v.TheirCount != 3 {
		t.Fatalf("seat 1's hand: %+v", v.Hand)
	}
	// Against the tablet, seat 1 is the tablet's and takes no action.
	g = mk(t, `{"mode":"tablet","level":2}`, 1)
	refused(t, g, 1, `{"turn":true}`, "")
	g = mk(t, `{"mode":"same","level":1}`, 1)
	refused(t, g, 1, `{"turn":true}`, "")
}

func TestBattle(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 1)
	set(g, "2C 9S 5H", "3D 4H 6C", "7C", "8D")
	won0 := len(g.Won[0])
	play(t, g, 0, "9S")
	play(t, g, 1, "4H")
	// 9S beats 4H: seat 0 takes both; both hands fill up from the piles.
	v := viewOf(t, g, 0)
	if g.Taker != 0 || v.Took != 1 || v.MyWon != won0+2 || v.MyUp[0] != parse("9S")[0] ||
		v.TheirUp[0] != parse("4H")[0] || v.Said != "You take 2 cards." || viewOf(t, g, 1).Said != "They take 2 cards." ||
		len(g.Hands[0]) != 3 || g.Hands[0][2] != parse("7C")[0] || g.Hands[1][2] != parse("8D")[0] || v.MyPile != 0 || g.Battles != 1 {
		t.Fatalf("after 9S against 4H: hands %v, view %+v", g.Hands, v)
	}
	if !cards.Has(g.Won[0], parse("9S")[0]) || !cards.Has(g.Won[0], parse("4H")[0]) {
		t.Fatal("the taken cards are not on the taker's won pile")
	}
	deckOK(t, g)
	// The ace is the highest card.
	if high(parse("AS")[0]) <= high(parse("KS")[0]) {
		t.Fatal("the ace is not high")
	}
}

func TestWar(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 2)
	// 7S against 7H; three down each from the piles, then KC against 5D from the hands.
	set(g, "7S KC 2C", "7H 5D 3H", "3S 4S 6S 8S", "8H 9H TH JH")
	won0 := len(g.Won[0])
	play(t, g, 0, "7S")
	play(t, g, 1, "7H")
	v := viewOf(t, g, 1)
	if !g.War || g.Taker != -1 || g.Down != [2]int{3, 3} || !v.War || v.Said != "War! Choose another card to break the tie." ||
		len(g.Hands[0]) != 2 || len(g.Piles[0]) != 1 || v.Took != 0 {
		t.Fatalf("a war: war %v down %v said %q hands %v", g.War, g.Down, v.Said, g.Hands)
	}
	// The face-down cards of the war show to nobody.
	for seat := range 2 {
		b, _ := json.Marshal(g.ViewFor(seat))
		if leak := cards.Leaks(b, parse("4S 6S 8S 9H TH JH")); len(leak) > 0 {
			t.Fatalf("seat %d sees the war's face-down cards %v", seat, leak)
		}
	}
	play(t, g, 1, "5D")
	play(t, g, 0, "KC")
	v = viewOf(t, g, 1)
	if g.War || g.Taker != 0 || len(g.Won[0]) != won0+10 || v.Said != "War! They take 10 cards." || v.Took != 2 || g.Battles != 1 {
		t.Fatalf("after the war: taker %d said %q won %d", g.Taker, v.Said, len(g.Won[0])-won0)
	}
	// The hands fill up again: 2C and 3S for seat 0.
	if len(g.Hands[0]) != 2 || g.Hands[0][1] != parse("3S")[0] || len(g.Piles[0]) != 0 {
		t.Fatalf("after the war the hand is %v, the pile %v", g.Hands[0], g.Piles[0])
	}
	deckOK(t, g)
}

// The last cards are equal and no card is left to break the tie: each keeps its own, and the game ends.
func TestWarWithoutCards(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 3)
	set(g, "8S", "8H", "", "")
	g.Won = [2][]cards.Card{g.Won[0][:24], append(g.Won[0][24:], g.Won[1]...)}
	play(t, g, 0, "8S")
	play(t, g, 1, "8H")
	if !g.Over || g.Winner != 1 || !cards.Has(g.Won[0], parse("8S")[0]) || !cards.Has(g.Won[1], parse("8H")[0]) || g.Wins[1] != 1 {
		t.Fatalf("an equal last battle: over %v winner %d", g.Over, g.Winner)
	}
	if v := viewOf(t, g, 0); v.Said != "Equal, and no card left: each keeps its own cards." || v.Result != "loss" ||
		v.Status != "They win, 27 cards to 25." || len(v.Hand) != 0 {
		t.Fatalf("the end: %q %q %q", v.Said, v.Result, v.Status)
	}
	refused(t, g, 0, `{"turn":true}`, "over")
	act(t, g, 0, `{"again":true}`)
	if !g.Over {
		t.Fatal("a new game started on one wish")
	}
	act(t, g, 1, `{"again":true}`)
	if g.Over || len(g.Hands[0]) != 3 || len(g.Piles[0]) != 23 || len(g.Won[0]) != 0 {
		t.Fatalf("again: over %v, hand %d pile %d", g.Over, len(g.Hands[0]), len(g.Piles[0]))
	}
}

// The game ends when every card was played, after at most 26 battles; the taker of more cards wins.
func TestEnd(t *testing.T) {
	ends := map[int]int{}
	for n := range 60 {
		g := mk(t, `{"mode":"tablet","level":3}`, uint64(n))
		for range 4 * half {
			if g.Over {
				break
			}
			act(t, g, 0, `{"turn":true,"card":`+string(rune('0'+n%len(g.Hands[0])))+`}`)
		}
		if !g.Over || g.Battles > half || len(g.Won[0])+len(g.Won[1]) != cards.Size {
			t.Fatalf("game %d: over %v after %d battles, won %d+%d", n, g.Over, g.Battles, len(g.Won[0]), len(g.Won[1]))
		}
		w := -1
		if len(g.Won[0]) > len(g.Won[1]) {
			w = 0
		} else if len(g.Won[1]) > len(g.Won[0]) {
			w = 1
		}
		if g.Winner != w {
			t.Fatalf("game %d: winner %d with %d to %d", n, g.Winner, len(g.Won[0]), len(g.Won[1]))
		}
		ends[g.Winner]++
		data, _ := g.Save()
		if _, err := load(data); err != nil {
			t.Fatalf("a finished game does not load: %v", err)
		}
	}
	t.Logf("60 games against level 3: %v (winner: -1 draw, 0 you, 1 the tablet)", ends)
}

func TestTablet(t *testing.T) {
	g := mk(t, `{}`, 5)
	if g.Mode != cards.Tablet || g.Level != 2 || g.Seats() != 1 {
		t.Fatalf("default: mode %v level %d seats %d", g.Mode, g.Level, g.Seats())
	}
	set(g, "9S 2D 3D", "4H 5H 6H", "", "")
	play(t, g, 0, "9S") // the tablet lays its card with yours
	v := viewOf(t, g, 0)
	if g.Battles != 1 || v.Said != "You take 2 cards." || v.IChose != -1 || !v.MyTurn || len(v.Hand) != 2 {
		t.Fatalf("against the tablet: %+v", v)
	}
	set(g, "2D", "9S", "", "")
	play(t, g, 0, "2D")
	if v := viewOf(t, g, 0); v.Said != "The tablet takes 2 cards." || !g.Over {
		t.Fatalf("the tablet wins a battle: %q", v.Said)
	}
	for _, o := range []string{`{"level":0}`, `{"level":4}`, `{"mode":"room"}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Fatalf("%s accepted", o)
		}
	}
}

// The tablet chooses from what it knows: the same hand, the same open cards and the same war give the same card,
// whatever the player chose; at level 2 and 3 its card makes sense.
func TestTabletChooses(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":3}`, 6)
	set(g, "2C 3C 4C", "KS 5H AD", "", "")
	for i := range 3 {
		g.Chosen = [2]int{i, -1}
		if c := g.choose(1); g.Hands[1][c] != parse("5H")[0] {
			t.Fatalf("level 3, a plain battle, nothing seen: it plays %v, not the lowest likely winner 5H", g.Hands[1][c])
		}
	}
	g.Chosen = [2]int{-1, -1}
	g.War = true
	if c := g.choose(1); g.Hands[1][c] != parse("AD")[0] {
		t.Fatalf("level 3 in a war plays %v, not the ace", g.Hands[1][c])
	}
	// Once the other aces, kings and queens were shown, a queen surely wins a war, and is cheaper than an ace.
	set(g, "2C 3C 4C", "QS 5H AD", "", "")
	g.Seen = parse("AS AH AC KS KH KD KC QH QD QC")
	g.War = true
	if c := g.choose(1); g.Hands[1][c] != parse("QS")[0] {
		t.Fatalf("level 3 with every ace and king seen plays %v in a war, not the queen", g.Hands[1][c])
	}
	// A card that likely loses is given up in a plain battle.
	g.War = false
	set(g, "2C 3C 4C", "2S QH KD", "", "")
	if c := g.choose(1); g.Hands[1][c] != parse("2S")[0] {
		t.Fatalf("level 3 keeps its two: plays %v", g.Hands[1][c])
	}
	g.Level = 2
	set(g, "2C 3C 4C", "KS 5H 9D", "", "")
	if c := g.choose(1); g.Hands[1][c] != parse("9D")[0] {
		t.Fatalf("level 2 plays %v, not its middle card", g.Hands[1][c])
	}
	g.War = true
	if c := g.choose(1); g.Hands[1][c] != parse("KS")[0] {
		t.Fatalf("level 2 in a war plays %v, not its highest", g.Hands[1][c])
	}
}

// match plays n games between two levels (side 0 at a, side 1 at b) and gives the games side 1 won and lost.
func match(t *testing.T, a, b, n int) (won, lost int) {
	for k := range n {
		g := mk(t, `{"mode":"linked","level":1}`, uint64(1000+k))
		for !g.Over {
			g.Level = a
			c0 := g.choose(0)
			g.Level = b
			c1 := g.choose(1)
			act(t, g, 0, `{"turn":true,"card":`+string(rune('0'+c0))+`}`)
			act(t, g, 1, `{"turn":true,"card":`+string(rune('0'+c1))+`}`)
		}
		switch g.Winner {
		case 1:
			won++
		case 0:
			lost++
		}
	}
	return won, lost
}

// The levels differ: level 3 beats a player who lays any card, and beats level 2, more often than it loses.
func TestLevels(t *testing.T) {
	for _, m := range [][2]int{{1, 2}, {1, 3}, {2, 3}} {
		won, lost := match(t, m[0], m[1], 400)
		t.Logf("level %d against level %d: %d won, %d lost of 400", m[1], m[0], won, lost)
		if won <= lost {
			t.Errorf("level %d does not beat level %d: %d won, %d lost", m[1], m[0], won, lost)
		}
	}
}

func TestSame(t *testing.T) {
	g := mk(t, `{"mode":"same","level":1}`, 6)
	set(g, "4H 2C 3C", "9S 2D 3D", "", "")
	refused(t, g, 1, `{"turn":true}`, "")
	refused(t, g, 0, `{"turn":true,"side":1}`, "wait for the other")
	v := viewOf(t, g, 0)
	if !v.BothOnScreen || v.HandSide != 0 || v.Hand[0] != parse("4H")[0] || !strings.HasPrefix(v.Status, "Player 1:") {
		t.Fatalf("two on one tablet, player 1 chooses: %+v", v)
	}
	act(t, g, 0, `{"turn":true,"side":0,"card":0}`)
	refused(t, g, 0, `{"turn":true,"side":0}`, "wait for the other")
	v = viewOf(t, g, 0)
	if v.HandSide != 1 || v.Hand[0] != parse("9S")[0] || v.IChose != -1 || !strings.HasPrefix(v.Status, "Player 2:") {
		t.Fatalf("two on one tablet, player 2 chooses: %+v", v)
	}
	// Player 1's card does not show while player 2 chooses.
	if leak := cards.Leaks(mustJSON(g.ViewFor(0)), parse("4H")); len(leak) > 0 {
		t.Fatal("player 1's chosen card shows to player 2")
	}
	act(t, g, 0, `{"turn":true,"side":1,"card":0}`)
	if v := viewOf(t, g, 0); v.Said != "Player 2 takes 2 cards." || g.Taker != 1 || v.HandSide != 0 {
		t.Fatalf("two on one tablet: %q", v.Said)
	}
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 7)
	act(t, g, 0, `{"turn":true}`)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	for _, bad := range []struct{ from, to string }{
		{`"battles":0`, `"battles":27`},
		{`"battles":0`, `"battles":-1`},
		{`"winner":-1`, `"winner":2`},
		{`"winner":-1`, `"winner":0`},
		{`"taker":-1`, `"taker":3`},
		{`"down":[0,0]`, `"down":[-1,0]`},
		{`"down":[0,0]`, `"down":[60,0]`},
		{`"mode":"linked"`, `"mode":"open"`},
		{`"level":1`, `"level":4`},
		{`"up":[[],[]]`, `"up":[["XX"],[]]`},
		{`"up":[[],[]]`, `"up":[["2C","2C"],[]]`},
		{`"moves":1`, `"moves":1000`},
		{`"over":false`, `"over":true`},
		{`"war":false`, `"war":true`},
		{`"chosen":[0,-1]`, `"chosen":[3,-1]`},
		{`"chosen":[0,-1]`, `"chosen":[-2,-1]`},
		{`"seen":[]`, `"seen":["2C"]`},
	} {
		s := strings.Replace(string(good), bad.from, bad.to, 1)
		if s == string(good) {
			t.Fatalf("the save holds no %s:\n%s", bad.from, good)
		}
		if _, err := load([]byte(s)); err == nil {
			t.Fatalf("a save with %s loaded", bad.to)
		}
	}
	// A card twice or missing; hands of different sizes, too big, or short while the pile has cards.
	for k, f := range []func(s *state){
		func(s *state) { s.Hands[0] = append(s.Hands[0], s.Hands[0][0]) },
		func(s *state) { s.Hands[0] = s.Hands[0][1:] },
		func(s *state) { s.Piles[0], s.Hands[0] = append(s.Piles[0], s.Hands[0][2]), s.Hands[0][:2] },
		func(s *state) { s.Hands[0], s.Piles[0] = append(s.Hands[0], s.Piles[0][0]), s.Piles[0][1:] },
		func(s *state) { s.Piles[1], s.Won[0] = s.Piles[1][1:], append(s.Won[0], s.Piles[1][0]) },
		func(s *state) { s.Pot[0] = append(s.Pot[0], s.Piles[0][0]); s.Piles[0] = s.Piles[0][1:] },
		func(s *state) { s.Hands, s.Piles = [2][]cards.Card{{}, {}}, [2][]cards.Card{{}, {}} },
	} {
		g0, _ := load(good)
		s := g0.(*state)
		f(s)
		if _, err := load(mustJSON(s)); err == nil {
			t.Fatalf("hostile change %d loaded: hands %v", k, s.Hands)
		}
	}
	if _, err := load([]byte(`{"piles":` + strings.Repeat("[", 100000) + `}`)); err == nil {
		t.Fatal("a deep save loaded")
	}
	// Against the tablet a save never holds a choice that waits.
	tg := mk(t, `{"mode":"tablet","level":1}`, 7)
	tg.Chosen[0] = 0
	if b, _ := tg.Save(); func() bool { _, err := load(b); return err == nil }() {
		t.Fatal("a tablet game with a waiting choice loaded")
	}
}

// A save of the old form (one pile, no hand) does not load; the helper then starts a new game. The save is
// built the way release 0.6.0 wrote it.
func TestOldSave(t *testing.T) {
	d := cards.Deck52()
	old := map[string]any{"mode": "tablet", "level": 1, "wins": []int{0, 0}, "moves": 2, "again": []bool{false, false},
		"piles": [][]cards.Card{d[:25], d[27:]}, "won": [][]cards.Card{d[25:27], {}}, "turned": []bool{false, false},
		"battles": 1, "over": false, "winner": -1, "up": [][]cards.Card{d[25:26], d[26:27]}, "down": []int{0, 0}, "taker": 0}
	b := mustJSON(old)
	if _, err := load(b); err == nil {
		t.Fatalf("an old save loaded:\n%s", b)
	}
}

func TestCheckView(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 8)
	act(t, g, 0, `{"turn":true}`)
	act(t, g, 1, `{"turn":true}`)
	good, _ := json.Marshal(g.ViewFor(0))
	if err := CheckView(good); err != nil {
		t.Fatalf("a good view: %v\n%s", err, good)
	}
	var m map[string]json.RawMessage
	for _, bad := range []struct{ key, val string }{
		{"hand", `["2C","3C","4C","5C"]`},
		{"hand", `["2C","2C"]`},
		{"theirCount", `4`},
		{"stockCount", `3`},
		{"myPile", `-1`},
		{"myPile", `60`},
		{"myWon", `-1`},
		{"theirWon", `53`},
		{"iChose", `3`},
		{"iChose", `-2`},
		{"handSide", `2`},
		{"myUp", `["2C","2C"]`},
		{"myUp", `["ZZ"]`},
		{"took", `3`},
		{"battles", `27`},
		{"myDown", `-2`},
		{"said", `"` + strings.Repeat("x", 400) + `"`},
		{"extra", `1`},
		{"maxBattles", `150`},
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
	// A hand of four with one card less in the pile: every count still adds up to the deck, only the hand is
	// too big.
	m = nil
	json.Unmarshal(good, &m)
	var hand []string
	var pile int
	json.Unmarshal(m["hand"], &hand)
	json.Unmarshal(m["myPile"], &pile)
	four := append(hand, "AS", "KS", "QS", "JS")[:4]
	if len(hand) == 4 || pile < 1 || four[3] == hand[0] || four[3] == hand[1] || four[3] == hand[2] {
		t.Fatalf("the deal does not suit the test: hand %v, pile %d", hand, pile)
	}
	m["hand"], _ = json.Marshal(four)
	m["myPile"], _ = json.Marshal(pile - 1)
	b, _ := json.Marshal(m)
	if err := CheckView(b); err == nil {
		t.Fatalf("a hand of four passed: %s", b)
	}
}
