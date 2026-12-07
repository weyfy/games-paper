package rummy

import (
	"context"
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

// set puts a known deal in place: hands, the stock and the discards (top last); seat 0 is to draw.
func set(g *state, h0, h1, stock, pile string) {
	g.Hands = [2][]cards.Card{parse(h0), parse(h1)}
	g.Stock, g.Pile = parse(stock), parse(pile)
	g.Melds, g.Owner, g.Took = [][]cards.Card{}, []int{}, []cards.Card{}
	g.Picked, g.Disc, g.Last = [2][]cards.Card{{}, {}}, [2][]cards.Card{{}, {}}, [2]string{}
	g.Turn, g.First, g.Drew, g.Turned = 0, 0, false, 0
	g.Over, g.Winner, g.Points, g.Why, g.Moves = false, -1, 0, "", 0
}

// The secrecy test: in linked games played to the end and into the next deal, the encoded view of each seat
// never holds a face of the other hand, of the stock, or of the discards under the top card. The other hand
// shows only once the deal is over.
func TestSecrecy(t *testing.T) {
	turnedGames := 0
	for n := range 40 {
		g := mk(t, `{"mode":"linked","level":1}`, uint64(n))
		steps, deals, turned := 0, 0, 0
		check := func(stage string) {
			for seat := range 2 {
				b, err := json.Marshal(g.ViewFor(seat))
				if err != nil {
					t.Fatal(err)
				}
				hidden := append([]cards.Card{}, g.Stock...)
				if len(g.Pile) > 1 {
					hidden = append(hidden, g.Pile[:len(g.Pile)-1]...)
				}
				if !g.Over {
					hidden = append(hidden, g.Hands[1-seat]...)
				}
				if leak := cards.Leaks(b, hidden); len(leak) > 0 {
					t.Fatalf("game %d, %s, step %d: seat %d sees %v\n%s", n, stage, steps, seat, leak, b)
				}
				if err := CheckView(b); err != nil {
					t.Fatalf("game %d step %d: seat %d view fails its own check: %v\n%s", n, steps, seat, err, b)
				}
				if g.Over {
					var v view
					json.Unmarshal(b, &v)
					if len(v.Shown) != len(g.Hands[1-seat]) {
						t.Fatalf("game %d: the end card shows %d of %d cards", n, len(v.Shown), len(g.Hands[1-seat]))
					}
				}
			}
		}
		check("deal")
		for deals < 2 {
			if steps++; steps > 3000 {
				t.Fatalf("game %d does not end", n)
			}
			if g.Over {
				check("end")
				deals++
				for seat := range 2 {
					act(t, g, seat, `{"again":true}`)
					check("again")
				}
				continue
			}
			seat := g.Turn
			a := g.choose(seat, 1+(n+seat)%3)
			b, _ := json.Marshal(a)
			if err := g.ActFor(seat, b); err != nil {
				t.Fatalf("game %d: seat %d %s: %v", n, seat, b, err)
			}
			turned = max(turned, g.Turned)
			check("play")
		}
		piles := append([][]cards.Card{g.Hands[0], g.Hands[1], g.Stock, g.Pile}, g.Melds...)
		if err := cards.Check(cards.Deck52(), true, piles...); err != nil {
			t.Fatal(err)
		}
		if turned > 0 {
			turnedGames++
		}
	}
	t.Logf("40 linked games, 2 deals each, both views checked after every move; %d games turned the stock over", turnedGames)
	if turnedGames == 0 {
		t.Error("no game turned the stock over: that stage is not tested")
	}
}

func TestMelds(t *testing.T) {
	good := []string{"AS 2S 3S", "3S AS 2S", "3H 3S 3D", "3H 3S 3D 3C", "9C TC JC QC KC", "AD 2D 3D 4D 5D 6D 7D 8D 9D TD JD QD KD"}
	bad := []string{"QS KS AS", "KS AS 2S", "2S 3S", "2S 3S 5S", "3H 3S 3D 3H", "2S 3H 4S", "3H 3S 3D 4D", "3H 3S 3D 3C 3H"}
	for _, m := range good {
		if !isMeld(parse(m)) {
			t.Errorf("%s is a meld", m)
		}
	}
	for _, m := range bad {
		if isMeld(parse(m)) {
			t.Errorf("%s is no meld", m)
		}
	}
	if !fits(parse("4S 5S 6S"), parse("7S")[0]) || !fits(parse("4S 5S 6S"), parse("3S")[0]) ||
		fits(parse("4S 5S 6S"), parse("8S")[0]) || !fits(parse("4S 4H 4D"), parse("4C")[0]) ||
		fits(parse("QS KS AS")[:2], parse("AS")[0]) || fits(parse("4S 4H 4D 4C"), parse("4C")[0]) {
		t.Error("fits is wrong")
	}
}

func TestTurn(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 1)
	set(g, "3H 3S 3D 7C 8C KD", "3C 9H 9D 2C 4D", "AC 5D", "4H 9S")
	refused(t, g, 1, `{"draw":true}`, "your turn")
	refused(t, g, 0, `{"meld":["3H","3S","3D"]}`, "draw first")
	refused(t, g, 0, `{"discard":"KD"}`, "draw first")
	refused(t, g, 0, `{"draw":true,"take":true}`, "unknown action")
	refused(t, g, 0, `{"lay":"3H"}`, "unknown action")
	refused(t, g, 0, `{"to":0}`, "unknown action")
	refused(t, g, 0, `{"draw":true,"x":1}`, "unknown action")
	refused(t, g, 0, `{"again":true}`, "not over")
	if v := viewOf(t, g, 0); v.Status != "Draw from the stock, or take the top discard." || len(v.Top) != 1 || v.Top[0] != parse("9S")[0] {
		t.Fatalf("first view: %+v", v)
	}
	act(t, g, 0, `{"take":true}`)
	if !cards.Has(g.Hands[0], parse("9S")[0]) || len(g.Pile) != 1 || g.Pile[0] != parse("4H")[0] {
		t.Fatalf("take: hand %v pile %v", g.Hands[0], g.Pile)
	}
	if v := viewOf(t, g, 1); v.Theirs != "took the top discard" || len(v.Took) != 0 || v.Drew {
		t.Fatalf("the other seat's view after a take: %+v", v)
	}
	if v := viewOf(t, g, 0); len(v.Took) != 1 || !v.Drew {
		t.Fatalf("own view after a take: %+v", v)
	}
	refused(t, g, 0, `{"draw":true}`, "drew already")
	refused(t, g, 0, `{"discard":"9S"}`, "may not go back")
	refused(t, g, 0, `{"meld":["7C","8C","9S"]}`, "a meld is")
	refused(t, g, 0, `{"meld":["3H","3S","3C"]}`, "not in your hand")
	refused(t, g, 0, `{"lay":"KD","to":0}`, "does not fit")
	act(t, g, 0, `{"meld":["3S","3D","3H"]}`)
	if len(g.Melds) != 1 || g.Melds[0][0] != parse("3S")[0] || g.Owner[0] != 0 || len(g.Hands[0]) != 4 {
		t.Fatalf("meld: %v %v hand %v", g.Melds, g.Owner, g.Hands[0])
	}
	refused(t, g, 0, `{"lay":"7C","to":0}`, "does not fit")
	refused(t, g, 0, `{"lay":"7C","to":3}`, "does not fit")
	act(t, g, 0, `{"discard":"KD"}`)
	if g.Turn != 1 || g.Drew || len(g.Took) != 0 || g.Pile[1] != parse("KD")[0] {
		t.Fatalf("after the discard: turn %d drew %v pile %v", g.Turn, g.Drew, g.Pile)
	}
	if v := viewOf(t, g, 1); v.Theirs != "discarded the king of diamonds" || !v.TheirMelded || v.Fits[cards.Index(v.Hand, parse("3C")[0])] != 0 {
		t.Fatalf("seat 1 after the discard: %+v", v)
	}
	act(t, g, 1, `{"take":true}`)
	if v := viewOf(t, g, 0); v.Mine != "discarded a card" || v.Theirs != "took the top discard" {
		t.Fatalf("a taken discard is still named: %+v", v)
	}
	act(t, g, 1, `{"lay":"3C","to":0}`)
	if len(g.Melds[0]) != 4 || g.Owner[0] != 0 || !strings.Contains(g.Last[1], "three of clubs") {
		t.Fatalf("lay off: %v %q", g.Melds, g.Last[1])
	}
	act(t, g, 1, `{"discard":"2C"}`)
	act(t, g, 0, `{"draw":true}`)
	if g.Hands[0][len(g.Hands[0])-1] != parse("5D")[0] || len(g.Stock) != 1 {
		t.Fatalf("draw: %v stock %v", g.Hands[0], g.Stock)
	}
}

func TestOut(t *testing.T) {
	// Out by a meld.
	g := mk(t, `{"mode":"linked","level":1}`, 2)
	set(g, "5S 6S", "KH QH 2C", "9C 7S", "4D")
	act(t, g, 0, `{"draw":true}`)
	act(t, g, 0, `{"meld":["5S","6S","7S"]}`)
	if !g.Over || g.Winner != 0 || g.Points != 22 || g.Wins[0] != 22 || g.Why != "went out" {
		t.Fatalf("out by a meld: over %v winner %d points %d wins %v", g.Over, g.Winner, g.Points, g.Wins)
	}
	v := viewOf(t, g, 0)
	if v.Status != "You win the deal: 22 points." || len(v.Shown) != 3 {
		t.Fatalf("end view: %+v", v)
	}
	if v := viewOf(t, g, 1); v.Status != "The other player win the deal: 22 points." && !strings.HasSuffix(v.Status, "win the deal: 22 points.") {
		t.Fatalf("end view of seat 1: %q", v.Status)
	}
	refused(t, g, 0, `{"draw":true}`, "deal is over")
	// The last card may be the discard just taken: out by a discard.
	set(g, "4S 5S 6S", "AH 2C", "7S", "9D")
	act(t, g, 0, `{"take":true}`)
	act(t, g, 0, `{"meld":["4S","5S","6S"]}`)
	act(t, g, 0, `{"discard":"9D"}`)
	if !g.Over || g.Winner != 0 || g.Points != 3 || g.Wins[0] != 25 {
		t.Fatalf("out by a discard: over %v winner %d points %d wins %v", g.Over, g.Winner, g.Points, g.Wins)
	}
	if v := viewOf(t, g, 1); !strings.Contains(v.Theirs, "nine of diamonds") {
		t.Fatalf("the last discard is open: %q", v.Theirs)
	}
}

// The stock turns over twice; the third time it runs out, the smaller hand wins the difference.
func TestStockRunsOut(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 3)
	set(g, "KS QS JS", "2H 3D 5C", "AC", "4H 7D 9S")
	act(t, g, 0, `{"draw":true}`)
	act(t, g, 0, `{"discard":"AC"}`)
	if g.Turned != 1 || len(g.Stock) != 3 || g.Stock[2] != parse("4H")[0] || len(g.Pile) != 1 || g.Pile[0] != parse("AC")[0] {
		t.Fatalf("first turn over: turned %d stock %v pile %v", g.Turned, g.Stock, g.Pile)
	}
	if v := viewOf(t, g, 1); v.TurnsLeft != 1 || v.StockCount != 3 {
		t.Fatalf("view after a turn over: %+v", v)
	}
	for steps := 0; !g.Over; steps++ {
		if steps > 50 {
			t.Fatal("the deal does not end")
		}
		seat := g.Turn
		act(t, g, seat, `{"draw":true}`)
		c := g.Hands[seat][len(g.Hands[seat])-1]
		b, _ := json.Marshal(action{Discard: &c})
		act(t, g, seat, string(b))
	}
	if g.Turned != 2 || g.Winner != 1 || g.Points != 30-10 || g.Why != "the stock ran out" {
		t.Fatalf("the end: turned %d winner %d points %d why %q", g.Turned, g.Winner, g.Points, g.Why)
	}
	// Equal hands: no one scores.
	set(g, "KS 2C", "QH", "", "4H")
	g.Turned, g.Drew = maxTurns, true
	act(t, g, 0, `{"discard":"2C"}`)
	if !g.Over || g.Winner != -1 || g.Points != 0 {
		t.Fatalf("equal hands: over %v winner %d", g.Over, g.Winner)
	}
	if v := viewOf(t, g, 0); v.Status != "Equal hands at the end: no points." {
		t.Fatalf("draw status: %q", v.Status)
	}
	// Taking and discarding without end stops the deal the same way.
	set(g, "KS 2H", "QH 3H", "AC 5D", "4H")
	g.Moves = maxMove - 4
	for !g.Over {
		seat := g.Turn
		act(t, g, seat, `{"take":true}`)
		b, _ := json.Marshal(action{Discard: &g.Hands[seat][0]})
		act(t, g, seat, string(b))
	}
	if g.Why != "the deal ran too long" || g.Winner < 0 {
		t.Fatalf("an endless deal: why %q winner %d", g.Why, g.Winner)
	}
}

// Again: a linked deal starts anew when both want it; the other player begins; the match restarts at 100.
func TestAgain(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 4)
	g.end(0, 30, "went out")
	act(t, g, 0, `{"again":true}`)
	if !g.Over {
		t.Fatal("a linked deal restarts on one wish")
	}
	act(t, g, 1, `{"again":true}`)
	if g.Over || g.Turn != 1 || g.First != 1 || g.Wins[0] != 30 || len(g.Hands[0]) != 10 || len(g.Pile) != 1 || len(g.Stock) != 31 {
		t.Fatalf("again: over %v turn %d wins %v", g.Over, g.Turn, g.Wins)
	}
	g.end(0, 80, "went out")
	if v := viewOf(t, g, 1); !v.MatchOver {
		t.Fatal("110 points do not end the match")
	}
	act(t, g, 0, `{"again":true}`)
	act(t, g, 1, `{"again":true}`)
	if g.Wins != [2]int{} || g.First != 0 {
		t.Fatalf("a new match: wins %v first %d", g.Wins, g.First)
	}
	tg := mk(t, `{"mode":"tablet","level":2}`, 5)
	tg.end(1, 5, "went out")
	act(t, tg, 0, `{"again":true}`)
	if tg.Over || tg.Turn != 1 {
		t.Fatal("against the tablet, one wish starts the next deal")
	}
}

// A save is hostile: Load refuses broken ones and takes a good one back.
func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":3}`, 7)
	act(t, g, 0, `{"draw":true}`)
	b, _ := json.Marshal(action{Discard: &g.Hands[0][0]})
	act(t, g, 0, string(b))
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	h0 := g.Hands[0][0].String()
	s := string(good)
	bad := map[string]string{
		"twice":    strings.Replace(s, `"hands":[["`+h0+`"`, `"hands":[["`+h0+`","`+h0+`"`, 1),
		"lost":     strings.Replace(s, `"hands":[["`+h0+`",`, `"hands":[[`, 1),
		"unknown":  strings.Replace(s, `{`, `{"x":1,`, 1),
		"level":    strings.Replace(s, `"level":3`, `"level":7`, 1),
		"turn":     strings.Replace(s, `"turn":1`, `"turn":2`, 1),
		"turned":   strings.Replace(s, `"turned":0`, `"turned":3`, 1),
		"winner":   strings.Replace(s, `"winner":-1`, `"winner":0`, 1),
		"points":   strings.Replace(s, `"points":0`, `"points":-5`, 1),
		"meld":     strings.Replace(s, `"melds":[]`, `"melds":[["2S"]]`, 1),
		"owner":    strings.Replace(s, `"owner":[]`, `"owner":[0]`, 1),
		"took":     strings.Replace(s, `"took":[]`, `"took":["`+h0+`"]`, 1),
		"picked":   strings.Replace(s, `"picked":[[]`, `"picked":[["`+g.Stock[0].String()+`"]`, 1),
		"disc":     strings.Replace(s, `"disc":[`, `"disc":[["AS","2S"],`, 1),
		"card":     strings.Replace(s, `"`+h0+`"`, `"ZZ"`, 1),
		"last":     strings.Replace(s, `"last":["`, `"last":["`+strings.Repeat("a", 400), 1),
		"trailing": s + "{}",
		"empty":    `{}`,
	}
	for name, b := range bad {
		if b == s && name != "trailing" {
			t.Fatalf("%s: the case did not change the save", name)
		}
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("%s: a broken save loads", name)
		}
	}
}

// A view from a room is hostile too: CheckView takes a good one and refuses broken ones.
func TestCheckView(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 8)
	act(t, g, 0, `{"draw":true}`)
	good, _ := json.Marshal(g.ViewFor(0))
	if err := CheckView(good); err != nil {
		t.Fatalf("a good view: %v", err)
	}
	s := string(good)
	h0 := g.ViewFor(0).(view).Hand[0].String()
	bad := []string{
		strings.Replace(s, `"melds":[]`, `"melds":[["2S","3S"]],"x":[`, 1),
		strings.Replace(s, `"melds":[]`, `"melds":[["2S","3S","5S"]]`, 1),
		strings.Replace(s, `"fits":[`, `"fits":[7,`, 1),
		strings.Replace(s, `"fits":[-1`, `"fits":[3`, 1),
		strings.Replace(s, `"top":["`, `"top":["`+h0+`","`, 1),
		strings.Replace(s, `"hand":["`, `"hand":["`+h0+`","`, 1),
		strings.Replace(s, `"target":100`, `"target":10`, 1),
		strings.Replace(s, `"points":0`, `"points":9999`, 1),
		strings.Replace(s, `"turned":0`, `"turned":5`, 1),
		strings.Replace(s, `"status":"`, `"status":"`+strings.Repeat("a", 400), 1),
		strings.Replace(s, `{`, `{"extra":1,`, 1),
		s + " x",
		strings.Repeat(" ", 70<<10),
	}
	for i, b := range bad {
		if b == s {
			t.Fatalf("case %d did not change the view", i)
		}
		if CheckView([]byte(b)) == nil {
			t.Errorf("case %d: a broken view passes", i)
		}
	}
}

// The higher levels win more points than level 1.
func TestLevels(t *testing.T) {
	points := func(level int) (int, int) {
		var won [2]int
		for n := range 300 {
			g := mk(t, `{"mode":"tablet","level":1}`, uint64(1000+n))
			g.deal(n % 2)
			for steps := 0; !g.Over; steps++ {
				if steps > 3000 {
					t.Fatal("a deal does not end")
				}
				lv := 1
				if g.Turn == 1 {
					lv = level
				}
				if err := g.do(g.Turn, g.choose(g.Turn, lv)); err != nil {
					t.Fatal(err)
				}
			}
			if g.Winner >= 0 {
				won[g.Winner] += g.Points
			}
		}
		return won[1], won[0]
	}
	var two int
	for _, lv := range []int{2, 3} {
		a, b := points(lv)
		t.Logf("level %d against level 1 over 300 deals: %d points to %d", lv, a, b)
		if a < b*3/2 {
			t.Errorf("level %d is not stronger: %d to %d", lv, a, b)
		}
		if lv == 2 {
			two = a
		} else if a < two*9/10 {
			t.Errorf("level 3 (%d) is weaker than level 2 (%d) against level 1", a, two)
		}
	}
}

// The tablet plays a whole turn, one move per thought, and does not move when the game changed meanwhile.
func TestThink(t *testing.T) {
	old := cards.Pause
	cards.Pause = 0
	defer func() { cards.Pause = old }()
	g := mk(t, `{"mode":"tablet","level":2}`, 9)
	set(g, "KS QS JS 7D", "7H 7S 4C 9D KH", "AC 5D 6D", "2D")
	if g.Think() != nil {
		t.Fatal("the tablet thinks on the player's turn")
	}
	act(t, g, 0, `{"draw":true}`)
	act(t, g, 0, `{"discard":"7D"}`)
	for moves := 0; g.Turn == 1; moves++ {
		if moves > 10 {
			t.Fatal("the tablet does not end its turn")
		}
		job := g.Think()
		if job == nil {
			t.Fatal("the tablet does not think on its turn")
		}
		job(context.Background())()
	}
	if len(g.Melds) != 1 || !cards.Has(g.Melds[0], parse("7D")[0]) || g.Pile[len(g.Pile)-1] != parse("KH")[0] || len(g.Hands[1]) != 2 {
		t.Fatalf("level 2 should take the seven, meld the sevens and shed the king: melds %v pile %v", g.Melds, g.Pile)
	}
	// A move that comes after the game changed is dropped.
	g.Turn = 1
	job := g.Think()
	g.Moves++
	if apply := job(context.Background()); apply != nil {
		apply()
	}
	if g.Drew {
		t.Fatal("a stale move applied")
	}
	if mk(t, `{"mode":"linked","level":1}`, 10).Think() != nil {
		t.Fatal("a linked game thinks")
	}
}
