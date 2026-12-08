package war

import (
	"slices"

	"gamespaper/kit/cards"
)

// choose picks the card of side s's hand for the coming battle. It reads only what that player knows: the own
// hand, the cards turned face up so far and the size of the war on the table; never the other side's choice,
// hand or pile.
//
//   - Level 1 lays any card.
//   - Level 2 lays its middle card, and its highest in a war.
//   - Level 3 counts the cards that were shown. It wins cheaply: in a war the lowest card that surely wins,
//     else its highest. In a plain battle it keeps its highest card for a war and lays the lowest of the others
//     that likely wins; a card that likely loses is given up.

// Level 3's bounds on the share of the unseen cards a card beats. Tried against levels 1 and 2 over 400 games
// each (TestLevels): 0.2 to 0.4 and 0.4 to 0.7 all win about two games of three.
const giveUp, likely = 0.3, 0.6

func (g *state) choose(s int) int {
	h := g.Hands[s]
	if len(h) <= 1 {
		return 0
	}
	order := make([]int, len(h)) // hand places from the lowest card to the highest
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return high(h[a]) - high(h[b]) })
	switch g.Level {
	case 1:
		return g.rnd.IntN(len(h))
	case 2:
		if g.War {
			return order[len(order)-1]
		}
		return order[(len(order)-1)/2]
	}
	beat := g.odds(s)
	if g.War {
		for _, i := range order {
			if beat(h[i]) >= 1 {
				return i
			}
		}
		return order[len(order)-1]
	}
	// A plain battle: the highest card stays in the hand for a war.
	keep := order[:len(order)-1]
	if beat(h[keep[0]]) < giveUp {
		return keep[0] // a likely loser: give it up here, not in a war
	}
	for _, i := range keep {
		if beat(h[i]) >= likely {
			return i
		}
	}
	return keep[0]
}

// odds gives, for a card, the share of the cards side s has not seen that it beats: the other side's card comes
// from those.
func (g *state) odds(s int) func(cards.Card) float64 {
	var unseen []int
	for _, c := range cards.Deck52() {
		if !cards.Has(g.Seen, c) && !cards.Has(g.Hands[s], c) {
			unseen = append(unseen, high(c))
		}
	}
	return func(c cards.Card) float64 {
		if len(unseen) == 0 {
			return 1
		}
		n := 0
		for _, u := range unseen {
			if u < high(c) {
				n++
			}
		}
		return float64(n) / float64(len(unseen))
	}
}
