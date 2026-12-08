package galaxies

import "math/bits"

// The solver: the rules a person uses, in two tiers. Each cell keeps the dots whose galaxy it may still join.
// Tier 1 are the plain rules: the cells round a dot are its own; a cell joins a dot only when its mirror round the
// dot lies on the board and may join it too; a cell that is sure of its dot makes its mirror sure; a galaxy is all
// of one piece, so a cell joins only a dot it can reach through cells that may join it. Tier 2 is one "what if":
// one dot for one cell, then tier 1 only, until a cell has no dot left; then that dot is out. No search: one cell
// at a time, one step deep.
//
// Every rule only drops what no answer has. So a puzzle the solver fixes completely has exactly one answer, and
// logic alone finds it.
//
// Places: a cell is r*n+c. A dot is a point of the half grid: row y and column x run from 0 to 2n, the corners of
// cell (r, c) are (2r, 2c) to (2r+2, 2c+2) and its middle is (2r+1, 2c+1). A dot is y*(2n+1)+x.

// Why a step holds: the reason a hint says.
const (
	whyCore   = iota // the cell touches the dot
	whyMirror        // the mirror of a cell of the galaxy
	whyOnly          // no other dot has its mirror free
	whyReach         // no other dot reaches it
	whyIf            // tier 2
	whyCount
)

var reasons = [whyCount]string{
	"This cell touches the dot, so it belongs to that dot's galaxy.",
	"This cell is the mirror of a cell of that galaxy round its dot.",
	"For every other dot, the mirror of this cell is off the board or taken.",
	"No other dot can reach this cell without crossing another galaxy.",
	"Any other dot here would leave some cell without a galaxy.",
}

// Step is one deduction: cell I belongs to dot number D (the place in the list of dots), for reason Why.
type Step struct{ I, D, Why int }

// set: a set of dot numbers (up to 128 dots).
type set [2]uint64

func (s set) has(d int) bool { return s[d>>6]&(1<<(d&63)) != 0 }
func (s *set) add(d int)     { s[d>>6] |= 1 << (d & 63) }
func (s *set) del(d int)     { s[d>>6] &^= 1 << (d & 63) }
func (s set) count() int     { return bits.OnesCount64(s[0]) + bits.OnesCount64(s[1]) }
func (s set) first() int {
	if s[0] != 0 {
		return bits.TrailingZeros64(s[0])
	}
	return 64 + bits.TrailingZeros64(s[1])
}
func one(d int) set { var s set; s.add(d); return s }

const maxDots = 128

type puzzle struct {
	n    int
	dots []int // places, in order
}

// at: the row and column of a dot on the half grid.
func (p *puzzle) at(d int) (y, x int) { return p.dots[d] / (2*p.n + 1), p.dots[d] % (2*p.n + 1) }

// mirror: the cell a half turn round dot d makes of cell i, or -1 off the board.
func (p *puzzle) mirror(i, d int) int {
	y, x := p.at(d)
	r, c := y-i/p.n-1, x-i%p.n-1
	if r < 0 || r >= p.n || c < 0 || c >= p.n {
		return -1
	}
	return r*p.n + c
}

// core: the cells that touch dot d (one, two or four).
func (p *puzzle) core(d int) []int {
	y, x := p.at(d)
	var out []int
	for r := (y - 1) / 2; r <= y/2; r++ {
		for c := (x - 1) / 2; c <= x/2; c++ {
			if r >= 0 && r < p.n && c >= 0 && c < p.n {
				out = append(out, r*p.n+c)
			}
		}
	}
	return out
}

func orth(n, i int, f func(j int)) {
	r, c := i/n, i%n
	if r > 0 {
		f(i - n)
	}
	if r < n-1 {
		f(i + n)
	}
	if c > 0 {
		f(i - 1)
	}
	if c < n-1 {
		f(i + 1)
	}
}

type solver struct {
	p     *puzzle
	cand  []set
	steps []Step
	hard  int
	log   bool
	bad   bool
}

func newSolver(p *puzzle) *solver {
	s := &solver{p: p, cand: make([]set, p.n*p.n), log: true}
	for i := range s.cand {
		for d := range p.dots {
			if p.mirror(i, d) >= 0 {
				s.cand[i].add(d)
			}
		}
	}
	for d := range p.dots {
		for _, i := range p.core(d) {
			s.fix(i, d, whyCore)
		}
	}
	return s
}

// fix makes cell i sure of dot d; true when that is new.
func (s *solver) fix(i, d, why int) bool {
	if !s.cand[i].has(d) {
		s.bad = true
		return false
	}
	if s.cand[i] == one(d) {
		return false
	}
	s.cand[i] = one(d)
	if s.log {
		s.steps = append(s.steps, Step{I: i, D: d, Why: why})
	}
	return true
}

// drop takes dot d from cell i; true when that is new.
func (s *solver) drop(i, d, why int) bool {
	if !s.cand[i].has(d) {
		return false
	}
	s.cand[i].del(d)
	switch s.cand[i].count() {
	case 0:
		s.bad = true
	case 1:
		if s.log {
			s.steps = append(s.steps, Step{I: i, D: s.cand[i].first(), Why: why})
		}
	}
	return true
}

// sweep applies every tier-1 rule once; true when it changed something.
func (s *solver) sweep() bool {
	p, n := s.p, s.p.n
	changed := false
	for i := 0; i < n*n && !s.bad; i++ {
		for d := range p.dots {
			if !s.cand[i].has(d) {
				continue
			}
			if m := p.mirror(i, d); m < 0 || !s.cand[m].has(d) {
				changed = s.drop(i, d, whyOnly) || changed
			}
		}
		if s.cand[i].count() == 1 {
			d := s.cand[i].first()
			changed = s.fix(p.mirror(i, d), d, whyMirror) || changed
		}
	}
	// Each galaxy is one piece: a cell joins only a dot it reaches through cells that may join it.
	seen := make([]bool, n*n)
	queue := make([]int, 0, n*n)
	for d := range p.dots {
		if s.bad {
			break
		}
		for i := range seen {
			seen[i] = false
		}
		queue = queue[:0]
		for _, i := range p.core(d) {
			seen[i] = true
			queue = append(queue, i)
		}
		for k := 0; k < len(queue); k++ {
			orth(n, queue[k], func(j int) {
				if !seen[j] && s.cand[j].has(d) {
					seen[j] = true
					queue = append(queue, j)
				}
			})
		}
		for i := 0; i < n*n; i++ {
			if !seen[i] && s.cand[i].has(d) {
				changed = s.drop(i, d, whyReach) || changed
			}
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
		if c.count() != 1 {
			return false
		}
	}
	return true
}

// tier2 tries one what-if on each open cell in order; true when it dropped a dot.
func (s *solver) tier2() bool {
	for i, c := range s.cand {
		if c.count() < 2 {
			continue
		}
		for d := range s.p.dots {
			if !c.has(d) {
				continue
			}
			t := &solver{p: s.p, cand: append([]set(nil), s.cand...)}
			t.fix(i, d, whyIf)
			t.settle()
			if t.bad {
				s.drop(i, d, whyIf)
				s.hard++
				return true
			}
		}
	}
	return false
}

func (s *solver) solve() bool {
	if s.bad {
		return false
	}
	for {
		s.settle()
		if s.bad {
			return false
		}
		if s.done() || !s.tier2() {
			break
		}
	}
	return !s.bad && s.done()
}

// Solve gives the dot of every cell in the answer, the steps and the puzzle's score: the steps that rule dots out
// (a mirror off the board or taken, a dot out of reach), and each what-if three times more.
func Solve(p *puzzle) (owner []int, steps []Step, score int, ok bool) {
	s := newSolver(p)
	ok = s.solve()
	for _, st := range s.steps {
		if st.Why == whyOnly || st.Why == whyReach {
			score++
		}
	}
	score += 3 * s.hard
	if !ok {
		return nil, s.steps, score, false
	}
	owner = make([]int, len(s.cand))
	for i, c := range s.cand {
		owner[i] = c.first()
	}
	return owner, s.steps, score, true
}
