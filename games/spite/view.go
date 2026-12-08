package spite

import (
	"encoding/json"
	"errors"
	"strconv"

	"gamespaper/kit/cards"
)

// view is what one seat sees: the own hand (Mine; two packs can give a hand the same face twice, so it is not
// Common.Hand, which holds each face once), the top of each stock and its size, all side piles, the builds, and
// counts of the hidden cards: the other hand (TheirCount), the draw pile (DrawN) and the full builds set aside.
type view struct {
	cards.Common
	Mine       []cards.Card         `json:"mine"`
	MyStock    string               `json:"myStock"` // the open top, "" when empty
	MyStockN   int                  `json:"myStockN"`
	TheirStock string               `json:"theirStock"`
	TheirN     int                  `json:"theirN"`
	MySides    [nSides][]cards.Card `json:"mySides"`
	TheirSides [nSides][]cards.Card `json:"theirSides"`
	Builds     [nBuilds]viewBuild   `json:"builds"`
	DrawN      int                  `json:"drawN"` // the draw pile (Common.StockCount stops at 52)
	Spent      int                  `json:"spent"`
	Now        viewLog              `json:"now"`   // the turn being played
	Prev       viewLog              `json:"prev"`  // the turn before
	Ended      bool                 `json:"ended"` // the game ended because no card could move, or at the turn limit
}

type viewBuild struct {
	Top  string `json:"top"`  // the top card, "" when empty
	Need int    `json:"need"` // the rank it takes next, 1 (ace) to 12 (queen)
	Size int    `json:"size"`
}

type viewLog struct {
	Who    int `json:"who"` // 0 none, 1 me, 2 they
	Builds int `json:"builds"`
	Stock  int `json:"stock"`
	Side   int `json:"side"`
	LastTo int `json:"lastTo"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	other := 1 - seat
	v := view{
		Common:   g.Common(seat, g.Over, g.Winner, g.Turn == seat, []cards.Card{}, len(g.Hands[other]), 0),
		DrawN:    len(g.Draw),
		Mine:     append([]cards.Card{}, g.Hands[seat]...),
		MyStockN: len(g.Stocks[seat]), TheirN: len(g.Stocks[other]),
		MyStock: top(g.Stocks[seat]), TheirStock: top(g.Stocks[other]),
		Spent: len(g.Spent), Now: g.log(g.Now, seat), Prev: g.log(g.Prev, seat),
		Ended: g.Over && len(g.Stocks[0]) > 0 && len(g.Stocks[1]) > 0,
	}
	for i := range nSides {
		v.MySides[i] = append([]cards.Card{}, g.Sides[seat][i]...)
		v.TheirSides[i] = append([]cards.Card{}, g.Sides[other][i]...)
	}
	for b := range nBuilds {
		v.Builds[b] = viewBuild{Top: top(g.Builds[b]), Need: g.need(b), Size: len(g.Builds[b])}
	}
	v.Status = g.status(seat, v)
	return v
}

func top(cs []cards.Card) string {
	if len(cs) == 0 {
		return ""
	}
	return cs[len(cs)-1].String()
}

func (g *state) log(l turnLog, seat int) viewLog {
	who := 0
	switch {
	case l.Seat < 0:
	case l.Seat == seat:
		who = 1
	default:
		who = 2
	}
	return viewLog{Who: who, Builds: l.Builds, Stock: l.Stock, Side: l.Side, LastTo: l.LastTo}
}

// status: the line of the bar, short and plain. "They" and "Their turn" take the other person's name on a table
// of two tablets (Theme.namedLine).
func (g *state) status(seat int, v view) string {
	they := g.TheyName()
	if g.Over {
		mine, theirs := strconv.Itoa(v.MyStockN), strconv.Itoa(v.TheirN)
		end := ""
		if v.Ended {
			end = "No card can move. "
		}
		switch {
		case g.Winner == seat && v.Ended:
			return end + "Your stock is smaller: " + mine + " to " + theirs + ". You win."
		case g.Winner == seat:
			return "Your stock is empty. You win!"
		case g.Winner < 0:
			return end + "Both stocks hold " + mine + ". A draw."
		}
		verb := " win"
		if g.Mode == cards.Tablet {
			verb = " wins"
		}
		if v.Ended {
			return end + they + verb + " with the smaller stock: " + theirs + " to " + mine + "."
		}
		return they + verb + ": the other stock is empty."
	}
	if g.Turn != seat {
		if g.Mode == cards.Tablet {
			return "The tablet's turn."
		}
		return "Their turn."
	}
	if g.Now.Builds == 0 {
		return "Your turn. Lay cards in the middle, then one card on a side pile."
	}
	return "Go on, or lay a hand card on a side pile to end your turn."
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
	ok := len(v.Hand) == 0 && len(v.Mine) <= handSize && v.TheirCount <= handSize && v.StockCount == 0 && v.DrawN >= 0 && v.DrawN <= all &&
		v.MyStockN >= 0 && v.MyStockN <= stockSize && v.TheirN >= 0 && v.TheirN <= stockSize &&
		v.Spent >= 0 && v.Spent <= all && v.Spent%full == 0
	for _, l := range []viewLog{v.Now, v.Prev} {
		ok = ok && l.Who >= 0 && l.Who <= 2 && l.Builds >= 0 && l.Builds <= all && l.Stock >= 0 && l.Stock <= l.Builds &&
			l.Side >= -1 && l.Side < nSides && l.LastTo >= -1 && l.LastTo < nBuilds
	}
	n := len(v.Mine)
	for i := range nSides {
		n += len(v.MySides[i]) + len(v.TheirSides[i])
		if err := faces(v.MySides[i]); err != nil {
			return err
		}
		if err := faces(v.TheirSides[i]); err != nil {
			return err
		}
	}
	for _, bd := range v.Builds {
		ok = ok && bd.Need >= 1 && bd.Need <= full && bd.Size == bd.Need-1 && (bd.Size == 0) == (bd.Top == "")
		if err := face(bd.Top); err != nil {
			return err
		}
	}
	if !ok || n > all {
		return errors.New("bad view")
	}
	if err := face(v.MyStock); err != nil {
		return err
	}
	if err := face(v.TheirStock); err != nil {
		return err
	}
	return faces(v.Mine)
}

// face tests one open card: "" or a card of the deck.
func face(s string) error {
	if s == "" {
		return nil
	}
	_, err := cards.Parse(s)
	return err
}

// faces tests a list of open cards: each a card of the deck (a face may come twice: two packs).
func faces(cs []cards.Card) error {
	if len(cs) > all {
		return errors.New("too many cards")
	}
	for _, c := range cs {
		if !c.Valid() {
			return errors.New("bad card")
		}
	}
	return nil
}
