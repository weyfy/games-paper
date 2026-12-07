// Package gofish is Go fish for two: ask the other player for a rank you hold. They hand over every card of
// it, and you ask again; if they have none, you fish one card from the stock. Four of a rank make a book.
// When all thirteen books are made, the one with more books wins.
//
// Against the tablet (three levels), or linked: the game room deals and gives each tablet only its own hand.
// What is said at the table is open: which rank was asked, how many cards went over, and the books.
package gofish

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strconv"
	"unicode/utf8"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "gofish", Title: "Go fish",
		Blurb: "Collect books of four. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

// Outcome tells the room whether the deal is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return cards.Outcome(g.ViewFor(0)) }

const (
	levels  = 3
	handOf  = 7  // cards dealt to each player
	maxHand = 39 // three of every rank: a fourth makes a book at once
	books   = 13
	maxMove = 1000
)

type state struct {
	cards.Match
	Hands  [2][]cards.Card `json:"hands"`
	Stock  []cards.Card    `json:"stock"` // the last card is the top
	Books  [2][]int        `json:"books"` // the ranks each seat has booked
	Turn   int             `json:"turn"`
	First  int             `json:"first"`
	Over   bool            `json:"over"`
	Winner int             `json:"winner"`
	Last   [2]string       `json:"last"`  // what each seat did last, in words said at the table
	Fresh  [2][]cards.Card `json:"fresh"` // the cards that came into each hand on its last turn: marked on its own screen
	// What the table heard, the tablet's memory: ranks a seat is known to hold (it asked for them), and ranks
	// it is known to lack (it said go fish, or gave them away). Each unseen draw ages out the oldest lack.
	Holds  [2][]int `json:"holds"`
	Denied [2][]int `json:"denied"`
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

// deal shuffles a fresh deck and deals seven cards each; first asks first.
func (g *state) deal(first int) {
	d := cards.Deck52()
	cards.Shuffle(d, g.rnd)
	g.Stock = d
	g.Hands = [2][]cards.Card{cards.Draw(&g.Stock, handOf), cards.Draw(&g.Stock, handOf)}
	g.Books = [2][]int{{}, {}}
	g.Turn, g.First, g.Over, g.Winner, g.Moves = first, first, false, -1, 0
	g.Last, g.Fresh = [2]string{}, [2][]cards.Card{{}, {}}
	g.Holds, g.Denied = [2][]int{{}, {}}, [2][]int{{}, {}}
	for s := range 2 { // a dealt book goes down at once
		g.book(s)
	}
	g.refill()
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	piles := [][]cards.Card{g.Hands[0], g.Hands[1], g.Stock}
	booked := []int{}
	for s := range 2 {
		booked = append(booked, g.Books[s]...)
	}
	for _, r := range booked {
		if r >= 1 && r <= 13 {
			piles = append(piles, cards.Deck(r))
		}
	}
	if len(booked) > books {
		return nil, kit.Errorf("bad save")
	}
	if err := cards.Check(cards.Deck52(), true, piles...); err != nil {
		return nil, err
	}
	bad := g.Turn < 0 || g.Turn > 1 || g.First < 0 || g.First > 1 || g.Winner < -1 || g.Winner > 1 ||
		g.Over != (len(booked) == books) || !g.Over && g.Winner >= 0 ||
		len(g.Last[0]) > cards.MaxText || len(g.Last[1]) > cards.MaxText || !utf8.ValidString(g.Last[0]+g.Last[1])
	for s := range 2 {
		bad = bad || len(g.Hands[s]) > maxHand || !ranks(g.Holds[s]) || !ranks(g.Denied[s]) || len(g.Fresh[s]) > 4
		for _, c := range g.Fresh[s] {
			bad = bad || !cards.Has(g.Hands[s], c)
		}
		for r := 1; r <= 13; r++ {
			bad = bad || cards.CountRank(g.Hands[s], r) > 3
		}
		for _, r := range g.Books[s] {
			bad = bad || r < 1 || r > 13
		}
	}
	if bad || g.Moves > maxMove || !g.Over && len(g.Hands[g.Turn]) == 0 {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = cards.Reseed()
	return g, nil
}

// ranks: a list of distinct ranks, as the tablet's memory holds them.
func ranks(rs []int) bool {
	if len(rs) > 13 {
		return false
	}
	for i, r := range rs {
		if r < 1 || r > 13 || slices.Contains(rs[i+1:], r) {
			return false
		}
	}
	return true
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type action struct {
	Ask   int  `json:"ask"` // a rank, 1 (ace) to 13 (king)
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
	if !cards.One(a.Ask != 0, a.Again) {
		return kit.Errorf("unknown action")
	}
	return g.do(seat, a)
}

func (g *state) do(seat int, a action) error {
	if a.Again {
		if !g.Over {
			return kit.Errorf("the game is not over")
		}
		if g.WantAgain(seat) {
			g.deal(1 - g.First)
		}
		return nil
	}
	if g.Over {
		return kit.Errorf("the game is over")
	}
	if g.Turn != seat {
		return kit.Errorf("wait for your turn")
	}
	if g.Moves >= maxMove {
		return kit.Errorf("this game is too long")
	}
	r := a.Ask
	if r < 1 || r > 13 || cards.CountRank(g.Hands[seat], r) == 0 {
		return kit.Errorf("ask only for a rank you hold")
	}
	other := 1 - seat
	g.Fresh[seat] = []cards.Card{} // the marks stay on the other screen until its own next ask
	g.Holds[seat] = with(g.Holds[seat], r)
	asked := "asked for " + plural(r)
	if n := cards.CountRank(g.Hands[other], r); n > 0 {
		for _, c := range slices.Clone(g.Hands[other]) {
			if c.Rank() == r {
				cards.Remove(&g.Hands[other], c)
				cards.Remove(&g.Fresh[other], c)
				g.Hands[seat] = append(g.Hands[seat], c)
				g.Fresh[seat] = append(g.Fresh[seat], c)
			}
		}
		g.Holds[other], g.Denied[other] = without(g.Holds[other], r), with(g.Denied[other], r) // they hold none now
		g.Last[seat] = asked + " and got " + count(n)
		g.Last[other] = "gave " + count(n)
	} else {
		g.Denied[other] = with(g.Denied[other], r)
		g.Last[other] = "said go fish"
		if len(g.Stock) == 0 {
			g.Last[seat] = asked + "; the stock is empty"
			g.Turn = other
		} else {
			c := cards.Draw(&g.Stock, 1)[0]
			g.Hands[seat] = append(g.Hands[seat], c)
			g.Fresh[seat] = []cards.Card{c}
			g.forget(seat)
			if c.Rank() == r {
				g.Last[seat] = asked + ", fished one and asks again"
			} else {
				g.Last[seat] = asked + " and went fishing"
				g.Turn = other
			}
		}
	}
	if b := g.book(seat); b > 0 {
		g.Last[seat] += "; booked the " + plural(b)
	}
	g.Moves++
	if len(g.Books[0])+len(g.Books[1]) == books {
		g.end()
		return nil
	}
	g.refill()
	return nil
}

// book lays down four of a rank from seat's hand, and returns the rank, or 0.
func (g *state) book(seat int) int {
	for r := 1; r <= 13; r++ {
		if cards.CountRank(g.Hands[seat], r) == 4 {
			for _, c := range cards.Deck(r) {
				cards.Remove(&g.Hands[seat], c)
				cards.Remove(&g.Fresh[seat], c)
			}
			g.Books[seat] = append(g.Books[seat], r)
			for s := range 2 {
				g.Holds[s], g.Denied[s] = without(g.Holds[s], r), without(g.Denied[s], r)
			}
			return r
		}
	}
	return 0
}

// refill: a player to move with an empty hand draws a card; with an empty stock too, the other player moves.
func (g *state) refill() {
	for range 2 {
		if len(g.Hands[g.Turn]) > 0 {
			return
		}
		if len(g.Stock) > 0 {
			c := cards.Draw(&g.Stock, 1)[0]
			g.Hands[g.Turn] = append(g.Hands[g.Turn], c)
			g.Fresh[g.Turn] = append(g.Fresh[g.Turn], c)
			g.forget(g.Turn)
			return
		}
		g.Turn = 1 - g.Turn
	}
}

func (g *state) end() {
	g.Over, g.Winner = true, 0
	if len(g.Books[1]) > len(g.Books[0]) {
		g.Winner = 1
	}
	g.Wins[g.Winner] = min(g.Wins[g.Winner]+1, cards.MaxWins)
}

func with(rs []int, r int) []int {
	if slices.Contains(rs, r) {
		return rs
	}
	return append(rs, r)
}

func without(rs []int, r int) []int {
	return slices.DeleteFunc(slices.Clone(rs), func(x int) bool { return x == r })
}

// plural is a rank in words, for many cards: "sevens", "sixes".
func plural(r int) string {
	if r == 6 {
		return "sixes"
	}
	return cards.RankName(r) + "s"
}

func count(n int) string {
	if n == 1 {
		return "one"
	}
	return strconv.Itoa(n)
}

// Think: the tablet's move, in a game against the tablet. A turn may be several asks.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != cards.Tablet || g.Over || g.Turn != 1 {
		return nil
	}
	a := g.choose(1, g.Level)
	return cards.TabletMove(&g.Match, func() { g.do(1, a) })
}

// forget: seat drew a card unseen, so the oldest rank it said go fish to may be back in its hand.
func (g *state) forget(seat int) {
	if len(g.Denied[seat]) > 0 {
		g.Denied[seat] = slices.Clone(g.Denied[seat][1:])
	}
}
