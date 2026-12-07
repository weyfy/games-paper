package eights

import "gamespaper/kit/cards"

// choose is the tablet's move for seat at a level. It looks only at what that seat may know: its own hand,
// the open pile, the counts, and which suits the other player passed on.
//
//	1: any card that fits, at random; an eight names a random suit.
//	2: keeps eights for last; plays the card that leaves the longest suit; an eight names its longest suit.
//	3: also sheds high cards first, steers to a suit the other player passed on, and plays an eight early
//	   when the other player is close to going out.
func (g *state) choose(seat, level int) action {
	hand := g.Hands[seat]
	var fit []cards.Card
	for _, c := range hand {
		if g.fits(c) {
			fit = append(fit, c)
		}
	}
	canRefill := len(g.Stock) > 0 || len(g.Pile) > 1
	if len(fit) == 0 {
		if !g.Drew && canRefill {
			return action{Draw: true}
		}
		return action{Pass: true}
	}
	if level <= 1 {
		c := fit[g.rnd.IntN(len(fit))]
		return play(c, g.rnd.IntN(4))
	}
	best, bestScore := fit[0], -1<<30
	for _, c := range fit {
		if s := g.score(seat, c, level); s > bestScore {
			best, bestScore = c, s
		}
	}
	return play(best, g.nameSuit(seat, best, level))
}

func play(c cards.Card, suit int) action {
	a := action{Play: &c}
	if c.Rank() == 8 {
		a.Suit = &suit
	}
	return a
}

// score of playing c: higher is better.
func (g *state) score(seat int, c cards.Card, level int) int {
	hand := g.Hands[seat]
	other := len(g.Hands[1-seat])
	s := 0
	if c.Rank() == 8 {
		s -= 1000 // an eight is kept for need
		if level >= 3 && other <= 2 {
			s += 700 // the other player is close to going out: change the suit now
		}
	}
	// The suit left to follow: the longer the own suit, the easier the next turn.
	s += 20 * (cards.CountSuit(hand, c.Suit()) - 1)
	if level >= 3 {
		s += 3 * value(c) // shed points before the end
		if c.Rank() != 8 && g.Lacks[1-seat][c.Suit()] {
			s += 60 // they passed on this suit
		}
	}
	return s
}

// nameSuit picks the suit to name with an eight: the longest suit left in the hand, at level 3 a suit the
// other player passed on when it holds as many.
func (g *state) nameSuit(seat int, eight cards.Card, level int) int {
	if eight.Rank() != 8 {
		return 0
	}
	rest := append([]cards.Card{}, g.Hands[seat]...)
	cards.Remove(&rest, eight)
	best, bestN := eight.Suit(), -1
	for s := range 4 {
		n := 0
		for _, c := range rest {
			if c.Suit() == s && c.Rank() != 8 {
				n += 2
			}
		}
		if level >= 3 && g.Lacks[1-seat][s] {
			n++
		}
		if n > bestN {
			best, bestN = s, n
		}
	}
	return best
}
