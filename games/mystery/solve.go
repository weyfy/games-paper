package mystery

import (
	"math/bits"
	"math/rand/v2"
	"slices"
)

// world: where every card is in one possible deal: a place, maxPlaces for the answer, -1 an open card.
type world [nCards]int8

// solver walks through every deal that fits what a place knows: the masks, the hand sizes, one answer card of
// each kind, every count, and no wrong final answer. It stops after limit steps.
type solver struct {
	k       *know
	dom     poss
	loc     world
	room    [maxPlaces + 1]int // the cards a place still takes; the answer counts by kind in done
	done    [kinds]bool
	can     [maxPlaces]int // the cards not yet placed that may still go to a place
	ansLeft [kinds]int     // the cards of a kind not yet placed that may still be the answer
	qs      []con
	byCard  [nCards][]int
	order   []int
	steps   int
	limit   int
	stopped bool // the limit was hit
	rnd     *rand.Rand
	leaf    func(w *world) bool
}

type con struct {
	to, count, have, left int
}

// walk calls leaf for each possible deal, in a random order of choices when rnd is set, until leaf says
// stop or the limit is hit. It reports whether the walk saw every deal.
func (k *know) walk(m poss, limit int, rnd *rand.Rand, leaf func(w *world) bool) bool {
	s := &solver{k: k, dom: m, limit: limit, rnd: rnd, leaf: leaf}
	for p := range k.P {
		s.room[p] = k.H
	}
	for c := range nCards {
		s.loc[c] = -1
	}
	for _, e := range k.Log {
		if !e.question() {
			continue
		}
		q := con{to: e.To, count: e.Count}
		for _, c := range e.Ask {
			if m[c]&(1<<e.To) != 0 {
				q.left++
			}
			s.byCard[c] = append(s.byCard[c], len(s.qs))
		}
		s.qs = append(s.qs, q)
	}
	for _, q := range s.qs {
		if q.left < q.count {
			return true
		}
	}
	for c := range nCards {
		for p := range k.P {
			if m[c]&(1<<p) != 0 {
				s.can[p]++
			}
		}
		if m[c]&ansBit != 0 {
			s.ansLeft[kindOf(c)]++
		}
	}
	for c := range nCards {
		switch {
		case m[c] == 0:
			if !slices.Contains(k.Open, c) {
				return true
			}
		case bits.OnesCount8(m[c]) == 1:
			if !s.put(c, sure(m[c])) {
				return true
			}
		default:
			s.order = append(s.order, c)
		}
	}
	// the fewest choices first, and of those the cards in the most questions, so dead branches end early
	slices.SortStableFunc(s.order, func(a, b int) int {
		if d := bits.OnesCount8(m[a]) - bits.OnesCount8(m[b]); d != 0 {
			return d
		}
		return len(s.byCard[b]) - len(s.byCard[a])
	})
	s.step(0)
	return !s.stopped
}

// put places card c (maxPlaces: in the answer) if the rules allow it, and reports whether they did.
func (s *solver) put(c, at int) bool {
	if at == maxPlaces {
		if s.done[kindOf(c)] {
			return false
		}
		s.done[kindOf(c)] = true
	} else {
		if s.room[at] == 0 {
			return false
		}
		s.room[at]--
	}
	s.loc[c] = int8(at)
	s.count(c, -1)
	ok := true
	// a place must still find cards for its room, and a kind its answer card, or the branch is dead
	for p := range s.k.P {
		if s.dom[c]&(1<<p) != 0 && s.can[p] < s.room[p] {
			ok = false
		}
	}
	if kd := kindOf(c); s.dom[c]&ansBit != 0 && !s.done[kd] && s.ansLeft[kd] == 0 {
		ok = false
	}
	for _, i := range s.byCard[c] {
		q := &s.qs[i]
		if s.dom[c]&(1<<q.to) != 0 {
			q.left--
		}
		if at == q.to {
			q.have++
		}
		if q.have > q.count || q.have+q.left < q.count {
			ok = false
		}
	}
	if ok && at == maxPlaces {
		ok = !s.badGuess()
	}
	if !ok {
		s.take(c)
	}
	return ok
}

// count adds d to the counts of where card c may still go.
func (s *solver) count(c, d int) {
	for p := range s.k.P {
		if s.dom[c]&(1<<p) != 0 {
			s.can[p] += d
		}
	}
	if s.dom[c]&ansBit != 0 {
		s.ansLeft[kindOf(c)] += d
	}
}

func (s *solver) take(c int) {
	at := int(s.loc[c])
	s.count(c, 1)
	for _, i := range s.byCard[c] {
		q := &s.qs[i]
		if s.dom[c]&(1<<q.to) != 0 {
			q.left++
		}
		if at == q.to {
			q.have--
		}
	}
	if at == maxPlaces {
		s.done[kindOf(c)] = false
	} else {
		s.room[at]++
	}
	s.loc[c] = -1
}

func (s *solver) badGuess() bool {
	for _, e := range s.k.Log {
		if e.question() {
			continue
		}
		all := true
		for _, c := range e.Guess {
			if s.loc[c] != maxPlaces {
				all = false
			}
		}
		if all {
			return true
		}
	}
	return false
}

// step places the cards from order[i] on; false stops the walk.
func (s *solver) step(i int) bool {
	s.steps++
	if s.steps > s.limit {
		s.stopped = true
		return false
	}
	if i == len(s.order) {
		w := s.loc
		return s.leaf(&w)
	}
	c := s.order[i]
	var ats [maxPlaces + 1]int
	n := 0
	for at := 0; at <= maxPlaces; at++ {
		if s.dom[c]&(1<<at) != 0 {
			ats[n] = at
			n++
		}
	}
	if s.rnd != nil {
		s.rnd.Shuffle(n, func(a, b int) { ats[a], ats[b] = ats[b], ats[a] })
	}
	for _, at := range ats[:n] {
		if !s.put(c, at) {
			continue
		}
		goOn := s.step(i + 1)
		s.take(c)
		if !goOn {
			return false
		}
	}
	return true
}

// exact: for each card the places it may be in some possible deal, and the number of deals; complete false
// when the limit came first.
func (k *know) exact(m poss, limit int) (poss, int, bool) {
	var u poss
	n := 0
	done := k.walk(m, limit, nil, func(w *world) bool {
		n++
		for c, at := range w {
			if at >= 0 {
				u[c] |= 1 << at
			}
		}
		return true
	})
	return u, n, done
}
