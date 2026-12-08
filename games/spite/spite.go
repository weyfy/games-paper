// Package spite is Spite and malice for two, with two plain packs of 52 shuffled together: each player has a
// stock of 20 cards with only its top card open, a hidden hand of five, and four side piles that are open. Four
// build piles in the middle are shared; each starts with an ace and goes up to the queen. Kings are wild. Who
// first plays the last card of the own stock wins.
//
// A turn: the hand is filled up to five from the draw pile. Then the player lays cards on the builds from the
// hand, the stock's top or a side pile's top, as many as fit; a hand played empty is filled again at once. The
// turn ends when the player lays one hand card on one of the own side piles. A full build (ace to queen) goes
// aside and is shuffled into the draw pile when that runs out.
//
// Against the tablet or linked through the game room, which deals. Not on one tablet: the hands are secret.
package spite

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "spite", Title: "Spite and malice",
		Blurb: "Empty your stock first; kings are wild. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

// Outcome tells the room whether the game is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return cards.Outcome(g.ViewFor(0)) }

const (
	levels    = 3
	packs     = 2
	all       = packs * cards.Size // 104 cards
	stockSize = 20
	handSize  = 5
	nSides    = 4
	nBuilds   = 4
	full      = cards.Queen // a build is full at the queen: 12 cards
	maxTurns  = 400         // then the game ends: the smaller stock wins
)

type state struct {
	cards.Match
	Stocks [2][]cards.Card         `json:"stocks"` // the last card is the open top
	Hands  [2][]cards.Card         `json:"hands"`
	Sides  [2][nSides][]cards.Card `json:"sides"`  // the last card of a pile is its top; all are open
	Builds [nBuilds][]cards.Card   `json:"builds"` // card i stands for rank i+1 (a king stands for any)
	Draw   []cards.Card            `json:"draw"`   // the last card is drawn next
	Spent  []cards.Card            `json:"spent"`  // full builds, shuffled into Draw when it runs out
	Turn   int                     `json:"turn"`
	First  int                     `json:"first"`  // who began this game
	Turns  int                     `json:"turns"`  // turns played in this game
	Passes int                     `json:"passes"` // turns in a row in which no card moved
	Now    turnLog                 `json:"now"`    // what the player on turn did so far
	Prev   turnLog                 `json:"prev"`   // the turn before
	Over   bool                    `json:"over"`
	Winner int                     `json:"winner"` // -1: no winner (yet, or a draw)
	rnd    *rand.Rand
}

// turnLog counts what one turn did: cards to the middle, of them from the stock, and the side pile it ended on.
type turnLog struct {
	Seat   int `json:"seat"`
	Builds int `json:"builds"`
	Stock  int `json:"stock"`
	Side   int `json:"side"`   // -1: not yet, or the turn passed
	LastTo int `json:"lastTo"` // the build of the last card laid in the middle, -1 none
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
	g.start(0)
	return g, nil
}

// deck: two packs.
func deck() []cards.Card { return append(cards.Deck52(), cards.Deck52()...) }

// start deals a game: 20 to each stock, the rest is the draw pile; first begins.
func (g *state) start(first int) {
	d := deck()
	cards.Shuffle(d, g.rnd)
	g.First = first
	g.Stocks = [2][]cards.Card{append([]cards.Card{}, d[:stockSize]...), append([]cards.Card{}, d[stockSize:2*stockSize]...)}
	g.Draw = append([]cards.Card{}, d[2*stockSize:]...)
	g.Hands = [2][]cards.Card{{}, {}}
	for s := range 2 {
		for i := range nSides {
			g.Sides[s][i] = []cards.Card{}
		}
	}
	for b := range nBuilds {
		g.Builds[b] = []cards.Card{}
	}
	g.Spent = []cards.Card{}
	g.Turns, g.Passes, g.Moves, g.Over, g.Winner = 0, 0, 0, false, -1
	g.Prev = turnLog{Seat: -1, Side: -1, LastTo: -1}
	g.Hands[1-first] = g.draw(handSize) // the second player's hand is dealt now, as at a table
	g.begin(first)
}

// draw takes up to n cards from the draw pile; when it runs out, the full builds set aside are shuffled in.
func (g *state) draw(n int) []cards.Card {
	out := []cards.Card{}
	for len(out) < n {
		if len(g.Draw) == 0 {
			if len(g.Spent) == 0 {
				break
			}
			g.Draw, g.Spent = g.Spent, []cards.Card{}
			cards.Shuffle(g.Draw, g.rnd)
		}
		out = append(out, g.Draw[len(g.Draw)-1])
		g.Draw = g.Draw[:len(g.Draw)-1]
	}
	return out
}

// begin starts a seat's turn: the hand fills up to five. A player with no card in hand and nothing to play
// passes.
func (g *state) begin(s int) {
	g.Turn = s
	g.Now = turnLog{Seat: s, Side: -1, LastTo: -1}
	g.Hands[s] = append(g.Hands[s], g.draw(handSize-len(g.Hands[s]))...)
	if len(g.Hands[s]) == 0 && !g.canPlay(s) {
		g.end(s)
	}
}

// end closes a turn and starts the other's. Two turns in a row in which no card moved, or the turn limit, end
// the game: the smaller stock wins.
func (g *state) end(s int) {
	if g.Now.Builds == 0 && g.Now.Side < 0 {
		g.Passes++
	} else {
		g.Passes = 0
	}
	g.Prev, g.Turns = g.Now, g.Turns+1
	if g.Passes >= 2 || g.Turns >= maxTurns {
		a, b := len(g.Stocks[0]), len(g.Stocks[1])
		switch {
		case a < b:
			g.finish(0)
		case b < a:
			g.finish(1)
		default:
			g.finish(-1)
		}
		return
	}
	g.begin(1 - s)
}

func (g *state) finish(w int) {
	g.Over, g.Winner = true, w
	if w >= 0 {
		g.Wins[w] = min(g.Wins[w]+1, cards.MaxWins)
	}
}

// need is the rank a build takes next: 1 (an ace) on an empty build, up to 12 (a queen).
func (g *state) need(b int) int { return len(g.Builds[b]) + 1 }

// fits: card c may go on a build that needs rank need. A king is wild.
func fits(c cards.Card, need int) bool {
	return need <= full && (c.Rank() == need || c.Rank() == cards.King)
}

// canPlay: the seat can lay a card on a build from its hand, its stock or a side pile.
func (g *state) canPlay(s int) bool {
	var src []cards.Card
	src = append(src, g.Hands[s]...)
	if n := len(g.Stocks[s]); n > 0 {
		src = append(src, g.Stocks[s][n-1])
	}
	for _, p := range g.Sides[s] {
		if len(p) > 0 {
			src = append(src, p[len(p)-1])
		}
	}
	for _, c := range src {
		for b := range nBuilds {
			if fits(c, g.need(b)) {
				return true
			}
		}
	}
	return false
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if err := g.valid(); err != nil {
		return nil, err
	}
	g.rnd = cards.Reseed()
	return g, nil
}

// countCards tests that the piles hold each face of the two packs exactly twice.
func countCards(piles ...[]cards.Card) error {
	var n [cards.Size]int
	total := 0
	for _, p := range piles {
		if len(p) > all {
			return errors.New("too many cards")
		}
		for _, c := range p {
			if !c.Valid() {
				return errors.New("a card that is not in this deck")
			}
			n[c]++
			total++
			if n[c] > packs {
				return errors.New("a card is in too many places")
			}
		}
	}
	if total != all {
		return errors.New("cards are missing")
	}
	return nil
}

// valid tests a loaded game: every card of the two packs twice, the size of each pile, each build in order.
func (g *state) valid() error {
	piles := [][]cards.Card{g.Stocks[0], g.Stocks[1], g.Hands[0], g.Hands[1], g.Draw, g.Spent}
	for s := range 2 {
		for i := range nSides {
			piles = append(piles, g.Sides[s][i])
		}
	}
	for b := range nBuilds {
		piles = append(piles, g.Builds[b])
	}
	if err := countCards(piles...); err != nil {
		return err
	}
	bad := g.Turn < 0 || g.Turn > 1 || g.First < 0 || g.First > 1 || g.Winner < -1 || g.Winner > 1 || !g.Over && g.Winner != -1 ||
		g.Turns < 0 || g.Turns > maxTurns || g.Passes < 0 || g.Passes > 2 || len(g.Spent)%full != 0
	for s := range 2 {
		bad = bad || len(g.Stocks[s]) > stockSize || len(g.Hands[s]) > handSize ||
			len(g.Stocks[s]) == 0 && (!g.Over || g.Winner != s)
	}
	for b := range nBuilds {
		bad = bad || len(g.Builds[b]) >= full
		for i, c := range g.Builds[b] {
			bad = bad || !fits(c, i+1)
		}
	}
	for _, l := range []turnLog{g.Now, g.Prev} {
		bad = bad || l.Seat < -1 || l.Seat > 1 || l.Builds < 0 || l.Builds > all || l.Stock < 0 || l.Stock > l.Builds ||
			l.Side < -1 || l.Side >= nSides || l.LastTo < -1 || l.LastTo >= nBuilds
	}
	bad = bad || g.Now.Seat != g.Turn
	if !g.Over {
		bad = bad || g.Passes > 1 || g.Turns >= maxTurns || g.Now.Side >= 0
	} else { // the end: a stock played out, or no card moved for two turns or the turn limit, and the smaller stock
		ended, n := g.Passes >= 2 || g.Turns >= maxTurns, [2]int{len(g.Stocks[0]), len(g.Stocks[1])}
		if g.Winner < 0 {
			bad = bad || !ended || n[0] != n[1]
		} else {
			bad = bad || n[g.Winner] != 0 && !(ended && n[g.Winner] < n[1-g.Winner])
		}
	}
	if bad {
		return kit.Errorf("bad save")
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// action names one thing: a card from the hand, the stock's top or a side pile's top goes to a build (to), or a
// hand card goes on a side pile (discard), or Again.
type action struct {
	Hand    *cards.Card `json:"hand"`
	Stock   bool        `json:"stock"`
	Side    *int        `json:"side"`
	To      *int        `json:"to"`
	Discard *int        `json:"discard"`
	Again   bool        `json:"again"`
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
	if a.Again {
		if a.Hand != nil || a.Stock || a.Side != nil || a.To != nil || a.Discard != nil {
			return kit.Errorf("unknown action")
		}
		if !g.Over {
			return kit.Errorf("the game is not over")
		}
		if g.WantAgain(seat) {
			g.start(1 - g.First) // the other player than last game's first begins
		}
		return nil
	}
	if g.Over {
		return kit.Errorf("the game is over")
	}
	if err := g.do(seat, a); err != nil {
		return err
	}
	g.Moves++
	return nil
}

// do checks and makes a move of the seat on turn; the tablet's moves go through it too.
func (g *state) do(seat int, a action) error {
	if !cards.One(a.Hand != nil, a.Stock, a.Side != nil) || !cards.One(a.To != nil, a.Discard != nil) {
		return kit.Errorf("unknown action")
	}
	if g.Turn != seat {
		return kit.Errorf("wait for your turn")
	}
	if a.Discard != nil {
		if a.Hand == nil {
			return kit.Errorf("only a hand card goes on a side pile")
		}
		if *a.Discard < 0 || *a.Discard >= nSides {
			return kit.Errorf("no such side pile")
		}
		if !cards.Has(g.Hands[seat], *a.Hand) {
			return kit.Errorf("not in your hand")
		}
		cards.Remove(&g.Hands[seat], *a.Hand)
		g.Sides[seat][*a.Discard] = append(g.Sides[seat][*a.Discard], *a.Hand)
		g.Now.Side = *a.Discard
		g.end(seat)
		return nil
	}
	b := *a.To
	if b < 0 || b >= nBuilds {
		return kit.Errorf("no such pile in the middle")
	}
	var c cards.Card
	switch {
	case a.Hand != nil:
		if !cards.Has(g.Hands[seat], *a.Hand) {
			return kit.Errorf("not in your hand")
		}
		c = *a.Hand
	case a.Stock:
		c = g.Stocks[seat][len(g.Stocks[seat])-1] // a stock is never empty while the game runs
	default:
		i := *a.Side
		if i < 0 || i >= nSides || len(g.Sides[seat][i]) == 0 {
			return kit.Errorf("that side pile is empty")
		}
		p := g.Sides[seat][i]
		c = p[len(p)-1]
	}
	if !fits(c, g.need(b)) {
		return kit.Errorf("that card does not fit there")
	}
	switch {
	case a.Hand != nil:
		cards.Remove(&g.Hands[seat], c)
	case a.Stock:
		g.Stocks[seat] = g.Stocks[seat][:len(g.Stocks[seat])-1]
		g.Now.Stock++
	default:
		g.Sides[seat][*a.Side] = g.Sides[seat][*a.Side][:len(g.Sides[seat][*a.Side])-1]
	}
	g.Builds[b] = append(g.Builds[b], c)
	g.Now.Builds++
	g.Now.LastTo = b
	if len(g.Builds[b]) == full {
		g.Spent = append(g.Spent, g.Builds[b]...)
		g.Builds[b] = []cards.Card{}
	}
	if len(g.Stocks[seat]) == 0 {
		g.Prev = g.Now
		g.finish(seat)
		return nil
	}
	if len(g.Hands[seat]) == 0 {
		g.Hands[seat] = g.draw(handSize)
		if len(g.Hands[seat]) == 0 && !g.canPlay(seat) {
			g.end(seat)
		}
	}
	return nil
}

// Think: the tablet's next move, from what its own seat sees.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != cards.Tablet || g.Over || g.Turn != 1 {
		return nil
	}
	a := choose(g.ViewFor(1).(view), g.Level, g.rnd, nil)
	return cards.TabletMove(&g.Match, func() {
		if g.do(1, a) == nil {
			g.Moves++
		}
	})
}
