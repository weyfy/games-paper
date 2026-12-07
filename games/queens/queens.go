// Package queens is the queens puzzle: set n chess queens on an n x n board so that no two attack each other: no
// two share a row, a column or a diagonal. A tap sets a queen or takes it away. Squares under attack show; queens
// that attack each other are marked. Sizes 6 to 10; 8 is the classic eight queens.
//
// Rules source: Wikipedia, "Eight queens puzzle" (92 solutions on 8 x 8, 12 up to turns and mirrors; the counts
// for other sizes are checked by TestSolutionCounts: 4, 40, 92, 352, 724 for 6 to 10).
package queens

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "queens", Title: "Eight queens", Blurb: "Set the queens so that none attacks another.", New: newGame, Load: load}
}

const maxHistory = 2000

type state struct {
	Size    int   `json:"size"`
	Queens  []int `json:"queens"`  // the squares with a queen, row by row, in the order they were set
	History []int `json:"history"` // the square of each tap, for Undo: a tap sets or takes a queen there
	Undos   int   `json:"undos"`
	Hints   int   `json:"hints"`
	hint    int   // the square of the last hint, until the next move
}

func newGame(raw json.RawMessage, _ *rand.Rand) (kit.Game, error) {
	o := struct {
		Size int `json:"size"`
	}{Size: 8}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Size < 6 || o.Size > 10 {
		return nil, kit.Errorf("the size is 6 to 10")
	}
	return &state{Size: o.Size, Queens: []int{}, History: []int{}, hint: -1}, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if g.Size < 6 || g.Size > 10 || g.Undos < 0 || g.Hints < 0 || len(g.History) > maxHistory || len(g.Queens) > g.Size {
		return nil, kit.Errorf("bad file")
	}
	n := g.Size * g.Size
	on := make([]bool, n)
	for _, q := range g.Queens {
		if q < 0 || q >= n || on[q] {
			return nil, kit.Errorf("bad queens")
		}
		on[q] = true
	}
	// Every step of the history must undo to a board of at most n queens.
	count := len(g.Queens)
	for i := len(g.History) - 1; i >= 0; i-- {
		s := g.History[i]
		if s < 0 || s >= n {
			return nil, kit.Errorf("bad history")
		}
		if on[s] {
			count--
		} else {
			count++
		}
		on[s] = !on[s]
		if count > g.Size {
			return nil, kit.Errorf("bad history")
		}
	}
	if g.Queens == nil {
		g.Queens = []int{}
	}
	if g.History == nil {
		g.History = []int{}
	}
	g.hint = -1
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// attacks tells whether queens on squares a and b attack each other.
func (g *state) attacks(a, b int) bool {
	n := g.Size
	ra, ca, rb, cb := a/n, a%n, b/n, b%n
	return a != b && (ra == rb || ca == cb || ra-ca == rb-cb || ra+ca == rb+cb)
}

func (g *state) has(s int) int {
	for k, q := range g.Queens {
		if q == s {
			return k
		}
	}
	return -1
}

// clashes counts the pairs of queens that attack each other.
func (g *state) clashes() int {
	c := 0
	for i, a := range g.Queens {
		for _, b := range g.Queens[i+1:] {
			if g.attacks(a, b) {
				c++
			}
		}
	}
	return c
}

func (g *state) won() bool { return len(g.Queens) == g.Size && g.clashes() == 0 }

// toggle sets a queen on s or takes it away.
func (g *state) toggle(s int) {
	if k := g.has(s); k >= 0 {
		g.Queens = append(g.Queens[:k:k], g.Queens[k+1:]...)
	} else {
		g.Queens = append(g.Queens, s)
	}
}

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
		Tap  *int `json:"tap"`
		Undo bool `json:"undo"`
		Hint bool `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Undo && a.Tap == nil && !a.Hint:
		if len(g.History) == 0 {
			return kit.Errorf("nothing to undo")
		}
		if g.won() {
			return kit.Errorf("solved: tap New for another")
		}
		g.toggle(g.History[len(g.History)-1])
		g.History = g.History[:len(g.History)-1]
		g.Undos++
	case a.Hint && a.Tap == nil:
		if g.won() {
			return kit.Errorf("solved: tap New for another")
		}
		s := g.hintSquare()
		g.tap(s)
		g.Hints++
		g.hint = s
	case a.Tap != nil && !a.Hint:
		s := *a.Tap
		if s < 0 || s >= g.Size*g.Size {
			return kit.Errorf("no such square")
		}
		if g.won() {
			return kit.Errorf("solved: tap New for another")
		}
		if g.has(s) < 0 && len(g.Queens) == g.Size {
			return kit.Errorf("all %d queens are on the board: tap one to take it away first", g.Size)
		}
		g.tap(s)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

func (g *state) tap(s int) {
	g.toggle(s)
	g.History = append(g.History, s)
	if len(g.History) > maxHistory {
		g.History = g.History[1:]
	}
}

// solutions lists every solution of the size: per solution the column of the queen in each row.
func solutions(n int) [][]int {
	var out [][]int
	cols := make([]int, n)
	var place func(r int, used, d1, d2 uint32)
	place = func(r int, used, d1, d2 uint32) {
		if r == n {
			out = append(out, append([]int{}, cols...))
			return
		}
		for c := 0; c < n; c++ {
			if used&(1<<c) != 0 || d1&(1<<(r+c)) != 0 || d2&(1<<(r-c+n)) != 0 {
				continue
			}
			cols[r] = c
			place(r+1, used|1<<c, d1|1<<(r+c), d2|1<<(r-c+n))
		}
	}
	place(0, 0, 0, 0)
	return out
}

// hintSquare picks the solution that keeps the most of the queens on the board. A queen outside it is taken
// away; else the next queen of it, from the top row, is set.
func (g *state) hintSquare() int {
	n := g.Size
	var best []int
	bestKeep := -1
	for _, sol := range solutions(n) {
		keep := 0
		for _, q := range g.Queens {
			if sol[q/n] == q%n {
				keep++
			}
		}
		if keep > bestKeep {
			best, bestKeep = sol, keep
		}
	}
	for _, q := range g.Queens {
		if best[q/n] != q%n {
			return q
		}
	}
	for r, c := range best {
		if g.has(r*n+c) < 0 {
			return r*n + c
		}
	}
	return 0 // not reached: the board is not solved
}

type view struct {
	Size    int    `json:"size"`
	Cells   string `json:"cells"` // per square: 'Q' a queen, 'X' a queen that attacks another, 'a' a free square under attack, '.' free
	Placed  int    `json:"placed"`
	Clashes int    `json:"clashes"`
	Won     bool   `json:"won"`
	CanUndo bool   `json:"canUndo"`
	Hint    int    `json:"hint"`
	Hints   int    `json:"hints"`
	Undos   int    `json:"undos"`
	Status  string `json:"status"`
}

func (g *state) View() any {
	n := g.Size
	c := make([]byte, n*n)
	for s := range c {
		c[s] = '.'
		for _, q := range g.Queens {
			if g.attacks(q, s) {
				c[s] = 'a'
				break
			}
		}
	}
	for _, q := range g.Queens {
		c[q] = 'Q'
		for _, o := range g.Queens {
			if g.attacks(q, o) {
				c[q] = 'X'
			}
		}
	}
	v := view{Size: n, Cells: string(c), Placed: len(g.Queens), Clashes: g.clashes(), Won: g.won(), Hint: g.hint, Hints: g.Hints, Undos: g.Undos}
	v.CanUndo = len(g.History) > 0 && !v.Won
	switch {
	case v.Won:
		v.Status = "Solved: " + strconv.Itoa(n) + " queens, none attacks another."
	case v.Clashes > 0:
		v.Status = "Queens: " + strconv.Itoa(len(g.Queens)) + " of " + strconv.Itoa(n) + ". The crossed queens attack each other."
	default:
		v.Status = "Queens: " + strconv.Itoa(len(g.Queens)) + " of " + strconv.Itoa(n) + ". Tap a free square to set one."
	}
	return v
}
