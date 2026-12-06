// Package fifteen is the sliding puzzle: put the tiles in order by sliding them into the gap.
// A tap on any tile in the gap's row or column slides that whole line. Every deal is solvable.
package fifteen

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "fifteen", Title: "Fifteen", Blurb: "Slide the tiles into order. Three sizes.", New: newGame, Load: load}
}

const maxHistory = 2000

type state struct {
	Size    int   `json:"size"`
	Tiles   []int `json:"tiles"` // row by row; 0 is the gap
	Moves   int   `json:"moves"`
	History []int `json:"history"` // where the gap was before each move
}

// Solvable uses the classic rule: count the pairs out of order; on an even width add the gap's row from the bottom.
func Solvable(size int, tiles []int) bool {
	inv := 0
	for i := 0; i < len(tiles); i++ {
		for j := i + 1; j < len(tiles); j++ {
			if tiles[i] != 0 && tiles[j] != 0 && tiles[i] > tiles[j] {
				inv++
			}
		}
	}
	if size%2 == 1 {
		return inv%2 == 0
	}
	gapRow := 0
	for i, t := range tiles {
		if t == 0 {
			gapRow = size - i/size // 1 is the bottom row
		}
	}
	return (inv+gapRow)%2 == 1
}

func solved(tiles []int) bool {
	for i, t := range tiles {
		if t != (i+1)%len(tiles) {
			return false
		}
	}
	return true
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Size int `json:"size"`
	}{Size: 4}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Size < 3 || o.Size > 5 {
		return nil, kit.Errorf("the size is 3, 4 or 5")
	}
	n := o.Size * o.Size
	for {
		t := rnd.Perm(n)
		if Solvable(o.Size, t) && !solved(t) {
			return &state{Size: o.Size, Tiles: t, History: []int{}}, nil
		}
	}
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	n := g.Size * g.Size
	if g.Size < 3 || g.Size > 5 || len(g.Tiles) != n || g.Moves < 0 || len(g.History) > maxHistory {
		return nil, kit.Errorf("bad file")
	}
	seen := make([]bool, n)
	for _, t := range g.Tiles {
		if t < 0 || t >= n || seen[t] {
			return nil, kit.Errorf("bad tiles")
		}
		seen[t] = true
	}
	if !Solvable(g.Size, g.Tiles) {
		return nil, kit.Errorf("the tiles cannot be solved")
	}
	// Every step of the history must undo cleanly.
	c := &state{Size: g.Size, Tiles: append([]int{}, g.Tiles...)}
	for i := len(g.History) - 1; i >= 0; i-- {
		if !c.slide(g.History[i]) {
			return nil, kit.Errorf("bad history")
		}
	}
	if g.History == nil {
		g.History = []int{}
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) gap() int {
	for i, t := range g.Tiles {
		if t == 0 {
			return i
		}
	}
	return -1
}

// slide moves the tiles between the gap and cell p one step towards the gap; p must share the gap's row or column.
func (g *state) slide(p int) bool {
	n, z := g.Size, g.gap()
	if p < 0 || p >= n*n || p == z {
		return false
	}
	step := 0
	switch {
	case p/n == z/n:
		step = 1
		if p < z {
			step = -1
		}
	case p%n == z%n:
		step = n
		if p < z {
			step = -n
		}
	default:
		return false
	}
	for z != p {
		g.Tiles[z] = g.Tiles[z+step]
		z += step
	}
	g.Tiles[p] = 0
	return true
}

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Tap  *int `json:"tap"`
		Undo bool `json:"undo"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Undo:
		if len(g.History) == 0 {
			return kit.Errorf("nothing to undo")
		}
		p := g.History[len(g.History)-1]
		g.History = g.History[:len(g.History)-1]
		g.slide(p)
		g.Moves++
	case a.Tap != nil:
		if solved(g.Tiles) {
			return kit.Errorf("solved: tap New for another")
		}
		z := g.gap()
		if !g.slide(*a.Tap) {
			return kit.Errorf("tap a tile in the gap's row or column")
		}
		g.History = append(g.History, z)
		if len(g.History) > maxHistory {
			g.History = g.History[1:]
		}
		g.Moves++
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

type view struct {
	Size    int    `json:"size"`
	Tiles   []int  `json:"tiles"`
	Solved  bool   `json:"solved"`
	CanUndo bool   `json:"canUndo"`
	Status  string `json:"status"`
}

func (g *state) View() any {
	v := view{Size: g.Size, Tiles: g.Tiles, Solved: solved(g.Tiles), CanUndo: len(g.History) > 0}
	if v.Solved {
		v.Status = "Solved in " + strconv.Itoa(g.Moves) + " moves."
	} else {
		v.Status = "Moves: " + strconv.Itoa(g.Moves) + ". Tap a tile in line with the gap."
	}
	return v
}
