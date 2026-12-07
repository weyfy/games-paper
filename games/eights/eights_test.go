package eights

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

func encode(t *testing.T, a action) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// set puts a known deal in place: hands, top card, stock.
func set(g *state, h0, h1, pile, stock string) {
	parse := func(s string) []cards.Card {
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
	g.Hands = [2][]cards.Card{parse(h0), parse(h1)}
	g.Pile, g.Stock = parse(pile), parse(stock)
	g.Suit = g.top().Suit()
	g.Turn, g.Drew, g.Over, g.Winner = 0, false, false, -1
}

// The secrecy test: in linked games played to the end and into the next deal, the encoded view of each
// seat never holds a face of the other hand or of the stock. The other hand shows only once the deal is over.
func TestSecrecy(t *testing.T) {
	for n := range 40 {
		g := mk(t, `{"mode":"linked","level":1}`, uint64(n))
		steps, deals := 0, 0
		check := func(stage string) {
			for seat := range 2 {
				b, err := json.Marshal(g.ViewFor(seat))
				if err != nil {
					t.Fatal(err)
				}
				hidden := append([]cards.Card{}, g.Stock...)
				if !g.Over {
					hidden = append(hidden, g.Hands[1-seat]...)
				}
				if leak := cards.Leaks(b, hidden); len(leak) > 0 {
					t.Fatalf("game %d, %s, step %d: seat %d sees %v\n%s", n, stage, steps, seat, leak, b)
				}
				if err := CheckView(b); err != nil {
					t.Fatalf("game %d step %d: seat %d view fails its own check: %v\n%s", n, steps, seat, err, b)
				}
				if g.Over && seat == 0 {
					var v view
					json.Unmarshal(b, &v)
					if len(v.Shown) != len(g.Hands[1]) {
						t.Fatalf("game %d: the end card shows %d of %d cards", n, len(v.Shown), len(g.Hands[1]))
					}
				}
			}
		}
		check("deal")
		for deals < 2 {
			if steps++; steps > 5000 {
				t.Fatalf("game %d does not end", n)
			}
			if g.Over {
				check("end")
				deals++
				for seat := range 2 {
					if err := g.ActFor(seat, json.RawMessage(`{"again":true}`)); err != nil {
						t.Fatal(err)
					}
					check("again")
				}
				continue
			}
			seat := g.Turn
			a := g.choose(seat, 1+(n+seat)%3)
			if err := g.ActFor(seat, encode(t, a)); err != nil {
				t.Fatalf("game %d: seat %d %+v: %v", n, seat, a, err)
			}
			check("play")
		}
		if err := cards.Check(cards.Deck52(), true, g.Hands[0], g.Hands[1], g.Stock, g.Pile); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRules(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 1)
	set(g, "5H 8C KS 2D", "9H 3C 4S", "5S", "AD 6D 7D")
	refused(t, g, 1, `{"draw":true}`, "your turn")
	refused(t, g, 0, `{"play":"2D"}`, "play spades or a five")
	refused(t, g, 0, `{"play":"9H"}`, "not in your hand")
	refused(t, g, 0, `{"play":"8C"}`, "name a suit")
	refused(t, g, 0, `{"play":"8C","suit":4}`, "name a suit")
	refused(t, g, 0, `{"play":"5H","suit":1}`, "only an eight")
	refused(t, g, 0, `{"pass":true}`, "draw a card first")
	refused(t, g, 0, `{"draw":true,"pass":true}`, "unknown action")
	refused(t, g, 0, `{"suit":1}`, "unknown action")
	refused(t, g, 0, `{"play":"5H","x":1}`, "unknown action")
	refused(t, g, 0, `{"play":"5h"}`, "unknown action")
	refused(t, g, 2, `{"draw":true}`, "seat")
	refused(t, g, 0, `{"again":true}`, "not over")

	// The rank fits; then the eight names diamonds.
	if err := g.ActFor(0, json.RawMessage(`{"play":"5H"}`)); err != nil {
		t.Fatal(err)
	}
	if g.Suit != cards.Hearts || g.Turn != 1 {
		t.Fatalf("after 5H: suit %d turn %d", g.Suit, g.Turn)
	}
	if err := g.ActFor(1, json.RawMessage(`{"draw":true}`)); err != nil {
		t.Fatal(err)
	}
	refused(t, g, 1, `{"draw":true}`, "drew already")
	if err := g.ActFor(1, json.RawMessage(`{"pass":true}`)); err != nil {
		t.Fatal(err)
	}
	if !g.Lacks[1][cards.Hearts] {
		t.Fatal("the pass is not noted")
	}
	if err := g.ActFor(0, json.RawMessage(`{"play":"8C","suit":2}`)); err != nil {
		t.Fatal(err)
	}
	if g.Suit != cards.Diamonds {
		t.Fatalf("the eight named %d", g.Suit)
	}
	v := g.ViewFor(0).(view)
	if !v.Named || v.Suit != cards.Diamonds || v.Mine != "played the eight of clubs and named diamonds" {
		t.Fatalf("view after the eight: %+v", v)
	}

	// Going out scores the other hand.
	set(g, "KS", "8C 3H QD AS", "9S", "2C")
	if err := g.ActFor(0, json.RawMessage(`{"play":"KS"}`)); err != nil {
		t.Fatal(err)
	}
	if !g.Over || g.Winner != 0 || g.Points != 50+3+10+1 {
		t.Fatalf("the end: over %v winner %d points %d", g.Over, g.Winner, g.Points)
	}
	refused(t, g, 1, `{"draw":true}`, "deal is over")
	v = g.ViewFor(1).(view)
	if v.Result != "loss" || len(v.Shown) != 0 || v.Phase != "over" {
		t.Fatalf("the loser's end view: %+v", v)
	}
	if v = g.ViewFor(0).(view); v.Result != "win" || len(v.Shown) != 4 {
		t.Fatalf("the winner's end view: %+v", v)
	}
	// Linked: the next deal waits for both.
	if err := g.ActFor(0, json.RawMessage(`{"again":true}`)); err != nil {
		t.Fatal(err)
	}
	if !g.Over || !g.ViewFor(1).(view).TheyAgain {
		t.Fatal("one seat started the next deal alone")
	}
	if err := g.ActFor(1, json.RawMessage(`{"again":true}`)); err != nil {
		t.Fatal(err)
	}
	if g.Over || g.First != 1 || g.Turn != 1 || len(g.Hands[0]) != 7 || g.Wins[0] != 64 {
		t.Fatalf("next deal: over %v first %d wins %v", g.Over, g.First, g.Wins)
	}
}

// The stock runs out: the pile under the top card turns into a new stock. With nothing left, two passes
// end the deal and the smaller hand wins the difference.
func TestStockAndBlock(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1}`, 2)
	set(g, "2D 3D", "4D", "AC 5C 6C", "")
	if err := g.Act(json.RawMessage(`{"draw":true}`)); err != nil {
		t.Fatal(err)
	}
	if len(g.Pile) != 1 || g.top() != cards.Of(6, cards.Clubs) || len(g.Stock) != 1 {
		t.Fatalf("refill: pile %v stock %v", g.Pile, g.Stock)
	}
	set(g, "2D 3D", "4D", "6C", "")
	if v := g.ViewFor(0).(view); v.CanDraw || !v.CanPass {
		t.Fatalf("nothing to draw: %+v", v)
	}
	if err := g.Act(json.RawMessage(`{"pass":true}`)); err != nil {
		t.Fatal(err)
	}
	if err := g.do(1, action{Pass: true}); err != nil {
		t.Fatal(err)
	}
	if !g.Over || g.Winner != 1 || g.Points != 1 {
		t.Fatalf("blocked: over %v winner %d points %d", g.Over, g.Winner, g.Points)
	}
}

// A save is hostile: Load refuses broken ones and takes a good one back.
func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":3}`, 3)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	h0 := g.Hands[0][0].String()
	s := string(good)
	bad := map[string]string{
		"twice":    strings.Replace(s, `"hands":[["`+h0+`"`, `"hands":[["`+h0+`","`+h0+`"`, 1),
		"lost":     strings.Replace(s, `"hands":[["`+h0+`",`, `"hands":[[`, 1),
		"suit":     strings.Replace(s, `"suit":`, `"suit":9,"x":`, 1),
		"unknown":  strings.Replace(s, `{`, `{"x":1,`, 1),
		"level":    strings.Replace(s, `"level":3`, `"level":7`, 1),
		"mode":     strings.Replace(s, `"mode":"tablet"`, `"mode":"room"`, 1),
		"turn":     strings.Replace(s, `"turn":0`, `"turn":2`, 1),
		"wins":     strings.Replace(s, `"wins":[0,0]`, `"wins":[-1,0]`, 1),
		"card":     strings.Replace(s, `"`+h0+`"`, `"ZZ"`, 1),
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
	g := mk(t, `{"mode":"linked","level":1}`, 4)
	good, _ := json.Marshal(g.ViewFor(1))
	if err := CheckView(good); err != nil {
		t.Fatalf("a good view: %v", err)
	}
	s := string(good)
	bad := []string{
		strings.Replace(s, `"phase":"play"`, `"phase":"x"`, 1),
		strings.Replace(s, `"top":"`, `"top":"Z`, 1),
		strings.Replace(s, `"playable":[`, `"playable":[99,`, 1),
		strings.Replace(s, `"stockCount":`, `"stockCount":9999,"x":`, 1),
		strings.Replace(s, `"status":"`, `"status":"`+strings.Repeat("a", 400), 1),
		strings.Replace(s, `{`, `{"extra":1,`, 1),
		s + " x",
		`{"hand":[` + strings.Repeat(`"AS",`, 60) + `"AS"]}`,
		strings.Repeat(" ", 70<<10),
	}
	for i, b := range bad {
		if CheckView([]byte(b)) == nil {
			t.Errorf("case %d: a broken view passes", i)
		}
	}
}

// Level 3 beats level 1 in most matches; level 2 too.
func TestLevels(t *testing.T) {
	wins := func(level int) int {
		won := 0
		for n := range 200 {
			g := mk(t, `{"mode":"tablet","level":1}`, uint64(1000+n))
			g.deal(n % 2)
			for steps := 0; !g.Over; steps++ {
				if steps > 5000 {
					t.Fatal("a game does not end")
				}
				lv := 1
				if g.Turn == 1 {
					lv = level
				}
				if err := g.do(g.Turn, g.choose(g.Turn, lv)); err != nil {
					t.Fatal(err)
				}
			}
			if g.Winner == 1 {
				won++
			}
		}
		return won
	}
	w2, w3 := wins(2), wins(3)
	t.Logf("of 200 deals against level 1: level 2 wins %d, level 3 wins %d", w2, w3)
	if w2 < 110 || w3 < 110 {
		t.Fatalf("the higher levels are not stronger: %d, %d of 200", w2, w3)
	}
}

// The tablet moves only on its turn, after the pause, and not when the game changed meanwhile.
func TestThink(t *testing.T) {
	old := cards.Pause
	cards.Pause = 0
	defer func() { cards.Pause = old }()
	g := mk(t, `{"mode":"tablet","level":2}`, 5)
	if g.Think() != nil {
		t.Fatal("the tablet thinks on the player's turn")
	}
	set(g, "2D 3D", "4D 9C", "6C", "KH")
	g.Turn = 1
	job := g.Think()
	if job == nil {
		t.Fatal("the tablet does not think on its turn")
	}
	apply := job(context.Background())
	apply()
	if g.Turn != 0 || cards.Has(g.Hands[1], cards.Of(9, cards.Clubs)) {
		t.Fatalf("the tablet did not play 9C: %v", g.Hands[1])
	}
	if mk(t, `{"mode":"linked","level":1}`, 6).Think() != nil {
		t.Fatal("a linked game thinks")
	}
}
