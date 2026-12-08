package dominosa

// The solver: the rules a person uses, in two tiers. A place is two cells side by side; each place shows one
// domino (its two numbers). Tier 1 are the plain rules: a number with one place left lies there; a domino with
// one place left lies there; a laid domino takes every other place of its cells and of its kind; when every place
// of a domino uses one cell, the other places of that cell go; when every place of a cell shows one domino, that
// domino's places away from the cell go. Tier 2 is one "what if": one place laid, then tier 1 only, until a number
// or a domino has no place left; then that place goes. No search: one place at a time, one step deep.
//
// Every rule only drops what no answer has. So a puzzle the solver lays completely has exactly one answer, and
// logic alone finds it.

// Why a step holds: the reason a hint says.
const (
	whyCell = iota // the number has one place left
	whyKind        // the domino has one place left
	whyIf          // tier 2
	whyCount
)

var reasons = [whyCount]string{
	"This number can pair with only one neighbour now.",
	"This domino fits in only one place now.",
	"Any other pair for this number would leave a domino or a number with no place.",
}

// Step is one deduction: place P holds a domino, for reason Why.
type Step struct{ P, Why int }

type puzzle struct {
	k    int   // the highest number: double k
	rows int   // k+1
	cols int   // k+2
	nums []int // per cell
}

func newPuzzle(k int, nums []int) *puzzle { return &puzzle{k: k, rows: k + 1, cols: k + 2, nums: nums} }

// Places: the place right of cell (r, c) is r*(cols-1)+c; the place below it is rows*(cols-1)+r*cols+c.
func (p *puzzle) places() int { return p.rows*(p.cols-1) + (p.rows-1)*p.cols }

// cells gives the two cells of a place.
func (p *puzzle) cells(q int) (int, int) {
	h := p.rows * (p.cols - 1)
	if q < h {
		r, c := q/(p.cols-1), q%(p.cols-1)
		return r*p.cols + c, r*p.cols + c + 1
	}
	q -= h
	return q, q + p.cols
}

// placeOf gives the place of two cells side by side.
func (p *puzzle) placeOf(a, b int) int {
	if a > b {
		a, b = b, a
	}
	if b == a+1 {
		return a/p.cols*(p.cols-1) + a%p.cols
	}
	return p.rows*(p.cols-1) + a
}

// kindOf: the number of the domino a place shows (low, high), in the order 0-0, 0-1, ..., 0-k, 1-1, ...
func (p *puzzle) kindOf(q int) int {
	a, b := p.cells(q)
	return kindNum(p.k, p.nums[a], p.nums[b])
}

func kindNum(k, x, y int) int {
	if x > y {
		x, y = y, x
	}
	// The kinds before low x: (k+1) + k + ... + (k+2-x).
	return x*(2*k+3-x)/2 + y - x
}

func kinds(k int) int { return (k + 1) * (k + 2) / 2 }

// neighbour calls f with each place that holds cell i.
func (p *puzzle) around(i int, f func(q int)) {
	r, c := i/p.cols, i%p.cols
	if c > 0 {
		f(p.placeOf(i-1, i))
	}
	if c < p.cols-1 {
		f(p.placeOf(i, i+1))
	}
	if r > 0 {
		f(p.placeOf(i-p.cols, i))
	}
	if r < p.rows-1 {
		f(p.placeOf(i, i+p.cols))
	}
}

type solver struct {
	p     *puzzle
	alive []bool // the place may hold a domino
	laid  []bool // the place holds one
	steps []Step
	hard  int
	log   bool
	bad   bool
	// The place a what-if dropped, plus one: a lay that shares a cell with it says the what-if as its reason.
	ifDrop int
}

func newSolver(p *puzzle) *solver {
	s := &solver{p: p, alive: make([]bool, p.places()), laid: make([]bool, p.places()), log: true}
	for q := range s.alive {
		s.alive[q] = true
	}
	return s
}

func (s *solver) copy() *solver {
	return &solver{p: s.p, alive: append([]bool(nil), s.alive...), laid: append([]bool(nil), s.laid...)}
}

// lay puts a domino on place q and takes every place it rules out.
func (s *solver) lay(q, why int) {
	if !s.alive[q] {
		s.bad = true
		return
	}
	s.laid[q] = true
	a, b := s.p.cells(q)
	if s.ifDrop > 0 {
		c, d := s.p.cells(s.ifDrop - 1)
		if c == a || c == b || d == a || d == b {
			why, s.ifDrop = whyIf, 0
		}
	}
	if s.log {
		s.steps = append(s.steps, Step{P: q, Why: why})
	}
	kind := s.p.kindOf(q)
	for x := range s.alive {
		if x == q || !s.alive[x] {
			continue
		}
		c, d := s.p.cells(x)
		if c == a || c == b || d == a || d == b || s.p.kindOf(x) == kind {
			s.alive[x] = false
		}
	}
}

// sweep applies the tier-1 rules until one lays or drops something; true when it did.
func (s *solver) sweep() bool {
	p := s.p
	n := p.rows * p.cols
	// A number with one place left; a number with none breaks.
	covered := make([]bool, n)
	for q, l := range s.laid {
		if l {
			a, b := p.cells(q)
			covered[a], covered[b] = true, true
		}
	}
	for i := 0; i < n; i++ {
		if covered[i] {
			continue
		}
		cnt, last := 0, -1
		p.around(i, func(q int) {
			if s.alive[q] {
				cnt++
				last = q
			}
		})
		switch cnt {
		case 0:
			s.bad = true
			return false
		case 1:
			s.lay(last, whyCell)
			return true
		}
	}
	// A domino with one place left; one with none breaks.
	nk := kinds(p.k)
	done := make([]bool, nk)
	placesOf := make([][]int, nk)
	for q := range s.alive {
		if s.laid[q] {
			done[p.kindOf(q)] = true
		} else if s.alive[q] {
			placesOf[p.kindOf(q)] = append(placesOf[p.kindOf(q)], q)
		}
	}
	for kd := 0; kd < nk; kd++ {
		if done[kd] {
			continue
		}
		switch len(placesOf[kd]) {
		case 0:
			s.bad = true
			return false
		case 1:
			s.lay(placesOf[kd][0], whyKind)
			return true
		}
	}
	changed := false
	// Every place of a domino uses one cell: the cell's other places go.
	for kd := 0; kd < nk; kd++ {
		if done[kd] {
			continue
		}
		a, b := p.cells(placesOf[kd][0])
		for _, cell := range []int{a, b} {
			all := true
			for _, q := range placesOf[kd] {
				c, d := p.cells(q)
				all = all && (c == cell || d == cell)
			}
			if !all {
				continue
			}
			p.around(cell, func(q int) {
				if s.alive[q] && !s.laid[q] && p.kindOf(q) != kd {
					s.alive[q] = false
					changed = true
				}
			})
		}
	}
	// Every place of a cell shows one domino: that domino's places away from the cell go.
	for i := 0; i < n; i++ {
		if covered[i] {
			continue
		}
		kd, same := -1, true
		p.around(i, func(q int) {
			if s.alive[q] {
				if kd < 0 {
					kd = p.kindOf(q)
				}
				same = same && p.kindOf(q) == kd
			}
		})
		if !same || kd < 0 {
			continue
		}
		for _, q := range placesOf[kd] {
			c, d := p.cells(q)
			if c != i && d != i && s.alive[q] {
				s.alive[q] = false
				changed = true
			}
		}
	}
	return changed
}

func (s *solver) settle() {
	for !s.bad && s.sweep() {
	}
}

func (s *solver) done() bool {
	cnt := 0
	for _, l := range s.laid {
		if l {
			cnt++
		}
	}
	return cnt == kinds(s.p.k)
}

// tier2 tries one what-if on each open place in order; true when it dropped one.
func (s *solver) tier2() bool {
	for q := range s.alive {
		if !s.alive[q] || s.laid[q] {
			continue
		}
		t := s.copy()
		t.lay(q, whyIf)
		t.settle()
		if t.bad {
			s.alive[q] = false
			s.hard++
			s.ifDrop = q + 1
			return true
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
	return !s.bad && s.done()
}

// Solve gives the answer's places, the steps and the count of tier-2 steps.
func Solve(p *puzzle) (laid []bool, steps []Step, hard int, ok bool) {
	s := newSolver(p)
	ok = s.solve()
	return s.laid, s.steps, s.hard, ok
}
