package doppelkopf

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"gamespaper/kit/cards"
)

// view is what one seat sees. The four places come in the order of the table from the seat on: me, left,
// across, right (play goes to the left). Of the other hands it holds only counts; of the tricks only the open
// one and the last one. A player's party shows only when the whole table knows it; the own party shows to the
// own seat once it is fixed. Nothing else in the view tells a party: not the order, not a colour, not a missing
// sign.
type view struct {
	cards.Common
	Players  [places]viewPlayer `json:"players"`
	Step     string             `json:"step"`
	Deal     int                `json:"deal"` // the game's number in the evening, from 1
	Deals    int                `json:"deals"`
	Set      settings           `json:"set"`
	Rules    string             `json:"rules"`    // the picked options in one line, "" none (Set.rules)
	Kind     string             `json:"kind"`     // the trump row of the hand's order
	GameName string             `json:"gameName"` // "" until the game is known; a silent wedding is a normal game
	Ask      string             `json:"ask"`      // my turn: "health", or the naming step's question to me
	CanPass  bool               `json:"canPass"`
	CanWed   bool               `json:"canWed"`
	CanPoor  bool               `json:"canPoor"`
	Duty     bool               `json:"duty"`     // my compulsory solo is still to play (with the compulsory solos)
	Forced   bool               `json:"forced"`   // the list ends: this deal is a compulsory solo the asked seat must name (public)
	Give     bool               `json:"give"`     // my turn to lay down or give back three cards
	Offer    bool               `json:"offer"`    // my turn to take the poor player's three cards, or pass
	Gave     int                `json:"gave"`     // poverty: the trumps among the cards laid down, for the poor player
	Back     []cards.Card       `json:"back"`     // poverty: the cards given back, for the poor player and the taker
	SayLevel int                `json:"sayLevel"` // the next announcement I may make now, 0 none
	SayName  string             `json:"sayName"`
	Ann      [2]int             `json:"ann"` // the announcements of Re and Kontra (public)
	Trick    [places]string     `json:"trick"`
	Lead     int                `json:"lead"`
	Last     [places]string     `json:"last"`
	LastWin  int                `json:"lastWin"`
	TrickNo  int                `json:"trickNo"`
	Tricks   int                `json:"tricks"` // tricks in a game
	Playable []int              `json:"playable"`
	Count    *viewCount         `json:"count"`
	List     []viewRow          `json:"list"`
	Ready    bool               `json:"ready"`
}

// viewPlayer: one place at the table.
type viewPlayer struct {
	Tablet bool   `json:"tablet"`
	Level  int    `json:"level"`
	Dealer bool   `json:"dealer"`
	Total  int    `json:"total"`
	Cards  int    `json:"cards"`
	Turn   bool   `json:"turn"`
	Said   string `json:"said"`  // "healthy", "reservation" or "" in the health step and after
	Party  string `json:"party"` // "Re", "Kontra", or "" not known to the table
	Says   string `json:"says"`  // the highest announcement this player made, "" none
	Role   string `json:"role"`  // "soloist", "wedding", "poverty", "taker" or ""
	Solo   bool   `json:"solo"`  // a compulsory solo is done (with the compulsory solos)
	Place  int    `json:"place"` // at the end: 1 for the top total, else 0
}

// viewCount: the count of the game just played.
type viewCount struct {
	Name   string       `json:"name"`
	Lines  []string     `json:"lines"` // one line per game point, with its reason and its party
	Line   string       `json:"line"`  // the sum
	Pts    [2]int       `json:"pts"`   // card points of Re and Kontra
	Tricks [2]int       `json:"tricks"`
	Re     [places]bool `json:"re"` // who played Re, from me
	Winner string       `json:"winner"`
	Score  [places]int  `json:"score"`
}

// viewRow: one row of the list, places from me.
type viewRow struct {
	No     int         `json:"no"`
	Name   string      `json:"name"`
	Score  [places]int `json:"score"`
	Totals [places]int `json:"totals"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat >= 2 {
		seat = 0
	}
	me := place(seat)
	rel := func(p int) int {
		if p < 0 {
			return -1
		}
		return (p - me + places) % places
	}
	turn := g.turn()
	v := view{Step: g.Step, Deal: len(g.List) + 1, Deals: g.Set.Deals, Set: g.Set, Rules: g.Set.rules(), Kind: g.Kind, Ann: g.Ann,
		Back: []cards.Card{}, Lead: rel(g.Leader), LastWin: -1, TrickNo: len(g.Tricks), Tricks: g.Set.handSize(),
		Playable: []int{}, List: []viewRow{}}
	if g.Step == stepCount {
		v.Deal = len(g.List)
		v.Ready = g.Ready[seat]
	}
	if g.Type != "" && g.Step != stepCount {
		v.GameName = gameName(g.Type, g.Kind, g.Type == typeWedding && g.alone())
	}
	hand := sortHand(g.Kind, g.Hands[me])
	myTurn := turn == me
	if g.Step == stepCount {
		myTurn = !v.Ready
	}
	v.Common = g.Common(seat, g.Over, -1, myTurn, hand, 0, 0)
	v.Result = g.result(seat)
	if g.Set.Duty {
		v.Duty = !g.Done[me]
	}
	v.Forced = g.Forced && g.Step == stepName
	if turn == me {
		switch g.Step {
		case stepHealth:
			v.Ask, v.CanWed, v.CanPoor = "health", g.canWed(me), g.canPoor(me)
		case stepName:
			v.Ask, v.CanPass, v.CanWed, v.CanPoor = g.Qs[g.Asked].Ask, g.canPass(), g.canWed(me), g.canPoor(me)
		case stepPoor, stepBack:
			v.Give = true
		case stepOffer:
			v.Offer = true
		}
	}
	if me == g.Poor && g.Step == stepOffer {
		v.Gave = trumps(kindNormal, g.Gave)
	}
	if g.Taker >= 0 && (me == g.Poor || me == g.Taker) && g.Step != stepBack {
		v.Back = append(v.Back, g.Back...)
	}
	if g.Step == stepPlay {
		for j := 1; j <= 5; j++ {
			if _, err := g.sayCheck(me, j); err == nil {
				v.SayLevel, v.SayName = j, annName(g.party(me), j)
				break
			}
		}
	}
	public, mine := g.known(-1), g.known(me)
	list := g.totals()
	top := max(list[0], list[1], list[2], list[3])
	for p := range places {
		pl := viewPlayer{Tablet: !g.person(p), Dealer: p == g.Dealer, Total: list[p], Cards: len(g.Hands[p]),
			Turn: turn == p && g.Step != stepCount, Solo: g.Set.Duty && g.Done[p]}
		if pl.Tablet {
			pl.Level = g.Level
		}
		if g.Step == stepHealth {
			pl.Said = [...]string{"", "healthy", "reservation"}[g.Res[p]]
		}
		x := public[p]
		if p == me {
			x = mine[p]
		}
		if x >= 0 && g.Step == stepPlay {
			pl.Party = partyName(x)
		}
		if g.Says[p] > 0 {
			pl.Says = annName(g.party(p), g.Says[p])
		}
		switch {
		case p == g.Solo:
			pl.Role = "soloist"
		case p == g.Holder:
			pl.Role = "wedding"
		case p == g.Poor:
			pl.Role = "poverty"
		case p == g.Taker:
			pl.Role = "taker"
		}
		if g.Over && list[p] == top {
			pl.Place = 1
		}
		v.Players[rel(p)] = pl
	}
	for j, c := range g.Trick {
		v.Trick[rel((g.Leader+j)%places)] = c.String()
	}
	if n := len(g.Tricks); n > 0 && (g.Step == stepPlay || g.Step == stepCount) {
		t := g.Tricks[n-1]
		for j, c := range t.Cards {
			v.Last[rel((t.Lead+j)%places)] = c.String()
		}
		v.LastWin = rel(t.Win)
	}
	if v.MyTurn && g.Step == stepPlay {
		ok := legal(g.Kind, hand, g.Trick)
		for i, c := range hand {
			if cards.Has(ok, c) {
				v.Playable = append(v.Playable, i)
			}
		}
	}
	var run [places]int
	for i, r := range g.List {
		vr := viewRow{No: i + 1, Name: rowName(r)}
		for p := range places {
			run[p] += r.Score[p]
			vr.Score[rel(p)], vr.Totals[rel(p)] = r.Score[p], run[p]
		}
		v.List = append(v.List, vr)
	}
	if g.Step == stepCount && len(g.List) > 0 {
		r := g.List[len(g.List)-1]
		c := &viewCount{Name: rowName(r), Lines: countLines(r), Line: countLine(r), Pts: r.Pts, Tricks: r.Tricks,
			Winner: "neither party"}
		if w := r.winner(); w >= 0 {
			c.Winner = partyName(w)
		}
		for p := range places {
			c.Re[rel(p)], c.Score[rel(p)] = r.Re[p], r.Score[p]
		}
		v.Count = c
	}
	v.Status = g.status(seat, v)
	return v
}

// countLines: the count line by line: each reason with its game points and the party they count for.
func countLines(r row) []string {
	out := []string{}
	for _, p := range r.points() {
		out = append(out, p.What+": "+strconv.Itoa(p.N)+" for "+partyName(p.To))
	}
	return out
}

// who: a place in a line of text, from the seat at me.
func (g *state) who(p, me int) string {
	switch {
	case p == me:
		return "You"
	case g.person(p):
		return "They"
	}
	return [...]string{"", "Tablet left", "Tablet across", "Tablet right"}[(p-me+places)%places]
}

// verb: the verb's form after who(p, me): "You" and "They" take the many form. The page turns "They have" into
// the other person's name with the one form (Theme.namedLine knows have, win, take, look).
func (g *state) verb(p, me int, one, many string) string {
	if p == me || g.person(p) {
		return many
	}
	return one
}

func (g *state) status(seat int, v view) string {
	me := place(seat)
	if g.Over {
		t := g.totals()
		top := max(t[0], t[1], t[2], t[3])
		n := signed(top)
		switch v.Result {
		case "win":
			return "You win the evening with " + n + "!"
		case "draw":
			return "You share the top of the list with " + n + "."
		}
		for p := range places {
			if t[p] == top {
				return g.who(p, me) + g.verb(p, me, " wins", " win") + " the evening with " + n + "."
			}
		}
	}
	turn := g.turn()
	whoT := g.who(turn, me)
	switch g.Step {
	case stepHealth:
		if turn == me {
			return "Healthy, or a reservation?"
		}
		return whoT + " to say."
	case stepName:
		if turn == me {
			switch g.Qs[g.Asked].Ask {
			case askName:
				return "Name your reservation."
			case askForced:
				return "The list ends: name your compulsory solo."
			case askDuty:
				return "Several reservations: your compulsory solo?"
			case askSolo:
				return "Several reservations: a solo?"
			case askPoverty:
				return "Several reservations: poverty?"
			}
		}
		if g.Qs[g.Asked].Ask == askForced {
			return whoT + " must name a compulsory solo: the list ends."
		}
		return whoT + g.verb(turn, me, " has", " have") + " a reservation."
	case stepPoor:
		if turn == me {
			return "Poverty: lay down three cards with all your trumps."
		}
		return whoT + g.verb(turn, me, " has", " have") + " poverty: three cards to lay down."
	case stepOffer:
		if turn == me {
			return g.who(g.Poor, me) + g.verb(g.Poor, me, " has", " have") + " poverty. Take the three cards, or pass?"
		}
		return whoT + " may take the three cards."
	case stepBack:
		if turn == me {
			return "Give three cards back."
		}
		return whoT + " took the cards."
	case stepCount:
		r := g.List[len(g.List)-1]
		s := rowName(r) + ": "
		switch w := r.winner(); w {
		case -1:
			s += "neither party won."
		default:
			s += partyName(w) + " won."
		}
		if v.Ready {
			return s + " They look at the count."
		}
		return s
	}
	if g.Type == typeWedding && g.Clar == 0 {
		if turn == me {
			return "Wedding: the first trick taken by another finds the partner."
		}
		return "Wedding: " + g.who(g.Holder, me) + g.verb(g.Holder, me, " looks", " look") + " for a partner."
	}
	if turn == me {
		if len(g.Trick) == 0 {
			return "Your turn. Lead any card."
		}
		return "Your turn. Follow if you can."
	}
	if g.person(turn) {
		return "Their turn."
	}
	return whoT + " plays."
}

// Bounds of a view from the room.
const (
	maxTotal  = 1_000_000
	maxLines  = 40
	tableSize = 12
)

// rules: the options picked for the evening that the page shows nowhere else, in one line in the sheet's words;
// "" with none. The number of games shows in "Game 6 of 8".
func (s settings) rules() string {
	var on []string
	for _, r := range []struct {
		on   bool
		name string
	}{{s.Duty, "Compulsory solos"}, {s.NoNines, "Without nines"}, {s.Poverty, "Poverty"}, {s.Second, "Second ten of hearts"}} {
		if r.on {
			on = append(on, r.name)
		}
	}
	if len(on) == 0 {
		return ""
	}
	return "Rules on: " + strings.Join(on, " · ")
}

// HomeRules: the line of rules() for the options of a question to play (the invite card); "" none or unreadable.
func HomeRules(opts json.RawMessage) string {
	var o settings
	if json.Unmarshal(opts, &o) != nil {
		return ""
	}
	return o.rules()
}

// CheckView tests a view that a game room sent, before the screen gets it: strict shape, bounded counts.
func CheckView(b json.RawMessage) error {
	var v view
	if err := cards.DecodeView(b, &v); err != nil {
		return err
	}
	if err := v.CheckCommonCopies(levels, copies); err != nil {
		return err
	}
	steps := map[string]bool{stepHealth: true, stepName: true, stepPoor: true, stepOffer: true, stepBack: true,
		stepPlay: true, stepCount: true}
	asks := map[string]bool{"": true, "health": true, askName: true, askDuty: true, askSolo: true, askPoverty: true,
		askForced: true}
	names := map[string]bool{"": true}
	for _, t := range []string{typeNormal, typeWedding, typePoverty} {
		names[gameName(t, kindNormal, false)], names[gameName(t, kindNormal, true)] = true, true
	}
	for _, k := range soloKinds {
		names[gameName(typeSolo, k, true)] = true
	}
	ok := len(v.Hand) <= tableSize+3 && v.TheirCount == 0 && v.StockCount == 0 && steps[v.Step] && asks[v.Ask] &&
		v.Set.ok() && v.Rules == v.Set.rules() && v.Deals == v.Set.Deals && v.Deal >= 1 && v.Deal <= v.Deals && validKind(v.Kind) &&
		names[v.GameName] && v.Gave >= 0 && v.Gave <= 3 && v.SayLevel >= 0 && v.SayLevel <= 5 &&
		v.Ann[0] >= 0 && v.Ann[0] <= 5 && v.Ann[1] >= 0 && v.Ann[1] <= 5 &&
		v.Lead >= 0 && v.Lead < places && v.LastWin >= -1 && v.LastWin < places &&
		v.TrickNo >= 0 && v.TrickNo <= tableSize && v.Tricks == v.Set.handSize() && len(v.List) <= v.Deals &&
		(!v.Forced || v.Step == stepName && v.Set.Duty)
	if !ok {
		return errors.New("bad view")
	}
	if cards.CheckText(v.SayName) != nil || cards.CheckListCopies(v.Back, 3, copies) != nil {
		return errors.New("bad view")
	}
	said := map[string]bool{"": true, "healthy": true, "reservation": true}
	party := map[string]bool{"": true, "Re": true, "Kontra": true}
	roles := map[string]bool{"": true, "soloist": true, "wedding": true, "poverty": true, "taker": true}
	says := map[string]bool{"": true}
	for x := range 2 {
		for k := 1; k <= 5; k++ {
			says[annName(x, k)] = true
		}
	}
	for _, p := range v.Players {
		ok = ok && p.Level >= 0 && p.Level <= levels && abs(p.Total) <= maxTotal && p.Cards >= 0 &&
			p.Cards <= tableSize+3 && said[p.Said] && party[p.Party] && says[p.Says] && roles[p.Role] &&
			(p.Place == 0 || p.Place == 1)
	}
	if !ok {
		return errors.New("bad view")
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
	for i, r := range v.List {
		if r.No != i+1 || cards.CheckText(r.Name) != nil {
			return errors.New("bad view")
		}
		for p := range places {
			if abs(r.Score[p]) > maxTotal || abs(r.Totals[p]) > maxTotal {
				return errors.New("bad view")
			}
		}
	}
	if c := v.Count; c != nil {
		ok := cards.CheckText(c.Name) == nil && cards.CheckText(c.Line) == nil && len(c.Lines) <= maxLines &&
			(c.Winner == "Re" || c.Winner == "Kontra" || c.Winner == "neither party")
		for x := range 2 {
			ok = ok && c.Pts[x] >= 0 && c.Pts[x] <= 240 && c.Tricks[x] >= 0 && c.Tricks[x] <= tableSize
		}
		for _, s := range c.Lines {
			ok = ok && cards.CheckText(s) == nil
		}
		for p := range places {
			ok = ok && abs(c.Score[p]) <= maxTotal
		}
		if !ok {
			return errors.New("bad view")
		}
	}
	return nil
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
