package canasta

import (
	"math/rand/v2"
	"sort"
)

// The tablet's seat, at three levels. It plays from know alone, never from the other hand or the stock.
//
//   - Level 1 takes the pile only when its top fits a meld on the table or the pile is large, melds whatever
//     it can as soon as it can (pairs with wild cards too), and discards its cheapest single card without
//     looking at the other side.
//   - Level 2 takes the pile whenever it may, keeps pairs in hand to take the pile with, spends wild cards to
//     finish canastas, discards black threes first and avoids feeding the other side's melds.
//   - Level 3 plays as level 2 and remembers the cards in the pile: it weighs the pile before it takes it,
//     discards ranks it knows are scarce for the other side, and freezes a rich pile with a wild card.
//
// The work is counted, not timed: each plan tried and each node of the first-meld search adds one, and the
// search stops at capWork(level).

func capWork(lv int) int { return [...]int{0, 3_000, 20_000, 60_000}[lv] }

// reserve: the work the first-meld search leaves for checking and trimming the plan it found.
const reserve = 200

// decide: the tablet's next action at level lv. work, when not nil, gets the work done.
func decide(k know, lv int, rnd *rand.Rand, work *int) action {
	if work == nil {
		work = new(int)
	}
	if lv < 3 {
		k.Pile = nil // the lower levels do not remember the pile
	}
	b := &brain{k: k, lv: lv, rnd: rnd, work: work, cap: capWork(lv), n: k.counts()}
	if k.Step == stepDraw {
		return b.drawOrTake()
	}
	if gs := b.melds(); gs != nil {
		return action{Meld: gs}
	}
	return action{Discard: kindName(b.discard())}
}

type brain struct {
	k    know
	lv   int
	rnd  *rand.Rand
	work *int
	cap  int
	n    [kJoker + 1]int
}

func (b *brain) spend() bool {
	if *b.work >= b.cap {
		return false
	}
	*b.work++
	return true
}

func g1(k, n, two, jk int) group { return group{K: kindName(k), N: n, Two: two, Joker: jk} }

// drawOrTake: take the pile when it pays, else draw.
func (b *brain) drawOrTake() action {
	k := b.k
	takes := b.takes()
	if len(takes) == 0 {
		return action{Draw: true}
	}
	best := takes[0]
	if k.MustTake {
		return action{Take: &best}
	}
	switch b.lv {
	case 1:
		if findMeld(k.S.Melds, k.S.Top.kind()) >= 0 {
			return action{Take: &best}
		}
		return action{Draw: true}
	case 2:
		if findMeld(k.S.Melds, k.S.Top.kind()) >= 0 || k.S.Pile >= 3 {
			return action{Take: &best}
		}
		return action{Draw: true}
	}
	// Level 3 weighs the pile it remembers: cards that fit its melds and pairs, wild cards, and the plain
	// count of cards; a small pile of junk late in the hand is left.
	gain := 0
	for _, c := range k.Pile[:len(k.Pile)-1] {
		switch {
		case c.wild():
			gain += 30
		case c.black3():
			gain -= 5
		case c.red3():
			gain += 100
		case findMeld(k.S.Melds, c.kind()) >= 0 || b.n[c.kind()] >= 1:
			gain += 10 + c.value()
		default:
			gain += 2
		}
	}
	if gain >= 0 || k.Stock < 6 {
		return action{Take: &best}
	}
	return action{Draw: true}
}

// takes: the legal ways to take the pile, best first: few wild cards spent, many natural cards melded.
func (b *brain) takes() [][]group {
	k := b.k
	s := k.S
	if pileBlock(s) != "" {
		return nil
	}
	r := s.Top.kind()
	nat := b.n[r]
	var bases [][]group
	if findMeld(s.Melds, r) >= 0 {
		bases = append(bases, []group{})
		if nat > 0 {
			bases = append(bases, []group{g1(r, nat, 0, 0)})
		}
	}
	if nat >= 2 {
		bases = append(bases, []group{g1(r, nat, 0, 0)}, []group{g1(r, 2, 0, 0)})
	}
	if nat >= 1 && !frozenFor(s) {
		if b.n[kTwo] > 0 {
			bases = append(bases, []group{g1(r, nat, 1, 0)})
		}
		if b.n[kJoker] > 0 {
			bases = append(bases, []group{g1(r, nat, 0, 1)})
		}
	}
	var out [][]group
	for _, base := range bases {
		if !b.spend() {
			break
		}
		gs := base
		if !s.down() {
			used := [kJoker + 1]int{}
			v := s.Top.value()
			for _, gr := range base {
				used[r] += gr.N
				used[kTwo] += gr.Two
				used[kJoker] += gr.Joker
				v += gr.N*cardOfKind(r).value() + 20*gr.Two + 50*gr.Joker
			}
			extra := b.first(s.Need-v, used, r)
			if extra == nil && v < s.Need {
				continue
			}
			gs = append(append([]group{}, base...), extra...)
		}
		if _, _, err := checkTake(s, gs); err == nil {
			out = append(out, gs)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return wildsIn(out[i]) < wildsIn(out[j]) })
	return out
}

func wildsIn(gs []group) int {
	n := 0
	for _, gr := range gs {
		n += gr.Two + gr.Joker
	}
	return n
}

// cardOfKind: a playing card of kind k (any suit), to read its value.
func cardOfKind(k int) card {
	switch k {
	case kJoker:
		return joker
	case kAce:
		return card(0)
	case kThree:
		return card(2) // the three of spades
	}
	return card(k - 1)
}

// first: groups from the hand (beside the cards used and the kind skip) worth at least want, for a first
// meld; nil when none is found within the work. Level 1 melds all it can; the others the fewest cards, the
// fewest wild cards first.
func (b *brain) first(want int, used [kJoker + 1]int, skip int) []group {
	if want <= 0 {
		return []group{}
	}
	type opt struct {
		k, n, two, jk, v int
	}
	twos, jks := b.n[kTwo]-used[kTwo], b.n[kJoker]-used[kJoker]
	var kinds []int
	for kd := 4; kd <= kAce; kd++ {
		if kd != skip && b.n[kd]-used[kd] >= 2 {
			kinds = append(kinds, kd)
		}
	}
	sort.Slice(kinds, func(i, j int) bool { return cardOfKind(kinds[i]).value() > cardOfKind(kinds[j]).value() })
	var best []opt
	bestCost := 1 << 30
	var cur []opt
	var walk func(i, v, tw, jk int)
	walk = func(i, v, tw, jk int) {
		if *b.work >= b.cap-reserve || !b.spend() {
			return
		}
		if v >= want {
			cost := 0
			for _, o := range cur {
				cost += 10*(o.two+o.jk) + o.n
			}
			if b.lv == 1 {
				cost = -cost
			}
			if cost < bestCost {
				bestCost, best = cost, append([]opt{}, cur...)
			}
			if b.lv > 1 {
				return
			}
		}
		if i == len(kinds) {
			return
		}
		kd := kinds[i]
		n := b.n[kd] - used[kd]
		cv := cardOfKind(kd).value()
		for t := 0; t <= min(3, tw); t++ {
			for j := 0; j <= min(3-t, jk); j++ {
				if n+t+j < 3 {
					continue
				}
				cur = append(cur, opt{kd, n, t, j, n*cv + 20*t + 50*j})
				walk(i+1, v+n*cv+20*t+50*j, tw-t, jk-j)
				cur = cur[:len(cur)-1]
			}
		}
		walk(i+1, v, tw, jk) // without this kind last: a meld is found early, before the work runs out
	}
	walk(0, 0, twos, jks)
	if best == nil {
		return nil
	}
	out := []group{}
	for _, o := range best {
		out = append(out, g1(o.k, o.n, o.two, o.jk))
	}
	return out
}

// melds: what to lay now, or nil to discard.
func (b *brain) melds() []group {
	k := b.k
	s := k.S
	if gs := b.goOut(); gs != nil {
		return gs
	}
	if !s.down() {
		gs := b.first(s.Need, [kJoker + 1]int{}, 0)
		if gs == nil || len(gs) == 0 {
			return nil
		}
		return b.fit(gs)
	}
	var gs []group
	twos, jks := b.n[kTwo], b.n[kJoker]
	for kd := 4; kd <= kAce; kd++ {
		n := b.n[kd]
		i := findMeld(s.Melds, kd)
		switch {
		case n == 0:
		case i >= 0:
			gs = append(gs, g1(kd, n, 0, 0))
		case n >= 3:
			gs = append(gs, g1(kd, n, 0, 0))
		case n == 2 && b.lv == 1 && twos+jks > 0:
			t := min(1, twos)
			gs = append(gs, g1(kd, 2, t, 1-t))
			twos -= t
			jks -= 1 - t
		}
	}
	// Wild cards: level 1 lays a spare one anywhere; the others finish canastas with them.
	if twos+jks > 0 {
		gs = b.wilds(gs, twos, jks)
	}
	if len(gs) == 0 {
		return nil
	}
	return b.fit(gs)
}

// wilds: wild cards added to the groups where they finish a canasta (level 1: the first meld with room).
func (b *brain) wilds(gs []group, twos, jks int) []group {
	s := b.k.S
	for kd := 4; kd <= kAce && twos+jks > 0; kd++ {
		i := findMeld(s.Melds, kd)
		size, wild := 0, 0
		if i >= 0 {
			size, wild = len(s.Melds[i].Cards), s.Melds[i].wilds()
		}
		gi := -1
		for j, gr := range gs {
			if gr.K == kindName(kd) {
				gi = j
				size += gr.size()
				wild += gr.Two + gr.Joker
			}
		}
		if size == 0 || size >= 7 {
			continue
		}
		room := min(3-wild, twos+jks)
		if b.lv > 1 && size+room < 7 {
			continue
		}
		if b.lv == 1 {
			room = min(room, 1)
		} else {
			room = 7 - size
		}
		if room <= 0 {
			continue
		}
		t := min(room, twos)
		j := room - t
		if gi < 0 {
			gs = append(gs, g1(kd, 0, t, j))
		} else {
			gs[gi].Two += t
			gs[gi].Joker += j
		}
		twos -= t
		jks -= j
		if b.lv == 1 {
			break
		}
	}
	return gs
}

// fit: the groups, trimmed until checkLay allows them (a group dropped from the end at a time).
func (b *brain) fit(gs []group) []group {
	for len(gs) > 0 {
		if !b.spend() {
			return nil
		}
		if _, _, err := checkLay(b.k.S, gs); err == nil {
			return gs
		}
		gs = gs[:len(gs)-1]
	}
	return nil
}

// goOut: groups that meld the whole hand, or all but one card, with two canastas after; nil when it can not.
func (b *brain) goOut() []group {
	s := b.k.S
	if !b.spend() {
		return nil
	}
	var gs []group
	left := 0
	for kd := 4; kd <= kAce; kd++ {
		n := b.n[kd]
		switch {
		case n == 0:
		case findMeld(s.Melds, kd) >= 0 || n >= 2:
			gs = append(gs, g1(kd, n, 0, 0))
		default:
			left += n
		}
	}
	if b.n[kThree] >= 3 {
		gs = append(gs, g1(kThree, b.n[kThree], 0, 0))
	} else {
		left += b.n[kThree]
	}
	// Wild cards go where there is room, a pair with one wild first; whatever finds no room is left.
	twos, jks := b.n[kTwo], b.n[kJoker]
	for i := range gs {
		if gs[i].K == "3" {
			continue
		}
		kd, _ := parseKind(gs[i].K)
		size, wild := gs[i].N, 0
		if j := findMeld(s.Melds, kd); j >= 0 {
			size += len(s.Melds[j].Cards)
			wild = s.Melds[j].wilds()
		}
		room := 3 - wild
		if size < 3 {
			room = min(room, max(0, 3-size)) // a pair takes the one wild it needs
			if room == 0 {
				continue
			}
		}
		for room > 0 && twos+jks > 0 {
			if twos > 0 {
				gs[i].Two++
				twos--
			} else {
				gs[i].Joker++
				jks--
			}
			room--
		}
	}
	left += twos + jks
	if left > 1 || len(gs) == 0 {
		return nil
	}
	h, ms, err := checkLay(s, gs)
	if err != nil || len(h) > 1 || canastas(ms) < 2 {
		return nil
	}
	return gs
}

// discard: the kind to lay on the pile.
func (b *brain) discard() int {
	k := b.k
	s := k.S
	best, bestScore := -1, 1<<30
	theirOpen := k.theirDown() && !s.Frozen
	for kd := kTwo; kd <= kJoker; kd++ {
		n := b.n[kd]
		if n == 0 {
			continue
		}
		b.spend()
		c := cardOfKind(kd)
		score := c.value()
		switch {
		case kd == kThree:
			if b.lv > 1 {
				score = -100
			}
		case kd == kTwo || kd == kJoker:
			score += 200
			// Level 3 freezes a rich open pile when the other side could take it.
			if b.lv == 3 && !s.Frozen && s.Pile >= 6 && k.theirDown() {
				score = -50
			}
		default:
			score += 30 * (n - 1)
			if findMeld(s.Melds, kd) >= 0 {
				score += 40
			}
			if b.lv > 1 && findMeld(k.Theirs, kd) >= 0 && theirOpen {
				score += 80
			}
			if b.lv == 3 {
				// The fewer of this rank the other side may hold, the safer.
				score += 6 * (8 - k.seen(kd))
			}
		}
		if b.lv == 1 {
			score += b.rnd.IntN(40)
		}
		if score < bestScore {
			best, bestScore = kd, score
		}
	}
	return best
}
