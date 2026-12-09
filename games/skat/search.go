package skat

import "gamespaper/kit/cards"

// sim: one deal with every hand open, for the tablet's search. A move takes a card out of a hand and onto the
// trick; undo puts it back, so the search makes no copies on its way down.
type sim struct {
	kind   string
	decl   int // -1 in Ramsch
	hands  [places][]cards.Card
	trick  [places]cards.Card
	n      int // cards on the trick
	leader int
	pts    [places]int
	took   [places]bool
	plies  int // rollout steps played (work)
}

// newSim: the deal as it stands, with the sampled hands; the Skat's points go to the declarer.
func newSim(k know, hands [places][]cards.Card, skat []cards.Card) *sim {
	s := &sim{kind: k.game.Kind, decl: k.declarer, leader: k.leader}
	if k.ramsch {
		s.decl = -1
	}
	for q := range places {
		s.hands[q] = append(make([]cards.Card, 0, handSize+2), hands[q]...)
	}
	for _, t := range k.tricks {
		s.pts[t.Win] += points(t.Cards)
		s.took[t.Win] = true
	}
	if s.decl >= 0 {
		s.pts[s.decl] += points(skat)
	}
	s.n = copy(s.trick[:], k.trick)
	return s
}

func (s *sim) turn() int { return (s.leader + s.n) % places }

// undo holds what a move changed.
type undo struct {
	p, at  int
	c      cards.Card
	trick  [places]cards.Card
	n      int
	leader int
	pts    [places]int
	took   [places]bool
}

// move plays card c of the place in turn.
func (s *sim) move(c cards.Card) undo {
	p := s.turn()
	h := s.hands[p]
	at := cards.Index(h, c)
	u := undo{p: p, at: at, c: c, trick: s.trick, n: s.n, leader: s.leader, pts: s.pts, took: s.took}
	h[at] = h[len(h)-1]
	s.hands[p] = h[:len(h)-1]
	s.trick[s.n] = c
	s.n++
	if s.n == places {
		w := (s.leader + best(s.kind, s.trick[:])) % places
		s.pts[w] += points(s.trick[:])
		s.took[w] = true
		s.leader, s.n = w, 0
	}
	return u
}

func (s *sim) back(u undo) {
	h := s.hands[u.p][:len(s.hands[u.p])+1]
	h[len(h)-1] = h[u.at]
	h[u.at] = u.c
	s.hands[u.p] = h
	s.trick, s.n, s.leader, s.pts, s.took = u.trick, u.n, u.leader, u.pts, u.took
}

func (s *sim) done() bool {
	return s.n == 0 && len(s.hands[0]) == 0 && len(s.hands[1]) == 0 && len(s.hands[2]) == 0
}

// final: the search's value of an ended play: the declarer's card points; in null 120 when the declarer took
// no trick, else 0.
func (s *sim) final() int {
	if s.kind == kindNull {
		if s.took[s.decl] {
			return 0
		}
		return 120
	}
	return s.pts[s.decl]
}

// search: the value of the deal with best play on both sides (the declarer the most, the defenders the least),
// alpha-beta. When budget runs out the deal is played out with the plain card (rollout).
func (s *sim) search(alpha, beta int, budget *int) int {
	if s.kind == kindNull && s.took[s.decl] {
		return 0
	}
	if s.done() {
		return s.final()
	}
	if *budget <= 0 {
		return s.rollout()
	}
	*budget--
	p := s.turn()
	var buf [12]cards.Card
	ms := legalInto(buf[:0], s.kind, s.hands[p], s.trick[:s.n])
	maxi := p == s.decl
	bestV := 1000
	if maxi {
		bestV = -1
	}
	for i, c := range ms {
		if i > 0 && *budget <= 0 {
			break
		}
		u := s.move(c)
		v := s.search(alpha, beta, budget)
		s.back(u)
		if maxi {
			bestV = max(bestV, v)
			alpha = max(alpha, v)
		} else {
			bestV = min(bestV, v)
			beta = min(beta, v)
		}
		if alpha >= beta {
			break
		}
	}
	return bestV
}

// rollout: the rest of the deal played with the plain card on a copy; the search's value of its end.
func (s *sim) rollout() int {
	c := s.copy()
	c.playOut()
	s.plies += c.plies
	return c.final()
}

func (s *sim) copy() *sim {
	c := *s
	for q := range places {
		c.hands[q] = append(make([]cards.Card, 0, handSize+2), s.hands[q]...)
	}
	c.plies = 0
	return &c
}

func (s *sim) playOut() {
	for !s.done() {
		if s.kind == kindNull && s.decl >= 0 && s.took[s.decl] {
			return
		}
		p := s.turn()
		s.move(greedy(s.kind, s.decl, p, s.hands[p], s.trick[:s.n], s.leader))
		s.plies++
	}
}

// rate: what an ended search is worth to place me: a won game first, then card points.
func (s *sim) rate(me, v int) int {
	if s.kind == kindNull {
		if (v == 120) == (me == s.decl) {
			return 1000
		}
		return 0
	}
	if me == s.decl {
		if v >= 61 {
			return 1000 + v
		}
		return v
	}
	if v < 61 {
		return 1000 + 120 - v
	}
	return 120 - v
}
