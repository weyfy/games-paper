package gofish

import (
	"slices"

	"gamespaper/kit/cards"
)

// choose picks the rank the tablet asks for. Level 1 asks for any rank it holds. Level 2 asks for a rank the
// other player asked for (so holds), but forgets half the time; otherwise its biggest group. Level 3 always
// remembers, and skips ranks the other lately said go fish to or gave away.
func (g *state) choose(seat, level int) action {
	hand, other := g.Hands[seat], 1-seat
	held := []int{}
	for _, c := range cards.Sorted(hand, nil) {
		if !slices.Contains(held, c.Rank()) {
			held = append(held, c.Rank())
		}
	}
	if level <= 1 {
		return action{Ask: held[g.rnd.IntN(len(held))]}
	}
	if level >= 3 || g.rnd.IntN(2) == 0 {
		known := []int{}
		for _, r := range held {
			if slices.Contains(g.Holds[other], r) {
				known = append(known, r)
			}
		}
		if len(known) > 0 {
			return action{Ask: known[g.rnd.IntN(len(known))]}
		}
	}
	pool := held
	if level >= 3 {
		open := slices.DeleteFunc(slices.Clone(held), func(r int) bool { return slices.Contains(g.Denied[other], r) })
		if len(open) > 0 {
			pool = open
		}
	}
	best, most := []int{}, 0
	for _, r := range pool {
		switch n := cards.CountRank(hand, r); {
		case n > most:
			best, most = []int{r}, n
		case n == most:
			best = append(best, r)
		}
	}
	return action{Ask: best[g.rnd.IntN(len(best))]}
}
