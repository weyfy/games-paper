package poker

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gamespaper/kit/cards"
)

// seatView is one place at the table as a seat sees it. Cards holds the own two cards, or another player's
// only after the showdown turned them; Hidden counts the face-down cards a player holds.
type seatView struct {
	Kind   string       `json:"kind"` // "", "person", "computer"
	Name   string       `json:"name"`
	Chips  int          `json:"chips"`
	Bet    int          `json:"bet"`
	State  string       `json:"state"` // "", "folded", "allin", "out", "left", "waiting" (not dealt in)
	Button bool         `json:"button"`
	Cards  []cards.Card `json:"cards"`
	Hidden int          `json:"hidden"`
	Hand   string       `json:"hand"` // the name of shown cards
	Won    int          `json:"won"`
	Ready  bool         `json:"ready"`
	Last   string       `json:"last"`
}

// view is what one seat sees.
type view struct {
	Phase    string       `json:"phase"` // lobby, play, show, over
	Mode     string       `json:"mode"`
	Level    int          `json:"level"`
	Seat     int          `json:"seat"`
	Seats    []seatView   `json:"seats"` // always six places
	Board    []cards.Card `json:"board"`
	Pots     []Pot        `json:"pots"` // in play: the chips of past rounds; after a hand: what each pot gave
	Street   int          `json:"street"`
	Turn     int          `json:"turn"` // -1: nobody
	MyTurn   bool         `json:"myTurn"`
	ToCall   int          `json:"toCall"`
	CanCheck bool         `json:"canCheck"`
	CanCall  bool         `json:"canCall"`
	CanFold  bool         `json:"canFold"`
	Raises   []raise      `json:"raises"`
	BetWord  string       `json:"betWord"` // "Bet" or "Raise"
	Blinds   [2]int       `json:"blinds"`
	Hand     int          `json:"hand"`     // the number of the hand
	NextRise int          `json:"nextRise"` // hands until the blinds rise; 0: they do not
	Status   string       `json:"status"`
	Log      []string     `json:"log"`
	Ranking  []int        `json:"ranking"` // at the end: places, best first
	Total    int          `json:"total"`   // all chips in the game
	MyHand   string       `json:"myHand"`
	Result   string       `json:"result"` // at the end: "win" for the first, "loss" else, "" for a watcher
	Ended    bool         `json:"ended"`  // the opener ended the game
}

func (g *state) View() any { return g.ViewFor(0) }

// ViewFor: seat is a place at the table (0 to 5). A seat that does not play sees what a watcher sees.
func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat >= g.Seats() {
		seat = 0
	}
	return g.viewOf(seat)
}

// viewOf builds the view of place me from scratch: no slice of it is shared with the state, so a computer
// player can think on its view while the game goes on.
func (g *state) viewOf(me int) view {
	v := view{Phase: g.Phase, Mode: g.Mode, Level: g.Level, Seat: me, Seats: make([]seatView, maxSlots),
		Board: append([]cards.Card{}, g.Board...), Pots: []Pot{}, Street: g.Street, Turn: g.Turn,
		Raises: []raise{}, BetWord: "Raise", Blinds: [2]int{g.SB, g.BB}, Hand: g.HandNo,
		Log: append([]string{}, g.Log...), Ranking: []int{}, Total: g.Total, Ended: g.Ended}
	if g.Phase == phLobby {
		v.Blinds = [2]int{smallBlind, bigBlind}
	}
	if g.Rise && g.BB < maxBig && g.Phase != phLobby {
		v.NextRise = riseEvery - (g.HandNo-1)%riseEvery
	}
	over := g.Phase == phShow || g.Phase == phOver
	for i := range g.P {
		p := &g.P[i]
		s := seatView{Kind: p.Kind, Name: p.Name, Chips: p.Chips, Bet: p.Bet, Button: p.Kind != "" && i == g.Button && g.Phase != phLobby,
			Cards: []cards.Card{}, Won: p.Won, Ready: p.Ready, Last: p.Last}
		switch {
		case p.Kind == "":
		case p.Left:
			s.State = "left"
		case p.Out:
			s.State = "out"
		case g.Phase == phLobby:
		case !g.inHand(i):
			s.State = "waiting"
		case p.Folded:
			s.State = "folded"
		case p.AllIn:
			s.State = "allin"
		}
		// The cards: my own always; another player's only when the showdown turned them. A folded hand,
		// a hand given up unseen, and the deck never appear.
		if g.inHand(i) {
			switch {
			case i == me || (p.Shown && over):
				s.Cards = append(s.Cards, p.Cards...)
				if p.Shown && over {
					s.Hand = Evaluate(append(append([]cards.Card{}, p.Cards...), g.Board...)).Name()
				}
			case !p.Folded && !over:
				s.Hidden = 2
			}
		}
		v.Seats[i] = s
	}
	if over {
		for _, pot := range g.Pots {
			v.Pots = append(v.Pots, Pot{Amount: pot.Amount, Seats: append([]int{}, pot.Seats...), Winners: append([]int{}, pot.Winners...)})
		}
	} else if g.Phase == phPlay {
		put, live := g.puts()
		for i := range put {
			put[i] -= g.P[i].Bet
		}
		v.Pots = layer(put, live)
		for k := range v.Pots {
			v.Pots[k].Winners = nil
		}
	}
	if g.inHand(me) {
		mine := append(append([]cards.Card{}, g.P[me].Cards...), g.Board...)
		switch {
		case len(mine) >= 5:
			v.MyHand = Evaluate(mine).Name()
		case mine[0].Rank() == mine[1].Rank():
			v.MyHand = "Pair of " + rankMany[value(mine[0])]
		}
	}
	if g.Phase == phPlay && g.Turn == me {
		l := g.legal(me)
		v.MyTurn, v.ToCall, v.CanCheck, v.CanCall, v.CanFold = true, l.ToCall, l.Check, l.Call, l.Fold
		v.Raises = append(v.Raises, l.Raises...)
		v.ToCall = min(v.ToCall, g.P[me].Chips)
		if l.Bet {
			v.BetWord = "Bet"
		}
	}
	if g.Phase == phOver {
		v.Ranking = g.ranking()
		if g.seated(me) {
			v.Result = "loss"
			if len(v.Ranking) > 0 && v.Ranking[0] == me {
				v.Result = "win"
			}
		}
	}
	v.Status = g.status(me, v)
	return v
}

func (g *state) status(me int, v view) string {
	switch g.Phase {
	case phLobby:
		n := g.count(g.seated)
		if me == 0 {
			return strconv.Itoa(n) + " at the table. Others type the code. Fill empty seats, then deal."
		}
		if !g.seated(me) {
			return "Taking a seat."
		}
		return strconv.Itoa(n) + " at the table. The opener deals."
	case phOver:
		r := v.Ranking
		if len(r) == 0 {
			return "The game is over."
		}
		if r[0] == me {
			return "You win the game with " + strconv.Itoa(g.P[me].Chips) + " chips."
		}
		return g.P[r[0]].Name + " wins the game."
	case phShow:
		// Every winner of the hand, the own seat as "You".
		var ws []string
		for i := range g.P {
			switch {
			case g.P[i].Won <= 0:
			case i == me && g.P[me].Kind != "":
				ws = append(ws, "You win "+strconv.Itoa(g.P[i].Won))
			default:
				ws = append(ws, g.says(i, "wins", "win")+" "+strconv.Itoa(g.P[i].Won))
			}
		}
		s := "The hand is over."
		if len(ws) > 0 {
			s = strings.Join(ws, ", ") + "."
		}
		if g.P[me].Kind == person && !g.P[me].Ready {
			return s + " Tap Next hand."
		}
		if g.P[me].Kind == person {
			return s + " Waiting for the others."
		}
		return s
	}
	if v.MyTurn {
		if v.CanCheck {
			return "Your turn: check or " + strings.ToLower(v.BetWord) + "."
		}
		return "Your turn: " + strconv.Itoa(v.ToCall) + " to call."
	}
	if g.Turn >= 0 {
		if g.P[g.Turn].Kind == computer {
			return g.P[g.Turn].Name + " is thinking."
		}
		return "Waiting for " + g.P[g.Turn].Name + "."
	}
	return ""
}

// Limits of a view, for CheckView.
const (
	maxLog = 12
)

var (
	phases = map[string]bool{phLobby: true, phPlay: true, phShow: true, phOver: true}
	states = map[string]bool{"": true, "folded": true, "allin": true, "out": true, "left": true, "waiting": true}
	kinds  = map[string]bool{"": true, person: true, computer: true}
	rkinds = map[string]bool{"min": true, "half": true, "pot": true, "all": true}
)

func checkName(s string) error {
	if len(s) > 4*maxName || !utf8.ValidString(s) {
		return errors.New("bad name")
	}
	for _, r := range s {
		if unicode.IsControl(r) || r == '<' || r == '>' || r == '&' || r == '"' {
			return errors.New("bad name")
		}
	}
	return nil
}

// CheckView tests a view that came from a game room, before the screen gets it: strict shape, every number
// in range, every card once, two cards at most per player, no chip below zero, and every chip accounted for.
func CheckView(b json.RawMessage) error {
	var v view
	if err := cards.DecodeView(b, &v); err != nil {
		return err
	}
	bad := errors.New("bad view")
	if !phases[v.Phase] || (v.Mode != Tablet && v.Mode != Linked) || v.Level < 1 || v.Level > levels ||
		v.Seat < 0 || v.Seat >= maxSlots || len(v.Seats) != maxSlots || v.Street < 0 || v.Street > 3 ||
		v.Turn < -1 || v.Turn >= maxSlots || v.ToCall < 0 || v.ToCall > v.Total || len(v.Raises) > 4 ||
		(v.BetWord != "Bet" && v.BetWord != "Raise") || v.Blinds[0] < 1 || v.Blinds[1] != 2*v.Blinds[0] || v.Blinds[1] > maxBig ||
		v.Hand < 0 || v.Hand > maxHands || v.NextRise < 0 || v.NextRise > riseEvery || len(v.Log) > maxLog ||
		len(v.Ranking) > maxSlots || v.Total < 0 || v.Total > maxSlots*startChips || len(v.Pots) > maxSlots ||
		len(v.Board) > 5 || (v.Result != "" && v.Result != "win" && v.Result != "loss") ||
		(v.MyTurn && (v.Phase != phPlay || v.Turn != v.Seat)) || (!v.MyTurn && (v.CanCheck || v.CanCall || v.CanFold || len(v.Raises) > 0)) {
		return bad
	}
	if v.Phase == phPlay && len(v.Board) != []int{0, 3, 4, 5}[v.Street] {
		return bad
	}
	if err := cards.CheckText(v.Status); err != nil {
		return err
	}
	if err := cards.CheckText(v.MyHand); err != nil {
		return err
	}
	for _, t := range v.Log {
		if err := cards.CheckText(t); err != nil {
			return err
		}
	}
	piles := [][]cards.Card{v.Board}
	chips, players := 0, 0
	for i, s := range v.Seats {
		if !kinds[s.Kind] || !states[s.State] || s.Chips < 0 || s.Bet < 0 || s.Won < 0 || s.Chips > v.Total || s.Bet > v.Total ||
			s.Won > v.Total || (len(s.Cards) != 0 && len(s.Cards) != 2) || (s.Hidden != 0 && s.Hidden != 2) ||
			(len(s.Cards) > 0 && s.Hidden > 0) || checkName(s.Name) != nil || cards.CheckText(s.Last) != nil ||
			cards.CheckText(s.Hand) != nil || (s.Kind == "" && (s.Name != "" || s.Chips != 0 || len(s.Cards) > 0 || s.Hidden > 0)) {
			return bad
		}
		// Before the showdown only my own cards are face up.
		if len(s.Cards) > 0 && i != v.Seat && v.Phase != phShow && v.Phase != phOver {
			return bad
		}
		if len(s.Cards) > 0 && i != v.Seat && s.Hand == "" {
			return bad
		}
		if s.Kind != "" {
			players++
		}
		chips += s.Chips + s.Bet
		piles = append(piles, s.Cards)
	}
	if err := cards.Check(cards.Deck52(), false, piles...); err != nil {
		return err
	}
	inPots := 0
	for _, p := range v.Pots {
		if p.Amount < 0 || p.Amount > v.Total || len(p.Seats) < 1 || len(p.Seats) > maxSlots || len(p.Winners) > len(p.Seats) {
			return bad
		}
		for _, s := range append(append([]int{}, p.Seats...), p.Winners...) {
			if s < 0 || s >= maxSlots {
				return bad
			}
		}
		inPots += p.Amount
	}
	for _, r := range v.Raises {
		if !rkinds[r.Kind] || r.To < 1 || r.To > v.Total {
			return bad
		}
	}
	for _, s := range v.Ranking {
		if s < 0 || s >= maxSlots {
			return bad
		}
	}
	// Every chip is somewhere: in front of a player, in a bet, or in a pot (after a hand the pots only
	// show what they gave; the chips are back in front of the players).
	switch v.Phase {
	case phLobby:
		if v.Total != 0 || chips != 0 {
			return bad
		}
	case phPlay:
		if chips+inPots != v.Total || v.Total != startChips*players {
			return bad
		}
	default:
		if chips != v.Total || v.Total != startChips*players {
			return bad
		}
	}
	return nil
}
