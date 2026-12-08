// Package dicecup is Dice cup, a dice thrower for a board game on the table: one to six dice, one tap throws them
// all, a tap on a die holds it for the next throw. It shows the sum and the last five throws. It has no end and
// keeps no records. The dice come from table.Roll, the source of the app's dice games.
package dicecup

import (
	"encoding/json"
	"math/rand/v2"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// Def lists the thrower.
func Def() kit.Def {
	return kit.Def{ID: "dicecup", Title: "Dice cup",
		Blurb: "Throw one to six dice for a game on the table. Tap a die to hold it.",
		New:   newGame, Load: load}
}

const (
	MaxDice  = 6
	keep     = 5 // throws in the list
	maxCount = 1 << 30
)

type state struct {
	Dice   []int   `json:"dice"`   // one per die, 0 before the first throw
	Held   []bool  `json:"held"`   // a held die stays at the next throw
	Last   [][]int `json:"last"`   // the last throws, the newest first
	Throws int     `json:"throws"` // throws so far
	rnd    *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Dice int `json:"dice"`
	}{Dice: 2}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Dice < 1 || o.Dice > MaxDice {
		return nil, kit.Errorf("choose 1 to %d dice", MaxDice)
	}
	return &state{Dice: make([]int, o.Dice), Held: make([]bool, o.Dice), Last: [][]int{}, rnd: rnd}, nil
}

// load reads a saved cup; the file is hostile: every length and number is checked.
func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	n := len(g.Dice)
	bad := kit.Errorf("a broken save")
	if n < 1 || n > MaxDice || len(g.Held) != n || g.Last == nil || len(g.Last) > keep || g.Throws < 0 || g.Throws > maxCount {
		return nil, bad
	}
	for i, x := range g.Dice {
		if x < 0 || x > 6 || g.Held[i] && x == 0 {
			return nil, bad
		}
	}
	for _, t := range g.Last {
		if len(t) < 1 || len(t) > MaxDice {
			return nil, bad
		}
		for _, x := range t {
			if x < 1 || x > 6 {
				return nil, bad
			}
		}
	}
	g.rnd = table.Reseed(g.Throws)
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type view struct {
	Dice   []int  `json:"dice"`
	Held   []bool `json:"held"`
	Sum    int    `json:"sum"`
	Last   []past `json:"last"`
	Throws int    `json:"throws"`
}

type past struct {
	Dice []int `json:"dice"`
	Sum  int   `json:"sum"`
}

func sum(xs []int) int {
	s := 0
	for _, x := range xs {
		s += x
	}
	return s
}

func (g *state) View() any {
	v := view{Dice: append([]int{}, g.Dice...), Held: append([]bool{}, g.Held...), Sum: sum(g.Dice), Last: []past{}, Throws: g.Throws}
	for _, t := range g.Last {
		v.Last = append(v.Last, past{Dice: append([]int{}, t...), Sum: sum(t)})
	}
	return v
}

type action struct {
	Throw bool `json:"throw"`
	Hold  *int `json:"hold"`  // a die by its place: hold it, or let it go
	Count *int `json:"count"` // the number of dice
}

func (g *state) Act(raw json.RawMessage) error {
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	switch {
	case a.Throw && a.Hold == nil && a.Count == nil:
		g.throw()
	case a.Hold != nil && !a.Throw && a.Count == nil:
		i := *a.Hold
		switch {
		case i < 0 || i >= len(g.Dice):
			return kit.Errorf("no such die")
		case g.Dice[i] == 0:
			return kit.Errorf("throw first, then hold a die")
		}
		g.Held[i] = !g.Held[i]
	case a.Count != nil && !a.Throw && a.Hold == nil:
		n := *a.Count
		if n < 1 || n > MaxDice {
			return kit.Errorf("choose 1 to %d dice", MaxDice)
		}
		// The dice that stay keep their faces and holds; new dice are empty until the next throw.
		d, h := make([]int, n), make([]bool, n)
		copy(d, g.Dice)
		copy(h, g.Held)
		g.Dice, g.Held = d, h
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// throw throws every die that is not held; a held die keeps its face. When all are held, all are let go and
// thrown: one tap always throws.
func (g *state) throw() {
	all := true
	for _, h := range g.Held {
		all = all && h
	}
	for i := range g.Dice {
		if all {
			g.Held[i] = false
		}
		if !g.Held[i] {
			g.Dice[i] = table.Roll(g.rnd)
		}
	}
	g.Last = append([][]int{append([]int{}, g.Dice...)}, g.Last...)
	if len(g.Last) > keep {
		g.Last = g.Last[:keep]
	}
	g.Throws = min(g.Throws+1, maxCount)
}
