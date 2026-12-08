// Package points is a board of named points with neighbours and lines, shared by the old board games that move
// or place pieces on points (Fox and geese, Konane, Honeycomb). A board is a grid of columns and rows with some
// places left out; each point has a name ("a1" at the bottom left), and a step in one of the board's directions
// leads to the next point on that line, or nowhere.
//
// Three shapes:
//   - Cross: the cross of 33 points (a 7 by 7 grid without its four 2 by 2 corners). Lines run across and down
//     through every point, and diagonally through the points whose column and row add up to an even number.
//   - Square: a full grid of w by h points; lines across and down only.
//   - Hex: a rhombus of n by n six-sided cells; each cell touches six others.
//
// The screen draws a board from Places (the drawing grid) and Segments (the lines); shell/PointBoard.qml is its
// QML part.
package points

import (
	"encoding/json"
	"errors"
	"strconv"
)

// A direction is a step on the grid: [column, row].
type Dir [2]int

// The directions of the shapes. Rows count down the screen: row 0 is the top.
var (
	Orth = []Dir{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	Diag = []Dir{{1, 1}, {-1, -1}, {1, -1}, {-1, 1}}
	// HexDirs: the six neighbours of a cell in the rhombus, where each row is shifted half a cell to the right of
	// the one above.
	HexDirs = []Dir{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, -1}, {-1, 1}}
)

// Board is one board. It never changes after it is made.
type Board struct {
	Shape string // "cross", "square" or "hex"
	W, H  int    // the grid's columns and rows
	Dirs  []Dir  // every direction a line may take
	at    [][2]int
	index []int   // grid place (row*W + column) → point, -1 for none
	step  [][]int // step[p][d]: the point one step from p in direction Dirs[d], or -1
	near  [][]int // every point one step away, along a line
	names []string
}

// N is the number of points.
func (b *Board) N() int { return len(b.at) }

// At is the grid place of point p: column, row.
func (b *Board) At(p int) (col, row int) { return b.at[p][0], b.at[p][1] }

// Index is the point at column col and row row, or -1.
func (b *Board) Index(col, row int) int {
	if col < 0 || row < 0 || col >= b.W || row >= b.H {
		return -1
	}
	return b.index[row*b.W+col]
}

// Step is the point one step from p along direction d (an index of Dirs), or -1 when no line goes there.
func (b *Board) Step(p, d int) int { return b.step[p][d] }

// Near lists the points one step from p along a line.
func (b *Board) Near(p int) []int { return b.near[p] }

// Name is the point's name: a column letter and a row number, "a1" at the bottom left.
func (b *Board) Name(p int) string { return b.names[p] }

// Valid tells whether p is a point of the board.
func (b *Board) Valid(p int) bool { return p >= 0 && p < len(b.at) }

// Places lists each point's grid place, [column, row], in point order: the screen draws from it.
func (b *Board) Places() [][2]int { return append([][2]int(nil), b.at...) }

// Segments lists each line between two neighbours once, as [p, q] with p < q.
func (b *Board) Segments() [][2]int {
	var out [][2]int
	for p := range b.at {
		for _, q := range b.near[p] {
			if p < q {
				out = append(out, [2]int{p, q})
			}
		}
	}
	return out
}

// Ray lists the points from p along direction d, p not counted, up to the board's edge.
func (b *Board) Ray(p, d int) []int {
	var out []int
	for q := b.step[p][d]; q >= 0; q = b.step[q][d] {
		out = append(out, q)
	}
	return out
}

// DirOf is the direction d in which q lies on a straight line from p, and the number of steps; -1, 0 when it
// does not.
func (b *Board) DirOf(p, q int) (d, steps int) {
	for d := range b.Dirs {
		for i, r := range b.Ray(p, d) {
			if r == q {
				return d, i + 1
			}
		}
	}
	return -1, 0
}

// build builds a board from the places that hold a point and a rule for which steps form a line.
func build(shape string, w, h int, dirs []Dir, has func(c, r int) bool, joined func(c, r int, d Dir) bool) *Board {
	b := &Board{Shape: shape, W: w, H: h, Dirs: dirs, index: make([]int, w*h)}
	for i := range b.index {
		b.index[i] = -1
	}
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			if has(c, r) {
				b.index[r*w+c] = len(b.at)
				b.at = append(b.at, [2]int{c, r})
				b.names = append(b.names, string(rune('a'+c))+strconv.Itoa(h-r))
			}
		}
	}
	b.step = make([][]int, len(b.at))
	b.near = make([][]int, len(b.at))
	for p, pl := range b.at {
		b.step[p] = make([]int, len(dirs))
		for d, dir := range dirs {
			q := b.Index(pl[0]+dir[0], pl[1]+dir[1])
			if q >= 0 && joined != nil && !joined(pl[0], pl[1], dir) {
				q = -1
			}
			b.step[p][d] = q
			if q >= 0 {
				b.near[p] = append(b.near[p], q)
			}
		}
	}
	return b
}

// Cross is the cross board of 33 points with its diagonal lines.
func Cross() *Board {
	has := func(c, r int) bool { return (c >= 2 && c <= 4) || (r >= 2 && r <= 4) }
	joined := func(c, r int, d Dir) bool {
		if d[0] == 0 || d[1] == 0 {
			return true
		}
		return (c+r)%2 == 0
	}
	return build("cross", 7, 7, append(append([]Dir{}, Orth...), Diag...), has, joined)
}

// Square is a full grid of w by h points with lines across and down.
func Square(w, h int) *Board {
	return build("square", w, h, Orth, func(c, r int) bool { return true }, nil)
}

// Hex is a rhombus of n by n six-sided cells.
func Hex(n int) *Board {
	return build("hex", n, n, HexDirs, func(c, r int) bool { return true }, nil)
}

// Move is a pair of points in a save file, [from, to]. A save is hostile input: unlike a plain [2]int, a Move
// refuses a list of any other length.
type Move [2]int

// UnmarshalJSON reads exactly two numbers.
func (m *Move) UnmarshalJSON(b []byte) error {
	var x []int
	if err := json.Unmarshal(b, &x); err != nil {
		return err
	}
	if len(x) != 2 {
		return errors.New("a move is two points")
	}
	m[0], m[1] = x[0], x[1]
	return nil
}
