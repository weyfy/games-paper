package cribbage

import (
	"context"
	"encoding/json"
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

func q(c cards.Card) string { return `"` + c.String() + `"` }

// setPlay puts a deal in the play with known hands (four each), crib and starter; seat 0 is the non-dealer.
func setPlay(g *state, h0, h1, crib, starter string) {
	g.Hands = [2][]cards.Card{parse(h0), parse(h1)}
	g.Played = [2][]cards.Card{{}, {}}
	g.Crib = parse(crib)
	g.Starter, g.Cut = parse(starter)[0], true
	g.Stock = []cards.Card{}
	for _, c := range cards.Deck52() {
		if !cards.Has(g.Hands[0], c) && !cards.Has(g.Hands[1], c) && !cards.Has(g.Crib, c) && c != g.Starter {
			g.Stock = append(g.Stock, c)
		}
	}
	g.Dealer, g.Step, g.Turn, g.Count, g.Pile, g.Shows = 1, stepPlay, 0, 0, []cards.Card{}, []show{}
	g.Said = said{Seat: -1, Parts: []part{}}
}

func TestCountHand(t *testing.T) {
	for _, c := range []struct {
		hand, starter string
		crib          bool
		want          int
		text          string
	}{
		{"5H 5D 5S JC", "5C", false, 29, "eight fifteens 16, four of a kind 12, right jack 1"},
		{"5H 5D 5S JC", "5C", true, 29, ""},
		{"4H 5H 6H 7H", "8D", false, 2*2 + 5 + 4, "two fifteens 4, run of five 5, flush 4"},
		{"4H 5H 6H 7H", "8D", true, 2*2 + 5, "two fifteens 4, run of five 5"},
		{"4H 5H 6H 7H", "8H", true, 2*2 + 5 + 5, ""},
		{"3S 3D 4C 5H", "9C", false, 2*2 + 2 + 3*2, "two fifteens 4, pair 2, two runs of three 6"},
		{"AS 2D 3C KH", "QH", false, 2*2 + 3, "two fifteens 4, run of three 3"},
		{"2S 4D 6C 8H", "TH", false, 0, ""},
		{"JH 5D 9C 2S", "KH", false, 2*2 + 1, "two fifteens 4, right jack 1"},
		{"7S 7D 8C 8H", "9C", false, 4*2 + 2*2 + 3*4, "four fifteens 8, pair 2, pair 2, four runs of three 12"},
		{"TS JD QC KH", "5C", false, 4*2 + 4, "four fifteens 8, run of four 4"},
	} {
		ps := countHand(parse(c.hand), parse(c.starter)[0], c.crib)
		if total(ps) != c.want || c.text != "" && words(ps) != c.text {
			t.Errorf("%s with %s (crib %v): %d %q, want %d %q", c.hand, c.starter, c.crib, total(ps), words(ps), c.want, c.text)
		}
	}
}

func TestPegPoints(t *testing.T) {
	for _, c := range []struct {
		pile string
		want int
		text string
	}{
		{"7S 8D", 2, "fifteen 2"},
		{"5S 5D", 2, "pair 2"},
		{"5S 5D 5C", 8, "fifteen 2, three of a kind 6"},
		{"4S 4D 4C 4H", 12, "four of a kind 12"},
		{"3S 5D 4C", 3, "run of three 3"},
		{"3S 5D 4C 6H", 4, "run of four 4"},
		{"3S 5D 4C 3H", 5, "fifteen 2, run of three 3"},
		{"3S 5D 4C 3H 2C", 0 + 4, "run of four 4"},
		{"TS 9D 2C KH", 2, "thirty-one 2"},
		{"TS 9D 2C", 0, ""},
		{"TS TD AC KH 5D", 0, ""},
		{"KS QD 6C 5D", 2, "thirty-one 2"},
		{"2S 3S 4D", 3, "run of three 3"},
		{"6S 4S 5D", 2 + 3, "fifteen 2, run of three 3"},
	} {
		p := parse(c.pile)
		n := 0
		for _, x := range p {
			n += value(x)
		}
		ps := pegPoints(p, n)
		if total(ps) != c.want || words(ps) != c.text {
			t.Errorf("%s: %d %q, want %d %q", c.pile, total(ps), words(ps), c.want, c.text)
		}
	}
}

func TestDealAndCrib(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 1)
	if g.Step != stepCrib || len(g.Hands[0]) != 6 || len(g.Hands[1]) != 6 || len(g.Stock) != 40 || g.Cut || g.Dealer != 1 {
		t.Fatalf("the deal: step %s hands %d %d stock %d", g.Step, len(g.Hands[0]), len(g.Hands[1]), len(g.Stock))
	}
	h := g.Hands[0]
	refused(t, g, 0, `{"crib":[`+q(h[0])+`]}`, "two of your")
	refused(t, g, 0, `{"crib":[`+q(h[0])+`,`+q(h[0])+`]}`, "two of your")
	refused(t, g, 0, `{"crib":[`+q(h[0])+`,`+q(g.Hands[1][0])+`]}`, "two of your")
	refused(t, g, 0, `{"play":`+q(h[0])+`}`, "not in the play")
	refused(t, g, 0, `{"next":true}`, "not at the show")
	act(t, g, 0, `{"crib":[`+q(h[0])+`,`+q(h[1])+`]}`)
	refused(t, g, 0, `{"crib":[`+q(g.Hands[0][0])+`,`+q(g.Hands[0][1])+`]}`, "you gave")
	if v := viewOf(t, g, 1); !v.TheyGave || v.IGave || !v.MyTurn || v.CribCount != 2 || v.Starter != "" {
		t.Fatalf("seat 1 after seat 0 gave: %+v", v)
	}
	act(t, g, 1, `{"crib":[`+q(g.Hands[1][2])+`,`+q(g.Hands[1][5])+`]}`)
	if g.Step != stepPlay || !g.Cut || len(g.Stock) != 39 || len(g.Crib) != 4 || g.Turn != 0 {
		t.Fatalf("after both gave: step %s cut %v stock %d turn %d", g.Step, g.Cut, len(g.Stock), g.Turn)
	}
	if v := viewOf(t, g, 0); v.Starter != g.Starter.String() || len(v.Hand) != 4 {
		t.Fatalf("the starter does not show: %+v", v)
	}
}

func TestJackTurned(t *testing.T) {
	for seed := range uint64(400) {
		g := mk(t, `{"mode":"linked","level":1}`, seed)
		act(t, g, 0, `{"crib":[`+q(g.Hands[0][0])+`,`+q(g.Hands[0][1])+`]}`)
		act(t, g, 1, `{"crib":[`+q(g.Hands[1][0])+`,`+q(g.Hands[1][1])+`]}`)
		if g.Starter.Rank() == cards.Jack {
			if g.Points != [2]int{0, 2} || viewOf(t, g, 1).Said != "jack turned 2" {
				t.Fatalf("a jack turned: points %v", g.Points)
			}
			return
		}
		if g.Points != [2]int{} {
			t.Fatalf("seed %d: points without a jack: %v", seed, g.Points)
		}
	}
	t.Fatal("no jack turned in 400 deals")
}

func TestThePlay(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 2)
	setPlay(g, "7S 8D KH 4C", "8C 5D TS 3H", "AS AD 2C 2H", "9H")
	refused(t, g, 1, `{"play":"8C"}`, "your turn")
	refused(t, g, 0, `{"play":"8C"}`, "not in your hand")
	act(t, g, 0, `{"play":"7S"}`)
	act(t, g, 1, `{"play":"8C"}`) // fifteen 2
	if g.Points != [2]int{0, 2} || viewOf(t, g, 1).Said != "fifteen 2" || viewOf(t, g, 0).SaidWho != 2 {
		t.Fatalf("fifteen: points %v said %+v", g.Points, g.Said)
	}
	act(t, g, 0, `{"play":"8D"}`) // 23, pair 2
	if g.Points != [2]int{2, 2} || g.Count != 23 {
		t.Fatalf("pair: points %v count %d", g.Points, g.Count)
	}
	refused(t, g, 1, `{"play":"TS"}`, "over 31")
	act(t, g, 1, `{"play":"5D"}`) // 28; seat 0 holds KH 4C: can not play 4? 28+4=32. Seat 1 holds TS 3H: 3 fits.
	if g.Turn != 1 || !g.Said.Go || viewOf(t, g, 1).GoBy != 2 || viewOf(t, g, 0).GoBy != 1 {
		t.Fatalf("seat 0 says go: turn %d said %+v", g.Turn, g.Said)
	}
	act(t, g, 1, `{"play":"3H"}`) // 31: 2
	if g.Points != [2]int{2, 4} || g.Count != 0 || len(g.Pile) != 0 || g.Turn != 0 || words(g.Said.Parts) != "thirty-one 2" {
		t.Fatalf("thirty-one: points %v count %d turn %d", g.Points, g.Count, g.Turn)
	}
	act(t, g, 0, `{"play":"KH"}`) // 10
	act(t, g, 1, `{"play":"TS"}`) // 20
	act(t, g, 0, `{"play":"4C"}`) // 24, last card 1, then the show
	if g.Said.Seat != 0 || words(g.Said.Parts) != "last card 1" {
		t.Fatalf("last card: said %+v", g.Said)
	}
	// The show: seat 0 (non-dealer) 7S 8D KH 4C + 9H: fifteen (7 8) 2, run 7 8 9: 3 = 5.
	// Seat 1: 8C 5D TS 3H + 9H: fifteens 5+TS, ... counted by countHand; the crib AS AD 2C 2H + 9H: pairs 4.
	if g.Step != stepShow || len(g.Shows) != 3 || g.Shows[0].Seat != 0 || !g.Shows[2].Crib || g.Shows[2].Seat != 1 {
		t.Fatalf("the show: %+v", g.Shows)
	}
	want0 := total(countHand(parse("7S 8D KH 4C"), parse("9H")[0], false))
	want1 := total(countHand(parse("8C 5D TS 3H"), parse("9H")[0], false)) + total(countHand(parse("AS AD 2C 2H"), parse("9H")[0], true))
	if want0 != 5 || g.Points != [2]int{3 + want0, 4 + want1} {
		t.Fatalf("after the show: points %v, want %d and %d more", g.Points, want0, want1)
	}
	v := viewOf(t, g, 0)
	if v.Shows[0].Text != "fifteen 2, run of three 3" || !v.Shows[0].Mine || v.Shows[2].Mine || !v.MyTurn {
		t.Fatalf("the show's words: %+v", v.Shows)
	}
	act(t, g, 0, `{"next":true}`)
	refused(t, g, 0, `{"crib":["2S","3S"]}`, "")
	if g.Step != stepShow || !viewOf(t, g, 1).TheyReady {
		t.Fatal("one Next dealt again in a linked game")
	}
	act(t, g, 1, `{"next":true}`)
	if g.Step != stepCrib || g.Dealer != 0 || g.Turn != 1 || len(g.Hands[0]) != 6 {
		t.Fatalf("the next deal: step %s dealer %d", g.Step, g.Dealer)
	}
}

func TestGameEndsAt121(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 3)
	setPlay(g, "7S 8D KH 4C", "8C 5D TS 3H", "AS AD 2C 2H", "9H")
	g.Points, g.Back = [2]int{118, 120}, [2]int{110, 115}
	act(t, g, 0, `{"play":"7S"}`)
	act(t, g, 1, `{"play":"8C"}`) // fifteen 2: 122, stops at 121
	if !g.Over || g.Winner != 1 || g.Points != [2]int{118, 121} || g.Back[1] != 120 || g.Wins != [2]int{0, 1} {
		t.Fatalf("the end: over %v winner %d points %v", g.Over, g.Winner, g.Points)
	}
	v := viewOf(t, g, 0)
	if v.Result != "loss" || v.Phase != "over" || v.MyTurn {
		t.Fatalf("the end view: %+v", v)
	}
	refused(t, g, 0, `{"play":"8D"}`, "over")
	act(t, g, 0, `{"again":true}`)
	act(t, g, 1, `{"again":true}`)
	if g.Over || g.Points != [2]int{} || g.Step != stepCrib {
		t.Fatalf("again: %v %v", g.Over, g.Points)
	}
	// The show stops at 121: the later counts show, unscored.
	g = mk(t, `{"mode":"linked","level":1}`, 3)
	setPlay(g, "5H 5D 5S JC", "AC 2D 3S 7H", "8S 9S KD QD", "5C")
	g.Points = [2]int{100, 120}
	for !g.Over && g.Step == stepPlay {
		s := g.Turn
		for _, c := range g.Hands[s] {
			if g.Count+value(c) <= 31 {
				act(t, g, s, `{"play":`+q(c)+`}`)
				break
			}
		}
	}
	if g.Over && g.Winner == 0 && g.Step == stepShow && (!g.Shows[0].Scored || g.Shows[1].Scored || g.Shows[2].Scored) {
		t.Fatalf("the show past 121: %+v", g.Shows)
	}
}

// The hostile seat: wrong turn, wrong type, huge text, a move for the other seat.
func TestHostileActions(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":2}`, 4)
	h := g.Hands[0]
	for _, a := range []struct {
		seat    int
		a, want string
	}{
		{1, `{"crib":["2S","3S"]}`, "no such seat"},
		{-1, `{"next":true}`, "no such seat"},
		{0, `{"crib":"2S"}`, "unknown action"},
		{0, `{"crib":[1,2]}`, "unknown action"},
		{0, `{"crib":[]}`, "two of your"},
		{0, `{"crib":[` + q(h[0]) + `,` + q(h[1]) + `,` + q(h[2]) + `]}`, "two of your"},
		{0, `{"play":true}`, "unknown action"},
		{0, `{"play":"ZZ"}`, "unknown action"},
		{0, `{"next":1}`, "unknown action"},
		{0, `{"play":` + q(h[0]) + `,"next":true}`, "unknown action"},
		{0, `{}`, "unknown action"},
		{0, `{"again":true}`, "not over"},
		{0, `{"crib":["` + strings.Repeat("A", 300000) + `"]}`, "unknown action"},
		{0, `{"seat":1,"next":true}`, "unknown action"},
	} {
		refused(t, g, a.seat, a.a, a.want)
	}
	if _, err := newGame(json.RawMessage(`{"mode":"same","level":1}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("two on one tablet accepted: the hands are secret")
	}
	if _, err := newGame(json.RawMessage(`{"mode":"tablet","level":4}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("level 4 accepted")
	}
}

// The tablet's choices read only what it may know: the same open cards and a different hidden hand give the
// same choice.
func TestTabletKnowsNoHiddenCard(t *testing.T) {
	for seed := range uint64(60) {
		for lv := 1; lv <= levels; lv++ {
			g := mk(t, `{"mode":"linked","level":1}`, seed)
			h := append([]cards.Card{}, g.Hands[1]...)
			a := chooseCrib(h, true, lv, kit.Rand(seed, 3), nil)
			b := chooseCrib(h, true, lv, kit.Rand(seed, 3), nil)
			if a != b {
				t.Fatal("the crib choice is not fixed by its inputs")
			}
			// The play: the other hand is not an input at all; two games that differ only in seat 0's hand.
			setPlay(g, "7S 8D KH 4C", "8C 5D TS 3H", "AS AD 2C 2H", "9H")
			act(t, g, 0, `{"play":"7S"}`)
			g2 := mk(t, `{"mode":"linked","level":1}`, seed)
			setPlay(g2, "7S 9D QH 6C", "8C 5D TS 3H", "AS AD 2C 2H", "9H")
			act(t, g2, 0, `{"play":"7S"}`)
			c1 := choosePlay(g.Hands[1], g.Pile, g.Count, g.seenBy(1), lv, kit.Rand(seed, 4), nil)
			c2 := choosePlay(g2.Hands[1], g2.Pile, g2.Count, g2.seenBy(1), lv, kit.Rand(seed, 4), nil)
			if c1 != c2 {
				t.Fatalf("seed %d level %d: the tablet plays %v or %v by the other's hidden hand", seed, lv, c1, c2)
			}
		}
	}
}

// The tablet's work: capped by a count of hand counts, never an illegal card, and its time on this machine.
func TestTabletWorkAndLegal(t *testing.T) {
	cards.Pause = 0
	worst, slow := 0, time.Duration(0)
	for seed := range uint64(150) {
		lv := 1 + int(seed%levels)
		g := mk(t, `{"mode":"tablet","level":`+itoa(lv)+`}`, seed)
		r := kit.Rand(seed, 5)
		for deals := 0; deals < 3 && !g.Over; {
			switch g.Step {
			case stepCrib:
				work := 0
				t0 := time.Now()
				c := chooseCrib(g.Hands[0], g.Dealer == 0, 3, r, &work)
				slow = max(slow, time.Since(t0))
				worst = max(worst, work)
				act(t, g, 0, `{"crib":[`+q(c[0])+`,`+q(c[1])+`]}`)
			case stepPlay:
				if g.Turn == 0 {
					c := choosePlay(g.Hands[0], g.Pile, g.Count, g.seenBy(0), lv, r, nil)
					act(t, g, 0, `{"play":`+q(c)+`}`)
					continue
				}
				job := g.Think()
				if job == nil {
					t.Fatal("no card from the tablet at its turn")
				}
				before, _ := g.Save()
				job(context.Background())()
				after, _ := g.Save()
				if string(after) == string(before) {
					t.Fatal("the tablet's card did nothing")
				}
				if _, err := load(after); err != nil {
					t.Fatalf("seed %d: the save after the tablet's card: %v", seed, err)
				}
			case stepShow:
				act(t, g, 0, `{"next":true}`)
				deals++
			}
		}
	}
	if worst > maxCounts {
		t.Fatalf("a crib choice made %d hand counts, over the cap %d", worst, maxCounts)
	}
	t.Logf("150 games of three deals; the most work of one crib choice: %d hand counts (cap %d), slowest %v here", worst, maxCounts, slow)
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// Many random games to the end: every action is legal or refused without a change; every save loads.
func TestRandomGames(t *testing.T) {
	ends := 0
	for seed := range uint64(40) {
		g := mk(t, `{"mode":"linked","level":1}`, seed)
		r := kit.Rand(seed, 6)
		for step := 0; !g.Over; step++ {
			if step > 5000 {
				t.Fatalf("seed %d: no end", seed)
			}
			s := r.IntN(2)
			h := g.Hands[s]
			var a string
			switch {
			case g.Step == stepCrib && len(h) == dealt:
				a = `{"crib":[` + q(h[r.IntN(3)]) + `,` + q(h[3+r.IntN(3)]) + `]}`
			case g.Step == stepPlay && len(h) > 0:
				a = `{"play":` + q(h[r.IntN(len(h))]) + `}`
			default:
				a = `{"next":true}`
			}
			before, _ := g.Save()
			if err := g.ActFor(s, json.RawMessage(a)); err != nil {
				if after, _ := g.Save(); string(after) != string(before) {
					t.Fatalf("a refused %s changed the game", a)
				}
				continue
			}
			b, _ := g.Save()
			if _, err := load(b); err != nil {
				t.Fatalf("seed %d after %s: %v\n%s", seed, a, err, b)
			}
			for seat := range 2 {
				viewOf(t, g, seat)
			}
		}
		ends++
	}
	t.Logf("%d random linked games played to 121", ends)
}

// The secrecy test: before the show no view holds a face of the other's unplayed cards, the crib, the stock
// or (before the cut) the starter.
func TestSecrecy(t *testing.T) {
	for seed := range uint64(40) {
		g := mk(t, `{"mode":"linked","level":1}`, seed)
		r := kit.Rand(seed, 7)
		for step := 0; step < 400 && !g.Over; step++ {
			for seat := range 2 {
				b, _ := json.Marshal(g.ViewFor(seat))
				hidden := append(append([]cards.Card{}, g.Hands[1-seat]...), g.Stock...)
				if g.Step != stepShow {
					hidden = append(hidden, g.Crib...)
				}
				if leak := cards.Leaks(b, hidden); len(leak) > 0 {
					t.Fatalf("seed %d step %s: seat %d sees %v\n%s", seed, g.Step, seat, leak, b)
				}
			}
			s := r.IntN(2)
			h := g.Hands[s]
			switch {
			case g.Step == stepCrib && len(h) == dealt:
				g.ActFor(s, json.RawMessage(`{"crib":[`+q(h[0])+`,`+q(h[5])+`]}`))
			case g.Step == stepPlay && g.Turn == s:
				g.ActFor(s, json.RawMessage(`{"play":`+q(choosePlay(h, g.Pile, g.Count, g.seenBy(s), 2, r, nil))+`}`))
			default:
				g.ActFor(s, json.RawMessage(`{"next":true}`))
			}
		}
	}
}

func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 7)
	setPlay(g, "7S 8D KH 4C", "8C 5D TS 3H", "AS AD 2C 2H", "9H")
	act(t, g, 0, `{"play":"7S"}`)
	act(t, g, 1, `{"play":"8C"}`)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	for _, bad := range []struct{ from, to string }{
		{`"points":[0,2]`, `"points":[122,2]`},
		{`"points":[0,2]`, `"points":[-1,2]`},
		{`"points":[0,2]`, `"points":[121,2]`},
		{`"back":[0,0]`, `"back":[0,5]`},
		{`"dealer":1`, `"dealer":2`},
		{`"step":"play"`, `"step":"show"`},
		{`"step":"play"`, `"step":"crib"`},
		{`"step":"play"`, `"step":"deal"`},
		{`"count":15`, `"count":16`},
		{`"count":15`, `"count":32`},
		{`"turn":0`, `"turn":2`},
		{`"winner":-1`, `"winner":0`},
		{`"over":false`, `"over":true`},
		{`"cut":true`, `"cut":false`},
		{`"pile":["7S","8C"]`, `"pile":["7S","7S"]`},
		{`"pile":["7S","8C"]`, `"pile":["8C"]`},
		{`"played":[["7S"],["8C"]]`, `"played":[["7S"],["8C","TS"]]`},
		{`"crib":["AS"`, `"crib":["AS","3D"`},
		{`"seat":1`, `"seat":5`},
		{`"name":"`, `"name":"` + strings.Repeat("x", 50)},
		{`"mode":"linked"`, `"mode":"same"`},
		{`"level":1`, `"level":0`},
		{`"moves":2`, `"moves":-1`},
		{`"shows":[]`, `"shows":[{"seat":0,"crib":false,"cards":[],"parts":[],"scored":true}]`},
	} {
		s := strings.Replace(string(good), bad.from, bad.to, 1)
		if s == string(good) {
			t.Fatalf("the save holds no %s:\n%s", bad.from, good)
		}
		if _, err := load([]byte(s)); err == nil {
			t.Fatalf("a save with %s loaded", bad.to)
		}
	}
	if _, err := load([]byte(`{"hands":` + strings.Repeat("[", 100000) + `}`)); err == nil {
		t.Fatal("a deep save loaded")
	}
}

// At the crib, each hand holds six cards or, once its two are given, four, and the crib holds
// two for each hand that gave. A save that breaks only this does not load.
func TestHostileCribSave(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 9)
	if g.Step != stepCrib || len(g.Hands[0]) != dealt || len(g.Hands[1]) != dealt || len(g.Crib) != 0 {
		t.Fatalf("not a fresh deal: %s %d %d %d", g.Step, len(g.Hands[0]), len(g.Hands[1]), len(g.Crib))
	}
	good, _ := g.Save()
	from := func(change func(h *state)) []byte {
		h := &state{}
		if err := json.Unmarshal(good, h); err != nil {
			t.Fatal(err)
		}
		change(h)
		b, _ := json.Marshal(h)
		return b
	}
	move := func(src, dst *[]cards.Card, n int) {
		*dst = append(*dst, (*src)[len(*src)-n:]...)
		*src = (*src)[:len(*src)-n]
	}
	if _, err := load(from(func(h *state) { move(&h.Hands[0], &h.Crib, 2) })); err != nil {
		t.Fatalf("one hand gave its two: %v", err)
	}
	for name, change := range map[string]func(h *state){
		"a hand of five":            func(h *state) { move(&h.Hands[0], &h.Stock, 1) },
		"a hand of three":           func(h *state) { move(&h.Hands[1], &h.Stock, 3) },
		"one gave, the crib empty":  func(h *state) { move(&h.Hands[0], &h.Stock, 2) },
		"one gave, a crib of four":  func(h *state) { move(&h.Hands[0], &h.Crib, 2); move(&h.Stock, &h.Crib, 2) },
		"none gave, a crib of two":  func(h *state) { move(&h.Stock, &h.Crib, 2) },
		"both gave, still the crib": func(h *state) { move(&h.Hands[0], &h.Crib, 2); move(&h.Hands[1], &h.Crib, 2) },
	} {
		if _, err := load(from(change)); err == nil {
			t.Errorf("%s: a hostile save loads", name)
		}
	}
}

func TestCheckView(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 8)
	setPlay(g, "7S 8D KH 4C", "8C 5D TS 3H", "AS AD 2C 2H", "9H")
	act(t, g, 0, `{"play":"7S"}`)
	act(t, g, 1, `{"play":"8C"}`)
	good, _ := json.Marshal(g.ViewFor(0))
	if err := CheckView(good); err != nil {
		t.Fatalf("a good view: %v\n%s", err, good)
	}
	var m map[string]json.RawMessage
	for _, bad := range []struct{ key, val string }{
		{"step", `"deal"`},
		{"points", `[122,0]`},
		{"back", `[50,0]`},
		{"goal", `61`},
		{"count", `32`},
		{"pile", `["7S","7S"]`},
		{"pileMine", `[true]`},
		{"myPlayed", `["7S","8C"]`},
		{"hand", `["2C","3C","4C","5C","6C","7C","8C"]`},
		{"starter", `"X"`},
		{"saidWho", `3`},
		{"goBy", `-1`},
		{"said", `"` + strings.Repeat("x", 400) + `"`},
		{"shows", `[{"mine":true,"crib":false,"cards":["2C"],"text":"","total":0,"scored":true}]`},
		{"shows", `[{"mine":true,"crib":false,"cards":["2C","3C","4C","5C"],"text":"","total":30,"scored":true}]`},
		{"playable", `[9]`},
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
