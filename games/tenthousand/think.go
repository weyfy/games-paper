package tenthousand

import (
	"math/bits"
	"sync"
)

// The tablet player.
//
// Level 3 plays the exact stop rule that gives the most points per turn on average. Its table W(k, n) is the
// value of a turn with k points not yet written and n dice to throw, when the player then plays on as well as
// can be: W(k, n) = max(k, R(k, n)) for k > 0, W(0, 6) = R(0, 6), and
//
//	R(k, n) = sum over the throws t of n dice: P(t) * max over the keeps of t: W(k + points, dice left),
//
// with 0 for a throw that scores nothing and six dice again when all dice scored. Points only grow inside a turn,
// so the table fills from the top k down (backward induction): every W(k, n) is exact once the larger k are.
// Above kCap the tablet stops; the tests check that stopping is right there (R(kCap, n) < kCap for every n).
// The throws are counted as multisets (462 for six dice) with their chances; each throw lists every keep that
// scores as its points and the dice it uses (equal pairs once).
//
// In the last round (someone reached the goal) points on average no longer count: the tablet needs a score
// above the leader's. Then it plays the exact rule for the chance to pass the leader, with the same induction:
// Q(k, n) = 1 once k reaches the points it needs, else max(0 for stopping, the chance of throwing on).
//
// Level 2 keeps the dice by a fixed rule of thumb (points plus 60 for each die left) and stops by a table of
// thresholds by dice left. Level 1 keeps every scoring die and stops at 250 points. In the last round both
// throw on until they pass the leader. A child that keeps dice at random and stops when it likes wins some
// games against level 1 (the tests measure it).

const (
	step = 50    // every score is a multiple of 50
	kCap = 30000 // the tablet stops above this turn total
)

type outcome struct {
	p     float64
	keeps [][2]int // every keep that scores: points, dice kept (each pair once)
}

// keepsOf lists the distinct (points, dice) pairs of the scoring keeps of a throw.
func keepsOf(c Counts) [][2]int {
	seen := map[[2]int]bool{}
	var out [][2]int
	var walk func(f int, k Counts)
	walk = func(f int, k Counts) {
		if f > 6 {
			if s := Score(k); s > 0 && !seen[[2]int{s, k.n()}] {
				seen[[2]int{s, k.n()}] = true
				out = append(out, [2]int{s, k.n()})
			}
			return
		}
		for x := 0; x <= c[f]; x++ {
			k[f] = x
			walk(f+1, k)
		}
	}
	walk(1, Counts{})
	return out
}

var (
	outcomes [7][]outcome // per number of dice: every throw as a multiset
	planOnce sync.Once
	plan     [][7]float64 // plan[k/step][n] = W(k, n)
)

func init() {
	fact := [7]float64{1, 1, 2, 6, 24, 120, 720}
	for n := 1; n <= 6; n++ {
		var walk func(f, left int, c Counts)
		walk = func(f, left int, c Counts) {
			if f == 6 {
				c[6] = left
				p := fact[n]
				for g := 1; g <= 6; g++ {
					p /= fact[c[g]]
				}
				for i := 0; i < n; i++ {
					p /= 6
				}
				outcomes[n] = append(outcomes[n], outcome{p: p, keeps: keepsOf(c)})
				return
			}
			for x := 0; x <= left; x++ {
				c[f] = x
				walk(f+1, left-x, c)
			}
		}
		walk(1, n, Counts{})
	}
}

// diceLeft after keeping m of n dice: all six again when every die scored.
func diceLeft(n, m int) int {
	if n == m {
		return 6
	}
	return n - m
}

// fill computes a table of the values of throwing on, from the top down. stop(k) is the value of stopping
// with k points (and of every k at or above top).
func fill(top int, stop func(k int) float64, canStop func(k int) bool) [][7]float64 {
	w := make([][7]float64, top/step+1)
	val := func(k, n int) float64 {
		if k >= top {
			return stop(k)
		}
		return w[k/step][n]
	}
	for i := len(w) - 1; i >= 0; i-- {
		k := i * step
		for n := 1; n <= 6; n++ {
			if k >= top {
				w[i][n] = stop(k)
				continue
			}
			r := 0.0
			for _, o := range outcomes[n] {
				best := 0.0
				for _, kp := range o.keeps {
					best = max(best, val(k+kp[0], diceLeft(n, kp[1])))
				}
				r += o.p * best
			}
			if canStop(k) {
				r = max(r, stop(k))
			}
			w[i][n] = r
		}
	}
	return w
}

func expectPlan() [][7]float64 {
	planOnce.Do(func() {
		plan = fill(kCap, func(k int) float64 { return float64(k) }, func(k int) bool { return k > 0 })
	})
	return plan
}

// throwOn is the value of throwing n dice with k points: R(k, n) of the table w (whose entries are W).
func throwOn(w [][7]float64, top int, stop func(int) float64, k, n int) float64 {
	r := 0.0
	for _, o := range outcomes[n] {
		best := 0.0
		for _, kp := range o.keeps {
			kk := k + kp[0]
			v := stop(kk)
			if kk < top {
				v = w[kk/step][diceLeft(n, kp[1])]
			}
			best = max(best, v)
		}
		r += o.p * best
	}
	return r
}

// situation is what the tablet knows when it decides.
type situation struct {
	level int
	total int   // the turn's points so far
	n     int   // dice to throw next (for the stop choice) or dice thrown (for the keep)
	throw []int // the throw to keep from
	need  int   // in the last round: the turn points that pass the leader; 0 before the last round
}

// lastPlan is the table of the chance to reach need points in this turn.
func lastPlan(need int) ([][7]float64, func(int) float64) {
	stop := func(k int) float64 {
		if k >= need {
			return 1
		}
		return 0
	}
	return fill(need, stop, func(k int) bool { return k >= need }), stop
}

// stopNow tells whether the tablet stops (with s.total > 0 and s.n dice to throw).
func stopNow(s situation) bool {
	if s.need > 0 {
		return s.total >= s.need
	}
	switch s.level {
	case 1:
		return s.total >= 250
	case 2:
		limit := map[int]int{1: 300, 2: 300, 3: 400, 4: 1000, 5: 2000, 6: 1 << 30}[s.n]
		return s.total >= limit
	}
	if s.total >= kCap {
		return true
	}
	w := expectPlan()
	return float64(s.total) >= throwOn(w, kCap, func(k int) float64 { return float64(k) }, s.total, s.n)
}

// keepMask chooses the dice to set aside from s.throw, as a bit mask; the throw scores.
func keepMask(s situation) int {
	tk := takes(s.throw)
	n := len(s.throw)
	best, bestV := 0, -1e18
	var value func(m int) float64
	switch {
	case s.level == 1:
		value = func(m int) float64 { return float64(tk[m])*16 + float64(bits.OnesCount(uint(m))) }
	case s.level == 2:
		value = func(m int) float64 {
			left := diceLeft(n, bits.OnesCount(uint(m)))
			return float64(tk[m] + 60*left)
		}
	case s.need > 0:
		w, _ := lastPlan(s.need)
		value = func(m int) float64 {
			k := s.total + tk[m]
			if k >= s.need {
				return 1
			}
			return w[k/step][diceLeft(n, bits.OnesCount(uint(m)))]
		}
	default:
		w := expectPlan()
		value = func(m int) float64 {
			k := s.total + tk[m]
			if k >= kCap {
				return float64(k)
			}
			return w[k/step][diceLeft(n, bits.OnesCount(uint(m)))]
		}
	}
	for m := 1; m < len(tk); m++ {
		if tk[m] <= 0 {
			continue
		}
		if v := value(m); v > bestV {
			best, bestV = m, v
		}
	}
	return best
}
