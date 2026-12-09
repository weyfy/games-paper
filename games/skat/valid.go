package skat

import (
	"errors"
	"reflect"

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
	g.rnd = cards.Reseed()
	return g, nil
}

var errSave = errors.New("bad save")

func in(x, lo, hi int) bool { return x >= lo && x <= hi }

// valid tests a loaded game: the list row by row (each score worked out again), every card once, the deal's
// step with its sizes, the bidding's state, the tricks and their takers.
func (g *state) valid() error {
	if !g.Set.ok() || len(g.List) > g.Set.Deals {
		return errSave
	}
	if err := g.validList(); err != nil {
		return err
	}
	if g.Over != (len(g.List) == g.Set.Deals) || g.Over && g.Step != stepCount {
		return errSave
	}
	dealNo := len(g.List)
	if g.Step == stepCount {
		dealNo--
	}
	if dealNo < 0 || g.Dealer != (places-1+dealNo)%places {
		return errSave
	}
	if err := g.validCards(); err != nil {
		return err
	}
	if err := g.validStep(); err != nil {
		return err
	}
	if g.Step != stepCount && g.Ready != [2]bool{} {
		return errSave
	}
	if g.Step == stepCount && !reflect.DeepEqual(g.List[len(g.List)-1], g.rowNow2()) {
		return errSave
	}
	return nil
}

// rowNow2: the row the state at the count makes (its Bock read before the row joined the list).
func (g *state) rowNow2() row {
	keep := g.List
	g.List = g.List[:len(g.List)-1]
	r := g.rowNow()
	g.List = keep
	return r
}

// validList: each row's fields in range and its score as rowScore makes it; the Bock deals as the rows owe them.
func (g *state) validList() error {
	q := 0
	for i, r := range g.List {
		if r.Dealer != (places-1+i)%places || r.Decl < -1 || r.Decl >= places || !in(r.Kontra, 0, 2) ||
			r.Kontra > 0 && (!g.Set.Kontra || r.Decl < 0) || r.Ramsch && (!g.Set.Ramsch || r.Decl >= 0) {
			return errSave
		}
		sum := 0
		for p := range places {
			if !in(r.Pts[p], 0, 120) || r.Pts[p] > 0 && !r.Took[p] && !(p == r.Decl) {
				return errSave
			}
			sum += r.Pts[p]
		}
		switch {
		case r.Decl >= 0:
			d := r.Game
			if d.normal() != d || !d.allowed(!d.Hand) || !isBid(r.Bid) || sum > 120 {
				return errSave
			}
			if d.Kind == kindNull && (r.Mat != 0 || nullValue(d.Hand, d.Ouvert) < r.Bid) {
				return errSave
			}
			if d.Kind == kindGrand && !in(r.Mat, 1, 4) || suitOf(d.Kind) >= 0 && !in(r.Mat, 1, 11) {
				return errSave
			}
		case r.Ramsch:
			if r.Game != (game{Kind: kindGrand}) || r.Bid != 0 || r.Mat != 0 || r.With || sum != 120 {
				return errSave
			}
		default:
			if r.Game != (game{}) || r.Bid != 0 || r.Mat != 0 || r.With || sum != 0 || r.Took != [places]bool{} {
				return errSave
			}
		}
		if r.Bock != (q > 0) {
			return errSave
		}
		if q > 0 {
			q--
		}
		if g.Set.Bock && bockAfter(r) {
			q += bockRun
		}
		if r.Score != rowScore(r) {
			return errSave
		}
	}
	return nil
}

// validCards: the hands, the Skat, the tricks hold the 32 cards once; the hands at the deal are ten each, and
// each place holds and played only its own dealt cards (the declarer, or a Ramsch player, also the Skat's).
func (g *state) validCards() error {
	piles := []([]cards.Card){g.Skat, g.Trick}
	for p := range places {
		piles = append(piles, g.Hands[p])
		if len(g.Dealt[p]) != handSize {
			return errSave
		}
	}
	if len(g.Tricks) > handSize || len(g.Trick) >= places || !in(g.Leader, 0, places-1) || !in(g.Turn, 0, places-1) {
		return errSave
	}
	for _, t := range g.Tricks {
		if !in(t.Lead, 0, places-1) || len(t.Cards) != places || t.Win != taker(g.kind(), t.Lead, t.Cards) {
			return errSave
		}
		piles = append(piles, t.Cards)
	}
	if err := cards.Check(cards.Deck32(), true, piles...); err != nil {
		return err
	}
	if err := cards.Check(cards.Deck32(), false, g.Dealt[0], g.Dealt[1], g.Dealt[2]); err != nil {
		return err
	}
	skat := g.dealtSkat()
	var played [places][]cards.Card
	for _, t := range g.Tricks {
		for j, c := range t.Cards {
			played[(t.Lead+j)%places] = append(played[(t.Lead+j)%places], c)
		}
	}
	for j, c := range g.Trick {
		played[(g.Leader+j)%places] = append(played[(g.Leader+j)%places], c)
	}
	for p := range places {
		for _, c := range append(append([]cards.Card{}, g.Hands[p]...), played[p]...) {
			mayHaveSkat := p == g.Declarer && g.Picked || g.Ramsch
			if !cards.Has(g.Dealt[p], c) && !(mayHaveSkat && cards.Has(skat, c)) {
				return errSave
			}
		}
		if len(g.Hands[p])+len(played[p]) < handSize || len(g.Hands[p])+len(played[p]) > handSize+skatSize {
			return errSave
		}
	}
	// Each follower followed the group led while it held one. A place plays one card per trick, so what it
	// held at trick n is its hand now plus the cards it played from trick n on.
	follows := func(n, lead int, trick []cards.Card) bool {
		for j := 1; j < len(trick); j++ {
			p, led := (lead+j)%places, group(g.kind(), trick[0])
			if group(g.kind(), trick[j]) == led {
				continue
			}
			for _, c := range append(append([]cards.Card{}, g.Hands[p]...), played[p][n+1:]...) {
				if group(g.kind(), c) == led {
					return false
				}
			}
		}
		return true
	}
	for n, t := range g.Tricks {
		if !follows(n, t.Lead, t.Cards) {
			return errSave
		}
	}
	if !follows(len(g.Tricks), g.Leader, g.Trick) {
		return errSave
	}
	return nil
}

// validStep: the state of the step: who holds how many cards, the bidding, the declaration, the play.
func (g *state) validStep() error {
	sizes := func(skat int, holder int) bool {
		if len(g.Skat) != skat || len(g.Tricks) > 0 || len(g.Trick) > 0 {
			return false
		}
		for p := range places {
			want := handSize
			if p == holder {
				want = handSize + skatSize
			}
			if len(g.Hands[p]) != want {
				return false
			}
		}
		return true
	}
	if !in(g.Kontra, 0, 2) || g.Kontra > 0 && !g.Set.Kontra || g.Ramsch && !g.Set.Ramsch || !in(g.Pushes, 0, places) ||
		!in(g.Asked, 0, places-1) {
		return errSave
	}
	if g.Bid != 0 && !isBid(g.Bid) || !in(g.Declarer, -1, places-1) || g.Ramsch && g.Declarer >= 0 {
		return errSave
	}
	for p := range places {
		if g.Said[p] != 0 && (!isBid(g.Said[p]) || g.Said[p] > g.Bid) {
			return errSave
		}
	}
	if g.Declared {
		d := g.Game
		if g.Declarer < 0 || d.normal() != d || !d.allowed(g.Picked) || d.Hand == g.Picked ||
			d.Kind == kindNull && nullValue(d.Hand, d.Ouvert) < g.Bid {
			return errSave
		}
	} else if g.Ramsch && g.Game != (game{Kind: kindGrand}) || !g.Ramsch && g.Game != (game{}) || g.Kontra > 0 {
		return errSave
	}
	if g.Declarer >= 0 && g.Bid == 0 || g.Declarer < 0 && (g.Picked || g.Declared) {
		return errSave
	}
	if g.Step != stepKontra && g.Step != stepPlay && g.Step != stepCount && (g.Kontra > 0 || g.Asked > 0) {
		return errSave
	}
	switch g.Step {
	case stepBid:
		if g.Declarer >= 0 || g.Ramsch || !sizes(skatSize, -1) || !g.validBidding() {
			return errSave
		}
	case stepSkat:
		if g.Declarer < 0 || g.Picked || g.Declared || !sizes(skatSize, -1) {
			return errSave
		}
	case stepPut:
		if g.Declarer < 0 || !g.Picked || g.Declared || !sizes(0, g.Declarer) {
			return errSave
		}
	case stepDeclare:
		if g.Declarer < 0 || g.Declared || !sizes(skatSize, -1) {
			return errSave
		}
	case stepKontra:
		if !g.Set.Kontra || !g.Declared || !in(g.Kontra, 0, 1) || g.Kontra == 0 && !in(g.Asked, 0, len(g.defenders())-1) ||
			g.Kontra == 1 && !in(g.Asked, 0, len(g.defenders())-1) || !sizes(skatSize, -1) {
			return errSave
		}
	case stepPush:
		if !g.Ramsch || !in(g.Pushes, 0, places-1) {
			return errSave
		}
		h := (g.fore() + g.Pushes) % places
		if !sizes(skatSize, -1) && !sizes(0, h) {
			return errSave
		}
	case stepPlay:
		if !g.Declared && !(g.Ramsch && g.Pushes == places) || len(g.Tricks) == handSize || g.decided() ||
			len(g.Skat) != skatSize || g.Turn != (g.Leader+len(g.Trick))%places || !g.validLeads() {
			return errSave
		}
	case stepCount:
		if len(g.List) == 0 || len(g.Trick) != 0 || !g.validLeads() {
			return errSave
		}
	default:
		return errSave
	}
	return nil
}

// validLeads: forehand led the first trick; each trick's taker led the next.
func (g *state) validLeads() bool {
	lead := g.fore()
	for _, t := range g.Tricks {
		if t.Lead != lead {
			return false
		}
		lead = t.Win
	}
	return g.Leader == lead
}

// validBidding: the bidding's pair is one the order allows, and the passes fit it.
func (g *state) validBidding() bool {
	f, m, r := g.fore(), g.middle(), g.rear()
	if g.Pending && (g.Answerer < 0 || g.Bid == 0) {
		return false
	}
	switch {
	case g.Asker == m && g.Answerer == f:
		return g.Passed == [places]bool{}
	case g.Asker == r && (g.Answerer == f || g.Answerer == m):
		other := f + m - g.Answerer
		return g.Passed[other] && !g.Passed[g.Answerer] && !g.Passed[r]
	case g.Asker == f && g.Answerer == -1:
		return g.Passed[m] && g.Passed[r] && !g.Passed[f] && g.Bid == 0
	}
	return false
}
