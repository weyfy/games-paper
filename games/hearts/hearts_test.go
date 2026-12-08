package hearts

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
	"time"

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

// seatOf: the seat of a person's place.
func seatOf(p int) int { return p / 2 }

// step makes one move of a game: a person's pass, card or Next (chosen at level lv[p]), or the tablet's card
// through Think. It fails the test on an illegal card.
func step(t *testing.T, g *state, r *rand.Rand, lv [places]int) {
	t.Helper()
	switch g.Step {
	case stepPass:
		for p := range places {
			if g.person(p) && len(g.Passed[p]) == 0 {
				c := choosePass(g.Hands[p], lv[p], r)
				act(t, g, seatOf(p), `{"pass":`+cardsJSON(c[:])+`}`)
				return
			}
		}
		t.Fatal("no one to pass")
	case stepScore:
		for s := range g.Seats() {
			if !g.Ready[s] {
				act(t, g, s, `{"next":true}`)
				return
			}
		}
	default:
		p := g.Turn
		if g.person(p) {
			c := choosePlay(g.knowFor(p), lv[p], r, nil)
			act(t, g, seatOf(p), `{"play":"`+c.String()+`"}`)
			return
		}
		ok := legal(g.Hands[p], g.Trick, len(g.Tricks) == 0, g.broken())
		job := g.Think()
		if job == nil {
			t.Fatal("the tablet does not play its place")
		}
		n := len(g.Hands[p])
		job(context.Background())()
		if len(g.Hands[p]) != n-1 || !cards.Has(ok, g.Trick0Last()) {
			t.Fatalf("the tablet played no legal card at place %d", p)
		}
	}
}

// Trick0Last: the card played last (in the open trick, or the last card of the last trick).
func (g *state) Trick0Last() cards.Card {
	if len(g.Trick) > 0 {
		return g.Trick[len(g.Trick)-1]
	}
	t := g.Tricks[len(g.Tricks)-1].Cards
	return t[len(t)-1]
}

func TestDeal(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":2}`, 1)
	if g.Step != stepPass || passTo(g.Deal) != 1 {
		t.Fatalf("the first deal passes to the left: %s %d", g.Step, passTo(g.Deal))
	}
	piles := [][]cards.Card{}
	for p := range places {
		piles = append(piles, g.Hands[p], g.Passed[p])
		want := 0
		if p > 0 {
			want = passN // the tablet's places pass at the deal
		}
		if len(g.Passed[p]) != want || len(g.Hands[p])+len(g.Passed[p]) != handSize {
			t.Fatalf("place %d: hand %d, passed %d", p, len(g.Hands[p]), len(g.Passed[p]))
		}
	}
	if err := cards.Check(cards.Deck52(), true, piles...); err != nil {
		t.Fatal(err)
	}
	if want := [4]int{1, 3, 2, 0}; [4]int{passTo(0), passTo(1), passTo(2), passTo(3)} != want || passTo(4) != 1 {
		t.Fatal("the pass goes left, right, across, none, then again")
	}
	g.Deal = 3
	g.deal()
	if g.Step != stepPlay || !cards.Has(g.Hands[g.Turn], twoClubs) || g.Leader != g.Turn {
		t.Fatal("a deal without a pass starts with the two of clubs")
	}
}

func TestPass(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":2}`, 2)
	h := append([]cards.Card{}, g.Hands[0]...)
	refused(t, g, 0, `{"pass":`+cardsJSON(h[:2])+`}`, "pass three")
	refused(t, g, 0, `{"pass":`+cardsJSON([]cards.Card{h[0], h[0], h[1]})+`}`, "pass three")
	other := g.Hands[1][0]
	refused(t, g, 0, `{"pass":`+cardsJSON([]cards.Card{h[0], h[1], other})+`}`, "pass three")
	refused(t, g, 0, `{"play":"`+h[0].String()+`"}`, "not in the play")
	refused(t, g, 0, `{"next":true}`, "not over")
	from3 := append([]cards.Card{}, g.Passed[3]...)
	act(t, g, 0, `{"pass":`+cardsJSON(h[:3])+`}`)
	if g.Step != stepPlay {
		t.Fatal("all passed: the play begins")
	}
	for _, c := range h[:3] {
		if !cards.Has(g.Hands[1], c) || cards.Has(g.Hands[0], c) {
			t.Fatalf("%v went to the left", c)
		}
	}
	if !reflect.DeepEqual(g.Got[0], from3) || !reflect.DeepEqual(g.Got[1], h[:3]) {
		t.Fatalf("got %v from the right, want %v", g.Got[0], from3)
	}
	for p := range places {
		if len(g.Hands[p]) != handSize {
			t.Fatal("thirteen cards each after the pass")
		}
	}
	if !cards.Has(g.Hands[g.Turn], twoClubs) {
		t.Fatal("the two of clubs leads")
	}
	refused(t, g, 0, `{"pass":`+cardsJSON(h[3:6])+`}`, "passed")
	v := viewOf(t, g, 0)
	if len(v.Got) != passN || v.PassDir != "left" {
		t.Fatalf("the view marks the cards I got: %v", v.Got)
	}
}

func TestLegal(t *testing.T) {
	for _, c := range []struct {
		hand, trick   string
		first, broken bool
		want          string
	}{
		{"2C 5C AH QS", "", true, false, "2C"},
		{"5C KC AH", "2C", true, false, "5C KC"},
		{"AH QS 3D", "2C", true, false, "3D"},       // no points on the first trick
		{"AH QS KH", "2C", true, false, "AH QS KH"}, // nothing else: points go
		{"AH 3D 4S", "", false, false, "3D 4S"},     // hearts not broken: not led
		{"AH 3H", "", false, false, "AH 3H"},        // only hearts: led
		{"AH 3D 4S", "", false, true, "AH 3D 4S"},
		{"AH 3D 4S", "5S", false, false, "4S"},
		{"AH 3D QS", "5C", false, false, "AH 3D QS"},
	} {
		got := legal(parse(c.hand), parse(c.trick), c.first, c.broken)
		if !reflect.DeepEqual(got, parse(c.want)) {
			t.Errorf("%s on %q: got %v, want %v", c.hand, c.trick, got, c.want)
		}
	}
	if taker(1, parse("5S AS 2H KS")) != 2 || taker(3, parse("5D 7D 9C AH")) != 0 {
		t.Fatal("the highest card of the suit led takes the trick")
	}
}

// fixed deals a hand set by the test: places' hands in the order 0..3, then play starts.
func fixed(t *testing.T, g *state, hands [places]string) {
	t.Helper()
	for p := range places {
		g.Hands[p] = cards.Sorted(parse(hands[p]), high)
		g.Passed[p], g.Got[p] = []cards.Card{}, []cards.Card{}
	}
	g.Tricks, g.Trick, g.Moves = []trick{}, []cards.Card{}, 0
	g.startPlay()
	if err := g.valid(); err != nil {
		t.Fatal(err)
	}
}

func TestTricksAndCount(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1}`, 3)
	g.Deal = 3 // no pass
	g.deal()
	var h [places]string
	for p := range places {
		h[p] = strings.Trim(cardsJSON(cards.Sorted(g.Hands[p], high)), "[]")
		h[p] = strings.ReplaceAll(strings.ReplaceAll(h[p], `"`, ""), ",", " ")
	}
	r := rand.New(rand.NewPCG(3, 3))
	for g.Step == stepPlay {
		step(t, g, r, [places]int{2, 1, 1, 1})
	}
	if g.Step != stepScore || g.Deal != 4 || len(g.Tricks) != handSize {
		t.Fatalf("thirteen tricks end the deal: %s", g.Step)
	}
	sum := 0
	for p := range places {
		sum += g.DealPts[p]
		if g.Points[p] != g.DealPts[p] {
			t.Fatal("the deal's points join the game's")
		}
	}
	if g.Moon < 0 && sum != moon || g.Moon >= 0 && sum != 3*moon {
		t.Fatalf("26 points in a deal: %v", g.DealPts)
	}
	refused(t, g, 0, `{"play":"2C"}`, "not in the play")
	act(t, g, 0, `{"next":true}`)
	if g.Step != stepPass || passTo(g.Deal) != 1 {
		t.Fatal("Next deals again, with the pass to the left")
	}

	// All the points to one place turn round.
	g.Points = [places]int{}
	all := cards.Deck52()
	ts := []trick{}
	for i := range handSize {
		cs := []cards.Card{}
		for p := range places {
			cs = append(cs, all[p*handSize+i])
		}
		ts = append(ts, trick{Lead: 2, Cards: cs, Win: 2})
	}
	g.Tricks = ts
	g.count()
	if g.Moon != 2 || g.DealPts != [places]int{26, 26, 0, 26} {
		t.Fatalf("the moon: %d %v", g.Moon, g.DealPts)
	}
}

func TestGameEnd(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1}`, 4)
	r := rand.New(rand.NewPCG(4, 4))
	for i := 0; i < 5000 && !g.Over; i++ {
		step(t, g, r, [places]int{1, 1, 1, 1})
	}
	if !g.Over || g.Step != stepScore {
		t.Fatal("the game ends")
	}
	hi, low := 0, 1000
	for _, x := range g.Points {
		hi, low = max(hi, x), min(low, x)
	}
	if hi < goal {
		t.Fatal("the game ends when a player reaches 100")
	}
	v := viewOf(t, g, 0)
	want := "loss"
	if g.Points[0] == low {
		want = "win"
		for p := 1; p < places; p++ {
			if g.Points[p] == low {
				want = "draw"
			}
		}
	}
	if v.Result != want || v.Phase != "over" {
		t.Fatalf("result %q, want %q (%v)", v.Result, want, g.Points)
	}
	over, w := g.Outcome()
	if !over || want == "win" && w != 0 || want == "loss" && w != 1 || want == "draw" && w != -1 {
		t.Fatal("Outcome follows the result")
	}
	if want == "win" && g.Wins != [2]int{1, 0} || want == "loss" && g.Wins != [2]int{0, 1} {
		t.Fatalf("wins %v", g.Wins)
	}
	ones := 0
	for _, p := range v.Players {
		if p.Place == 1 {
			ones++
		}
		if !p.Tablet && p.Level != 0 || p.Tablet && p.Level != 1 {
			t.Fatal("the players name the tablet and its level for the records")
		}
	}
	if ones == 0 || v.Players[0].Tablet || !v.Players[1].Tablet {
		t.Fatal("the lowest score has place 1")
	}
	refused(t, g, 0, `{"next":true}`, "over")
	act(t, g, 0, `{"again":true}`)
	if g.Over || g.Points != [places]int{} || g.Step != stepPass {
		t.Fatal("Again starts a new game")
	}
}

func TestLinked(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":2}`, 5)
	if g.Seats() != 2 || !g.person(0) || g.person(1) || !g.person(2) || g.person(3) {
		t.Fatal("two people sit across; the room plays the other two places")
	}
	if len(g.Passed[1]) != passN || len(g.Passed[3]) != passN || len(g.Passed[0])+len(g.Passed[2]) != 0 {
		t.Fatal("the room's places pass at the deal")
	}
	if g.Think() != nil {
		t.Fatal("no card while the people pass")
	}
	h := g.Hands[2]
	act(t, g, 1, `{"pass":`+cardsJSON(h[:3])+`}`)
	if g.Step != stepPass || viewOf(t, g, 0).Players[2].Passed != true {
		t.Fatal("seat 1 passed from place 2; seat 0 still passes")
	}
	act(t, g, 0, `{"pass":`+cardsJSON(g.Hands[0][:3])+`}`)
	r := rand.New(rand.NewPCG(5, 5))
	for g.Step == stepPlay {
		p := g.Turn
		if g.person(p) {
			if g.Think() != nil {
				t.Fatal("the room plays no person's card")
			}
			other := 1 - seatOf(p)
			c := g.Hands[p][0]
			refused(t, g, other, `{"play":"`+c.String()+`"}`, "")
		}
		step(t, g, r, [places]int{2, 2, 2, 2})
	}
	act(t, g, 0, `{"next":true}`)
	if g.Step != stepScore || !viewOf(t, g, 0).Ready || viewOf(t, g, 1).Ready {
		t.Fatal("the next deal waits for both people")
	}
	act(t, g, 0, `{"next":true}`) // a second tap changes nothing
	if g.Step != stepScore {
		t.Fatal("one person's Next does not deal")
	}
	act(t, g, 1, `{"next":true}`)
	if g.Step != stepPass || g.Deal != 1 || passTo(g.Deal) != 3 {
		t.Fatal("both tapped Next: the second deal passes to the right")
	}
	g.Over, g.Points = true, [places]int{40, 20, 100, 60}
	if over, w := g.Outcome(); !over || w != 0 {
		t.Fatal("of the two people, fewer points win the evening's round")
	}
	if g.result(0) != "loss" || g.result(1) != "loss" {
		t.Fatal("a tablet place with the lowest points wins over both")
	}
	v := viewOf(t, g, 1)
	if v.Players[0].Points != 100 || v.Players[2].Points != 40 || v.Players[1].Points != 60 {
		t.Fatal("seat 1 sees the table from place 2: me, left, across, right")
	}
	if !strings.HasPrefix(v.Status, "The tablet wins") {
		t.Fatal(v.Status)
	}
}

func TestHostileActions(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 6)
	for _, s := range []int{-1, 2, 7} {
		refused(t, g, s, `{"next":true}`, "seat")
	}
	for _, a := range []string{``, `null`, `[]`, `{}`, `{"pass":[],"next":true}`, `{"play":"ZZ"}`, `{"play":7}`,
		`{"pass":"AS"}`, `{"turn":1}`, `{"play":"` + strings.Repeat("A", 1<<20) + `"}`, `{"next":true}{"next":true}`,
		`{"pass":["AS","AS","AS","AS","AS"]}`} {
		refused(t, g, 0, a, "")
	}
	act(t, g, 0, `{"pass":`+cardsJSON(g.Hands[0][:3])+`}`)
	act(t, g, 1, `{"pass":`+cardsJSON(g.Hands[2][:3])+`}`)
	r := rand.New(rand.NewPCG(6, 6))
	for g.Step == stepPlay && g.Turn%2 == 1 {
		step(t, g, r, [places]int{1, 1, 1, 1})
	}
	p := g.Turn
	s := seatOf(p)
	refused(t, g, 1-s, `{"play":"`+g.Hands[1-p%4+p%4][0].String()+`"}`, "")
	refused(t, g, s, `{"play":"`+g.Hands[(p+1)%places][0].String()+`"}`, "not in your hand")
	if len(g.Tricks) == 0 && len(g.Trick) == 0 {
		for _, c := range g.Hands[p] {
			if c != twoClubs {
				refused(t, g, s, `{"play":"`+c.String()+`"}`, "two of clubs")
				break
			}
		}
	}
}

// randomPositions plays games with random legal cards and calls f at every card to play.
func randomPositions(t *testing.T, n int, f func(g *state, p int)) {
	r := rand.New(rand.NewPCG(7, 7))
	for seed := range uint64(n) {
		g := mk(t, `{"mode":"linked","level":1}`, seed)
		for i := 0; i < 400 && !g.Over; i++ {
			switch g.Step {
			case stepPlay:
				p := g.Turn
				f(g, p)
				ok := legal(g.Hands[p], g.Trick, len(g.Tricks) == 0, g.broken())
				g.play(p, ok[r.IntN(len(ok))])
				g.Moves++
			default:
				step(t, g, r, [places]int{1, 1, 1, 1})
			}
		}
	}
}

func TestTabletLegal(t *testing.T) {
	r := rand.New(rand.NewPCG(8, 8))
	n := 0
	randomPositions(t, 12, func(g *state, p int) {
		ok := legal(g.Hands[p], g.Trick, len(g.Tricks) == 0, g.broken())
		for lv := 1; lv <= levels; lv++ {
			if lv == 3 && n%5 != 0 {
				continue // level 3 is slow; one position in five
			}
			if c := choosePlay(g.knowFor(p), lv, r, nil); !cards.Has(ok, c) {
				t.Fatalf("level %d played %v, legal %v", lv, c, ok)
			}
		}
		n++
	})
	for seed := range uint64(30) {
		h := mk(t, `{"mode":"linked","level":1}`, seed)
		c := choosePass(h.Hands[1], 1+int(seed)%levels, r)
		if cards.CheckList(c[:], passN) != nil || !cards.Has(h.Hands[0], c[0]) && !cards.Has(h.Hands[1], c[0]) {
			t.Fatal("three own cards to pass")
		}
	}
	if n < 1000 {
		t.Fatalf("only %d positions", n)
	}
	// Whole games against the tablet at each level, through Think.
	for lv := 1; lv <= levels; lv++ {
		g := mk(t, `{"mode":"tablet","level":`+string(rune('0'+lv))+`}`, uint64(lv))
		for i := 0; i < 3000 && !g.Over; i++ {
			step(t, g, r, [places]int{2, lv, lv, lv})
		}
		if !g.Over {
			t.Fatalf("level %d: the game did not end", lv)
		}
	}
}

func TestThinkTime(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 9))
	slow, most, n := time.Duration(0), 0, 0
	randomPositions(t, 3, func(g *state, p int) {
		work := 0
		t0 := time.Now()
		choosePlay(g.knowFor(p), 3, r, &work)
		d := time.Since(t0)
		if work > capPlayouts {
			t.Fatalf("%d played-out deals, cap %d", work, capPlayouts)
		}
		slow, most, n = max(slow, d), max(most, work), n+1
	})
	t.Logf("level 3: %d moves, slowest %v, most played-out deals %d (cap %d)", n, slow, most, capPlayouts)
}

// copyState: a deep copy through the save.
func (g *state) copyState() *state {
	b, _ := g.Save()
	h := &state{}
	if err := json.Unmarshal(b, h); err != nil {
		panic(err)
	}
	return h
}

// mixHidden shuffles the cards place me can not see among the other hands and their passed cards. The cards me
// passed (it knows where they are) stay.
func (g *state) mixHidden(me int, r *rand.Rand) {
	keep := map[cards.Card]bool{}
	if off := passTo(g.Deal); off != 0 && g.Step == stepPlay {
		for _, c := range g.Got[(me+off)%places] {
			keep[c] = true
		}
	}
	var pool []cards.Card
	var size [places][2]int
	for q := range places {
		if q == me {
			continue
		}
		n := 0
		for _, c := range g.Hands[q] {
			if !keep[c] {
				pool = append(pool, c)
				n++
			}
		}
		size[q] = [2]int{n, len(g.Passed[q])}
		pool = append(pool, g.Passed[q]...)
	}
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	for q := range places {
		if q == me {
			continue
		}
		h := []cards.Card{}
		for _, c := range g.Hands[q] {
			if keep[c] {
				h = append(h, c)
			}
		}
		g.Hands[q] = cards.Sorted(append(h, pool[:size[q][0]]...), high)
		pool = pool[size[q][0]:]
		g.Passed[q] = append([]cards.Card{}, pool[:size[q][1]]...)
		pool = pool[size[q][1]:]
	}
}

func TestSecrecy(t *testing.T) {
	r := rand.New(rand.NewPCG(10, 10))
	checks := 0
	for _, mode := range []string{"linked", "tablet"} {
		for seed := range uint64(6) {
			g := mk(t, `{"mode":"`+mode+`","level":3}`, seed)
			for i := 0; i < 300 && !g.Over; i++ {
				for seat := range g.Seats() {
					me := place(seat)
					before, _ := json.Marshal(g.ViewFor(seat))
					hidden := []cards.Card{}
					for q := range places {
						if q != me {
							hidden = append(hidden, g.Hands[q]...)
							hidden = append(hidden, g.Passed[q]...)
						}
					}
					if l := cards.Leaks(before, hidden); len(l) > 0 && g.Step != stepScore {
						// the open trick and the last trick are open; a hidden card must not be named
						t.Fatalf("seat %d sees hidden %v", seat, l)
					}
					h := g.copyState()
					h.mixHidden(me, r)
					after, _ := json.Marshal(h.ViewFor(seat))
					if string(before) != string(after) {
						t.Fatalf("seat %d's view changes with the hidden cards:\n%s\n%s", seat, before, after)
					}
					checks++
				}
				if g.Step == stepPlay {
					p := g.Turn
					h := g.copyState()
					h.mixHidden(p, r)
					if !reflect.DeepEqual(g.knowFor(p), h.knowFor(p)) {
						t.Fatal("the tablet's knowledge changes with the hidden cards")
					}
					lv := 2 + min(1, i%4/3) // level 3 at one card in four: it is slow
					a := choosePlay(g.knowFor(p), lv, kit.Rand(uint64(i), 1), nil)
					b := choosePlay(h.knowFor(p), lv, kit.Rand(uint64(i), 1), nil)
					if a != b {
						t.Fatal("the tablet's card changes with the hidden cards")
					}
				}
				step(t, g, r, [places]int{1, 1, 1, 1})
			}
		}
	}
	if checks < 500 {
		t.Fatalf("only %d checks", checks)
	}
}

func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":2}`, 11)
	act(t, g, 0, `{"pass":`+cardsJSON(g.Hands[0][:3])+`}`)
	act(t, g, 1, `{"pass":`+cardsJSON(g.Hands[2][:3])+`}`)
	r := rand.New(rand.NewPCG(11, 11))
	for len(g.Tricks) < 4 {
		step(t, g, r, [places]int{1, 1, 1, 1})
	}
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(good, &m)
	h0 := m["hands"].([]any)[0].([]any)
	h1 := m["hands"].([]any)[1].([]any)
	t0 := m["tricks"].([]any)[0].(map[string]any)
	bad := []func(){
		func() { h0[0] = h1[0] },                                  // a card twice
		func() { m["hands"].([]any)[0] = h0[1:] },                 // a card missing
		func() { h0[0] = "ZZ" },                                   // no card
		func() { t0["win"] = (int(t0["win"].(float64)) + 1) % 4 }, // a wrong taker
		func() { t0["lead"] = 9 },
		func() { m["points"] = []int{-1, 0, 0, 0} },
		func() { m["points"] = []int{100, 0, 0, 0} }, // 100 but not over
		func() { m["over"] = true },
		func() { m["step"] = "show" },
		func() { m["step"] = "pass" },
		func() { m["step"] = "score" },
		func() { m["turn"] = (int(m["turn"].(float64)) + 1) % 4 },
		func() { m["leader"] = 4 },
		func() { m["deal"] = 1_000_000 },
		func() { m["moon"] = 7 },
		func() { m["ready"] = []bool{true, false} },
		func() { m["got"].([]any)[0] = []string{h1[0].(string)} }, // got a card another holds
		func() { m["level"] = 9 },
		func() { m["mode"] = "same" },
		func() { m["wins"] = []int{-3, 0} },
		func() { m["extra"] = 1 },
		func() { m["trick"] = []string{"AS", "KS", "QS", "JS"} },
		func() { m["dealPts"] = []int{27, 0, 0, 0} },
	}
	for i, f := range bad {
		_ = json.Unmarshal(good, &m)
		h0 = m["hands"].([]any)[0].([]any)
		h1 = m["hands"].([]any)[1].([]any)
		t0 = m["tricks"].([]any)[0].(map[string]any)
		f()
		b, _ := json.Marshal(m)
		if _, err := load(b); err == nil {
			t.Errorf("bad save %d loaded: %s", i, b)
		}
	}
	for _, b := range []string{``, `[]`, `{"points":[1,2,3,4,5]}`, `{"hands":"` + strings.Repeat("x", 1<<21) + `"}`,
		`{"tricks":[` + strings.Repeat(`{"lead":0,"cards":["AS","KS","QS","JS"],"win":0},`, 20) + `{}]}`} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("bad save loaded: %.80s", b)
		}
	}
	// A pass step where the tablet's place has not passed, and a counted deal with a wrong moon.
	p := mk(t, `{"mode":"tablet","level":2}`, 12)
	p.Hands[1] = append(p.Hands[1], p.Passed[1]...)
	p.Passed[1] = []cards.Card{}
	if b, _ := p.Save(); func() bool { _, err := load(b); return err == nil }() {
		t.Error("the tablet's place passes at the deal")
	}
	q := mk(t, `{"mode":"tablet","level":1}`, 13)
	for !(q.Step == stepScore) {
		step(t, q, r, [places]int{1, 1, 1, 1})
	}
	q.Moon = (q.Moon + 2) % places
	if b, _ := q.Save(); func() bool { _, err := load(b); return err == nil }() {
		t.Error("a moon that is not in the tricks")
	}
}

func TestCheckView(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":2}`, 14)
	v := viewOf(t, g, 1)
	b, _ := json.Marshal(v)
	if err := CheckView(b); err != nil {
		t.Fatal(err)
	}
	for _, f := range []func(*view){
		func(v *view) { v.Step = "x" },
		func(v *view) { v.Players[2].Points = 1000 },
		func(v *view) { v.Playable = []int{40} },
		func(v *view) { v.Trick[1] = "ZZ" },
		func(v *view) { v.TheirCount = 13 },
		func(v *view) { v.MyPass = parse("AS KS QS JS") },
		func(v *view) { v.Lead = 4 },
		func(v *view) { v.Status = strings.Repeat("x", 400) },
	} {
		w := v
		f(&w)
		b, _ := json.Marshal(w)
		if CheckView(b) == nil {
			t.Fatalf("a bad view passed: %.200s", b)
		}
	}
	if CheckView([]byte(`{"phase":"play","bogus":1}`)) == nil {
		t.Fatal("unknown fields")
	}
}

// TestLevelsDiffer: over many deals, level 3 at place 0 takes fewer points than level 1 at the other places,
// and level 2 fewer than level 1.
func TestLevelsDiffer(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, hi := range []int{2, 3} {
		r := rand.New(rand.NewPCG(15, uint64(hi)))
		n := map[int]int{2: 400, 3: 100}[hi]
		mine, others := 0, 0
		deals := 0
		for seed := uint64(0); deals < n; seed++ {
			g := mk(t, `{"mode":"linked","level":1}`, seed)
			lv := [places]int{hi, 1, 1, 1}
			for !g.Over && deals < n {
				for g.Step != stepScore {
					step(t, g, r, lv)
				}
				mine += g.DealPts[0]
				others += g.DealPts[1] + g.DealPts[2] + g.DealPts[3]
				deals++
				if !g.Over {
					step(t, g, r, lv)
					step(t, g, r, lv)
				}
			}
		}
		a, b := float64(mine)/float64(n), float64(others)/float64(3*n)
		t.Logf("level %d: %.2f points a deal, level 1: %.2f (%d deals)", hi, a, b, n)
		if a > 0.9*b {
			t.Fatalf("level %d is not better than level 1: %d to %d/3", hi, mine, others)
		}
	}
}
