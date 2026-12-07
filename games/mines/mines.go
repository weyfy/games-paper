// Package mines is the mine-field puzzle: open every cell without a mine. A number tells how many of the eight
// cells round it hold a mine. The field is made at the first tap: that cell and its neighbours hold no mine, so
// the first tap opens an area. The generator keeps a field only when the solver (solver.go) opens every safe
// cell from there by sure steps, so no field ever needs a guess.
//
// Rules source: Wikipedia, "Minesweeper (video game)" (the numbers, flags, the safe first tap, the sizes 9 x 9
// with 10 mines and 16 wide with 40 mines; fields that need no guess). Medium and large here are this game's own.
package mines

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"strings"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "mines", Title: "Mines", Blurb: "Open the field, flag the mines. Never a guess.", New: newGame, Load: load}
}

type size struct{ W, H, Mines int }

// The sizes: cells of about 170, 130 and 100 px upright, so a finger hits them (cell sizes in Page.qml).
var sizes = map[string]size{"small": {9, 9, 10}, "medium": {12, 12, 24}, "large": {16, 14, 44}}

const (
	maxHistory = 600
	maxTries   = 20000 // fields tried before the generator gives up; at the large size about 1 in 4 is kept
)

// step is one move, for Undo: the cells it opened, or the cell whose flag it turned.
type step struct {
	Open []int `json:"open,omitempty"`
	Flag *int  `json:"flag,omitempty"`
}

type state struct {
	Size    string `json:"size"`
	Seed    uint64 `json:"seed"`
	Mines   []int  `json:"mines"` // the mine cells; empty until the first tap
	Cells   string `json:"cells"` // per cell: '.' hidden, 'f' flag, 'o' open
	Boom    int    `json:"boom"`  // the mine that went off, or -1
	Undos   int    `json:"undos"`
	Hints   int    `json:"hints"`
	History []step `json:"history"`
	sz      size
	field   []bool
	nb      [][]int
	hint    int // the cell of the last hint, until the next move
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Size string `json:"size"`
	}{Size: "small"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	sz, ok := sizes[o.Size]
	if !ok {
		return nil, kit.Errorf("unknown size")
	}
	g := &state{Size: o.Size, Seed: rnd.Uint64(), Mines: []int{}, Cells: strings.Repeat(".", sz.W*sz.H), Boom: -1, History: []step{}}
	g.init()
	return g, nil
}

func (g *state) init() {
	g.sz = sizes[g.Size]
	g.nb = neighbours(g.sz.W, g.sz.H)
	g.field = make([]bool, g.sz.W*g.sz.H)
	for _, m := range g.Mines {
		g.field[m] = true
	}
	g.hint = -1
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	sz, ok := sizes[g.Size]
	if !ok {
		return nil, kit.Errorf("bad size")
	}
	n := sz.W * sz.H
	if len(g.Cells) != n || strings.Trim(g.Cells, ".fo") != "" || (len(g.Mines) != 0 && len(g.Mines) != sz.Mines) ||
		len(g.History) > maxHistory || g.Undos < 0 || g.Hints < 0 || g.Boom < -1 || g.Boom >= n {
		return nil, kit.Errorf("bad file")
	}
	seen := make([]bool, n)
	for _, m := range g.Mines {
		if m < 0 || m >= n || seen[m] {
			return nil, kit.Errorf("bad mines")
		}
		seen[m] = true
	}
	g.init()
	if g.Mines == nil {
		g.Mines = []int{}
	}
	if g.History == nil {
		g.History = []step{}
	}
	// Open cells only after the field is made; a mine is open only as the one that went off.
	for i := 0; i < n; i++ {
		if g.Cells[i] == 'o' && (len(g.Mines) == 0 || g.field[i] != (i == g.Boom)) {
			return nil, kit.Errorf("bad cells")
		}
	}
	if g.Boom >= 0 && (g.Cells[g.Boom] != 'o' || !g.field[g.Boom]) {
		return nil, kit.Errorf("bad boom")
	}
	// Every step of the history must undo cleanly: it opened cells that are open, or turned a flag.
	c := []byte(g.Cells)
	for k := len(g.History) - 1; k >= 0; k-- {
		s := g.History[k]
		if (s.Flag == nil) == (len(s.Open) == 0) {
			return nil, kit.Errorf("bad history")
		}
		if s.Flag != nil {
			f := *s.Flag
			if f < 0 || f >= n || c[f] == 'o' {
				return nil, kit.Errorf("bad history")
			}
			c[f] = map[byte]byte{'.': 'f', 'f': '.'}[c[f]]
			continue
		}
		if len(s.Open) > n {
			return nil, kit.Errorf("bad history")
		}
		for _, o := range s.Open {
			if o < 0 || o >= n || c[o] != 'o' {
				return nil, kit.Errorf("bad history")
			}
			c[o] = '.'
		}
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) won() bool {
	if len(g.Mines) == 0 || g.Boom >= 0 {
		return false
	}
	for i := range g.field {
		if !g.field[i] && g.Cells[i] != 'o' {
			return false
		}
	}
	return true
}

func (g *state) over() bool { return g.Boom >= 0 || g.won() }

// generate makes the field for a first tap at cell first: no mine there or round it, and the solver opens it all.
func (g *state) generate(first int) error {
	w, h, n := g.sz.W, g.sz.H, g.sz.Mines
	rnd := kit.Rand(g.Seed, uint64(first))
	ban := make([]bool, w*h)
	ban[first] = true
	for _, j := range g.nb[first] {
		ban[j] = true
	}
	var free []int
	for i := range ban {
		if !ban[i] {
			free = append(free, i)
		}
	}
	field := make([]bool, w*h)
	for try := 0; try < maxTries; try++ {
		rnd.Shuffle(len(free), func(i, j int) { free[i], free[j] = free[j], free[i] })
		clear(field)
		for _, c := range free[:n] {
			field[c] = true
		}
		if ok, err := Solve(w, h, field, first); err == nil && ok {
			g.Mines = g.Mines[:0]
			for i, m := range field {
				if m {
					g.Mines = append(g.Mines, i)
				}
			}
			copy(g.field, field)
			return nil
		}
	}
	return kit.Errorf("no field found: tap again")
}

// reveal opens cell i and, from a 0, its neighbours; flags stay. It returns the cells it opened.
func (g *state) reveal(c []byte, i int) []int {
	var opened []int
	stack := []int{i}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if c[x] != '.' {
			continue
		}
		c[x] = 'o'
		opened = append(opened, x)
		if g.field[x] {
			continue
		}
		if count(g.field, g.nb, x) == 0 {
			stack = append(stack, g.nb[x]...)
		}
	}
	return opened
}

func (g *state) push(s step) {
	g.History = append(g.History, s)
	if len(g.History) > maxHistory {
		g.History = g.History[1:]
	}
}

// openCells opens the given hidden cells as one move. A mine among them goes off, and the move stops there.
func (g *state) openCells(cells []int) {
	c := []byte(g.Cells)
	var opened []int
	for _, i := range cells {
		if c[i] != '.' {
			continue
		}
		if g.field[i] {
			c[i] = 'o'
			opened = append(opened, i)
			g.Boom = i
			break
		}
		opened = append(opened, g.reveal(c, i)...)
	}
	g.Cells = string(c)
	g.push(step{Open: opened})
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
		Open *int `json:"open"`
		Flag *int `json:"flag"`
		Undo bool `json:"undo"`
		Hint bool `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	n := len(g.Cells)
	switch {
	case a.Undo && a.Open == nil && a.Flag == nil && !a.Hint:
		if len(g.History) == 0 {
			return kit.Errorf("nothing to undo")
		}
		s := g.History[len(g.History)-1]
		g.History = g.History[:len(g.History)-1]
		c := []byte(g.Cells)
		if s.Flag != nil {
			c[*s.Flag] = map[byte]byte{'.': 'f', 'f': '.'}[c[*s.Flag]]
		}
		for _, o := range s.Open {
			c[o] = '.'
			if o == g.Boom {
				g.Boom = -1
			}
		}
		g.Cells = string(c)
		g.Undos++
	case a.Hint && a.Open == nil && a.Flag == nil:
		return g.giveHint()
	case a.Open != nil && a.Flag == nil:
		i := *a.Open
		if i < 0 || i >= n {
			return kit.Errorf("no such cell")
		}
		if g.over() {
			return kit.Errorf("the field is done: tap New for another")
		}
		switch g.Cells[i] {
		case 'f':
			return kit.Errorf("a flag guards this cell: switch to Flag and tap it to take the flag away")
		case 'o':
			return g.chord(i)
		}
		if len(g.Mines) == 0 {
			if err := g.generate(i); err != nil {
				return err
			}
		}
		g.openCells([]int{i})
	case a.Flag != nil && a.Open == nil:
		i := *a.Flag
		if i < 0 || i >= n {
			return kit.Errorf("no such cell")
		}
		if g.over() {
			return kit.Errorf("the field is done: tap New for another")
		}
		if g.Cells[i] == 'o' {
			return kit.Errorf("an open cell takes no flag")
		}
		c := []byte(g.Cells)
		c[i] = map[byte]byte{'.': 'f', 'f': '.'}[c[i]]
		g.Cells = string(c)
		g.push(step{Flag: &i})
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// chord: a tap on an open number with as many flags round it opens its other hidden neighbours.
func (g *state) chord(i int) error {
	num := int(count(g.field, g.nb, i))
	flags, hidden := 0, []int{}
	for _, j := range g.nb[i] {
		switch g.Cells[j] {
		case 'f':
			flags++
		case '.':
			hidden = append(hidden, j)
		}
	}
	if num == 0 || len(hidden) == 0 {
		return kit.Errorf("this cell is open")
	}
	if flags != num {
		return kit.Errorf("flag %d mines round this number first, then tap it to open the rest", num)
	}
	g.openCells(hidden)
	return nil
}

// giveHint takes a wrong flag away, or opens a cell that the open numbers prove safe.
func (g *state) giveHint() error {
	if len(g.Mines) == 0 {
		return kit.Errorf("tap any cell first: the first tap is always safe")
	}
	if g.over() {
		return kit.Errorf("the field is done: tap New for another")
	}
	for i := range g.field {
		if g.Cells[i] == 'f' && !g.field[i] {
			c := []byte(g.Cells)
			c[i] = '.'
			g.Cells = string(c)
			g.push(step{Flag: &i})
			g.Hints++
			g.hint = i
			return nil
		}
	}
	cell := g.safeCell()
	g.openCells([]int{cell})
	g.Hints++
	g.hint = cell
	return nil
}

// safeCell is a hidden cell that the open numbers prove safe; the solver finds mines on its own and ignores the
// flags. When the sure rules find none (they always do on a field of this generator), any safe cell.
func (g *state) safeCell() int {
	b := newBoard(g.sz.W, g.sz.H, g.sz.Mines)
	for i := range g.field {
		if g.Cells[i] == 'o' {
			b.num[i] = count(g.field, g.nb, i)
		}
	}
	for {
		safe, mines, ok := b.deduce()
		if !ok || len(safe)+len(mines) == 0 {
			break
		}
		for _, s := range safe {
			if g.Cells[s] == '.' {
				return s
			}
			b.num[s] = count(g.field, g.nb, s) // a flagged safe cell: the solver learns it, the player keeps the flag
		}
		for _, m := range mines {
			b.mine[m] = true
		}
	}
	for i := range g.field {
		if !g.field[i] && g.Cells[i] == '.' {
			return i
		}
	}
	return 0 // not reached: a field that is not won has a hidden safe cell
}

type view struct {
	Size    string `json:"size"`
	W       int    `json:"w"`
	H       int    `json:"h"`
	Mines   int    `json:"mines"`
	Left    int    `json:"left"`  // mines minus flags
	Cells   string `json:"cells"` // per cell: '.' hidden, 'f' flag, '0'-'8' open, '*' a mine shown at the end, 'x' a wrong flag, '!' the mine that went off
	Started bool   `json:"started"`
	Won     bool   `json:"won"`
	Lost    bool   `json:"lost"`
	CanUndo bool   `json:"canUndo"`
	Hint    int    `json:"hint"`
	Hints   int    `json:"hints"`
	Undos   int    `json:"undos"`
	Status  string `json:"status"`
}

func (g *state) View() any {
	v := view{Size: g.Size, W: g.sz.W, H: g.sz.H, Mines: g.sz.Mines, Started: len(g.Mines) > 0, Won: g.won(),
		Lost: g.Boom >= 0, CanUndo: len(g.History) > 0, Hint: g.hint, Hints: g.Hints, Undos: g.Undos}
	c := []byte(g.Cells)
	flags := 0
	for i := range c {
		switch {
		case c[i] == 'f':
			flags++
			if v.Lost && !g.field[i] {
				c[i] = 'x'
			}
		case c[i] == 'o' && i == g.Boom:
			c[i] = '!'
		case c[i] == 'o':
			c[i] = byte('0' + count(g.field, g.nb, i))
		case v.Lost && g.field[i]:
			c[i] = '*'
		case v.Won && g.field[i]:
			c[i] = 'f'
			flags++
		}
	}
	v.Cells = string(c)
	v.Left = g.sz.Mines - flags
	switch {
	case v.Won:
		v.Status = "Field cleared."
	case v.Lost:
		v.Status = "A mine went off. Undo takes the tap back."
	case !v.Started:
		v.Status = "Tap any cell: the first tap is always safe."
	default:
		v.Status = "Mines left: " + strconv.Itoa(v.Left) + "."
	}
	return v
}
