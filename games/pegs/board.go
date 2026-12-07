package pegs

import (
	"math/bits"
	"sync"
)

// The boards lie on a 7 x 7 grid; cell = row*7 + col. A position is a bit set of the cells that hold a peg.

const side = 7

// board is one shape of holes, with its start and the jumps it allows.
type board struct {
	name  string
	holes uint64 // the cells that are holes
	start int    // the empty hole at the start
	jumps []jump
	syms  [8][side * side]int // the eight turns and mirrors of the grid that keep the board
	once  sync.Once
	table map[uint64]bool // endTable, built on first use
}

// endsTable is the board's endTable, built once.
func (b *board) endsTable() map[uint64]bool {
	b.once.Do(func() { b.table = b.endTable() })
	return b.table
}

// jump: the peg at from jumps over the peg at over into the empty hole at to.
type jump struct{ from, over, to int }

func (j jump) apply(p uint64) uint64 { return p&^(1<<j.from|1<<j.over) | 1<<j.to }

func (j jump) legal(p uint64) bool {
	return p&(1<<j.from) != 0 && p&(1<<j.over) != 0 && p&(1<<j.to) == 0
}

func hole(r, c int) bool {
	return r >= 0 && r < side && c >= 0 && c < side && ((r >= 2 && r <= 4) || (c >= 2 && c <= 4))
}

func makeBoard(name string, extra bool, start int) *board {
	b := &board{name: name, start: start}
	for r := 0; r < side; r++ {
		for c := 0; c < side; c++ {
			corner := (r == 1 || r == 5) && (c == 1 || c == 5)
			if hole(r, c) || (extra && corner) {
				b.holes |= 1 << (r*side + c)
			}
		}
	}
	for i := 0; i < side*side; i++ {
		for _, d := range [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
			r, c := i/side, i%side
			m, t := (r+d[0])*side+c+d[1], (r+2*d[0])*side+c+2*d[1]
			if r+2*d[0] < 0 || r+2*d[0] >= side || c+2*d[1] < 0 || c+2*d[1] >= side {
				continue
			}
			if b.has(i) && b.has(m) && b.has(t) {
				b.jumps = append(b.jumps, jump{i, m, t})
			}
		}
	}
	for s := 0; s < 8; s++ {
		for i := 0; i < side*side; i++ {
			r, c := i/side, i%side
			if s&4 != 0 {
				r, c = c, r
			}
			if s&1 != 0 {
				r = side - 1 - r
			}
			if s&2 != 0 {
				c = side - 1 - c
			}
			b.syms[s][i] = r*side + c
		}
	}
	return b
}

func (b *board) has(i int) bool { return i >= 0 && i < side*side && b.holes&(1<<i) != 0 }

func (b *board) full() uint64 { return b.holes &^ (1 << b.start) }

// The board: the cross of 33 holes, the middle empty at the start. The 37-hole board (makeBoard with extra) is
// not offered: from its middle one peg cannot be reached at all (the class rule leaves no end hole), and from a
// start that can be solved, the hint helped in only 11 of 140 positions of random play within the tablet's time
// (on the cross it jumps or names a way back in 57 of 130). TestClassesAndStarts keeps both facts checked.
var boards = map[string]*board{
	"cross": makeBoard("cross", false, 3*side+3),
}

func pegs(p uint64) int { return bits.OnesCount64(p) }

// canMove tells whether any jump is left.
func (b *board) canMove(p uint64) bool {
	for _, j := range b.jumps {
		if j.legal(p) {
			return true
		}
	}
	return false
}

// key is the smallest of the eight turned and mirrored images of a position: one key for all of them.
func (b *board) key(p uint64) uint64 {
	best := p
	for s := 1; s < 8; s++ {
		var q uint64
		for x := p; x != 0; x &= x - 1 {
			q |= 1 << b.syms[s][bits.TrailingZeros64(x)]
		}
		best = min(best, q)
	}
	return best
}

// class is the position's class after Conway: the parities of the pegs on the three sets of diagonals of
// either direction, up to flipping all three. A jump takes one peg from each of the three sets of one direction
// and adds one, so it flips all three: the class never changes. One peg can only stay on a hole of the start's class.
func (b *board) class(p uint64) int {
	var n [2][3]int
	for x := p; x != 0; x &= x - 1 {
		i := bits.TrailingZeros64(x)
		r, c := i/side, i%side
		n[0][(r+c)%3]++
		n[1][(r-c+side*3)%3]++
	}
	return (n[0][0]+n[0][1])%2 | (n[0][1]+n[0][2])%2<<1 | (n[1][0]+n[1][1])%2<<2 | (n[1][1]+n[1][2])%2<<3
}

// ends are the holes where the last peg can stand, from the start.
func (b *board) ends() []int {
	var out []int
	want := b.class(b.full())
	for i := 0; i < side*side; i++ {
		if b.has(i) && b.class(1<<i) == want {
			out = append(out, i)
		}
	}
	return out
}

// endPegs: the table knows every position of this many pegs or fewer that can end with one peg.
const endPegs = 8

// endTable builds that table. A jump read backwards is a jump on the complement: a position ends with one peg on
// hole f exactly when its complement can be reached from the board full but f. So the table is the complement
// of every position that such a start reaches in endPegs-1 jumps.
func (b *board) endTable() map[uint64]bool {
	good := map[uint64]bool{}
	for _, f := range b.ends() {
		level := map[uint64]bool{b.key(b.holes &^ (1 << f)): true}
		for k := 1; k <= endPegs; k++ {
			for p := range level {
				good[b.key(b.holes&^p)] = true
			}
			if k == endPegs {
				break
			}
			next := map[uint64]bool{}
			for p := range level {
				for _, j := range b.jumps {
					if j.legal(p) {
						next[b.key(j.apply(p))] = true
					}
				}
			}
			level = next
		}
	}
	return good
}

// solver searches for a way to one peg. It remembers the positions it proved hopeless in a fixed table (a lost
// entry only costs time), and stops after budget positions: then it does not know.
type solver struct {
	b      *board
	end    map[uint64]bool
	dead   []uint64 // open addressing by key; 0 is empty
	nodes  int
	budget int
	out    bool // the budget ran out: the answer is not sure
	path   []jump
}

const deadBits = 20 // 1,048,576 entries, 8 MB, for one hint

func newSolver(b *board, end map[uint64]bool, budget int) *solver {
	return &solver{b: b, end: end, dead: make([]uint64, 1<<deadBits), budget: budget}
}

func (s *solver) slot(k uint64) int { return int((k * 0x9E3779B97F4A7C15) >> (64 - deadBits)) }

func (s *solver) isDead(k uint64) bool {
	for i, n := s.slot(k), 0; n < 8; i, n = (i+1)&(1<<deadBits-1), n+1 {
		switch s.dead[i] {
		case k:
			return true
		case 0:
			return false
		}
	}
	return false
}

func (s *solver) markDead(k uint64) {
	i := s.slot(k)
	for n := 0; n < 8; i, n = (i+1)&(1<<deadBits-1), n+1 {
		if s.dead[i] == 0 || s.dead[i] == k {
			s.dead[i] = k
			return
		}
	}
	s.dead[s.slot(k)] = k // the table is crowded here: the new entry pushes an old one out
}

// solve tells whether position p can end with one peg, and the first jump of a way there (only below endPegs
// the way is not followed further). sure is false when the budget ran out first; then ok is false too.
func (s *solver) solve(p uint64) (ok, sure bool, first jump) {
	s.out, s.nodes, s.path = false, 0, s.path[:0]
	if pegs(p) <= endPegs {
		if !s.end[s.b.key(p)] {
			return false, true, jump{}
		}
		if pegs(p) == 1 {
			return true, true, jump{}
		}
		for _, j := range s.b.jumps {
			if j.legal(p) && s.end[s.b.key(j.apply(p))] {
				return true, true, j
			}
		}
	}
	ok = s.dfs(p)
	if ok {
		first = s.path[len(s.path)-1]
	}
	return ok, !s.out, first
}

func (s *solver) dfs(p uint64) bool {
	k := s.b.key(p)
	if pegs(p) <= endPegs {
		return s.end[k]
	}
	if s.isDead(k) {
		return false
	}
	if s.nodes++; s.nodes > s.budget {
		s.out = true
		return false
	}
	for _, j := range s.b.jumps {
		if j.legal(p) && s.dfs(j.apply(p)) {
			s.path = append(s.path, j)
			return true
		}
		if s.out {
			return false
		}
	}
	s.markDead(k)
	return false
}
