package gofish

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"

	"gamespaper/kit/cards"
)

// view is what one seat sees: its own hand, the cards that just came into it, both rows of books, what was
// said at the table, and counts. The other hand stays hidden; when all books are made, both hands are empty.
type view struct {
	cards.Common
	Fresh      []cards.Card `json:"fresh"` // cards of my hand that came in on the last move
	Asks       []int        `json:"asks"`  // the ranks I may ask for: the ranks I hold
	Books      []int        `json:"books"`
	TheirBooks []int        `json:"theirBooks"`
	Mine       string       `json:"mine"`
	Theirs     string       `json:"theirs"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	other := 1 - seat
	hand := byRank(g.Hands[seat])
	v := view{
		Common: g.Common(seat, g.Over, g.Winner, g.Turn == seat && !g.Over, hand, len(g.Hands[other]), len(g.Stock)),
		Fresh:  append([]cards.Card{}, g.Fresh[seat]...), Asks: []int{},
		Books: append([]int{}, g.Books[seat]...), TheirBooks: append([]int{}, g.Books[other]...),
		Mine: g.Last[seat], Theirs: g.Last[other],
	}
	for _, c := range hand {
		if !slices.Contains(v.Asks, c.Rank()) {
			v.Asks = append(v.Asks, c.Rank())
		}
	}
	v.Status = g.status(seat, v)
	return v
}

// byRank orders a hand for asking: by rank, so the cards of a rank sit together, then by suit.
func byRank(cs []cards.Card) []cards.Card {
	out := cards.Sorted(cs, nil)
	slices.SortStableFunc(out, func(a, b cards.Card) int { return a.Rank() - b.Rank() })
	return out
}

func (g *state) status(seat int, v view) string {
	they := g.TheyName()
	if g.Over {
		mine, theirs := len(g.Books[seat]), len(g.Books[1-seat])
		switch {
		case g.Winner == seat:
			return "You win, " + strconv.Itoa(mine) + " books to " + strconv.Itoa(theirs) + "."
		case g.Mode == cards.Tablet:
			return they + " wins, " + strconv.Itoa(theirs) + " books to " + strconv.Itoa(mine) + "."
		}
		return they + " win, " + strconv.Itoa(theirs) + " books to " + strconv.Itoa(mine) + "."
	}
	if !v.MyTurn {
		if g.Mode == cards.Tablet {
			return they + " is asking."
		}
		return they + " are asking."
	}
	return "Tap a card to ask for its rank."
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
	if len(v.Hand) > maxHand || v.TheirCount > maxHand || len(v.Shown) > 0 || len(v.Fresh) > 4 ||
		v.StockCount > cards.Size-2*handOf || len(v.Asks) > 13 || len(v.Books)+len(v.TheirBooks) > books {
		return errors.New("bad view")
	}
	if !ranks(v.Asks) || !ranks(append(slices.Clone(v.Books), v.TheirBooks...)) {
		return errors.New("bad view")
	}
	piles := [][]cards.Card{v.Hand}
	for _, r := range append(slices.Clone(v.Books), v.TheirBooks...) {
		piles = append(piles, cards.Deck(r))
	}
	if err := cards.Check(cards.Deck52(), false, piles...); err != nil {
		return err
	}
	for _, c := range v.Fresh {
		if !cards.Has(v.Hand, c) {
			return errors.New("bad view")
		}
	}
	for _, r := range v.Asks {
		if cards.CountRank(v.Hand, r) == 0 {
			return errors.New("bad view")
		}
	}
	for _, s := range []string{v.Mine, v.Theirs} {
		if err := cards.CheckText(s); err != nil {
			return err
		}
	}
	return nil
}
