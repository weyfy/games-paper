package skat

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"gamespaper/kit/cards"
)

// view is what one seat sees. The three places come in the order of the table from the seat on: me, left,
// right (play goes to the left). Of the other hands it holds only counts; the Skat only for the declarer who
// took it up; an open (ouvert) hand once it lies open; of the tricks only the open one and the last one.
type view struct {
	cards.Common
	Players  [places]viewPlayer `json:"players"`
	Step     string             `json:"step"`
	Deal     int                `json:"deal"` // the deal's number in the evening, from 1
	Deals    int                `json:"deals"`
	Set      settings           `json:"set"`
	Rules    string             `json:"rules"`    // the picked home rules in one line, "" none (Set.rules)
	Bid      int                `json:"bid"`      // the highest bid
	Ask      bool               `json:"ask"`      // my turn to say a bid or pass
	Answer   bool               `json:"answer"`   // my turn to hold the bid or pass
	LastWord bool               `json:"lastWord"` // forehand's last word: play at 18 or pass
	Bids     []int              `json:"bids"`     // the next values I may bid
	Maxes    []string           `json:"maxes"`    // my hand's top value per kind (no hint at level 3)
	Declarer int                `json:"declarer"` // the place (from me) of the declarer, -1 none
	Picked   bool               `json:"picked"`
	Game     game               `json:"game"`
	GameName string             `json:"gameName"`
	Worth    []string           `json:"worth"` // the declarer's choice: each kind's value now (no hint at level 3)
	Skat     []cards.Card       `json:"skat"`  // the declarer's put-away cards, only for the declarer
	Open     []cards.Card       `json:"open"`  // the declarer's open hand, for the other places
	Kontra   int                `json:"kontra"`
	Ramsch   bool               `json:"ramsch"`
	Holding  bool               `json:"holding"` // Ramsch: I hold the Skat and lay two back
	Bock     bool               `json:"bock"`    // this deal counts double
	BockLeft int                `json:"bockLeft"`
	Trick    [places]string     `json:"trick"` // the open trick by place from me on; "" no card yet
	Lead     int                `json:"lead"`
	Last     [places]string     `json:"last"` // the last finished trick by place from me on
	LastWin  int                `json:"lastWin"`
	TrickNo  int                `json:"trickNo"`
	Playable []int              `json:"playable"`
	Count    *viewCount         `json:"count"` // at the count: the deal just ended
	List     []viewRow          `json:"list"`
	Ready    bool               `json:"ready"`
}

// viewPlayer: one place at the table.
type viewPlayer struct {
	Tablet   bool   `json:"tablet"`
	Level    int    `json:"level"`
	Role     string `json:"role"` // forehand, middlehand, rearhand
	Total    int    `json:"total"`
	Tour     int    `json:"tour"` // with the tournament points
	Won      int    `json:"won"`
	Lost     int    `json:"lost"`
	Cards    int    `json:"cards"`
	Turn     bool   `json:"turn"`
	Said     int    `json:"said"`
	Passed   bool   `json:"passed"`
	Declarer bool   `json:"declarer"`
	Place    int    `json:"place"` // at the end: 1 for the top total (equal totals share), else 0
}

// viewCount: the count of the deal just ended.
type viewCount struct {
	Name    string      `json:"name"`
	Line    string      `json:"line"`
	Decl    int         `json:"decl"` // place from me, -1 none
	DeclPts int         `json:"declPts"`
	DefPts  int         `json:"defPts"`
	Won     bool        `json:"won"`
	Pts     [places]int `json:"pts"` // Ramsch: each place's card points, from me
	Score   [places]int `json:"score"`
	// Skat: the two cards that lay apart in the deal just ended, face up now that it is over: the cards put away
	// after a pickup (SkatName "Put away"), else the Skat as dealt ("The Skat").
	Skat     []cards.Card `json:"skat"`
	SkatName string       `json:"skatName"`
}

// viewRow: one row of the list, places from me.
type viewRow struct {
	No     int         `json:"no"`
	Decl   int         `json:"decl"`
	Name   string      `json:"name"`
	Score  [places]int `json:"score"`
	Totals [places]int `json:"totals"`
	Bock   bool        `json:"bock"`
}

var roles = [places]string{"forehand", "middlehand", "rearhand"}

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
	v := view{Step: g.Step, Deal: len(g.List) + 1, Deals: g.Set.Deals, Set: g.Set, Rules: g.Set.rules(), Bid: g.Bid, Bids: []int{},
		Maxes: []string{}, Declarer: rel(g.Declarer), Picked: g.Picked, Worth: []string{}, Skat: []cards.Card{},
		Open: []cards.Card{}, Kontra: g.Kontra, Ramsch: g.Ramsch, Lead: rel(g.Leader), LastWin: -1,
		TrickNo: len(g.Tricks), Playable: []int{}, List: []viewRow{}}
	if g.Step == stepCount {
		v.Deal = len(g.List)
		v.Ready = g.Ready[seat]
	}
	if g.Declared || g.Ramsch {
		v.Game, v.GameName = g.Game, gameName(g.Game)
		if g.Ramsch {
			v.GameName = "Ramsch"
		}
	}
	hint := !(g.Mode == cards.Tablet && g.Level >= levels)
	kind := ""
	if g.Declared || g.Ramsch {
		kind = g.kind()
	}
	hand := sortHand(kind, g.Hands[me])
	myTurn := turn == me
	if g.Step == stepCount {
		myTurn = !v.Ready
	}
	v.Common = g.Common(seat, g.Over, -1, myTurn, hand, 0, 0)
	v.Result = g.result(seat)
	switch g.Step {
	case stepBid:
		if turn == me {
			v.Answer = g.Pending
			v.Ask = !g.Pending
			v.LastWord = g.Answerer < 0
			if v.Ask {
				v.Bids = nextBids(g.Bid, 6)
			}
		}
		if hint && !g.Passed[me] {
			v.Maxes = maxLines(g.Hands[me])
		}
	case stepPut, stepDeclare:
		if me == g.Declarer && hint {
			v.Worth = g.worthLines()
		}
	case stepPush:
		v.Holding = turn == me && len(g.Hands[me]) > handSize
	}
	if me == g.Declarer && g.Picked && g.Step != stepPut {
		v.Skat = append(v.Skat, g.Skat...)
	}
	if g.Declared && g.Game.Ouvert && me != g.Declarer {
		v.Open = sortHand(kind, g.Hands[g.Declarer])
	}
	q := bockQueue(g.List, g.Set.Bock)
	v.BockLeft = q
	if g.Step == stepCount {
		v.Bock = len(g.List) > 0 && g.List[len(g.List)-1].Bock
	} else {
		v.Bock = q > 0
	}
	list, tour := g.listTotals(), g.tourTotals()
	won, lost := g.games()
	final := g.totals()
	top := max(final[0], final[1], final[2])
	for p := range places {
		r := rel(p)
		pl := viewPlayer{Tablet: !g.person(p), Role: roles[(p-g.fore()+places)%places], Total: list[p], Tour: tour[p],
			Won: won[p], Lost: lost[p], Cards: len(g.Hands[p]), Turn: turn == p && g.Step != stepCount,
			Said: g.Said[p], Passed: g.Passed[p], Declarer: p == g.Declarer}
		if pl.Tablet {
			pl.Level = g.Level
		}
		if g.Over && final[p] == top {
			pl.Place = 1
		}
		v.Players[r] = pl
	}
	for j, c := range g.Trick {
		v.Trick[rel((g.Leader+j)%places)] = c.String()
	}
	if n := len(g.Tricks); n > 0 && g.Step == stepPlay || n > 0 && g.Step == stepCount {
		t := g.Tricks[n-1]
		for j, c := range t.Cards {
			v.Last[rel((t.Lead+j)%places)] = c.String()
		}
		v.LastWin = rel(t.Win)
	}
	if v.MyTurn && g.Step == stepPlay {
		ok := legal(kind, hand, g.Trick)
		for i, c := range hand {
			if cards.Has(ok, c) {
				v.Playable = append(v.Playable, i)
			}
		}
	}
	var run [places]int
	for i, r := range g.List {
		vr := viewRow{No: i + 1, Decl: rel(r.Decl), Name: rowName(r), Bock: r.Bock}
		for p := range places {
			run[p] += r.Score[p]
			vr.Score[rel(p)], vr.Totals[rel(p)] = r.Score[p], run[p]
		}
		v.List = append(v.List, vr)
	}
	if g.Step == stepCount && len(g.List) > 0 {
		r := g.List[len(g.List)-1]
		c := &viewCount{Name: rowName(r), Line: rowLine(r), Decl: rel(r.Decl), Skat: append([]cards.Card{}, g.Skat...), SkatName: "The Skat"}
		if g.Picked && r.Decl >= 0 && !g.Ramsch {
			c.SkatName = "Put away"
		}
		for p := range places {
			c.Pts[rel(p)], c.Score[rel(p)] = r.Pts[p], r.Score[p]
		}
		if r.Decl >= 0 {
			c.DeclPts = r.Pts[r.Decl]
			c.DefPts = 120 - c.DeclPts
			c.Won = r.tally().Won
		}
		v.Count = c
	}
	v.Status = g.status(seat, v)
	return v
}

// maxLines: for my ten cards, each kind's value at the game stage ("Clubs with 2: up to 36"); the Skat may
// change the matadors, and hand, schneider and schwarz add more.
func maxLines(hand []cards.Card) []string {
	out := []string{}
	for _, k := range kinds[:5] {
		m, with := matadors(k, hand)
		w := "with "
		if !with {
			w = "without "
		}
		out = append(out, strings.ToUpper(k[:1])+k[1:]+" "+w+strconv.Itoa(m)+": up to "+strconv.Itoa((m+1)*base(k)))
	}
	return append(out, "Null: 23, hand 35, ouvert 46, ouvert hand 59")
}

// worthLines: for the declarer, each kind's value with the cards known now (twelve after the pickup).
func (g *state) worthLines() []string {
	known := g.Hands[g.Declarer]
	if g.Picked {
		known = append(append([]cards.Card{}, known...), g.Skat...)
	}
	out := []string{}
	for _, k := range kinds[:5] {
		v := valueAt(game{Kind: k, Hand: !g.Picked}, known)
		out = append(out, strings.ToUpper(k[:1])+k[1:]+" "+strconv.Itoa(v))
	}
	if g.Picked {
		return append(out, "Null 23, ouvert 46")
	}
	return append(out, "Null hand 35, ouvert hand 59")
}

// who: a place in a line of text, from the seat at me.
func (g *state) who(p, me int) string {
	switch {
	case p == me:
		return "You"
	case g.person(p):
		return "They"
	case g.Mode == cards.Linked:
		return "The tablet"
	case (p-me+places)%places == 1:
		return "Tablet left"
	}
	return "Tablet right"
}

func (g *state) status(seat int, v view) string {
	me := place(seat)
	if g.Over {
		t := g.totals()
		top := max(t[0], t[1], t[2])
		n := strconv.Itoa(top)
		switch v.Result {
		case "win":
			return "You win the evening with " + n + "!"
		case "draw":
			return "You share the top of the list with " + n + "."
		}
		for p := range places {
			if t[p] == top {
				return g.who(p, me) + " wins the evening with " + n + "."
			}
		}
	}
	turn := g.turn()
	whoT := g.who(turn, me)
	switch g.Step {
	case stepBid:
		if turn == me {
			switch {
			case g.Answerer < 0:
				return "No one bid. Play at 18, or pass."
			case g.Pending:
				return g.who(g.Asker, me) + " bid " + strconv.Itoa(g.Bid) + ". Hold it, or pass."
			case g.Bid == 0:
				return "Your bid: from 18 up, or pass."
			}
			return "The bid is " + strconv.Itoa(g.Bid) + ". Bid more, or pass."
		}
		return whoT + " bidding."
	case stepSkat:
		if turn == me {
			return "You won the bidding at " + strconv.Itoa(g.Bid) + ". Take the Skat, or play hand."
		}
		return g.who(g.Declarer, me) + " won the bidding at " + strconv.Itoa(g.Bid) + "."
	case stepPut:
		if turn == me {
			return "Put two cards away."
		}
		return g.who(g.Declarer, me) + " took the Skat up."
	case stepDeclare:
		if turn == me {
			return "Name your game: the bid is " + strconv.Itoa(g.Bid) + "."
		}
		return g.who(g.Declarer, me) + " names the game."
	case stepKontra:
		if turn == me && g.Kontra == 1 {
			return gameName(g.Game) + ": Kontra! Say Re, or no."
		}
		if turn == me {
			return g.who(g.Declarer, me) + " plays " + gameName(g.Game) + ". Kontra, or no?"
		}
		return whoT + " may speak."
	case stepPush:
		if turn == me && len(g.Hands[me]) > handSize {
			return "Ramsch: lay two cards back."
		}
		if turn == me {
			return "Ramsch: take the Skat, or pass it on."
		}
		return "Ramsch: " + strings.ToLower(whoT[:1]) + whoT[1:] + " has the Skat."
	case stepCount:
		r := g.List[len(g.List)-1]
		s := ""
		switch {
		case r.Ramsch:
			s = "Ramsch is over."
		case r.Decl < 0:
			s = "All passed: the deal is thrown in."
		default:
			res := "won"
			if !r.tally().Won {
				res = "lost"
			}
			s = g.who(r.Decl, me) + " " + res + " " + gameName(r.Game) + ": " + signed(r.Score[r.Decl]) + "."
		}
		if v.Ready {
			return s + " Wait: they look at it."
		}
		return s
	}
	if turn == me {
		if len(g.Trick) == 0 {
			return "Your turn. Lead any card."
		}
		return "Your turn. Follow suit if you can."
	}
	if g.person(turn) {
		return "Their turn."
	}
	return whoT + " plays."
}

func signed(n int) string {
	if n > 0 {
		return "+" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// Bounds of a view from the room.
const (
	maxTotal  = 1_000_000
	viewLines = 8
)

// rules: the home rules picked for the evening, in one line in the sheet's words; "" with none. The page shows
// the number of deals ("Deal 3 of 12") and the tournament points (on each place) already; these three only
// when they come up.
func (s settings) rules() string {
	var on []string
	for _, r := range []struct {
		on   bool
		name string
	}{{s.Kontra, "Kontra and Re"}, {s.Ramsch, "Ramsch"}, {s.Bock, "Bock"}} {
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
	if err := v.CheckCommon(levels); err != nil {
		return err
	}
	steps := map[string]bool{stepBid: true, stepSkat: true, stepPut: true, stepDeclare: true, stepKontra: true,
		stepPush: true, stepPlay: true, stepCount: true}
	ok := len(v.Hand) <= handSize+skatSize && v.TheirCount == 0 && v.StockCount == 0 && steps[v.Step] &&
		v.Set.ok() && v.Rules == v.Set.rules() && v.Deals == v.Set.Deals && v.Deal >= 1 && v.Deal <= v.Deals &&
		v.Bid >= 0 && v.Bid <= maxBid && (v.Bid == 0 || isBid(v.Bid)) &&
		v.Declarer >= -1 && v.Declarer < places && v.Kontra >= 0 && v.Kontra <= 2 &&
		v.BockLeft >= 0 && v.BockLeft <= bockRun*36 && v.Lead >= 0 && v.Lead < places &&
		v.LastWin >= -1 && v.LastWin < places && v.TrickNo >= 0 && v.TrickNo <= handSize &&
		len(v.Bids) <= 6 && len(v.Maxes) <= viewLines && len(v.Worth) <= viewLines && len(v.List) <= v.Deals
	if !ok {
		return errors.New("bad view")
	}
	if v.Game.Kind != "" && !v.Game.allowed(v.Picked) && !(v.Ramsch && v.Game.Kind == kindGrand) {
		return errors.New("bad view")
	}
	for _, x := range v.Bids {
		if !isBid(x) {
			return errors.New("bad view")
		}
	}
	for _, s := range append(append([]string{v.GameName}, v.Maxes...), v.Worth...) {
		if err := cards.CheckText(s); err != nil {
			return err
		}
	}
	for _, p := range v.Players {
		ok = ok && p.Level >= 0 && p.Level <= levels && (p.Role == roles[0] || p.Role == roles[1] || p.Role == roles[2]) &&
			abs(p.Total) <= maxTotal && abs(p.Tour) <= maxTotal && p.Won >= 0 && p.Won <= 36 && p.Lost >= 0 &&
			p.Lost <= 36 && p.Cards >= 0 && p.Cards <= handSize+skatSize && p.Said >= 0 && p.Said <= maxBid &&
			(p.Place == 0 || p.Place == 1)
	}
	if !ok {
		return errors.New("bad view")
	}
	if err := cards.CheckList(v.Skat, skatSize); err != nil {
		return err
	}
	if err := cards.CheckList(v.Open, handSize); err != nil {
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
	for i, r := range v.List {
		if r.No != i+1 || r.Decl < -1 || r.Decl >= places || cards.CheckText(r.Name) != nil {
			return errors.New("bad view")
		}
		for p := range places {
			if abs(r.Score[p]) > maxTotal || abs(r.Totals[p]) > maxTotal {
				return errors.New("bad view")
			}
		}
	}
	if c := v.Count; c != nil {
		if cards.CheckText(c.Name) != nil || cards.CheckText(c.Line) != nil || c.Decl < -1 || c.Decl >= places ||
			c.DeclPts < 0 || c.DeclPts > 120 || c.DefPts < 0 || c.DefPts > 120 {
			return errors.New("bad view")
		}
		for p := range places {
			if c.Pts[p] < 0 || c.Pts[p] > 120 || abs(c.Score[p]) > maxTotal {
				return errors.New("bad view")
			}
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
