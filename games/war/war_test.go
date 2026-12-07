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
	return g.(*state)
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

// set puts two known piles in place, top card last; the rest of the deck goes under seat 1's pile, so the
// whole deck is in play and a save loads.
func set(g *state, p0, p1 string) {
	g.Piles = [2][]cards.Card{parse(p0), parse(p1)}
	rest := []cards.Card{}
	for _, c := range cards.Deck52() {
		if !cards.Has(g.Piles[0], c) && !cards.Has(g.Piles[1], c) {
			rest = append(rest, c)
		}
	}
	g.Piles[1] = append(rest, g.Piles[1]...)
	g.Won = [2][]cards.Card{{}, {}}
	g.Turned, g.Battles, g.Over, g.Winner, g.Moves = [2]bool{}, 0, false, -1, 0
	g.Up, g.Down, g.Taker = [2][]cards.Card{{}, {}}, [2]int{}, -1
}

// The secrecy test: in linked games played to the end and into the next game, the encoded view of each seat
// never holds a face in either pile, at any stage, except the cards turned face up in the last battle.
func TestSecrecy(t *testing.T) {
	wars, byCount := 0, 0
	for n := range 40 {
		g := mk(t, `{"mode":"linked","level":1}`, uint64(n))
		steps, games := 0, 0
		check := func(stage string) {
			open := append(append([]cards.Card{}, g.Up[0]...), g.Up[1]...)
			hidden := []cards.Card{}
			for s := range 2 {
				for _, c := range append(append([]cards.Card{}, g.Piles[s]...), g.Won[s]...) {
					if !cards.Has(open, c) {
						hidden = append(hidden, c)
					}
				}
			}
			if len(hidden)+len(open) != cards.Size && !(g.Over && len(open) == 0) {
				t.Fatalf("game %d, %s: %d hidden and %d open cards", n, stage, len(hidden), len(open))
			}
			for seat := range 2 {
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
			if steps++; steps > 4*maxBattles {
				t.Fatalf("game %d does not end", n)
			}
			if g.Over {
				check("end")
				games++
				if g.count(0) > 0 && g.count(1) > 0 {
					byCount++
				}
				for seat := range 2 {
					act(t, g, seat, `{"again":true}`)
					check("again")
				}
				continue
			}
			// The seats turn in either order; the first one to turn waits.
			first := (n + steps) % 2
			act(t, g, first, `{"turn":true}`)
			check("one turned")
			refused(t, g, first, `{"turn":true}`, "wait for the other")
			act(t, g, 1-first, `{"turn":true}`)
			if len(g.Up[0]) > 1 {
				wars++
			}
			check("battle")
			if err := cards.Check(cards.Deck52(), true, g.Piles[0], g.Piles[1], g.Won[0], g.Won[1]); err != nil {
				t.Fatal(err)
			}
		}
	}
	if wars == 0 {
		t.Fatal("no war in 80 games")
	}
	t.Logf("40 linked games, 2 games each, both views checked after every turn; %d wars; %d of 80 games ended by an empty pile, %d at %d battles",
		wars, 80-byCount, byCount, maxBattles)
}

func TestBattle(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 1)
	set(g, "2C 9S", "3D 4H")
	refused(t, g, 0, `{"side":1,"turn":true}`, "unknown action")
	refused(t, g, 0, `{"turn":true,"again":true}`, "unknown action")
	refused(t, g, 0, `{}`, "unknown action")
	refused(t, g, 0, `{"again":true}`, "not over")
	refused(t, g, 2, `{"turn":true}`, "")
	act(t, g, 0, `{"turn":true}`)
	if v := viewOf(t, g, 1); !v.TheyTurned || v.ITurned || !v.MyTurn || len(v.TheirUp) != 0 {
		t.Fatalf("seat 1 after seat 0 turned: %+v", v)
	}
	act(t, g, 1, `{"turn":true}`)
	// 9S beats 4H: seat 0 takes both, onto its won pile.
	v := viewOf(t, g, 0)
	if g.Taker != 0 || g.count(0) != 3 || len(g.Won[0]) != 2 || v.MyCount != 3 || v.Took != 1 || v.MyUp[0] != parse("9S")[0] || v.TheirUp[0] != parse("4H")[0] ||
		v.Said != "You take 2 cards." || viewOf(t, g, 1).Said != "They take 2 cards." || g.Piles[0][0] != parse("2C")[0] {
		t.Fatalf("after 9S against 4H: piles %v, view %+v", g.Piles, v)
	}
	// The ace is the highest card.
	if high(parse("AS")[0]) <= high(parse("KS")[0]) {
		t.Fatal("the ace is not high")
	}
}

func TestWar(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 2)
	// Tops: 7S against 7H; three down each, then KC against 5D.
	set(g, "2C KC 3S 4S 6S 7S", "5D 8H 9H TH 7H")
	act(t, g, 0, `{"turn":true}`)
	act(t, g, 1, `{"turn":true}`)
	v := viewOf(t, g, 1)
	if g.Taker != 0 || len(g.Up[0]) != 2 || g.Down != [2]int{3, 3} || v.Said != "War! They take 10 cards." || v.Took != 2 {
		t.Fatalf("a war: taker %d up %v down %v said %q", g.Taker, g.Up, g.Down, v.Said)
	}
	if len(g.Piles[0]) != 1 || len(g.Won[0]) != 10 || g.Piles[0][0] != parse("2C")[0] {
		t.Fatalf("the taker's piles: %v won %v", g.Piles[0], g.Won[0])
	}
}

// A used-up pile takes the won pile, shuffled; no card is lost, and the next battle turns a card of it.
func TestWonPileBecomesThePile(t *testing.T) {
	clubs := parse("2C 3C 4C 5C 6C 7C 8C 9C TC JC QC KC")
	firsts := map[cards.Card]bool{}
	for seed := range uint64(20) {
		g := mk(t, `{"mode":"linked","level":1}`, seed)
		set(g, "9S", "4H")
		keep := []cards.Card{}
		for _, c := range g.Piles[1] {
			if !cards.Has(clubs, c) {
				keep = append(keep, c)
			}
		}
		g.Piles[1], g.Won[0] = keep, append([]cards.Card{}, clubs...)
		act(t, g, 0, `{"turn":true}`)
		act(t, g, 1, `{"turn":true}`) // 9S takes 4H; seat 0's pile is used up
		if len(g.Piles[0]) != 0 || len(g.Won[0]) != 14 || g.Over {
			t.Fatalf("after the battle: pile %v won %v over %v", g.Piles[0], g.Won[0], g.Over)
		}
		act(t, g, 0, `{"turn":true}`)
		act(t, g, 1, `{"turn":true}`) // the next card comes from the won pile, shuffled
		if err := cards.Check(cards.Deck52(), true, g.Piles[0], g.Piles[1], g.Won[0], g.Won[1]); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if !cards.Has(append(append([]cards.Card{}, clubs...), parse("9S 4H")...), g.Up[0][0]) {
			t.Fatalf("seed %d: seat 0 turned %v, not a card of its won pile", seed, g.Up[0])
		}
		firsts[g.Up[0][0]] = true
	}
	if len(firsts) < 5 {
		t.Fatalf("the won pile is not shuffled: over 20 deals the first card was only %v", firsts)
	}
}

func TestShortWar(t *testing.T) {
	// Seat 0 has one card left after the tie: it turns it, with none face down.
	g := mk(t, `{"mode":"linked","level":1}`, 3)
	set(g, "QC 8S", "2D 3D 4D 5D 6D 8H")
	act(t, g, 0, `{"turn":true}`)
	act(t, g, 1, `{"turn":true}`)
	if g.Down != [2]int{0, 3} || g.Taker != 0 || g.Over {
		t.Fatalf("a short war: down %v taker %d over %v", g.Down, g.Taker, g.Over)
	}
	// A player who can not turn a card in a war loses it, and with it the game.
	g = mk(t, `{"mode":"linked","level":1}`, 3)
	g.Piles = [2][]cards.Card{parse("8S"), parse("2D 3D 4D 5D 6D 8H")}
	act(t, g, 0, `{"turn":true}`)
	act(t, g, 1, `{"turn":true}`)
	if !g.Over || g.Winner != 1 || g.Taker != 1 || g.count(1) != 7 || g.Wins[1] != 1 {
		t.Fatalf("seat 0 runs out in a war: over %v winner %d piles %v", g.Over, g.Winner, g.Piles)
	}
	if v := viewOf(t, g, 0); v.Result != "loss" || v.Status != "They win, 7 cards to 0." {
		t.Fatalf("the end: %q %q", v.Result, v.Status)
	}
	// Both run out in the same war: a draw, each keeps its own cards.
	g = mk(t, `{"mode":"linked","level":1}`, 3)
	g.Piles = [2][]cards.Card{parse("8S"), parse("8H")}
	act(t, g, 0, `{"turn":true}`)
	act(t, g, 1, `{"turn":true}`)
	if !g.Over || g.Winner != -1 || len(g.Piles[0]) != 1 || len(g.Piles[1]) != 1 {
		t.Fatalf("both run out: over %v winner %d piles %v", g.Over, g.Winner, g.Piles)
	}
	refused(t, g, 0, `{"turn":true}`, "over")
	act(t, g, 0, `{"again":true}`)
	if !g.Over {
		t.Fatal("a new game started on one wish")
	}
	act(t, g, 1, `{"again":true}`)
	if g.Over || len(g.Piles[0]) != 26 || len(g.Piles[1]) != 26 {
		t.Fatalf("again: over %v, piles %d %d", g.Over, len(g.Piles[0]), len(g.Piles[1]))
	}
}

func TestLongGame(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 4)
	set(g, "2C 3C", "4D 5D")
	g.Battles = maxBattles - 1
	act(t, g, 0, `{"turn":true}`)
	act(t, g, 1, `{"turn":true}`)
	if !g.Over || g.Winner != 1 || !strings.Contains(viewOf(t, g, 1).Status, "after 150 battles") {
		t.Fatalf("the last battle: over %v winner %d %q", g.Over, g.Winner, viewOf(t, g, 1).Status)
	}
	if err := cards.Check(cards.Deck52(), true, g.Piles[0], g.Piles[1], g.Won[0], g.Won[1]); err != nil {
		t.Fatal(err)
	}
}

func TestTablet(t *testing.T) {
	g := mk(t, `{}`, 5)
	if g.Mode != cards.Tablet || g.Seats() != 1 {
		t.Fatalf("default: mode %v seats %d", g.Mode, g.Seats())
	}
	set(g, "9S", "4H")
	refused(t, g, 1, `{"turn":true}`, "")
	act(t, g, 0, `{"turn":true}`) // the tablet turns with you
	v := viewOf(t, g, 0)
	if g.Battles != 1 || v.Said != "You take 2 cards." || v.ITurned || !v.MyTurn {
		t.Fatalf("against the tablet: %+v", v)
	}
	set(g, "4H", "9S")
	act(t, g, 0, `{"turn":true}`)
	if v := viewOf(t, g, 0); v.Said != "The tablet takes 2 cards." {
		t.Fatalf("the tablet wins a battle: %q", v.Said)
	}
	if _, err := newGame(json.RawMessage(`{"level":2}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("level 2 accepted; War has no levels")
	}
}

func TestSame(t *testing.T) {
	g := mk(t, `{"mode":"same","level":1}`, 6)
	set(g, "4H", "9S")
	refused(t, g, 1, `{"turn":true}`, "")
	act(t, g, 0, `{"turn":true,"side":1}`)
	refused(t, g, 0, `{"turn":true,"side":1}`, "wait for the other")
	v := viewOf(t, g, 0)
	if !v.BothOnScreen || !v.TheyTurned || v.ITurned || !v.MyTurn {
		t.Fatalf("two on one tablet, player 2 turned: %+v", v)
	}
	act(t, g, 0, `{"turn":true,"side":0}`)
	if v := viewOf(t, g, 0); v.Said != "Player 2 takes 2 cards." || g.Taker != 1 {
		t.Fatalf("two on one tablet: %q", v.Said)
	}
}

func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 7)
	act(t, g, 0, `{"turn":true}`)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	for _, bad := range []struct{ from, to string }{
		{`"battles":0`, `"battles":151`},
		{`"battles":0`, `"battles":-1`},
		{`"winner":-1`, `"winner":2`},
		{`"winner":-1`, `"winner":0`},
		{`"taker":-1`, `"taker":3`},
		{`"down":[0,0]`, `"down":[-1,0]`},
		{`"down":[0,0]`, `"down":[60,0]`},
		{`"mode":"linked"`, `"mode":"open"`},
		{`"level":1`, `"level":2`},
		{`"up":[[],[]]`, `"up":[["XX"],[]]`},
		{`"up":[[],[]]`, `"up":[["2C","2C"],[]]`},
		{`"moves":1`, `"moves":1000`},
		{`"over":false`, `"over":true`},
	} {
		s := strings.Replace(string(good), bad.from, bad.to, 1)
		if s == string(good) {
			t.Fatalf("the save holds no %s:\n%s", bad.from, good)
		}
		if _, err := load([]byte(s)); err == nil {
			t.Fatalf("a save with %s loaded", bad.to)
		}
	}
	// A card twice, or a card missing.
	var m map[string]json.RawMessage
	json.Unmarshal(good, &m)
	for _, piles := range []string{`[["2C","2C"],[]]`, `[["2C"],["3C"]]`, `[[],[]]`} {
		m["piles"] = json.RawMessage(piles)
		b, _ := json.Marshal(m)
		if _, err := load(b); err == nil {
			t.Fatalf("piles %s loaded", piles)
		}
	}
	if _, err := load([]byte(`{"piles":` + strings.Repeat("[", 100000) + `}`)); err == nil {
		t.Fatal("a deep save loaded")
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
		{"hand", `["2C"]`},
		{"stockCount", `3`},
		{"myCount", `-1`},
		{"myCount", `60`},
		{"myUp", `["2C","2C"]`},
		{"myUp", `["ZZ"]`},
		{"took", `3`},
		{"battles", `151`},
		{"maxBattles", `9`},
		{"myDown", `-2`},
		{"said", `"` + strings.Repeat("x", 400) + `"`},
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
