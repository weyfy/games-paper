package pipes

import (
	"errors"
	"math/bits"
	"math/rand/v2"
)

// The generator: a random net that joins every cell without a loop (a spanning tree), each piece turned at random.
// When the solver leaves pieces open, it moves one join of the net beside an open piece (one join out, another in
// that joins the two parts again) and tries once more. It keeps the first net the solver fixes with a score in the
// level's band (pipes.go).

// tree makes a random spanning tree of the n x n grid (random joins, kept when they join two parts): its masks.
func tree(rnd *rand.Rand, n int) []int {
	type join struct{ i, d int }
	var all []join
	for i := 0; i < n*n; i++ {
		if i%n < n-1 {
			all = append(all, join{i, 1})
		}
		if i/n < n-1 {
			all = append(all, join{i, 2})
		}
	}
	rnd.Shuffle(len(all), func(a, b int) { all[a], all[b] = all[b], all[a] })
	parent := make([]int, n*n)
	for i := range parent {
		parent[i] = i
	}
	find := func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	masks := make([]int, n*n)
	for _, e := range all {
		j := nb(n, e.i, e.d)
		a, b := find(e.i), find(j)
		if a == b {
			continue
		}
		parent[a] = b
		masks[e.i] |= 1 << e.d
		masks[j] |= 1 << opp(e.d)
	}
	return masks
}

// path gives the cells of the net from a to b, both included.
func path(n int, masks []int, a, b int) []int {
	from := make([]int, n*n)
	for i := range from {
		from[i] = -1
	}
	from[a] = a
	queue := []int{a}
	for k := 0; k < len(queue); k++ {
		i := queue[k]
		for d := 0; d < 4; d++ {
			j := nb(n, i, d)
			if j >= 0 && from[j] < 0 && masks[i]&(1<<d) != 0 {
				from[j] = i
				queue = append(queue, j)
			}
		}
	}
	out := []int{b}
	for b != a {
		b = from[b]
		out = append(out, b)
	}
	return out
}

// side gives the side of i that faces its neighbour j.
func sideTo(n, i, j int) int {
	for d := 0; d < 4; d++ {
		if nb(n, i, d) == j {
			return d
		}
	}
	return -1
}

// move adds a join at open cell u to a neighbour it is not joined to, and takes another join of the loop that makes
// away. False when u has no such neighbour.
func move(rnd *rand.Rand, n int, masks []int, u int) bool {
	var ds []int
	for d := 0; d < 4; d++ {
		if j := nb(n, u, d); j >= 0 && masks[u]&(1<<d) == 0 {
			ds = append(ds, d)
		}
	}
	if len(ds) == 0 {
		return false
	}
	d := ds[rnd.IntN(len(ds))]
	v := nb(n, u, d)
	loop := path(n, masks, u, v) // v ... u
	k := rnd.IntN(len(loop) - 1)
	a, b := loop[k], loop[k+1]
	sa := sideTo(n, a, b)
	masks[a] &^= 1 << sa
	masks[b] &^= 1 << opp(sa)
	masks[u] |= 1 << d
	masks[v] |= 1 << opp(d)
	return true
}

// open: the cells the solver could not fix.
func open(n int, shapes []int) []int {
	s := newSolver(n, shapes)
	s.solve()
	var out []int
	for i, c := range s.cand {
		if bits.OnesCount16(c) != 1 {
			out = append(out, i)
		}
	}
	return out
}

// maxTries bounds the drafts a puzzle maker tries before it gives up. Over 2,000 seeds per kind and level the
// most any seed needed was 185 (size 5, hard; the draft or the scramble, whichever needs more); the bound stays more than 20 times above it (TRIES_MEASURE=1 in
// tries_test.go measures again). Tests set it lower.
var maxTries = 10_000

// errNoPuzzle: the maker reached maxTries. The page shows it, and New starts a fresh try.
var errNoPuzzle = errors.New("could not make a puzzle, try again")

// Generate gives the answer's masks of a puzzle of the level: a net the solver fixes with a score in the level's
// band.
func Generate(rnd *rand.Rand, n int, level string) ([]int, error) {
	m, _, err := generate(rnd, n, level)
	return m, err
}

// generate also says how many nets it drafted.
func generate(rnd *rand.Rand, n int, level string) ([]int, int, error) {
	lv := band(n, level)
	for tries := 1; tries <= maxTries; tries++ {
		masks := tree(rnd, n)
		for try := 0; try < 4*n*n; try++ {
			_, _, score, ok := Solve(n, masks)
			if ok {
				if score >= lv[0] && score <= lv[1] {
					return masks, tries, nil
				}
				break
			}
			left := open(n, masks)
			if len(left) == 0 {
				break
			}
			move(rnd, n, masks, left[rnd.IntN(len(left))])
		}
	}
	return nil, maxTries, errNoPuzzle
}

// scramble turns each piece at random; never all of them the right way. It also says how many tries it took.
func scramble(rnd *rand.Rand, sol []int) ([]int, int, error) {
	for tries := 1; tries <= maxTries; tries++ {
		out := make([]int, len(sol))
		same := true
		for i, m := range sol {
			for k := rnd.IntN(4); k > 0; k-- {
				m = turn(m)
			}
			out[i] = m
			same = same && m == sol[i]
		}
		if !same {
			return out, tries, nil
		}
	}
	return nil, maxTries, errNoPuzzle
}
