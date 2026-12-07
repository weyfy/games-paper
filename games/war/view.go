package war

import (
	"encoding/json"
	"errors"
	"strconv"

	"gamespaper/kit/cards"
)

// view is what one seat sees: both pile counts, whether each side has turned its card, and the cards of the
// last battle that were turned face up. The faces in the piles stay hidden. Two on one tablet see seat 0's
// view: "mine" is player 1, the bottom pile.
type view struct {
	cards.Common
	MyCount      int          `json:"myCount"`
	ITurned      bool         `json:"iTurned"`
	TheyTurned   bool         `json:"theyTurned"`
	MyUp         []cards.Card `json:"myUp"`
	TheirUp      []cards.Card `json:"theirUp"`
	MyDown       int          `json:"myDown"`
	TheirDown    int          `json:"theirDown"`
	Took         int          `json:"took"` // the last battle: 1 I took it, 2 they took it, 0 none yet
	Battles      int          `json:"battles"`
	MaxBattles   int          `json:"maxBattles"`
	Said         string       `json:"said"` // the last battle in words
	BothOnScreen bool         `json:"bothOnScreen"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	other := 1 - seat
	v := view{
		Common:  g.Common(seat, g.Over, g.Winner, !g.Turned[seat] || g.Mode == cards.Same && !g.Turned[other], []cards.Card{}, g.count(other), 0),
		MyCount: g.count(seat), ITurned: g.Turned[seat], TheyTurned: g.Turned[other],
		MyUp: append([]cards.Card{}, g.Up[seat]...), TheirUp: append([]cards.Card{}, g.Up[other]...),
		MyDown: g.Down[seat], TheirDown: g.Down[other], Battles: g.Battles, MaxBattles: maxBattles,
		BothOnScreen: g.Mode == cards.Same,
	}
	switch g.Taker {
	case seat:
		v.Took = 1
	case other:
		v.Took = 2
	}
	v.Said = g.said(seat)
	v.Status = g.status(seat, v)
	return v
}

func (g *state) said(seat int) string {
	if g.Taker < 0 {
		return ""
	}
	n := len(g.Up[0]) + len(g.Up[1]) + g.Down[0] + g.Down[1]
	wars := len(g.Up[0]) - 1
	text := ""
	switch {
	case wars == 1:
		text = "War! "
	case wars > 1:
		text = strconv.Itoa(wars) + " wars in a row! "
	}
	who := "You take "
	switch {
	case g.Mode == cards.Same && g.Taker == 0:
		who = "Player 1 takes "
	case g.Mode == cards.Same:
		who = "Player 2 takes "
	case g.Taker != seat && g.Mode == cards.Tablet:
		who = "The tablet takes "
	case g.Taker != seat:
		who = "They take "
	}
	return text + who + strconv.Itoa(n) + " cards."
}

func (g *state) status(seat int, v view) string {
	if g.Over {
		mine, theirs := g.count(seat), g.count(1-seat)
		why := ""
		if g.Battles >= maxBattles && mine > 0 && theirs > 0 {
			why = " after " + strconv.Itoa(maxBattles) + " battles"
		}
		switch {
		case g.Winner < 0:
			return "A draw" + why + ": " + strconv.Itoa(mine) + " cards each."
		case g.Mode == cards.Same:
			return "Player " + strconv.Itoa(g.Winner+1) + " wins" + why + "."
		case g.Winner == seat:
			return "You win" + why + ", " + strconv.Itoa(mine) + " cards to " + strconv.Itoa(theirs) + "."
		case g.Mode == cards.Tablet:
			return "The tablet wins" + why + ", " + strconv.Itoa(theirs) + " cards to " + strconv.Itoa(mine) + "."
		}
		return "They win" + why + ", " + strconv.Itoa(theirs) + " cards to " + strconv.Itoa(mine) + "."
	}
	switch {
	case g.Mode == cards.Same:
		return "Each player taps the own pile to turn a card."
	case g.Turned[seat]:
		return "Waiting for the other player to turn."
	case g.Turned[1-seat]:
		return "They have turned. Tap your pile."
	}
	return "Tap your pile to turn the top card."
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
	if len(v.Hand) > 0 || len(v.Shown) > 0 || v.StockCount != 0 || v.MyCount < 0 || v.MyCount+v.TheirCount > cards.Size ||
		len(v.MyUp) > 13 || len(v.TheirUp) > 13 || v.MyDown < 0 || v.TheirDown < 0 || v.MyDown+v.TheirDown > cards.Size ||
		v.Took < 0 || v.Took > 2 || v.Battles < 0 || v.Battles > maxBattles || v.MaxBattles != maxBattles {
		return errors.New("bad view")
	}
	if err := cards.Check(cards.Deck52(), false, v.MyUp, v.TheirUp); err != nil {
		return err
	}
	return cards.CheckText(v.Said)
}
