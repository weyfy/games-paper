package tents

// The solver: the rules a person uses, in two tiers. Tier 1 are the plain rules (a cell with no tree beside it is
// grass, a full row is grass, ...). Tier 2 is one "what if": a tent (or grass) in one cell, then tier 1 only, until
// a rule breaks; then the cell holds the other mark. No search: one cell at a time, one step deep.
//
// Every rule only states what holds in every answer. So a puzzle the solver fills completely has exactly one
// answer, and logic alone finds it.

const (
	unknown int8 = 0
	tent    int8 = 1
	grass   int8 = 2
	tree    int8 = 3
)

// Why a step holds: the reason a hint says.
const (
	whyNoTree   = iota // no tree beside the cell
	whyTouch           // a tent touches it
	whyRowFull         // its row has all its tents
	whyColFull         // its column has all its tents
	whyRowNeeds        // its row needs a tent in every free cell
	whyColNeeds        // its column needs a tent in every free cell
	whyTreeOne         // a tree has no other free cell beside it
	whyIfTent          // a tent here breaks a rule (tier 2)
	whyIfGrass         // grass here breaks a rule (tier 2)
	whyCount
)

var reasons = [whyCount]string{
	"No tree stands beside this cell, so it is grass.",
	"A tent touches this cell, so it is grass.",
	"This row has all its tents, so the cell is grass.",
	"This column has all its tents, so the cell is grass.",
	"This row needs a tent in every free cell.",
	"This column needs a tent in every free cell.",
	"A tree here has no other free cell beside it, so its tent stands here.",
	"A tent here would leave a row, a column or a tree without room.",
	"Without a tent here, a row, a column or a tree could not be met.",
}

// Step is one deduction: cell I gets mark V, for reason Why.
type Step struct {
	I, Why int
	V      int8
}

type puzzle struct {
	n          int
	trees      []bool
	rows, cols []int
}

type solver struct {
	p     *puzzle
	cell  []int8
	steps []Step
	hard  int // tier-2 steps
	log   bool
}

func newSolver(p *puzzle) *solver {
	s := &solver{p: p, cell: make([]int8, p.n*p.n), log: true}
	for i, t := range p.trees {
		if t {
			s.cell[i] = tree
		}
	}
	return s
}

func (s *solver) set(i int, v int8, why int) {
	s.cell[i] = v
	if s.log {
		s.steps = append(s.steps, Step{I: i, V: v, Why: why})
	}
}

// orth calls f for each cell beside i, across or down.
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

// around calls f for each of the up to eight cells round i.
func around(n, i int, f func(j int)) {
	r, c := i/n, i%n
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if (dr != 0 || dc != 0) && r+dr >= 0 && r+dr < n && c+dc >= 0 && c+dc < n {
				f((r+dr)*n + c + dc)
			}
		}
	}
}

// line gives the cells of row k (col false) or column k.
func line(n, k int, col bool) []int {
	out := make([]int, n)
	for x := 0; x < n; x++ {
		if col {
			out[x] = x*n + k
		} else {
			out[x] = k*n + x
		}
	}
	return out
}

// tier1 applies one plain rule; false when none applies.
func (s *solver) tier1() bool {
	n := s.p.n
	for i, v := range s.cell {
		if v != unknown {
			continue
		}
		near := false
		orth(n, i, func(j int) { near = near || s.cell[j] == tree })
		if !near {
			s.set(i, grass, whyNoTree)
			return true
		}
		touch := false
		around(n, i, func(j int) { touch = touch || s.cell[j] == tent })
		if touch {
			s.set(i, grass, whyTouch)
			return true
		}
	}
	for k := 0; k < n; k++ {
		for _, col := range []bool{false, true} {
			need := s.p.rows[k]
			if col {
				need = s.p.cols[k]
			}
			tents, free := 0, 0
			for _, i := range line(n, k, col) {
				switch s.cell[i] {
				case tent:
					tents++
				case unknown:
					free++
				}
			}
			if free == 0 {
				continue
			}
			if tents == need {
				for _, i := range line(n, k, col) {
					if s.cell[i] == unknown {
						s.set(i, grass, map[bool]int{false: whyRowFull, true: whyColFull}[col])
						return true
					}
				}
			}
			if free == need-tents {
				for _, i := range line(n, k, col) {
					if s.cell[i] == unknown {
						s.set(i, tent, map[bool]int{false: whyRowNeeds, true: whyColNeeds}[col])
						return true
					}
				}
			}
		}
	}
	for t, v := range s.cell {
		if v != tree {
			continue
		}
		free, tents, last := 0, 0, -1
		orth(n, t, func(j int) {
			switch s.cell[j] {
			case unknown:
				free++
				last = j
			case tent:
				tents++
			}
		})
		if free == 1 && tents == 0 {
			s.set(last, tent, whyTreeOne)
			return true
		}
	}
	return false
}

// broken: a rule can no longer be met.
func (s *solver) broken() bool {
	n := s.p.n
	for i, v := range s.cell {
		if v != tent {
			continue
		}
		bad := false
		around(n, i, func(j int) { bad = bad || s.cell[j] == tent })
		if bad {
			return true
		}
	}
	for k := 0; k < n; k++ {
		for _, col := range []bool{false, true} {
			need := s.p.rows[k]
			if col {
				need = s.p.cols[k]
			}
			tents, free := 0, 0
			for _, i := range line(n, k, col) {
				switch s.cell[i] {
				case tent:
					tents++
				case unknown:
					free++
				}
			}
			if tents > need || tents+free < need {
				return true
			}
		}
	}
	return !s.matchable()
}

// matchable: every tree can still get a tent of its own (tent or free cell beside it), and every tent can still
// get a tree of its own. By a theorem of Mendelsohn and Dulmage, both together give one pairing that does both.
func (s *solver) matchable() bool {
	n := s.p.n
	var trees, tents []int
	for i, v := range s.cell {
		switch v {
		case tree:
			trees = append(trees, i)
		case tent:
			tents = append(tents, i)
		}
	}
	// Trees to tent-or-free cells.
	if !match(trees, func(i int, f func(int)) {
		orth(n, i, func(j int) {
			if s.cell[j] == tent || s.cell[j] == unknown {
				f(j)
			}
		})
	}) {
		return false
	}
	// Tents to trees.
	return match(tents, func(i int, f func(int)) {
		orth(n, i, func(j int) {
			if s.cell[j] == tree {
				f(j)
			}
		})
	})
}

// match: every left item gets its own partner (Kuhn's augmenting paths).
func match(left []int, adj func(i int, f func(int))) bool {
	owner := map[int]int{} // partner → index in left
	var try func(k int, seen map[int]bool) bool
	try = func(k int, seen map[int]bool) bool {
		ok := false
		adj(left[k], func(j int) {
			if ok || seen[j] {
				return
			}
			seen[j] = true
			o, taken := owner[j]
			if !taken || try(o, seen) {
				owner[j] = k
				ok = true
			}
		})
		return ok
	}
	for k := range left {
		if !try(k, map[int]bool{}) {
			return false
		}
	}
	return true
}

// settle runs tier 1 to its end; true when a rule broke.
func (s *solver) settle() bool {
	for s.tier1() {
		if s.broken() {
			return true
		}
	}
	return s.broken()
}

// tier2 tries one what-if on each free cell in order; true when it fixed one cell.
func (s *solver) tier2() bool {
	for i, v := range s.cell {
		if v != unknown {
			continue
		}
		for _, try := range []int8{tent, grass} {
			t := &solver{p: s.p, cell: append([]int8(nil), s.cell...)}
			t.cell[i] = try
			if t.settle() {
				if try == tent {
					s.set(i, grass, whyIfTent)
				} else {
					s.set(i, tent, whyIfGrass)
				}
				s.hard++
				return true
			}
		}
	}
	return false
}

// solve runs both tiers; true when every cell is fixed and the grid meets every rule.
func (s *solver) solve() bool {
	if s.broken() {
		return false
	}
	for {
		if s.tier1() {
			if s.broken() {
				return false
			}
			continue
		}
		if !s.tier2() {
			break
		}
		if s.broken() {
			return false
		}
	}
	for _, v := range s.cell {
		if v == unknown {
			return false
		}
	}
	return !s.broken()
}

// Solve gives the answer (tent or grass per cell, tree for trees), the steps and the count of tier-2 steps.
func Solve(p *puzzle) (cells []int8, steps []Step, hard int, ok bool) {
	s := newSolver(p)
	ok = s.solve()
	return s.cell, s.steps, s.hard, ok
}
