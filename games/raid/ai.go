package raid

import (
	"context"
	"math"
	"math/rand/v2"

	"gamespaper/kit"
)

// The tablet seat. It never sees a hidden rank: it gets a know (what one seat has seen) and keeps a belief
// about each back from three things only: a boat that moved is not the lighthouse, the ranks that showed,
// and the counts of the ranks not yet seen. It deals those counts out to the backs many times (a sample),
// plays each move on every sample, answers it with the other side's best reply (levels 2 and 3), and takes
// the move with the best mean. Its work is counted, not timed (capWork).

// level is one level of the tablet seat.
type level struct {
	Samples int     // how many times it deals the hidden ranks
	Depth   int     // 1: its own move only; 2: and the best reply
	Noise   float64 // a random part of each move's worth
	Work    int     // the most positions it looks at for one move
}

var levelTable = [levels]level{
	{Samples: 4, Depth: 1, Noise: 2.0, Work: 400},
	{Samples: 6, Depth: 2, Noise: 0.3, Work: 25000},
	{Samples: 16, Depth: 2, Noise: 0, Work: 60000},
}

// Weights of the tablet seat's view of a position.
const (
	wReach    = 0.18 // per cell nearer the other lighthouse, for the nearest own boat
	wGuard    = 0.18 // per cell nearer the own lighthouse, for the nearest other boat
	wAhead    = 0.03 // per row ahead, for each own boat that moves
	wTie      = 0.01 // a random part that breaks ties, so no side prefers one direction
	wLight    = 0.3  // for lighting a back
	wLightLH  = 1.5  // more for lighting the lighthouse
	winWorth  = 1000.0
	stuckLoss = 500.0
)

// capWork is the most positions the tablet seat looks at for one move at level lv.
func capWork(lv int) int { return levelTable[lv-1].Work }

// know is what seat S has seen: its own ranks, where every boat is, which backs moved, which ranks showed.
// Boats are numbered by their cells at the start, which both sides saw.
type know struct {
	S     int
	Pos   [2][Boats]int // -1 when sunk
	Mine  [Boats]int    // own ranks
	Rank  [Boats]int    // the other side's ranks that showed, -1 for a back
	Moved [Boats]bool   // the other side's boats that moved
	Legal []step        // the moves S may make (public: they need no hidden rank)
	Steps int
}

// knowledge is what seat s knows now.
func (g *state) knowledge(s int) know {
	o := 1 - s
	k := know{S: s, Pos: g.pos, Legal: g.legal(s), Steps: len(g.Steps)}
	for i := range Boats {
		k.Mine[i] = g.rank(s, i)
		k.Rank[i] = -1
		if g.shown[o][i] {
			k.Rank[i] = g.rank(o, i)
		}
		k.Moved[i] = g.moved[o][i]
	}
	return k
}

// sim is one whole position with every rank dealt: the tablet seat's playground.
type sim struct {
	at   [Cells]int8 // 0 empty, else 1 + s*Boats + i
	pos  [2][Boats]int8
	rank [2][Boats]int8
	win  int8 // -1 while it runs
}

// deal makes a sim from k, dealing the ranks not seen to the backs: the lighthouse to a back that never
// moved, the rest at random.
func (k *know) deal(rnd *rand.Rand) sim {
	var x sim
	x.win = -1
	s, o := k.S, 1-k.S
	var pool []int
	left := map[int]int{}
	for _, kd := range table.Kinds {
		left[kd.Rank] = kd.Count
	}
	var backs []int
	for i := range Boats {
		if k.Rank[i] >= 0 {
			left[k.Rank[i]]--
		} else {
			backs = append(backs, i)
		}
	}
	for r := 1; r <= topRank; r++ {
		for range max(0, left[r]) {
			pool = append(pool, r)
		}
	}
	for i := range Boats {
		x.rank[s][i] = int8(k.Mine[i])
		x.rank[o][i] = int8(max(k.Rank[i], 0))
	}
	if left[lighthouse] > 0 {
		var can []int
		for _, i := range backs {
			if k.Pos[o][i] >= 0 && !k.Moved[i] {
				can = append(can, i)
			}
		}
		if len(can) > 0 {
			lh := can[rnd.IntN(len(can))]
			x.rank[o][lh] = lighthouse
			for j, i := range backs {
				if i == lh {
					backs = append(backs[:j:j], backs[j+1:]...)
					break
				}
			}
		}
	}
	rnd.Shuffle(len(pool), func(a, b int) { pool[a], pool[b] = pool[b], pool[a] })
	for j, i := range backs {
		if j < len(pool) {
			x.rank[o][i] = int8(pool[j])
		} else {
			x.rank[o][i] = 3
		}
	}
	for side := range 2 {
		for i := range Boats {
			p := k.Pos[side][i]
			x.pos[side][i] = int8(p)
			if p >= 0 {
				x.at[p] = int8(1 + side*Boats + i)
			}
		}
	}
	return x
}

// play makes a plain move or a meeting in a sim. A lantern onto a boat does nothing here: a sim knows
// every rank.
func (x *sim) play(s, f, t int) {
	a := int(x.at[f]) - 1 - s*Boats
	v := int(x.at[t]) - 1
	if v < 0 {
		x.at[f], x.at[t] = 0, x.at[f]
		x.pos[s][a] = int8(t)
		return
	}
	o, d := v/Boats, v%Boats
	ar, dr := int(x.rank[s][a]), int(x.rank[o][d])
	if ar == lantern {
		return
	}
	if dr == lighthouse {
		x.at[f], x.at[t] = 0, x.at[f]
		x.pos[s][a], x.pos[o][d] = int8(t), -1
		x.win = int8(s)
		return
	}
	switch meet(ar, dr) {
	case attackerStays:
		x.at[f], x.at[t] = 0, x.at[f]
		x.pos[s][a], x.pos[o][d] = int8(t), -1
	case defenderStays:
		x.at[f] = 0
		x.pos[s][a] = -1
	default:
		x.at[f], x.at[t] = 0, 0
		x.pos[s][a], x.pos[o][d] = -1, -1
	}
}

// moves lists the plain moves and meetings of side s in a sim (lights change nothing in a sim).
func (x *sim) moves(s int, buf []step) []step {
	buf = buf[:0]
	for i := range Boats {
		f := int(x.pos[s][i])
		if f < 0 || x.rank[s][i] == lighthouse {
			continue
		}
		for _, t := range neighbours(f) {
			v := int(x.at[t]) - 1
			if v >= 0 && (v/Boats == s || x.rank[s][i] == lantern) {
				continue
			}
			buf = append(buf, step{s, f, t})
		}
	}
	return buf
}

func dist(a, b int) int {
	dr, dc := a/N-b/N, a%N-b%N
	if dr < 0 {
		dr = -dr
	}
	if dc < 0 {
		dc = -dc
	}
	return dr + dc
}

// worth is how good a sim is for side s.
func (x *sim) worth(s int) float64 {
	o := 1 - s
	switch int(x.win) {
	case s:
		return winWorth
	case o:
		return -winWorth
	}
	v := 0.0
	var lh [2]int
	var movers [2]int
	for side := range 2 {
		lh[side] = -1
		sign := 1.0
		if side == o {
			sign = -1
		}
		for i := range Boats {
			if x.pos[side][i] < 0 {
				continue
			}
			r := int(x.rank[side][i])
			if r == lighthouse {
				lh[side] = int(x.pos[side][i])
				continue
			}
			movers[side]++
			v += sign * table.Kinds[r].Worth
			if r != fireship {
				row := int(x.pos[side][i]) / N
				if side == 0 {
					row = N - 1 - row
				}
				v += sign * wAhead * float64(row)
			}
		}
	}
	if movers[s] == 0 {
		return -stuckLoss
	}
	if movers[o] == 0 {
		return stuckLoss
	}
	near := func(side, target int) int {
		best := 2 * N
		for i := range Boats {
			p := int(x.pos[side][i])
			if p >= 0 && x.rank[side][i] != lighthouse && x.rank[side][i] != lantern {
				best = min(best, dist(p, target))
			}
		}
		return best
	}
	if lh[o] >= 0 {
		v += wReach * float64(2*N-near(s, lh[o]))
	}
	if lh[s] >= 0 {
		v -= wGuard * float64(2*N-near(o, lh[s]))
	}
	return v
}

// choose is the tablet seat's move for k at level lv, and the positions it looked at.
func choose(ctx context.Context, k know, lv int, seed uint64) (step, int) {
	if len(k.Legal) == 0 {
		return step{S: -1}, 0
	}
	if len(k.Legal) == 1 {
		return k.Legal[0], 0
	}
	lp := levelTable[min(max(lv, 1), levels)-1]
	rnd := kit.Rand(seed, 11)
	s, o := k.S, 1-k.S
	sum := make([]float64, len(k.Legal))
	part := make([]float64, len(k.Legal))
	var buf []step
	work, done := 0, 0
	for range lp.Samples {
		// The most a sample can cost: each move, and for each move every reply (at most 4 per boat).
		most := len(k.Legal)
		if lp.Depth > 1 {
			most *= 1 + 4*Boats
		}
		if done > 0 && (work+most > lp.Work || ctx.Err() != nil) {
			break
		}
		base := k.deal(rnd)
		for a, st := range k.Legal {
			x := base
			v := int(x.at[st.T]) - 1
			if v >= 0 && x.rank[s][int(x.at[st.F])-1-s*Boats] == lantern {
				part[a] = x.worth(s) + wLight
				if x.rank[o][v%Boats] == lighthouse {
					part[a] += wLightLH
				}
				work++
				continue
			}
			x.play(s, st.F, st.T)
			if lp.Depth < 2 || x.win >= 0 {
				part[a] = x.worth(s)
				work++
				continue
			}
			buf = x.moves(o, buf)
			if len(buf) == 0 {
				part[a] = stuckLoss
				work++
				continue
			}
			best := math.Inf(1)
			for _, r := range buf {
				y := x
				y.play(o, r.F, r.T)
				best = min(best, -y.worth(o))
				work++
			}
			part[a] = best
		}
		for a := range sum {
			sum[a] += part[a]
		}
		done++
	}
	pick, top := 0, math.Inf(-1)
	for a := range sum {
		v := sum[a] / float64(done)
		v += (lp.Noise + wTie) * rnd.NormFloat64()
		if v > top {
			pick, top = a, v
		}
	}
	return k.Legal[pick], work
}

// plans are the ways the tablet sets up (and Quick set-up for a player). Each puts the lighthouse
// somewhere else; TestPlans plays them against each other.
var plans = []string{"corner", "middle", "decoy"}

// planRanks deals the ranks of one plan to the 16 own cells, counted in the seat's own view: 0..7 the
// front row from the left, 8..15 the back row.
func planRanks(p int, rnd *rand.Rand) [Boats]int {
	var out [Boats]int
	for i := range out {
		out[i] = -1
	}
	var pool []int
	for _, kd := range table.Kinds {
		if kd.Rank != lighthouse {
			for range kd.Count {
				pool = append(pool, kd.Rank)
			}
		}
	}
	rnd.Shuffle(len(pool), func(a, b int) { pool[a], pool[b] = pool[b], pool[a] })
	// take puts one of the ranks wanted (the first one left, in a random order) on cell k.
	take := func(k int, want ...int) {
		rnd.Shuffle(len(want), func(a, b int) { want[a], want[b] = want[b], want[a] })
		for _, w := range want {
			for j, r := range pool {
				if r == w {
					out[k] = r
					pool = append(pool[:j:j], pool[j+1:]...)
					return
				}
			}
		}
	}
	switch plans[p] {
	case "corner": // the lighthouse in a back corner, a strong boat before it and one beside it
		c := 7 * rnd.IntN(2)
		out[8+c] = lighthouse
		take(c, 6, 5)
		take(8+c+1-2*(c/7), 5, 4, 6)
	case "middle": // the lighthouse in the middle of the back row, a strong boat before it, two beside it
		c := 2 + rnd.IntN(4)
		out[8+c] = lighthouse
		take(c, 6, 7, 5)
		take(8+c-1, 4, 3, 1)
		take(8+c+1, 4, 3, 1)
	case "decoy": // the lighthouse among small boats; the strong boats wait in the far back corner as if on guard
		c := 1 + rnd.IntN(6)
		out[8+c] = lighthouse
		take(c, 3, 2)
		far := 0
		if c < 4 {
			far = 7
		}
		take(8+far, 6, 5)
		take(far, 7, 6, 5)
	}
	j := 0
	for k := range out {
		if out[k] < 0 {
			out[k] = pool[j]
			j++
		}
	}
	return out
}

// quickSetup makes a set-up of plan p for seat s.
func quickSetup(s, p int, rnd *rand.Rand) []boat {
	r := planRanks(p, rnd)
	b := make([]boat, Boats)
	for k := range Boats {
		b[k] = boat{At: turned(s, Cells-2*N+k), Rank: r[k]}
	}
	return sorted(b)
}
