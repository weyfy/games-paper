package sixtysix

import (
	"encoding/json"
	"errors"
	"strconv"

	"gamespaper/kit/cards"
)

// view is what one seat sees: its own hand, the open table (trump card, the led card, the last trick), counts
// and the points. Every card that was played lay face up, so the points of both players are open too.
type view struct {
	cards.Common
	Trump        int          `json:"trump"`
	TrumpCard    []cards.Card `json:"trumpCard"` // the card under the stock, while it lies face up: 0 or 1
	Closed       bool         `json:"closed"`
	ClosedByMe   bool         `json:"closedByMe"`
	Strict       bool         `json:"strict"`    // follow suit, beat the card, or trump
	Table        []cards.Card `json:"table"`     // the led card of the open trick: 0 or 1
	LastTrick    []cards.Card `json:"lastTrick"` // the last finished trick, led card first: 0 or 2
	LastMine     bool         `json:"lastMine"`  // I won it
	Playable     []int        `json:"playable"`  // places in Hand that may be played now
	Marry        []int        `json:"marry"`     // places in Hand that may open a marriage now
	CanExchange  bool         `json:"canExchange"`
	CanClose     bool         `json:"canClose"`
	Points       int          `json:"points"`
	TheirPoints  int          `json:"theirPoints"`
	Waiting      int          `json:"waiting"` // marriage points that count with the first trick
	TheirWaiting int          `json:"theirWaiting"`
	Tricks       int          `json:"tricks"`
	TheirTricks  int          `json:"theirTricks"`
	Game         int          `json:"game"` // game points the winner made this deal
	Goal         int          `json:"goal"`
	MatchOver    bool         `json:"matchOver"`
	Why          string       `json:"why"`
	Mine         string       `json:"mine"`
	Theirs       string       `json:"theirs"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	other := 1 - seat
	hand := cards.Sorted(g.Hands[seat], value)
	v := view{
		Common: g.Common(seat, g.Over, g.Winner, g.Turn == seat, hand, len(g.Hands[other]), len(g.Stock)),
		Trump:  g.Trump, TrumpCard: []cards.Card{}, Closed: g.Closed >= 0, ClosedByMe: g.Closed == seat,
		Strict: g.strict(), Table: append([]cards.Card{}, g.Table...), LastTrick: append([]cards.Card{}, g.LastT...),
		LastMine: g.LastW == seat, Playable: []int{}, Marry: []int{},
		Points: g.Points[seat], TheirPoints: g.Points[other], Waiting: g.Waiting[seat], TheirWaiting: g.Waiting[other],
		Tricks: g.Tricks[seat], TheirTricks: g.Tricks[other], Game: g.Game, Goal: goal,
		MatchOver: g.Over && (g.Wins[0] >= goal || g.Wins[1] >= goal), Why: g.Why,
		Mine: g.Last[seat], Theirs: g.Last[other],
	}
	if g.TrumpUp {
		v.TrumpCard = []cards.Card{g.TrumpC}
	}
	if v.MyTurn {
		legal := g.legal(seat)
		for i, c := range hand {
			if cards.Has(legal, c) {
				v.Playable = append(v.Playable, i)
			}
			if g.marriage(seat, c) {
				v.Marry = append(v.Marry, i)
			}
		}
		v.CanExchange, v.CanClose = g.canExchange(seat), g.canClose(seat)
	}
	if g.Over {
		v.Shown = cards.Sorted(g.Hands[other], value) // the end: hands are shown
	}
	v.Status = g.status(seat, v)
	return v
}

func (g *state) status(seat int, v view) string {
	they, has := g.TheyName(), " have "
	if g.Mode == cards.Tablet {
		has = " has "
	}
	if g.Over {
		pts := strconv.Itoa(g.Game) + " game point"
		if g.Game > 1 {
			pts += "s"
		}
		if g.Winner == seat {
			return "You win the deal: " + pts + "."
		}
		if g.Mode == cards.Tablet {
			return they + " wins the deal: " + pts + "."
		}
		return they + " win the deal: " + pts + "."
	}
	if !v.MyTurn {
		if len(g.Table) == 1 && g.Lead == seat {
			return they + has + "to answer your card."
		}
		return they + has + "the lead."
	}
	switch {
	case len(g.Table) == 1 && v.Strict:
		return "Answer: follow suit and beat it if you can, else trump."
	case len(g.Table) == 1:
		return "Answer with any card."
	case len(v.Marry) > 0:
		return "Your lead. A king or queen with its partner can show a marriage."
	}
	return "Your lead: play any card."
}

// CheckView tests a view that a game room sent, before the screen gets it: strict shape, bounded counts.
func CheckView(b json.RawMessage) error {
	var v view
	if err := cards.DecodeView(b, &v); err != nil {
		return err
	}
	if err := v.CheckCommon(levels); err != nil {
		return err
	}
	if len(v.Hand) > handOf || v.TheirCount > handOf || v.StockCount > 24 || len(v.Shown) > handOf ||
		v.Trump < 0 || v.Trump > 3 || len(v.TrumpCard) > 1 || len(v.Table) > 1 ||
		(len(v.LastTrick) != 0 && len(v.LastTrick) != 2) || v.Game < 0 || v.Game > 3 || v.Goal != goal {
		return errors.New("bad view")
	}
	for _, n := range []int{v.Points, v.TheirPoints, v.Waiting, v.TheirWaiting} {
		if n < 0 || n > 300 {
			return errors.New("bad view")
		}
	}
	if v.Tricks < 0 || v.Tricks > 12 || v.TheirTricks < 0 || v.TheirTricks > 12 {
		return errors.New("bad view")
	}
	for _, l := range [][]cards.Card{v.TrumpCard, v.Table, v.LastTrick} {
		if err := cards.CheckList(l, 2); err != nil {
			return err
		}
	}
	if err := cards.CheckIndexes(v.Playable, len(v.Hand)); err != nil {
		return err
	}
	if err := cards.CheckIndexes(v.Marry, len(v.Hand)); err != nil {
		return err
	}
	for _, s := range []string{v.Why, v.Mine, v.Theirs} {
		if err := cards.CheckText(s); err != nil {
			return err
		}
	}
	return nil
}
