package mystery

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"

	"gamespaper/kit/cards"
)

// view is one seat's screen. It holds that seat's hand, the open cards, the public log in words with only the
// cards shown to this seat, its own sheet, and at the end the answer. Places are counted from the seat: 0 is me.
type view struct {
	Phase     string      `json:"phase"` // "play" or "over"
	Mode      string      `json:"mode"`
	Level     int         `json:"level"`
	Seat      int         `json:"seat"`
	MyTurn    bool        `json:"myTurn"`
	Hand      []int       `json:"hand"` // empty: the card frame draws no hand of playing cards
	Status    string      `json:"status"`
	Result    string      `json:"result"`
	Again     bool        `json:"again"`
	TheyAgain bool        `json:"theyAgain"`
	Score     [2]int      `json:"score"`
	Places    int         `json:"places"`
	Step      string      `json:"step"`
	Turn      int         `json:"turn"` // the place on turn, from me
	Round     int         `json:"round"`
	Tide      int         `json:"tide"`
	Players   []player    `json:"players"`
	Names     []string    `json:"names"`
	Mine      []int       `json:"mine"`
	Open      []int       `json:"open"`
	Lines     []string    `json:"lines"` // the last turns in words, the newest last
	Last      *lastAsk    `json:"last"`  // the last question, for the page to mark its cards
	CanShow   []int       `json:"canShow"`
	Sheet     [][]int     `json:"sheet"` // by card, by place from me: 0 empty, 1 holds, 2 not, 3 maybe; 4 holds, 5 not (filled in)
	Fill      bool        `json:"fill"`
	Teach     bool        `json:"teach"`
	Key       []int       `json:"key"`  // the answer, at the end
	Ends      []endPlayer `json:"ends"` // each seat's sheet, at the end
	End       string      `json:"end"`  // how the game ended
}

type player struct {
	Name     string `json:"name"`
	Short    string `json:"short"`
	Tablet   bool   `json:"tablet"`
	Lanterns int    `json:"lanterns"`
	Brig     int    `json:"brig"`
	Out      bool   `json:"out"`
	Wrong    int    `json:"wrong"`
	Turn     bool   `json:"turn"`
	Won      bool   `json:"won"`
}

type lastAsk struct {
	By      int   `json:"by"`
	To      int   `json:"to"`
	Ask     []int `json:"ask"`
	Count   int   `json:"count"`
	Lantern bool  `json:"lantern"`
	Shown   int   `json:"shown"` // the card shown to me or by me; -1 none or not yet; -2 shown to another seat
}

type endPlayer struct {
	Name   string `json:"name"`
	Known  int    `json:"known"`  // cards whose place its sheet could fill in
	Answer int    `json:"answer"` // answer cards it had found
	Line   string `json:"line"`
}

const maxLines = 6

// levelNames: the levels as the screen says them (shell/Levels.qml).
var levelNames = [levels]string{"Gentle", "Fair", "Strong"}

// name: a place as seat me says it: You, They (the other person), or Tablet 1, 2, 3 in the order of the table.
func (g *state) name(p, me int) string {
	switch {
	case p == me:
		return "You"
	case g.person(p):
		return "They"
	}
	n := 0
	for q := 0; q <= p; q++ {
		if !g.person(q) {
			n++
		}
	}
	return "Tablet " + strconv.Itoa(n)
}

func (g *state) short(p, me int) string {
	n := g.name(p, me)
	if t, ok := strings.CutPrefix(n, "Tablet "); ok {
		return "T" + t
	}
	return n
}

// verb gives a verb its s for a seat that is not You.
func verb(who, v string) string {
	if v == "be" {
		if who == "You" || who == "They" {
			return "are"
		}
		return "is"
	}
	if who == "You" || who == "They" {
		return v
	}
	if strings.HasSuffix(v, "s") || strings.HasSuffix(v, "sh") {
		return v + "es"
	}
	return v + "s"
}

// low: a card's name inside a sentence.
func low(c int) string { return strings.ToLower(names[c]) }

func cardList(cs []int) string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = names[c]
	}
	return strings.Join(out, ", ")
}

// answerText: an answer as a list of its three cards, who, where, in what: "Cook · Galley · Kettle".
func answerText(t []int) string {
	return names[t[0]] + " · " + names[t[1]] + " · " + names[t[2]]
}

// line tells one turn of the log as seat me may know it.
func (g *state) line(e event, me int) string {
	by := g.name(e.By, me)
	if !e.question() {
		s := by + " named " + answerText(e.Guess) + ": "
		switch {
		case g.right(e.Guess):
			return s + "right."
		case e.Shown == -3:
			return s + "wrong. " + by + " " + verb(by, "be") + " out."
		}
		return s + "wrong."
	}
	// "Tablet 1 asked tablet 2 about Cook, Net: holds 1." The asked seat is not named twice: the line stays
	// short enough for one line upright, and the other person ("They") needs no verb of its own.
	to := g.name(e.To, me)
	obj := map[string]string{"You": "you", "They": "them"}[to]
	if obj == "" {
		obj = strings.ToLower(to[:1]) + to[1:]
	}
	s := by + " asked " + obj + " about " + cardList(e.Ask) + ": holds " + strconv.Itoa(e.Count) + "."
	if to == "You" {
		s = by + " asked you about " + cardList(e.Ask) + ": you hold " + strconv.Itoa(e.Count) + "."
	}
	if !e.Lantern {
		return s
	}
	switch {
	case e.Count == 0:
		return s + " The lantern stays."
	case e.Shown == -1 && e.To == me:
		return s + " You pick the card to show."
	case e.Shown == -1:
		return s + " A card to show is being picked."
	case e.byTab && e.To == me:
		return s + " " + by + " saw the " + low(e.Shown) + "."
	case e.By == me:
		return s + " You saw the " + low(e.Shown) + "."
	case e.To == me:
		return s + " You showed the " + low(e.Shown) + "."
	}
	return s + " One card shown."
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat >= g.Seats() {
		seat = 0
	}
	me := g.place(seat)
	rel := func(p int) int { return (p - me + g.Places) % g.Places }
	over := g.over()
	v := view{Phase: "play", Mode: g.Mode, Level: g.Level, Seat: seat, Hand: []int{},
		Again: g.Again[seat], Score: [2]int{g.Wins[seat], g.Wins[1-seat]},
		Places: g.Places, Step: g.d.step, Turn: rel(g.d.turn), Round: g.round(), Tide: tide,
		Names: names[:], Mine: append([]int{}, g.Hands[me]...), Open: append([]int{}, g.Open...),
		Lines: []string{}, CanShow: []int{}, Fill: g.Fill[seat], Teach: !g.Taught[seat] && !over,
		Key: []int{}, Ends: []endPlayer{}, End: g.d.end}
	if g.Mode == cards.Linked {
		v.TheyAgain = g.Again[1-seat]
	}
	v.MyTurn = !over && ((g.d.step == stepAsk && g.d.turn == me) || (g.d.step == stepShow && g.Log[len(g.Log)-1].To == me))
	v.Players = make([]player, g.Places)
	for p := range g.Places {
		v.Players[rel(p)] = player{Name: g.name(p, me), Short: g.short(p, me), Tablet: !g.person(p),
			Lanterns: g.d.lanterns[p], Brig: g.d.brig[p], Out: g.out(p), Wrong: g.d.wrong[p],
			Turn: !over && g.d.step == stepAsk && g.d.turn == p, Won: over && g.d.winner == p}
	}
	from := max(0, len(g.Log)-maxLines)
	for i, e := range g.Log[from:] {
		if !e.question() && !g.right(e.Guess) && g.outAt(from+i) {
			e.Shown = -3
		}
		if e.question() && e.Shown >= 0 && g.person(e.To) && g.wrongBefore(from+i, e.To) >= outAfter {
			e.byTab = true
		}
		v.Lines = append(v.Lines, g.line(e, me))
	}
	for i := len(g.Log) - 1; i >= 0; i-- {
		e := g.Log[i]
		if !e.question() {
			continue
		}
		l := &lastAsk{By: rel(e.By), To: rel(e.To), Ask: slices.Clone(e.Ask), Count: e.Count, Lantern: e.Lantern, Shown: e.Shown}
		if e.Shown >= 0 && e.By != me && e.To != me {
			l.Shown = -2
		}
		if i == len(g.Log)-1 {
			v.Last = l
		}
		break
	}
	if g.d.step == stepShow {
		e := g.Log[len(g.Log)-1]
		if e.To == me {
			v.CanShow = g.heldOf(e)
		}
	}
	v.Sheet = g.sheetFor(seat)
	if over {
		v.Phase = "over"
		v.Key = slices.Clone(g.Key[:])
		switch w := g.d.winner; {
		case w < 0:
			v.Result = "draw"
		case w == me:
			v.Result = "win"
		default:
			v.Result = "loss"
		}
		for p := range g.Places {
			v.Ends = append(v.Ends, g.endOf(p, me))
		}
		rot := make([]endPlayer, g.Places)
		for p := range g.Places {
			rot[rel(p)] = v.Ends[p]
		}
		v.Ends = rot
	}
	v.Status = g.status(me, v)
	return v
}

// outAt: the final answer at log entry i put its seat out.
func (g *state) outAt(i int) bool {
	by, n := g.Log[i].By, 0
	for _, e := range g.Log[:i+1] {
		if !e.question() && e.By == by {
			n++
		}
	}
	return n >= outAfter
}

// wrongBefore: the wrong final answers of place p before log entry i.
func (g *state) wrongBefore(i, p int) int {
	n := 0
	for _, e := range g.Log[:i] {
		if !e.question() && e.By == p && !g.right(e.Guess) {
			n++
		}
	}
	return n
}

// sheetFor: seat's sheet, its own marks and, when the sheet fills itself, every sure fact it knows.
func (g *state) sheetFor(seat int) [][]int {
	me := g.place(seat)
	k := g.knowFor(me)
	m, ok := k.deduce(k.start(), true)
	out := make([][]int, nCards)
	for c := range nCards {
		row := make([]int, g.Places)
		for p := range g.Places {
			x := g.Sheets[seat][c*g.Places+p]
			if g.Fill[seat] && ok && !slices.Contains(g.Open, c) {
				switch {
				case m[c] == 1<<p:
					x = 4
				case m[c]&(1<<p) == 0:
					x = 5
				}
			}
			row[(p-me+g.Places)%g.Places] = x
		}
		out[c] = row
	}
	return out
}

// endOf: what place p's sheet could hold at the end, all its sure facts.
func (g *state) endOf(p, me int) endPlayer {
	k := g.knowFor(p)
	m, ok := k.deduce(k.start(), true)
	e := endPlayer{Name: g.name(p, me)}
	if ok {
		for c := range nCards {
			if slices.Contains(g.Open, c) {
				continue
			}
			if s := sure(m[c]); s >= 0 {
				e.Known++
				if s == maxPlaces {
					e.Answer++
				}
			}
		}
	}
	all := nCards - len(g.Open)
	e.Line = e.Name + ": " + strconv.Itoa(e.Known) + " of " + strconv.Itoa(all) + " cards sure, " +
		strconv.Itoa(e.Answer) + " of 3 found."
	return e
}

func (g *state) status(me int, v view) string {
	if g.over() {
		key := "The answer: " + answerText(g.Key[:]) + "."
		switch g.d.end {
		case endRight:
			w := g.name(g.d.winner, me)
			return key + " " + w + " found it."
		case endTide:
			return key + " The tide turned first: nobody found it."
		}
		return key + " Every seat is out: nobody found it."
	}
	if g.d.step == stepShow {
		e := g.Log[len(g.Log)-1]
		by := g.name(e.By, me)
		if e.To == me {
			return by + " " + verb(by, "use") + " a lantern: tap the card you show."
		}
		to := g.name(e.To, me)
		return to + " " + verb(to, "pick") + " a card to show."
	}
	t := g.name(g.d.turn, me)
	round := " Round " + strconv.Itoa(g.round()) + " of " + strconv.Itoa(tide) + "."
	if g.d.turn == me {
		return "Your turn: ask about two or three cards, or name the answer." + round
	}
	return t + " " + verb(t, "be") + " on turn." + round
}

// HomeRules: the options of an invitation in one line; "" none or unreadable.
func HomeRules(opts json.RawMessage) string {
	var o options
	if json.Unmarshal(opts, &o) != nil {
		return ""
	}
	s := []string{}
	if o.Places == 3 || o.Places == 4 {
		s = append(s, strconv.Itoa(o.Places)+" seats")
	}
	if o.Level >= 1 && o.Level <= levels {
		s = append(s, "tablet seats at "+levelNames[o.Level-1])
	}
	if o.Fill != nil {
		if *o.Fill {
			s = append(s, "sheet fills itself")
		} else {
			s = append(s, "sheet by hand")
		}
	}
	if len(s) == 0 {
		return ""
	}
	return "Rules: " + strings.Join(s, " · ")
}

// CheckView tests a view that a game room sent, before the screen gets it: strict shape, bounded counts.
func CheckView(b json.RawMessage) error {
	var v view
	if err := cards.DecodeView(b, &v); err != nil {
		return err
	}
	bad := errors.New("bad view")
	ok := (v.Phase == "play" || v.Phase == "over") && (v.Mode == cards.Tablet || v.Mode == cards.Linked) &&
		v.Level >= 1 && v.Level <= levels && v.Seat >= 0 && v.Seat <= 1 && len(v.Hand) == 0 &&
		(v.Result == "" || v.Result == "win" || v.Result == "loss" || v.Result == "draw") &&
		v.Score[0] >= 0 && v.Score[1] >= 0 && v.Score[0] <= cards.MaxWins && v.Score[1] <= cards.MaxWins &&
		(v.Places == 3 || v.Places == 4) && (v.Step == stepAsk || v.Step == stepShow || v.Step == stepOver) &&
		v.Turn >= 0 && v.Turn < v.Places && v.Round >= 1 && v.Round <= tide && v.Tide == tide &&
		len(v.Players) == v.Places && len(v.Names) == nCards && len(v.Lines) <= maxLines &&
		len(v.Sheet) == nCards && (len(v.Key) == 0 || len(v.Key) == kinds) && len(v.Ends) <= v.Places &&
		(v.End == "" || v.End == endRight || v.End == endTide || v.End == endOut)
	if !ok {
		return bad
	}
	for _, s := range append(append([]string{v.Status}, v.Lines...), v.Names...) {
		if cards.CheckText(s) != nil {
			return bad
		}
	}
	for _, p := range v.Players {
		if cards.CheckText(p.Name) != nil || cards.CheckText(p.Short) != nil || p.Lanterns < 0 || p.Lanterns > lanterns ||
			p.Brig < 0 || p.Brig > brigTurns || p.Wrong < 0 || p.Wrong > outAfter {
			return bad
		}
	}
	for _, e := range v.Ends {
		if cards.CheckText(e.Name) != nil || cards.CheckText(e.Line) != nil || e.Known < 0 || e.Known > nCards ||
			e.Answer < 0 || e.Answer > kinds {
			return bad
		}
	}
	for _, row := range v.Sheet {
		if len(row) != v.Places {
			return bad
		}
		for _, x := range row {
			if x < 0 || x > 5 {
				return bad
			}
		}
	}
	for _, list := range [][]int{v.Mine, v.Open, v.CanShow, v.Key} {
		if len(list) > nCards {
			return bad
		}
		for _, c := range list {
			if !validCard(c) {
				return bad
			}
		}
	}
	if l := v.Last; l != nil {
		if l.By < 0 || l.By >= v.Places || l.To < 0 || l.To >= v.Places || len(l.Ask) < 2 || len(l.Ask) > 3 ||
			l.Count < 0 || l.Count > len(l.Ask) || l.Shown < -2 || l.Shown >= nCards {
			return bad
		}
		for _, c := range l.Ask {
			if !validCard(c) {
				return bad
			}
		}
	}
	return nil
}
