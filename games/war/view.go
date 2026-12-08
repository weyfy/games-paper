package war

import (
	"encoding/json"
	"errors"
	"strconv"

	"gamespaper/kit/cards"
)

// view is what one seat sees: its own hand, counts of the piles and of the taken cards, whether each side has
// chosen its card, and the cards of the last battle that were turned face up. The other hand and the piles stay
// hidden. Two on one tablet see seat 0's view: "my" side is player 1, and the hand is the hand of the player
// who chooses now (HandSide).
type view struct {
	cards.Common
	MyPile       int          `json:"myPile"`
	TheirPile    int          `json:"theirPile"`
	MyWon        int          `json:"myWon"`
	TheirWon     int          `json:"theirWon"`
	IChose       int          `json:"iChose"` // the place in my hand of the card I laid face down, or -1
	TheyChose    bool         `json:"theyChose"`
	MyUp         []cards.Card `json:"myUp"`
	TheirUp      []cards.Card `json:"theirUp"`
	MyDown       int          `json:"myDown"`
	TheirDown    int          `json:"theirDown"`
	Took         int          `json:"took"` // the last battle: 1 I took it, 2 they took it, 0 none
	War          bool         `json:"war"`  // equal cards: choose another card
	Battles      int          `json:"battles"`
	Said         string       `json:"said"` // the last battle in words
	BothOnScreen bool         `json:"bothOnScreen"`
	HandSide     int          `json:"handSide"` // whose hand the view holds: 0 mine (player 1), 1 player 2's, -1 none
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	other := 1 - seat
	handSide := seat
	if g.Mode == cards.Same {
		handSide = g.sameSide()
	}
	if g.Over {
		handSide = -1
	}
	hand := []cards.Card{}
	if handSide >= 0 {
		hand = append(hand, g.Hands[handSide]...)
	}
	myTurn := g.Chosen[seat] < 0 || g.Mode == cards.Same
	v := view{
		Common: g.Common(seat, g.Over, g.Winner, myTurn, hand, len(g.Hands[other]), 0),
		MyPile: len(g.Piles[seat]), TheirPile: len(g.Piles[other]), MyWon: len(g.Won[seat]), TheirWon: len(g.Won[other]),
		IChose: -1, TheyChose: g.Chosen[other] >= 0,
		MyUp: append([]cards.Card{}, g.Up[seat]...), TheirUp: append([]cards.Card{}, g.Up[other]...),
		MyDown: g.Down[seat], TheirDown: g.Down[other], War: g.War, Battles: g.Battles,
		BothOnScreen: g.Mode == cards.Same, HandSide: handSide,
	}
	if g.Mode != cards.Same {
		v.IChose = g.Chosen[seat]
	}
	switch g.Taker {
	case seat:
		v.Took = 1
	case other:
		v.Took = 2
	}
	v.Said = g.said(seat)
	v.Status = g.status(seat)
	return v
}

func (g *state) name(s, seat int) string {
	switch {
	case g.Mode == cards.Same:
		return "Player " + strconv.Itoa(s+1)
	case s == seat:
		return "You"
	case g.Mode == cards.Tablet:
		return "The tablet"
	}
	return "They"
}

func (g *state) said(seat int) string {
	if len(g.Up[0]) == 0 {
		return ""
	}
	if g.War {
		if len(g.Up[0]) > 1 {
			return "War again! Choose another card."
		}
		return "War! Choose another card to break the tie."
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
	if g.Taker < 0 {
		return text + "Equal, and no card left: each keeps its own cards."
	}
	who := g.name(g.Taker, seat)
	verb := " takes "
	if who == "You" || who == "They" {
		verb = " take "
	}
	return text + who + verb + strconv.Itoa(n) + " cards."
}

func (g *state) status(seat int) string {
	other := 1 - seat
	if g.Over {
		mine, theirs := len(g.Won[seat]), len(g.Won[other])
		switch {
		case g.Winner < 0:
			return "A draw: " + strconv.Itoa(mine) + " cards each."
		case g.Mode == cards.Same:
			return "Player " + strconv.Itoa(g.Winner+1) + " wins, " + strconv.Itoa(len(g.Won[g.Winner])) + " cards to " +
				strconv.Itoa(len(g.Won[1-g.Winner])) + "."
		case g.Winner == seat:
			return "You win, " + strconv.Itoa(mine) + " cards to " + strconv.Itoa(theirs) + "."
		}
		if g.Mode == cards.Tablet {
			return "The tablet wins, " + strconv.Itoa(theirs) + " cards to " + strconv.Itoa(mine) + "."
		}
		return "They win, " + strconv.Itoa(theirs) + " cards to " + strconv.Itoa(mine) + "."
	}
	switch {
	case g.Mode == cards.Same:
		s := g.sameSide()
		return "Player " + strconv.Itoa(s+1) + ": tap a card to lay it face down. Player " + strconv.Itoa(2-s) + ", look away."
	case g.Chosen[seat] >= 0:
		return "Waiting for the other player to choose."
	case g.Chosen[other] >= 0:
		return "They have chosen. Tap a card of your hand."
	}
	return "Tap a card of your hand to lay it face down."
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
	if len(v.Hand) > handSize || v.TheirCount > handSize || len(v.Shown) > 0 || v.StockCount != 0 ||
		v.MyPile < 0 || v.TheirPile < 0 || v.MyPile+v.TheirPile > cards.Size || v.MyWon < 0 || v.TheirWon < 0 ||
		v.MyWon+v.TheirWon+v.MyPile+v.TheirPile+len(v.Hand)+v.TheirCount > cards.Size ||
		v.IChose < -1 || v.IChose >= len(v.Hand) || v.HandSide < -1 || v.HandSide > 1 ||
		len(v.MyUp) > 13 || len(v.TheirUp) > 13 || v.MyDown < 0 || v.TheirDown < 0 || v.MyDown+v.TheirDown > cards.Size ||
		v.Took < 0 || v.Took > 2 || v.Battles < 0 || v.Battles > half {
		return errors.New("bad view")
	}
	if err := cards.Check(cards.Deck52(), false, v.Hand, v.MyUp, v.TheirUp); err != nil {
		return err
	}
	return cards.CheckText(v.Said)
}
