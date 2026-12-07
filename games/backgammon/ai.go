package backgammon

import (
	"context"
	"math/rand/v2"
)

// The tablet player looks at every legal play of its dice and takes the one whose position scores best for it.
// The score is a plain sum, no search: the race (pips), the other player's checkers on the bar, made points
// (most in the home board and in a row), and the blots it leaves.
//   - Level 1 counts the race, the hits and its blots, and takes a random play one time in four.
//   - Level 2 adds made points (most in the home board) and never plays at random.
//   - Level 3 weighs each blot by the share of the 36 rolls that hit it and by how far back it would go,
//     builds a row of points, keeps an anchor in the other home board, and bears off without waste in a race.

// shots[d] is the number of the 36 rolls that move one checker exactly d steps (d up to 24), counting the
// steps of two dice and the steps of doubles; points in between are not checked.
var shots [25]int

func init() {
	for a := 1; a <= 6; a++ {
		for b := 1; b <= 6; b++ {
			hit := [25]bool{}
			if a == b {
				for k := 1; k <= 4; k++ {
					hit[a*k] = true
				}
			} else {
				hit[a], hit[b], hit[a+b] = true, true, true
			}
			for d, h := range hit {
				if h {
					shots[d]++
				}
			}
		}
	}
}

// Score values the position p after my play, from my side (the other player moves next).
func Score(p Pos, level int) float64 {
	if !p.Contact() {
		return race(p, level)
	}
	s := float64(p.OpPips()-p.Pips()) * 1.0
	s += float64(p.OpBar) * 14
	if level <= 1 {
		for i := 1; i <= 24; i++ {
			if p.Me[i] == 1 {
				s -= 6
			}
		}
		return s
	}
	// Made points: the home board counts most.
	run, bestRun := 0, 0
	for i := 1; i <= 24; i++ {
		if p.Me[i] >= 2 {
			w := 3.0
			if i <= 6 {
				w = 6
			} else if i <= 9 {
				w = 4.5
			}
			if level >= 3 && i >= 19 {
				w = 4 // an anchor in the other home board
			}
			s += w
			run++
			bestRun = max(bestRun, run)
		} else {
			run = 0
		}
	}
	if level == 2 {
		for i := 1; i <= 24; i++ {
			if p.Me[i] == 1 {
				s -= 5
			}
		}
		return s
	}
	s += float64(bestRun*bestRun) * 1.5
	// Blots: the chance to be hit times what it costs (the steps back), the far ones less.
	for i := 1; i <= 24; i++ {
		if p.Me[i] != 1 {
			continue
		}
		n := 0
		// The other player hits from points below i (in my numbering they move up) and from their bar.
		if p.OpBar > 0 && i <= 24 {
			n = max(n, shots[min(24, i)])
		}
		for j := 1; j < i; j++ {
			if p.Op[j] > 0 && i-j <= 24 {
				n = max(n, shots[i-j])
			}
		}
		if n == 0 {
			continue
		}
		cost := float64(25-i) + 8
		s -= float64(n) / 36 * cost
	}
	return s
}

// race values a position without contact: fewer pips, and in the home board no gaps and no checkers piled
// on one point.
func race(p Pos, level int) float64 {
	s := float64(p.OpPips()-p.Pips())*1.0 + float64(p.Me[0])*2
	if level >= 3 {
		for i := 1; i <= 6; i++ {
			if p.Me[i] > 3 {
				s -= float64(p.Me[i]-3) * 0.6
			}
		}
	}
	return s
}

// Choose picks the tablet's play for the dice in left. ctx ends the search early (then the best so far).
func Choose(ctx context.Context, p Pos, left []int8, level int, rnd *rand.Rand) Play {
	plays := p.Plays(left)
	if len(plays) == 1 {
		return plays[0]
	}
	if level <= 1 && rnd.IntN(4) == 0 {
		return plays[rnd.IntN(len(plays))]
	}
	best, bestScore := 0, 0.0
	for i, pl := range plays {
		if i%64 == 0 && ctx.Err() != nil {
			break
		}
		sc := Score(pl.After, level)
		if i == 0 || sc > bestScore {
			best, bestScore = i, sc
		}
	}
	return plays[best]
}
