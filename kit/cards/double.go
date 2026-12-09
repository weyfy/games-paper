package cards

import "errors"

// A game played with two packs holds two copies of each card. The checks here are those of Check and CheckList
// with a number of copies: a card may be in as many places as it has copies, never more.

// CheckCopies tests piles of cards of a game with copies of each card of deck: every card valid and in the deck,
// none more often than copies; with whole, every copy is somewhere.
func CheckCopies(deck []Card, copies int, whole bool, piles ...[]Card) error {
	if copies < 1 {
		return errors.New("bad copies")
	}
	var in [Size]bool
	var seen [Size]int
	for _, c := range deck {
		if c.Valid() {
			in[c] = true
		}
	}
	n := 0
	for _, p := range piles {
		if len(p) > Size*copies {
			return errors.New("too many cards")
		}
		for _, c := range p {
			if !c.Valid() || !in[c] {
				return errors.New("a card that is not in this deck")
			}
			seen[c]++
			if seen[c] > copies {
				return errors.New("a card is in too many places")
			}
			n++
		}
	}
	if whole && n != len(deck)*copies {
		return errors.New("cards are missing")
	}
	return nil
}

// CheckListCopies tests a list of cards from a view or an action: at most max cards, each valid, none more often
// than copies.
func CheckListCopies(cs []Card, max, copies int) error {
	if len(cs) > max {
		return errors.New("too many cards")
	}
	var seen [Size]int
	for _, c := range cs {
		if !c.Valid() {
			return errors.New("bad card list")
		}
		seen[c]++
		if seen[c] > copies {
			return errors.New("bad card list")
		}
	}
	return nil
}

// Count tells how many copies of c are in cs.
func Count(cs []Card, c Card) int {
	n := 0
	for _, x := range cs {
		if x == c {
			n++
		}
	}
	return n
}

// HasAll tells whether cs holds every card of take, a copy for each time it is named.
func HasAll(cs, take []Card) bool {
	for i, c := range take {
		if Count(take[:i+1], c) > Count(cs, c) {
			return false
		}
	}
	return true
}

// CheckCommonCopies is CheckCommon for a game with copies of each card: a hand may hold each card that often.
func (c *Common) CheckCommonCopies(levels, copies int) error { return c.checkCommon(levels, copies) }
