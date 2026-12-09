// Package oldmaid is Old maid for two: a deck without the queen of clubs is dealt out; pairs of the same rank go
// down; in turn each player draws one hidden card from the other's fan. The one who holds the last queen at the
// end (the old maid) loses. No choices but which back to take, and the order of one's own fan.
// Against the tablet or linked through the game room, which deals. Not on one tablet: the hands are secret.
//
// A view holds the own fan, the count of the other fan, the pairs that are down, and the last draw. The giver
// of a card knew it: the view tells the giver what was taken only when it went down as a pair, or that it was
// the queen.
package oldmaid

import (
	"context"
	"encoding/json"
	"math/rand/v2"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "oldmaid", Title: "Old maid",
		Blurb: "Make pairs and pass on the last queen. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

// Outcome tells the room whether the deal is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return cards.Outcome(g.ViewFor(0)) }

const (
	levels   = 1   // luck only: the tablet has no levels
	maxDraws = 300 // the last stop (the queen can go back and forth): then it is a draw
	removed  = cards.Card(3*13 + cards.Queen - 1)
)

// The cards of a deal: the deck without the queen of clubs.
func deck() []cards.Card {
	d := cards.Deck52()
	cards.Remove(&d, removed)
	return d
}

type state struct {
	cards.Match
	Hands  [2][]cards.Card `json:"hands"` // each fan in its owner's order; the other draws by place
	Pairs  [2][]cards.Card `json:"pairs"` // the pairs each laid down, two cards after two
	Turn   int             `json:"turn"`  // the seat that draws next
	Dealer int             `json:"dealer"`
	Over   bool            `json:"over"`
	Winner int             `json:"winner"` // -1: a draw, or not over
	Last   draw            `json:"last"`
	rnd    *rand.Rand
}

// draw is the last card taken: by whom (-1 none), from which place, and what it did.
type draw struct {
	Seat  int        `json:"seat"`
	At    int        `json:"at"`
	Card  cards.Card `json:"card"`
	Pair  bool       `json:"pair"`
	Queen bool       `json:"queen"` // the old maid moved
}

type options struct {
	cards.Options
}

// redeals is how often one deal is shuffled at most; shuffle is a variable so that a test can stack the deck.
const redeals = 8

var shuffle = cards.Shuffle

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{cards.Options{Mode: cards.Tablet, Level: 1}}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}, Dealer: 1}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	g.rnd = g.Rand(rnd)
	g.deal()
	return g, nil
}

// deal: the cards go out one by one, the first to the player after the dealer; each lays down its pairs.
// That player draws first, from the dealer.
//
// About one shuffle in a few thousand leaves only the old maid after the pairs: nobody would draw a card. Such a
// deal is shuffled again. After redeals tries the deal stands as it is, and settle ends it.
func (g *state) deal() {
	d := deck()
	first := 1 - g.Dealer
	for range redeals {
		shuffle(d, g.rnd)
		g.Hands = [2][]cards.Card{{}, {}}
		g.Pairs = [2][]cards.Card{{}, {}}
		for i, c := range d {
			s := first
			if i%2 == 1 {
				s = g.Dealer
			}
			g.Hands[s] = append(g.Hands[s], c)
		}
		for s := range 2 {
			g.lay(s)
		}
		if len(g.Hands[0])+len(g.Hands[1]) > 1 {
			break
		}
	}
	g.Turn, g.Over, g.Winner, g.Moves = first, false, -1, 0
	g.Last = draw{Seat: -1, At: -1, Card: 0}
	g.settle()
}

// lay puts the pairs of a hand down, keeping the order of the rest.
func (g *state) lay(s int) {
	h := g.Hands[s]
	for i := 0; i < len(h); i++ {
		for j := i + 1; j < len(h); j++ {
			if h[i].Rank() == h[j].Rank() {
				g.Pairs[s] = append(g.Pairs[s], h[i], h[j])
				h = append(h[:j], h[j+1:]...)
				h = append(h[:i], h[i+1:]...)
				i--
				break
			}
		}
	}
	g.Hands[s] = h
}

// settle ends the deal when only the old maid is left: its holder loses.
func (g *state) settle() {
	switch {
	case len(g.Hands[0])+len(g.Hands[1]) == 1:
		w := 1
		if len(g.Hands[0]) == 0 {
			w = 0
		}
		g.end(w)
	case g.Moves >= maxDraws:
		g.end(-1)
	}
}

func (g *state) end(w int) {
	g.Over, g.Winner = true, w
	if w >= 0 {
		g.Wins[w] = min(g.Wins[w]+1, cards.MaxWins)
	}
	g.Dealer = 1 - g.Dealer
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if err := cards.Check(deck(), true, g.Hands[0], g.Hands[1], g.Pairs[0], g.Pairs[1]); err != nil {
		return nil, err
	}
	n := len(g.Hands[0]) + len(g.Hands[1])
	bad := g.Turn < 0 || g.Turn > 1 || g.Dealer < 0 || g.Dealer > 1 || g.Winner < -1 || g.Winner > 1 ||
		!g.Over && g.Winner >= 0 || g.Moves > maxDraws || !g.Over && (n < 2 || g.Moves >= maxDraws) ||
		g.Over && g.Winner >= 0 && (n != 1 || len(g.Hands[g.Winner]) != 0) || g.Over && g.Winner < 0 && g.Moves < maxDraws ||
		g.Last.Seat < -1 || g.Last.Seat > 1 || g.Last.At < -1 || g.Last.At >= len(deck()) || !g.Last.Card.Valid()
	for s := range 2 {
		p := g.Pairs[s]
		bad = bad || len(p)%2 == 1 || g.pairsIn(s)
		for i := 0; i+1 < len(p); i += 2 {
			bad = bad || p[i].Rank() != p[i+1].Rank()
		}
	}
	if bad {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = cards.Reseed()
	return g, nil
}

// pairsIn: a hand holds two cards of one rank (they should be down).
func (g *state) pairsIn(s int) bool {
	var seen [cards.King + 1]bool
	for _, c := range g.Hands[s] {
		if seen[c.Rank()] {
			return true
		}
		seen[c.Rank()] = true
	}
	return false
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type action struct {
	Draw  bool `json:"draw"`
	At    int  `json:"at"` // the place in the other's fan, 0 the first
	Mix   bool `json:"mix"`
	Again bool `json:"again"`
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
	if !cards.One(a.Draw, a.Mix, a.Again) || a.At != 0 && !a.Draw {
		return kit.Errorf("unknown action")
	}
	if a.Again {
		if !g.Over {
			return kit.Errorf("the game is not over")
		}
		if g.WantAgain(seat) {
			g.deal()
		}
		return nil
	}
	if g.Over {
		return kit.Errorf("the game is over")
	}
	if a.Mix {
		if len(g.Hands[seat]) < 2 {
			return kit.Errorf("nothing to mix")
		}
		cards.Shuffle(g.Hands[seat], g.rnd)
		return nil
	}
	if g.Turn != seat {
		return kit.Errorf("wait for your turn")
	}
	if a.At < 0 || a.At >= len(g.Hands[1-seat]) {
		return kit.Errorf("no card there")
	}
	g.take(seat, a.At)
	return nil
}

// take: seat draws the card at place at of the other fan. A card that makes a pair goes down with its partner;
// the queen without a partner joins the fan at a random place. Then the other draws.
func (g *state) take(seat, at int) {
	other := 1 - seat
	c := g.Hands[other][at]
	g.Hands[other] = append(g.Hands[other][:at], g.Hands[other][at+1:]...)
	g.Last = draw{Seat: seat, At: at, Card: c}
	h := g.Hands[seat]
	for i, x := range h {
		if x.Rank() == c.Rank() {
			g.Pairs[seat] = append(g.Pairs[seat], x, c)
			g.Hands[seat] = append(h[:i], h[i+1:]...)
			g.Last.Pair = true
			break
		}
	}
	if !g.Last.Pair {
		p := g.rnd.IntN(len(h) + 1)
		g.Hands[seat] = append(h[:p], append([]cards.Card{c}, h[p:]...)...)
		g.Last.Queen = c.Rank() == cards.Queen
	}
	if g.Mode == cards.Tablet && seat == 1 {
		cards.Shuffle(g.Hands[1], g.rnd) // the tablet mixes its fan after its draw
	}
	g.Turn = other
	g.Moves++
	g.settle()
}

// Think: the tablet's draw, at a random place of the person's fan.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != cards.Tablet || g.Over || g.Turn != 1 {
		return nil
	}
	at := g.rnd.IntN(len(g.Hands[0]))
	return cards.TabletMove(&g.Match, func() {
		if at < len(g.Hands[0]) {
			g.take(1, at)
		}
	})
}
