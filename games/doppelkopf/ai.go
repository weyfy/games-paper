package doppelkopf

import (
	"math/rand/v2"
	"sort"

	"gamespaper/kit/cards"
)

// The tablet's player at one place. It reads only what a player at that place knows (know): its own hand, what
// the table saw, and the parties as far as that place can tell them. It never reads another hand, nor a party
// the cards have not shown.
//
// Reservations and announcements come from an estimate of the own hand: trumps, high trumps and side aces. Level
// 1 plays a plain card: it takes a trick worth taking with its cheapest winner, and gives points only to a
// partner it knows. Level 2 plays each card by sampling: it deals the unseen cards anew as the play allows (a
// player who did not follow holds none of that group; a known Re player of the normal game holds a queen of
// clubs, a known Kontra player none), sets the parties of each deal from its queens, plays each card it may play
// and the deal to its end with the plain card for all four, and plays the card that wins most often for its
// party. Level 3 samples ten times as many deals, says Re or Kontra on less, and says no 90 with a
// very strong hand. Deeper open-card search (capEnds above 0) played worse than more samples, so both levels
// play out at once. While the partner is unknown,
// the plain card treats every other player as an opponent: no points go on a trick for a player it can not name.
// The work is capped by counts (samples and search nodes), never the clock.

// caps per level: samples per decision and search steps (nodes and played-out cards) per sample and card. Measured: ai_test.go,
// TestThinkTime.
var (
	capSamples = [levels + 1]int{0, 0, 12, 120}
	capNodes   = [levels + 1]int{0, 0, 100, 100}
	capEnds    = [levels + 1]int{0, 0, 0, 0} // tricks the search looks ahead before it plays out
)

const sampleTries = 20

// capWork: the most work one decision may do at a level: search nodes, rollout steps and sampling steps.
func capWork(level int) int {
	if level < 2 {
		return 4000
	}
	return capSamples[level] * (12*(capNodes[level]+places*12) + (sampleTries+1)*places*12)
}

// decide: the tablet's next action at its place.
func decide(k know, level int, rnd *rand.Rand, work *int) action {
	if work == nil {
		work = new(int)
	}
	switch k.step {
	case stepHealth:
		if choice(k, level) != "" {
			return action{Reserve: true}
		}
		return action{Healthy: true}
	case stepName:
		return decideName(k, level)
	case stepPoor:
		return action{Give: poorThree(k.hand)}
	case stepOffer:
		t, h := trumps(kindNormal, k.hand), high(kindNormal, k.hand)
		if t >= 8 && h >= 3 || level >= 2 && t >= 7 && h >= 2 {
			return action{Take: true}
		}
		return action{Pass: true}
	case stepBack:
		return action{Give: backThree(k.hand)}
	case stepPlay:
		if lv := wantSay(k, level); lv > 0 {
			return action{Say: lv}
		}
		c := decidePlay(k, level, rnd, work)
		return action{Play: &c}
	}
	return action{Next: true}
}

// high: the high trumps of a hand: the ten of hearts and the black queens and the queen of hearts in the normal
// row and the suit solos; the black queens or jacks in their solos.
func high(kind string, hand []cards.Card) int {
	n := 0
	for _, c := range hand {
		if !isTrump(kind, c) {
			continue
		}
		s := strength(kind, c)
		switch kind {
		case kindQueens, kindJacks:
			if s%10 >= 2 {
				n++
			}
		default:
			if s >= 91 || s == 100 {
				n++
			}
		}
	}
	return n
}

// sideAces: the aces of the side suits.
func sideAces(kind string, hand []cards.Card) int {
	n := 0
	for _, c := range hand {
		if c.Rank() == cards.Ace && !isTrump(kind, c) {
			n++
		}
	}
	return n
}

// soloScore: an estimate of a solo of kind with hand, and whether it is strong enough at level (strict: by
// choice; loose: a compulsory solo to play).
func soloScore(kind string, hand []cards.Card, level int, loose bool) (int, bool) {
	t, h, a := trumps(kind, hand), high(kind, hand), sideAces(kind, hand)
	n := len(hand) - 12 // without the nines: two cards fewer
	step := 0           // by choice, the same bar at levels 2 and 3: weak solos lost points in TestLevelsDiffer
	if loose {
		step = 1
	}
	if level >= 3 && loose {
		step = 2
	}
	switch kind {
	case kindQueens, kindJacks:
		return 2*t + h + a, level >= 2 && t >= 6+n/2-step && a >= 3-step/2
	case kindFleshless:
		tens := 0
		for _, c := range hand {
			if c.Rank() == 10 && cards.Has(hand, cards.Of(cards.Ace, c.Suit())) {
				tens++
			}
		}
		return 2*a + tens, level >= 2 && a >= 7-step && tens >= 2
	}
	return t + 2*h + a, level >= 2 && t >= 10+n-step && h >= 5-step
}

// bestSolo: the solo the hand estimates best, and whether it is strong enough.
func bestSolo(hand []cards.Card, level int, loose bool) (string, bool) {
	best, bv, bok := kindDiamonds, -1, false
	for _, kind := range soloKinds {
		v, ok := soloScore(kind, hand, level, loose)
		if ok && !bok || ok == bok && v > bv {
			best, bv, bok = kind, v, ok
		}
	}
	return best, bok
}

// choice: what the tablet names with a reservation, "" for healthy: a solo, a wedding (or, strong at level 3,
// the silent wedding: healthy), poverty.
func choice(k know, level int) string {
	if k.step == stepHealth {
		k.canWed = cards.Count(k.hand, queenClubs) == copies
		k.canPoor = k.set.Poverty && trumps(kindNormal, k.hand) <= 3
	}
	if kind, ok := bestSolo(k.hand, level, k.duty); ok {
		return kind
	}
	if k.canWed {
		if level >= 3 && trumps(kindNormal, k.hand) >= 9 && high(kindNormal, k.hand) >= 4 {
			return "" // the silent wedding
		}
		return "wedding"
	}
	if k.canPoor {
		return "poverty"
	}
	return ""
}

func decideName(k know, level int) action {
	switch k.ask {
	case askForced:
		kind, _ := bestSolo(k.hand, level, true)
		return action{Solo: kind}
	case askPoverty:
		return action{Poverty: true}
	case askName:
		switch c := choice(k, level); c {
		case "wedding":
			return action{Wedding: true}
		case "poverty":
			return action{Poverty: true}
		case "":
			kind, _ := bestSolo(k.hand, level, true)
			return action{Solo: kind}
		default:
			return action{Solo: c}
		}
	}
	if kind, ok := bestSolo(k.hand, level, k.duty); ok || !k.canPass {
		return action{Solo: kind}
	}
	return action{Pass: true}
}

// poorThree: the poor player's three cards: all its trumps, then its lowest side cards.
func poorThree(hand []cards.Card) []cards.Card {
	out := []cards.Card{}
	side := []cards.Card{}
	for _, c := range hand {
		if isTrump(kindNormal, c) {
			out = append(out, c)
		} else {
			side = append(side, c)
		}
	}
	sort.SliceStable(side, func(i, j int) bool { return worth(side[i]) < worth(side[j]) })
	for _, c := range side {
		if len(out) == 3 {
			break
		}
		out = append(out, c)
	}
	return out
}

// backThree: the taker's three cards back: side cards of its shortest suits, lowest first; trumps only when it
// holds fewer than three side cards.
func backThree(hand []cards.Card) []cards.Card {
	var length [4]int
	side, tr := []cards.Card{}, []cards.Card{}
	for _, c := range hand {
		if isTrump(kindNormal, c) {
			tr = append(tr, c)
		} else {
			side = append(side, c)
			length[c.Suit()]++
		}
	}
	sort.SliceStable(side, func(i, j int) bool {
		a, b := side[i], side[j]
		if length[a.Suit()] != length[b.Suit()] {
			return length[a.Suit()] < length[b.Suit()]
		}
		return strength(kindNormal, a) < strength(kindNormal, b)
	})
	sort.SliceStable(tr, func(i, j int) bool { return strength(kindNormal, tr[i]) < strength(kindNormal, tr[j]) })
	out := append([]cards.Card{}, side[:min(3, len(side))]...)
	return append(out, tr[:3-len(out)]...)
}

// wantSay: the announcement the tablet makes now at its turn, 0 none. From the hand: Re or Kontra with enough
// trumps and high trumps; at level 3 also no 90 with a very strong hand.
func wantSay(k know, level int) int {
	if level < 2 || k.sayLevel == 0 || k.party[k.me] == unknown {
		return 0
	}
	kind := k.kind
	t, h, a := trumps(kind, k.hand), high(kind, k.hand), sideAces(kind, k.hand)
	if kind == kindFleshless {
		t, h = a, a
	}
	n := len(k.hand)
	switch k.sayLevel {
	case 1:
		if t*12 >= 7*n && h >= 3 && (level >= 3 || t+h+a >= 11) {
			return 1
		}
	case 2:
		if level >= 3 && t*12 >= 10*n && h >= 5 && a >= 1 {
			return 2
		}
	}
	return 0
}

// mate: whether place q plays with me: 1 yes, 0 no, -1 not known.
type mateFn func(q int) int

// pick: the plain card: the cheapest winner of a trick worth taking, points on a partner's sure trick, else the
// lowest card. A lead: a side ace, else the lowest side card, else the lowest trump.
func pick(kind string, second bool, hand, trick []cards.Card, leader, me int, mate mateFn) cards.Card {
	var buf [12]cards.Card
	ms := legalInto(buf[:0], kind, hand, trick)
	low := func(ok func(c cards.Card) bool) (cards.Card, bool) {
		var b cards.Card
		found := false
		for _, c := range ms {
			if !ok(c) {
				continue
			}
			if !found || worth(c) < worth(b) || worth(c) == worth(b) && strength(kind, c) < strength(kind, b) ||
				worth(c) == worth(b) && strength(kind, c) == strength(kind, b) && isTrump(kind, b) && !isTrump(kind, c) {
				b, found = c, true
			}
		}
		return b, found
	}
	any := func(cards.Card) bool { return true }
	if len(trick) == 0 {
		for _, c := range ms {
			if c.Rank() == cards.Ace && !isTrump(kind, c) {
				return c
			}
		}
		if c, ok := low(func(c cards.Card) bool { return !isTrump(kind, c) }); ok {
			return c
		}
		c, _ := low(any)
		return c
	}
	b := best(kind, second, trick)
	wp := (leader + b) % places
	wc := trick[b]
	last := len(trick) == places-1
	if mate(wp) == 1 && (last || strength(kind, wc) >= 90) {
		// The partner's trick is safe: put points on it, not a high trump.
		var top cards.Card
		found := false
		for _, c := range ms {
			if strength(kind, c) >= 90 && isTrump(kind, c) {
				continue
			}
			if !found || worth(c) > worth(top) {
				top, found = c, true
			}
		}
		if found {
			return top
		}
	}
	if mate(wp) != 1 {
		pts := points(trick)
		if last || pts >= 10 || len(trick) >= 2 {
			// The cheapest card that takes the trick; not the last to play: one that a later card rarely beats.
			var win cards.Card
			found := false
			for _, c := range ms {
				if !beats(kind, second, c, wc) {
					continue
				}
				if !last && isTrump(kind, c) && strength(kind, c) < 80 && pts < 10 {
					continue
				}
				if !found || strength(kind, c) < strength(kind, win) {
					win, found = c, true
				}
			}
			if found {
				return win
			}
		}
	}
	c, _ := low(any)
	return c
}

// kmate: the mate function of what a place knows.
func (k know) mate(q int) int {
	if q == k.me {
		return 1
	}
	if k.party[q] == unknown || k.party[k.me] == unknown {
		return -1
	}
	if k.party[q] == k.party[k.me] {
		return 1
	}
	return 0
}

// decidePlay: the card to play. Level 1: the plain card. Levels 2 and 3: each card's wins over sampled deals.
func decidePlay(k know, level int, rnd *rand.Rand, work *int) cards.Card {
	ms := distinct(legal(k.kind, k.hand, k.trick))
	if len(ms) == 1 {
		return ms[0]
	}
	plain := pick(k.kind, k.set.Second, k.hand, k.trick, k.leader, k.me, k.mate)
	if level < 2 {
		*work += len(ms)
		return plain
	}
	// The plain card first: it is the search's first try and wins ties.
	for i, c := range ms {
		if c == plain {
			ms[0], ms[i] = ms[i], ms[0]
		}
	}
	score := make([]int, len(ms))
	for range capSamples[level] {
		hands, ok := k.sample(rnd, work)
		if !ok {
			continue
		}
		s := newSim(k, hands)
		x := s.party(k.me)
		for i, c := range ms {
			u := s.move(c)
			budget, e := capNodes[level], capEnds[level]
			if u.done {
				e--
			}
			v := s.search(-1, 241, e, &budget)
			*work += capNodes[level] - budget
			s.back(u)
			score[i] += s.rate(k.ann, x, v)
		}
	}
	bi := 0
	for i := range ms {
		if score[i] > score[bi] {
			bi = i
		}
	}
	return ms[bi]
}

// sample: one deal of the unseen cards to the other hands, as far as the play allows: a player who did not
// follow a group holds none of it, the cards a place knows of stay where they are, a known Re player of the
// normal game who played no queen of clubs holds one, a known Kontra player holds none.
func (k know) sample(rnd *rand.Rand, work *int) ([places][]cards.Card, bool) {
	var hands [places][]cards.Card
	pool := fullPack(k.set.NoNines)
	gone := append([]cards.Card{}, k.hand...)
	var void [places][5]bool
	var queens [places]int
	see := func(lead int, cs []cards.Card) {
		for j, c := range cs {
			p := (lead + j) % places
			gone = append(gone, c)
			if c == queenClubs {
				queens[p]++
			}
			if j > 0 && group(k.kind, c) != group(k.kind, cs[0]) {
				void[p][group(k.kind, cs[0])] = true
			}
		}
	}
	for _, t := range k.tricks {
		see(t.Lead, t.Cards)
	}
	see(k.leader, k.trick)
	var room [places]int
	for q := range places {
		if q == k.me {
			hands[q] = append([]cards.Card{}, k.hand...)
			continue
		}
		hands[q] = append(make([]cards.Card, 0, 15), k.fixed[q]...)
		gone = append(gone, k.fixed[q]...)
		room[q] = k.sizes[q] - len(k.fixed[q])
		if k.noTrump[q] {
			void[q][trumpGroup] = true
		}
	}
	pool = minus(pool, gone)
	var needQ, noQ [places]bool
	if k.typ == typeNormal {
		for q := range places {
			if q != k.me {
				needQ[q] = k.party[q] == 0 && queens[q] == 0
				noQ[q] = k.party[q] == 1
			}
		}
	}
	if k.typ == typeWedding {
		for q := range places {
			noQ[q] = q != k.holder
		}
	}
	can := func(q int, c cards.Card) bool {
		return q != k.me && !void[q][group(k.kind, c)] && !(c == queenClubs && noQ[q])
	}
	base := hands
	for try := 0; try <= sampleTries; try++ {
		strict := try < sampleTries
		hands = base
		for q := range places {
			hands[q] = append(make([]cards.Card, 0, 15), base[q]...)
		}
		left := room
		rest := append(make([]cards.Card, 0, len(pool)), pool...)
		cards.Shuffle(rest, rnd)
		// A known Re player gets a queen of clubs first.
		for q := range places {
			if needQ[q] && left[q] > 0 && cards.Remove(&rest, queenClubs) {
				hands[q] = append(hands[q], queenClubs)
				left[q]--
			}
		}
		// The most bound card first.
		ways := func(c cards.Card) int {
			n := 0
			for q := range places {
				if left[q] > 0 && can(q, c) {
					n++
				}
			}
			return n
		}
		sort.SliceStable(rest, func(i, j int) bool { return ways(rest[i]) < ways(rest[j]) })
		ok := true
		for _, c := range rest {
			*work++
			var opts [places]int
			n := 0
			for q := range places {
				if left[q] > 0 && (can(q, c) || !strict && q != k.me) {
					opts[n] = q
					n++
				}
			}
			if n == 0 {
				ok = false
				break
			}
			q := opts[rnd.IntN(n)]
			hands[q] = append(hands[q], c)
			left[q]--
		}
		if ok {
			return hands, true
		}
	}
	return hands, false
}
