package crosstiles

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// The bonus pattern comes from a seeded draw (makePattern), not from a hand drawing. tables.go holds the pattern
// of the seed in patternSeed; tables_test.go holds that the draw with that seed gives that table, and
// patternRules holds that the table keeps the rules. docs/crosstiles-design.md tells how the seed was chosen.
//
// The rules of a pattern:
//   - 36 bonus squares: 20 letter2, 8 word2, 8 plus5; the centre stays plain.
//   - A pinwheel: a quarter turn about the centre maps the pattern onto itself, and no mirror does.
//   - No bonus square on the centre, on the two long diagonals (the corners lie on them), or where the middle row
//     or the middle column meets the edge.
//   - No two bonus squares share an edge.

// patternKinds: the kinds the draw places, one orbit of four squares at a time, in this order.
var patternKinds = []int{word2, word2, plus5, plus5, letter2, letter2, letter2, letter2, letter2}

// patternTries: the draws one seed gets before it gives up.
const patternTries = 200

// turn is the square a quarter turn about the centre takes sq to.
func turn(sq int) int { r, c := sq/13, sq%13; return c*13 + 12 - r }

// barredSpot reports whether a bonus square may not lie on sq.
func barredSpot(sq int) bool {
	r, c := sq/13, sq%13
	return r == c || r+c == 12 || (r == 6 && (c == 0 || c == 12)) || (c == 6 && (r == 0 || r == 12))
}

// orbits lists the orbits of four squares under the quarter turn that hold no barred square, each as its four
// squares, in the order of their first square.
func orbits() [][4]int {
	var out [][4]int
	seen := [N]bool{}
	for sq := 0; sq < N; sq++ {
		if seen[sq] || sq == centre {
			continue
		}
		var o [4]int
		ok := true
		for i, q := 0, sq; i < 4; i, q = i+1, turn(q) {
			o[i] = q
			seen[q] = true
			ok = ok && !barredSpot(q)
		}
		if ok {
			out = append(out, o)
		}
	}
	return out
}

// touches reports whether a and b share an edge.
func touches(a, b int) bool {
	ra, ca, rb, cb := a/13, a%13, b/13, b%13
	return (ra == rb && (ca-cb == 1 || cb-ca == 1)) || (ca == cb && (ra-rb == 1 || rb-ra == 1))
}

// makePattern draws the pattern of a seed: the source is math/rand/v2's PCG with the seed and 0. Each try shuffles
// the orbits and goes through them, placing the next kind of patternKinds on an orbit that touches no square
// placed before; a try that places all kinds and passes patternRules is the pattern. ok is false when no try of
// the seed does.
func makePattern(seed uint64) (sq [N]int, ok bool) {
	rnd := rand.New(rand.NewPCG(seed, 0))
	os := orbits()
	for try := 0; try < patternTries; try++ {
		rnd.Shuffle(len(os), func(i, j int) { os[i], os[j] = os[j], os[i] })
		var b [N]int
		next := 0
		for _, o := range os {
			if next == len(patternKinds) {
				break
			}
			free := true
			for _, q := range o {
				for p := 0; p < N; p++ {
					if b[p] != plain && touches(p, q) {
						free = false
					}
				}
			}
			for i := range o {
				for j := range o {
					free = free && !touches(o[i], o[j])
				}
			}
			if !free {
				continue
			}
			for _, q := range o {
				b[q] = patternKinds[next]
			}
			next++
		}
		if next == len(patternKinds) && patternRules(b) == nil {
			return b, true
		}
	}
	return [N]int{}, false
}

// mirrors gives the pattern under each of the four mirrors of the square board.
func mirrors(b [N]int) [4][N]int {
	var m [4][N]int
	for sq := 0; sq < N; sq++ {
		r, c := sq/13, sq%13
		m[0][r*13+12-c] = b[sq]      // left to right
		m[1][(12-r)*13+c] = b[sq]    // top to bottom
		m[2][c*13+r] = b[sq]         // the falling diagonal
		m[3][(12-c)*13+12-r] = b[sq] // the rising diagonal
	}
	return m
}

// patternRules gives the first rule a pattern breaks, or nil.
func patternRules(b [N]int) error {
	count := map[int]int{}
	for sq, k := range b {
		if k < plain || k > plus5 {
			return fmt.Errorf("square %d: kind %d", sq, k)
		}
		count[k]++
		if k != plain && barredSpot(sq) {
			return fmt.Errorf("square %d: a bonus on a barred square", sq)
		}
		if b[turn(sq)] != k {
			return errors.New("a quarter turn changes the pattern")
		}
		if k != plain {
			for p := 0; p < N; p++ {
				if p != sq && b[p] != plain && touches(p, sq) {
					return fmt.Errorf("squares %d and %d share an edge", sq, p)
				}
			}
		}
	}
	for _, m := range mirrors(b) {
		if m == b {
			return errors.New("a mirror maps the pattern onto itself")
		}
	}
	if count[letter2] != 20 || count[word2] != 8 || count[plus5] != 8 || b[centre] != plain {
		return fmt.Errorf("counts %v", count)
	}
	return nil
}
