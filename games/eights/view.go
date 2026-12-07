package eights

import (
	"encoding/json"
	"errors"
	"strconv"

	"gamespaper/kit/cards"
)

// view is what one seat sees: its own hand, the top of the pile and the suit to follow, and counts.
type view struct {
	cards.Common
	Top       cards.Card `json:"top"`
	Suit      int        `json:"suit"`
	Named     bool       `json:"named"` // the suit was named with an eight
	PileCount int        `json:"pileCount"`
	Playable  []int      `json:"playable"` // places in Hand that may go on the pile now
	Drawn     int        `json:"drawn"`    // the place in Hand of the card just drawn, or -1
	CanDraw   bool       `json:"canDraw"`
	CanPass   bool       `json:"canPass"`
	Mine      string     `json:"mine"`   // what I did last
	Theirs    string     `json:"theirs"` // what the other player did last
	Points    int        `json:"points"` // the winner's points of this deal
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
		Top:    g.top(), Suit: g.Suit, Named: g.top().Rank() == 8, PileCount: len(g.Pile),
		Playable: []int{}, Drawn: -1, Mine: g.Last[seat], Theirs: g.Last[other], Points: g.Points,
	}
	mine := v.MyTurn
	if mine {
		for i, c := range hand {
			if g.fits(c) {
				v.Playable = append(v.Playable, i)
			}
		}
		if g.Drew {
			v.Drawn = cards.Index(hand, g.Hands[seat][len(g.Hands[seat])-1])
		}
		canRefill := len(g.Stock) > 0 || len(g.Pile) > 1
		v.CanDraw = !g.Drew && canRefill
		v.CanPass = g.Drew || !canRefill
	}
	if g.Over {
		v.Shown = cards.Sorted(g.Hands[other], nil) // the end: hands are shown
	}
	v.Status = g.status(seat, v)
	return v
}

func (g *state) status(seat int, v view) string {
	they, are, have, score := g.TheyName(), " are", " have", " score "
	if g.Mode == cards.Tablet {
		are, have, score = " is", " has", " scores "
	}
	if g.Over {
		switch {
		case g.Winner == seat && len(g.Hands[seat]) == 0:
			return "You are out of cards. You score " + strconv.Itoa(g.Points) + "."
		case g.Winner == seat:
			return "No one can go on. Your hand is smaller: you score " + strconv.Itoa(g.Points) + "."
		case g.Winner < 0:
			return "No one can go on. The hands are equal."
		case len(g.Hands[g.Winner]) == 0:
			return they + are + " out of cards and" + score + strconv.Itoa(g.Points) + "."
		default:
			return "No one can go on. " + they + have + " the smaller hand and" + score + strconv.Itoa(g.Points) + "."
		}
	}
	if !v.MyTurn {
		return they + are + " playing."
	}
	switch {
	case v.Drawn >= 0 && len(v.Playable) > 0:
		return "Play a card, or pass."
	case v.Drawn >= 0:
		return "The card does not fit. Pass."
	case len(v.Playable) > 0:
		return "Your turn: play a card, or draw."
	case v.CanDraw:
		return "No card fits. Draw a card."
	default:
		return "Nothing left to draw. Pass."
	}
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
	if !v.Top.Valid() || v.Suit < 0 || v.Suit > 3 || v.PileCount < 1 || v.PileCount > cards.Size ||
		v.Drawn < -1 || v.Drawn >= len(v.Hand) || v.Points < 0 || v.Points > 1000 {
		return errors.New("bad view")
	}
	if err := cards.CheckIndexes(v.Playable, len(v.Hand)); err != nil {
		return err
	}
	if err := cards.CheckText(v.Mine); err != nil {
		return err
	}
	return cards.CheckText(v.Theirs)
}
