package liarsdice

import (
	"math/rand/v2"
)

// atLeast[m][k]: the chance that at least k of m hidden dice show one given face.
var atLeast [maxDice + 1][maxDice + 2]float64

func init() {
	for m := 0; m <= maxDice; m++ {
		// exactly[k] for m dice, then the tail sums.
		ex := make([]float64, m+1)
		ex[0] = 1
		for range m {
			for k := m; k >= 0; k-- {
				v := ex[k] * 5 / 6
				if k > 0 {
					v += ex[k-1] / 6
				}
				ex[k] = v
			}
		}
		sum := 0.0
		for k := m; k >= 0; k-- {
			sum += ex[k]
			atLeast[m][k] = sum
		}
	}
}

// chance that k or more of m hidden dice show the face; k <= 0 is sure.
func chance(m, k int) float64 {
	switch {
	case k <= 0:
		return 1
	case k > m:
		return 0
	}
	return atLeast[m][k]
}

// choose is the step of seat s from what s may know: its own dice, the number of the other dice, and the
// bids. It never reads the other dice. It returns a bid, or call true to call the last bid a lie.
//   - Level 1: calls when the bid looks unlikely from its own dice, else makes the smallest raise on a face
//     it picks at random.
//   - Level 2: reads the bid on the table as a half true hint of their cup. It weighs each raise by its chance
//     and makes the likeliest; it calls when a call wins more often than its best raise holds. One bid in
//     five is a bluff: a face it lacks, if the bluff holds one time in five.
//   - Level 3: as level 2, but reads every bid of theirs this round, and trusts them a little more. It bluffs
//     one bid in eight.
func choose(g *state, s, level int, rnd *rand.Rand) (bid, bool) {
	mine := [7]int{}
	for _, d := range g.Dice[s] {
		mine[d]++
	}
	hidden := len(g.Dice[1-s])
	total := len(g.Dice[s]) + hidden
	last := g.last()
	// The other player's bids as a hint of their cup: a player who bids q dice of a face likely holds about
	// q less the share they expect in s's cup. Level 2 reads only the bid on the table, level 3 every bid of
	// theirs this round, and trusts it more.
	claim, trust := [7]int{}, 0.0
	if level >= 2 {
		trust = 0.5
		if level >= 3 {
			trust = 0.6
		}
		for i, b := range g.Bids {
			if b.By == s || (level == 2 && i != len(g.Bids)-1) {
				continue
			}
			c := min(max(b.Q-len(g.Dice[s])/6, 0), hidden)
			claim[b.F] = max(claim[b.F], c)
		}
	}
	// p: the chance that bid q of face f holds, as s sees it.
	p := func(q, f int) float64 {
		need := q - mine[f]
		if c := claim[f]; c > 0 {
			return trust*chance(hidden-c, need-c) + (1-trust)*chance(hidden, need)
		}
		return chance(hidden, need)
	}
	// The raises: the next few quantities, every face that makes the bid higher.
	type cand struct {
		b bid
		p float64
	}
	var raises []cand
	minQ := 1
	if last.Q > 0 {
		minQ = last.Q
	}
	for q := minQ; q <= total && q <= minQ+2; q++ {
		for f := 1; f <= 6; f++ {
			b := bid{Q: q, F: f}
			if last.Q > 0 && !higher(b, last) {
				continue
			}
			raises = append(raises, cand{b, p(q, f)})
		}
	}
	pLast := 1.0
	if last.Q > 0 {
		pLast = p(last.Q, last.F)
	}
	if len(raises) == 0 {
		return bid{}, true
	}
	if level <= 1 {
		if last.Q > 0 && pLast < 0.3 {
			return bid{}, true
		}
		// The smallest raise on a random face: the first quantity that allows it.
		f := 1 + rnd.IntN(6)
		for _, c := range raises {
			if c.b.F == f {
				return c.b, false
			}
		}
		return raises[0].b, false
	}
	// The likeliest raise; on a tie the smaller bid, which leaves the other player more to do.
	best := raises[0]
	for _, c := range raises[1:] {
		if c.p > best.p+1e-9 {
			best = c
		}
	}
	if last.Q > 0 {
		// Calling wins when the bid fails; a raise wins when it holds (if they call it).
		if pLast < 1-best.p {
			return bid{}, true
		}
	}
	bluff, floor := 5, 0.2
	if level >= 3 {
		bluff, floor = 8, 0.2
	}
	if rnd.IntN(bluff) == 0 {
		// A face it lacks most, at its smallest raise.
		var pick *cand
		for i, c := range raises {
			if pick == nil || mine[c.b.F] < mine[pick.b.F] || (mine[c.b.F] == mine[pick.b.F] && c.b.Q < pick.b.Q) {
				if c.p >= floor {
					pick = &raises[i]
				}
			}
		}
		if pick != nil {
			return pick.b, false
		}
	}
	return best.b, false
}
