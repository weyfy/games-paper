// Package cribbage is Cribbage for two, to 121: six cards each, two of each hand go to the dealer's crib, a
// starter is cut, the play to 31 scores as the cards go down, then the show counts each hand and the crib.
// The score runs on a peg board: each player has a front and a back peg. Against the tablet or linked through
// the game room, which deals. Not on one tablet: the hands are secret.
//
// A view holds the own hand, the count of the other's unplayed cards, the cards played, the starter once cut,
// and at the show the hands and the crib, which are open then.
package cribbage

import (
	"context"
	"encoding/json"
	"math/rand/v2"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "cribbage", Title: "Cribbage",
		Blurb: "Fifteens, pairs and runs to 121. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

// Outcome tells the room whether the game is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return cards.Outcome(g.ViewFor(0)) }

const (
	levels = 3
	goal   = 121
	dealt  = 6
	kept   = 4
)

// The steps of a deal.
const (
	stepCrib = "crib" // each player gives two cards to the crib
	stepPlay = "play" // the play to 31
	stepShow = "show" // the hands and the crib are counted; each player taps Next
)

type state struct {
	cards.Match
	Points  [2]int          `json:"points"` // the front pegs, 0 to 121
	Back    [2]int          `json:"back"`   // the back pegs: where each front peg stood before its last move
	Dealer  int             `json:"dealer"`
	Step    string          `json:"step"`
	Hands   [2][]cards.Card `json:"hands"`  // the cards not played yet
	Played  [2][]cards.Card `json:"played"` // the cards each played in this deal
	Crib    []cards.Card    `json:"crib"`
	Stock   []cards.Card    `json:"stock"`
	Cut     bool            `json:"cut"`
	Starter cards.Card      `json:"starter"`
	Pile    []cards.Card    `json:"pile"` // the cards of the play since the count was last 0
	Count   int             `json:"count"`
	Turn    int             `json:"turn"`
	Said    said            `json:"said"`  // the last points in the play
	Shows   []show          `json:"shows"` // the counts of the show
	Ready   [2]bool         `json:"ready"`
	Over    bool            `json:"over"`
	Winner  int             `json:"winner"`
	rnd     *rand.Rand
}

// said: who scored what with the last card or turn of the play.
type said struct {
	Seat  int    `json:"seat"` // -1 none
	Parts []part `json:"parts"`
	Go    bool   `json:"go"` // the other could not play: the player went on
}

// show: one count of the show, in its order: the non-dealer's hand, the dealer's hand, the crib.
type show struct {
	Seat   int          `json:"seat"`
	Crib   bool         `json:"crib"`
	Cards  []cards.Card `json:"cards"`
	Parts  []part       `json:"parts"`
	Scored bool         `json:"scored"` // false: the game was over before this count
}

type options struct {
	cards.Options
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{cards.Defaults()}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}, Dealer: 1}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	g.rnd = g.Rand(rnd)
	g.start()
	return g, nil
}

// start begins a game: both pegs at the start; the deal goes to the other player than last game's first.
func (g *state) start() {
	g.Points, g.Back, g.Over, g.Winner = [2]int{}, [2]int{}, false, -1
	g.deal()
}

// deal: six cards each; the tablet gives its two to the crib at once.
func (g *state) deal() {
	d := cards.Deck52()
	cards.Shuffle(d, g.rnd)
	g.Hands = [2][]cards.Card{sortHand(d[0:dealt:dealt]), sortHand(d[dealt : 2*dealt : 2*dealt])}
	g.Stock = append([]cards.Card{}, d[2*dealt:]...)
	g.Played = [2][]cards.Card{{}, {}}
	g.Crib, g.Pile, g.Shows = []cards.Card{}, []cards.Card{}, []show{}
	g.Cut, g.Starter, g.Count = false, 0, 0
	g.Step, g.Turn, g.Ready, g.Moves = stepCrib, 1-g.Dealer, [2]bool{}, 0
	g.Said = said{Seat: -1, Parts: []part{}}
	if g.Mode == cards.Tablet {
		c := chooseCrib(g.Hands[1], g.Dealer == 1, g.Level, g.rnd, nil)
		g.give(1, c[:])
	}
}

// sortHand: by rank, then suit; the order of the screen.
func sortHand(cs []cards.Card) []cards.Card {
	return cards.Sorted(cs, nil)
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

// valid tests a loaded game: every card once, the sizes of each step, the count, the pegs.
func (g *state) valid() error {
	piles := [][]cards.Card{g.Hands[0], g.Hands[1], g.Played[0], g.Played[1], g.Crib, g.Stock}
	if g.Cut {
		piles = append(piles, []cards.Card{g.Starter})
	}
	if err := cards.Check(cards.Deck52(), true, piles...); err != nil {
		return err
	}
	bad := g.Dealer < 0 || g.Dealer > 1 || g.Turn < 0 || g.Turn > 1 || g.Winner < -1 || g.Winner > 1 ||
		g.Over != (g.Winner >= 0) || g.Count < 0 || g.Count > 31 || len(g.Pile) > 13 || len(g.Shows) > 3 ||
		g.Said.Seat < -1 || g.Said.Seat > 1 || len(g.Said.Parts) > 6 || !g.Cut && g.Starter != 0
	for s := range 2 {
		bad = bad || g.Points[s] < 0 || g.Points[s] > goal || g.Back[s] < 0 || g.Back[s] > g.Points[s] ||
			len(g.Hands[s])+len(g.Played[s]) > dealt || g.Over && g.Points[s] == goal && g.Winner != s
	}
	bad = bad || g.Over && g.Points[g.Winner] != goal || !g.Over && (g.Points[0] == goal || g.Points[1] == goal)
	gave := func(s int) bool { return len(g.Hands[s])+len(g.Played[s]) == kept }
	switch g.Step {
	case stepCrib:
		bad = bad || g.Cut || len(g.Pile) > 0 || g.Count != 0 || len(g.Played[0])+len(g.Played[1]) > 0 || len(g.Shows) > 0
		for s := range 2 {
			bad = bad || len(g.Hands[s]) != dealt && len(g.Hands[s]) != kept
		}
		n := 0
		for s := range 2 {
			if gave(s) {
				n += 2
			}
		}
		bad = bad || len(g.Crib) != n || !g.Over && n == 4
	case stepPlay, stepShow:
		bad = bad || !g.Cut || len(g.Crib) != kept || !gave(0) || !gave(1)
		sum := 0
		for i, c := range g.Pile {
			sum += value(c)
			bad = bad || !cards.Has(g.Played[0], c) && !cards.Has(g.Played[1], c) || cards.Index(g.Pile, c) != i
		}
		bad = bad || sum != g.Count
		for s := range 2 { // the pile holds the last cards each played, in their order
			var mine []cards.Card
			for _, c := range g.Pile {
				if cards.Has(g.Played[s], c) {
					mine = append(mine, c)
				}
			}
			p := g.Played[s]
			for i, c := range mine {
				bad = bad || p[len(p)-len(mine)+i] != c
			}
		}
		if g.Step == stepShow {
			bad = bad || len(g.Hands[0])+len(g.Hands[1]) > 0 || len(g.Shows) != 3 || len(g.Pile) > 0
		} else {
			bad = bad || len(g.Shows) > 0 || !g.Over && !g.canPlay(g.Turn)
		}
	default:
		bad = true
	}
	for _, sh := range g.Shows {
		bad = bad || sh.Seat < 0 || sh.Seat > 1 || len(sh.Cards) != kept || len(sh.Parts) > 12
		if err := cards.CheckList(sh.Cards, kept); err != nil {
			return err
		}
		for _, p := range sh.Parts {
			bad = bad || len(p.Name) > 40 || p.Points < 0 || p.Points > 29
		}
	}
	for _, p := range g.Said.Parts {
		bad = bad || len(p.Name) > 40 || p.Points < 0 || p.Points > 12
	}
	if bad {
		return kit.Errorf("bad save")
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type action struct {
	Crib  []cards.Card `json:"crib"`
	Play  *cards.Card  `json:"play"`
	Next  bool         `json:"next"`
	Again bool         `json:"again"`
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
	if !cards.One(a.Crib != nil, a.Play != nil, a.Next, a.Again) {
		return kit.Errorf("unknown action")
	}
	if a.Again {
		if !g.Over {
			return kit.Errorf("the game is not over")
		}
		if g.WantAgain(seat) {
			g.Dealer = 1 - g.Dealer
			g.start()
		}
		return nil
	}
	if g.Over {
		return kit.Errorf("the game is over")
	}
	switch {
	case a.Crib != nil:
		if g.Step != stepCrib {
			return kit.Errorf("the crib is laid")
		}
		if len(g.Hands[seat]) != dealt {
			return kit.Errorf("you gave your cards")
		}
		if len(a.Crib) != 2 || a.Crib[0] == a.Crib[1] || !cards.Has(g.Hands[seat], a.Crib[0]) || !cards.Has(g.Hands[seat], a.Crib[1]) {
			return kit.Errorf("give two of your cards")
		}
		g.give(seat, a.Crib)
	case a.Play != nil:
		if g.Step != stepPlay {
			return kit.Errorf("not in the play")
		}
		if g.Turn != seat {
			return kit.Errorf("wait for your turn")
		}
		if !cards.Has(g.Hands[seat], *a.Play) {
			return kit.Errorf("not in your hand")
		}
		if g.Count+value(*a.Play) > 31 {
			return kit.Errorf("that goes over 31")
		}
		g.play(seat, *a.Play)
	default:
		if g.Step != stepShow {
			return kit.Errorf("not at the show")
		}
		g.Ready[seat] = true
		if g.Mode == cards.Tablet || g.Ready[1-seat] {
			g.Dealer = 1 - g.Dealer
			g.deal()
			return nil
		}
	}
	g.Moves++
	return nil
}

// give puts two cards of a hand into the crib. When both gave, the starter is cut; a jack gives the dealer 2.
func (g *state) give(seat int, cs []cards.Card) {
	cards.RemoveAll(&g.Hands[seat], cs)
	g.Crib = append(g.Crib, cs...)
	if len(g.Hands[0]) != kept || len(g.Hands[1]) != kept {
		return
	}
	i := g.rnd.IntN(len(g.Stock))
	g.Starter, g.Cut = g.Stock[i], true
	g.Stock = append(g.Stock[:i], g.Stock[i+1:]...)
	g.Step, g.Turn = stepPlay, 1-g.Dealer
	if g.Starter.Rank() == cards.Jack {
		g.Said = said{Seat: g.Dealer, Parts: []part{{"jack turned", 2}}}
		g.score(g.Dealer, 2)
	}
}

// canPlay: the seat holds a card that keeps the count at 31 or under.
func (g *state) canPlay(s int) bool {
	for _, c := range g.Hands[s] {
		if g.Count+value(c) <= 31 {
			return true
		}
	}
	return false
}

// play lays a card on the pile and scores it. Then the other plays if it can; else the same player goes on;
// if neither can, the last player scores the go (1), the count starts again at 0, and the other leads.
func (g *state) play(seat int, c cards.Card) {
	cards.Remove(&g.Hands[seat], c)
	g.Played[seat] = append(g.Played[seat], c)
	g.Pile = append(g.Pile, c)
	g.Count += value(c)
	ps := pegPoints(g.Pile, g.Count)
	other := 1 - seat
	g.Said = said{Seat: seat, Parts: ps}
	reset := g.Count == 31
	switch {
	case reset:
	case g.canPlay(other):
		g.Turn = other
	case g.canPlay(seat):
		g.Turn = seat
		g.Said.Go = len(g.Hands[other]) > 0
	case len(g.Hands[0])+len(g.Hands[1]) == 0:
		g.Said.Parts = append(g.Said.Parts, part{"last card", 1})
		reset = true
	default:
		g.Said.Parts = append(g.Said.Parts, part{"go", 1})
		reset = true
	}
	if g.score(seat, total(g.Said.Parts)) {
		return
	}
	if !reset {
		return
	}
	g.Pile, g.Count = []cards.Card{}, 0
	switch {
	case len(g.Hands[other]) > 0:
		g.Turn = other
	case len(g.Hands[seat]) > 0:
		g.Turn = seat
	default:
		g.showHands()
	}
}

// showHands counts the non-dealer's hand, the dealer's hand and the crib, in that order, each with the starter.
// The game ends at the count that reaches 121; the counts after it are shown but not scored.
func (g *state) showHands() {
	g.Step = stepShow
	nd := 1 - g.Dealer
	g.Shows = []show{
		{Seat: nd, Cards: sortHand(g.Played[nd])},
		{Seat: g.Dealer, Cards: sortHand(g.Played[g.Dealer])},
		{Seat: g.Dealer, Crib: true, Cards: sortHand(g.Crib)},
	}
	for i := range g.Shows {
		sh := &g.Shows[i]
		sh.Parts = countHand(sh.Cards, g.Starter, sh.Crib)
		if !g.Over {
			sh.Scored = true
			g.score(sh.Seat, total(sh.Parts))
		}
	}
}

// score moves a seat's pegs; true when the game is over.
func (g *state) score(s, n int) bool {
	if n <= 0 || g.Over {
		return g.Over
	}
	g.Back[s] = g.Points[s]
	g.Points[s] = min(g.Points[s]+n, goal)
	if g.Points[s] == goal {
		g.Over, g.Winner = true, s
		g.Wins[s] = min(g.Wins[s]+1, cards.MaxWins)
	}
	return g.Over
}

// Think: the tablet's card in the play. It knows its own hand, the cards played and the starter only.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != cards.Tablet || g.Over || g.Step != stepPlay || g.Turn != 1 {
		return nil
	}
	c := choosePlay(g.Hands[1], g.Pile, g.Count, g.seenBy(1), g.Level, g.rnd, nil)
	return cards.TabletMove(&g.Match, func() { g.play(1, c); g.Moves++ })
}

// seenBy: the open cards of a deal for a seat: its own hand, the cards played and the starter.
func (g *state) seenBy(s int) []cards.Card {
	out := append(append(append([]cards.Card{}, g.Hands[s]...), g.Played[0]...), g.Played[1]...)
	if g.Cut {
		out = append(out, g.Starter)
	}
	return out
}
