// Package knight is the knight's tour: move a chess knight so that it visits every square of the board once.
// The first tap sets the knight down anywhere; each tap after that moves it one knight's move to a square it has
// not visited. The game tells at once when the knight is stuck, and warns earlier when a square can no longer be
// reached. Hint names a next square from which the tour can still be finished.
//
// Rules source: Wikipedia, "Knight's tour" (open and closed tours; no closed tour on a board with both sides odd,
// so 5 x 5 has open tours only; Warnsdorff's rule: go to the square with the fewest onward moves).
package knight

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "knight", Title: "Knight's tour", Blurb: "Visit every square once with a knight.", New: newGame, Load: load}
}

// hintBudget is how many positions one hint may look at: about 30 ms on a desktop, well under a second on the tablet.
const hintBudget = 60000

type state struct {
	Size  int   `json:"size"`
	Path  []int `json:"path"` // the squares in the order the knight visited them, row by row
	Undos int   `json:"undos"`
	Hints int   `json:"hints"`
	nb    [][]int
	hint  int // the square of the last hint, until the next move
}

func newGame(raw json.RawMessage, _ *rand.Rand) (kit.Game, error) {
	o := struct {
		Size int `json:"size"`
	}{Size: 5}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Size != 5 && o.Size != 6 && o.Size != 8 {
		return nil, kit.Errorf("the size is 5, 6 or 8")
	}
	g := &state{Size: o.Size, Path: []int{}}
	g.init()
	return g, nil
}

func (g *state) init() {
	g.nb = moves(g.Size)
	g.hint = -1
}

// moves lists, per square, the squares a knight's move away.
func moves(n int) [][]int {
	out := make([][]int, n*n)
	for i := range out {
		r, c := i/n, i%n
		for _, d := range [8][2]int{{-2, -1}, {-2, 1}, {-1, -2}, {-1, 2}, {1, -2}, {1, 2}, {2, -1}, {2, 1}} {
			if rr, cc := r+d[0], c+d[1]; rr >= 0 && rr < n && cc >= 0 && cc < n {
				out[i] = append(out[i], rr*n+cc)
			}
		}
	}
	return out
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if g.Size != 5 && g.Size != 6 && g.Size != 8 {
		return nil, kit.Errorf("bad size")
	}
	if g.Undos < 0 || g.Hints < 0 || len(g.Path) > g.Size*g.Size {
		return nil, kit.Errorf("bad file")
	}
	g.init()
	seen := make([]bool, g.Size*g.Size)
	for k, s := range g.Path {
		if s < 0 || s >= len(seen) || seen[s] {
			return nil, kit.Errorf("bad path")
		}
		if k > 0 && !g.isMove(g.Path[k-1], s) {
			return nil, kit.Errorf("bad path")
		}
		seen[s] = true
	}
	if g.Path == nil {
		g.Path = []int{}
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) isMove(a, b int) bool {
	for _, x := range g.nb[a] {
		if x == b {
			return true
		}
	}
	return false
}

func (g *state) visited() []bool {
	v := make([]bool, g.Size*g.Size)
	for _, s := range g.Path {
		v[s] = true
	}
	return v
}

// next lists the free squares a knight's move from the knight.
func (g *state) next(seen []bool) []int {
	if len(g.Path) == 0 {
		return nil
	}
	var out []int
	for _, x := range g.nb[g.Path[len(g.Path)-1]] {
		if !seen[x] {
			out = append(out, x)
		}
	}
	return out
}

func (g *state) won() bool   { return len(g.Path) == g.Size*g.Size }
func (g *state) stuck() bool { return len(g.Path) > 0 && !g.won() && len(g.next(g.visited())) == 0 }

// Act applies one action. A refused action changes nothing: the mark of the last hint stays.
func (g *state) Act(raw json.RawMessage) error {
	hint := g.hint
	g.hint = -1
	err := g.act(raw)
	if err != nil {
		g.hint = hint
	}
	return err
}

func (g *state) act(raw json.RawMessage) error {
	var a struct {
		Go   *int `json:"go"`
		Undo bool `json:"undo"`
		Hint bool `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Undo && a.Go == nil && !a.Hint:
		if len(g.Path) == 0 {
			return kit.Errorf("nothing to undo")
		}
		if g.won() {
			return kit.Errorf("the tour is done: tap New for another")
		}
		g.Path = g.Path[:len(g.Path)-1]
		g.Undos++
	case a.Hint && a.Go == nil:
		if g.won() {
			return kit.Errorf("the tour is done: tap New for another")
		}
		if g.stuck() {
			return kit.Errorf("the knight is stuck: Undo takes moves back")
		}
		s, sure := g.hintSquare()
		if s < 0 {
			back := g.backTo()
			if !sure || back < 0 {
				return kit.Errorf("hint found no way on in time: undo a few moves")
			}
			switch n := len(g.Path) - back; {
			case back == 0:
				return kit.Errorf("no tour starts from this square: Undo, then start on another")
			case n == 1:
				return kit.Errorf("no tour can be finished from here: undo 1 move")
			default:
				return kit.Errorf("no tour can be finished from here: undo %d moves", n)
			}
		}
		g.Path = append(g.Path, s)
		g.Hints++
		g.hint = s
	case a.Go != nil && !a.Hint:
		s := *a.Go
		if s < 0 || s >= g.Size*g.Size {
			return kit.Errorf("no such square")
		}
		if g.won() {
			return kit.Errorf("the tour is done: tap New for another")
		}
		seen := g.visited()
		if seen[s] {
			return kit.Errorf("the knight has been there: each square once")
		}
		if len(g.Path) > 0 && !g.isMove(g.Path[len(g.Path)-1], s) {
			return kit.Errorf("a knight moves two squares one way and one to the side: pick a ringed square")
		}
		g.Path = append(g.Path, s)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// cut finds free squares that a tour can no longer take in: a free square with no way in is cut off; a free square
// with only one way in or out must be the last one, and only one square can be last. It returns those squares
// (nil: no sign of trouble).
func (g *state) cut(seen []bool) []int {
	if len(g.Path) == 0 {
		return nil
	}
	at := g.Path[len(g.Path)-1]
	free := g.Size*g.Size - len(g.Path)
	var zero, one []int
	for s, done := range seen {
		if done {
			continue
		}
		deg := 0
		for _, x := range g.nb[s] {
			if !seen[x] || x == at {
				deg++
			}
		}
		switch {
		case deg == 0:
			zero = append(zero, s)
		case deg == 1 && free > 1:
			one = append(one, s)
		}
	}
	if len(zero) > 0 {
		return zero
	}
	if len(one) > 1 {
		return one
	}
	// The free squares must hang together, by knight's moves, with the knight.
	reach := make([]bool, len(seen))
	stack, n := []int{at}, 0
	reach[at] = true
	for len(stack) > 0 {
		s := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, x := range g.nb[s] {
			if !seen[x] && !reach[x] {
				reach[x] = true
				n++
				stack = append(stack, x)
			}
		}
	}
	if n == free {
		return nil
	}
	var out []int
	for s := range seen {
		if !seen[s] && !reach[s] {
			out = append(out, s)
		}
	}
	return out
}

// searcher looks for a way to finish the tour: Warnsdorff's order first, then back and try the next.
type searcher struct {
	g    *state
	seen []bool
	left *int // positions the search may still look at
	out  bool
}

func (s *searcher) dfs(left int) bool {
	if left == 0 {
		return true
	}
	if *s.left--; *s.left < 0 {
		s.out = true
		return false
	}
	if s.g.cut(s.seen) != nil {
		return false
	}
	for _, x := range s.order() {
		s.seen[x] = true
		s.g.Path = append(s.g.Path, x)
		ok := s.dfs(left - 1)
		s.g.Path = s.g.Path[:len(s.g.Path)-1]
		s.seen[x] = false
		if ok || s.out {
			return ok
		}
	}
	return false
}

// order sorts the next squares by their onward moves, fewest first (Warnsdorff's rule).
func (s *searcher) order() []int {
	nx := s.g.next(s.seen)
	deg := make([]int, len(nx))
	for i, x := range nx {
		for _, y := range s.g.nb[x] {
			if !s.seen[y] {
				deg[i]++
			}
		}
	}
	for i := 1; i < len(nx); i++ {
		for j := i; j > 0 && deg[j] < deg[j-1]; j-- {
			nx[j], nx[j-1], deg[j], deg[j-1] = nx[j-1], nx[j], deg[j-1], deg[j]
		}
	}
	return nx
}

// finishes tells whether the tour can be finished from the path; sure is false when the budget ran out.
func (g *state) finishes(budget *int) (ok, sure bool, next int) {
	c := &state{Size: g.Size, Path: append([]int{}, g.Path...), nb: g.nb}
	s := &searcher{g: c, seen: c.visited(), left: budget}
	left := g.Size*g.Size - len(g.Path)
	if left == 0 {
		return true, true, -1
	}
	if s.g.cut(s.seen) != nil {
		return false, true, -1
	}
	for _, x := range s.order() {
		s.seen[x] = true
		c.Path = append(c.Path, x)
		ok := s.dfs(left - 1)
		c.Path = c.Path[:len(c.Path)-1]
		s.seen[x] = false
		if ok {
			return true, true, x
		}
		if s.out {
			return false, false, -1
		}
	}
	return false, true, -1
}

// hintSquare is the next square of a tour that can be finished: a corner to start with. -1 when there is none;
// sure tells whether that is proved.
func (g *state) hintSquare() (int, bool) {
	if len(g.Path) == 0 {
		return 0, true // a corner starts a tour on every size here
	}
	budget := hintBudget
	ok, sure, next := g.finishes(&budget)
	if ok {
		return next, true
	}
	return -1, sure
}

// backTo is the length of the longest earlier path from which a tour can be finished, -1 when hint cannot tell
// within one more budget.
func (g *state) backTo() int {
	budget := hintBudget
	for k := len(g.Path) - 1; k >= 1; k-- {
		c := &state{Size: g.Size, Path: g.Path[:k], nb: g.nb}
		ok, sure, _ := c.finishes(&budget)
		if ok {
			return k
		}
		if !sure {
			return -1
		}
	}
	return 0
}

type view struct {
	Size    int    `json:"size"`
	Nums    []int  `json:"nums"` // per square: 0 free, else the move number (1 is the start)
	At      int    `json:"at"`   // the knight's square, -1 before the start
	Next    []int  `json:"next"` // the free squares a knight's move away
	Cut     []int  `json:"cut"`  // free squares a tour can no longer take in, when there are any
	Won     bool   `json:"won"`
	Closed  bool   `json:"closed"` // the last square is a knight's move from the first
	Stuck   bool   `json:"stuck"`
	CanUndo bool   `json:"canUndo"`
	Hint    int    `json:"hint"`
	Hints   int    `json:"hints"`
	Undos   int    `json:"undos"`
	Status  string `json:"status"`
}

func (g *state) View() any {
	n := g.Size * g.Size
	seen := g.visited()
	v := view{Size: g.Size, Nums: make([]int, n), At: -1, Next: g.next(seen), Hint: g.hint, Hints: g.Hints, Undos: g.Undos}
	for k, s := range g.Path {
		v.Nums[s] = k + 1
	}
	if v.Next == nil {
		v.Next = []int{}
	}
	v.Cut = g.cut(seen)
	if v.Cut == nil {
		v.Cut = []int{}
	}
	if len(g.Path) > 0 {
		v.At = g.Path[len(g.Path)-1]
	}
	v.Won = g.won()
	v.Closed = v.Won && g.isMove(g.Path[n-1], g.Path[0])
	v.Stuck = g.stuck()
	v.CanUndo = len(g.Path) > 0 && !v.Won
	left := strconv.Itoa(n - len(g.Path))
	switch {
	case len(g.Path) == 0:
		v.Status = "Tap a square to set the knight down."
	case v.Won && v.Closed:
		v.Status = "Tour done, and closed: the last square is a knight's move from the first."
	case v.Won:
		v.Status = "Tour done: every square once."
	case v.Stuck:
		v.Status = "Stuck: no free square a knight's move away. " + left + " left."
	case len(v.Cut) > 0:
		v.Status = "The crossed squares can no longer all be reached. Undo a move or two. " + left + " left."
	default:
		v.Status = "Squares left: " + left + ". Tap a ringed square."
	}
	return v
}
