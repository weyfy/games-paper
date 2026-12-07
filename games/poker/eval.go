package poker

import "gamespaper/kit/cards"

// Hand categories, low to high. A Score holds the category in bits 20 to 23 and up to five rank values
// (2 to 14, the ace high) in bits 16 to 0, four bits each, most important first. A higher Score is a
// better hand; equal Scores split.
const (
	HighCard = iota
	OnePair
	TwoPair
	Trips
	Straight
	Flush
	FullHouse
	Quads
	StraightFlush
)

type Score uint32

func (s Score) Category() int { return int(s >> 20) }

// kick returns the rank value at place i (0 = most important).
func (s Score) kick(i int) int { return int(s>>(16-4*i)) & 0xf }

func score(cat int, ranks ...int) Score {
	s := Score(cat) << 20
	for i, r := range ranks {
		s |= Score(r) << (16 - 4*i)
	}
	return s
}

// value is a card's rank for this game: two to ten as printed, jack 11, queen 12, king 13, ace 14.
func value(c cards.Card) int {
	if c.Rank() == cards.Ace {
		return 14
	}
	return c.Rank()
}

// straightHigh returns the top of the highest five ranks in a row in mask (bit v = rank value v), or 0.
// The ace also counts below the two: ace to five is the lowest straight, five high.
func straightHigh(mask uint16) int {
	if mask&(1<<14) != 0 {
		mask |= 1 << 1
	}
	for hi := 14; hi >= 5; hi-- {
		if (mask>>(hi-4))&0x1f == 0x1f {
			return hi
		}
	}
	return 0
}

// topBits returns the n highest rank values set in mask, high first.
func topBits(mask uint16, n int) []int {
	out := make([]int, 0, n)
	for v := 14; v >= 2 && len(out) < n; v-- {
		if mask&(1<<v) != 0 {
			out = append(out, v)
		}
	}
	return out
}

// Evaluate scores the best five of five to seven cards. It does not look at more than seven.
func Evaluate(cs []cards.Card) Score {
	var count [15]int
	var suit [4]uint16
	var suitN [4]int
	var all uint16
	for _, c := range cs {
		v := value(c)
		count[v]++
		suit[c.Suit()] |= 1 << v
		suitN[c.Suit()]++
		all |= 1 << v
	}
	for s := 0; s < 4; s++ {
		if suitN[s] >= 5 {
			if hi := straightHigh(suit[s]); hi > 0 {
				return score(StraightFlush, hi)
			}
		}
	}
	var quad, trip1, trip2, pair1, pair2 int
	for v := 14; v >= 2; v-- {
		switch count[v] {
		case 4:
			quad = v
		case 3:
			if trip1 == 0 {
				trip1 = v
			} else if trip2 == 0 {
				trip2 = v
			}
		case 2:
			switch {
			case pair1 == 0:
				pair1 = v
			case pair2 == 0:
				pair2 = v
			}
		}
	}
	if quad > 0 {
		return score(Quads, quad, topBits(all&^(1<<quad), 1)[0])
	}
	if trip1 > 0 && (trip2 > 0 || pair1 > 0) {
		return score(FullHouse, trip1, max(trip2, pair1))
	}
	for s := 0; s < 4; s++ {
		if suitN[s] >= 5 {
			return score(Flush, topBits(suit[s], 5)...)
		}
	}
	if hi := straightHigh(all); hi > 0 {
		return score(Straight, hi)
	}
	if trip1 > 0 {
		return score(Trips, append([]int{trip1}, topBits(all&^(1<<trip1), 2)...)...)
	}
	if pair2 > 0 {
		return score(TwoPair, pair1, pair2, topBits(all&^(1<<pair1|1<<pair2), 1)[0])
	}
	if pair1 > 0 {
		return score(OnePair, append([]int{pair1}, topBits(all&^(1<<pair1), 3)...)...)
	}
	return score(HighCard, topBits(all, 5)...)
}

// Best returns the five cards that make the Score of cs (5 to 7 cards), high groups first.
func Best(cs []cards.Card) []cards.Card {
	want := Evaluate(cs)
	n := len(cs)
	idx := []int{0, 1, 2, 3, 4}
	pick := make([]cards.Card, 5)
	for {
		for i, j := range idx {
			pick[i] = cs[j]
		}
		if Evaluate(pick) == want {
			return order(pick)
		}
		// the next combination of 5 of n
		i := 4
		for i >= 0 && idx[i] == n-5+i {
			i--
		}
		if i < 0 {
			return nil
		}
		idx[i]++
		for j := i + 1; j < 5; j++ {
			idx[j] = idx[j-1] + 1
		}
	}
}

// order sorts five cards: bigger groups first, then higher rank, then suit.
func order(cs []cards.Card) []cards.Card {
	var count [15]int
	for _, c := range cs {
		count[value(c)]++
	}
	out := append([]cards.Card(nil), cs...)
	less := func(a, b cards.Card) bool {
		va, vb := value(a), value(b)
		if count[va] != count[vb] {
			return count[va] > count[vb]
		}
		if va != vb {
			return va > vb
		}
		return a.Suit() < b.Suit()
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && less(out[j], out[j-1]); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

var (
	rankOne  = [15]string{2: "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "jack", "queen", "king", "ace"}
	rankMany = [15]string{2: "twos", "threes", "fours", "fives", "sixes", "sevens", "eights", "nines", "tens", "jacks", "queens", "kings", "aces"}
)

// Name says a Score in plain words: "Full house, queens over fives".
func (s Score) Name() string {
	k := s.kick
	switch s.Category() {
	case StraightFlush:
		if k(0) == 14 {
			return "Royal straight flush"
		}
		return "Straight flush, " + rankOne[k(0)] + " high"
	case Quads:
		return "Four " + rankMany[k(0)]
	case FullHouse:
		return "Full house, " + rankMany[k(0)] + " over " + rankMany[k(1)]
	case Flush:
		return "Flush, " + rankOne[k(0)] + " high"
	case Straight:
		return "Straight, " + rankOne[k(0)] + " high"
	case Trips:
		return "Three " + rankMany[k(0)]
	case TwoPair:
		return "Two pair, " + rankMany[k(0)] + " and " + rankMany[k(1)]
	case OnePair:
		return "Pair of " + rankMany[k(0)]
	}
	return "High card " + rankOne[k(0)]
}

// CategoryNames: the hand ranks, low to high, as in rules.md.
var CategoryNames = [...]string{"High card", "One pair", "Two pair", "Three of a kind", "Straight", "Flush", "Full house", "Four of a kind", "Straight flush"}
