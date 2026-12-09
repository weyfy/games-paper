// Package canasta is classic Canasta for two, the traditional rummy game with two packs and four jokers:
// fifteen cards each; a turn draws two cards from the stock or takes the whole discard pile, melds, and ends
// with one discard. Jokers and twos are wild; red threes are bonus cards laid out at once; a black three on
// the pile stops the next player. A meld of seven cards is a canasta; a player goes out with two canastas.
// Each hand scores bonuses and melded cards less the cards left in hand; the game goes to 5000.
//
// Seat 0 plays against the tablet (seat 1, which knows only its own hand), or two people play on two tablets
// through the game room (seats 0 and 1). The two seats alternate as dealer; the other one plays first.
package canasta

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "canasta", Title: "Canasta",
		Blurb: "Meld sets, take the pile, build canastas. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	levels   = 3
	handSize = 15
)

// The steps of a hand.
const (
	stepDraw  = "draw"  // the player on turn draws from the stock or takes the pile
	stepMeld  = "meld"  // the player melds, then discards
	stepCount = "count" // the hand is counted; each person taps Next
)

// How a hand ended.
const (
	endOut       = "out"       // a player went out
	endConcealed = "concealed" // a player went out concealed
	endStock     = "stock"     // the stock ran out
)

// goals: the score that ends the game. 5000 is the rule; 1500 and 3000 make a shorter evening.
var goals = []int{5000, 3000, 1500}

type state struct {
	cards.Match
	Goal   int       `json:"goal"`
	List   []row     `json:"list"` // the hands counted so far
	Dealer int       `json:"dealer"`
	Step   string    `json:"step"`
	Turn   int       `json:"turn"`
	Hands  [2][]card `json:"hands"`
	Stock  []card    `json:"stock"` // the top is the end
	Pile   []card    `json:"pile"`  // the top is the end
	Melds  [2][]meld `json:"melds"`
	Red    [2][]card `json:"red"`   // the red threes laid out
	Down   [2]bool   `json:"down"`  // the side had melded when its turn began
	Took   bool      `json:"took"`  // this turn began by taking the pile
	Got    []card    `json:"got"`   // the cards the player on turn drew or took this turn
	Note   [2]string `json:"note"`  // each player's last turn in words
	Ready  [2]bool   `json:"ready"` // Next after the count
	Over   bool      `json:"over"`
	rnd    *rand.Rand
}

// row: the count of one hand for both seats.
type row struct {
	T   [2]count `json:"t"`
	End string   `json:"end"`
	Out int      `json:"out"` // the seat that went out, -1
}

// count: one side's lines of a hand's count.
type count struct {
	Out     int `json:"out"`     // going out: 100, concealed 200
	Natural int `json:"natural"` // natural canastas, 500 each
	Mixed   int `json:"mixed"`   // mixed canastas, 300 each
	Red     int `json:"red"`     // red threes laid out
	RedPts  int `json:"redPts"`  // 100 each, 800 for all four; a minus without a meld
	Melded  int `json:"melded"`  // the values of the melded cards
	Left    int `json:"left"`    // the values of the cards left in hand, taken off
	Total   int `json:"total"`
}

func (c count) sum() int {
	return c.Out + 500*c.Natural + 300*c.Mixed + c.RedPts + c.Melded - c.Left
}

type options struct {
	cards.Options
	Goal int `json:"goal"`
}

func goalOK(x int) bool {
	for _, g := range goals {
		if g == x {
			return true
		}
	}
	return false
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Options: cards.Defaults(), Goal: 5000}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}, Goal: o.Goal}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if !goalOK(g.Goal) {
		return nil, errors.New("bad settings")
	}
	g.rnd = g.Rand(rnd)
	g.start()
	return g, nil
}

// person: a person (not the tablet) plays seat p.
func (g *state) person(p int) bool { return g.Mode == cards.Linked || p == 0 }

func (g *state) start() {
	g.List, g.Over = []row{}, false
	g.Dealer = 1 // seat 0 plays first in the first hand
	g.deal()
}

// FirstSeat: the seat that plays first in this hand (kit.Starter).
func (g *state) FirstSeat() int { return 1 - g.Dealer }

func (g *state) deal() {
	d := pack()
	shuffle(d, g.rnd)
	g.dealFrom(d)
}

// dealFrom deals a shuffled pack (tests pass a fixed one; its end is the top). Fifteen cards each, one at a
// time from the dealer's left; the stock's top card starts the pile, and while it is wild or a red three the
// next goes on it. Then each lays out its red threes and draws in their place, the first player first.
func (g *state) dealFrom(d []card) {
	d = append([]card{}, d...)
	g.Hands = [2][]card{{}, {}}
	first := 1 - g.Dealer
	for i := range 2 * handSize {
		p := (first + i) % 2
		g.Hands[p] = append(g.Hands[p], d[len(d)-1])
		d = d[:len(d)-1]
	}
	g.Stock, g.Pile = d, []card{}
	for len(g.Stock) > 0 {
		c := g.Stock[len(g.Stock)-1]
		g.Stock = g.Stock[:len(g.Stock)-1]
		g.Pile = append(g.Pile, c)
		if !c.wild() && !c.red3() {
			break
		}
	}
	g.Melds, g.Red = [2][]meld{{}, {}}, [2][]card{{}, {}}
	g.Down, g.Took, g.Got, g.Note, g.Ready = [2]bool{}, false, []card{}, [2]string{}, [2]bool{}
	for i := range 2 {
		p := (first + i) % 2
		for {
			n := 0
			for _, c := range g.Hands[p] {
				if c.red3() {
					n++
				}
			}
			if n == 0 || len(g.Stock) == 0 {
				break
			}
			for _, c := range append([]card{}, g.Hands[p]...) {
				if c.red3() {
					remove(&g.Hands[p], c)
					g.Red[p] = append(g.Red[p], c)
				}
			}
			for range n {
				if len(g.Stock) > 0 {
					g.Hands[p] = append(g.Hands[p], g.Stock[len(g.Stock)-1])
					g.Stock = g.Stock[:len(g.Stock)-1]
				}
			}
		}
		sortHand(g.Hands[p])
	}
	g.Step, g.Turn, g.Moves = stepDraw, first, 0
}

// score: the seats' game scores before the hand now.
func (g *state) score() [2]int {
	var s [2]int
	for _, r := range g.List {
		s[0] += r.T[0].Total
		s[1] += r.T[1].Total
	}
	return s
}

func (g *state) need(p int) int { return need(g.score()[p]) }

// pileRed: red threes in the pile (one turned up at the start, until the pile is taken).
func (g *state) pileRed() int {
	n := 0
	for _, c := range g.Pile {
		if c.red3() {
			n++
		}
	}
	return n
}

// frozen: the pile holds a wild card or a red three: frozen for both sides.
func (g *state) frozen() bool {
	for _, c := range g.Pile {
		if c.wild() || c.red3() {
			return true
		}
	}
	return false
}

// spot: what the rules of p's turn read.
func (g *state) spot(p int) spot {
	s := spot{Hand: g.Hands[p], Melds: g.Melds[p], Pile: len(g.Pile), Red: g.pileRed(), Frozen: g.frozen(),
		Need: g.need(p), Took: g.Took}
	if len(g.Pile) > 0 {
		s.Top = g.Pile[len(g.Pile)-1]
	}
	return s
}

// mustTake: with the stock empty, a player whose side has a meld of the top card's rank takes the pile when
// it is not frozen for it, rather than ending the hand.
func (g *state) mustTake(p int) bool {
	if len(g.Stock) > 0 {
		return false
	}
	s := g.spot(p)
	if pileBlock(s) != "" || frozenFor(s) || findMeld(s.Melds, s.Top.kind()) < 0 {
		return false
	}
	_, _, err := checkTake(s, nil)
	return err == nil
}

// draw: two cards from the stock, one when only one is left; a red three is laid out and replaced while the
// stock lasts. With the stock empty, or with only red threes drawn at its end, the hand ends.
func (g *state) draw(p int) {
	if len(g.Stock) == 0 {
		g.Note[p] = "found the stock empty"
		g.endHand(-1)
		return
	}
	got, red := []card{}, 0
	for want := 2; want > 0 && len(g.Stock) > 0; {
		c := g.Stock[len(g.Stock)-1]
		g.Stock = g.Stock[:len(g.Stock)-1]
		if c.red3() {
			g.Red[p] = append(g.Red[p], c)
			red++
			continue
		}
		got = append(got, c)
		want--
	}
	g.Hands[p] = append(g.Hands[p], got...)
	sortHand(g.Hands[p])
	g.Got, g.Took, g.Step = got, false, stepMeld
	g.Note[p] = "drew " + plural(len(got), "card") + redWords(red)
	if len(got) == 0 {
		g.endHand(-1)
	}
}

func redWords(n int) string {
	if n == 0 {
		return ""
	}
	if n == 1 {
		return " and laid out a red three"
	}
	return " and laid out " + numberWords(n) + " red threes"
}

func plural(n int, s string) string {
	if n == 1 {
		return "1 " + s
	}
	return fmt.Sprint(n) + " " + s + "s"
}

// take: p takes the pile with the melds checked by checkTake; a red three in it goes to the side's red
// threes without a replacement.
func (g *state) take(p int, h []card, ms []meld) {
	before := g.Melds[p]
	n := len(g.Pile)
	rest := g.Pile[:len(g.Pile)-1]
	got, red := []card{}, 0
	for _, c := range rest {
		if c.red3() {
			g.Red[p] = append(g.Red[p], c)
			red++
			continue
		}
		got = append(got, c)
	}
	g.Pile = []card{}
	g.Hands[p] = append(h, got...)
	sortHand(g.Hands[p])
	g.Melds[p] = ms
	g.Got, g.Took, g.Step = got, true, stepMeld
	g.Note[p] = "took the pile of " + plural(n, "card") + " and " + meldWords(before, ms) + redWords(red)
	if len(g.Hands[p]) == 0 {
		g.endHand(p)
	}
}

// meld: p lays cards checked by checkLay. With no card left the player has gone out.
func (g *state) meld(p int, h []card, ms []meld) {
	words := meldWords(g.Melds[p], ms)
	g.Hands[p], g.Melds[p] = h, ms
	g.Got = keepHeld(g.Got, h)
	g.addNote(p, words)
	if len(h) == 0 {
		g.endHand(p)
	}
}

// addNote adds a part to p's line of this turn: "drew 2 cards; melded three kings; discarded an eight". When
// the line would pass maxNote, the parts between the first (the draw or the take) and the new one give way to
// "melded more cards". When even that would pass maxNote, the first part keeps only its head ("took the pile of
// 37 cards", "drew 2 cards") and drops what it melded or laid out. A new part stays within maxMeldWords, so the
// line stays within maxNote.
func (g *state) addNote(p int, s string) {
	n := g.Note[p]
	if n != "" {
		n += "; "
	}
	if len(n)+len(s) > maxNote {
		const more = "; melded more cards; "
		first, _, _ := strings.Cut(g.Note[p], "; ")
		if len(first)+len(more)+len(s) > maxNote {
			first, _, _ = strings.Cut(first, " and ")
		}
		n = first + more
	}
	g.Note[p] = n + s
}

// keepHeld: the cards of got that are still in hand h, each copy once.
func keepHeld(got, h []card) []card {
	n := tally(h)
	out := []card{}
	for _, c := range got {
		if n[c] > 0 {
			n[c]--
			out = append(out, c)
		}
	}
	return out
}

// discard: p lays a card of kind k on the pile; the turn passes. The last card discarded goes out.
func (g *state) discard(p int, k int) error {
	if countKind(g.Hands[p], k) == 0 {
		return kit.Errorf("not in your hand: %s", kindWords(k, 1))
	}
	if len(g.Hands[p]) == 1 && canastas(g.Melds[p]) < 2 {
		return kit.Errorf("going out needs two canastas: keep a card to discard")
	}
	c := takeKind(&g.Hands[p], k, 1)[0]
	g.Pile = append(g.Pile, c)
	g.addNote(p, "discarded "+cardWords(k, 1))
	if len(g.Hands[p]) == 0 {
		g.endHand(p)
		return nil
	}
	g.Down[p] = len(g.Melds[p]) > 0
	g.Turn, g.Step, g.Got, g.Took = 1-p, stepDraw, []card{}, false
	g.Note[1-p] = ""
	return nil
}

// endHand: the hand is counted; out is the seat that went out, or -1. At the goal the game is over.
func (g *state) endHand(out int) {
	r := row{Out: out, End: endStock}
	if out >= 0 {
		r.End = endOut
		if !g.Down[out] {
			r.End = endConcealed
		}
	}
	for p := range 2 {
		r.T[p] = g.countSide(p, r)
	}
	g.List = append(g.List, r)
	g.Step, g.Ready, g.Got, g.Took = stepCount, [2]bool{}, []card{}, false
	if s := g.score(); s[0] < g.Goal && s[1] < g.Goal {
		return
	}
	g.Over = true
	w := kit.Lead(g.score()[0], g.score()[1])
	if w >= 0 {
		g.Wins[w] = min(g.Wins[w]+1, cards.MaxWins)
	}
}

// countSide: the lines of one side's count. A side without a meld counts its red threes as a minus.
func (g *state) countSide(p int, r row) count {
	c := count{Red: len(g.Red[p]), Left: worth(g.Hands[p])}
	if r.Out == p {
		c.Out = 100
		if r.End == endConcealed {
			c.Out = 200
		}
	}
	for _, m := range g.Melds[p] {
		c.Melded += worth(m.Cards)
		if m.pure() {
			c.Natural++
		} else if m.canasta() {
			c.Mixed++
		}
	}
	c.RedPts = 100 * c.Red
	if c.Red == 4 {
		c.RedPts = 800
	}
	if len(g.Melds[p]) == 0 {
		c.RedPts = -c.RedPts
	}
	c.Total = c.sum()
	return c
}

// next: after the count, the next hand; the other seat deals.
func (g *state) next() {
	g.Dealer = 1 - g.Dealer
	g.deal()
}

// result of a seat at the game's end: "win", "loss" or "draw".
func (g *state) result(seat int) string {
	if !g.Over {
		return ""
	}
	switch kit.Lead(g.score()[seat], g.score()[1-seat]) {
	case 0:
		return "win"
	case 1:
		return "loss"
	}
	return "draw"
}

// Outcome tells the room whether the game is over and who won (kit.Ender).
func (g *state) Outcome() (bool, int) {
	if !g.Over {
		return false, -1
	}
	return true, kit.Lead(g.score()[0], g.score()[1])
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type action struct {
	Draw    bool     `json:"draw"`
	Take    *[]group `json:"take"` // take the pile, laying these with its top card
	Meld    []group  `json:"meld"`
	Discard string   `json:"discard"` // the kind of the card: "K", "7", "2", "3", "X"
	Next    bool     `json:"next"`
	Again   bool     `json:"again"`
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if err := g.Seat(seat); err != nil {
		return err
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	if !cards.One(a.Draw, a.Take != nil, a.Meld != nil, a.Discard != "", a.Next, a.Again) {
		return kit.Errorf("unknown action")
	}
	if a.Again {
		if !g.Over {
			return kit.Errorf("the game is not over")
		}
		if g.WantAgain(seat) {
			g.start()
		}
		return nil
	}
	if g.Over {
		return kit.Errorf("the game is over")
	}
	if a.Next {
		if g.Step != stepCount {
			return kit.Errorf("the hand is not over")
		}
		g.Ready[seat] = true
		if g.Mode != cards.Linked || g.Ready[1-seat] {
			g.next()
		}
		return nil
	}
	if g.Step == stepCount {
		return kit.Errorf("the hand is over: tap Next")
	}
	if g.Turn != seat {
		return kit.Errorf("wait for your turn")
	}
	if err := g.apply(seat, a); err != nil {
		return err
	}
	g.Moves++
	return nil
}

// apply: one action of seat p, whose turn it is. Shared by the people and the tablet.
func (g *state) apply(p int, a action) error {
	switch {
	case a.Draw:
		if g.Step != stepDraw {
			return kit.Errorf("you drew already: meld or discard")
		}
		if g.mustTake(p) {
			return kit.Errorf("the stock is empty: you must take the pile, its top fits your meld")
		}
		g.draw(p)
	case a.Take != nil:
		if g.Step != stepDraw {
			return kit.Errorf("you drew already: meld or discard")
		}
		h, ms, err := checkTake(g.spot(p), *a.Take)
		if err != nil {
			return err
		}
		g.take(p, h, ms)
	case a.Meld != nil:
		if g.Step != stepMeld {
			return kit.Errorf("draw first: the stock or the pile")
		}
		h, ms, err := checkLay(g.spot(p), a.Meld)
		if err != nil {
			return err
		}
		g.meld(p, h, ms)
	case a.Discard != "":
		if g.Step != stepMeld {
			return kit.Errorf("draw first: the stock or the pile")
		}
		k, ok := parseKind(a.Discard)
		if !ok {
			return kit.Errorf("no such card")
		}
		return g.discard(p, k)
	}
	return nil
}

// Think: the next step of the tablet's seat. It reads only what that seat may know (knowFor).
func (g *state) Think() func(ctx context.Context) func() { return g.think(decide) }

// think: Think with the seat's chooser given, so a test can hand it one whose action the rules refuse. A refused
// action of the tablet's own is a fault: the seat then plays a safe one (safeAction), so the game goes on and
// the helper does not ask it again and again on the same position.
func (g *state) think(choose func(know, int, *rand.Rand, *int) action) func(ctx context.Context) func() {
	p := g.Turn
	if g.Over || g.Step == stepCount || g.person(p) {
		return nil
	}
	a := choose(g.knowFor(p), g.Level, g.rnd, nil)
	n, m := len(g.List), g.Moves
	return cards.TabletMove(&g.Match, func() {
		if g.Over || len(g.List) != n || g.Moves != m || g.Turn != p || g.Step == stepCount {
			return
		}
		if g.apply(p, a) == nil || g.apply(p, g.safeAction(p)) == nil {
			g.Moves++
		}
	})
}

// safeAction: a move the rules always allow p now. At the draw: the draw, or with the stock empty and the top
// fitting a meld, the take onto that meld. After it: the discard of the cheapest card in hand.
func (g *state) safeAction(p int) action {
	if g.Step == stepDraw {
		if g.mustTake(p) {
			return action{Take: &[]group{}}
		}
		return action{Draw: true}
	}
	h := g.Hands[p]
	if len(h) == 0 {
		return action{}
	}
	low := h[0]
	for _, c := range h[1:] {
		if c.value() < low.value() {
			low = c
		}
	}
	return action{Discard: kindName(low.kind())}
}
