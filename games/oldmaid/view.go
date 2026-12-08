package oldmaid

import (
	"encoding/json"
	"errors"

	"gamespaper/kit/cards"
)

// view is what one seat sees: the own fan in its order, the number of cards in the other fan (backs only), the
// pairs both laid down, and the last draw. The face of the last card shows to the one who took it; to the one who
// gave it only when it went down as a pair (then it is open anyway).
type view struct {
	cards.Common
	MyPairs    []cards.Card `json:"myPairs"`
	TheirPairs []cards.Card `json:"theirPairs"`
	LastWho    int          `json:"lastWho"` // 0 no draw yet, 1 I took, 2 they took
	LastAt     int          `json:"lastAt"`  // the place it came from, -1 none
	LastCard   string       `json:"lastCard"`
	LastPair   bool         `json:"lastPair"`
	LastQueen  bool         `json:"lastQueen"`
	IHaveQueen bool         `json:"iHaveQueen"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	other := 1 - seat
	v := view{
		Common:  g.Common(seat, g.Over, g.Winner, g.Turn == seat, append([]cards.Card{}, g.Hands[seat]...), len(g.Hands[other]), 0),
		MyPairs: append([]cards.Card{}, g.Pairs[seat]...), TheirPairs: append([]cards.Card{}, g.Pairs[other]...),
		LastAt: -1,
	}
	for _, c := range g.Hands[seat] {
		v.IHaveQueen = v.IHaveQueen || c.Rank() == cards.Queen
	}
	if g.Last.Seat >= 0 {
		v.LastWho, v.LastAt, v.LastPair, v.LastQueen = 1, g.Last.At, g.Last.Pair, g.Last.Queen
		if g.Last.Seat != seat {
			v.LastWho = 2
		}
		if g.Last.Seat == seat || g.Last.Pair {
			v.LastCard = g.Last.Card.String()
		}
	}
	if g.Over {
		v.Shown = append([]cards.Card{}, g.Hands[other]...) // the old maid shows at the end
	}
	v.Status = g.status(seat, v)
	return v
}

func (g *state) status(seat int, v view) string {
	they := g.TheyName()
	if g.Over {
		switch {
		case g.Winner < 0:
			return "A draw: the queen went back and forth too long."
		case g.Winner == seat:
			return "You win! " + they + " kept the old maid."
		}
		return "The old maid stayed with you. Next time she goes!"
	}
	said := ""
	switch {
	case v.LastWho == 1 && v.LastPair:
		said = "A pair! "
	case v.LastWho == 1 && v.LastQueen:
		said = "Oh, the old maid! "
	case v.LastWho == 2 && v.LastQueen:
		said = they + " took the old maid! "
	case v.LastWho == 2 && v.LastPair:
		said = they + " made a pair. "
	}
	if g.Turn == seat {
		return said + "Take a card from " + lower(they) + "."
	}
	return said + they + " takes a card."
}

func lower(s string) string {
	if s == "They" {
		return "them"
	}
	return "the tablet"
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
	n := len(deck())
	if v.StockCount != 0 || len(v.Hand)+v.TheirCount > n || len(v.MyPairs)%2 == 1 || len(v.TheirPairs)%2 == 1 ||
		v.LastWho < 0 || v.LastWho > 2 || v.LastAt < -1 || v.LastAt >= n {
		return errors.New("bad view")
	}
	if err := cards.Check(cards.Deck52(), false, v.Hand, v.MyPairs, v.TheirPairs, v.Shown); err != nil {
		return err
	}
	if v.LastCard != "" {
		if _, err := cards.Parse(v.LastCard); err != nil {
			return err
		}
	}
	return nil
}
