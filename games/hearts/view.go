package hearts

import (
	"encoding/json"
	"errors"
	"strconv"

	"gamespaper/kit/cards"
)

// view is what one seat sees. The four players come in the order of the table from the seat on: me, left,
// across, right. Of the other hands it holds only counts; of the passed cards only its own (laid aside, and
// those it got). The open trick and the last trick are open cards.
type view struct {
	cards.Common
	Players  [places]viewPlayer `json:"players"`
	Step     string             `json:"step"`
	PassDir  string             `json:"passDir"` // left, right, across, none: the pass of this deal
	MyPass   []cards.Card       `json:"myPass"`  // the three cards I laid aside, until all passed
	Got      []cards.Card       `json:"got"`     // the cards passed to me that I still hold
	Trick    [places]string     `json:"trick"`   // the open trick by place from me on; "" no card yet
	Lead     int                `json:"lead"`    // the place (from me) that led the open trick
	Last     [places]string     `json:"last"`    // the last finished trick by place from me on
	LastWin  int                `json:"lastWin"` // the place (from me) that took it; -1 none
	TrickNo  int                `json:"trickNo"` // tricks finished in this deal
	Broken   bool               `json:"broken"`
	Playable []int              `json:"playable"` // places in Hand of the cards I may play now
	Moon     int                `json:"moon"`     // the place (from me) that took all the points of the last deal; -1
	Ready    bool               `json:"ready"`
	Goal     int                `json:"goal"`
}

// viewPlayer: one place at the table.
type viewPlayer struct {
	Tablet bool `json:"tablet"` // the tablet plays this place
	Level  int  `json:"level"`  // the tablet's level, 0 for a person
	Points int  `json:"points"` // the game's points
	Deal   int  `json:"deal"`   // the points taken in this deal (at the count: the deal's points)
	Cards  int  `json:"cards"`  // cards in hand
	Passed bool `json:"passed"` // laid three cards aside
	Turn   bool `json:"turn"`
	Place  int  `json:"place"` // at the end: 1 for the lowest points (equal points share), else 0
}

var passWords = [4]string{"none", "left", "across", "right"}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat >= 2 {
		seat = 0
	}
	me := place(seat)
	rel := func(p int) int { return (p - me + places) % places }
	v := view{Step: g.Step, PassDir: passWords[passTo(g.Deal)], MyPass: append([]cards.Card{}, g.Passed[me]...),
		Got: append([]cards.Card{}, g.Got[me]...), Lead: rel(g.Leader), LastWin: -1, TrickNo: len(g.Tricks),
		Broken: g.broken(), Playable: []int{}, Moon: -1, Goal: goal}
	if g.Step == stepScore {
		v.PassDir = passWords[passTo(g.Deal-1)]
		v.Ready = seat < 2 && g.Ready[seat]
		if g.Moon >= 0 {
			v.Moon = rel(g.Moon)
		}
	}
	hand := cards.Sorted(g.Hands[me], high)
	myTurn := false
	switch g.Step {
	case stepPass:
		myTurn = len(g.Passed[me]) == 0
	case stepPlay:
		myTurn = g.Turn == me
	case stepScore:
		myTurn = !v.Ready
	}
	v.Common = g.Common(seat, g.Over, -1, myTurn, hand, 0, 0)
	v.Result = g.result(seat)
	pts := g.taken()
	for p := range places {
		r := rel(p)
		pl := viewPlayer{Tablet: !g.person(p), Points: g.Points[p], Deal: pts[p], Cards: len(g.Hands[p]),
			Passed: len(g.Passed[p]) > 0, Turn: !g.Over && g.Step == stepPlay && g.Turn == p}
		if pl.Tablet {
			pl.Level = g.Level
		}
		if g.Step == stepScore {
			pl.Deal = g.DealPts[p]
		}
		if g.Over && g.rank(p) == 1 {
			pl.Place = 1
		}
		v.Players[r] = pl
	}
	for j, c := range g.Trick {
		v.Trick[rel(g.Leader+j)] = c.String()
	}
	if n := len(g.Tricks); n > 0 {
		t := g.Tricks[n-1]
		for j, c := range t.Cards {
			v.Last[rel(t.Lead+j)] = c.String()
		}
		v.LastWin = rel(t.Win)
	}
	if v.MyTurn && g.Step == stepPlay {
		ok := legal(hand, g.Trick, len(g.Tricks) == 0, g.broken())
		for i, c := range hand {
			if cards.Has(ok, c) {
				v.Playable = append(v.Playable, i)
			}
		}
	}
	v.Status = g.status(seat, v)
	return v
}

// who: a place in a line of text, from the seat at me.
func (g *state) who(p, me int) string {
	switch {
	case p == me:
		return "You"
	case g.person(p):
		return "They"
	}
	return "The tablet"
}

// status: the line of the bar, short and plain. "They" and "Their turn" take the other person's name on a table
// of two tablets (Theme.namedLine).
func (g *state) status(seat int, v view) string {
	me := place(seat)
	if g.Over {
		low := v.Players[0].Points
		for _, p := range v.Players {
			low = min(low, p.Points)
		}
		n := strconv.Itoa(low) + " points"
		switch v.Result {
		case "win":
			return "You win with " + n + "!"
		case "draw":
			return "You share the win with " + n + "."
		}
		for p := range places {
			if g.Points[p] == low && g.person(p) {
				return "They win with " + n + "."
			}
		}
		return "The tablet wins with " + n + "."
	}
	switch g.Step {
	case stepPass:
		if len(g.Passed[me]) == 0 {
			return "Pick three cards to pass " + map[string]string{"left": "to the left", "right": "to the right",
				"across": "across"}[v.PassDir] + "."
		}
		return "Wait: they pass."
	case stepScore:
		took := v.Players[0].Deal
		s := "The deal is over. You took " + strconv.Itoa(took) + " points."
		switch {
		case v.Moon == 0:
			s = "You took all the points! The others get 26 each."
		case v.Moon > 0:
			s = g.who((v.Moon+me)%places, me) + " took all the points: 26 to you."
		case took == 0:
			s = "The deal is over. You took no points."
		case took == 1:
			s = "The deal is over. You took 1 point."
		}
		if v.Ready {
			return s + " Wait: they look at it."
		}
		return s
	}
	if g.Turn == me {
		switch {
		case len(g.Tricks) == 0 && len(g.Trick) == 0:
			return "Your turn. Lead the two of clubs."
		case len(g.Trick) == 0:
			return "Your turn. Lead any card you may."
		}
		return "Your turn. Follow suit if you can."
	}
	if g.person(g.Turn) {
		return "Their turn."
	}
	return "The tablet plays."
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
	ok := len(v.Hand) <= handSize && v.TheirCount == 0 && v.StockCount == 0 &&
		(v.Step == stepPass || v.Step == stepPlay || v.Step == stepScore) &&
		(v.PassDir == "none" || v.PassDir == "left" || v.PassDir == "right" || v.PassDir == "across") &&
		v.Lead >= 0 && v.Lead < places && v.LastWin >= -1 && v.LastWin < places && v.TrickNo >= 0 && v.TrickNo <= handSize &&
		v.Moon >= -1 && v.Moon < places && v.Goal == goal
	for _, p := range v.Players {
		ok = ok && p.Level >= 0 && p.Level <= levels && p.Points >= 0 && p.Points <= goal+moon && p.Deal >= 0 &&
			p.Deal <= moon && p.Cards >= 0 && p.Cards <= handSize && (p.Place == 0 || p.Place == 1)
	}
	if !ok {
		return errors.New("bad view")
	}
	if err := cards.CheckList(v.MyPass, passN); err != nil {
		return err
	}
	if err := cards.CheckList(v.Got, passN); err != nil {
		return err
	}
	if err := cards.CheckIndexes(v.Playable, len(v.Hand)); err != nil {
		return err
	}
	for _, s := range append(v.Trick[:], v.Last[:]...) {
		if s == "" {
			continue
		}
		if _, err := cards.Parse(s); err != nil {
			return err
		}
	}
	return nil
}
