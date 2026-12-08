package cribbage

import (
	"strconv"

	"gamespaper/kit/cards"
)

// part is one item of a count, as the screen names it: "fifteen" 2, "pair" 2, "run of three" 3.
type part struct {
	Name   string `json:"name"`
	Points int    `json:"points"`
}

// total adds the points of a count.
func total(ps []part) int {
	n := 0
	for _, p := range ps {
		n += p.Points
	}
	return n
}

// value: the count of a card in play and in fifteens. Court cards count 10, the ace 1.
func value(c cards.Card) int { return min(c.Rank(), 10) }

// many names n items of one kind: "fifteen", or "3 fifteens".
func many(n int, one, more string) string {
	if n == 1 {
		return one
	}
	return word(n) + " " + more
}

// word names a small count in letters, so a count never stands next to its points: "run of four 4".
func word(n int) string {
	names := []string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight"}
	if n >= 0 && n < len(names) {
		return names[n]
	}
	return strconv.Itoa(n)
}

// countHand is the show of four cards with the starter: fifteens, pairs, runs, a flush and the right jack.
// A crib's flush counts only with the starter in the suit.
func countHand(hand []cards.Card, starter cards.Card, crib bool) []part {
	all := append(append([]cards.Card{}, hand...), starter)
	ps := []part{}
	// Fifteens: every set of cards that adds up to 15.
	n := 0
	for m := 1; m < 1<<len(all); m++ {
		s := 0
		for i, c := range all {
			if m&(1<<i) != 0 {
				s += value(c)
			}
		}
		if s == 15 {
			n++
		}
	}
	if n > 0 {
		ps = append(ps, part{many(n, "fifteen", "fifteens"), 2 * n})
	}
	// Pairs: two of a rank 2, three 6, four 12.
	var byRank [cards.King + 1]int
	for _, c := range all {
		byRank[c.Rank()]++
	}
	for r := cards.Ace; r <= cards.King; r++ {
		switch byRank[r] {
		case 2:
			ps = append(ps, part{"pair", 2})
		case 3:
			ps = append(ps, part{"three of a kind", 6})
		case 4:
			ps = append(ps, part{"four of a kind", 12})
		}
	}
	// Runs: the longest run, once for each way to make it (a double run counts twice).
	for size := len(all); size >= 3; size-- {
		k := 0
		for m := 1; m < 1<<len(all); m++ {
			var pick []cards.Card
			for i, c := range all {
				if m&(1<<i) != 0 {
					pick = append(pick, c)
				}
			}
			if len(pick) == size && isRun(pick) {
				k++
			}
		}
		if k > 0 {
			ps = append(ps, part{many(k, "run of "+word(size), "runs of "+word(size)), k * size})
			break
		}
	}
	// A flush: the four of the hand in one suit (a crib: all five).
	flush := true
	for _, c := range hand[1:] {
		flush = flush && c.Suit() == hand[0].Suit()
	}
	switch {
	case flush && starter.Suit() == hand[0].Suit():
		ps = append(ps, part{"flush", 5})
	case flush && !crib:
		ps = append(ps, part{"flush", 4})
	}
	// The jack of the starter's suit in the hand.
	for _, c := range hand {
		if c.Rank() == cards.Jack && c.Suit() == starter.Suit() {
			ps = append(ps, part{"right jack", 1})
		}
	}
	return ps
}

// isRun: the cards have different ranks that follow each other.
func isRun(cs []cards.Card) bool {
	var seen [cards.King + 2]bool
	lo, hi := cards.King, cards.Ace
	for _, c := range cs {
		r := c.Rank()
		if seen[r] {
			return false
		}
		seen[r] = true
		lo, hi = min(lo, r), max(hi, r)
	}
	return hi-lo == len(cs)-1
}

// pegPoints are the points of a card played on the pile (the pile holds the card last): fifteen, thirty-one,
// pairs and runs at the end of the pile.
func pegPoints(pile []cards.Card, count int) []part {
	ps := []part{}
	switch count {
	case 15:
		ps = append(ps, part{"fifteen", 2})
	case 31:
		ps = append(ps, part{"thirty-one", 2})
	}
	last := pile[len(pile)-1]
	same := 1
	for i := len(pile) - 2; i >= 0 && pile[i].Rank() == last.Rank(); i-- {
		same++
	}
	switch same {
	case 2:
		ps = append(ps, part{"pair", 2})
	case 3:
		ps = append(ps, part{"three of a kind", 6})
	case 4:
		ps = append(ps, part{"four of a kind", 12})
	}
	for k := len(pile); k >= 3; k-- {
		if isRun(pile[len(pile)-k:]) {
			ps = append(ps, part{"run of " + word(k), k})
			break
		}
	}
	return ps
}
