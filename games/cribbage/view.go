package cribbage

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"gamespaper/kit/cards"
)

// view is what one seat sees. Before the show: the own hand, the count of the other's unplayed cards, the
// cards each played, the pile of the count and the starter once cut. At the show the counted hands and the crib
// are open. Points are the pegs (mine, theirs); Score holds the games won.
type view struct {
	cards.Common
	Step        string       `json:"step"`
	Points      [2]int       `json:"points"`
	Back        [2]int       `json:"back"`
	Goal        int          `json:"goal"`
	IDeal       bool         `json:"iDeal"`
	IGave       bool         `json:"iGave"`
	TheyGave    bool         `json:"theyGave"`
	CribCount   int          `json:"cribCount"`
	Starter     string       `json:"starter"` // "" before the cut
	Count       int          `json:"count"`
	Pile        []cards.Card `json:"pile"`
	PileMine    []bool       `json:"pileMine"`
	MyPlayed    []cards.Card `json:"myPlayed"`
	TheirPlayed []cards.Card `json:"theirPlayed"`
	SaidWho     int          `json:"saidWho"` // 0 none, 1 me, 2 they
	Said        string       `json:"said"`    // the last points of the play in words: "fifteen 2, pair 2"
	GoBy        int          `json:"goBy"`    // 0, or who could not play and said go: 1 me, 2 they
	Shows       []viewShow   `json:"shows"`
	IReady      bool         `json:"iReady"`
	TheyReady   bool         `json:"theyReady"`
	Playable    []int        `json:"playable"` // places in hand that fit under 31 at my turn
}

type viewShow struct {
	Mine   bool         `json:"mine"`
	Crib   bool         `json:"crib"`
	Cards  []cards.Card `json:"cards"`
	Text   string       `json:"text"` // "fifteen 2, pair 2"
	Total  int          `json:"total"`
	Scored bool         `json:"scored"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	other := 1 - seat
	myTurn := g.Step == stepPlay && g.Turn == seat || g.Step == stepCrib && len(g.Hands[seat]) == dealt ||
		g.Step == stepShow && !g.Ready[seat]
	v := view{
		Common: g.Common(seat, g.Over, g.Winner, myTurn, append([]cards.Card{}, g.Hands[seat]...), len(g.Hands[other]), len(g.Stock)),
		Step:   g.Step, Points: [2]int{g.Points[seat], g.Points[other]}, Back: [2]int{g.Back[seat], g.Back[other]}, Goal: goal,
		IDeal: g.Dealer == seat, IGave: g.Step != stepCrib || len(g.Hands[seat]) == kept,
		TheyGave: g.Step != stepCrib || len(g.Hands[other]) == kept, CribCount: len(g.Crib),
		Count: g.Count, Pile: append([]cards.Card{}, g.Pile...), PileMine: []bool{},
		MyPlayed: append([]cards.Card{}, g.Played[seat]...), TheirPlayed: append([]cards.Card{}, g.Played[other]...),
		Shows: []viewShow{}, IReady: g.Ready[seat], TheyReady: g.Ready[other] || g.Mode == cards.Tablet, Playable: []int{},
	}
	if g.Cut {
		v.Starter = g.Starter.String()
	}
	for _, c := range g.Pile {
		v.PileMine = append(v.PileMine, cards.Has(g.Played[seat], c))
	}
	if g.Said.Seat >= 0 {
		v.SaidWho = 1
		if g.Said.Seat != seat {
			v.SaidWho = 2
		}
		v.Said = words(g.Said.Parts)
		if g.Said.Go { // the other of the scorer could not play
			v.GoBy = 3 - v.SaidWho
		}
	}
	for _, sh := range g.Shows {
		v.Shows = append(v.Shows, viewShow{Mine: sh.Seat == seat, Crib: sh.Crib, Cards: append([]cards.Card{}, sh.Cards...),
			Text: words(sh.Parts), Total: total(sh.Parts), Scored: sh.Scored})
	}
	if v.MyTurn && g.Step == stepPlay {
		for i, c := range g.Hands[seat] {
			if g.Count+value(c) <= 31 {
				v.Playable = append(v.Playable, i)
			}
		}
	}
	v.Status = g.status(seat, v)
	return v
}

// words: the parts of a count as the screen says them, "fifteen 2, pair 2"; "nothing" for none.
func words(ps []part) string {
	if len(ps) == 0 {
		return ""
	}
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.Name + " " + strconv.Itoa(p.Points)
	}
	return strings.Join(out, ", ")
}

func (g *state) status(seat int, v view) string {
	they := g.TheyName()
	if g.Over {
		if g.Winner == seat {
			return "You win, " + strconv.Itoa(g.Points[seat]) + " to " + strconv.Itoa(g.Points[1-seat]) + "."
		}
		verb := " win, " // "They win" reads as the name with Theme.namedLine
		if g.Mode == cards.Tablet {
			verb = " wins, "
		}
		return they + verb + strconv.Itoa(g.Points[1-seat]) + " to " + strconv.Itoa(g.Points[seat]) + "."
	}
	switch g.Step {
	case stepCrib:
		whose := "your crib"
		if !v.IDeal {
			whose = "the crib of " + strings.ToLower(they)
			if g.Mode == cards.Tablet {
				whose = "the tablet's crib"
			}
		}
		if !v.IGave {
			return "Pick two cards for " + whose + "."
		}
		return "Waiting for " + strings.ToLower(they) + " to give two cards."
	case stepPlay:
		if g.Turn == seat {
			return "Count " + strconv.Itoa(g.Count) + ". Play a card."
		}
		return "Count " + strconv.Itoa(g.Count) + ". " + they + " plays."
	}
	if g.Ready[seat] {
		return "Waiting for " + strings.ToLower(they) + " to tap Next."
	}
	return "The show. Tap Next for the next deal."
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
	ok := (v.Step == stepCrib || v.Step == stepPlay || v.Step == stepShow) && v.Goal == goal &&
		len(v.Hand) <= dealt && v.TheirCount <= dealt && v.CribCount >= 0 && v.CribCount <= kept &&
		v.Count >= 0 && v.Count <= 31 && len(v.Pile) <= 13 && len(v.PileMine) == len(v.Pile) &&
		len(v.MyPlayed) <= kept && len(v.TheirPlayed) <= kept && v.SaidWho >= 0 && v.SaidWho <= 2 && v.GoBy >= 0 && v.GoBy <= 2 && len(v.Shows) <= 3
	for s := range 2 {
		ok = ok && v.Points[s] >= 0 && v.Points[s] <= goal && v.Back[s] >= 0 && v.Back[s] <= v.Points[s]
	}
	if !ok {
		return errors.New("bad view")
	}
	if err := cards.Check(cards.Deck52(), false, v.Hand, v.MyPlayed, v.TheirPlayed); err != nil {
		return err
	}
	if err := cards.CheckList(v.Pile, 13); err != nil {
		return err
	}
	if err := cards.CheckIndexes(v.Playable, len(v.Hand)); err != nil {
		return err
	}
	if v.Starter != "" {
		if _, err := cards.Parse(v.Starter); err != nil {
			return err
		}
	}
	for _, sh := range v.Shows {
		if len(sh.Cards) != kept || sh.Total < 0 || sh.Total > 29 {
			return errors.New("bad view")
		}
		if err := cards.CheckList(sh.Cards, kept); err != nil {
			return err
		}
		if err := cards.CheckText(sh.Text); err != nil {
			return err
		}
	}
	return cards.CheckText(v.Said)
}
