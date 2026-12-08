package pipes

import "math/bits"

// The solver: the rules a person uses, in two tiers. Each cell keeps the ways its piece can still face (a set of
// masks). Tier 1 are the plain rules: a pipe never points off the board, both ends of a join agree, a join inside
// one group would close a loop, and a group with one way out must take it. Tier 2 is one "what if": one way for one
// piece, then tier 1 only, until a rule breaks; then that way is out. No search: one piece at a time, one step deep.
//
// Every rule only drops what no answer has. So a puzzle the solver fixes completely has exactly one answer, and
// logic alone finds it.

// The sides of a cell as mask bits.
const (
	north = 1
	east  = 2
	south = 4
	west  = 8
)

// Why a step holds: the reason a hint says.
const (
	whyEdge = iota // the board's edge and the pipes beside it
	whyLoop        // any other way closes a loop
	whyExit        // any other way shuts a group off
	whyIf          // tier 2
	whyCount
)

var reasons = [whyCount]string{
	"Only this way fits the edge of the board and the pipes beside it.",
	"Turned any other way, this piece would close a loop.",
	"Turned any other way, this piece would shut a group of pipes off from the rest.",
	"Turned any other way, the pipes round it could no longer all meet in one net.",
}

// Step is one deduction: cell I faces mask M, for reason Why.
type Step struct{ I, M, Why int }

// turn turns a mask a quarter clockwise: north to east, east to south, and so on.
func turn(m int) int { return (m<<1 | m>>3) & 15 }

// ways: the set of masks a piece can show (1 << mask), all four turns.
func ways(m int) uint16 {
	var w uint16
	for k := 0; k < 4; k++ {
		w |= 1 << m
		m = turn(m)
	}
	return w
}

func opp(d int) int { return (d + 2) % 4 }

// nb: the cell beside i on side d (0 north, 1 east, 2 south, 3 west), or -1 off the board.
func nb(n, i, d int) int {
	r, c := i/n, i%n
	switch d {
	case 0:
		r--
	case 1:
		c++
	case 2:
		r++
	default:
		c--
	}
	if r < 0 || r >= n || c < 0 || c >= n {
		return -1
	}
	return r*n + c
}

type solver struct {
	n     int
	cand  []uint16
	steps []Step
	hard  int
	log   bool
	bad   bool
}

func newSolver(n int, shapes []int) *solver {
	s := &solver{n: n, cand: make([]uint16, n*n), log: true}
	for i, m := range shapes {
		s.cand[i] = ways(m)
	}
	return s
}

// restrict keeps the masks of cell i that keep says yes to; true when it dropped one.
func (s *solver) restrict(i int, keep func(m int) bool, why int) bool {
	old := s.cand[i]
	nw := old
	for m := 0; m < 16; m++ {
		if old&(1<<m) != 0 && !keep(m) {
			nw &^= 1 << m
		}
	}
	if nw == old {
		return false
	}
	s.cand[i] = nw
	switch bits.OnesCount16(nw) {
	case 0:
		s.bad = true
	case 1:
		if s.log {
			s.steps = append(s.steps, Step{I: i, M: bits.TrailingZeros16(nw), Why: why})
		}
	}
	return true
}

// side: 1 when every way of cell i opens side d, -1 when none does, 0 when it is open.
func (s *solver) side(i, d int) int {
	all, any := true, false
	for m := 0; m < 16; m++ {
		if s.cand[i]&(1<<m) == 0 {
			continue
		}
		if m&(1<<d) != 0 {
			any = true
		} else {
			all = false
		}
	}
	switch {
	case !any:
		return -1
	case all:
		return 1
	}
	return 0
}

func has(d int) func(m int) bool   { return func(m int) bool { return m&(1<<d) != 0 } }
func hasnt(d int) func(m int) bool { return func(m int) bool { return m&(1<<d) == 0 } }

// sweep applies every tier-1 rule once; true when it changed something.
func (s *solver) sweep() bool {
	n := s.n
	changed := false
	for i := 0; i < n*n && !s.bad; i++ {
		for d := 0; d < 4; d++ {
			j := nb(n, i, d)
			if j < 0 {
				changed = s.restrict(i, hasnt(d), whyEdge) || changed
				continue
			}
			switch s.side(j, opp(d)) {
			case 1:
				changed = s.restrict(i, has(d), whyEdge) || changed
			case -1:
				changed = s.restrict(i, hasnt(d), whyEdge) || changed
			}
		}
	}
	if s.bad {
		return false
	}
	// Groups joined by sure pipes.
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
	for i := 0; i < n*n; i++ {
		for _, d := range []int{1, 2} {
			j := nb(n, i, d)
			if j < 0 || s.side(i, d) != 1 || s.side(j, opp(d)) != 1 {
				continue
			}
			a, b := find(i), find(j)
			if a == b {
				s.bad = true // a loop
				return false
			}
			parent[a] = b
		}
	}
	size := make([]int, n*n)
	for i := 0; i < n*n; i++ {
		size[find(i)]++
	}
	// A join that may still come, between two cells of one group, would close a loop.
	open := func(i, d, j int) bool {
		return s.side(i, d) != -1 && s.side(j, opp(d)) != -1 && (s.side(i, d) != 1 || s.side(j, opp(d)) != 1)
	}
	for i := 0; i < n*n; i++ {
		for d := 0; d < 4; d++ {
			if j := nb(n, i, d); j >= 0 && open(i, d, j) && find(i) == find(j) {
				changed = s.restrict(i, hasnt(d), whyLoop) || changed
				changed = s.restrict(j, hasnt(opp(d)), whyLoop) || changed
			}
		}
	}
	if changed || s.bad {
		// The groups below need the sides as they were when the groups were made.
		return changed && !s.bad
	}
	exits := make([]int, n*n)
	exitAt := make([][2]int, n*n)
	for i := 0; i < n*n; i++ {
		for d := 0; d < 4; d++ {
			if j := nb(n, i, d); j >= 0 && open(i, d, j) {
				r := find(i)
				exits[r]++
				exitAt[r] = [2]int{i, d}
			}
		}
	}
	for r := 0; r < n*n; r++ {
		if find(r) != r || size[r] == n*n {
			continue
		}
		switch exits[r] {
		case 0:
			s.bad = true // a group shut off
			return false
		case 1:
			i, d := exitAt[r][0], exitAt[r][1]
			changed = s.restrict(i, has(d), whyExit) || changed
			changed = s.restrict(nb(n, i, d), has(opp(d)), whyExit) || changed
		}
	}
	return changed && !s.bad
}

func (s *solver) settle() {
	for !s.bad && s.sweep() {
	}
}

func (s *solver) done() bool {
	for _, c := range s.cand {
		if bits.OnesCount16(c) != 1 {
			return false
		}
	}
	return true
}

// tier2 tries one what-if on each open piece in order; true when it dropped a way.
func (s *solver) tier2() bool {
	for i, c := range s.cand {
		if bits.OnesCount16(c) < 2 {
			continue
		}
		for m := 0; m < 16; m++ {
			if c&(1<<m) == 0 {
				continue
			}
			t := &solver{n: s.n, cand: append([]uint16(nil), s.cand...)}
			t.cand[i] = 1 << m
			t.settle()
			if t.bad {
				s.restrict(i, func(x int) bool { return x != m }, whyIf)
				s.hard++
				return true
			}
		}
	}
	return false
}

func (s *solver) solve() bool {
	for {
		s.settle()
		if s.bad {
			return false
		}
		if s.done() || !s.tier2() {
			break
		}
	}
	if s.bad || !s.done() {
		return false
	}
	masks := make([]int, len(s.cand))
	for i, c := range s.cand {
		masks[i] = bits.TrailingZeros16(c)
	}
	return isTree(s.n, masks)
}

// isTree: every pipe meets a pipe, none points off the board, and all cells join in one net without a loop.
func isTree(n int, masks []int) bool {
	edges := 0
	for i, m := range masks {
		for d := 0; d < 4; d++ {
			if m&(1<<d) == 0 {
				continue
			}
			j := nb(n, i, d)
			if j < 0 || masks[j]&(1<<opp(d)) == 0 {
				return false
			}
			edges++
		}
	}
	if edges/2 != n*n-1 {
		return false
	}
	return len(joined(n, masks, 0)) == n*n
}

// joined: the cells joined to cell from by pipes that meet.
func joined(n int, masks []int, from int) []int {
	seen := make([]bool, n*n)
	seen[from] = true
	out := []int{from}
	for k := 0; k < len(out); k++ {
		i := out[k]
		for d := 0; d < 4; d++ {
			j := nb(n, i, d)
			if j >= 0 && !seen[j] && masks[i]&(1<<d) != 0 && masks[j]&(1<<opp(d)) != 0 {
				seen[j] = true
				out = append(out, j)
			}
		}
	}
	return out
}

// Solve gives the answer's masks, the steps and the puzzle's score for a board of piece shapes. The score counts
// the steps that look past the pieces beside a cell (a loop, a shut group), and each what-if twice more: the
// edge rule alone is the easy part.
func Solve(n int, shapes []int) (masks []int, steps []Step, score int, ok bool) {
	s := newSolver(n, shapes)
	ok = s.solve()
	for _, st := range s.steps {
		if st.Why != whyEdge {
			score++
		}
	}
	score += 2 * s.hard
	if !ok {
		return nil, s.steps, score, false
	}
	masks = make([]int, n*n)
	for i, c := range s.cand {
		masks[i] = bits.TrailingZeros16(c)
	}
	return masks, s.steps, score, true
}
