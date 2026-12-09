package doppelkopf

import "gamespaper/kit/cards"

// sim: one sampled deal played on with open cards, for the tablet's search. It knows every hand of the sample
// and so every party; a wedding whose partner is still open finds it here as in the game.
type sim struct {
	kind   string
	second bool
	hands  [places][]cards.Card
	trick  [places]cards.Card
	n      int // cards on the trick
	leader int
	turn   int
	re     [places]bool
	holder int // the wedding's holder while the partner is open, -1
	tricks int // tricks played
	total  int
	pts    [2]int // card points taken by Re and Kontra
}

// newSim: the game as place k.me knows it, with the hands of one sample.
func newSim(k know, hands [places][]cards.Card) *sim {
	s := &sim{kind: k.kind, second: k.set.Second, hands: hands, leader: k.leader, holder: -1,
		tricks: len(k.tricks), total: k.set.handSize()}
	var queens [places]int
	look := func(lead int, cs []cards.Card) {
		for j, c := range cs {
			if c == queenClubs {
				queens[(lead+j)%places]++
			}
		}
	}
	for _, t := range k.tricks {
		look(t.Lead, t.Cards)
	}
	look(k.leader, k.trick)
	for p := range places {
		switch k.typ {
		case typeSolo:
			s.re[p] = p == k.solo
		case typePoverty:
			s.re[p] = p == k.poor || p == k.taker
		case typeWedding:
			s.re[p] = k.party[p] == 0
		default:
			s.re[p] = queens[p]+cards.Count(hands[p], queenClubs) > 0
		}
	}
	if k.typ == typeWedding && k.clar == 0 {
		s.holder = k.holder
		for p := range places {
			s.re[p] = p == k.holder
		}
	}
	for _, t := range k.tricks {
		s.pts[s.party(t.Win)] += points(t.Cards)
	}
	s.n = copy(s.trick[:], k.trick)
	s.turn = (s.leader + s.n) % places
	return s
}

func (s *sim) party(p int) int {
	if s.re[p] {
		return 0
	}
	return 1
}

func (s *sim) over() bool { return s.n == 0 && s.tricks == s.total }

// undo: what move changed, for back.
type undo struct {
	c      cards.Card
	i, p   int
	done   bool // the move ended a trick
	leader int
	win    int // the party that took the trick
	pts    int
	holder int
	joined int                // the wedding's partner found by this trick, -1
	full   [places]cards.Card // the trick this move ended: later moves write over it
}

// move plays card c of the place to play.
func (s *sim) move(c cards.Card) undo {
	p := s.turn
	h := s.hands[p]
	i := 0
	for h[i] != c {
		i++
	}
	last := len(h) - 1
	h[i] = h[last]
	s.hands[p] = h[:last]
	s.trick[s.n] = c
	s.n++
	u := undo{c: c, i: i, p: p, leader: s.leader, holder: s.holder, joined: -1}
	if s.n < places {
		s.turn = (p + 1) % places
		return u
	}
	w := (s.leader + best(s.kind, s.second, s.trick[:])) % places
	s.tricks++
	if s.holder >= 0 {
		switch {
		case w != s.holder:
			s.re[w], u.joined, s.holder = true, w, -1
		case s.tricks == 3:
			s.holder = -1
		}
	}
	u.done, u.win, u.pts, u.full = true, s.party(w), points(s.trick[:]), s.trick
	s.pts[u.win] += u.pts
	s.n, s.leader, s.turn = 0, w, w
	return u
}

// back takes move u back.
func (s *sim) back(u undo) {
	if u.done {
		s.pts[u.win] -= u.pts
		if u.joined >= 0 {
			s.re[u.joined] = false
		}
		s.tricks--
		s.leader, s.n, s.trick = u.leader, places, u.full
	}
	s.holder = u.holder
	s.n--
	s.turn = u.p
	h := s.hands[u.p]
	h = h[:len(h)+1]
	h[len(h)-1] = h[u.i]
	h[u.i] = u.c
	s.hands[u.p] = h
}

// mateOf: the plain card's view of the partners in the open deal; while a wedding's partner is open, the
// others do not know each other.
func (s *sim) mateOf(p int) mateFn {
	return func(q int) int {
		switch {
		case q == p:
			return 1
		case s.holder >= 0 && p != s.holder && q != s.holder:
			return -1
		case s.re[q] == s.re[p]:
			return 1
		}
		return 0
	}
}

// search: alpha-beta on Re's card points at the deal's end, Re's players raising it and Kontra's lowering it.
// It looks until ends more tricks are complete, then plays the rest with the plain card (playOut). Each node
// costs one from budget and each played-out card one more; once the budget is spent the search plays out
// and stops.
func (s *sim) search(alpha, beta, ends int, budget *int) int {
	if s.over() {
		return s.pts[0]
	}
	if ends <= 0 || *budget <= 0 {
		return s.playOut(budget)
	}
	*budget--
	var buf [12]cards.Card
	p := s.turn
	ms := legalInto(buf[:0], s.kind, s.hands[p], s.trick[:s.n])
	up := s.re[p]
	top := -1
	for i, c := range ms {
		if cards.Has(ms[:i], c) {
			continue // the second copy plays the same
		}
		u := s.move(c)
		e := ends
		if u.done {
			e--
		}
		v := s.search(alpha, beta, e, budget)
		s.back(u)
		switch {
		case top < 0:
			top = v
		case up && v > top, !up && v < top:
			top = v
		}
		if up {
			alpha = max(alpha, v)
		} else {
			beta = min(beta, v)
		}
		if alpha >= beta || *budget <= 0 {
			break
		}
	}
	return top
}

// playOut plays the deal to its end with the plain card, takes it all back and gives Re's card points.
func (s *sim) playOut(budget *int) int {
	var us [places * 12]undo
	n := 0
	for !s.over() {
		p := s.turn
		c := pick(s.kind, s.second, s.hands[p], s.trick[:s.n], s.leader, p, s.mateOf(p))
		us[n] = s.move(c)
		n++
	}
	v := s.pts[0]
	*budget -= n
	for n > 0 {
		n--
		s.back(us[n])
	}
	return v
}

// rate: what a deal's end with Re's card points v is worth to party x: a win by the announcements' goal counts
// far above card points.
func (s *sim) rate(ann [2]int, x, v int) int {
	own := v
	if x == 1 {
		own = 240 - v
	}
	pts, all, one := goal(ann, x)
	win := own >= pts
	switch {
	case all:
		win = own == 240
	case one:
		win = own > 0
	}
	if win {
		return 1000 + own
	}
	return own
}
