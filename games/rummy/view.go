package rummy

import (
	"encoding/json"
	"errors"
	"strings"

	"gamespaper/kit/cards"
)

// view is what one seat sees: its own hand, the top discard, the melds on the table, and counts. The discards
// under the top card stay squared and hidden; the other hand shows only once the deal is over.
type view struct {
	cards.Common
	Top         []cards.Card   `json:"top"` // the top discard: 0 or 1
	PileCount   int            `json:"pileCount"`
	Melds       [][]cards.Card `json:"melds"`
	MeldMine    []bool         `json:"meldMine"`
	Drew        bool           `json:"drew"`
	Took        []cards.Card   `json:"took"` // 0 or 1: the discard I took this turn
	Fits        []int          `json:"fits"` // per place in Hand: a meld it can be added to, or -1
	Deadwood    int            `json:"deadwood"`
	Turned      int            `json:"turned"`
	TurnsLeft   int            `json:"turnsLeft"`
	Points      int            `json:"points"` // what the winner scored this deal
	Target      int            `json:"target"`
	MatchOver   bool           `json:"matchOver"`
	Why         string         `json:"why"`
	Mine        string         `json:"mine"`
	Theirs      string         `json:"theirs"`
	TheirMelded bool           `json:"theirMelded"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	other := 1 - seat
	hand := cards.Sorted(g.Hands[seat], nil)
	v := view{
		Common: g.Common(seat, g.Over, g.Winner, g.Turn == seat, hand, len(g.Hands[other]), len(g.Stock)),
		Top:    []cards.Card{}, PileCount: len(g.Pile), Melds: [][]cards.Card{}, MeldMine: []bool{},
		Drew: g.Drew && g.Turn == seat, Took: []cards.Card{}, Fits: []int{}, Deadwood: worth(hand),
		Turned: g.Turned, TurnsLeft: maxTurns - g.Turned, Points: g.Points, Target: target,
		MatchOver: g.Over && (g.Wins[0] >= target || g.Wins[1] >= target), Why: g.Why,
		Mine: g.said(seat), Theirs: g.said(other),
	}
	if len(g.Pile) > 0 {
		v.Top = []cards.Card{g.Pile[len(g.Pile)-1]}
	}
	for i, m := range g.Melds {
		v.Melds = append(v.Melds, append([]cards.Card{}, m...))
		v.MeldMine = append(v.MeldMine, g.Owner[i] == seat)
		v.TheirMelded = v.TheirMelded || g.Owner[i] == other
	}
	if g.Turn == seat {
		v.Took = append(v.Took, g.Took...)
	}
	for _, c := range hand {
		v.Fits = append(v.Fits, g.fitAt(c))
	}
	if g.Over {
		v.Shown = cards.Sorted(g.Hands[other], nil) // the end: hands are shown
	}
	v.Status = g.status(seat, v)
	return v
}

// said is what seat did last. A discard is named only while it lies on top: once taken or covered, it is no
// longer open, also not at the end of the deal.
func (g *state) said(seat int) string {
	if len(g.Disc[seat]) == 1 && strings.HasPrefix(g.Last[seat], "discarded") && (len(g.Pile) == 0 || g.Pile[len(g.Pile)-1] != g.Disc[seat][0]) {
		return "discarded a card"
	}
	return g.Last[seat]
}

func (g *state) status(seat int, v view) string {
	they := g.TheyName()
	if g.Over {
		switch {
		case g.Winner < 0:
			return "Equal hands at the end: no points."
		case g.Winner == seat:
			return "You win the deal: " + plural(g.Points, "point", "points") + "."
		case g.Mode == cards.Tablet:
			return they + " wins the deal: " + plural(g.Points, "point", "points") + "."
		}
		return they + " win the deal: " + plural(g.Points, "point", "points") + "."
	}
	if !v.MyTurn {
		if g.Mode == cards.Tablet {
			return they + " is playing."
		}
		return they + " are playing."
	}
	if !v.Drew {
		return "Draw from the stock, or take the top discard."
	}
	return "Lay down sets and runs, add to melds, then discard one card."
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
	if len(v.Hand) > maxHand || v.TheirCount > maxHand || len(v.Shown) > maxHand || len(v.Top) > 1 ||
		len(v.Took) > 1 || v.PileCount < 0 || v.PileCount > cards.Size || len(v.Melds) > maxMelds ||
		len(v.MeldMine) != len(v.Melds) || len(v.Fits) != len(v.Hand) || v.Deadwood < 0 || v.Deadwood > 200 ||
		v.Turned < 0 || v.Turned > maxTurns || v.TurnsLeft < 0 || v.TurnsLeft > maxTurns ||
		v.Points < 0 || v.Points > 1000 || v.Target != target {
		return errors.New("bad view")
	}
	for _, l := range [][]cards.Card{v.Top, v.Took} {
		if err := cards.CheckList(l, 1); err != nil {
			return err
		}
	}
	piles := append([][]cards.Card{v.Hand, v.Shown, v.Top}, v.Melds...)
	if err := cards.Check(cards.Deck52(), false, piles...); err != nil {
		return err
	}
	for _, m := range v.Melds {
		if !isMeld(m) {
			return errors.New("bad meld")
		}
	}
	for _, f := range v.Fits {
		if f < -1 || f >= len(v.Melds) {
			return errors.New("bad view")
		}
	}
	for _, s := range []string{v.Why, v.Mine, v.Theirs} {
		if err := cards.CheckText(s); err != nil {
			return err
		}
	}
	return nil
}
