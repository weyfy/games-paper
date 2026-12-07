package rummy

import "gamespaper/kit/cards"

// choose is the tablet's next move for seat at a level. It looks only at what that seat may know: its own
// hand, the top discard, the melds on the table, and which discards the other took (they were face up).
//
//	1: sees a useful discard half the time, lays down a meld it finds, discards at random half the time.
//	2: takes the discard when it completes a meld, lays down the most points it can, adds to melds, and
//	   discards its highest loose card.
//	3: also counts only partners whose missing card can still come, and does not discard what the other
//	   can use.
func (g *state) choose(seat, level int) action {
	hand := g.Hands[seat]
	if !g.Drew {
		if len(g.Pile) > 0 {
			top := g.Pile[len(g.Pile)-1]
			if (level >= 2 || g.rnd.IntN(2) == 0) && g.useful(hand, top) || len(g.Stock) == 0 {
				return action{Take: true}
			}
		}
		return action{Draw: true}
	}
	if level <= 1 {
		if c := candidates(hand); len(c) > 0 {
			return action{Meld: c[g.rnd.IntN(len(c))]}
		}
	} else if b := best(hand); len(b) > 0 {
		return action{Meld: b[0]}
	}
	for _, c := range hand {
		if to := g.fitAt(c); to >= 0 && (level >= 2 || g.rnd.IntN(2) == 0) {
			c := c
			return action{Lay: &c, To: &to}
		}
	}
	var can []cards.Card
	for _, c := range hand {
		if len(hand) == 1 || len(g.Took) == 0 || c != g.Took[0] {
			can = append(can, c)
		}
	}
	pick := can[0]
	if level <= 1 && g.rnd.IntN(2) == 0 {
		pick = can[g.rnd.IntN(len(can))]
	} else {
		bestScore := -1 << 30
		for _, c := range can {
			if s := g.loose(seat, hand, c, level); s > bestScore {
				pick, bestScore = c, s
			}
		}
	}
	return action{Discard: &pick}
}

// useful: the card completes a meld with the hand, or can be added to a meld on the table.
func (g *state) useful(hand []cards.Card, c cards.Card) bool {
	if g.fitAt(c) >= 0 {
		return true
	}
	for _, m := range best(append(append([]cards.Card{}, hand...), c)) {
		if cards.Has(m, c) {
			return true
		}
	}
	return false
}

// loose scores how gladly c goes to the discards: high points, few partners in the hand. Level 3 also keeps
// cards the other could add to a meld, or that sit near a discard the other took.
func (g *state) loose(seat int, hand []cards.Card, c cards.Card, level int) int {
	links := 0
	for _, o := range hand {
		if o == c {
			continue
		}
		d := abs(o.Rank() - c.Rank())
		switch {
		case o.Rank() == c.Rank() && (level < 3 || g.live(hand, setOf(c, o)...)):
			links += 2
		case o.Suit() == c.Suit() && d >= 1 && d <= 2 && (level < 3 || g.live(hand, runOf(c, o)...)):
			links += 3 - d
		}
	}
	s := value(c)*2 - links*4
	if level >= 3 {
		if g.fitAt(c) >= 0 {
			s -= 30
		}
		for _, o := range g.Picked[1-seat] {
			if o.Rank() == c.Rank() || o.Suit() == c.Suit() && abs(o.Rank()-c.Rank()) <= 2 {
				s -= 12
			}
		}
		if len(g.Hands[1-seat]) <= 3 {
			s += value(c) * 2 // the other is close to going out: shed points
		}
	}
	return s
}

// live: at least one of the cards could still come, as far as seat knows: not in its hand, not on the
// table, not in the discards it saw go down.
func (g *state) live(hand []cards.Card, need ...cards.Card) bool {
	for _, c := range need {
		if !c.Valid() || cards.Has(hand, c) || cards.Has(g.Pile, c) {
			continue
		}
		seen := false
		for _, m := range g.Melds {
			seen = seen || cards.Has(m, c)
		}
		if !seen {
			return true
		}
	}
	return false
}

// setOf is what completes a pair: the other two cards of its rank.
func setOf(a, b cards.Card) []cards.Card {
	var out []cards.Card
	for s := range 4 {
		if s != a.Suit() && s != b.Suit() {
			out = append(out, cards.Of(a.Rank(), s))
		}
	}
	return out
}

// runOf is what completes two cards of a suit near each other: the card between, or the cards at both ends.
func runOf(a, b cards.Card) []cards.Card {
	lo, hi := min(a.Rank(), b.Rank()), max(a.Rank(), b.Rank())
	if hi-lo == 2 {
		return []cards.Card{cards.Of(lo+1, a.Suit())}
	}
	var out []cards.Card
	if lo > 1 {
		out = append(out, cards.Of(lo-1, a.Suit()))
	}
	if hi < 13 {
		out = append(out, cards.Of(hi+1, a.Suit()))
	}
	return out
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// candidates lists every meld the hand can lay down: sets of three and four, and every run of three or more.
func candidates(hand []cards.Card) [][]cards.Card {
	var out [][]cards.Card
	for r := 1; r <= 13; r++ {
		var same []cards.Card
		for _, c := range hand {
			if c.Rank() == r {
				same = append(same, c)
			}
		}
		if len(same) >= 3 {
			out = append(out, same)
		}
		if len(same) == 4 {
			for skip := range 4 {
				var three []cards.Card
				for i, c := range same {
					if i != skip {
						three = append(three, c)
					}
				}
				out = append(out, three)
			}
		}
	}
	for s := range 4 {
		for lo := 1; lo <= 11; lo++ {
			for hi := lo + 2; hi <= 13; hi++ {
				run, ok := []cards.Card{}, true
				for r := lo; r <= hi && ok; r++ {
					c := cards.Of(r, s)
					ok = cards.Has(hand, c)
					run = append(run, c)
				}
				if !ok {
					break
				}
				out = append(out, run)
			}
		}
	}
	return out
}

// best is the set of melds without a shared card that takes the most points out of the hand.
func best(hand []cards.Card) [][]cards.Card {
	cands := candidates(hand)
	var top [][]cards.Card
	topVal := 0
	var walk func(from int, used []cards.Card, chosen [][]cards.Card, val int)
	walk = func(from int, used []cards.Card, chosen [][]cards.Card, val int) {
		if val > topVal {
			top, topVal = append([][]cards.Card{}, chosen...), val
		}
		for i := from; i < len(cands); i++ {
			free := true
			for _, c := range cands[i] {
				if cards.Has(used, c) {
					free = false
					break
				}
			}
			if free {
				walk(i+1, append(append([]cards.Card{}, used...), cands[i]...), append(chosen, cands[i]), val+worth(cands[i])+len(cands[i]))
			}
		}
	}
	walk(0, nil, nil, 0)
	return top
}
