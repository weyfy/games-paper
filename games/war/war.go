// Package war is War for two, with a hand of three: each player holds three cards and lays one face down for a
// battle; then both turn. The higher card takes both. Equal cards start a war: three cards of the pile face down
// each, then each lays another card of the hand. Taken cards leave play; the hand fills up again from the pile.
// When every card was played, the player who took more cards wins. Against the tablet (three levels), two on
// one tablet (each in turn, the other looks away), or linked through the game room, which deals.
//
// No face is open until it is turned: a view holds the own hand, counts, whether the other has chosen, and the
// cards turned face up in the last battle.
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
		Blurb: "Three cards in hand, one to play. Against the tablet, a friend or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTwo, kit.WayTablets}}
}

// Outcome tells the room whether the deal is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return cards.Outcome(g.ViewFor(0)) }

const (
	levels   = 3  // 1 plays any card, 2 saves its high cards for a war, 3 counts the cards that were shown
	handSize = 3  // cards in a hand
	down     = 3  // face-down cards in a war
	half     = 26 // cards of each player; every battle plays one card of each, so at most 26 battles
)

type state struct {
	cards.Match
	Piles  [2][]cards.Card `json:"piles"`  // face down; the last card is the top
	Hands  [2][]cards.Card `json:"hands"`  // up to three cards each
	Won    [2][]cards.Card `json:"won"`    // the taken cards: out of play, counted at the end
	Pot    [2][]cards.Card `json:"pot"`    // a war that waits for its next cards: what each side put in
	Chosen [2]int          `json:"chosen"` // the hand card a side laid face down for the battle to come, or -1
	Seen   []cards.Card    `json:"seen"`   // every card turned face up this game: what both players know
	War    bool            `json:"war"`    // equal cards: each lays another card of the hand
	// Battles fought this game; a war belongs to its battle.
	Battles int  `json:"battles"`
	Over    bool `json:"over"`
	Winner  int  `json:"winner"` // -1: a draw, or not over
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
	o := options{cards.Defaults()}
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

// deal shuffles a fresh deck and gives each player half, face down; each takes three cards into the hand.
func (g *state) deal() {
	d := cards.Deck52()
	cards.Shuffle(d, g.rnd)
	g.Piles = [2][]cards.Card{d[:half:half], append([]cards.Card{}, d[half:]...)}
	g.Hands, g.Won, g.Pot = [2][]cards.Card{{}, {}}, [2][]cards.Card{{}, {}}, [2][]cards.Card{{}, {}}
	g.Chosen, g.Seen, g.War = [2]int{-1, -1}, []cards.Card{}, false
	g.Battles, g.Over, g.Winner, g.Moves = 0, false, -1, 0
	g.Up, g.Down, g.Taker = [2][]cards.Card{{}, {}}, [2]int{}, -1
	g.fill()
}

// fill tops both hands up to three from the piles.
func (g *state) fill() {
	for s := range 2 {
		for len(g.Hands[s]) < handSize && len(g.Piles[s]) > 0 {
			g.Hands[s] = append(g.Hands[s], cards.Draw(&g.Piles[s], 1)...)
		}
	}
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err // a save of the old form (no hands) ends here too: the helper starts a new game
	}
	if err := g.Check(levels, true); err != nil {
		return nil, err
	}
	all := [][]cards.Card{}
	for s := range 2 {
		all = append(all, g.Piles[s], g.Hands[s], g.Won[s], g.Pot[s])
	}
	if err := cards.Check(cards.Deck52(), true, all...); err != nil {
		return nil, err
	}
	if err := cards.CheckList(g.Seen, cards.Size); err != nil {
		return nil, err
	}
	won := append(append(append(append([]cards.Card{}, g.Won[0]...), g.Won[1]...), g.Pot[0]...), g.Pot[1]...)
	for _, c := range g.Seen {
		if !cards.Has(won, c) { // a card that was turned face up lies in a won pile or waits in the war
			return nil, kit.Errorf("bad save")
		}
	}
	h0, h1, p0, p1 := len(g.Hands[0]), len(g.Hands[1]), len(g.Piles[0]), len(g.Piles[1])
	bad := h0 != h1 || p0 != p1 || h0 > handSize || !g.War && p0 > 0 && h0 < handSize ||
		g.Battles < 0 || g.Battles > half || g.Winner < -1 || g.Winner > 1 || !g.Over && g.Winner >= 0 ||
		g.Over && (h0 > 0 || p0 > 0 || g.War || len(g.Pot[0])+len(g.Pot[1]) > 0) || !g.Over && h0 == 0 ||
		g.War != (len(g.Pot[0]) > 0) || len(g.Pot[0]) != len(g.Pot[1]) ||
		g.Taker < -1 || g.Taker > 1 || g.War && g.Taker >= 0 ||
		g.Moves > 4*half // a battle takes at most two choices, a war two more
	for s := range 2 {
		bad = bad || g.Chosen[s] < -1 || g.Chosen[s] >= len(g.Hands[s]) || g.Over && g.Chosen[s] >= 0
		// The open cards of the last battle; at most one per four cards of the deck.
		bad = bad || g.Down[s] < 0 || g.Down[s] > cards.Size
		if err := cards.CheckList(g.Up[s], 13); err != nil {
			return nil, err
		}
	}
	// Against the tablet both choose in one step; two on one tablet choose in turn, player 1 first.
	bad = bad || g.Mode == cards.Tablet && g.Chosen != [2]int{-1, -1} || g.Mode == cards.Same && g.Chosen[1] >= 0
	if bad {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = cards.Reseed()
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type action struct {
	Turn  bool `json:"turn"`  // lay a card of the hand face down for the battle
	Card  int  `json:"card"`  // which card of the hand, from the left
	Side  int  `json:"side"`  // two on one tablet: whose hand, 0 or 1
	Again bool `json:"again"` // the next deal
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

// sameSide: two on one tablet, the player who chooses now (player 1 first).
func (g *state) sameSide() int {
	if g.Chosen[0] < 0 {
		return 0
	}
	return 1
}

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
		if side != g.sameSide() {
			return kit.Errorf("wait for the other player")
		}
	}
	if g.Chosen[side] >= 0 {
		return kit.Errorf("wait for the other player")
	}
	if a.Card < 0 || a.Card >= len(g.Hands[side]) {
		return kit.Errorf("no such card in your hand")
	}
	g.Chosen[side] = a.Card
	if g.Mode == cards.Tablet {
		g.Chosen[1] = g.choose(1) // the tablet lays its card with yours; it does not see yours
	}
	if g.Chosen[0] >= 0 && g.Chosen[1] >= 0 {
		g.battle()
	}
	g.Moves++
	return nil
}

// play takes the chosen card out of a side's hand.
func (g *state) play(s int) cards.Card {
	h := g.Hands[s]
	c := h[g.Chosen[s]]
	g.Hands[s] = append(append([]cards.Card{}, h[:g.Chosen[s]]...), h[g.Chosen[s]+1:]...)
	return c
}

// battle turns both chosen cards. The higher takes all the cards of the battle; equal cards start a war: three
// cards of each pile go face down, and both choose again. When both hands are empty in a war, each side takes
// back its own cards.
func (g *state) battle() {
	if !g.War {
		g.Up, g.Down, g.Taker = [2][]cards.Card{{}, {}}, [2]int{}, -1
	}
	var c [2]cards.Card
	for s := range 2 {
		c[s] = g.play(s)
		g.Up[s] = append(g.Up[s], c[s])
		g.Pot[s] = append(g.Pot[s], c[s])
		g.Seen = append(g.Seen, c[s])
	}
	g.Chosen = [2]int{-1, -1}
	if high(c[0]) == high(c[1]) {
		for s := range 2 {
			n := min(down, len(g.Piles[s]))
			g.Pot[s] = append(g.Pot[s], cards.Draw(&g.Piles[s], n)...)
			g.Down[s] += n
		}
		if len(g.Hands[0]) > 0 && len(g.Hands[1]) > 0 {
			g.War = true
			return
		}
		// No card left to break the tie: each side keeps its own cards.
		for s := range 2 {
			g.Won[s] = append(g.Won[s], g.Pot[s]...)
		}
	} else {
		g.Taker = 0
		if high(c[1]) > high(c[0]) {
			g.Taker = 1
		}
		g.Won[g.Taker] = append(g.Won[g.Taker], append(g.Pot[0], g.Pot[1]...)...)
	}
	g.Pot, g.War = [2][]cards.Card{{}, {}}, false
	g.Battles++
	g.fill()
	if len(g.Hands[0]) == 0 {
		w := -1
		if len(g.Won[0]) != len(g.Won[1]) {
			w = 0
			if len(g.Won[1]) > len(g.Won[0]) {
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
