package dicesheets

import "math/rand/v2"

// The tablet as a player writes on its own sheet from the same roll.
// Level 1: half of its moves at random among the free cells, the other half as level 2.
// Level 2: the move that raises the expected points of its row and column the most (potential, score.go).
// Level 3: for each move, playouts of the rest of the game with level 2 and random rolls; the best mean.
// The work is a count: Playouts in all, shared by the moves; no clock (a test holds it).

// Playouts is the work of level 3 for one move.
const Playouts = 1500

type move struct{ cell, n int }

// moves: every free cell with every distinct number of the roll.
func moves(sheet *[16]int, dice [3]int) []move {
	var out []move
	for cell := range 16 {
		if sheet[cell] != 0 {
			continue
		}
		for i, n := range dice {
			if n >= 1 && n <= 6 && (i == 0 || n != dice[0]) && (i < 2 || n != dice[1]) {
				out = append(out, move{cell, n})
			}
		}
	}
	return out
}

func greedy(sheet *[16]int, dice [3]int, r *rand.Rand) move {
	ms := moves(sheet, dice)
	best, bv, ties := ms[0], -1e9, 0
	for _, m := range ms {
		g := gain(sheet, m.cell, m.n)
		switch {
		case g > bv+1e-9:
			best, bv, ties = m, g, 1
		case g > bv-1e-9:
			ties++
			if r.IntN(ties) == 0 {
				best = m
			}
		}
	}
	return best
}

func roll3(r *rand.Rand) [3]int { return [3]int{1 + r.IntN(6), 1 + r.IntN(6), 1 + r.IntN(6)} }

// playout fills the rest of the sheet with level 2 and returns its total.
func playout(sheet [16]int, r *rand.Rand) int {
	for {
		free := false
		for _, v := range sheet {
			free = free || v == 0
		}
		if !free {
			return total(&sheet)
		}
		m := greedy(&sheet, roll3(r), r)
		sheet[m.cell] = m.n
	}
}

// choose is the tablet's move at a level; r is its own random source.
func choose(sheet [16]int, dice [3]int, level int, r *rand.Rand) (move, int) {
	ms := moves(&sheet, dice)
	switch level {
	case 1:
		if r.IntN(2) == 0 {
			return ms[r.IntN(len(ms))], 0
		}
		return greedy(&sheet, dice, r), 0
	case 2:
		return greedy(&sheet, dice, r), 0
	}
	// Level 3: keep the eight best moves of level 2's measure, then share the playouts among them.
	type cand struct {
		m    move
		g    float64
		sum  int
		runs int
	}
	cs := make([]cand, 0, len(ms))
	for _, m := range ms {
		cs = append(cs, cand{m: m, g: gain(&sheet, m.cell, m.n)})
	}
	for i := 1; i < len(cs); i++ { // insertion sort, best first: few moves
		for j := i; j > 0 && cs[j].g > cs[j-1].g; j-- {
			cs[j], cs[j-1] = cs[j-1], cs[j]
		}
	}
	cs = cs[:min(len(cs), 8)]
	work := 0
	per := Playouts / len(cs)
	for i := range cs {
		s := sheet
		s[cs[i].m.cell] = cs[i].m.n
		for range per {
			cs[i].sum += playout(s, r)
			cs[i].runs++
			work++
		}
	}
	best := 0
	for i := range cs {
		if cs[i].sum*cs[best].runs > cs[best].sum*cs[i].runs {
			best = i
		}
	}
	return cs[best].m, work
}
