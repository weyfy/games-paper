package codebreaker

import (
	"context"
	"math/rand/v2"
)

// row is one try with its answer, as the breaker knows it.
type row struct {
	Guess string
	Exact int
	Near  int
}

// all is every code, 6^4 = 1296 of them, in order.
var all = func() []string {
	out := make([]string, 0, 1296)
	for i := 0; i < 1296; i++ {
		b := make([]byte, pegs)
		for j, n := pegs-1, i; j >= 0; j, n = j-1, n/colours {
			b[j] = byte('A' + n%colours)
		}
		out = append(out, string(b))
	}
	return out
}()

// fits: the code gives every known try the answer it got.
func fits(code string, known []row) bool {
	for _, k := range known {
		if e, n := answer(code, k.Guess); e != k.Exact || n != k.Near {
			return false
		}
	}
	return true
}

// solve chooses the tablet's next try. Level 1 heeds only the last answer, level 2 every answer, level 3
// also chooses the try that leaves the fewest codes in the worst case. "" when ctx ends.
func solve(ctx context.Context, level int, known []row, rnd *rand.Rand) string {
	tried := map[string]bool{}
	for _, k := range known {
		tried[k.Guess] = true
	}
	heed := known
	if level == 1 && len(known) > 1 {
		heed = known[len(known)-1:]
	}
	var left []string
	for _, c := range all {
		if !tried[c] && fits(c, heed) {
			left = append(left, c)
		}
	}
	if len(left) == 0 { // cannot happen with true answers; try anything new
		for _, c := range all {
			if !tried[c] {
				left = append(left, c)
			}
		}
	}
	if level < 3 || len(left) <= 2 {
		return left[rnd.IntN(len(left))]
	}
	if len(known) == 0 {
		return "AABB" // the known best first try
	}
	// Level 3: the worst case over the answers, smallest first; a code that may be right wins a tie.
	ok := map[string]bool{}
	for _, c := range left {
		ok[c] = true
	}
	best, worst := "", len(left)+1
	for i, g := range all {
		if i%64 == 0 && ctx.Err() != nil {
			return ""
		}
		if tried[g] {
			continue
		}
		var parts [25]int
		w := 0
		for _, c := range left {
			e, n := answer(c, g)
			p := e*5 + n
			parts[p]++
			if parts[p] > w {
				w = parts[p]
			}
			if w > worst {
				break // worse than the best so far
			}
		}
		if w < worst || (w == worst && ok[g] && !ok[best]) {
			best, worst = g, w
		}
	}
	return best
}
