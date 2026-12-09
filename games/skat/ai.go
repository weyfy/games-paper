package skat

import (
	"math/rand/v2"

	"gamespaper/kit/cards"
)

// The tablet's player at one place. It reads only what a player at that place knows (know): its own hand, the
// bids, the cards played and who played them, the Skat when it took it up, and an open hand. It never reads
// another hand or a Skat it did not see.
//
// Bidding, the Skat, the put-away and the game come from an estimate of the hand for each kind of game; the
// tablet bids only up to the value of a game its estimate says it can win. Level 1 bids carefully, plays suit
// games and grand only, and plays a plain card: the cheapest that takes a trick worth taking, else its lowest.
// Level 2 also plays null, and plays each card by sampling: it deals the unseen cards anew many times, as the
// play so far allows (a player who did not follow a suit holds none of it; a declarer holds trumps), plays each
// deal out with an open-card search for each card it may play, and plays the card that wins most often.
// Level 3 samples more deals, searches deeper, and plays hand games and null ouvert when the hand is strong.
// Its work is capped by counts: samples and search nodes, never the clock.

// caps per level: samples per decision and search nodes per sample and card. Measured: ai_test.go,
// TestThinkTime.
var (
	capSamples = [levels + 1]int{0, 0, 14, 36}
	capNodes   = [levels + 1]int{0, 0, 900, 2200}
)

// capWork: the most work one decision may do at a level (nodes, rollout steps and sampling tries).
func capWork(level int) int {
	if level < 2 {
		return 2000
	}
	return capSamples[level] * (handSize + 2) * (capNodes[level] + 40)
}

// know: what the player at place me knows.
type know struct {
	me       int
	step     string
	hand     []cards.Card
	dealer   int
	bid      int
	asker    int
	answerer int
	pending  bool
	declarer int
	picked   bool
	game     game
	declared bool
	kontra   int
	ramsch   bool
	skat     []cards.Card // the Skat as this place knows it: put away by itself, else empty
	open     []cards.Card // the declarer's open hand (ouvert), when the declarer is another place
	tricks   []trick
	trick    []cards.Card
	leader   int
	counts   [places]int
}

// knowFor: what place p knows now.
func (g *state) knowFor(p int) know {
	k := know{me: p, step: g.Step, hand: append([]cards.Card{}, g.Hands[p]...), dealer: g.Dealer, bid: g.Bid,
		asker: g.Asker, answerer: g.Answerer, pending: g.Pending, declarer: g.Declarer, picked: g.Picked,
		game: g.Game, declared: g.Declared, kontra: g.Kontra, ramsch: g.Ramsch, skat: []cards.Card{},
		open: []cards.Card{}, tricks: append([]trick{}, g.Tricks...), trick: append([]cards.Card{}, g.Trick...),
		leader: g.Leader}
	if p == g.Declarer && g.Picked && g.Step != stepPut {
		k.skat = append(k.skat, g.Skat...)
	}
	if g.Declared && g.Game.Ouvert && p != g.Declarer {
		k.open = append(k.open, g.Hands[g.Declarer]...)
	}
	for q := range places {
		k.counts[q] = len(g.Hands[q])
	}
	return k
}

func (k know) fore() int { return (k.dealer + 1) % places }

// decide: the tablet's next action at its place.
func decide(k know, level int, rnd *rand.Rand, work *int) action {
	if work == nil {
		work = new(int)
	}
	switch k.step {
	case stepBid:
		top := bidMax(k.hand, level, k.me == k.fore())
		switch {
		case k.pending && k.bid <= top:
			return action{Hold: true}
		case k.pending:
			return action{Pass: true}
		}
		if n := nextBids(k.bid, 1); len(n) == 1 && n[0] <= top {
			return action{Bid: n[0]}
		}
		return action{Pass: true}
	case stepSkat:
		if _, ok := handGame(k.hand, k.bid, level); ok {
			return action{Hand: true}
		}
		return action{Take: true}
	case stepPut:
		_, put := bestPut(k.hand, k.bid, level, work)
		return action{Put: put}
	case stepDeclare:
		if !k.picked {
			d, _ := handGame(k.hand, k.bid, level)
			return action{Declare: &d}
		}
		twelve := append(append([]cards.Card{}, k.hand...), k.skat...)
		d, _ := bestGame(k.hand, twelve, k.skat, k.bid, level)
		return action{Declare: &d}
	case stepKontra:
		return action{Say: kontraWord(k, level)}
	case stepPush:
		if len(k.hand) > handSize { // not reached: the tablet passes the Skat on unseen
			return action{Put: lowestTwo(k.hand)}
		}
		return action{Push: true}
	case stepPlay:
		c := choosePlay(k, level, rnd, work)
		return action{Play: &c}
	}
	return action{Pass: true}
}

// --- The estimate of a hand ---

// thresholds: the estimate a game needs at each level (taken up; a hand game needs handMore on top).
var (
	suitNeed = [levels + 1]float64{0, 9.4, 8.6, 8.2}
	handMore = 1.6
)

// estimate: the strength of ten cards for a kind, in about the tricks' worth a hand holds. skatHelp adds the
// help a Skat not yet seen gives on average.
func estimate(kind string, hand []cards.Card) float64 {
	if kind == kindNull {
		return nullEstimate(hand)
	}
	e := 0.0
	jackW := map[int]float64{cards.Clubs: 1.75, cards.Spades: 1.5, cards.Hearts: 1.25, cards.Diamonds: 1.1}
	trumps := 0
	for _, c := range hand {
		if group(kind, c) != trumpGroup {
			continue
		}
		trumps++
		switch {
		case c.Rank() == cards.Jack:
			if kind == kindGrand {
				e += jackW[c.Suit()] + 0.4
			} else {
				e += jackW[c.Suit()]
			}
		case c.Rank() == cards.Ace:
			e += 1.4
		case c.Rank() == 10:
			e += 1.2
		default:
			e += 1
		}
	}
	for s := range 4 {
		if s == suitOf(kind) {
			continue
		}
		var side []cards.Card
		for _, c := range hand {
			if c.Suit() == s && c.Rank() != cards.Jack {
				side = append(side, c)
			}
		}
		hasA, has10, hasK := cards.Has(side, cards.Of(cards.Ace, s)), cards.Has(side, cards.Of(10, s)), cards.Has(side, cards.Of(cards.King, s))
		switch {
		case len(side) == 0 && kind != kindGrand && trumps >= 5:
			e += 0.6
		case hasA && has10:
			e += 2.0
			if hasK {
				e += 0.4
			}
			if kind == kindGrand && len(side) >= 4 {
				e += 0.3 * float64(len(side)-3)
			}
		case hasA:
			e += 1.15
			if kind == kindGrand && len(side) >= 4 {
				e += 0.3 * float64(len(side)-3)
			}
		case has10 && len(side) >= 2:
			e += 0.35
		case len(side) == 1 && kind != kindGrand && trumps >= 5:
			e += 0.2
		}
		if !hasA && len(side) >= 3 {
			e -= 0.3
		}
	}
	if kind == kindGrand {
		jacks := 0
		for _, c := range hand {
			if c.Rank() == cards.Jack {
				jacks++
			}
		}
		if jacks < 2 {
			e -= 3
		}
	} else if trumps < 5 {
		e -= 1.5 * float64(5-trumps)
	}
	return e
}

// nullRank: a card's place in null's order, 1 for the seven to 8 for the ace.
func nullRank(c cards.Card) int { return strength(kindNull, c) }

// unsafe: the suits a null hand can be caught in: the i-th lowest card of a suit must be no higher than the
// (2i-1)-th lowest card of the suit, else the others can lead under it.
func unsafeSuits(hand []cards.Card) []int {
	out := []int{}
	for s := range 4 {
		var rs []int
		for _, c := range hand {
			if c.Suit() == s {
				rs = append(rs, nullRank(c))
			}
		}
		for i := range rs { // sort ascending
			for j := i + 1; j < len(rs); j++ {
				if rs[j] < rs[i] {
					rs[i], rs[j] = rs[j], rs[i]
				}
			}
		}
		for i, r := range rs {
			if r > 2*i+1 {
				out = append(out, s)
				break
			}
		}
	}
	return out
}

// nullEstimate: 10 for a hand with no weak suit, less for each.
func nullEstimate(hand []cards.Card) float64 { return 10 - 3*float64(len(unsafeSuits(hand))) }

// valueAt: the value a game would have before play (matadors from the known cards, game stage, hand).
func valueAt(d game, known []cards.Card) int {
	d = d.normal()
	if d.Kind == kindNull {
		return nullValue(d.Hand, d.Ouvert)
	}
	m, _ := matadors(d.Kind, known)
	n := m + 1
	if d.Hand {
		n++
	}
	if d.Schneider {
		n += 2
	}
	if d.Schwarz {
		n += 2
	}
	if d.Ouvert {
		n++
	}
	return n * base(d.Kind)
}

// bidMax: the highest bid the tablet holds with ten cards: the best value among the games it may play.
func bidMax(hand []cards.Card, level int, fore bool) int {
	top := 0
	for _, k := range kinds {
		if k == kindNull {
			if level < 2 {
				continue
			}
			switch {
			case len(unsafeSuits(hand)) == 0:
				top = max(top, 35)
				if level >= 3 && fore {
					top = max(top, 46)
				}
			case len(unsafeSuits(hand)) == 1 && level >= 3:
				top = max(top, 23)
			}
			continue
		}
		e := estimate(k, hand) + 0.8 // the Skat's help on average
		if e < suitNeed[level] {
			continue
		}
		v := valueAt(game{Kind: k}, hand)
		if level >= 3 && e-0.8 >= suitNeed[level]+handMore {
			v = valueAt(game{Kind: k, Hand: true}, hand)
		}
		top = max(top, v)
	}
	return top
}

// handGame: the game the tablet plays without the Skat, if its hand is strong enough for one at the bid.
func handGame(hand []cards.Card, bid, level int) (game, bool) {
	best, bestE := game{}, -100.0
	for _, k := range kinds {
		d := game{Kind: k, Hand: true}
		if k == kindNull {
			if level < 2 || len(unsafeSuits(hand)) > 0 {
				continue
			}
			if level >= 3 && nullValue(true, true) >= bid && safeLead(hand) {
				d.Ouvert = true
			}
			if valueAt(d, hand) < bid {
				continue
			}
			return d, true
		}
		e := estimate(k, hand)
		if e > bestE && valueAt(d, hand) >= bid {
			best, bestE = d, e
		}
	}
	if level >= 2 && bestE >= suitNeed[level]+handMore {
		return best, true
	}
	if best.Kind == "" { // no hand game reaches the bid: the cheapest that does not lose much
		best = game{Kind: kindGrand, Hand: true}
		for _, k := range kinds[:4] {
			if estimate(k, hand) > estimate(best.Kind, hand) {
				best.Kind = k
			}
		}
	}
	return best, false
}

// safeLead: a null hand that may lead: each suit it holds starts with a seven or an eight.
func safeLead(hand []cards.Card) bool {
	for _, c := range hand {
		if nullRank(c) <= 1 {
			return true
		}
	}
	return false
}

// bestGame: the game for ten cards after the put-away: the strongest whose value reaches the bid; when none
// does, the strongest at all (the game is then lost, 3.6.1).
func bestGame(ten, twelve, put []cards.Card, bid, level int) (game, float64) {
	best, bestE, bestOK := game{}, -1000.0, false
	for _, k := range kinds {
		if k == kindNull && level < 2 {
			continue
		}
		d := game{Kind: k}
		e := estimate(k, ten)
		if k != kindNull {
			e += 0.05 * float64(points(put))
		}
		v := valueAt(d, twelve)
		if k == kindNull && level >= 3 && len(unsafeSuits(ten)) == 0 && nullValue(false, true) >= bid && safeLead(ten) {
			d.Ouvert, v = true, 46
		}
		ok := v >= bid
		if k == kindNull && !ok {
			continue // refused under the bid
		}
		if ok && !bestOK || ok == bestOK && e > bestE {
			best, bestE, bestOK = d, e, ok
		}
	}
	return best, bestE
}

// bestPut: the two of twelve cards to put away, with the game it is for: of all 66 pairs, the one that leaves
// the best estimate.
func bestPut(twelve []cards.Card, bid, level int, work *int) (game, []cards.Card) {
	var put []cards.Card
	var best game
	bestE := -1e9
	for i := range twelve {
		for j := i + 1; j < len(twelve); j++ {
			*work++
			ten := make([]cards.Card, 0, handSize)
			for x, c := range twelve {
				if x != i && x != j {
					ten = append(ten, c)
				}
			}
			pair := []cards.Card{twelve[i], twelve[j]}
			d, e := bestGame(ten, twelve, pair, bid, level)
			if valueAt(d, twelve) < bid {
				e -= 50
			}
			if e > bestE {
				best, bestE, put = d, e, pair
			}
		}
	}
	return best, put
}

// lowestTwo: two cards of least worth.
func lowestTwo(hand []cards.Card) []cards.Card {
	h := sortHand(kindGrand, hand)
	return []cards.Card{h[len(h)-1], h[len(h)-2]}
}

// kontraWord: a defender says Kontra with a hand that holds the declarer's trumps; the declarer says Re with a
// strong hand. Level 1 says neither.
func kontraWord(k know, level int) string {
	if level < 2 || k.game.Kind == kindNull {
		return sayNo
	}
	if k.kontra == 1 {
		if estimate(k.game.Kind, k.hand) >= suitNeed[level]+2.5 {
			return sayRe
		}
		return sayNo
	}
	trumps, aces := 0, 0
	for _, c := range k.hand {
		if group(k.game.Kind, c) == trumpGroup {
			trumps++
		} else if c.Rank() == cards.Ace {
			aces++
		}
	}
	if trumps >= 4 && aces >= 1 || trumps >= 3 && aces >= 2 && level >= 3 {
		return sayKontra
	}
	return sayNo
}

// --- The play ---

// team: 0 the declarer, 1 the defenders; in Ramsch each plays for itself.
func sameSide(decl, a, b int) bool { return a == b || decl >= 0 && a != decl && b != decl }

// greedy: a plain card from a hand: on lead the strongest card (the declarer leads trumps), following the
// cheapest card that takes a trick worth it, a card full of points on a partner's trick, else the lowest.
// Null and Ramsch duck. It reads only the hand and the open trick: level 1 plays it, and the search plays it
// out when its nodes run out.
func greedy(kind string, decl, me int, hand, trick []cards.Card, leader int) cards.Card {
	var buf [12]cards.Card
	ok := legalInto(buf[:0], kind, hand, trick)
	duck := kind == kindNull || decl < 0
	if len(trick) == 0 {
		pick := ok[0]
		for _, c := range ok[1:] {
			switch {
			case duck && (me == decl || decl < 0):
				if strength(kind, c) < strength(kind, pick) {
					pick = c
				}
			case duck: // a defender in null leads low too
				if strength(kind, c) < strength(kind, pick) {
					pick = c
				}
			case me == decl:
				if group(kind, c) == trumpGroup && group(kind, pick) != trumpGroup ||
					group(kind, c) == group(kind, pick) && strength(kind, c) > strength(kind, pick) {
					pick = c
				}
			default: // a defender leads an ace, else a low side card
				ca, pa := c.Rank() == cards.Ace && group(kind, c) != trumpGroup, pick.Rank() == cards.Ace && group(kind, pick) != trumpGroup
				switch {
				case ca && !pa:
					pick = c
				case ca == pa && (group(kind, c) != trumpGroup) && group(kind, pick) == trumpGroup:
					pick = c
				case ca == pa && group(kind, c) == group(kind, pick) && worth(c) < worth(pick):
					pick = c
				}
			}
		}
		return pick
	}
	b := best(kind, trick)
	wp := (leader + b) % places
	var t4 [places]cards.Card
	beats := func(c cards.Card) bool {
		n := copy(t4[:], trick)
		t4[n] = c
		return best(kind, t4[:n+1]) == n
	}
	if duck {
		pick, found := cards.Card(0), false
		for _, c := range ok { // the highest card that does not take it
			if !beats(c) && (!found || strength(kind, c) > strength(kind, pick) || kind != kindNull && worth(c) > worth(pick)) {
				pick, found = c, true
			}
		}
		if found && (me == decl || decl < 0) {
			return pick
		}
		if me != decl && decl >= 0 && kind == kindNull { // a defender ducks under the declarer's card if it can
			if found {
				return pick
			}
		}
		low := ok[0]
		for _, c := range ok[1:] {
			if strength(kind, c) < strength(kind, low) {
				low = c
			}
		}
		return low
	}
	if sameSide(decl, me, wp) {
		pick := ok[0]
		for _, c := range ok[1:] {
			if (worth(c) > worth(pick) || worth(c) == worth(pick) && strength(kind, c) < strength(kind, pick)) &&
				!(c.Rank() == cards.Jack && pick.Rank() != cards.Jack) {
				pick = c
			}
		}
		if len(trick) == 1 && pick.Rank() == 10 && group(kind, pick) != trumpGroup {
			// a ten on the partner's lead is safe only when the last player can not take it: keep it
		} else {
			return pick
		}
	}
	pick, found := cards.Card(0), false
	for _, c := range ok { // the cheapest card that takes it
		if beats(c) && (!found || strength(kind, c) < strength(kind, pick)) {
			pick, found = c, true
		}
	}
	if found && (points(trick) >= 3 || len(trick) == 2 || worth(pick) >= 10) {
		return pick
	}
	low := ok[0]
	for _, c := range ok[1:] {
		if worth(c) < worth(low) || worth(c) == worth(low) && strength(kind, c) < strength(kind, low) {
			low = c
		}
	}
	return low
}

// legalInto: legal without an allocation: the cards of hand that may go on trick, appended to out.
func legalInto(out []cards.Card, kind string, hand, trick []cards.Card) []cards.Card {
	if len(trick) > 0 {
		g := group(kind, trick[0])
		for _, c := range hand {
			if group(kind, c) == g {
				out = append(out, c)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return append(out, hand...)
}

// choosePlay: the card to play now.
func choosePlay(k know, level int, rnd *rand.Rand, work *int) cards.Card {
	kind := k.game.Kind
	var buf [12]cards.Card
	ok := legalInto(buf[:0], kind, k.hand, k.trick)
	if len(ok) == 1 || level < 2 {
		*work += len(ok)
		return greedy(kind, k.declarer, k.me, k.hand, k.trick, k.leader)
	}
	score := make([]int, len(ok))
	for range capSamples[level] {
		hands, skat := sample(k, rnd, work)
		for i, c := range ok {
			s := newSim(k, hands, skat)
			s.move(c)
			if k.ramsch { // each for itself: the plain card plays it out; fewer points are better
				s.playOut()
				*work += s.plies
				score[i] -= s.pts[k.me]
				continue
			}
			budget := capNodes[level]
			v := s.search(-1, 1000, &budget)
			*work += capNodes[level] - budget + s.plies
			score[i] += s.rate(k.me, v)
		}
	}
	b := 0
	for i := range ok {
		if score[i] > score[b] {
			b = i
		}
	}
	return ok[b]
}

// sample: one deal of the unseen cards to the other places (and to the Skat when this place has not seen it),
// as the play so far allows: a place that did not follow a group holds none of it; an open hand is known; a
// declarer of a trump game is dealt at least four trumps in hand and tricks when a few tries allow.
func sample(k know, rnd *rand.Rand, work *int) ([places][]cards.Card, []cards.Card) {
	kind := k.game.Kind
	seen := map[cards.Card]bool{}
	for _, c := range k.hand {
		seen[c] = true
	}
	for _, c := range k.skat {
		seen[c] = true
	}
	for _, c := range k.open {
		seen[c] = true
	}
	for _, t := range k.tricks {
		for _, c := range t.Cards {
			seen[c] = true
		}
	}
	for _, c := range k.trick {
		seen[c] = true
	}
	var void [places][5]bool
	note := func(lead int, cs []cards.Card) {
		for j, c := range cs[1:] {
			if group(kind, c) != group(kind, cs[0]) {
				void[(lead+j+1)%places][group(kind, cs[0])] = true
			}
		}
	}
	for _, t := range k.tricks {
		note(t.Lead, t.Cards)
	}
	if len(k.trick) > 1 {
		note(k.leader, k.trick)
	}
	unseen := []cards.Card{}
	for _, c := range cards.Deck32() {
		if !seen[c] {
			unseen = append(unseen, c)
		}
	}
	var need [places + 1]int // the other places, then the Skat (index places)
	for q := range places {
		if q != k.me && !(len(k.open) > 0 && q == k.declarer) {
			need[q] = k.counts[q]
		}
	}
	if len(k.skat) == 0 {
		need[places] = skatSize
	}
	trumpsOf := func(q int, hs [places][]cards.Card) int {
		n := 0
		for _, c := range hs[q] {
			if group(kind, c) == trumpGroup {
				n++
			}
		}
		for _, t := range k.tricks {
			for j, c := range t.Cards {
				if (t.Lead+j)%places == q && group(kind, c) == trumpGroup {
					n++
				}
			}
		}
		return n
	}
	var hands [places][]cards.Card
	var skat []cards.Card
	for try := range 12 {
		*work += 3
		hands, skat = deal(kind, unseen, need, void, rnd)
		if k.declarer < 0 || k.declarer == k.me || kind == kindNull || len(k.open) > 0 || try == 11 {
			break
		}
		if trumpsOf(k.declarer, hands) >= 4 {
			break
		}
	}
	hands[k.me] = append([]cards.Card{}, k.hand...)
	if len(k.open) > 0 {
		hands[k.declarer] = append([]cards.Card{}, k.open...)
	}
	if len(k.skat) > 0 {
		skat = append([]cards.Card{}, k.skat...)
	}
	return hands, skat
}

// deal: the unseen cards to the holders, each card to a holder that may hold it, the cards with the fewest
// choices first. Holder index places is the Skat: it may hold any card.
func deal(kind string, unseen []cards.Card, need [places + 1]int, void [places][5]bool, rnd *rand.Rand) ([places][]cards.Card, []cards.Card) {
	may := func(q int, c cards.Card, left [places + 1]int) bool {
		return left[q] > 0 && (q == places || !void[q][group(kind, c)])
	}
	for range 20 {
		cs := append([]cards.Card{}, unseen...)
		rnd.Shuffle(len(cs), func(i, j int) { cs[i], cs[j] = cs[j], cs[i] })
		left := need
		var out [places + 1][]cards.Card
		okAll := true
		for len(cs) > 0 {
			bi, bn := -1, 99
			for i, c := range cs {
				n := 0
				for q := range places + 1 {
					if may(q, c, left) {
						n++
					}
				}
				if n < bn {
					bi, bn = i, n
				}
			}
			if bn == 0 {
				okAll = false
				break
			}
			c := cs[bi]
			cs = append(cs[:bi], cs[bi+1:]...)
			pick := rnd.IntN(bn)
			for q := range places + 1 {
				if may(q, c, left) {
					if pick == 0 {
						out[q] = append(out[q], c)
						left[q]--
						break
					}
					pick--
				}
			}
		}
		if okAll {
			return [places][]cards.Card{out[0], out[1], out[2]}, out[places]
		}
	}
	// no deal keeps every void (a real deal always can): deal in order
	var out [places + 1][]cards.Card
	at := 0
	for q := range places + 1 {
		out[q] = append(out[q], unseen[at:at+need[q]]...)
		at += need[q]
	}
	return [places][]cards.Card{out[0], out[1], out[2]}, out[places]
}
