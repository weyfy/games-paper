package mystery

import (
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"
)

// move is a tablet seat's turn: a question, or a final answer (guess).
type move struct {
	ask     []int
	to      int
	lantern bool
	guess   []int
}

// The work of the hard level: the steps of the full walk, and of each answer's search when that walk is too long.
const (
	walkLimit    = 120_000
	witnessLimit = 2_000
	sampleSize   = 160
	poolSize     = 9
)

// decide picks a tablet seat's turn from what it knows. The easy level forgets a quarter of the cards it saw and an
// eighth of the turns it heard, asks loosely and takes a chance on a short list. The middle level draws every
// plain conclusion and asks about the cards that are still open. The hard level counts the possible deals
// and asks the question that tells it most. work, when set, adds the solver's steps.
func decide(k know, level int, r *rand.Rand, work *int) move {
	switch level {
	case 1:
		return decideEasy(k, r)
	case 2:
		return decideMiddle(k, r)
	}
	return decideHard(k, r, work)
}

func (k *know) others() []int {
	out := []int{}
	for p := range k.P {
		if p != k.Me {
			out = append(out, p)
		}
	}
	return out
}

func pick[T any](r *rand.Rand, xs []T) T { return xs[r.IntN(len(xs))] }

func decideEasy(k know, r *rand.Rand) move {
	// It forgets: a quarter of the cards shown to it and an eighth of the other turns.
	log := []event{}
	for _, e := range k.Log {
		switch {
		case e.question() && e.Shown >= 0 && e.By == k.Me:
			if r.IntN(4) == 0 {
				e.Shown = -2
			}
		case r.IntN(8) == 0:
			continue
		}
		log = append(log, e)
	}
	k.Log = log
	m, ok := k.deduce(k.start(), true)
	if !ok {
		m = k.start()
	}
	cands := k.candidates(m)
	if len(cands) > 0 {
		if len(cands) == 1 || k.lastChance() || (len(cands) <= 3 && r.IntN(3) == 0) {
			t := pick(r, cands)
			return move{guess: t[:]}
		}
	}
	// A loose question: cards still in doubt, mostly answer cards, to any other seat.
	var first, second []int
	for c := range nCards {
		if bits.OnesCount8(m[c]) > 1 {
			if m[c]&ansBit != 0 {
				first = append(first, c)
			} else {
				second = append(second, c)
			}
		}
	}
	r.Shuffle(len(first), func(i, j int) { first[i], first[j] = first[j], first[i] })
	r.Shuffle(len(second), func(i, j int) { second[i], second[j] = second[j], second[i] })
	n := 2 + r.IntN(2)
	ask := []int{}
	for len(ask) < n && len(first)+len(second) > 0 {
		if len(first) > 0 && (len(second) == 0 || r.IntN(3) > 0) {
			ask, first = append(ask, first[0]), first[1:]
		} else {
			ask, second = append(ask, second[0]), second[1:]
		}
	}
	if len(ask) < 2 {
		free := k.notMine()
		r.Shuffle(len(free), func(i, j int) { free[i], free[j] = free[j], free[i] })
		ask = free[:n]
	}
	return move{ask: slices.Sorted(slices.Values(ask)), to: pick(r, k.others()), lantern: k.Lanterns[k.Me] > 0 && r.IntN(2) == 0}
}

func (k *know) notMine() []int {
	out := []int{}
	for c := range nCards {
		if !slices.Contains(k.Hand, c) && !slices.Contains(k.Open, c) {
			out = append(out, c)
		}
	}
	return out
}

func decideMiddle(k know, r *rand.Rand) move {
	m, ok := k.deduce(k.start(), true)
	if !ok {
		return decideEasy(k, r)
	}
	cands := k.candidates(m)
	if len(cands) == 1 || (len(cands) > 0 && k.lastChance()) {
		t := pick(r, cands)
		return move{guess: t[:]}
	}
	// Ask the seat that may hold most of the cards still in question; the answer cards come first.
	best, bestN := []int{}, -1
	for _, q := range k.others() {
		n := 0
		for c := range nCards {
			if m[c]&(1<<q) != 0 && m[c] != 1<<q {
				n++
				if m[c]&ansBit != 0 {
					n++
				}
			}
		}
		switch {
		case n > bestN:
			best, bestN = []int{q}, n
		case n == bestN:
			best = append(best, q)
		}
	}
	q := pick(r, best)
	var first, second []int
	for c := range nCards {
		if m[c]&(1<<q) == 0 || m[c] == 1<<q {
			continue
		}
		if m[c]&ansBit != 0 {
			first = append(first, c)
		} else {
			second = append(second, c)
		}
	}
	r.Shuffle(len(first), func(i, j int) { first[i], first[j] = first[j], first[i] })
	r.Shuffle(len(second), func(i, j int) { second[i], second[j] = second[j], second[i] })
	pool := append(first, second...)
	if len(pool) < 2 {
		pool = k.notMine()
		r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	}
	n := min(len(pool), 2+r.IntN(2))
	return move{ask: slices.Sorted(slices.Values(pool[:n])), to: q, lantern: k.Lanterns[k.Me] > 0 && len(first) >= 2}
}

// leafs: possible deals that stand for the whole, with the answer of each.
type leafs struct {
	ws []world
	ts []int // the answer of each, tripleIndex
}

func answerOf(w *world) [3]int {
	var t [3]int
	for c, at := range w {
		if at == maxPlaces {
			t[kindOf(c)] = c
		}
	}
	return t
}

// sample: a uniform sample of the possible deals and the chance of each answer, from the full walk; when the
// walk is too long, one deal for each answer that still has one, all answers alike.
func (k *know) sample(m poss, r *rand.Rand, work *int) (leafs, map[int]float64) {
	var l leafs
	weight := map[int]float64{}
	n := 0
	done := k.walk(m, walkLimit, nil, func(w *world) bool {
		n++
		t := tripleIndex(answerOf(w))
		weight[t]++
		if len(l.ws) < sampleSize {
			l.ws, l.ts = append(l.ws, *w), append(l.ts, t)
		} else if j := r.IntN(n); j < sampleSize {
			l.ws[j], l.ts[j] = *w, t
		}
		return true
	})
	if work != nil {
		*work += min(n, walkLimit)
	}
	if done && n > 0 {
		for t := range weight {
			weight[t] /= float64(n)
		}
		return l, weight
	}
	l, weight = leafs{}, map[int]float64{}
	cands := k.candidates(m)
	for _, t := range cands {
		x := m
		for kd := range kinds {
			for c := firsts[kd]; c < firsts[kd+1]; c++ {
				x[c] &^= ansBit
			}
			x[t[kd]] = ansBit
		}
		found := false
		ok := k.walk(x, witnessLimit, r, func(w *world) bool {
			l.ws, l.ts = append(l.ws, *w), append(l.ts, tripleIndex(t))
			found = true
			return false
		})
		if work != nil {
			*work += witnessLimit / 4
		}
		if found || !ok {
			weight[tripleIndex(t)] = 1
		}
	}
	for t := range weight {
		weight[t] /= float64(len(weight))
	}
	return l, weight
}

func decideHard(k know, r *rand.Rand, work *int) move {
	m, ok := k.deduce(k.start(), true)
	if !ok {
		return decideMiddle(k, r)
	}
	l, weight := k.sample(m, r, work)
	if len(weight) == 0 {
		return decideMiddle(k, r)
	}
	best, bestP := -1, -1.0
	for t, p := range weight {
		if p > bestP || (p == bestP && t < best) {
			best, bestP = t, p
		}
	}
	if bestP >= 0.999 || k.lastChance() || (bestP >= 0.5 && k.Turns+2*k.P >= tide*k.P) {
		t := tripleOf(best)
		return move{guess: t[:]}
	}
	if len(l.ws) == 0 {
		return decideMiddle(k, r)
	}
	// The pool: cards whose place is not sure, answer cards first.
	var first, second []int
	for c := range nCards {
		if bits.OnesCount8(m[c]) > 1 {
			if m[c]&ansBit != 0 {
				first = append(first, c)
			} else {
				second = append(second, c)
			}
		}
	}
	r.Shuffle(len(first), func(i, j int) { first[i], first[j] = first[j], first[i] })
	r.Shuffle(len(second), func(i, j int) { second[i], second[j] = second[j], second[i] })
	pool := append(first, second...)
	if len(pool) > poolSize {
		pool = pool[:poolSize]
	}
	if len(pool) < 2 {
		return decideMiddle(k, r)
	}
	lantern := k.Lanterns[k.Me] > 0
	var bestMove move
	bestScore := -1.0
	try := func(ask []int, q int) {
		s := score(l, ask, q, lantern)
		if s > bestScore+1e-9 {
			bestScore, bestMove = s, move{ask: slices.Sorted(slices.Values(ask)), to: q, lantern: lantern}
		}
	}
	for _, q := range k.others() {
		for i := range pool {
			for j := i + 1; j < len(pool); j++ {
				try([]int{pool[i], pool[j]}, q)
				for x := j + 1; x < len(pool); x++ {
					try([]int{pool[i], pool[j], pool[x]}, q)
				}
			}
		}
	}
	if work != nil {
		*work += len(l.ws) * len(pool) * len(pool) * len(pool) / 6 * (k.P - 1)
	}
	return bestMove
}

// score: how much a question tells about the answer, from the sample: what the asker learns about the answer
// (the shared information of answer and reply), and a little for the reply itself.
func score(l leafs, ask []int, q int, lantern bool) float64 {
	const obs = 4 + nCards
	joint := map[int]*[obs]float64{}
	var total [obs]float64
	for i := range l.ws {
		w := &l.ws[i]
		held := 0
		for _, c := range ask {
			if int(w[c]) == q {
				held++
			}
		}
		row := joint[l.ts[i]]
		if row == nil {
			row = &[obs]float64{}
			joint[l.ts[i]] = row
		}
		if !lantern || held == 0 {
			row[held]++
			total[held]++
			continue
		}
		for _, c := range ask {
			if int(w[c]) == q {
				row[4+c] += 1 / float64(held)
				total[4+c] += 1 / float64(held)
			}
		}
	}
	n := float64(len(l.ws))
	h := entropy(total[:], n)
	hc := 0.0
	for _, row := range joint {
		s := 0.0
		for _, x := range row {
			s += x
		}
		hc += s / n * entropy(row[:], s)
	}
	return (h - hc) + 0.25*h
}

func entropy(xs []float64, n float64) float64 {
	h := 0.0
	for _, x := range xs {
		if x > 0 {
			p := x / n
			h -= p * math.Log2(p)
		}
	}
	return h
}
