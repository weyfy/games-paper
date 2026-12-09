package skat

import (
	"context"
	"encoding/json"
	"math/rand/v2"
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

// do: place p acts, a person through its seat, the tablet's place straight on the game (tests steer it).
func do(t *testing.T, g *state, p int, a string) {
	t.Helper()
	if err := doErr(g, p, a); err != nil {
		t.Fatalf("place %d %s: %v", p, a, err)
	}
}

func doErr(g *state, p int, a string) error {
	if g.person(p) {
		return g.ActFor(p, json.RawMessage(a))
	}
	if g.turn() != p {
		return kit.Errorf("wait for your turn")
	}
	var x action
	if err := kit.Decode(json.RawMessage(a), &x); err != nil {
		return err
	}
	if err := g.apply(p, x); err != nil {
		return err
	}
	g.Moves++
	return nil
}

// undone: place p's action is refused with want and changes nothing.
func undone(t *testing.T, g *state, p int, a, want string) {
	t.Helper()
	before, _ := g.Save()
	err := doErr(g, p, a)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("place %d %.80s: got %v, want an error with %q", p, a, err, want)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%.80s changed the game although it was refused", a)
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

func actionJSON(a action) string {
	b, _ := json.Marshal(a)
	return string(b)
}

// step: one action of whoever is to act; people act as the tablet would at level lv[p].
func step(t *testing.T, g *state, r *rand.Rand, lv [places]int) {
	t.Helper()
	if g.Step == stepCount {
		for s := range g.Seats() {
			if !g.Ready[s] {
				act(t, g, s, `{"next":true}`)
				return
			}
		}
		t.Fatal("no one to go on")
	}
	p := g.turn()
	if p < 0 {
		t.Fatalf("no one to act in step %s", g.Step)
	}
	if g.person(p) {
		act(t, g, p, actionJSON(decide(g.knowFor(p), lv[p], r, nil)))
		return
	}
	job := g.Think()
	if job == nil {
		t.Fatal("the tablet does not act at its place")
	}
	n := g.Moves
	job(context.Background())()
	if g.Moves != n+1 && g.Step != stepBid { // a deal thrown in starts a new count
		t.Fatalf("the tablet's action at place %d in step %s was refused", p, g.Step)
	}
}

// playDeal: steps until the deal is counted.
func playDeal(t *testing.T, g *state, r *rand.Rand, lv [places]int) {
	t.Helper()
	for i := 0; g.Step != stepCount; i++ {
		if i > 200 {
			t.Fatalf("the deal does not end: step %s", g.Step)
		}
		step(t, g, r, lv)
	}
}

// fixed deals given hands: forehand, middlehand, rearhand (ten each) and the Skat, the order's way.
func fixed(t *testing.T, g *state, fore, middle, rear, skat string) {
	t.Helper()
	h := [3][]cards.Card{parse(fore), parse(middle), parse(rear)}
	s := parse(skat)
	d := []cards.Card{}
	for _, part := range [][2]int{{0, 3}, {-1, 0}, {3, 7}, {7, 10}} {
		if part[0] < 0 {
			d = append(d, s...)
			continue
		}
		for i := range 3 {
			d = append(d, h[i][part[0]:part[1]]...)
		}
	}
	if err := cards.Check(cards.Deck32(), true, d); err != nil {
		t.Fatal(err)
	}
	g.dealFrom(d)
	for i, x := range h {
		if !cards.Has(g.Hands[(g.Dealer+1+i)%places], x[0]) {
			t.Fatal("dealt to the wrong place")
		}
	}
}

// 3.2: three cards each, two to the Skat, four each, three each, from forehand on; middlehand asks forehand.
func TestDeal(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1}`, 1)
	if g.Dealer != 2 || g.fore() != 0 || g.middle() != 1 || g.rear() != 2 {
		t.Fatal("place 0 is forehand in the first deal")
	}
	all := append([]cards.Card{}, g.Skat...)
	for p := range places {
		if len(g.Hands[p]) != handSize {
			t.Fatalf("place %d holds %d", p, len(g.Hands[p]))
		}
		all = append(all, g.Hands[p]...)
	}
	if err := cards.Check(cards.Deck32(), true, all); err != nil {
		t.Fatal(err)
	}
	d := cards.Deck32()
	g.dealFrom(d)
	want := [places][]cards.Card{
		append(append(append([]cards.Card{}, d[0:3]...), d[11:15]...), d[23:26]...),
		append(append(append([]cards.Card{}, d[3:6]...), d[15:19]...), d[26:29]...),
		append(append(append([]cards.Card{}, d[6:9]...), d[19:23]...), d[29:32]...),
	}
	for p := range places {
		if cardsJSON(g.Hands[p]) != cardsJSON(want[p]) {
			t.Fatalf("place %d got %v, want %v", p, g.Hands[p], want[p])
		}
	}
	if cardsJSON(g.Skat) != cardsJSON(d[9:11]) {
		t.Fatalf("the Skat %v", g.Skat)
	}
	if g.turn() != 1 || g.Asker != 1 || g.Answerer != 0 {
		t.Fatal("middlehand asks forehand first")
	}
	// The dealer moves on: in the second deal place 1 is forehand.
	g.count()
	act(t, g, 0, `{"next":true}`)
	if g.Dealer != 0 || g.fore() != 1 || g.turn() != 2 {
		t.Fatalf("dealer %d forehand %d turn %d", g.Dealer, g.fore(), g.turn())
	}
}

// 3.3: the bidding, step by step.
func TestBidding(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 2)
	// Middlehand bids, forehand holds, middlehand goes on, forehand passes.
	do(t, g, 1, `{"bid":18}`)
	undone(t, g, 1, `{"bid":20}`, "wait for your turn")
	undone(t, g, 0, `{"bid":20}`, "bid or pass")
	do(t, g, 0, `{"hold":true}`)
	undone(t, g, 1, `{"bid":19}`, "bid a game value")
	undone(t, g, 1, `{"bid":18}`, "bid more than 18")
	undone(t, g, 1, `{"bid":300}`, "bid a game value")
	undone(t, g, 1, `{"hold":true}`, "bid or pass")
	do(t, g, 1, `{"bid":20}`)
	do(t, g, 0, `{"pass":true}`)
	// 3.3.2: rearhand now asks the one left, middlehand.
	if g.Asker != 2 || g.Answerer != 1 || g.turn() != 2 {
		t.Fatalf("asker %d answerer %d", g.Asker, g.Answerer)
	}
	do(t, g, 2, `{"bid":30}`) // a jump: any higher game value
	do(t, g, 1, `{"hold":true}`)
	do(t, g, 2, `{"pass":true}`)
	if g.Step != stepSkat || g.Declarer != 1 || g.Bid != 30 {
		t.Fatalf("step %s declarer %d bid %d", g.Step, g.Declarer, g.Bid)
	}

	// Middlehand passes at once; rearhand asks forehand.
	g = mk(t, `{"mode":"linked","level":1}`, 3)
	do(t, g, 1, `{"pass":true}`)
	if g.Asker != 2 || g.Answerer != 0 {
		t.Fatal("rearhand asks forehand")
	}
	do(t, g, 2, `{"bid":18}`)
	do(t, g, 0, `{"pass":true}`)
	if g.Step != stepSkat || g.Declarer != 2 || g.Bid != 18 {
		t.Fatal("rearhand plays at 18")
	}

	// 3.3.5: middlehand and rearhand pass; forehand has the last word.
	g = mk(t, `{"mode":"linked","level":1}`, 4)
	do(t, g, 1, `{"pass":true}`)
	do(t, g, 2, `{"pass":true}`)
	v := viewOf(t, g, 0)
	if !v.LastWord || !v.Ask || g.turn() != 0 {
		t.Fatal("forehand's last word")
	}
	do(t, g, 0, `{"bid":18}`)
	if g.Step != stepSkat || g.Declarer != 0 {
		t.Fatal("forehand plays at 18")
	}

	// Middlehand bids, forehand passes, rearhand passes: middlehand plays.
	g = mk(t, `{"mode":"linked","level":1}`, 5)
	do(t, g, 1, `{"bid":18}`)
	do(t, g, 0, `{"pass":true}`)
	do(t, g, 2, `{"pass":true}`)
	if g.Step != stepSkat || g.Declarer != 1 || g.Bid != 18 {
		t.Fatal("middlehand plays at its bid")
	}

	// 3.2.19: all pass; the deal is thrown in and counts as a deal of the evening.
	g = mk(t, `{"mode":"linked","level":1}`, 6)
	do(t, g, 1, `{"pass":true}`)
	do(t, g, 2, `{"pass":true}`)
	do(t, g, 0, `{"pass":true}`)
	if g.Step != stepCount || len(g.List) != 1 || g.List[0].Decl != -1 || g.listTotals() != [places]int{} {
		t.Fatalf("step %s list %v", g.Step, g.List)
	}
	if v := viewOf(t, g, 0); v.Count == nil || !strings.Contains(v.Count.Line, "thrown in") {
		t.Fatalf("the count of a deal thrown in: %+v", v.Count)
	}
}

// The view while bidding: the next values and each kind's top for the own hand; none at the hardest level.
func TestBidHints(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":2}`, 7)
	fixed(t, g, "JC JS AC TC KC 7C AH 7H 8S 9D", "JH JD AS TS KS QS 9S 8C 9C QC", "AD TD KD QD 8D 7D TH KH QH 9H", "7S 8H")
	g.Asker, g.Answerer, g.Pending, g.Bid = 1, 0, true, 18 // middlehand bid 18 to forehand
	v := viewOf(t, g, 0)
	if !v.Answer || v.Ask || len(v.Bids) != 0 {
		t.Fatal("forehand answers")
	}
	want := "Clubs with 2: up to 36"
	if len(v.Maxes) != 6 || v.Maxes[0] != want || !strings.HasPrefix(v.Maxes[4], "Grand with 2: up to 72") {
		t.Fatalf("maxes %v", v.Maxes)
	}
	g = mk(t, `{"mode":"tablet","level":2}`, 8)
	g.Asker, g.Answerer = 0, 1 // place 0 asks (a test position)
	if v := viewOf(t, g, 0); !v.Ask || len(v.Bids) != 6 || v.Bids[0] != 18 || v.Bids[5] != 27 {
		t.Fatalf("bids %v", v.Bids)
	}
	h := mk(t, `{"mode":"tablet","level":3}`, 8)
	h.Asker, h.Answerer = 0, 1
	if v := viewOf(t, h, 0); len(v.Maxes) != 0 {
		t.Fatal("no hint at the hardest level")
	}
}

// 3.4 and 3.5: the Skat, the put-away and the declaration.
func TestSkatAndDeclare(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 9)
	do(t, g, 1, `{"bid":24}`)
	do(t, g, 0, `{"pass":true}`)
	do(t, g, 2, `{"pass":true}`)
	undone(t, g, 1, `{"play":"AS"}`, "take the Skat or play hand")
	skat := append([]cards.Card{}, g.Skat...)
	if v := viewOf(t, g, 1); len(v.Skat) != 0 {
		t.Fatal("the Skat is shown before it is taken up")
	}
	do(t, g, 1, `{"take":true}`)
	if g.Step != stepPut || len(g.Hands[1]) != 12 || !cards.Has(g.Hands[1], skat[0]) {
		t.Fatal("the Skat in the declarer's hand")
	}
	other := g.Hands[0][0]
	mine := g.Hands[1]
	undone(t, g, 1, `{"put":`+cardsJSON([]cards.Card{mine[0], other})+`}`, "put two of your cards away")
	undone(t, g, 1, `{"put":`+cardsJSON([]cards.Card{mine[0], mine[0]})+`}`, "put two of your cards away")
	undone(t, g, 1, `{"put":`+cardsJSON(mine[:1])+`}`, "put two of your cards away")
	undone(t, g, 1, `{"put":`+cardsJSON(mine[:3])+`}`, "put two of your cards away")
	undone(t, g, 1, `{"put":["ZZ","AS"]}`, "")
	away := []cards.Card{mine[2], mine[5]}
	do(t, g, 1, `{"put":`+cardsJSON(away)+`}`)
	if g.Step != stepDeclare || len(g.Hands[1]) != handSize || cardsJSON(g.Skat) != cardsJSON(away) {
		t.Fatal("put away")
	}
	if v := viewOf(t, g, 1); cardsJSON(v.Skat) != cardsJSON(away) || len(v.Worth) != 6 {
		t.Fatalf("the declarer sees the cards put away and the worth: %v %v", v.Skat, v.Worth)
	}
	if v := viewOf(t, g, 0); len(v.Skat) != 0 || len(v.Worth) != 0 {
		t.Fatal("a defender sees the Skat")
	}
	undone(t, g, 1, `{"declare":{"kind":"clubs","hand":true}}`, "after taking the Skat")
	undone(t, g, 1, `{"declare":{"kind":"clubs","schneider":true}}`, "after taking the Skat")
	undone(t, g, 1, `{"declare":{"kind":"grand","ouvert":true}}`, "after taking the Skat")
	undone(t, g, 1, `{"declare":{"kind":"null","hand":true}}`, "after taking the Skat")
	undone(t, g, 1, `{"declare":{"kind":"trumps"}}`, "not a game")
	undone(t, g, 1, `{"declare":{"kind":"null"}}`, "worth less than the bid")
	undone(t, g, 1, `{"declare":{"kind":"null","ouvert":true,"extra":1}}`, "")
	do(t, g, 1, `{"declare":{"kind":"null","ouvert":true}}`)
	if g.Step != stepPlay || g.turn() != 0 || g.Game != (game{Kind: kindNull, Ouvert: true}) {
		t.Fatalf("forehand leads null ouvert: %+v", g.Game)
	}
	// 2.1.2: the open hand is shown to the others, not before the declaration.
	if v := viewOf(t, g, 0); cardsJSON(v.Open) != cardsJSON(sortHand(kindNull, g.Hands[1])) {
		t.Fatal("the open hand")
	}

	// Hand: the Skat stays down; announcements are allowed; a declaration without "hand" is a hand game.
	g = mk(t, `{"mode":"linked","level":1}`, 10)
	do(t, g, 1, `{"pass":true}`)
	do(t, g, 2, `{"pass":true}`)
	do(t, g, 0, `{"bid":18}`)
	do(t, g, 0, `{"hand":true}`)
	if g.Step != stepDeclare || len(g.Skat) != 2 || len(g.Hands[0]) != handSize {
		t.Fatal("hand")
	}
	if v := viewOf(t, g, 0); len(v.Skat) != 0 {
		t.Fatal("a hand game does not show the Skat")
	}
	undone(t, g, 0, `{"declare":{"kind":"null","schneider":true}}`, "not a game")
	do(t, g, 0, `{"declare":{"kind":"spades","schneider":true}}`)
	if g.Game != (game{Kind: kindSpades, Hand: true, Schneider: true}) {
		t.Fatalf("%+v", g.Game)
	}
}

// 4.1: follow suit; jacks are trumps; in null the jacks belong to their suits.
func TestLegal(t *testing.T) {
	for _, c := range []struct {
		kind, hand, trick, want string
	}{
		{kindGrand, "AC JD 7H", "JS", "JD"},
		{kindGrand, "AS 7H", "JS", "AS 7H"},
		{kindClubs, "JH 7C AS", "AC", "JH 7C"},
		{kindClubs, "JS KS 7H", "AS", "KS"},
		{kindClubs, "JS 7H", "AS", "JS 7H"},
		{kindHearts, "JD AH 7S", "8H", "JD AH"},
		{kindHearts, "AH 7S", "JC", "AH"},
		{kindNull, "JC 7S 8H", "JS", "7S"},
		{kindNull, "JS 7H", "AS", "JS"},
		{kindNull, "AS JC", "AH", "AS JC"},
		{kindDiamonds, "AS JC", "", "AS JC"},
	} {
		got := legal(c.kind, parse(c.hand), parse(c.trick))
		if cardsJSON(sortHand(c.kind, got)) != cardsJSON(sortHand(c.kind, parse(c.want))) {
			t.Errorf("%s %s on %s: %v, want %s", c.kind, c.hand, c.trick, got, c.want)
		}
	}
	for _, c := range []struct {
		kind, trick string
		lead, want  int
	}{
		{kindClubs, "AS JD TS", 0, 1},
		{kindClubs, "7C AS AC", 0, 2},
		{kindGrand, "JD JC 7C", 0, 1},
		{kindGrand, "AC TC JD", 1, 0}, // lead at place 1: the jack at place 0 takes
		{kindNull, "9S TS 8S", 0, 1},
		{kindNull, "TS JS AH", 2, 0},
		{kindHearts, "AS TS 7H", 0, 2},
		{kindSpades, "QS KS AS", 0, 2},
		{kindDiamonds, "AH TH 9D", 0, 2},
	} {
		if got := taker(c.kind, c.lead, parse(c.trick)); got != c.want {
			t.Errorf("%s led by %d: %s taken by %d, want %d", c.kind, c.lead, c.trick, got, c.want)
		}
	}
}

// Playing: a card not held and a card that does not follow are refused; the deal is counted after ten tricks.
func TestPlayAndCount(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 11)
	fixed(t, g, "JC JS AC TC KC QC 9C 8C AH TH", "AS TS KS QS 9S 8S 7S KH QH 9H", "AD TD KD QD 9D 8D 7D JH JD 8H", "7C 7H")
	do(t, g, 1, `{"pass":true}`)
	do(t, g, 2, `{"pass":true}`)
	do(t, g, 0, `{"bid":18}`)
	do(t, g, 0, `{"take":true}`)
	do(t, g, 0, `{"put":["7C","7H"]}`)
	do(t, g, 0, `{"declare":{"kind":"clubs"}}`)
	undone(t, g, 0, `{"play":"AS"}`, "not in your hand")
	undone(t, g, 1, `{"play":"AS"}`, "wait for your turn")
	do(t, g, 0, `{"play":"AH"}`)
	undone(t, g, 1, `{"play":"AS"}`, "follow suit: play hearts")
	if v := viewOf(t, g, 1); len(v.Playable) != 3 {
		t.Fatalf("playable %v", v.Playable)
	}
	do(t, g, 1, `{"play":"9H"}`)
	do(t, g, 2, `{"play":"8H"}`)
	if g.Leader != 0 || len(g.Tricks) != 1 {
		t.Fatal("the ace takes")
	}
	do(t, g, 0, `{"play":"JC"}`)
	r := rand.New(rand.NewPCG(1, 1))
	for g.Step == stepPlay {
		p := g.turn()
		ok := legal(g.kind(), g.Hands[p], g.Trick)
		do(t, g, p, `{"play":"`+ok[r.IntN(len(ok))].String()+`"}`)
	}
	if g.Step != stepCount || len(g.List) != 1 {
		t.Fatal("counted after ten tricks")
	}
	row := g.List[0]
	if row.Pts[0]+row.Pts[1]+row.Pts[2] != 120 || row.Decl != 0 || row.Mat != 2 || !row.With || row.Bid != 18 {
		t.Fatalf("row %+v", row)
	}
	v := viewOf(t, g, 1)
	if v.Count == nil || v.Count.DeclPts+v.Count.DefPts != 120 || !strings.Contains(v.Count.Line, "with 2, game 3") {
		t.Fatalf("the count %+v", v.Count)
	}
	if v.Count.Won != (row.Pts[0] >= 61) {
		t.Fatal("won at 61")
	}
	// The count turns up what the declarer put away, for every place.
	if cardsJSON(v.Count.Skat) != `["7C","7H"]` || v.Count.SkatName != "Put away" {
		t.Fatalf("the count's Skat %v %q", v.Count.Skat, v.Count.SkatName)
	}
}

// Early ends: null ends on the declarer's first trick, an announced schwarz on the defenders' first.
func TestEarlyEnd(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 12)
	fixed(t, g, "AS KS QS JS TS 9S 8S 7S AH KH", "AC KC QC JC TC 9C 8C 7C TH QH", "AD KD QD JD TD 9D 8D 7D JH 9H", "8H 7H")
	do(t, g, 1, `{"pass":true}`)
	do(t, g, 2, `{"pass":true}`)
	do(t, g, 0, `{"bid":18}`)
	do(t, g, 0, `{"hand":true}`)
	do(t, g, 0, `{"declare":{"kind":"null"}}`)
	do(t, g, 0, `{"play":"AS"}`)
	do(t, g, 1, `{"play":"7C"}`)
	do(t, g, 2, `{"play":"7D"}`)
	if g.Step != stepCount || g.List[0].Score != [places]int{-70, 0, 0} {
		t.Fatalf("null hand lost after one trick: %s %+v", g.Step, g.List)
	}

	g = mk(t, `{"mode":"linked","level":1}`, 13)
	fixed(t, g, "JC JS JH JD AC TC KC QC 9C 7H", "AH TH KH QH 9H 8H AS TS KS QS", "AD TD KD QD 9D 8D 7D 9S 8S 7S", "8C 7C")
	do(t, g, 1, `{"bid":18}`)
	do(t, g, 0, `{"hold":true}`)
	do(t, g, 1, `{"pass":true}`)
	do(t, g, 2, `{"pass":true}`)
	do(t, g, 0, `{"hand":true}`)
	do(t, g, 0, `{"declare":{"kind":"clubs","schwarz":true}}`)
	do(t, g, 0, `{"play":"7H"}`)
	do(t, g, 1, `{"play":"AH"}`)
	do(t, g, 2, `{"play":"7D"}`)
	if g.Step != stepCount || g.List[0].Score != [places]int{-408, 0, 0} {
		t.Fatalf("schwarz announced lost on the first trick: %s %+v", g.Step, g.List)
	}
}

// The evening: a fixed number of deals, then the result, the end and a new evening.
func TestEvening(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1,"deals":12}`, 14)
	r := rand.New(rand.NewPCG(14, 14))
	refused(t, g, 0, `{"next":true}`, "the deal is not over")
	refused(t, g, 0, `{"again":true}`, "the evening is not over")
	for i := 0; !g.Over; i++ {
		if i > 3000 {
			t.Fatal("the evening does not end")
		}
		if over, _ := g.Outcome(); over {
			t.Fatal("over too early")
		}
		step(t, g, r, [places]int{1, 1, 1})
	}
	if len(g.List) != 12 || g.Step != stepCount {
		t.Fatalf("%d deals", len(g.List))
	}
	over, w := g.Outcome()
	if !over || (g.result(0) == "win") != (w == 0) {
		t.Fatalf("outcome %v %d, result %s", over, w, g.result(0))
	}
	v := viewOf(t, g, 0)
	if v.Phase != "over" || len(v.List) != 12 || v.Status == "" {
		t.Fatal("the end shows the list")
	}
	tot := g.totals()
	if v.List[11].Totals != tot {
		t.Fatalf("the list's last line %v, totals %v", v.List[11].Totals, tot)
	}
	refused(t, g, 0, `{"next":true}`, "the evening is over")
	refused(t, g, 0, `{"play":"AS"}`, "the evening is over")
	act(t, g, 0, `{"again":true}`)
	if g.Over || len(g.List) != 0 || g.Step != stepBid {
		t.Fatal("a new evening")
	}
	if _, err := newGame(json.RawMessage(`{"deals":13}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("13 deals")
	}
}

// Two tablets: each seat at its own place; both go on after the count.
func TestLinked(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 15)
	if g.Seats() != 2 || !g.person(0) || !g.person(1) || g.person(2) {
		t.Fatal("two people and the tablet")
	}
	v0, v1 := viewOf(t, g, 0), viewOf(t, g, 1)
	if cardsJSON(v0.Hand) != cardsJSON(sortHand("", g.Hands[0])) || cardsJSON(v1.Hand) != cardsJSON(sortHand("", g.Hands[1])) {
		t.Fatal("each seat sees its own hand")
	}
	if v1.Players[0].Role != "middlehand" || v0.Players[0].Role != "forehand" || !v1.Players[1].Tablet {
		t.Fatalf("roles %+v", v1.Players)
	}
	r := rand.New(rand.NewPCG(15, 15))
	playDeal(t, g, r, [places]int{1, 1, 1})
	act(t, g, 0, `{"next":true}`)
	if g.Step != stepCount {
		t.Fatal("waits for the other tablet")
	}
	if v := viewOf(t, g, 0); v.MyTurn || !v.Ready {
		t.Fatal("seat 0 waits")
	}
	act(t, g, 1, `{"next":true}`)
	if g.Step != stepBid || len(g.List) != 1 {
		t.Fatal("the next deal")
	}
}

func TestHostileActions(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 16)
	for _, s := range []int{-1, 2, 7} {
		refused(t, g, s, `{"next":true}`, "seat")
	}
	for _, a := range []string{``, `null`, `[]`, `{}`, `{"pass":true,"next":true}`, `{"play":"ZZ"}`, `{"play":7}`,
		`{"bid":"18"}`, `{"turn":1}`, `{"say":"` + strings.Repeat("A", 1<<20) + `"}`, `{"pass":true}{"pass":true}`,
		`{"bid":17}`, `{"bid":-18}`, `{"bid":1e9}`, `{"declare":{"kind":"clubs"}}`, `{"put":["AS","KS"]}`,
		`{"say":"kontra"}`, `{"take":true}`, `{"push":true}`, `{"hold":true}`, `{"pass":false}`} {
		refused(t, g, 1, a, "")
	}
	refused(t, g, 0, `{"bid":18}`, "wait for your turn") // forehand acts for middlehand
	act(t, g, 1, `{"bid":18}`)
	refused(t, g, 1, `{"hold":true}`, "wait for your turn")
	act(t, g, 0, `{"hold":true}`)
	act(t, g, 1, `{"pass":true}`)
	// rearhand is the room's tablet: no seat speaks for it
	refused(t, g, 0, `{"bid":20}`, "wait for your turn")
	refused(t, g, 1, `{"bid":20}`, "wait for your turn")
	do(t, g, 2, `{"pass":true}`)
	act(t, g, 0, `{"take":true}`)
	not := g.Hands[1][0]
	refused(t, g, 0, `{"put":`+cardsJSON([]cards.Card{g.Hands[0][0], not})+`}`, "put two of your cards away")
	refused(t, g, 1, `{"put":`+cardsJSON(g.Hands[1][:2])+`}`, "wait for your turn")
}

// The switches: each a fixed form, off by default and refused in an unknown shape.
func TestKontra(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1,"kontra":true}`, 17)
	do(t, g, 1, `{"bid":18}`)
	do(t, g, 0, `{"pass":true}`)
	do(t, g, 2, `{"pass":true}`)
	do(t, g, 1, `{"hand":true}`)
	do(t, g, 1, `{"declare":{"kind":"grand"}}`)
	if g.Step != stepKontra || g.turn() != 0 {
		t.Fatal("forehand may say Kontra first")
	}
	undone(t, g, 0, `{"say":"re"}`, "say yes or no")
	undone(t, g, 0, `{"say":"maybe"}`, "say yes or no")
	do(t, g, 0, `{"say":"no"}`)
	if g.turn() != 2 {
		t.Fatal("then rearhand")
	}
	do(t, g, 2, `{"say":"kontra"}`)
	if g.turn() != 1 || g.Kontra != 1 {
		t.Fatal("the declarer answers Kontra")
	}
	undone(t, g, 1, `{"say":"kontra"}`, "say yes or no")
	do(t, g, 1, `{"say":"re"}`)
	if g.Step != stepPlay || g.Kontra != 2 {
		t.Fatal("Re")
	}
	r := rand.New(rand.NewPCG(17, 17))
	playDeal(t, g, r, [places]int{1, 1, 1})
	row := g.List[0]
	if row.Kontra != 2 || row.Score[1] != row.tally().Score*4 {
		t.Fatalf("Re counts four times: %+v", row)
	}
	// Without the switch there is no Kontra step.
	h := mk(t, `{"mode":"linked","level":1}`, 17)
	do(t, h, 1, `{"bid":18}`)
	do(t, h, 0, `{"pass":true}`)
	do(t, h, 2, `{"pass":true}`)
	do(t, h, 1, `{"hand":true}`)
	do(t, h, 1, `{"declare":{"kind":"grand"}}`)
	if h.Step != stepPlay {
		t.Fatal("no Kontra without the home rule")
	}
}

func TestRamsch(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1,"ramsch":true}`, 18)
	do(t, g, 1, `{"pass":true}`)
	do(t, g, 2, `{"pass":true}`)
	do(t, g, 0, `{"pass":true}`)
	if g.Step != stepPush || !g.Ramsch || g.turn() != 0 || g.Game.Kind != kindGrand {
		t.Fatal("Ramsch: forehand first has the Skat")
	}
	skat := append([]cards.Card{}, g.Skat...)
	do(t, g, 0, `{"take":true}`)
	if v := viewOf(t, g, 0); !v.Holding || len(v.Hand) != 12 {
		t.Fatal("forehand holds the Skat")
	}
	undone(t, g, 0, `{"push":true}`, "take the Skat or pass it on")
	back := []cards.Card{g.Hands[0][0], skat[1]}
	do(t, g, 0, `{"put":`+cardsJSON(back)+`}`)
	if g.turn() != 1 || cardsJSON(g.Skat) != cardsJSON(back) {
		t.Fatal("the Skat goes on to middlehand")
	}
	if v := viewOf(t, g, 1); len(v.Skat) != 0 || cards.Has(v.Hand, back[0]) {
		t.Fatal("middlehand does not see the Skat")
	}
	do(t, g, 1, `{"push":true}`)
	do(t, g, 2, `{"take":true}`)
	do(t, g, 2, `{"put":`+cardsJSON(g.Hands[2][:2])+`}`)
	if g.Step != stepPlay || g.turn() != 0 {
		t.Fatal("forehand leads the Ramsch")
	}
	r := rand.New(rand.NewPCG(18, 18))
	playDeal(t, g, r, [places]int{1, 1, 1})
	row := g.List[0]
	if !row.Ramsch || row.Pts[0]+row.Pts[1]+row.Pts[2] != 120 || row.Score != rowScore(row) {
		t.Fatalf("Ramsch row %+v", row)
	}
	lose := 0
	for _, s := range row.Score {
		if s < 0 {
			lose++
		}
	}
	if lose == 0 {
		t.Fatal("the most points lose")
	}
}

func TestBock(t *testing.T) {
	big := row{Decl: 0, Game: hand(grand), Bid: 18, Mat: 4, With: true, Pts: [places]int{70, 30, 20},
		Took: [places]bool{true, true, true}} // grand hand with 4: 144
	small := won24()
	tie := won24()
	tie.Pts = [places]int{30, 60, 30}
	ramsch := row{Decl: -1, Ramsch: true, Game: grand, Pts: [places]int{40, 40, 40}, Took: [places]bool{true, true, true}}
	if !bockAfter(big) || bockAfter(small) || !bockAfter(tie) || bockAfter(ramsch) || bockAfter(row{Decl: -1}) {
		t.Fatal("a game of 100 or more and 60 to 60 bring Bock")
	}
	if bockQueue([]row{big}, true) != 3 || bockQueue([]row{big, small}, true) != 2 || bockQueue([]row{big}, false) != 0 ||
		bockQueue([]row{big, small, small, small}, true) != 0 || bockQueue([]row{big, big}, true) != 5 {
		t.Fatal("three Bock deals after each")
	}
	g := mk(t, `{"mode":"linked","level":1,"bock":true}`, 19)
	g.List = []row{big}
	g.List[0].Score = rowScore(g.List[0])
	if v := viewOf(t, g, 0); !v.Bock || v.BockLeft != 3 {
		t.Fatal("the view tells of Bock")
	}
	do(t, g, 1, `{"pass":true}`)
	do(t, g, 2, `{"pass":true}`)
	do(t, g, 0, `{"bid":18}`)
	do(t, g, 0, `{"hand":true}`)
	do(t, g, 0, `{"declare":{"kind":"diamonds"}}`)
	playDeal(t, g, rand.New(rand.NewPCG(19, 19)), [places]int{1, 1, 1})
	r := g.List[1]
	if !r.Bock || r.Score[0] != 2*r.tally().Score {
		t.Fatalf("Bock doubles: %+v", r)
	}
}

func TestTourSwitch(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1,"deals":12,"tour":true}`, 20)
	r := rand.New(rand.NewPCG(20, 20))
	for !g.Over {
		step(t, g, r, [places]int{1, 1, 1})
	}
	if g.totals() != g.tourTotals() || viewOf(t, g, 0).Players[0].Tour != g.tourTotals()[0] {
		t.Fatal("the tournament points decide")
	}
}

// A seed repeats a run against the tablet.
func TestRepeat(t *testing.T) {
	run := func() string {
		g := mk(t, `{"mode":"tablet","level":2}`, 21)
		r := rand.New(rand.NewPCG(21, 21))
		for range 3 {
			playDeal(t, g, r, [places]int{2, 2, 2})
			step(t, g, r, [places]int{2, 2, 2})
		}
		b, _ := g.Save()
		return string(b)
	}
	if a, b := run(), run(); a != b {
		t.Fatal("the same seed, another run")
	}
}

// copyState: a deep copy through the save.
func (g *state) copyState() *state {
	b, _ := g.Save()
	h := &state{}
	if err := json.Unmarshal(b, h); err != nil {
		panic(err)
	}
	h.rnd = rand.New(rand.NewPCG(1, 2))
	return h
}

// hiddenFrom: the cards place me can not see: the other hands (not an open hand) and the Skat unless me
// took it up as declarer or the deal is over (the count turns the Skat up).
func (g *state) hiddenFrom(me int) []cards.Card {
	out := []cards.Card{}
	for q := range places {
		if q != me && !(g.Declared && g.Game.Ouvert && q == g.Declarer) {
			out = append(out, g.Hands[q]...)
		}
	}
	if !(me == g.Declarer && g.Picked) && g.Step != stepCount {
		out = append(out, g.Skat...)
	}
	return out
}

// mixHidden shuffles the cards place me can not see among the places that hold them.
func (g *state) mixHidden(me int, r *rand.Rand) {
	pool := g.hiddenFrom(me)
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	for q := range places {
		if q != me && !(g.Declared && g.Game.Ouvert && q == g.Declarer) {
			n := len(g.Hands[q])
			g.Hands[q], pool = append([]cards.Card{}, pool[:n]...), pool[n:]
		}
	}
	if !(me == g.Declarer && g.Picked) && g.Step != stepCount {
		n := len(g.Skat)
		g.Skat = append([]cards.Card{}, pool[:n]...)
	}
}

// The secrecy test: a seat's view names no card it may not see, and it does not change when those cards are
// shuffled; the tablet's choice does not change either.
func TestSecrecy(t *testing.T) {
	r := rand.New(rand.NewPCG(22, 22))
	checks, thinks := 0, 0
	for _, mode := range []string{"linked", "tablet"} {
		for seed := range uint64(5) {
			g := mk(t, `{"mode":"`+mode+`","level":2,"kontra":true,"ramsch":true,"bock":true}`, seed)
			for i := 0; i < 260 && !g.Over; i++ {
				for seat := range g.Seats() {
					me := place(seat)
					before, _ := json.Marshal(g.ViewFor(seat))
					hidden := g.hiddenFrom(me)
					if l := cards.Leaks(before, hidden); len(l) > 0 {
						t.Fatalf("seat %d sees hidden %v in step %s", seat, l, g.Step)
					}
					h := g.copyState()
					h.mixHidden(me, r)
					after, _ := json.Marshal(h.ViewFor(seat))
					if string(before) != string(after) {
						t.Fatalf("seat %d's view changes with the hidden cards:\n%s\n%s", seat, before, after)
					}
					checks++
				}
				if p := g.turn(); p >= 0 {
					h := g.copyState()
					h.mixHidden(p, r)
					lv := 2 + i%5/4 // level 3 at one step in five: it is slow
					a := decide(g.knowFor(p), lv, kit.Rand(uint64(i), 1), nil)
					b := decide(h.knowFor(p), lv, kit.Rand(uint64(i), 1), nil)
					if actionJSON(a) != actionJSON(b) {
						t.Fatalf("the tablet's choice in step %s changes with the hidden cards: %s, %s", g.Step,
							actionJSON(a), actionJSON(b))
					}
					thinks++
				}
				step(t, g, r, [places]int{1, 1, 1})
			}
		}
	}
	if checks < 1000 || thinks < 800 {
		t.Fatalf("only %d checks, %d choices", checks, thinks)
	}
}

func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":2}`, 23)
	r := rand.New(rand.NewPCG(23, 23))
	for len(g.Tricks) < 3 {
		if g.Step == stepCount {
			step(t, g, r, [places]int{1, 1, 1})
			step(t, g, r, [places]int{1, 1, 1})
			continue
		}
		step(t, g, r, [places]int{1, 1, 1})
	}
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	bad := []func(){
		func() { h := m["hands"].([]any); h[0].([]any)[0] = h[1].([]any)[0] },           // a card twice
		func() { h := m["hands"].([]any); h[0] = h[0].([]any)[1:] },                     // a card missing
		func() { m["hands"].([]any)[0].([]any)[0] = "ZZ" },                              // no card
		func() { t0 := m["tricks"].([]any)[0].(map[string]any); t0["win"] = 9 },         // a taker out of range
		func() { t0 := m["tricks"].([]any)[0].(map[string]any); t0["lead"] = -1 },       // a leader out of range
		func() { t0 := m["tricks"].([]any)[0].(map[string]any); t0["cards"] = []any{} }, // an empty trick
		func() { d := m["dealt"].([]any); d[0], d[1] = d[1], d[0] },                     // hands not as dealt
		func() { m["skat"] = []string{} },
		func() { m["over"] = true },
		func() { m["step"] = "count" },
		func() { m["step"] = "bid" },
		func() { m["step"] = "deal" },
		func() { m["turn"] = 5 },
		func() { m["leader"] = 3 },
		func() { m["dealer"] = (int(m["dealer"].(float64)) + 1) % 3 }, // another dealer than the deal had
		func() { m["bid"] = 19 },
		func() { m["bid"] = 1_000_000 },
		func() { m["declarer"] = 7 },
		func() { m["kontra"] = 3 },
		func() { m["game"] = map[string]any{"kind": "trumps"} },
		func() { m["game"] = map[string]any{"kind": "null", "schwarz": true} },
		func() { m["ready"] = []bool{true, false} },
		func() { m["level"] = 9 },
		func() { m["mode"] = "same" },
		func() { m["set"] = map[string]any{"deals": 1_000_000} },
		func() { m["extra"] = 1 },
		func() { m["trick"] = []string{"AS", "KS", "QS"} },
		func() { m["passed"] = []bool{false, false, false} },
		func() { m["list"] = []any{map[string]any{"decl": 0, "score": []int{1_000_000_000, 0, 0}}} },
		func() { m["list"] = make([]any, 40) },
		func() { m["picked"] = !m["picked"].(bool) },
	}
	for i, f := range bad {
		_ = json.Unmarshal(good, &m)
		f()
		b, _ := json.Marshal(m)
		if _, err := load(b); err == nil {
			t.Errorf("bad save %d loaded: %.300s", i, b)
		}
	}
	for _, b := range []string{``, `[]`, `null`, `{"hands":"` + strings.Repeat("x", 1<<21) + `"}`,
		`{"tricks":[` + strings.Repeat(`{"lead":0,"cards":["AS","KS","QS"],"win":0},`, 20) + `{}]}`} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("bad save loaded: %.80s", b)
		}
	}
	// Random bytes and random cuts never load as a game, nor crash.
	rr := rand.New(rand.NewPCG(24, 24))
	for range 300 {
		b := []byte(good)
		switch rr.IntN(3) {
		case 0:
			b = b[:rr.IntN(len(b))]
		case 1:
			i := rr.IntN(len(b))
			b[i] = byte(rr.IntN(256))
		default:
			i, j := rr.IntN(len(b)), rr.IntN(len(b))
			b[i], b[j] = b[j], b[i]
		}
		if h, err := load(b); err == nil {
			if err := h.(*state).valid(); err != nil {
				t.Fatalf("a save loaded that is not valid: %v", err)
			}
		}
	}
	// A count whose list line does not fit its deal.
	q := mk(t, `{"mode":"tablet","level":1}`, 25)
	playDeal(t, q, r, [places]int{1, 1, 1})
	q.List[0].Score[0] += 1
	if b, _ := q.Save(); func() bool { _, err := load(b); return err == nil }() {
		t.Error("a list score that is not the deal's")
	}
}

// A save whose past trick does not follow suit does not load. The test swaps a follower's card with a card of
// another suit from the same hand: the follower then still holds the suit led, the cards and the taker stay right.
func TestSaveWithATrickThatDoesNotFollowSuit(t *testing.T) {
	for seed := uint64(23); seed < 43; seed++ {
		g := mk(t, `{"mode":"linked","level":2}`, seed)
		r := rand.New(rand.NewPCG(seed, seed))
		for len(g.Tricks) < 3 {
			step(t, g, r, [places]int{1, 1, 1})
		}
		if good, _ := g.Save(); func() bool { _, err := load(good); return err != nil }() {
			t.Fatal("the save of real play does not load")
		}
		k := g.kind()
		for n := range g.Tricks {
			tr := &g.Tricks[n]
			led := group(k, tr.Cards[0])
			for j := 1; j < places; j++ {
				p := (tr.Lead + j) % places
				if p == tr.Win || group(k, tr.Cards[j]) != led {
					continue
				}
				for i, c := range g.Hands[p] {
					if group(k, c) == led || group(k, c) == trumpGroup {
						continue
					}
					tr.Cards[j], g.Hands[p][i] = c, tr.Cards[j]
					if taker(k, tr.Lead, tr.Cards) != tr.Win {
						t.Fatal("the swap changed the taker")
					}
					bad, _ := g.Save()
					if _, err := load(bad); err == nil {
						t.Errorf("seed %d, trick %d: place %d played %v and kept %v of the suit led, and the save loads",
							seed, n, p, c, g.Hands[p][i])
					}
					return
				}
			}
		}
	}
	t.Fatal("no deal with a follower to swap")
}

func TestSavedGamesLoad(t *testing.T) {
	r := rand.New(rand.NewPCG(26, 26))
	for _, opts := range []string{`{"mode":"tablet","level":1,"ramsch":true,"kontra":true,"bock":true}`,
		`{"mode":"linked","level":2,"deals":24,"tour":true}`} {
		g := mk(t, opts, 26)
		for i := 0; i < 600 && !g.Over; i++ {
			b, _ := g.Save()
			if _, err := load(b); err != nil {
				t.Fatalf("step %s: %v\n%s", g.Step, err, b)
			}
			step(t, g, r, [places]int{1, 1, 1})
		}
	}
}

func TestCheckView(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":2}`, 27)
	v := viewOf(t, g, 1)
	for _, f := range []func(*view){
		func(v *view) { v.Step = "x" },
		func(v *view) { v.Players[2].Total = 2_000_000 },
		func(v *view) { v.Playable = []int{40} },
		func(v *view) { v.Trick[1] = "ZZ" },
		func(v *view) { v.Skat = parse("AS KS QS") },
		func(v *view) { v.Lead = 4 },
		func(v *view) { v.Status = strings.Repeat("x", 400) },
		func(v *view) { v.Bids = make([]int, 40) },
		func(v *view) { v.Maxes = []string{strings.Repeat("x", 400)} },
		func(v *view) { v.Declarer = 3 },
		func(v *view) { v.Game.Kind = "trumps" },
		func(v *view) { v.List = make([]viewRow, 40) },
		func(v *view) { v.Deal = 0 },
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

// The hand on the screen: the trumps first and highest at the left, then clubs, hearts, spades, diamonds,
// high first in each; null has no trumps and puts the 10 between the 9 and the jack.
func TestHandOrder(t *testing.T) {
	cases := []struct{ kind, hand, want string }{
		{"", "AC TC KC 9C AS TS 8D 7D JC JS", "JC JS AC TC KC 9C AS TS 8D 7D"},
		{kindGrand, "7H JD AH JC TS JH", "JC JH JD AH 7H TS"},
		{"hearts", "AC 7H JD AH JS TH", "JS JD AH TH 7H AC"},
		{kindNull, "JC TC AC 9H QH 7D KD", "AC JC TC QH 9H KD 7D"},
	}
	for _, c := range cases {
		if got := cardsJSON(sortHand(c.kind, parse(c.hand))); got != cardsJSON(parse(c.want)) {
			t.Errorf("%q %s: got %s, want %s", c.kind, c.hand, got, cardsJSON(parse(c.want)))
		}
	}
}

// Both seats read the home rules picked for the evening: the view names them in one line from the first
// bidding on, also on the tablet alone; with none picked the line is empty. The invite card says the same.
func TestRulesLine(t *testing.T) {
	for _, c := range []struct{ opts, want string }{
		{`{"mode":"linked","level":2,"kontra":true,"ramsch":true}`, "Rules on: Kontra and Re · Ramsch"},
		{`{"mode":"linked","level":2,"deals":24,"tour":true,"kontra":true,"ramsch":true,"bock":true}`,
			"Rules on: Kontra and Re · Ramsch · Bock"},
		{`{"mode":"linked","level":2,"deals":36,"tour":true}`, ""},
		{`{"mode":"tablet","level":1,"bock":true}`, "Rules on: Bock"},
	} {
		g := mk(t, c.opts, 5)
		if g.Step != stepBid || len(g.List) != 0 {
			t.Fatalf("%s: step %s", c.opts, g.Step)
		}
		for s := range g.Seats() {
			if v := viewOf(t, g, s); v.Rules != c.want {
				t.Fatalf("%s seat %d: rules %q, want %q", c.opts, s, v.Rules, c.want)
			}
		}
		if g.Mode == cards.Linked {
			if v := viewOf(t, g, 1); v.Rules != c.want || v.Step != stepBid {
				t.Fatalf("%s seat 1 at %s: rules %q", c.opts, v.Step, v.Rules)
			}
		}
		if n := HomeRules(json.RawMessage(c.opts)); n != c.want {
			t.Fatalf("%s: the invite's line %q, want %q", c.opts, n, c.want)
		}
	}
	g := mk(t, `{"mode":"linked","level":2,"kontra":true,"ramsch":true}`, 5)
	v := viewOf(t, g, 1)
	v.Rules = "Rules on: Ramsch"
	if b, _ := json.Marshal(v); CheckView(b) == nil {
		t.Fatal("CheckView takes a line that does not match the options")
	}
}
