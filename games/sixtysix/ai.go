package sixtysix

import "gamespaper/kit/cards"

// choose is the tablet's move for seat at a level. It looks only at what that seat may know: its own hand,
// the trump card while it lies open, the led card, and the cards of finished tricks (they lay face up).
//
//	1: any legal card at random; shows a marriage when it leads one by chance.
//	2: shows marriages, takes the trump card with the nine, wins the trick when it is worth it, else throws
//	   its lowest card.
//	3: also counts the cards still out, leads its sure winners when the suit must be followed, and closes the
//	   stock when its sure winners reach 66.
func (g *state) choose(seat, level int) action {
	legal := g.legal(seat)
	if len(g.Table) == 0 {
		if level >= 2 && g.canExchange(seat) {
			return action{Exchange: true}
		}
		if level >= 3 && g.canClose(seat) && g.Tricks[seat] > 0 && g.Points[seat]+g.sure(seat, true) >= target {
			return action{Close: true}
		}
	}
	if level <= 1 {
		c := legal[g.rnd.IntN(len(legal))]
		return action{Play: &c, Marry: g.marriage(seat, c)}
	}
	if len(g.Table) == 0 {
		return g.lead(seat, level)
	}
	led := g.Table[0]
	var win []cards.Card
	for _, c := range legal {
		if g.beats(led, c) {
			win = append(win, c)
		}
	}
	gain := value(led)
	if len(win) > 0 {
		cheap := g.cheapest(seat, win)
		reach := g.Points[seat]+g.Waiting[seat]+gain+value(cheap) >= target
		worth := g.strict() || cheap.Suit() == led.Suit() || gain >= 10 || reach ||
			(level >= 3 && gain+value(cheap) >= 10 && cheap.Suit() == g.Trump && value(cheap) <= 3)
		if worth {
			return action{Play: &cheap}
		}
	}
	c := g.cheapest(seat, legal)
	return action{Play: &c}
}

// lead picks the card to lead at levels 2 and 3.
func (g *state) lead(seat, level int) action {
	hand := g.Hands[seat]
	// A marriage: trumps first, the queen leads so the king stays to win later.
	best := -1
	for _, c := range hand {
		if c.Rank() == cards.Queen && g.marriage(seat, c) {
			if best < 0 || c.Suit() == g.Trump {
				best = int(c)
			}
		}
	}
	if best >= 0 {
		c := cards.Card(best)
		return action{Play: &c, Marry: true}
	}
	if level >= 3 && g.strict() {
		// Sure winners first, the highest value first; trumps before the others to pull the other's trumps.
		var top cards.Card
		found := false
		for _, c := range hand {
			if g.isTop(seat, c) && (!found || c.Suit() == g.Trump && top.Suit() != g.Trump ||
				(c.Suit() == g.Trump) == (top.Suit() == g.Trump) && value(c) > value(top)) {
				top, found = c, true
			}
		}
		if found {
			return action{Play: &top}
		}
	}
	c := g.cheapest(seat, hand)
	return action{Play: &c}
}

// cheapest is the card of cs that costs the least to give away: low value, not a trump, not a marriage half,
// and at level 3 not a sure winner.
func (g *state) cheapest(seat int, cs []cards.Card) cards.Card {
	best, bestCost := cs[0], 1<<30
	for _, c := range cs {
		cost := value(c) * 10
		if c.Suit() == g.Trump {
			cost += 60
		}
		if (c.Rank() == cards.King || c.Rank() == cards.Queen) && cards.Has(g.Hands[seat], cards.Of(cards.King+cards.Queen-c.Rank(), c.Suit())) {
			cost += 80
		}
		if cost < bestCost {
			best, bestCost = c, cost
		}
	}
	return best
}

// out tells whether a card is still unseen by seat: not in its hand, not in a finished trick, not on the table
// and not the open trump card.
func (g *state) out(seat int, c cards.Card) bool {
	return !cards.Has(g.Hands[seat], c) && !cards.Has(g.Taken[0], c) && !cards.Has(g.Taken[1], c) &&
		!cards.Has(g.Table, c) && !(g.TrumpUp && g.TrumpC == c)
}

// isTop: no unseen card of the suit is higher than c.
func (g *state) isTop(seat int, c cards.Card) bool {
	for _, r := range []int{cards.Ace, 10, cards.King, cards.Queen, cards.Jack, 9} {
		o := cards.Of(r, c.Suit())
		if value(o) > value(c) && g.out(seat, o) {
			return false
		}
	}
	return true
}

// sure is a guess of the points seat's sure winners bring: each card at the top of its suit, counted down,
// with a few points for the card the other must give. With strict set, the rules of the closed stock apply.
func (g *state) sure(seat int, strict bool) int {
	n := 0
	for s := range 4 {
		mine := []cards.Card{}
		for _, c := range g.Hands[seat] {
			if c.Suit() == s {
				mine = append(mine, c)
			}
		}
		// Walk the ranks from the top: own cards count while no unseen card is above them.
		for _, r := range []int{cards.Ace, 10, cards.King, cards.Queen, cards.Jack, 9} {
			c := cards.Of(r, s)
			if cards.Has(mine, c) {
				n += value(c) + 3
				continue
			}
			if g.out(seat, c) {
				break
			}
		}
	}
	if !strict {
		return n / 2
	}
	return n
}
