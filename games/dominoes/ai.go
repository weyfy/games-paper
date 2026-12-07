package dominoes

import (
	"math/rand/v2"
	"slices"
)

// choose picks the move of seat s from what s may know: its own hand, the line, the size of the pile and of
// the other hand, and the numbers the other seat drew or passed on. It never reads the other hand or the pile.
// ok is false when no tile fits: then s draws or passes.
//   - Level 1: any tile that fits.
//   - Level 2: the heaviest tile that fits, a double first, to keep few pips in hand.
//   - Level 3: weighs the pips, keeps tiles that fit the new ends, and leaves ends the other player lacks:
//     a number it drew or passed on, or a number whose seven tiles are all in sight.
func choose(g *state, s, level int, rnd *rand.Rand) (move, bool) {
	ms := g.moves(s)
	if len(ms) == 0 {
		return move{}, false
	}
	if level <= 1 {
		return ms[rnd.IntN(len(ms))], true
	}
	best, bestScore := []move{}, -1<<30
	for _, m := range ms {
		sc := 10 * pips(m.T)
		if double(m.T) {
			sc += 15
		}
		if level >= 3 {
			sc += g.weigh(s, m)
		}
		switch {
		case sc > bestScore:
			best, bestScore = []move{m}, sc
		case sc == bestScore:
			best = append(best, m)
		}
	}
	return best[rnd.IntN(len(best))], true
}

// weigh scores the ends that move m leaves for seat s (level 3).
func (g *state) weigh(s int, m move) int {
	l, r := g.ends()
	a, b := tileA[m.T], tileB[m.T]
	other := func(n int) int { // the number a tile shows outward after it joins n
		if a == n {
			return b
		}
		return a
	}
	switch {
	case len(g.Line) == 0:
		l, r = a, b
	case m.End == 0:
		l = other(l)
	default:
		r = other(r)
	}
	rest := slices.DeleteFunc(slices.Clone(g.Hands[s]), func(t int) bool { return t == m.T })
	// How many tiles of each number s can see: in the line, in its hand after the move, the tile itself.
	var seen [7]int
	count := func(t int) {
		seen[tileA[t]]++
		if !double(t) {
			seen[tileB[t]]++
		}
	}
	for _, p := range g.Line {
		count(p.T)
	}
	for _, t := range g.Hands[s] {
		count(t)
	}
	sc := 0
	for _, t := range rest {
		if has(t, l) || has(t, r) {
			sc += 20 // a tile for my next turn
		}
	}
	lacks := g.Lacks[1-s]
	for _, n := range []int{l, r} {
		if lacks&(1<<n) != 0 || seen[n] == 7 {
			sc += 45 // the other player most likely has no tile for this end
		}
		mine := 0
		for _, t := range rest {
			if has(t, n) {
				mine++
			}
		}
		sc += 8 * mine // ends of my numbers stay mine
	}
	return sc
}
