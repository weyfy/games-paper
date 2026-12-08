package galaxies

import (
	"errors"
	"math/rand/v2"
	"sort"
)

// The generator grows galaxies: it takes a free cell, puts a dot on it, on one of its sides or on one of its
// corners where every cell round the dot is free, and grows the galaxy by a free cell beside it together with that
// cell's mirror, up to a size it drew. Cells left over become galaxies of one cell. It keeps the first set of
// dots the solver fixes with a score in the level's band (galaxies.go).

// draft grows one cover of the board by galaxies: the dots and the owner of each cell.
func draft(rnd *rand.Rand, n int) (*puzzle, []int) {
	owner := make([]int, n*n)
	for i := range owner {
		owner[i] = -1
	}
	p := &puzzle{n: n}
	w := 2*n + 1
	free := func(i int) bool { return i >= 0 && owner[i] < 0 }
	for _, start := range rnd.Perm(n * n) {
		if owner[start] >= 0 {
			continue
		}
		r, c := start/n, start%n
		// The places round the cell: its middle, its sides, its corners.
		var places []int
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				y, x := 2*r+1+dy, 2*c+1+dx
				if y < 1 || y > 2*n-1 || x < 1 || x > 2*n-1 {
					continue
				}
				q := &puzzle{n: n, dots: []int{y*w + x}}
				ok := true
				for _, i := range q.core(0) {
					ok = ok && free(i)
				}
				if ok {
					places = append(places, y*w+x)
				}
			}
		}
		// A dot in the middle of the cell makes a small galaxy more often; it gets one chance in four when the
		// cell has free neighbours.
		pick := places[rnd.IntN(len(places))]
		if mid := (2*r+1)*w + 2*c + 1; pick == mid && len(places) > 1 && rnd.IntN(4) > 0 {
			for pick == mid {
				pick = places[rnd.IntN(len(places))]
			}
		}
		d := len(p.dots)
		p.dots = append(p.dots, pick)
		size := 0
		for _, i := range p.core(d) {
			owner[i] = d
			size++
		}
		target := n + rnd.IntN(n*n/3)
		for size < target {
			var grow []int
			for i := 0; i < n*n; i++ {
				if owner[i] != d {
					continue
				}
				orth(n, i, func(j int) {
					if m := p.mirror(j, d); free(j) && m >= 0 && free(m) {
						grow = append(grow, j)
					}
				})
			}
			if len(grow) == 0 {
				break
			}
			j := grow[rnd.IntN(len(grow))]
			m := p.mirror(j, d)
			owner[j], owner[m] = d, d
			size += 2
			if j == m {
				size--
			}
		}
	}
	// Two galaxies of one cell side by side become one of two cells, with the dot on the side between them.
	size := make([]int, len(p.dots))
	for _, o := range owner {
		size[o]++
	}
	gone := make([]bool, len(p.dots))
	for i := 0; i < n*n; i++ {
		for _, j := range []int{i + 1, i + n} {
			if (j == i+1 && i%n == n-1) || j >= n*n {
				continue
			}
			a, b := owner[i], owner[j]
			if a == b || size[a] != 1 || size[b] != 1 || gone[a] || gone[b] {
				continue
			}
			p.dots[a] = (i/n+j/n+1)*w + i%n + j%n + 1
			owner[j] = a
			size[a], gone[b] = 2, true
		}
	}
	keep := p.dots[:0:0]
	num := make([]int, len(p.dots))
	for d, place := range p.dots {
		if !gone[d] {
			num[d] = len(keep)
			keep = append(keep, place)
		}
	}
	p.dots = keep
	for i := range owner {
		owner[i] = num[owner[i]]
	}
	// The dots in the order of their places; the owners follow.
	order := make([]int, len(p.dots))
	for k := range order {
		order[k] = k
	}
	sort.Slice(order, func(a, b int) bool { return p.dots[order[a]] < p.dots[order[b]] })
	newNum := make([]int, len(order))
	dots := make([]int, len(order))
	for k, d := range order {
		newNum[d] = k
		dots[k] = p.dots[d]
	}
	p.dots = dots
	for i := range owner {
		owner[i] = newNum[owner[i]]
	}
	return p, owner
}

// maxTries bounds the drafts a puzzle maker tries before it gives up. Over 2,000 seeds per kind and level the
// most any seed needed was 22 (size 10, easy); the bound stays more than 20 times above it (TRIES_MEASURE=1 in
// tries_test.go measures again). Tests set it lower.
var maxTries = 1_000

// errNoPuzzle: the maker reached maxTries. The page shows it, and New starts a fresh try.
var errNoPuzzle = errors.New("could not make a puzzle, try again")

// Generate gives a puzzle of the level and its answer: the owner of each cell.
func Generate(rnd *rand.Rand, n int, level string) (*puzzle, []int, error) {
	p, owner, _, err := generate(rnd, n, level)
	return p, owner, err
}

// generate also says how many drafts it tried.
func generate(rnd *rand.Rand, n int, level string) (*puzzle, []int, int, error) {
	lv := band(n, level)
	for tries := 1; tries <= maxTries; tries++ {
		p, _ := draft(rnd, n)
		if len(p.dots) > maxDots {
			continue
		}
		owner, _, score, ok := Solve(p)
		if ok && score >= lv[0] && score <= lv[1] {
			return p, owner, tries, nil
		}
	}
	return nil, nil, maxTries, errNoPuzzle
}
