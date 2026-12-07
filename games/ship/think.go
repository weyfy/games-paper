package ship

import "sync"

// The tablet player. Its only choice: with ship, captain and crew aboard and a throw left, keep the cargo or
// throw both cargo dice again.
//
// Level 3 plays exactly best for a stated aim. The first seat of a round aims at the most cargo on average; a
// later seat aims at the most chance to beat the best cargo of the round so far (a tie counts half). For an aim
// f(cargo), with r throws left:
//
//	D(c, r) = max(f(c), sum over the 36 throws of two dice: D(their sum, r - 1)), D(c, 0) = f(c)
//	V(k, r) = sum over the throws of 5 - k dice: P * (V(k', r - 1), or D(cargo, r - 1) once all three are aboard)
//
// where k is ship, captain and crew aboard (0 to 2) and V(k, 0) = f(0). r only falls, so the tables fill from
// r = 0 up (backward induction) and are exact; the tests check them against a brute force that walks every
// throw of every die in order.
//
// Level 2 throws the cargo again while it is below 6 (a little below the average of two dice, 7). Level 1
// keeps the first cargo.

// aboard applies a throw to k (ship, captain, crew aboard): a 6 for the ship, then a 5, then a 4, several in one
// throw. It gives the new k and, when all three are aboard, the cargo of the dice left.
func aboard(k int, d []int) (int, int) {
	var c [7]int
	for _, x := range d {
		c[x]++
	}
	for _, f := range []int{6, 5, 4} {
		if k == 6-f && c[f] > 0 {
			c[f]--
			k++
		}
	}
	cargo := 0
	if k == 3 {
		for f := 1; f <= 6; f++ {
			cargo += f * c[f]
		}
	}
	return k, cargo
}

type throwOf struct {
	p float64
	d []int
}

// throws lists the throws of n dice as multisets with their chances.
var throws [6][]throwOf

func init() {
	fact := []float64{1, 1, 2, 6, 24, 120}
	for n := 1; n <= 5; n++ {
		var walk func(f, left int, d []int, c [7]int)
		walk = func(f, left int, d []int, c [7]int) {
			if f == 6 {
				for range left {
					d = append(d, 6)
				}
				c[6] = left
				p := fact[n]
				for g := 1; g <= 6; g++ {
					p /= fact[c[g]]
				}
				for range n {
					p /= 6
				}
				throws[n] = append(throws[n], throwOf{p: p, d: append([]int(nil), d...)})
				return
			}
			for x := 0; x <= left; x++ {
				c[f] = x
				dd := d
				for range x {
					dd = append(dd, f)
				}
				walk(f+1, left-x, dd, c)
			}
		}
		walk(1, n, nil, [7]int{})
	}
}

// aim is a value to make as large as possible from the turn's cargo.
type aim func(cargo int) float64

func mostAim(c int) float64 { return float64(c) }

func beatAim(best int) aim {
	return func(c int) float64 {
		switch {
		case c > best:
			return 1
		case c == best:
			return 0.5
		}
		return 0
	}
}

// plan holds D and V for throws left 0..3.
type plan struct {
	d [13][4]float64 // cargo 0..12 (2..12 occur, 0 for none)
	v [3][4]float64
}

func makePlan(f aim) *plan {
	p := &plan{}
	for r := 0; r <= 3; r++ {
		for c := 0; c <= 12; c++ {
			p.d[c][r] = f(c)
			if r > 0 {
				again := 0.0
				for _, t := range throws[2] {
					again += t.p * p.d[t.d[0]+t.d[1]][r-1]
				}
				p.d[c][r] = max(f(c), again)
			}
		}
		for k := 0; k < 3; k++ {
			if r == 0 {
				p.v[k][r] = f(0)
				continue
			}
			v := 0.0
			for _, t := range throws[5-k] {
				kk, cargo := aboard(k, t.d)
				if kk == 3 {
					v += t.p * p.d[cargo][r-1]
				} else {
					v += t.p * p.v[kk][r-1]
				}
			}
			p.v[k][r] = v
		}
	}
	return p
}

var (
	plansMu sync.Mutex
	plans   = map[int]*plan{} // by the best cargo to beat, -1 for the most cargo
)

func planFor(best int) *plan {
	plansMu.Lock()
	defer plansMu.Unlock()
	if p, ok := plans[best]; ok {
		return p
	}
	f := mostAim
	if best >= 0 {
		f = beatAim(best)
	}
	p := makePlan(f)
	plans[best] = p
	return p
}

// again tells whether the tablet throws the cargo again: cargo c, r throws left (r > 0), best the cargo to beat
// (-1: none yet).
func again(level, c, r, best int) bool {
	switch level {
	case 1:
		return false
	case 2:
		return c < 6
	}
	p := planFor(best)
	f := mostAim
	if best >= 0 {
		f = beatAim(best)
	}
	return p.d[c][r] > f(c)
}
