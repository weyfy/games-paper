package doppelkopf

import (
	"errors"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if err := g.valid(); err != nil {
		return nil, err
	}
	if g.Calls == nil && g.Says == [places]int{} {
		g.Calls = []call{} // a save of 0.7.3 before any announcement: from now on each one is kept
	}
	g.rnd = cards.Reseed()
	return g, nil
}

var errSave = errors.New("bad save")

func in(x, lo, hi int) bool { return x >= lo && x <= hi }

const maxRedeals = 100_000

// valid tests a loaded game: every number and length in range; the list row by row (each score worked out
// again, the dealers and the compulsory solos as the rows owe them); the dealt hands are the doubled pack,
// two copies of each card and no more; the step's fields as the steps leave them; the tricks played again from
// the dealt hands (each card held and allowed, each trick's taker, the wedding's partner); the hands now as
// the play leaves them; at the count, the last row as the game makes it.
func (g *state) valid() error {
	if !g.Set.ok() || len(g.List) > g.Set.Deals || !in(g.Dealer, 0, places-1) || !in(g.Redeals, 0, maxRedeals) {
		return errSave
	}
	count := g.Step == stepCount
	if g.Over != (len(g.List) == g.Set.Deals) || g.Over && !count || count && len(g.List) == 0 {
		return errSave
	}
	if !count && g.Ready != [2]bool{} || g.Mode != cards.Linked && g.Ready[1] {
		return errSave
	}
	before := g.List // the rows before the game now
	if count {
		before = g.List[:len(g.List)-1]
	}
	dealer, done, err := g.validList(before)
	if err != nil {
		return err
	}
	if g.Dealer != dealer {
		return errSave
	}
	doneBefore := done
	if count {
		if d := g.List[len(g.List)-1]; d.Duty {
			done[d.Solo] = true
		}
	}
	if g.Done != done {
		return errSave
	}
	if err := g.validCards(); err != nil {
		return err
	}
	if err := g.validStep(before, doneBefore); err != nil {
		return err
	}
	if err := g.validPlay(); err != nil {
		return err
	}
	if count {
		if err := validRow(g.Set, g.List[len(g.List)-1]); err != nil {
			return err
		}
		if !sameRow(g.List[len(g.List)-1], g.rowNow()) {
			return errSave
		}
	}
	return nil
}

// validList: each row's fields in range and its score as rowScore makes it; the dealer of each row; at most one
// compulsory solo per player. It gives the dealer of the next game and the compulsory solos done.
func (g *state) validList(rows []row) (int, [places]bool, error) {
	d := places - 1
	var done [places]bool
	for _, r := range rows {
		if r.Dealer != d {
			return 0, done, errSave
		}
		if err := validRow(g.Set, r); err != nil {
			return 0, done, err
		}
		if r.Duty {
			if done[r.Solo] {
				return 0, done, errSave
			}
			done[r.Solo] = true
		}
		if !(r.Duty && !r.Forced) {
			d = (d + 1) % places
		}
	}
	return d, done, nil
}

// validRow: one row of the list.
func validRow(set settings, r row) error {
	if !in(r.Dealer, 0, places-1) || !in(r.Solo, -1, places-1) || !validKind(r.Kind) {
		return errSave
	}
	nre := 0
	for p := range places {
		if r.Re[p] {
			nre++
		}
	}
	switch r.Type {
	case typeSolo:
		if !isSoloKind(r.Kind) || r.Solo < 0 {
			return errSave
		}
	case typeNormal, typeWedding:
		if r.Kind != kindNormal {
			return errSave
		}
	case typePoverty:
		if r.Kind != kindNormal || r.Solo >= 0 || !set.Poverty {
			return errSave
		}
	default:
		return errSave
	}
	if r.Solo >= 0 && (nre != 1 || !r.Re[r.Solo]) || r.Solo < 0 && nre != 2 {
		return errSave
	}
	if r.Duty && (r.Type != typeSolo || !set.Duty) || r.Forced && !r.Duty {
		return errSave
	}
	n := set.handSize()
	if !in(r.Pts[0], 0, 240) || r.Pts[0]+r.Pts[1] != 240 || !in(r.Tricks[0], 0, n) || r.Tricks[0]+r.Tricks[1] != n {
		return errSave
	}
	karl := 0
	for x := range 2 {
		if r.Tricks[x] == 0 && r.Pts[x] > 0 || !in(r.Ann[x], 0, 5) || set.NoNines && r.Ann[x] > 0 {
			return errSave
		}
		if !in(r.Doko[x], 0, r.Tricks[x]) || r.Doko[x]*40 > r.Pts[x] || !in(r.Fox[x], 0, copies) || !in(r.Karl[x], 0, 1) {
			return errSave
		}
		karl += r.Karl[x]
	}
	if karl > 1 || r.Fox[0]+r.Fox[1] > copies || r.Karl[0] == 1 && r.Tricks[0] == 0 || r.Karl[1] == 1 && r.Tricks[1] == 0 {
		return errSave
	}
	if !r.special() && (r.Doko != [2]int{} || r.Fox != [2]int{} || r.Karl != [2]int{}) {
		return errSave
	}
	if r.Score != rowScore(r) {
		return errSave
	}
	return nil
}

func sameRow(a, b row) bool { return a == b }

// validCards: the dealt hands are the doubled pack; the hands, the tricks and the cards laid down hold it once
// more; each list in range.
func (g *state) validCards() error {
	n := g.Set.handSize()
	for p := range places {
		if len(g.Dealt[p]) != n || len(g.Hands[p]) > n+3 {
			return errSave
		}
	}
	if err := cards.CheckCopies(pack(g.Set.NoNines), copies, true, g.Dealt[:]...); err != nil {
		return err
	}
	if len(g.Tricks) > n || len(g.Trick) >= places || len(g.Gave) > 3 || len(g.Back) > 3 ||
		!in(g.Leader, 0, places-1) || !in(g.Turn, 0, places-1) {
		return errSave
	}
	piles := [][]cards.Card{g.Trick, g.Hands[0], g.Hands[1], g.Hands[2], g.Hands[3]}
	if g.Step == stepOffer {
		piles = append(piles, g.Gave)
	}
	for _, t := range g.Tricks {
		if !in(t.Lead, 0, places-1) || !in(t.Win, 0, places-1) || len(t.Cards) != places {
			return errSave
		}
		piles = append(piles, t.Cards)
	}
	return cards.CheckCopies(pack(g.Set.NoNines), copies, true, piles...)
}

// validStep: the health step, the naming step's questions, the type of game and its players, as the steps
// leave them.
func (g *state) validStep(before []row, doneBefore [places]bool) error {
	steps := map[string]bool{stepHealth: true, stepName: true, stepPoor: true, stepOffer: true, stepBack: true,
		stepPlay: true, stepCount: true}
	if !steps[g.Step] || !validKind(g.Kind) || !in(g.Said, 0, places) || !in(g.Solo, -1, places-1) ||
		!in(g.Holder, -1, places-1) || !in(g.Partner, -1, places-1) || !in(g.Poor, -1, places-1) ||
		!in(g.Taker, -1, places-1) || !in(g.Offers, 0, places-2) || !in(g.Clar, 0, 3) {
		return errSave
	}
	for p := range places {
		if !in(g.Res[p], 0, 2) || !in(g.Says[p], 0, 5) {
			return errSave
		}
	}
	// Forced: a compulsory solo forced at this deal; the questions of the reservations. Both as they stood before
	// this game: at the count the list and the solos done hold this game already.
	keepList, keepDone := g.List, g.Done
	g.List, g.Done = before, doneBefore
	f, want := g.forcedSolo(), g.questions()
	g.List, g.Done = keepList, keepDone
	if g.Forced != (f >= 0) {
		return errSave
	}
	if g.Forced {
		if g.Said != 0 || g.Res != [places]int{} || len(g.Qs) != 1 || g.Qs[0] != (question{P: f, Ask: askForced}) ||
			g.Asked != 0 || g.Step == stepHealth || g.Step != stepName && (g.Type != typeSolo || g.Solo != f) {
			return errSave
		}
	} else {
		// The health step: answers from the dealer's left, in order.
		for i := range places {
			p := (g.Dealer + 1 + i) % places
			if (i < g.Said) != (g.Res[p] != 0) {
				return errSave
			}
		}
		if g.Step == stepHealth {
			if g.Said == places || len(g.Qs) != 0 || g.Asked != 0 {
				return errSave
			}
		} else {
			if g.Said != places || len(g.Qs) != len(want) || g.Type == typeNormal && len(want) != 0 ||
				g.Type != typeNormal && !in(g.Asked, 0, len(want)-1) || g.Type == typeNormal && g.Asked != 0 {
				return errSave
			}
			for i := range want {
				if g.Qs[i] != want[i] {
					return errSave
				}
			}
		}
	}
	var q question
	if g.Asked < len(g.Qs) {
		q = g.Qs[g.Asked]
	}
	solo, wed, poor := g.Type == typeSolo, g.Type == typeWedding, g.Type == typePoverty
	if !solo && (g.Solo >= 0 || g.Duty || g.Kind != kindNormal) || !wed && (g.Holder >= 0 || g.Clar > 0 || g.Partner >= 0) ||
		!poor && (g.Poor >= 0 || g.Taker >= 0 || g.Offers > 0 || len(g.Gave) > 0 || len(g.Back) > 0) ||
		g.Silent && g.Type != typeNormal {
		return errSave
	}
	switch g.Type {
	case "":
		if g.Step != stepHealth && g.Step != stepName {
			return errSave
		}
	case typeNormal:
		silent := false
		for p := range places {
			silent = silent || g.clubQueens(p) == copies
		}
		if g.Silent != silent || g.Step != stepPlay && g.Step != stepCount {
			return errSave
		}
	case typeSolo:
		duty := g.Forced || q.Ask == askDuty || q.Ask == askName && g.Set.Duty && !doneBefore[g.Solo]
		if !isSoloKind(g.Kind) || q.P != g.Solo || q.Ask == askPoverty || g.Duty != duty ||
			g.Step != stepPlay && g.Step != stepCount {
			return errSave
		}
	case typeWedding:
		if q != (question{P: g.Holder, Ask: askName}) || g.clubQueens(g.Holder) != copies ||
			g.Step != stepPlay && g.Step != stepCount {
			return errSave
		}
	case typePoverty:
		if q.P != g.Poor || q.Ask != askName && q.Ask != askPoverty || !g.Set.Poverty ||
			trumps(kindNormal, g.Dealt[g.Poor]) > 3 || g.Step == stepHealth || g.Step == stepName {
			return errSave
		}
		taken := g.Step != stepPoor && g.Step != stepOffer
		if taken != (g.Taker >= 0) || g.Step == stepPoor && (len(g.Gave) != 0 || g.Offers != 0) ||
			g.Step != stepPoor && len(g.Gave) != 3 || (g.Step == stepPlay || g.Step == stepCount) != (len(g.Back) == 3) ||
			len(g.Back) != 0 && len(g.Back) != 3 {
			return errSave
		}
		if taken && (g.Taker == g.Poor || g.Offers != (g.Taker-g.Poor-1+places)%places) {
			return errSave
		}
		if len(g.Gave) == 3 && (!cards.HasAll(g.Dealt[g.Poor], g.Gave) ||
			trumps(kindNormal, g.Gave) != trumps(kindNormal, g.Dealt[g.Poor])) {
			return errSave
		}
		if len(g.Back) == 3 && !cards.HasAll(append(append([]cards.Card{}, g.Dealt[g.Taker]...), g.Gave...), g.Back) {
			return errSave
		}
	default:
		return errSave
	}
	// The announcements: each party's is the highest of its players'; none before the game is clear, none
	// without the nines; a late reply is Re or Kontra and nothing more, and answers the other party's announcement.
	var ann [2]int
	for p := range places {
		if g.Says[p] > 0 {
			ann[g.party(p)] = max(ann[g.party(p)], g.Says[p])
		}
	}
	clear := (g.Step == stepPlay || g.Step == stepCount) && (g.Type != typeWedding || g.Clar > 0)
	if g.Ann != ann || !clear && ann != [2]int{} || g.Set.NoNines && ann != [2]int{} {
		return errSave
	}
	for x := range 2 {
		if g.Late[x] && (ann[x] != 1 || ann[1-x] == 0) {
			return errSave
		}
	}
	return nil
}

// validPlay: the hands at the start of play from the dealt ones (poverty: the three cards each way); every trick
// played again: its leader, each card held and allowed, its taker; the wedding's partner; the hands now.
func (g *state) validPlay() error {
	var hands [places][]cards.Card
	for p := range places {
		hands[p] = append([]cards.Card{}, g.Dealt[p]...)
	}
	play := g.Step == stepPlay || g.Step == stepCount
	if g.Type == typePoverty {
		if len(g.Gave) == 3 {
			hands[g.Poor] = minus(hands[g.Poor], g.Gave)
		}
		if g.Taker >= 0 {
			hands[g.Taker] = append(hands[g.Taker], g.Gave...)
		}
		if len(g.Back) == 3 {
			hands[g.Taker] = minus(hands[g.Taker], g.Back)
			hands[g.Poor] = append(hands[g.Poor], g.Back...)
		}
	}
	if !play {
		if len(g.Tricks) != 0 || len(g.Trick) != 0 || g.Leader != g.left() || g.Turn != g.left() || len(g.Calls) != 0 {
			return errSave
		}
		return sameHands(hands, g.Hands)
	}
	lead := g.left()
	if g.Duty {
		lead = g.Solo
	}
	clar, partner := 0, -1
	n := g.Set.handSize()
	if g.Step == stepCount && len(g.Tricks) != n || g.Step == stepPlay && len(g.Tricks) == n {
		return errSave
	}
	// The announcements said again where they were made, each by the live game's own check (a save of 0.7.3
	// has no Calls: its announcements pass by validStep's checks alone).
	s := &state{Set: g.Set, Step: stepPlay, Type: g.Type, Kind: g.Kind, Solo: g.Solo, Holder: g.Holder, Partner: -1,
		Poor: g.Poor, Taker: g.Taker, Dealt: g.Dealt}
	played, said := 0, 0
	say := func() error {
		for ; said < len(g.Calls) && g.Calls[said].At == played; said++ {
			c := g.Calls[said]
			if !in(c.P, 0, places-1) {
				return errSave
			}
			s.Hands, s.Clar, s.Partner = hands, clar, partner
			late, err := s.sayCheck(c.P, c.K)
			if err != nil {
				return errSave
			}
			s.say(c.P, c.K, late)
		}
		return nil
	}
	follow := func(lead int, cs []cards.Card) error {
		for j, c := range cs {
			if err := say(); err != nil {
				return err
			}
			played++
			p := (lead + j) % places
			if !cards.Has(hands[p], c) || !cards.Has(legal(g.Kind, hands[p], cs[:j]), c) {
				return errSave
			}
			cards.Remove(&hands[p], c)
		}
		return nil
	}
	for i, t := range g.Tricks {
		if t.Lead != lead {
			return errSave
		}
		if err := follow(t.Lead, t.Cards); err != nil {
			return err
		}
		w := taker(g.Kind, g.Set.Second, t.Lead, t.Cards)
		if t.Win != w {
			return errSave
		}
		if g.Type == typeWedding && clar == 0 {
			switch {
			case w != g.Holder:
				clar, partner = i+1, w
			case i+1 == 3:
				clar = 3
			}
		}
		lead = w
	}
	if g.Leader != lead || g.Turn != (lead+len(g.Trick))%places || g.Step == stepCount && len(g.Trick) != 0 {
		return errSave
	}
	if err := follow(lead, g.Trick); err != nil {
		return err
	}
	if err := say(); err != nil {
		return err
	}
	if g.Calls != nil && (said != len(g.Calls) || s.Ann != g.Ann || s.Late != g.Late || s.Says != g.Says) {
		return errSave
	}
	if g.Clar != clar || g.Partner != partner {
		return errSave
	}
	return sameHands(hands, g.Hands)
}

// sameHands: each place holds the same cards, in any order.
func sameHands(a, b [places][]cards.Card) error {
	for p := range places {
		if len(a[p]) != len(b[p]) || !cards.HasAll(a[p], b[p]) {
			return errSave
		}
	}
	return nil
}
