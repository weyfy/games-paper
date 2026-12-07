// Package rummy is Rummy for two: draw from the stock or take the top discard, lay down sets and runs, add
// cards to any meld on the table, and discard one card. The first to empty the hand wins the deal and scores
// the cards left in the other hand: a court card 10, an ace 1, any other card its number. First to 100.
//
// Against the tablet (three levels), or linked: the game room deals and gives each tablet only its own hand.
package rummy

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"sort"
	"strconv"
	"unicode/utf8"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "rummy", Title: "Rummy",
		Blurb: "Lay down sets and runs. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

// Outcome tells the room whether the deal is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return cards.Outcome(g.ViewFor(0)) }

const (
	levels   = 3
	handOf   = 10  // cards dealt to each player
	maxHand  = 11  // a hand after the draw
	target   = 100 // points that win the match
	maxTurns = 2   // times the discards may turn into a new stock
	maxMove  = 5000
	maxMelds = 17 // 52 cards in melds of at least three
)

type state struct {
	cards.Match
	Hands  [2][]cards.Card `json:"hands"`
	Stock  []cards.Card    `json:"stock"` // the last card is the top
	Pile   []cards.Card    `json:"pile"`  // the discards; the last card is the top, face up
	Melds  [][]cards.Card  `json:"melds"` // on the table, face up; runs in rank order
	Owner  []int           `json:"owner"` // who laid each meld down
	Turn   int             `json:"turn"`
	First  int             `json:"first"` // who began this deal
	Drew   bool            `json:"drew"`  // the player to move has drawn this turn
	Took   []cards.Card    `json:"took"`  // 0 or 1: the discard taken this turn, which may not go back at once
	Turned int             `json:"turned"`
	Over   bool            `json:"over"`
	Winner int             `json:"winner"` // -1: no one (a stock that ran out with equal hands)
	Points int             `json:"points"` // what the winner scored this deal
	Why    string          `json:"why"`
	Last   [2]string       `json:"last"`   // what each seat did last, in words of the open table
	Disc   [2][]cards.Card `json:"disc"`   // 0 or 1: the card each seat discarded last, named only while on top
	Picked [2][]cards.Card `json:"picked"` // discards each seat took and still holds: seen by both (the tablet's memory)
	rnd    *rand.Rand
}

type options struct {
	cards.Options
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{cards.Defaults()}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	g.rnd = g.Rand(rnd)
	g.deal(0)
	return g, nil
}

// deal shuffles a fresh deck, deals ten cards each and turns one discard; first begins.
func (g *state) deal(first int) {
	d := cards.Deck52()
	cards.Shuffle(d, g.rnd)
	g.Stock = d
	g.Hands = [2][]cards.Card{cards.Draw(&g.Stock, handOf), cards.Draw(&g.Stock, handOf)}
	g.Pile = cards.Draw(&g.Stock, 1)
	g.Melds, g.Owner, g.Took = [][]cards.Card{}, []int{}, []cards.Card{}
	g.Picked = [2][]cards.Card{{}, {}}
	g.Turn, g.First, g.Drew, g.Turned = first, first, false, 0
	g.Over, g.Winner, g.Points, g.Why, g.Moves = false, -1, 0, "", 0
	g.Last, g.Disc = [2]string{}, [2][]cards.Card{{}, {}}
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if len(g.Melds) > maxMelds || len(g.Owner) != len(g.Melds) {
		return nil, kit.Errorf("bad save")
	}
	piles := [][]cards.Card{g.Hands[0], g.Hands[1], g.Stock, g.Pile}
	piles = append(piles, g.Melds...)
	if err := cards.Check(cards.Deck52(), true, piles...); err != nil {
		return nil, err
	}
	bad := len(g.Pile) == 0 && !g.Over && !g.Drew || g.Turn < 0 || g.Turn > 1 || g.First < 0 || g.First > 1 ||
		g.Winner < -1 || g.Winner > 1 || g.Points < 0 || g.Points > 1000 || g.Turned < 0 || g.Turned > maxTurns ||
		len(g.Hands[0]) > maxHand || len(g.Hands[1]) > maxHand || len(g.Took) > 1 ||
		len(g.Why) > cards.MaxText || len(g.Last[0]) > cards.MaxText || len(g.Last[1]) > cards.MaxText ||
		!utf8.ValidString(g.Why+g.Last[0]+g.Last[1])
	for i, m := range g.Melds {
		bad = bad || !isMeld(m) || g.Owner[i] < 0 || g.Owner[i] > 1
	}
	for s := range 2 {
		bad = bad || len(g.Picked[s]) > maxHand || len(g.Disc[s]) > 1 || len(g.Disc[s]) == 1 && !g.Disc[s][0].Valid()
		for _, c := range g.Picked[s] {
			bad = bad || !cards.Has(g.Hands[s], c)
		}
	}
	if len(g.Took) == 1 && !g.Drew {
		bad = true
	}
	if len(g.Took) == 1 && !cards.Has(g.Hands[g.Turn&1], g.Took[0]) { // or laid down this turn
		laid := false
		for _, m := range g.Melds {
			laid = laid || cards.Has(m, g.Took[0])
		}
		bad = bad || !laid
	}
	if bad || !g.Over && (g.Winner >= 0 || len(g.Hands[g.Turn]) == 0) {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = cards.Reseed()
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// value of a card left in the hand at the end.
func value(c cards.Card) int {
	if r := c.Rank(); r < 10 {
		return r
	}
	return 10
}

func worth(cs []cards.Card) int {
	n := 0
	for _, c := range cs {
		n += value(c)
	}
	return n
}

// isMeld: a set (three or four cards of one rank) or a run (three or more cards of one suit in a row, the
// ace low only). The cards may come in any order.
func isMeld(m []cards.Card) bool {
	if len(m) < 3 || len(m) > 13 {
		return false
	}
	for i, c := range m {
		if !c.Valid() || cards.Index(m[i+1:], c) >= 0 {
			return false
		}
	}
	if len(m) <= 4 && cards.CountRank(m, m[0].Rank()) == len(m) {
		return true
	}
	if cards.CountSuit(m, m[0].Suit()) != len(m) {
		return false
	}
	r := ranks(m)
	return r[len(r)-1]-r[0] == len(r)-1
}

func ranks(m []cards.Card) []int {
	r := make([]int, len(m))
	for i, c := range m {
		r[i] = c.Rank()
	}
	sort.Ints(r)
	return r
}

// order puts a meld into the order of the table: a run by rank, a set by suit.
func order(m []cards.Card) []cards.Card {
	out := append([]cards.Card{}, m...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Rank() != out[j].Rank() {
			return out[i].Rank() < out[j].Rank()
		}
		return out[i].Suit() < out[j].Suit()
	})
	return out
}

// fits tells whether c can be added to meld m.
func fits(m []cards.Card, c cards.Card) bool {
	return !cards.Has(m, c) && isMeld(append(append([]cards.Card{}, m...), c))
}

// fitAt is the first meld on the table that c fits, or -1.
func (g *state) fitAt(c cards.Card) int {
	for i, m := range g.Melds {
		if fits(m, c) {
			return i
		}
	}
	return -1
}

type action struct {
	Draw    bool         `json:"draw"` // from the stock
	Take    bool         `json:"take"` // the top discard
	Meld    []cards.Card `json:"meld"`
	Lay     *cards.Card  `json:"lay"` // a card to add to meld To
	To      *int         `json:"to"`
	Discard *cards.Card  `json:"discard"`
	Again   bool         `json:"again"`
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
	if !cards.One(a.Draw, a.Take, a.Meld != nil, a.Lay != nil, a.Discard != nil, a.Again) || (a.To != nil) != (a.Lay != nil) {
		return kit.Errorf("unknown action")
	}
	return g.do(seat, a)
}

func (g *state) do(seat int, a action) error {
	if a.Again {
		if !g.Over {
			return kit.Errorf("the deal is not over")
		}
		if g.WantAgain(seat) {
			if g.Wins[0] >= target || g.Wins[1] >= target {
				g.Wins = [2]int{}
			}
			g.deal(1 - g.First)
		}
		return nil
	}
	if g.Over {
		return kit.Errorf("the deal is over")
	}
	if g.Turn != seat {
		return kit.Errorf("wait for your turn")
	}
	if g.Moves >= maxMove {
		return kit.Errorf("this deal is too long")
	}
	me := &g.Hands[seat]
	switch {
	case a.Draw || a.Take:
		if g.Drew {
			return kit.Errorf("you drew already: lay down cards or discard")
		}
		if a.Draw {
			if len(g.Stock) == 0 {
				return kit.Errorf("the stock is empty")
			}
			*me = append(*me, cards.Draw(&g.Stock, 1)...)
			g.Last[seat] = "drew from the stock"
		} else {
			if len(g.Pile) == 0 {
				return kit.Errorf("there is no discard to take")
			}
			c := cards.Draw(&g.Pile, 1)[0]
			*me = append(*me, c)
			g.Took = []cards.Card{c}
			g.Picked[seat] = append(g.Picked[seat], c)
			g.Last[seat] = "took the top discard"
		}
		g.Drew = true
	case a.Meld != nil:
		if !g.Drew {
			return kit.Errorf("draw first: the stock or the discard")
		}
		for _, c := range a.Meld {
			if !cards.Has(*me, c) {
				return kit.Errorf("that card is not in your hand")
			}
		}
		if !isMeld(a.Meld) {
			return kit.Errorf("a meld is three or four of a rank, or three or more of a suit in a row")
		}
		if len(g.Melds) >= maxMelds {
			return kit.Errorf("the table is full")
		}
		m := order(a.Meld)
		cards.RemoveAll(me, m)
		g.forget(seat, m...)
		g.Melds, g.Owner = append(g.Melds, m), append(g.Owner, seat)
		g.Last[seat] = "laid down " + names(m)
		g.out(seat)
	case a.Lay != nil:
		if !g.Drew {
			return kit.Errorf("draw first: the stock or the discard")
		}
		c, to := *a.Lay, *a.To
		if !cards.Has(*me, c) {
			return kit.Errorf("that card is not in your hand")
		}
		if to < 0 || to >= len(g.Melds) || !fits(g.Melds[to], c) {
			return kit.Errorf("that card does not fit this meld")
		}
		cards.Remove(me, c)
		g.forget(seat, c)
		g.Melds[to] = order(append(g.Melds[to], c))
		g.Last[seat] = "added the " + cards.Name(c) + " to a meld"
		g.out(seat)
	default:
		if !g.Drew {
			return kit.Errorf("draw first: the stock or the discard")
		}
		c := *a.Discard
		if !cards.Has(*me, c) {
			return kit.Errorf("that card is not in your hand")
		}
		if len(g.Took) == 1 && g.Took[0] == c && len(*me) > 1 {
			return kit.Errorf("the card you took from the discards may not go back at once")
		}
		cards.Remove(me, c)
		g.forget(seat, c)
		g.Pile = append(g.Pile, c)
		g.Last[seat], g.Disc[seat] = "discarded the "+cards.Name(c), []cards.Card{c}
		if !g.out(seat) {
			g.next()
		}
	}
	g.Moves++
	return nil
}

// forget drops cards that left a hand from the memory of taken discards.
func (g *state) forget(seat int, cs ...cards.Card) {
	for _, c := range cs {
		cards.Remove(&g.Picked[seat], c)
	}
}

func names(m []cards.Card) string {
	s := ""
	for i, c := range m {
		if i > 0 {
			s += ", "
		}
		s += cards.Name(c)
	}
	return s
}

// out ends the deal when seat's hand is empty.
func (g *state) out(seat int) bool {
	if len(g.Hands[seat]) > 0 {
		return false
	}
	g.end(seat, worth(g.Hands[1-seat]), "went out")
	return true
}

func (g *state) end(win, pts int, why string) {
	g.Over, g.Winner, g.Points, g.Why, g.Took = true, win, pts, why, []cards.Card{}
	if win >= 0 {
		g.Wins[win] = min(g.Wins[win]+pts, cards.MaxWins)
	}
}

// next passes the turn. An empty stock takes the discards under the top card, turned over; the second time it
// runs out, the deal ends and the smaller hand wins the difference.
func (g *state) next() {
	g.Turn, g.Drew, g.Took = 1-g.Turn, false, []cards.Card{}
	if g.Moves >= maxMove-1 { // taking and discarding without end: the deal stops as if the stock ran out
		g.settle("the deal ran too long")
		return
	}
	if len(g.Stock) > 0 {
		return
	}
	if g.Turned >= maxTurns || len(g.Pile) < 2 {
		g.settle("the stock ran out")
		return
	}
	top := g.Pile[len(g.Pile)-1]
	under := g.Pile[:len(g.Pile)-1]
	g.Stock = make([]cards.Card, 0, len(under))
	for i := range under { // turned over: the first discard is the new top
		g.Stock = append(g.Stock, under[len(under)-1-i])
	}
	g.Pile = []cards.Card{top}
	g.Turned++
}

// settle ends a deal that no one went out of: the smaller hand wins the difference.
func (g *state) settle(why string) {
	a, b := worth(g.Hands[0]), worth(g.Hands[1])
	switch {
	case a < b:
		g.end(0, b-a, why)
	case b < a:
		g.end(1, a-b, why)
	default:
		g.end(-1, 0, why)
	}
}

// Think: the tablet's move, in a game against the tablet. A turn is several moves: draw, lay down, discard.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != cards.Tablet || g.Over || g.Turn != 1 {
		return nil
	}
	a := g.choose(1, g.Level)
	return cards.TabletMove(&g.Match, func() { g.do(1, a) })
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}
