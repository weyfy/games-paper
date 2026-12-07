package shutbox

import (
	"math/bits"
	"sync"
)

// The tablet player.
//
// Level 3 plays exactly best for a stated aim. The first seat of a round (and a player alone) aims at the
// lowest score on average; a later seat aims at the most chance to beat the lowest score so far (a tie counts
// half). For either aim f(score), the value of an open set of tiles A before a throw is
//
//	V(A) = best over the throws allowed (two dice; one die too when 7, 8 and 9 are shut) of
//	       sum over the throws t: P(t) * C(A, t),
//	C(A, t) = best over the sets S of open tiles that sum to t: V(A without S), or f(sum of A) when none fits,
//
// and V(no tile open) = f(0). A without S has fewer tiles than A, so V fills from the empty set up over all 512
// sets (backward induction) and is exact. The tests check it against a brute force that walks every sequence of
// throws on small sets.
//
// Level 2 shuts the fewest tiles it can (of equal counts the set with the lowest tile) and always throws two
// dice. Level 1 shuts the most tiles it can, the lowest first (a common beginner's way), and always throws two
// dice.

const all = 1<<9 - 1 // tiles 1..9: bit f-1

// sumOf is the sum of the tiles of a set.
func sumOf(a int) int {
	s := 0
	for f := 1; f <= 9; f++ {
		if a&(1<<(f-1)) != 0 {
			s += f
		}
	}
	return s
}

// oneAllowed: one die may be thrown once 7, 8 and 9 are shut.
func oneAllowed(a int) bool { return a&(0b111<<6) == 0 }

var (
	bySum [13][]int // every set of tiles by its sum 1..12 (two dice reach 12)
	pTwo  [13]float64
	pOne  [13]float64
)

func init() {
	for s := 1; s <= all; s++ {
		if t := sumOf(s); t <= 12 {
			bySum[t] = append(bySum[t], s)
		}
	}
	for a := 1; a <= 6; a++ {
		pOne[a] = 1.0 / 6
		for b := 1; b <= 6; b++ {
			pTwo[a+b] += 1.0 / 36
		}
	}
}

// fits lists the sets of open tiles of a that sum to t.
func fits(a, t int) []int {
	var out []int
	if t < 1 || t > 12 {
		return out
	}
	for _, s := range bySum[t] {
		if s&a == s {
			out = append(out, s)
		}
	}
	return out
}

// aim is a value to make as large as possible from a final score.
type aim func(score int) float64

// lowAim: the lowest score on average.
func lowAim(score int) float64 { return -float64(score) }

// beatAim: beat target (a tie counts half).
func beatAim(target int) aim {
	return func(score int) float64 {
		switch {
		case score < target:
			return 1
		case score == target:
			return 0.5
		}
		return 0
	}
}

// plan holds V for every open set, and for each the better number of dice.
type plan struct {
	v   [all + 1]float64
	one [all + 1]bool // throw one die
}

// after is C(a, t): the best value after a throw of t, and the set to shut (0: nothing fits).
func (p *plan) after(a, t int, f aim) (float64, int) {
	best, shut := f(sumOf(a)), 0
	for i, s := range fits(a, t) {
		if v := p.v[a&^s]; i == 0 || v > best {
			best, shut = v, s
		}
	}
	return best, shut
}

func makePlan(f aim) *plan {
	p := &plan{}
	p.v[0] = f(0)
	for a := 1; a <= all; a++ {
		two := 0.0
		for t := 2; t <= 12; t++ {
			v, _ := p.after(a, t, f)
			two += pTwo[t] * v
		}
		p.v[a] = two
		if oneAllowed(a) {
			one := 0.0
			for t := 1; t <= 6; t++ {
				v, _ := p.after(a, t, f)
				one += pOne[t] * v
			}
			if one > two {
				p.v[a], p.one[a] = one, true
			}
		}
	}
	return p
}

var (
	plansMu sync.Mutex
	plans   = map[int]*plan{} // by target, 0 for the low aim
)

// planFor is the level-3 plan for a target (0: no score to beat yet). Each plan is 512 sets: fast.
func planFor(target int) *plan {
	plansMu.Lock()
	defer plansMu.Unlock()
	if p, ok := plans[target]; ok {
		return p
	}
	f := lowAim
	if target > 0 {
		f = beatAim(target)
	}
	p := makePlan(f)
	plans[target] = p
	return p
}

// throwOne tells whether the tablet throws one die with open tiles a.
func throwOne(level, a, target int) bool {
	if !oneAllowed(a) {
		return false
	}
	if level < 3 {
		return false
	}
	return planFor(target).one[a]
}

// shutSet chooses the tiles to shut after a throw of t with open tiles a; 0 when nothing fits.
func shutSet(level, a, t, target int) int {
	fs := fits(a, t)
	if len(fs) == 0 {
		return 0
	}
	if level == 3 {
		_, s := planFor(target).after(a, t, lowOr(target))
		return s
	}
	best := fs[0]
	for _, s := range fs[1:] {
		n, bn := bits.OnesCount(uint(s)), bits.OnesCount(uint(best))
		hi, bhi := bits.Len(uint(s)), bits.Len(uint(best))
		if level == 2 && (n < bn || n == bn && hi < bhi) || level == 1 && (n > bn || n == bn && hi < bhi) {
			best = s
		}
	}
	return best
}

func lowOr(target int) aim {
	if target > 0 {
		return beatAim(target)
	}
	return lowAim
}
