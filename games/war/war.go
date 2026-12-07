// Package war is War for two: each player turns the top card of a face-down pile; the higher card takes both.
// Equal cards start a war: three cards face down and one face up each, until one is higher. The taken cards
// go to the taker's won pile; when a pile is used up, its won pile is shuffled and becomes the new pile.
// Pure luck, no choices: against the tablet, two on one tablet, or linked through the game room, which deals.
//
// No face is open until it is turned: a view holds the counts, whether the other has turned, and the cards
// turned face up in the last battle.
package war

import (
	"encoding/json"
	"math/rand/v2"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "war", Title: "War",
		Blurb: "High card takes all. Against the tablet, a friend or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTwo, kit.WayTablets}}
}

// Outcome tells the room whether the deal is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return cards.Outcome(g.ViewFor(0)) }

const (
	levels     = 1   // the tablet only turns cards: no levels
	maxBattles = 150 // the last stop: then the player with more cards wins
	down       = 3   // face-down cards in a war
)

type state struct {
	cards.Match
	Piles   [2][]cards.Card `json:"piles"`   // face down; the last card is the top
	Won     [2][]cards.Card `json:"won"`     // the taken cards, face down; shuffled into the pile when it is used up
	Turned  [2]bool         `json:"turned"`  // a seat has turned its card for the battle to come
	Battles int             `json:"battles"` // battles fought this game
	Over    bool            `json:"over"`
	Winner  int             `json:"winner"` // -1: a draw, or not over
	// The last battle, open on the table: the face-up cards of each side (the first card, then one per war),
	// how many each put face down, and who took them.
	Up    [2][]cards.Card `json:"up"`
	Down  [2]int          `json:"down"`
	Taker int             `json:"taker"`
	rnd   *rand.Rand
}

type options struct {
	cards.Options
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{cards.Options{Mode: cards.Tablet, Level: 1}}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}}
	if err := g.Check(levels, true); err != nil {
		return nil, err
	}
	g.rnd = g.Rand(rnd)
	g.deal()
	return g, nil
}

// deal shuffles a fresh deck and gives each player half, face down.
func (g *state) deal() {
	d := cards.Deck52()
	cards.Shuffle(d, g.rnd)
	g.Piles = [2][]cards.Card{d[:26:26], append([]cards.Card{}, d[26:]...)}
	g.Won = [2][]cards.Card{}
	g.Turned, g.Battles, g.Over, g.Winner, g.Moves = [2]bool{}, 0, false, -1, 0
	g.Up, g.Down, g.Taker = [2][]cards.Card{{}, {}}, [2]int{}, -1
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, true); err != nil {
		return nil, err
	}
	if err := cards.Check(cards.Deck52(), true, g.Piles[0], g.Piles[1], g.Won[0], g.Won[1]); err != nil {
		return nil, err
	}
	bad := g.Battles < 0 || g.Battles > maxBattles || g.Winner < -1 || g.Winner > 1 || !g.Over && g.Winner >= 0 ||
		g.Taker < -1 || g.Taker > 1 || g.Over && (g.Turned[0] || g.Turned[1]) ||
		!g.Over && (g.count(0) == 0 || g.count(1) == 0 || g.Battles >= maxBattles) ||
		g.Moves > 2*maxBattles // a battle takes at most two turns
	for s := range 2 {
		// The open cards of the last battle lie in a pile now; at most one per four cards of the deck.
		bad = bad || len(g.Up[s]) > 13 || g.Down[s] < 0 || g.Down[s] > cards.Size
		if err := cards.CheckList(g.Up[s], 13); err != nil {
			return nil, err
		}
	}
	if bad {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = cards.Reseed()
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type action struct {
	Turn  bool `json:"turn"`
	Side  int  `json:"side"` // two on one tablet: whose pile, 0 or 1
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
	if !cards.One(a.Turn, a.Again) || a.Side < 0 || a.Side > 1 || a.Side == 1 && g.Mode != cards.Same {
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
	side := seat
	if g.Mode == cards.Same {
		side = a.Side
	}
	if g.Turned[side] {
		return kit.Errorf("wait for the other player")
	}
	g.Turned[side] = true
	if g.Mode == cards.Tablet {
		g.Turned[1] = true // the tablet turns its card with yours
	}
	if g.Turned[0] && g.Turned[1] {
		g.battle()
	}
	g.Moves++
	return nil
}

// count: the cards a side holds, its pile and its won pile.
func (g *state) count(s int) int { return len(g.Piles[s]) + len(g.Won[s]) }

// take draws n cards of a side; when its pile is used up, the won pile is shuffled and becomes the new pile.
func (g *state) take(s, n int) []cards.Card {
	var out []cards.Card
	for range n {
		if len(g.Piles[s]) == 0 {
			if len(g.Won[s]) == 0 {
				break
			}
			cards.Shuffle(g.Won[s], g.rnd)
			g.Piles[s], g.Won[s] = g.Won[s], []cards.Card{}
		}
		out = append(out, cards.Draw(&g.Piles[s], 1)...)
	}
	return out
}

// battle: both turn their top card; equal cards make a war. The taker puts the cards on its won pile.
func (g *state) battle() {
	g.Turned = [2]bool{}
	g.Up, g.Down, g.Taker = [2][]cards.Card{{}, {}}, [2]int{}, -1
	var pot [2][]cards.Card // what each side put in
	for {
		for s := range 2 {
			if len(g.Up[s]) > 0 { // a war: up to three face down, keeping one to turn
				n := max(min(down, g.count(s)-1), 0)
				pot[s] = append(pot[s], g.take(s, n)...)
				g.Down[s] += n
			}
		}
		if g.count(0) == 0 || g.count(1) == 0 { // a player can not turn a card: the war is lost
			g.Taker = 0
			if g.count(0) == 0 {
				g.Taker = 1
			}
			if g.count(0) == 0 && g.count(1) == 0 {
				g.Taker = -1
			}
			break
		}
		var c [2]cards.Card
		for s := range 2 {
			c[s] = g.take(s, 1)[0]
			g.Up[s] = append(g.Up[s], c[s])
			pot[s] = append(pot[s], c[s])
		}
		if high(c[0]) != high(c[1]) {
			g.Taker = 0
			if high(c[1]) > high(c[0]) {
				g.Taker = 1
			}
			break
		}
	}
	g.Battles++
	if g.Taker < 0 { // both ran out in the same war: each takes back its own cards, and it is a draw
		for s := range 2 {
			g.Piles[s] = append(pot[s], g.Piles[s]...)
		}
		g.end(-1)
		return
	}
	g.Won[g.Taker] = append(g.Won[g.Taker], append(pot[0], pot[1]...)...)
	switch {
	case g.count(0) == 0:
		g.end(1)
	case g.count(1) == 0:
		g.end(0)
	case g.Battles >= maxBattles:
		w := -1
		if g.count(0) != g.count(1) {
			w = 0
			if g.count(1) > g.count(0) {
				w = 1
			}
		}
		g.end(w)
	}
}

func (g *state) end(w int) {
	g.Over, g.Winner = true, w
	if w >= 0 {
		g.Wins[w] = min(g.Wins[w]+1, cards.MaxWins)
	}
}

// high: the ace is the highest card.
func high(c cards.Card) int {
	if c.Rank() == cards.Ace {
		return 14
	}
	return c.Rank()
}
