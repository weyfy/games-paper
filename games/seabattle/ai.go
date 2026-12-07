package seabattle

import (
	"context"
	"math/rand/v2"
)

// Aim picks the next shot from what the shooter knows (codes unknown, miss, hit, sunk, water) and the lengths
// of the ships still afloat. It returns -1 when no cell is left or ctx ends.
//   - Level 1: random cells; after a hit, half the time a cell beside it.
//   - Level 2: hunt on a checker pattern as wide as the smallest ship left; after a hit, follow the line.
//   - Level 3: count every way the ships still afloat can lie, and shoot where most of them cross.
//
// Levels 2 and 3 use the no-touch rule: the corner cells of a hit hold no ship.
func Aim(ctx context.Context, know [Cells]int8, left []int, level int, rnd *rand.Rand) int {
	if level >= 2 {
		for n := range Cells {
			if know[n] == hit {
				r, c := n/N, n%N
				for _, d := range [4][2]int{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
					rr, cc := r+d[0], c+d[1]
					if rr >= 0 && rr < N && cc >= 0 && cc < N && know[rr*N+cc] == unknown {
						know[rr*N+cc] = water
					}
				}
			}
		}
	}
	var open []int
	for n := range Cells {
		if know[n] == unknown {
			open = append(open, n)
		}
	}
	if len(open) == 0 || ctx.Err() != nil {
		return -1
	}
	pick := func(c []int) int {
		if len(c) == 0 {
			return open[rnd.IntN(len(open))]
		}
		return c[rnd.IntN(len(c))]
	}
	switch level {
	case 1:
		if rnd.IntN(2) == 0 {
			return pick(nil)
		}
		return pick(besideHits(know))
	case 2:
		if line := lineEnds(know); len(line) > 0 {
			return pick(line)
		}
		if c := besideHits(know); len(c) > 0 {
			return pick(c)
		}
		m := N
		for _, l := range left {
			m = min(m, l)
		}
		var hunt []int
		for _, n := range open {
			if m < 2 || (n/N+n%N)%m == 0 {
				hunt = append(hunt, n)
			}
		}
		return pick(hunt)
	default:
		return pick(densest(ctx, know, left))
	}
}

// besideHits: unknown cells straight beside a hit.
func besideHits(know [Cells]int8) []int {
	var out []int
	seen := [Cells]bool{}
	for n := range Cells {
		if know[n] != hit {
			continue
		}
		for _, m := range sides(n) {
			if know[m] == unknown && !seen[m] {
				seen[m] = true
				out = append(out, m)
			}
		}
	}
	return out
}

func sides(n int) []int {
	r, c := n/N, n%N
	var out []int
	if r > 0 {
		out = append(out, n-N)
	}
	if r < N-1 {
		out = append(out, n+N)
	}
	if c > 0 {
		out = append(out, n-1)
	}
	if c < N-1 {
		out = append(out, n+1)
	}
	return out
}

// lineEnds: where two or more hits lie in a line, the unknown cells at both ends of the line.
func lineEnds(know [Cells]int8) []int {
	var out []int
	for n := range Cells {
		if know[n] != hit {
			continue
		}
		r, c := n/N, n%N
		// across: n starts a run when the cell to its left is no hit
		if c+1 < N && know[n+1] == hit && (c == 0 || know[n-1] != hit) {
			e := c
			for e+1 < N && know[r*N+e+1] == hit {
				e++
			}
			if c > 0 && know[n-1] == unknown {
				out = append(out, n-1)
			}
			if e+1 < N && know[r*N+e+1] == unknown {
				out = append(out, r*N+e+1)
			}
		}
		if r+1 < N && know[n+N] == hit && (r == 0 || know[n-N] != hit) {
			e := r
			for e+1 < N && know[(e+1)*N+c] == hit {
				e++
			}
			if r > 0 && know[n-N] == unknown {
				out = append(out, n-N)
			}
			if e+1 < N && know[(e+1)*N+c] == unknown {
				out = append(out, (e+1)*N+c)
			}
		}
	}
	return out
}

// densest counts, for each unknown cell, the ways a ship still afloat can cover it. While a hit is not sunk,
// only ways through a hit count. A way may not touch a hit it does not cover (ships never touch).
// It returns the cells with the highest count.
func densest(ctx context.Context, know [Cells]int8, left []int) []int {
	var score [Cells]int
	anyHit := false
	for n := range Cells {
		anyHit = anyHit || know[n] == hit
	}
	for k, l := range left {
		if k > 0 && l == left[k-1] {
			continue // the same length counts once; the order of ships does not matter
		}
		if ctx.Err() != nil {
			return nil
		}
		for at := range Cells {
			for dir := 0; dir < 2; dir++ {
				if l == 1 && dir == 1 {
					continue
				}
				cells := cellsOf(at, dir, l)
				if cells == nil {
					continue
				}
				ok, h := true, 0
				in := map[int]bool{}
				for _, n := range cells {
					in[n] = true
					switch know[n] {
					case hit:
						h++
					case unknown:
					default:
						ok = false
					}
				}
				if !ok || (anyHit && h == 0) {
					continue
				}
				for _, n := range cells {
					around(n, func(m int) {
						if know[m] == hit && !in[m] {
							ok = false
						}
					})
				}
				if !ok {
					continue
				}
				w := 1
				if h > 0 {
					w = 1 + 4*h*h
				}
				for _, n := range cells {
					if know[n] == unknown {
						score[n] += w
					}
				}
			}
		}
	}
	best, out := 0, []int(nil)
	for n := range Cells {
		switch {
		case score[n] > best:
			best, out = score[n], []int{n}
		case score[n] == best && best > 0:
			out = append(out, n)
		}
	}
	return out
}
