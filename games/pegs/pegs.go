// Package pegs is peg solitaire: a peg jumps over a neighbour, across or down, into the empty hole behind it, and
// the jumped peg comes off. The goal is one peg left. The board is the cross of 33 holes, which starts with
// the middle empty (board.go says why the 37-hole board is not offered). Hint makes one jump from which one peg
// can still be reached; when it finds none, it says how many jumps back it found one.
//
// Rules source: Wikipedia, "Peg solitaire" (the jump, the English board of 33 holes with the middle empty, the
// finish in the middle, the European board of 37 holes that cannot be solved from the middle). The class rule that names the holes where
// the last peg can stand is Conway's (board.go, class).
package pegs

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strconv"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "pegs", Title: "Peg solitaire", Blurb: "Jump pegs off the board until one is left.", New: newGame, Load: load}
}

// hintBudget: positions one hint may look at, twice at most (from here, then back). At most about 0.2 s on a
// desktop core; the tablet's slow core needs about 15 times that, about 3 s (TestHintTime).
const hintBudget = 100000

// move is one jump, by the holes it starts and ends in.
type move struct {
	From int `json:"from"`
	To   int `json:"to"`
}

type state struct {
	Board   string `json:"board"`
	Pegs    []int  `json:"pegs"`    // the holes with a peg, in order
	History []move `json:"history"` // every jump, for Undo
	Undos   int    `json:"undos"`
	Hints   int    `json:"hints"`
	b       *board
	p       uint64
	hint    move // the last hint's jump, until the next move; From -1: none
}

func newGame(raw json.RawMessage, _ *rand.Rand) (kit.Game, error) {
	o := struct {
		Board string `json:"board"`
	}{Board: "cross"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	b, ok := boards[o.Board]
	if !ok {
		return nil, kit.Errorf("the board is cross")
	}
	g := &state{Board: o.Board, History: []move{}, b: b, p: b.full(), hint: move{-1, -1}}
	g.Pegs = g.list()
	return g, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	b, ok := boards[g.Board]
	if !ok || g.Undos < 0 || g.Hints < 0 || len(g.History) >= pegs(b.holes) {
		return nil, kit.Errorf("bad file")
	}
	g.b, g.hint = b, move{-1, -1}
	for _, c := range g.Pegs {
		if !b.has(c) || g.p&(1<<c) != 0 {
			return nil, kit.Errorf("bad pegs")
		}
		g.p |= 1 << c
	}
	if !slices.IsSorted(g.Pegs) {
		return nil, kit.Errorf("bad pegs")
	}
	// The history must lead back to the start, one jump at a time.
	p := g.p
	for i := len(g.History) - 1; i >= 0; i-- {
		j, ok := b.find(g.History[i])
		if !ok || !j.undoable(p) {
			return nil, kit.Errorf("bad history")
		}
		p = j.undo(p)
	}
	if p != b.full() {
		return nil, kit.Errorf("bad history")
	}
	if g.History == nil {
		g.History = []move{}
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) list() []int {
	out := []int{}
	for c := 0; c < side*side; c++ {
		if g.p&(1<<c) != 0 {
			out = append(out, c)
		}
	}
	return out
}

// find is the jump of a move on this board.
func (b *board) find(m move) (jump, bool) {
	for _, j := range b.jumps {
		if j.from == m.From && j.to == m.To {
			return j, true
		}
	}
	return jump{}, false
}

func (j jump) undoable(p uint64) bool {
	return p&(1<<j.to) != 0 && p&(1<<j.from) == 0 && p&(1<<j.over) == 0
}

func (j jump) undo(p uint64) uint64 { return p&^(1<<j.to) | 1<<j.from | 1<<j.over }

func (g *state) over() bool { return !g.b.canMove(g.p) }
func (g *state) won() bool  { return pegs(g.p) == 1 }

func (g *state) apply(j jump) {
	g.p = j.apply(g.p)
	g.Pegs = g.list()
	g.History = append(g.History, move{j.from, j.to})
}

// Act applies one action. A refused action changes nothing: the mark of the last hint stays.
func (g *state) Act(raw json.RawMessage) error {
	hint := g.hint
	g.hint = move{-1, -1}
	err := g.act(raw)
	if err != nil {
		g.hint = hint
	}
	return err
}

func (g *state) act(raw json.RawMessage) error {
	var a struct {
		Jump *move `json:"jump"`
		Undo bool  `json:"undo"`
		Hint bool  `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Undo && a.Jump == nil && !a.Hint:
		if len(g.History) == 0 {
			return kit.Errorf("nothing to undo")
		}
		if g.won() {
			return kit.Errorf("one peg is left: tap New for another game")
		}
		j, _ := g.b.find(g.History[len(g.History)-1])
		g.p = j.undo(g.p)
		g.Pegs = g.list()
		g.History = g.History[:len(g.History)-1]
		g.Undos++
	case a.Hint && a.Jump == nil:
		if g.over() {
			return kit.Errorf("no jump is left: Undo takes jumps back")
		}
		s := newSolver(g.b, g.b.endsTable(), hintBudget)
		ok, sure, j := s.solve(g.p)
		if !ok {
			back, lost := g.backTo(s, sure)
			switch {
			case back < 0:
				return kit.Errorf("hint found no way to one peg in time: undo a few jumps")
			case lost && back == 1:
				return kit.Errorf("one peg can no longer be reached from here: undo 1 jump")
			case lost:
				return kit.Errorf("one peg can no longer be reached from here: undo %d jumps", back)
			case back == 1:
				return kit.Errorf("hint found no way to one peg from here, but one from a jump back: undo 1 jump")
			default:
				return kit.Errorf("hint found no way to one peg from here, but one from %d jumps back: undo %d jumps", back, back)
			}
		}
		g.apply(j)
		g.Hints++
		g.hint = move{j.from, j.to}
	case a.Jump != nil && !a.Hint:
		if g.over() {
			return kit.Errorf("no jump is left: Undo takes jumps back")
		}
		j, ok := g.b.find(*a.Jump)
		if !ok {
			return kit.Errorf("a peg jumps over one neighbour, across or down, into the hole behind it")
		}
		switch {
		case g.p&(1<<j.from) == 0:
			return kit.Errorf("there is no peg to jump")
		case g.p&(1<<j.over) == 0:
			return kit.Errorf("a peg jumps over a peg, not over a hole")
		case g.p&(1<<j.to) != 0:
			return kit.Errorf("the peg must land in an empty hole")
		}
		g.apply(j)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// backTo is how many jumps back a way to one peg is found: -1 when none is found within a second budget. Each
// earlier position gets a slice of it: one that can be solved is mostly solved in few steps, while proving a
// position hopeless can take long. lost tells that every position after the one found is proven hopeless, the
// current one included (sure). The positions proven hopeless stay in the solver's table for the walk back.
func (g *state) backTo(s *solver, sure bool) (back int, lost bool) {
	p := g.p
	total := s.nodes + hintBudget
	lost = sure
	for k := len(g.History) - 1; k >= 0 && s.nodes < total; k-- {
		j, _ := g.b.find(g.History[k])
		p = j.undo(p)
		s.out, s.path = false, s.path[:0]
		s.budget = min(total, s.nodes+hintBudget/6)
		if s.dfs(p) {
			return len(g.History) - k, lost
		}
		lost = lost && !s.out
	}
	return -1, false // the budget ran out (the start itself can always be solved)
}

type view struct {
	Board    string  `json:"board"`
	Cells    string  `json:"cells"` // 7 x 7, row by row: ' ' no hole, '.' an empty hole, 'o' a peg
	Pegs     int     `json:"pegs"`
	Jumps    [][]int `json:"jumps"` // every jump that can be made: [from, over, to]
	Start    int     `json:"start"` // the hole that was empty at the start
	Won      bool    `json:"won"`
	Over     bool    `json:"over"`   // no jump is left
	Centre   bool    `json:"centre"` // won, and the last peg stands in the hole that was empty at the start
	CanUndo  bool    `json:"canUndo"`
	HintFrom int     `json:"hintFrom"`
	HintTo   int     `json:"hintTo"`
	Hints    int     `json:"hints"`
	Undos    int     `json:"undos"`
	Status   string  `json:"status"`
}

func (g *state) View() any {
	c := make([]byte, side*side)
	for i := range c {
		switch {
		case !g.b.has(i):
			c[i] = ' '
		case g.p&(1<<i) != 0:
			c[i] = 'o'
		default:
			c[i] = '.'
		}
	}
	v := view{Board: g.Board, Cells: string(c), Pegs: pegs(g.p), Jumps: [][]int{}, Start: g.b.start, Won: g.won(), Over: g.over(),
		HintFrom: g.hint.From, HintTo: g.hint.To, Hints: g.Hints, Undos: g.Undos}
	for _, j := range g.b.jumps {
		if j.legal(g.p) {
			v.Jumps = append(v.Jumps, []int{j.from, j.over, j.to})
		}
	}
	v.Centre = v.Won && g.p == 1<<g.b.start
	v.CanUndo = len(g.History) > 0 && !v.Won
	left := strconv.Itoa(v.Pegs)
	// The status leaves the hint out: the mark does not outlast a save, the status must. Page.qml names it.
	switch {
	case v.Centre:
		v.Status = "One peg left, in the hole that was empty at the start: the perfect finish."
	case v.Won:
		v.Status = "One peg left: solved."
	case v.Over:
		v.Status = "No jump is left. Pegs left: " + left + "."
	default:
		v.Status = "Pegs left: " + left + ". Tap a peg, then the hole to jump into."
	}
	return v
}
