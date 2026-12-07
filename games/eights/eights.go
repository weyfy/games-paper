// Package eights is Crazy eights for two: shed your hand onto the pile by matching the suit or the rank of its
// top card. An eight goes on anything, and its player names the next suit. A player who can not or will not
// play draws one card, then may play or pass. The first to shed the whole hand scores the cards left in the
// other hand: an eight 50, a court card 10, an ace 1, any other card its number.
//
// Against the tablet (three levels), or linked: the game room deals and gives each tablet only its own hand.
package eights

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"unicode/utf8"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "eights", Title: "Crazy eights",
		Blurb: "Match suit or rank; eights are wild. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

// Outcome tells the room whether the deal is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return cards.Outcome(g.ViewFor(0)) }

const (
	levels  = 3
	handOf  = 7 // cards dealt to each player
	maxMove = 100_000
)

type state struct {
	cards.Match
	Hands  [2][]cards.Card `json:"hands"`
	Stock  []cards.Card    `json:"stock"` // the last card is the top
	Pile   []cards.Card    `json:"pile"`  // the last card is the top, face up
	Suit   int             `json:"suit"`  // the suit to follow: the top card's, or the one named with an eight
	Turn   int             `json:"turn"`
	First  int             `json:"first"` // who led this deal
	Drew   bool            `json:"drew"`  // the player to move has drawn this turn
	Over   bool            `json:"over"`
	Winner int             `json:"winner"` // -1: no one (a blocked deal with equal hands)
	Passes int             `json:"passes"` // passes in a row with nothing left to draw
	Points int             `json:"points"` // what the winner scored this deal
	Last   [2]string       `json:"last"`   // what each seat did last, in words of the open table
	Lacks  [2][4]bool      `json:"lacks"`  // public: a seat drew and passed on this suit (the tablet's memory)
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

// deal shuffles a fresh deck and deals a new hand; first leads.
func (g *state) deal(first int) {
	d := cards.Deck52()
	cards.Shuffle(d, g.rnd)
	g.Stock = d
	g.Hands = [2][]cards.Card{cards.Draw(&g.Stock, handOf), cards.Draw(&g.Stock, handOf)}
	// The starter: an eight goes back into the stock at a random place, and the next card turns.
	for {
		c := cards.Draw(&g.Stock, 1)[0]
		if c.Rank() != 8 {
			g.Pile = []cards.Card{c}
			break
		}
		at := g.rnd.IntN(len(g.Stock))
		g.Stock = append(g.Stock[:at], append([]cards.Card{c}, g.Stock[at:]...)...)
	}
	g.Suit = g.Pile[0].Suit()
	g.Turn, g.First, g.Drew, g.Over, g.Winner, g.Points, g.Passes, g.Moves = first, first, false, false, -1, 0, 0, 0
	g.Last = [2]string{}
	g.Lacks = [2][4]bool{}
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if err := cards.Check(cards.Deck52(), true, g.Hands[0], g.Hands[1], g.Stock, g.Pile); err != nil {
		return nil, err
	}
	if len(g.Pile) == 0 || g.Suit < 0 || g.Suit > 3 || g.Turn < 0 || g.Turn > 1 || g.First < 0 || g.First > 1 ||
		g.Winner < -1 || g.Winner > 1 || g.Points < 0 || g.Points > 1000 || g.Passes < 0 || g.Passes > 2 ||
		len(g.Last[0]) > cards.MaxText || len(g.Last[1]) > cards.MaxText || !utf8.ValidString(g.Last[0]+g.Last[1]) {
		return nil, kit.Errorf("bad save")
	}
	if !g.Over && (g.Winner >= 0 || len(g.Hands[0]) == 0 || len(g.Hands[1]) == 0) {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = cards.Reseed()
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) top() cards.Card { return g.Pile[len(g.Pile)-1] }

// fits tells whether c may go on the pile now.
func (g *state) fits(c cards.Card) bool {
	return c.Rank() == 8 || c.Suit() == g.Suit || c.Rank() == g.top().Rank()
}

// value of a card left in the hand at the end.
func value(c cards.Card) int {
	switch r := c.Rank(); {
	case r == 8:
		return 50
	case r >= cards.Jack:
		return 10
	default:
		return r
	}
}

// refill turns the pile under its top card into a new stock, shuffled. False when nothing is there.
func (g *state) refill() bool {
	if len(g.Stock) > 0 {
		return true
	}
	if len(g.Pile) < 2 {
		return false
	}
	top := g.top()
	g.Stock = append([]cards.Card{}, g.Pile[:len(g.Pile)-1]...)
	cards.Shuffle(g.Stock, g.rnd)
	g.Pile = []cards.Card{top}
	return true
}

type action struct {
	Play  *cards.Card `json:"play"`
	Suit  *int        `json:"suit"` // with an eight: the suit to name
	Draw  bool        `json:"draw"`
	Pass  bool        `json:"pass"`
	Again bool        `json:"again"`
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
	if !cards.One(a.Play != nil, a.Draw, a.Pass, a.Again) || (a.Suit != nil && a.Play == nil) {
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
	case a.Draw:
		if g.Drew {
			return kit.Errorf("you drew already: play a card or pass")
		}
		if !g.refill() {
			return kit.Errorf("no cards left to draw: pass")
		}
		*me = append(*me, cards.Draw(&g.Stock, 1)...)
		g.Drew, g.Passes = true, 0
		g.Last[seat] = "drew a card"
	case a.Pass:
		empty := len(g.Stock) == 0 && len(g.Pile) < 2 // nothing to draw; a refused pass changes nothing
		if !g.Drew && !empty {
			return kit.Errorf("draw a card first")
		}
		g.Lacks[seat][g.Suit] = true
		g.Last[seat] = "passed"
		if empty {
			g.Passes++
			if g.Passes >= 2 {
				g.blocked()
				break
			}
		}
		g.next()
	default:
		c := *a.Play
		if !cards.Has(*me, c) {
			return kit.Errorf("that card is not in your hand")
		}
		if !g.fits(c) {
			return kit.Errorf("play %s or a %s, or an eight", cards.SuitName(g.Suit), cards.RankName(g.top().Rank()))
		}
		if c.Rank() == 8 {
			if a.Suit == nil || *a.Suit < 0 || *a.Suit > 3 {
				return kit.Errorf("name a suit for the eight")
			}
		} else if a.Suit != nil {
			return kit.Errorf("only an eight names a suit")
		}
		cards.Remove(me, c)
		g.Pile = append(g.Pile, c)
		g.Suit = c.Suit()
		g.Last[seat] = "played the " + cards.Name(c)
		if c.Rank() == 8 {
			g.Suit = *a.Suit
			g.Last[seat] += " and named " + cards.SuitName(g.Suit)
		}
		g.Lacks[seat][c.Suit()] = false
		g.Passes = 0
		if len(*me) == 0 {
			g.Over, g.Winner, g.Points = true, seat, worth(g.Hands[1-seat])
			g.Wins[seat] = min(g.Wins[seat]+g.Points, cards.MaxWins)
			break
		}
		g.next()
	}
	g.Moves++
	return nil
}

// blocked ends a deal that no one can go on with: nothing to draw, and both passed. The smaller hand by
// points wins the difference.
func (g *state) blocked() {
	a, b := worth(g.Hands[0]), worth(g.Hands[1])
	g.Over, g.Winner, g.Points = true, -1, 0
	switch {
	case a < b:
		g.Winner, g.Points = 0, b-a
	case b < a:
		g.Winner, g.Points = 1, a-b
	}
	if g.Winner >= 0 {
		g.Wins[g.Winner] = min(g.Wins[g.Winner]+g.Points, cards.MaxWins)
	}
}

func worth(cs []cards.Card) int {
	n := 0
	for _, c := range cs {
		n += value(c)
	}
	return n
}

func (g *state) next() {
	g.Turn, g.Drew = 1-g.Turn, false
}

// Think: the tablet's move, in a game against the tablet.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != cards.Tablet || g.Over || g.Turn != 1 {
		return nil
	}
	a := g.choose(1, g.Level)
	return cards.TabletMove(&g.Match, func() { g.do(1, a) })
}
