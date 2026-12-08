package hearts

import (
	"math/rand/v2"

	"gamespaper/kit/cards"
)

// The tablet's player at one place. It reads only what a player at that place knows (know): its own hand, the
// cards played in this deal and who played them, the three cards it passed and to whom, and the counts of the
// other hands. It never reads another hand.
//
// Level 1 plays plain: its lowest card when it follows or leads, its highest when it can not follow. Level 2
// plays a careful line: it ducks under the trick with its highest card that still loses, hunts the queen of
// spades with low spades, and drops the queen and high hearts when it can not follow. Level 3 deals the unseen
// cards anew many times (each player keeps the suits it can still hold and the cards passed to it), plays each
// deal out with the line of level 2 for every card it may play now, and plays the card with the fewest points
// on average. Its work is capped by a count of played-out deals.

// caps: the played-out deals per card the tablet plays at level 3. Measured: hearts_test.go, TestThinkTime.
const capPlayouts = 700

// know: what the player at place me knows.
type know struct {
	me     int
	hand   []cards.Card
	tricks []trick
	trick  []cards.Card // the open trick
	leader int
	counts [places]int
	passTo int          // the place my passed cards went to, -1 none
	passed []cards.Card // of them, the cards it has not played yet
	points [places]int
}

// knowFor: what place p knows now.
func (g *state) knowFor(p int) know {
	k := know{me: p, hand: append([]cards.Card{}, g.Hands[p]...), tricks: append([]trick{}, g.Tricks...),
		trick: append([]cards.Card{}, g.Trick...), leader: g.Leader, passTo: -1, points: g.Points}
	for q := range places {
		k.counts[q] = len(g.Hands[q])
	}
	if off := passTo(g.Deal); off != 0 && g.Step == stepPlay {
		k.passTo = (p + off) % places
		k.passed = append([]cards.Card{}, g.Got[k.passTo]...) // they came from p: p knows them
	}
	return k
}

// choosePass: the three cards a place lays aside. Level 1 passes its three highest; levels 2 and 3 pass the
// queen of spades and the high spades, high hearts, and the cards of a short suit they can clear.
func choosePass(hand []cards.Card, level int, rnd *rand.Rand) [passN]cards.Card {
	score := func(c cards.Card) float64 {
		v := float64(high(c))
		if level <= 1 {
			return v + rnd.Float64()*0.1
		}
		switch {
		case c == queenSpades:
			return 100
		case c.Suit() == cards.Spades && high(c) > cards.Queen:
			return 90
		case c.Suit() == cards.Hearts:
			v = 2*v + 2
		case c.Suit() != cards.Spades && cards.CountSuit(hand, c.Suit()) <= 3:
			v = 2*v + 6 // a short side suit: clearing it lets the queen and hearts go later
		default:
			v = 2 * v
		}
		if c == twoClubs {
			v -= 10
		}
		return v + rnd.Float64()*0.1
	}
	h := append([]cards.Card{}, hand...)
	var out [passN]cards.Card
	for i := range passN {
		b := 0
		for j := range h {
			if score(h[j]) > score(h[b]) {
				b = j
			}
		}
		out[i] = h[b]
		h = append(h[:b], h[b+1:]...)
	}
	return out
}

// choosePlay: the card the tablet plays. work, when not nil, gets the count of played-out deals.
func choosePlay(k know, level int, rnd *rand.Rand, work *int) cards.Card {
	first := len(k.tricks) == 0
	broken := heartIn(k.trick)
	qOut := cards.Has(k.trick, queenSpades)
	for _, t := range k.tricks {
		broken = broken || heartIn(t.Cards)
		qOut = qOut || cards.Has(t.Cards, queenSpades)
	}
	ok := legal(k.hand, k.trick, first, broken)
	switch {
	case len(ok) == 1:
		return ok[0]
	case level <= 1:
		return plain(ok, k.trick)
	case level == 2:
		return careful(ok, k.hand, k.trick, qOut)
	}
	return sampled(k, ok, rnd, work)
}

// lowest and highest of a list, in the rank order of Hearts; ties go to the first.
func lowest(cs []cards.Card) cards.Card {
	b := cs[0]
	for _, c := range cs {
		if high(c) < high(b) {
			b = c
		}
	}
	return b
}

func highest(cs []cards.Card) cards.Card {
	b := cs[0]
	for _, c := range cs {
		if high(c) > high(b) || high(c) == high(b) && worth(c) > worth(b) {
			b = c
		}
	}
	return b
}

// plain: level 1.
func plain(ok, trick []cards.Card) cards.Card {
	if len(trick) > 0 && ok[0].Suit() != trick[0].Suit() {
		return highest(ok)
	}
	return lowest(ok)
}

// careful: level 2, and the line of every player in a played-out deal of level 3.
func careful(ok, hand, trick []cards.Card, qOut bool) cards.Card {
	pick := func(f func(cards.Card) bool) []cards.Card {
		out := []cards.Card{}
		for _, c := range ok {
			if f(c) {
				out = append(out, c)
			}
		}
		return out
	}
	if len(trick) == 0 { // lead
		if !qOut && !cards.Has(hand, queenSpades) {
			if s := pick(func(c cards.Card) bool { return c.Suit() == cards.Spades && high(c) < cards.Queen }); len(s) > 0 {
				return lowest(s) // hunt the queen with a low spade
			}
		}
		if s := pick(func(c cards.Card) bool {
			return c.Suit() != cards.Hearts && !(c.Suit() == cards.Spades && high(c) >= cards.Queen && !qOut)
		}); len(s) > 0 {
			return lowest(s)
		}
		return lowest(ok)
	}
	led := trick[0].Suit()
	if ok[0].Suit() != led { // can not follow: lay off the worst card
		if cards.Has(ok, queenSpades) {
			return queenSpades
		}
		if !qOut {
			if s := pick(func(c cards.Card) bool { return c.Suit() == cards.Spades && high(c) > cards.Queen }); len(s) > 0 {
				return highest(s)
			}
		}
		if s := pick(func(c cards.Card) bool { return c.Suit() == cards.Hearts }); len(s) > 0 {
			return highest(s)
		}
		return highest(ok)
	}
	top := trick[0]
	pts := 0
	for _, c := range trick {
		if c.Suit() == led && high(c) > high(top) {
			top = c
		}
		pts += worth(c)
	}
	if cards.Has(ok, queenSpades) && high(top) > cards.Queen {
		return queenSpades // the queen goes under a higher spade
	}
	if s := pick(func(c cards.Card) bool { return high(c) < high(top) }); len(s) > 0 {
		return highest(s) // duck with the highest card that still loses
	}
	safe := pick(func(c cards.Card) bool { return c != queenSpades })
	if len(safe) == 0 {
		return ok[0]
	}
	if len(trick) == places-1 && pts == 0 {
		return highest(safe) // the trick is taken anyway and holds no points: take it with a high card
	}
	return lowest(safe)
}

// sim: one deal played out from a sampled position.
type sim struct {
	hands  [places][]cards.Card
	trick  []cards.Card
	leader int
	n      int // tricks played
	pts    [places]int
	broken bool
	qOut   bool
}

func (s *sim) play(p int, c cards.Card) {
	h := s.hands[p]
	for i, x := range h {
		if x == c {
			s.hands[p] = append(h[:i:i], h[i+1:]...)
			break
		}
	}
	s.trick = append(s.trick, c)
	s.broken = s.broken || c.Suit() == cards.Hearts
	s.qOut = s.qOut || c == queenSpades
	if len(s.trick) < places {
		return
	}
	w := taker(s.leader, s.trick)
	for _, x := range s.trick {
		s.pts[w] += worth(x)
	}
	s.trick, s.leader, s.n = s.trick[:0], w, s.n+1
}

// run plays the deal out with the careful line for every place; the value of the deal for place me: its points
// against the others' mean (so all the points taken counts as good).
func (s *sim) run(me int) float64 {
	for s.n < handSize {
		p := (s.leader + len(s.trick)) % places
		ok := legal(s.hands[p], s.trick, s.n == 0, s.broken)
		s.play(p, careful(ok, s.hands[p], s.trick, s.qOut))
	}
	pts := s.pts
	for p := range places {
		if pts[p] == moon {
			for q := range places {
				pts[q] = moon
			}
			pts[p] = 0
			break
		}
	}
	others := 0
	for p := range places {
		if p != me {
			others += pts[p]
		}
	}
	return float64(pts[me]) - float64(others)/3
}

// sampled: level 3.
func sampled(k know, ok []cards.Card, rnd *rand.Rand, work *int) cards.Card {
	var void [places][4]bool
	var seen [cards.Size]bool
	var base sim
	for _, c := range k.hand {
		seen[c] = true
	}
	note := func(lead int, cs []cards.Card) {
		for j, c := range cs {
			seen[c] = true
			if j > 0 && c.Suit() != cs[0].Suit() {
				void[(lead+j)%places][cs[0].Suit()] = true
			}
		}
	}
	for _, t := range k.tricks {
		note(t.Lead, t.Cards)
		for _, c := range t.Cards {
			base.pts[t.Win] += worth(c)
			base.broken = base.broken || c.Suit() == cards.Hearts
			base.qOut = base.qOut || c == queenSpades
		}
	}
	note(k.leader, k.trick)
	for _, c := range k.trick {
		base.broken = base.broken || c.Suit() == cards.Hearts
		base.qOut = base.qOut || c == queenSpades
	}
	base.trick, base.leader, base.n = k.trick, k.leader, len(k.tricks)
	var known [cards.Size]bool
	for _, c := range k.passed {
		known[c] = true
	}
	unseen := []cards.Card{}
	for c := range cards.Card(cards.Size) {
		if !seen[c] && !known[c] {
			unseen = append(unseen, c)
		}
	}
	samples := max(1, capPlayouts/len(ok))
	total := make([]float64, len(ok))
	for range samples {
		hands, good := deal(k, unseen, void, rnd)
		if !good {
			hands, _ = deal(k, unseen, [places][4]bool{}, rnd)
		}
		for i, c := range ok {
			s := base
			s.trick = append(make([]cards.Card, 0, places), base.trick...)
			for p := range places {
				s.hands[p] = append(make([]cards.Card, 0, handSize), hands[p]...)
			}
			s.play(k.me, c)
			total[i] += s.run(k.me)
			if work != nil {
				*work++
			}
		}
	}
	b := 0
	for i := range ok {
		if total[i] < total[b] {
			b = i
		}
	}
	return ok[b]
}

// deal gives the unseen cards to the other places: each gets its count, the cards passed to it, and no card of a
// suit it showed it lacks. false when the draws found no such deal (then the caller deals without the voids).
func deal(k know, unseen []cards.Card, void [places][4]bool, rnd *rand.Rand) ([places][]cards.Card, bool) {
	var hands [places][]cards.Card
	for try := 0; try < 20; try++ {
		var room [places]int
		for p := range places {
			hands[p] = hands[p][:0]
			if p == k.me {
				hands[p] = append(hands[p], k.hand...)
				continue
			}
			room[p] = k.counts[p]
		}
		if k.passTo >= 0 {
			hands[k.passTo] = append(hands[k.passTo], k.passed...)
			room[k.passTo] -= len(k.passed)
		}
		order := append([]cards.Card{}, unseen...)
		rnd.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		ok := true
		for _, c := range order {
			n := 0
			for p := range places {
				if room[p] > 0 && !void[p][c.Suit()] {
					n += room[p]
				}
			}
			if n == 0 {
				ok = false
				break
			}
			r := rnd.IntN(n)
			for p := range places {
				if room[p] > 0 && !void[p][c.Suit()] {
					if r < room[p] {
						hands[p] = append(hands[p], c)
						room[p]--
						break
					}
					r -= room[p]
				}
			}
		}
		if ok {
			return hands, true
		}
	}
	return hands, false
}
