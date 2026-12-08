package racetrack

import (
	"math"
	"math/rand/v2"
)

// The tablet's driving, by level:
//   - 1: one move ahead. It takes the ring nearest the flag that keeps it on the track at speed 2 or less, and
//     now and then any ring that keeps it on the track.
//   - 2: a careful driver: the fewest moves to the flag at speed 2 or less in each part.
//   - 3: the fewest moves to the flag at any speed up to VMax.
//
// Levels 2 and 3 search over places and speeds, nearest first. The search stops after NodeCap lines; then the
// car brakes. The work is capped by this count, not by the clock (TestTabletWork holds the cap).

// NodeCap: the lines a search may drive in one move.
const NodeCap = 150_000

// VMax: level 3 looks only at speeds up to this in each part (faster never pays on this paper).
const VMax = 10

// Careful: the speed limit of level 2.
const Careful = 2

// acc is the change of speed of a pick 0..8: (pick / 3 - 1, pick % 3 - 1).
func acc(pick int) pt { return pt{pick/3 - 1, pick%3 - 1} }

// choose: the tablet's pick for a car at p with speed v, and the lines it drove to find it.
func choose(t *Track, p, v pt, level int, r *rand.Rand) (int, int) {
	if level == 1 {
		return choose1(t, p, v, r), 9
	}
	vmax := VMax
	if level == 2 {
		vmax = Careful
	}
	pick, _, nodes, ok := search(t, p, v, vmax)
	if !ok {
		pick = (sign(-v.X)+1)*3 + sign(-v.Y) + 1 // brake
	}
	return pick, nodes
}

func choose1(t *Track, p, v pt, r *rand.Rand) int {
	best, bestD := -1, math.MaxInt
	var safe []int
	for pick := range 9 {
		nv := v.add(acc(pick))
		end, crash, fin, _, _ := t.drive(p, nv)
		if crash {
			continue
		}
		safe = append(safe, pick)
		d := t.Dist[idx(end)]
		if fin {
			d = -1
		}
		if max(abs(nv.X), abs(nv.Y)) > 2 && !fin {
			continue
		}
		if d >= 0 && d == bestD && r.IntN(2) == 0 {
			best = pick
		}
		if d < bestD {
			best, bestD = pick, d
		}
	}
	switch {
	case len(safe) == 0:
		return r.IntN(9)
	case best < 0 || r.IntN(4) == 0:
		return safe[r.IntN(len(safe))]
	}
	return best
}

func sign(a int) int {
	switch {
	case a > 0:
		return 1
	case a < 0:
		return -1
	}
	return 0
}

// shortest: the fewest moves from the start to the flag, when the search finds it within the cap.
func shortest(t *Track) (int, bool) {
	_, moves, _, ok := search(t, t.Start, pt{}, VMax)
	return moves, ok
}

// search goes over places and speeds, nearest first (one bucket a move; a crash puts its place Penalty moves
// further), and stops at the first move that reaches the flag: the pick that starts the way, the moves of the
// way, the nodes (lines driven) looked at.
func search(t *Track, p, v pt, vmax int) (first, moves, nodes int, ok bool) {
	const side = 2*VMax + 1
	key := func(p, v pt) int { return (idx(p)*side+v.X+VMax)*side + v.Y + VMax }
	seen := make([]bool, Size*Size*side*side)
	type node struct {
		p, v  pt
		first int
	}
	buckets := [][]node{nil, {{p, v, -1}}}
	for depth := 1; depth < len(buckets); depth++ {
		best, bestF := -1, 2.0
		for _, nd := range buckets[depth] {
			if abs(nd.v.X) <= VMax && abs(nd.v.Y) <= VMax {
				if seen[key(nd.p, nd.v)] {
					continue
				}
				seen[key(nd.p, nd.v)] = true
			}
			for pick := range 9 {
				if nodes >= NodeCap {
					return 4, 0, nodes, false
				}
				nodes++
				f := nd.first
				if f < 0 {
					f = pick
				}
				w := nd.v.add(acc(pick))
				end, crash, fin, k, n := t.drive(nd.p, w)
				if fin {
					if part := float64(k) / float64(n); part < bestF {
						best, bestF = f, part
					}
					continue
				}
				at := depth + 1
				if crash {
					w, at = pt{}, at+Penalty
				}
				if abs(w.X) > vmax || abs(w.Y) > vmax || seen[key(end, w)] {
					continue
				}
				for len(buckets) <= at {
					buckets = append(buckets, nil)
				}
				buckets[at] = append(buckets[at], node{end, w, f})
			}
		}
		if best >= 0 {
			return best, depth, nodes, true
		}
		buckets[depth] = nil
	}
	return 4, 0, nodes, false
}
