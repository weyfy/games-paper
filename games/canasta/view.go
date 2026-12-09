package canasta

import (
	"encoding/json"
	"errors"
	"fmt"

	"gamespaper/kit/cards"
)

// view is what one seat sees: its own hand; both sides' melds and red threes; the pile's top card, its size and
// whether it is frozen; the size of the stock and of the other hand. Never a card of the other hand, of the
// stock, or of the pile under its top. Pairs come as [mine, theirs].
type view struct {
	Phase      string        `json:"phase"` // "play" or "over"
	Mode       string        `json:"mode"`
	Level      int           `json:"level"`
	Seat       int           `json:"seat"`
	MyTurn     bool          `json:"myTurn"`
	Status     string        `json:"status"`
	Result     string        `json:"result"`
	Again      bool          `json:"again"`
	TheyAgain  bool          `json:"theyAgain"`
	Score      [2]int        `json:"score"` // games won
	Hand       []card        `json:"hand"`
	TheirCount int           `json:"theirCount"`
	StockCount int           `json:"stockCount"`
	Step       string        `json:"step"`
	Melds      [2][]meldView `json:"melds"`
	Red        [2]int        `json:"red"`      // red threes laid out
	Canastas   [2]int        `json:"canastas"` // canastas made
	Top        []card        `json:"top"`      // the pile's top card, none when the pile is empty
	PileCount  int           `json:"pileCount"`
	Frozen     bool          `json:"frozen"`   // a wild card or a red three in the pile: frozen for both
	PileLine   string        `json:"pileLine"` // why I may or may not take the pile now
	MustTake   bool          `json:"mustTake"` // the stock is empty and the top fits my meld: I must take it
	Need       [2]int        `json:"need"`     // the first-meld minimum of each side
	Down       [2]bool       `json:"down"`     // the side has melded this hand
	Points     [2]int        `json:"points"`   // the game score before this hand's count
	Goal       int           `json:"goal"`
	Got        []card        `json:"got"`  // the cards I drew or took this turn
	Took       bool          `json:"took"` // I took the pile this turn
	Mine       string        `json:"mine"`
	Theirs     string        `json:"theirs"`
	Hands      int           `json:"hands"` // hands counted
	Count      *viewCount    `json:"count"` // the last hand's count, in the count step
	Ready      bool          `json:"ready"`
	TheyReady  bool          `json:"theyReady"`
}

// meldView: one meld as the screen draws it.
type meldView struct {
	K      string `json:"k"`      // the kind: "K", "7", "3" (black threes)
	Face   string `json:"face"`   // a card of its rank, to draw
	Nat    int    `json:"nat"`    // natural cards
	Wild   int    `json:"wild"`   // wild cards
	Kind   string `json:"kind"`   // "" not a canasta, "natural", "mixed"
	Points int    `json:"points"` // the values of its cards
}

// viewCount: the count of a hand, both sides [mine, theirs].
type viewCount struct {
	T     [2]count `json:"t"`
	End   string   `json:"end"`
	Out   int      `json:"out"`   // 0 I went out, 1 the other side, -1 no one
	After [2]int   `json:"after"` // the game score after the hand
	Need  [2]int   `json:"need"`  // the next hand's first-meld minimum
}

func meldViews(ms []meld) []meldView {
	out := []meldView{}
	for _, m := range ms {
		v := meldView{K: kindName(m.K), Nat: m.naturals(), Wild: m.wilds(), Points: worth(m.Cards)}
		for _, c := range m.Cards {
			if !c.wild() {
				v.Face = c.String()
				break
			}
		}
		switch {
		case m.pure():
			v.Kind = "natural"
		case m.canasta():
			v.Kind = "mixed"
		}
		out = append(out, v)
	}
	return out
}

// ViewFor: what seat sees.
func (g *state) ViewFor(seat int) any {
	o := 1 - seat
	v := view{Phase: "play", Mode: g.Mode, Level: g.Level, Seat: seat, Again: g.Again[seat], TheyAgain: g.Again[o],
		Score: [2]int{g.Wins[seat], g.Wins[o]}, Hand: append([]card{}, g.Hands[seat]...),
		TheirCount: len(g.Hands[o]), StockCount: len(g.Stock), Step: g.Step, Top: []card{}, PileCount: len(g.Pile),
		Frozen: g.frozen(), Goal: g.Goal, Got: []card{}, Hands: len(g.List), Ready: g.Ready[seat], TheyReady: g.Ready[o]}
	v.MyTurn = !g.Over && g.Step != stepCount && g.Turn == seat
	if g.Step == stepCount { // at the count each seat owes a Next until it taps it
		v.MyTurn = !g.Over && !g.Ready[seat]
	}
	sc := g.score()
	if g.Step == stepCount && len(g.List) > 0 { // the score before the hand just counted
		last := g.List[len(g.List)-1]
		sc[0] -= last.T[0].Total
		sc[1] -= last.T[1].Total
	}
	for i, p := range []int{seat, o} {
		v.Melds[i] = meldViews(g.Melds[p])
		v.Red[i] = len(g.Red[p])
		v.Canastas[i] = canastas(g.Melds[p])
		v.Need[i] = need(sc[p])
		v.Down[i] = len(g.Melds[p]) > 0
		v.Points[i] = sc[p]
	}
	if len(g.Pile) > 0 {
		v.Top = []card{g.Pile[len(g.Pile)-1]}
	}
	if g.Turn == seat && g.Step == stepMeld {
		v.Got, v.Took = append([]card{}, g.Got...), g.Took
	}
	v.Mine, v.Theirs = g.Note[seat], g.Note[o]
	if g.Step != stepCount {
		s := g.spot(seat)
		s.Need = v.Need[0]
		v.PileLine = pileLine(s, len(g.Stock), g.frozenBy())
		v.MustTake = v.MyTurn && g.Step == stepDraw && g.mustTake(seat)
	}
	if g.Step == stepCount && len(g.List) > 0 {
		r := g.List[len(g.List)-1]
		c := &viewCount{T: [2]count{r.T[seat], r.T[o]}, End: r.End, Out: -1}
		if r.Out >= 0 {
			c.Out = 0
			if r.Out != seat {
				c.Out = 1
			}
		}
		all := g.score()
		c.After = [2]int{all[seat], all[o]}
		c.Need = [2]int{need(all[seat]), need(all[o])}
		v.Count = c
	}
	if g.Over {
		v.Phase = "over"
		v.Result = g.result(seat)
	}
	v.Status = g.status(seat, v)
	return v
}

func (g *state) View() any { return g.ViewFor(0) }

// frozenBy: what in the pile freezes it for both sides, in words: a wild card, a red three turned up at the
// start, or both.
func (g *state) frozenBy() string {
	wild, red := false, false
	for _, c := range g.Pile {
		wild = wild || c.wild()
		red = red || c.red3()
	}
	switch {
	case wild && red:
		return "a wild card and a red three"
	case red:
		return "a red three"
	}
	return "a wild card"
}

// pileLine: one short line on why the player may or may not take the pile now; by names what freezes the pile
// for both sides (frozenBy), when s.Frozen.
func pileLine(s spot, stock int, by string) string {
	if why := pileBlock(s); why != "" {
		if s.Pile == 0 {
			return "The pile is empty."
		}
		return upper(why) + "."
	}
	k := s.Top.kind()
	held := countKind(s.Hand, k)
	two := "two natural " + kindWords(k, 2)
	hold := fmt.Sprintf(" You hold %d.", held)
	switch {
	case s.Frozen && !s.down():
		return fmt.Sprintf("Frozen by %s: only %s and %d points take it.%s", by, two, s.Need, hold)
	case s.Frozen:
		return "Frozen by " + by + ": only " + two + " from your hand take it." + hold
	case !s.down():
		return fmt.Sprintf("Frozen until you meld: %s and %d points take it.%s", two, s.Need, hold)
	case findMeld(s.Melds, k) >= 0:
		if stock == 0 {
			return "The " + kindWords(k, 1) + " fits your meld: with the stock empty you must take it."
		}
		return "Open: the " + kindWords(k, 1) + " fits your meld, so you may take it."
	}
	return "Open: " + two + ", or one and a wild card, take it." + hold
}

func upper(s string) string {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return s
	}
	return string(s[0]-'a'+'A') + s[1:]
}

// status: the line of what happens now.
func (g *state) status(seat int, v view) string {
	switch {
	case g.Over:
		return "The game is over."
	case g.Step == stepCount:
		if v.Ready {
			return "Waiting for the other player to tap Next."
		}
		return "The hand is counted. Tap Next for the next hand."
	case g.Turn != seat:
		return "Their turn."
	case g.Step == stepDraw && v.MustTake:
		return "The stock is empty: take the pile."
	case g.Step == stepDraw && len(g.Stock) == 0:
		return "The stock is empty: take the pile, or tap the stock to end the hand."
	case g.Step == stepDraw:
		return "Your turn: tap the stock to draw two cards, or take the pile."
	case len(g.Hands[seat]) == 1:
		return "Discard your last card to go out."
	}
	return "Meld cards, or discard one to end your turn."
}

// Limits of a view from a game room.
const (
	maxMelds  = 12
	maxPoints = 1_000_000
)

// CheckView tests a view that came from a game room before the screen shows it.
func CheckView(b json.RawMessage) error {
	var v view
	if err := cards.DecodeView(b, &v); err != nil {
		return err
	}
	ok := (v.Phase == "play" || v.Phase == "over") && (v.Mode == cards.Tablet || v.Mode == cards.Linked) &&
		v.Level >= 0 && v.Level <= levels && v.Seat >= 0 && v.Seat <= 1 &&
		(v.Result == "" || v.Result == "win" || v.Result == "loss" || v.Result == "draw") &&
		len(v.Hand) <= packSize && len(v.Got) <= packSize && len(v.Top) <= 1 &&
		v.TheirCount >= 0 && v.TheirCount <= packSize && v.StockCount >= 0 && v.StockCount <= packSize &&
		v.PileCount >= 0 && v.PileCount <= packSize && (v.PileCount == 0) == (len(v.Top) == 0) &&
		(v.Step == stepDraw || v.Step == stepMeld || v.Step == stepCount) &&
		goalOK(v.Goal) && v.Hands >= 0 && v.Hands <= maxPoints
	if !ok {
		return errors.New("bad view")
	}
	for i := range 2 {
		ok = v.Score[i] >= 0 && v.Score[i] <= cards.MaxWins && v.Red[i] >= 0 && v.Red[i] <= 4 &&
			v.Canastas[i] >= 0 && v.Canastas[i] <= maxMelds && len(v.Melds[i]) <= maxMelds &&
			needOK(v.Need[i]) && v.Points[i] >= -maxPoints && v.Points[i] <= maxPoints
		if !ok {
			return errors.New("bad view")
		}
		for _, m := range v.Melds[i] {
			k, kok := parseKind(m.K)
			if !kok || k < kThree || k > kAce || m.Nat < 0 || m.Nat > packSize || m.Wild < 0 || m.Wild > 3 ||
				(m.Kind != "" && m.Kind != "natural" && m.Kind != "mixed") || m.Points < 0 || m.Points > 10_000 ||
				len(m.Face) > 2 {
				return errors.New("bad meld")
			}
		}
	}
	for _, c := range [][]card{v.Hand, v.Got, v.Top} {
		for _, x := range c {
			if !x.valid() {
				return errors.New("bad card")
			}
		}
	}
	// No face more often than the pack holds it, in my hand and on top; the drawn cards are in my hand.
	n, all := tally(v.Hand, v.Top), tally(pack())
	for c := range n {
		if n[c] > all[c] {
			return errors.New("bad card")
		}
	}
	if !hasAll(v.Hand, v.Got) {
		return errors.New("bad card")
	}
	// Every card of the pack is somewhere: hands, stock, pile, melds and red threes.
	total := len(v.Hand) + v.TheirCount + v.StockCount + v.PileCount + v.Red[0] + v.Red[1]
	for i := range 2 {
		for _, m := range v.Melds[i] {
			total += m.Nat + m.Wild
		}
	}
	if total != packSize || v.Red[0]+v.Red[1] > 4 {
		return errors.New("bad view")
	}
	if c := v.Count; c != nil {
		if c.Out < -1 || c.Out > 1 || (c.End != endOut && c.End != endConcealed && c.End != endStock) {
			return errors.New("bad count")
		}
		for i := range 2 {
			if !countOK(c.T[i]) || !needOK(c.Need[i]) || c.After[i] < -maxPoints || c.After[i] > maxPoints {
				return errors.New("bad count")
			}
		}
	}
	for _, s := range []string{v.Status, v.PileLine, v.Mine, v.Theirs} {
		if err := cards.CheckText(s); err != nil {
			return err
		}
	}
	return nil
}

func needOK(n int) bool { return n == 15 || n == 50 || n == 90 || n == 120 }

// countOK: one side's count of a hand, each line in its range and the total their sum.
func countOK(c count) bool {
	return (c.Out == 0 || c.Out == 100 || c.Out == 200) && c.Natural >= 0 && c.Mixed >= 0 && c.Natural+c.Mixed <= 11 &&
		c.Red >= 0 && c.Red <= 4 && redOK(c) && c.Melded >= 0 && c.Melded <= 2000 && c.Left >= 0 && c.Left <= 2000 &&
		c.Total == c.sum()
}

func redOK(c count) bool {
	want := 100 * c.Red
	if c.Red == 4 {
		want = 800
	}
	return c.RedPts == want || c.RedPts == -want
}
