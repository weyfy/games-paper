package yacht

import (
	"context"
	"math/rand/v2"
)

// The tablet's play. Dice are counted as a multiset: n[v] dice show v (index 1..6). There are 252 sets of
// five dice. Level 3 looks over all its remaining rolls of the turn (an exact expectation over every keep and
// every roll). Level 2 keeps the number it has most of and writes the row of best worth. Level 1 keeps the same
// way, writes the row with the most points, and at times a careless row.
// Measured alone over 400 games with the bonus: level 1 about 104, level 2 about 135, level 3 about 165 points.

type counts [7]int

func (n counts) key() int {
	k := 0
	for v := 1; v <= 6; v++ {
		k = k*6 + n[v]
	}
	return k
}

func (n counts) size() int { return n[1] + n[2] + n[3] + n[4] + n[5] + n[6] }

func (n counts) dice() [Dice]int {
	var d [Dice]int
	i := 0
	for v := 1; v <= 6; v++ {
		for k := 0; k < n[v] && i < Dice; k++ {
			d[i] = v
			i++
		}
	}
	return d
}

type outcome struct {
	n counts
	p float64
}

var (
	fives    []counts            // every set of five dice
	fiveIdx  = map[int]int{}     // key -> index in fives
	outcomes [Dice + 1][]outcome // the sets k rolled dice can show, with their chance
)

func init() {
	var gen func(v, left int, n counts, out *[]counts)
	gen = func(v, left int, n counts, out *[]counts) {
		if v == 6 {
			n[6] = left
			*out = append(*out, n)
			return
		}
		for k := 0; k <= left; k++ {
			n[v] = k
			gen(v+1, left-k, n, out)
		}
	}
	for k := 0; k <= Dice; k++ {
		var sets []counts
		gen(1, k, counts{}, &sets)
		total := 1.0
		for i := 0; i < k; i++ {
			total *= 6
		}
		for _, s := range sets {
			// The number of ordered rolls that give this set: k! / prod(n[v]!).
			ways := fact(k)
			for v := 1; v <= 6; v++ {
				ways /= fact(s[v])
			}
			outcomes[k] = append(outcomes[k], outcome{s, ways / total})
		}
		if k == Dice {
			fives = sets
		}
	}
	for i, s := range fives {
		fiveIdx[s.key()] = i
	}
}

func fact(n int) float64 {
	f := 1.0
	for i := 2; i <= n; i++ {
		f *= float64(i)
	}
	return f
}

func countsOf(d [Dice]int) counts {
	var n counts
	for _, x := range d {
		n[x]++
	}
	return n
}

// par is about what a row brings on average in a good game; writing below it costs.
var par = [Rows]float64{2, 5, 8.5, 12, 15.5, 19, 14, 9, 13, 11, 22, 12}

// worth rates writing dice d into row r for a sheet: the points, the help towards the bonus, less the par
// of the row (a row filled with little loses its later chance).
func worth(d [Dice]int, r int, sheet [Rows]int, bonus bool) float64 {
	pts := float64(Score(d, r))
	w := pts - par[r]
	if bonus && r < 6 {
		up := 0
		for i := 0; i < 6; i++ {
			if sheet[i] != Open {
				up += sheet[i]
			}
		}
		if up < BonusAt {
			// Three of a number keeps the bonus in reach; more brings it closer.
			w += (pts - 3*float64(r+1)) * 0.6
		}
	}
	return w
}

// best is the open row with the highest worth for dice d.
func best(d [Dice]int, sheet [Rows]int, bonus bool) (int, float64) {
	row, w := -1, 0.0
	for r := 0; r < Rows; r++ {
		if sheet[r] != Open {
			continue
		}
		if x := worth(d, r, sheet, bonus); row < 0 || x > w {
			row, w = r, x
		}
	}
	return row, w
}

// keeps lists the sub-sets of n: what a player can keep.
func keeps(n counts) []counts {
	out := []counts{{}}
	for v := 1; v <= 6; v++ {
		var next []counts
		for _, k := range out {
			for c := 0; c <= n[v]; c++ {
				k2 := k
				k2[v] = c
				next = append(next, k2)
			}
		}
		out = next
	}
	return out
}

// values gives, for every set of five dice, the expected worth with `left` rolls still to come.
func values(ctx context.Context, sheet [Rows]int, bonus bool, left int) ([]float64, bool) {
	v := make([]float64, len(fives))
	for i, s := range fives {
		_, v[i] = best(s.dice(), sheet, bonus)
	}
	for l := 0; l < left; l++ {
		if ctx.Err() != nil {
			return nil, false
		}
		next := make([]float64, len(fives))
		for i, s := range fives {
			bestEV := v[i]
			for _, k := range keeps(s) {
				if ev := expect(k, v); ev > bestEV {
					bestEV = ev
				}
			}
			next[i] = bestEV
		}
		v = next
	}
	return v, true
}

// expect is the mean of v over the sets reached by keeping k and rolling the rest.
func expect(k counts, v []float64) float64 {
	ev := 0.0
	for _, o := range outcomes[Dice-k.size()] {
		var s counts
		for x := 1; x <= 6; x++ {
			s[x] = k[x] + o.n[x]
		}
		ev += o.p * v[fiveIdx[s.key()]]
	}
	return ev
}

// decide gives the dice to keep, or the row to write (row >= 0), for the player to move in c.
func decide(ctx context.Context, c core, lv int, bonus bool, rnd *rand.Rand) ([Dice]bool, int) {
	sheet := c.Sheet[c.Turn]
	left := maxRolls - c.Rolls
	n := countsOf(c.Roll)
	if lv <= 2 || left == 0 {
		return plain(c, lv, bonus, rnd)
	}
	v, ok := values(ctx, sheet, bonus, left-1) // left-1: the rolls after the next one
	if !ok {
		return plain(c, 1, bonus, rnd)
	}
	_, stop := best(c.Roll, sheet, bonus)
	bestK, bestEV := n, stop
	for _, k := range keeps(n) {
		if k.size() == Dice {
			continue
		}
		if ev := expect(k, v); ev > bestEV+1e-9 {
			bestK, bestEV = k, ev
		}
	}
	if bestK.size() == Dice {
		row, _ := best(c.Roll, sheet, bonus)
		return [Dice]bool{}, row
	}
	return holdMask(c.Roll, bestK), -1
}

// plain: level 1 keeps the number it has most of (the higher on a tie) and stops on a full straight,
// a full house or five alike; it writes the row with the most points, at times any open row.
func plain(c core, lv int, bonus bool, rnd *rand.Rand) ([Dice]bool, int) {
	sheet := c.Sheet[c.Turn]
	left := maxRolls - c.Rolls
	n := countsOf(c.Roll)
	done := false
	for _, r := range []int{Little, Big, FullHouse, YachtRow} {
		if sheet[r] == Open && Score(c.Roll, r) > 0 {
			done = true
		}
	}
	if left > 0 && !done {
		top := 6
		for v := 6; v >= 1; v-- {
			if n[v] > n[top] {
				top = v
			}
		}
		var k counts
		k[top] = n[top]
		return holdMask(c.Roll, k), -1
	}
	if lv <= 1 && rnd.IntN(100) < 25 {
		var open []int
		for r := 0; r < Rows; r++ {
			if sheet[r] == Open {
				open = append(open, r)
			}
		}
		return [Dice]bool{}, open[rnd.IntN(len(open))]
	}
	row, pts := -1, -1
	for r := 0; r < Rows; r++ {
		if sheet[r] == Open && Score(c.Roll, r) > pts {
			row, pts = r, Score(c.Roll, r)
		}
	}
	if lv > 1 {
		row, _ = best(c.Roll, sheet, bonus)
	}
	return [Dice]bool{}, row
}

// holdMask marks dice of d that make up the set k.
func holdMask(d [Dice]int, k counts) [Dice]bool {
	var m [Dice]bool
	for i, x := range d {
		if k[x] > 0 {
			m[i] = true
			k[x]--
		}
	}
	return m
}
