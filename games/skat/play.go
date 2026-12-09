package skat

import (
	"sort"

	"gamespaper/kit/cards"
)

// worth: the card points of one card: ace 11, ten 10, king 4, queen 3, jack 2, the rest none. 120 in all.
func worth(c cards.Card) int {
	switch c.Rank() {
	case cards.Ace:
		return 11
	case 10:
		return 10
	case cards.King:
		return 4
	case cards.Queen:
		return 3
	case cards.Jack:
		return 2
	}
	return 0
}

func points(cs []cards.Card) int {
	n := 0
	for _, c := range cs {
		n += worth(c)
	}
	return n
}

// trumpSuit: the group a trump belongs to when it is led ("trump"), else the card's suit.
const trumpGroup = 4

// group: the suit a card follows in a game of kind: in a suit game and grand the jacks and the trump suit form
// one group of trumps; in null and in Ramsch each card keeps its suit, except that Ramsch (played as grand) makes
// the jacks trumps.
func group(kind string, c cards.Card) int {
	if kind == kindNull {
		return c.Suit()
	}
	if c.Rank() == cards.Jack || c.Suit() == suitOf(kind) {
		return trumpGroup
	}
	return c.Suit()
}

// strength: the order of the cards within a game: a trump above every other card, a card of the suit led above
// the rest. Higher wins. For null: A K Q J 10 9 8 7; else jacks clubs to diamonds, then A 10 K Q 9 8 7.
func strength(kind string, c cards.Card) int {
	if kind == kindNull {
		return [...]int{0, 8, 0, 0, 0, 0, 0, 1, 2, 3, 4, 5, 6, 7}[c.Rank()]
	}
	if c.Rank() == cards.Jack {
		return 20 + [4]int{3, 2, 1, 4}[c.Suit()] // spades 3, hearts 2, diamonds 1, clubs 4
	}
	r := [...]int{0, 7, 0, 0, 0, 0, 0, 1, 2, 3, 6, 0, 4, 5}[c.Rank()]
	if group(kind, c) == trumpGroup {
		return 10 + r
	}
	return r
}

// legal: the cards of hand that may go on trick: the group led if the hand holds one, else any card.
func legal(kind string, hand, trick []cards.Card) []cards.Card {
	if len(trick) > 0 {
		g := group(kind, trick[0])
		out := []cards.Card{}
		for _, c := range hand {
			if group(kind, c) == g {
				out = append(out, c)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return append([]cards.Card{}, hand...)
}

// best: the index in trick of the card that takes it: the highest trump, else the highest of the group led.
func best(kind string, trick []cards.Card) int {
	b := 0
	for i := 1; i < len(trick); i++ {
		c, w := trick[i], trick[b]
		gc, gw := group(kind, c), group(kind, w)
		switch {
		case kind != kindNull && gc == trumpGroup && gw != trumpGroup:
			b = i
		case gc == gw && strength(kind, c) > strength(kind, w):
			b = i
		}
	}
	return b
}

// taker: the place that takes a full trick led by lead.
func taker(kind string, lead int, trick []cards.Card) int { return (lead + best(kind, trick)) % places }

// sortHand: a hand in the screen's order for a game of kind ("" before the declaration: as a suit game of
// clubs would sort it, without the clubs among the trumps): the trumps first, then clubs, hearts, spades and
// diamonds, so black and red take turns; high first within each.
func sortHand(kind string, hand []cards.Card) []cards.Card {
	out := append([]cards.Card{}, hand...)
	k := kind
	if k == "" {
		k = kindGrand
	}
	suitPlace := map[int]int{cards.Clubs: 0, cards.Hearts: 1, cards.Spades: 2, cards.Diamonds: 3}
	key := func(c cards.Card) int {
		if group(k, c) == trumpGroup {
			return -strength(k, c) // trumps first, the highest at the left
		}
		return 100*(suitPlace[c.Suit()]+1) + 50 - strength(k, c)
	}
	sort.SliceStable(out, func(i, j int) bool { return key(out[i]) < key(out[j]) })
	return out
}
