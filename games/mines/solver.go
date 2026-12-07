package mines

import "errors"

// The solver that proves a field needs no guess. It sees only what a player sees: the numbers of the open cells,
// the mines it has found itself, and the count of all mines. It never looks at the hidden field to decide.
// Its rules, each one a sure step:
//   - one number: as many hidden neighbours as missing mines means all are mines; no missing mine means all safe;
//   - two numbers that share hidden cells: the shared part holds at least and at most so many mines, which
//     can fix the cells that only one of them touches;
//   - the count of all mines: none left means every hidden cell is safe; as many left as hidden cells means
//     every one is a mine.
// The generator keeps a field only when these rules alone open every safe cell, starting from the first tap.

// board is what the solver knows: num[i] is the number of an open cell, or closed; mine[i] marks a found mine.
type board struct {
	w, h, n int
	num     []int8
	mine    []bool
	nb      [][]int
}

const closed = -1

func neighbours(w, h int) [][]int {
	out := make([][]int, w*h)
	for i := range out {
		x, y := i%w, i/w
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if (dx != 0 || dy != 0) && x+dx >= 0 && x+dx < w && y+dy >= 0 && y+dy < h {
					out[i] = append(out[i], (y+dy)*w+x+dx)
				}
			}
		}
	}
	return out
}

func newBoard(w, h, n int) *board {
	b := &board{w: w, h: h, n: n, num: make([]int8, w*h), mine: make([]bool, w*h), nb: neighbours(w, h)}
	for i := range b.num {
		b.num[i] = closed
	}
	return b
}

// hidden tells whether cell i is neither open nor a found mine.
func (b *board) hidden(i int) bool { return b.num[i] == closed && !b.mine[i] }

// rule is one number's constraint: these hidden cells hold exactly k mines.
type rule struct {
	cells []int
	k     int
}

// rules gives the constraint of every open number that still touches hidden cells, by cell (nil: none).
func (b *board) rules() []*rule {
	out := make([]*rule, len(b.num))
	for i, v := range b.num {
		if v <= 0 {
			continue
		}
		r := &rule{k: int(v)}
		for _, j := range b.nb[i] {
			if b.mine[j] {
				r.k--
			} else if b.num[j] == closed {
				r.cells = append(r.cells, j)
			}
		}
		if len(r.cells) > 0 {
			out[i] = r
		}
	}
	return out
}

// deduce finds the hidden cells that are surely safe and surely mines, from what is open and found. It returns
// ok false when the open numbers contradict each other (they never do for a real field).
func (b *board) deduce() (safe, mines []int, ok bool) {
	mark := make([]int8, len(b.num)) // 1 safe, 2 mine
	set := func(cells []int, m int8) bool {
		for _, c := range cells {
			if mark[c] != 0 && mark[c] != m {
				return false
			}
			mark[c] = m
		}
		return true
	}
	rs := b.rules()
	for _, r := range rs {
		if r == nil {
			continue
		}
		if r.k < 0 || r.k > len(r.cells) {
			return nil, nil, false
		}
		if r.k == 0 && !set(r.cells, 1) || r.k == len(r.cells) && !set(r.cells, 2) {
			return nil, nil, false
		}
	}
	// Pairs of numbers at most two cells apart share hidden cells.
	in := make([]int, len(b.num)) // a stamp per cell: belongs to the rule of a
	stamp := 0
	for a, ra := range rs {
		if ra == nil {
			continue
		}
		stamp++
		for _, c := range ra.cells {
			in[c] = stamp
		}
		ax, ay := a%b.w, a/b.w
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				x, y := ax+dx, ay+dy
				if (dx == 0 && dy == 0) || x < 0 || x >= b.w || y < 0 || y >= b.h {
					continue
				}
				rb := rs[y*b.w+x]
				if rb == nil {
					continue
				}
				var onlyB []int
				shared := 0
				for _, c := range rb.cells {
					if in[c] == stamp {
						shared++
					} else {
						onlyB = append(onlyB, c)
					}
				}
				if shared == 0 {
					continue
				}
				onlyA := len(ra.cells) - shared
				// The shared cells hold at least lo and at most hi mines.
				lo := max(ra.k-onlyA, rb.k-len(onlyB), 0)
				hi := min(ra.k, rb.k, shared)
				if lo > hi {
					return nil, nil, false
				}
				// B's own cells hold rb.k minus the shared mines.
				if rb.k-hi == len(onlyB) && len(onlyB) > 0 && !set(onlyB, 2) {
					return nil, nil, false
				}
				if rb.k-lo == 0 && len(onlyB) > 0 && !set(onlyB, 1) {
					return nil, nil, false
				}
			}
		}
	}
	// The count of all mines.
	left, hid := b.n, 0
	for i := range b.num {
		if b.mine[i] {
			left--
		} else if b.num[i] == closed {
			hid++
		}
	}
	if left < 0 || left > hid {
		return nil, nil, false
	}
	if hid > 0 && (left == 0 || left == hid) {
		m := int8(1)
		if left > 0 {
			m = 2
		}
		for i := range b.num {
			if b.hidden(i) && !set([]int{i}, m) {
				return nil, nil, false
			}
		}
	}
	for i, m := range mark {
		if !b.hidden(i) {
			continue
		}
		switch m {
		case 1:
			safe = append(safe, i)
		case 2:
			mines = append(mines, i)
		}
	}
	return safe, mines, true
}

// count is the number of mines round cell i of a field.
func count(field []bool, nb [][]int, i int) int8 {
	n := int8(0)
	for _, j := range nb[i] {
		if field[j] {
			n++
		}
	}
	return n
}

// open shows cell i of the field on the board; an open 0 opens its neighbours too, as the game does.
// It returns false when i is a mine.
func (b *board) open(field []bool, i int) bool {
	if field[i] {
		return false
	}
	stack := []int{i}
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if b.num[c] != closed || b.mine[c] {
			continue
		}
		b.num[c] = count(field, b.nb, c)
		if b.num[c] == 0 {
			stack = append(stack, b.nb[c]...)
		}
	}
	return true
}

// solved tells whether every safe cell is open.
func (b *board) solved(field []bool) bool {
	for i, m := range field {
		if !m && b.num[i] == closed {
			return false
		}
	}
	return true
}

// Solve plays the field from the first tap with the sure rules only. It returns true when every safe cell opens.
// It reads the field only to show the number of a cell it opens, as the game does; it panics if it ever opens a
// mine, which would be a guess: then it returns an error, which a test reports.
func Solve(w, h int, field []bool, first int) (bool, error) {
	n := 0
	for _, m := range field {
		if m {
			n++
		}
	}
	b := newBoard(w, h, n)
	if !b.open(field, first) {
		return false, errors.New("the first tap is a mine")
	}
	for !b.solved(field) {
		safe, mines, ok := b.deduce()
		if !ok {
			return false, errors.New("the open numbers contradict each other")
		}
		if len(safe) == 0 && len(mines) == 0 {
			return false, nil
		}
		for _, m := range mines {
			if !field[m] {
				return false, errors.New("a found mine is no mine")
			}
			b.mine[m] = true
		}
		for _, s := range safe {
			if !b.open(field, s) {
				return false, errors.New("a safe cell is a mine")
			}
		}
	}
	return true, nil
}
