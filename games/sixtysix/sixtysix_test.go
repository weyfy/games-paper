package sixtysix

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

// set puts a known deal in place: hands, the stock (top last) and the turned trump card; seat 0 leads.
// The other cards of the deck go to seat 1's tricks, worth no points here.
func set(g *state, h0, h1, stock, trump string) {
	g.Hands = [2][]cards.Card{parse(h0), parse(h1)}
	g.Stock = parse(stock)
	g.TrumpC = parse(trump)[0]
	g.TrumpUp, g.Trump, g.Closed = true, g.TrumpC.Suit(), -1
	g.Lead, g.Turn, g.Table, g.LastT, g.LastW = 0, 0, []cards.Card{}, []cards.Card{}, -1
	g.Points, g.Waiting, g.Tricks = [2]int{}, [2]int{}, [2]int{}
	g.Taken = [2][]cards.Card{{}, {}}
	g.Over, g.Winner, g.Game, g.Why = false, -1, 0, ""
	used := append(append(append(append([]cards.Card{}, g.Hands[0]...), g.Hands[1]...), g.Stock...), g.TrumpC)
	for _, c := range cards.Deck24() {
		if !cards.Has(used, c) {
			g.Taken[1] = append(g.Taken[1], c)
		}
	}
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
			if steps++; steps > 500 {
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
			check("play")
		}
		if err := cards.Check(cards.Deck24(), true, g.Hands[0], g.Hands[1], g.Stock, []cards.Card{g.TrumpC}, g.Table, g.Taken[0], g.Taken[1]); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTricksAndDrawing(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 1)
	set(g, "TH 9S KC QC JD AD", "AH 9H JS QS KS 9D", "JC 9C TS AC TD QD", "KH")
	refused(t, g, 1, `{"play":"AH"}`, "your turn")
	refused(t, g, 0, `{"play":"AH"}`, "not in your hand")
	refused(t, g, 0, `{"play":"TH","marry":true}`, "marriage")
	refused(t, g, 0, `{"exchange":true}`, "trump card")
	refused(t, g, 0, `{"play":"TH","close":true}`, "unknown action")
	refused(t, g, 0, `{"marry":true}`, "unknown action")
	refused(t, g, 0, `{"play":"TH","x":1}`, "unknown action")
	refused(t, g, 2, `{"play":"TH"}`, "seat")
	refused(t, g, 0, `{"again":true}`, "not over")

	// The open stock: any card may answer; the ace of hearts takes the ten.
	act(t, g, 0, `{"play":"TH"}`)
	if v := g.ViewFor(1).(view); len(v.Playable) != 6 || len(v.Table) != 1 {
		t.Fatalf("open stock: %+v", v)
	}
	act(t, g, 1, `{"play":"AH"}`)
	if g.Points[1] != 21 || g.Tricks[1] != 1 || g.Turn != 1 || g.Lead != 1 {
		t.Fatalf("after the trick: points %v turn %d", g.Points, g.Turn)
	}
	// The winner drew first: the top card of the stock (QD), then seat 0 the next (TD).
	if !cards.Has(g.Hands[1], cards.Of(cards.Queen, cards.Diamonds)) || !cards.Has(g.Hands[0], cards.Of(10, cards.Diamonds)) {
		t.Fatalf("drawing order: %v %v", g.Hands[0], g.Hands[1])
	}

	// A trump beats any other suit; a lower card of the led suit does not.
	act(t, g, 1, `{"play":"9D"}`)
	act(t, g, 0, `{"play":"AD"}`)
	if g.LastW != 0 || g.Points[0] != 11 {
		t.Fatalf("ace over nine: last %d points %v", g.LastW, g.Points)
	}
	act(t, g, 0, `{"play":"9S"}`)
	act(t, g, 1, `{"play":"9H"}`)
	if g.LastW != 1 || g.Points[1] != 21 {
		t.Fatalf("a trump nine: last %d points %v", g.LastW, g.Points)
	}
}

func TestMarriageExchangeClose(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 2)
	set(g, "KC QC 9H JD AD TS", "AH TH JS QS KS 9D", "JC 9C AS AC TD QD", "KH")
	// A marriage before the first trick waits for one.
	act(t, g, 0, `{"play":"QC","marry":true}`)
	if g.Waiting[0] != 20 || g.Points[0] != 0 {
		t.Fatalf("a marriage before a trick: waiting %v points %v", g.Waiting, g.Points)
	}
	if v := g.ViewFor(1).(view); !strings.Contains(v.Theirs, "marriage in clubs (20)") {
		t.Fatalf("the other does not see the marriage: %q", v.Theirs)
	}
	act(t, g, 1, `{"play":"9D"}`) // seat 0 keeps the trick: 3 + 0 + 20
	if g.Points[0] != 23 || g.Waiting[0] != 0 || g.Turn != 0 {
		t.Fatalf("the marriage counts with the trick: points %v", g.Points)
	}
	// Now the nine of trumps may take the trump card.
	if v := g.ViewFor(0).(view); !v.CanExchange || !v.CanClose {
		t.Fatalf("exchange and close are offered: %+v", v)
	}
	act(t, g, 0, `{"exchange":true}`)
	if g.TrumpC != cards.Of(9, cards.Hearts) || !cards.Has(g.Hands[0], cards.Of(cards.King, cards.Hearts)) {
		t.Fatalf("exchange: trump %v hand %v", g.TrumpC, g.Hands[0])
	}
	refused(t, g, 0, `{"exchange":true}`, "trump card")
	act(t, g, 0, `{"close":true}`)
	if g.Closed != 0 || g.TrumpUp {
		t.Fatal("the stock is not closed")
	}
	refused(t, g, 0, `{"close":true}`, "close")
	v := g.ViewFor(1).(view)
	if !v.Closed || v.ClosedByMe || !v.Strict || len(v.TrumpCard) != 0 {
		t.Fatalf("closed, as the other sees it: %+v", v)
	}
	// Strict: follow and beat. Seat 1 drew the ten of diamonds, so it must head the jack with it.
	act(t, g, 0, `{"play":"JD"}`)
	if v := g.ViewFor(1).(view); len(v.Playable) != 1 || v.Hand[v.Playable[0]] != cards.Of(10, cards.Diamonds) {
		t.Fatalf("must head the jack: playable %v of %v", v.Playable, v.Hand)
	}
	refused(t, g, 1, `{"play":"JS"}`, "follow diamonds")
	act(t, g, 1, `{"play":"TD"}`)
	// Seat 1 leads; seat 0 must follow spades and beat the queen with the ten.
	act(t, g, 1, `{"play":"QS"}`)
	if v := g.ViewFor(0).(view); len(v.Playable) != 1 || v.Hand[v.Playable[0]] != cards.Of(10, cards.Spades) {
		t.Fatalf("must beat the queen: %v of %v", v.Playable, v.Hand)
	}
	refused(t, g, 0, `{"play":"KC"}`, "follow spades")
	act(t, g, 0, `{"play":"TS"}`)
	// Seat 1 has no diamond left: on the ace it must trump.
	act(t, g, 0, `{"play":"AD"}`)
	if v := g.ViewFor(1).(view); len(v.Playable) != 2 {
		t.Fatalf("must trump with AH or TH: playable %v of %v", v.Playable, v.Hand)
	}
	refused(t, g, 1, `{"play":"JS"}`, "play a trump")
	act(t, g, 1, `{"play":"TH"}`)
	if g.LastW != 1 {
		t.Fatal("the trump did not take the ace")
	}
}

func TestEnds(t *testing.T) {
	// Reaching 66 ends the deal at once; the other under 33 gives 2 game points.
	g := mk(t, `{"mode":"linked","level":1}`, 3)
	set(g, "AH 9S", "TH 9D", "", "KH")
	g.TrumpUp, g.Points, g.Tricks = false, [2]int{50, 20}, [2]int{3, 2}
	act(t, g, 0, `{"play":"AH"}`)
	act(t, g, 1, `{"play":"TH"}`)
	if !g.Over || g.Winner != 0 || g.Game != 2 || g.Wins[0] != 2 {
		t.Fatalf("66: over %v winner %d game %d", g.Over, g.Winner, g.Game)
	}
	refused(t, g, 1, `{"play":"9D"}`, "deal is over")
	if v := g.ViewFor(1).(view); v.Result != "loss" || len(v.Shown) != 1 || v.Shown[0] != cards.Of(9, cards.Spades) {
		t.Fatalf("the loser's end view: %+v", v)
	}

	// The last trick of a drawn-out stock counts 10 and wins the deal.
	g = mk(t, `{"mode":"linked","level":1}`, 4)
	set(g, "9S", "JS", "", "KH")
	g.TrumpUp, g.Points, g.Tricks = false, [2]int{40, 45}, [2]int{4, 5}
	act(t, g, 0, `{"play":"9S"}`)
	act(t, g, 1, `{"play":"JS"}`)
	if !g.Over || g.Winner != 1 || g.Points[1] != 57 || g.Game != 1 {
		t.Fatalf("last trick: winner %d points %v game %d", g.Winner, g.Points, g.Game)
	}

	// A closer who misses 66 gives the other 2.
	g = mk(t, `{"mode":"linked","level":1}`, 5)
	set(g, "AS 9D", "TS JD", "QD QC", "KH")
	g.Points, g.Tricks = [2]int{30, 20}, [2]int{2, 2}
	act(t, g, 0, `{"close":true}`)
	act(t, g, 0, `{"play":"AS"}`)
	act(t, g, 1, `{"play":"TS"}`)
	act(t, g, 0, `{"play":"9D"}`)
	act(t, g, 1, `{"play":"JD"}`)
	if !g.Over || g.Winner != 1 || g.Game != 2 {
		t.Fatalf("failed close: winner %d game %d points %v", g.Winner, g.Game, g.Points)
	}

	// A marriage after a trick that reaches 66 ends the deal; the other without a trick gives 3.
	g = mk(t, `{"mode":"linked","level":1}`, 6)
	set(g, "KH QH 9S", "TS JD 9D", "QD QC", "AC")
	g.Points, g.Tricks = [2]int{50, 0}, [2]int{3, 0}
	act(t, g, 0, `{"play":"KH","marry":true}`)
	if !g.Over || g.Winner != 0 || g.Game != 3 || g.Points[0] != 70 {
		t.Fatalf("marriage to 66: over %v game %d points %v", g.Over, g.Game, g.Points)
	}
	// A deal is not the end of the round for the room: at a table of two tablets the match stays on the table.
	if over, _ := g.Outcome(); over {
		t.Fatalf("the room's round ended with the deal at %v game points", g.Wins)
	}

	// Seven game points win the match; the next deal starts a new one.
	g.Wins = [2]int{7, 2}
	if v := g.ViewFor(0).(view); !v.MatchOver {
		t.Fatal("the match is not over at 7")
	}
	if over, won := g.Outcome(); !over || won != 0 {
		t.Fatalf("the match end: over %v, winner %d", over, won)
	}
	act(t, g, 0, `{"again":true}`)
	if !g.Over {
		t.Fatal("one seat started the next deal alone")
	}
	act(t, g, 1, `{"again":true}`)
	if g.Over || g.Wins != [2]int{} || len(g.Hands[0]) != 6 || g.Lead != g.Dealer^1 {
		t.Fatalf("a new match: over %v wins %v", g.Over, g.Wins)
	}
}

// A save is hostile: Load refuses broken ones and takes a good one back.
func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":3}`, 7)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	h0 := g.Hands[0][0].String()
	s := string(good)
	bad := map[string]string{
		"twice":    strings.Replace(s, `"hands":[["`+h0+`"`, `"hands":[["`+h0+`","`+h0+`"`, 1),
		"lost":     strings.Replace(s, `"hands":[["`+h0+`",`, `"hands":[[`, 1),
		"trump":    strings.Replace(s, `"trump":`, `"trump":9,"x":`, 1),
		"unknown":  strings.Replace(s, `{`, `{"x":1,`, 1),
		"level":    strings.Replace(s, `"level":3`, `"level":7`, 1),
		"turn":     strings.Replace(s, `"turn":0`, `"turn":2`, 1),
		"points":   strings.Replace(s, `"points":[0,0]`, `"points":[-5,0]`, 1),
		"closed":   strings.Replace(s, `"closed":-1`, `"closed":4`, 1),
		"card":     strings.Replace(s, `"`+h0+`"`, `"2S"`, 1),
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
	good, _ := json.Marshal(g.ViewFor(1))
	if err := CheckView(good); err != nil {
		t.Fatalf("a good view: %v", err)
	}
	s := string(good)
	bad := []string{
		strings.Replace(s, `"phase":"play"`, `"phase":"x"`, 1),
		strings.Replace(s, `"trumpCard":["`, `"trumpCard":["AS","`, 1),
		strings.Replace(s, `"playable":[`, `"playable":[99,`, 1),
		strings.Replace(s, `"points":0`, `"points":9999`, 1),
		strings.Replace(s, `"goal":7`, `"goal":70`, 1),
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

// The higher levels win more game points than level 1.
func TestLevels(t *testing.T) {
	points := func(level int) (int, int) {
		var won [2]int
		for n := range 300 {
			g := mk(t, `{"mode":"tablet","level":1}`, uint64(1000+n))
			g.deal(n % 2)
			for steps := 0; !g.Over; steps++ {
				if steps > 500 {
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
			won[g.Winner] += g.Game
		}
		return won[1], won[0]
	}
	for _, lv := range []int{2, 3} {
		a, b := points(lv)
		t.Logf("level %d against level 1 over 300 deals: %d game points to %d", lv, a, b)
		if a < b*3/2 {
			t.Errorf("level %d is not stronger: %d to %d", lv, a, b)
		}
	}
}

// The tablet moves only on its turn, after the pause, and not when the game changed meanwhile.
func TestThink(t *testing.T) {
	old := cards.Pause
	cards.Pause = 0
	defer func() { cards.Pause = old }()
	g := mk(t, `{"mode":"tablet","level":2}`, 9)
	set(g, "TH 9S KC QC JD AD", "AH 9H JS QS KS 9D", "JC 9C TS AC TD QD", "KH")
	if g.Think() != nil {
		t.Fatal("the tablet thinks on the player's turn")
	}
	act(t, g, 0, `{"play":"TH"}`)
	job := g.Think()
	if job == nil {
		t.Fatal("the tablet does not think on its turn")
	}
	job(context.Background())()
	if g.LastW != 1 || cards.Has(g.Hands[1], cards.Of(cards.Ace, cards.Hearts)) {
		t.Fatalf("level 2 lets a ten go: last %d hand %v", g.LastW, g.Hands[1])
	}
	// A move that comes after the game changed is dropped.
	g.Turn = 1
	job = g.Think()
	g.Moves++
	if apply := job(context.Background()); apply != nil {
		apply()
	}
	if g.Turn != 1 {
		t.Fatal("a stale move applied")
	}
	if mk(t, `{"mode":"linked","level":1}`, 10).Think() != nil {
		t.Fatal("a linked game thinks")
	}
}
