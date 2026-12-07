// Package freecells is the patience of free cells: all cards face up in eight columns, a few cells that hold
// one card each, and the foundations built up by suit. Rules: the English Wikipedia article on this patience
// under its brand name (checked 2026-12-07); the game's name here is our own, and the brand stays out of the app.
// The level is the number of cells: 4, 3 or 2. A card that no other card can need goes home by itself.
package freecells

import (
	"errors"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"gamespaper/kit"
	"gamespaper/kit/solo"
)

// Spec is the game's entry. Every random deal is searched until one is found that the search can win.
var Spec = solo.Spec{ID: "freecells", Title: "Free cells",
	Blurb:  "Every card face up. Park cards in the cells and sort the suits home.",
	Levels: []int{4, 3, 2}, Make: make_, Always: true,
	HintBudget: 20000, DeadBudget: 3000, SureBudget: 20000, SureTotal: 30000}

func Def() kit.Def { return Spec.Def() }

func make_(level int) (solo.Kind, error) {
	if level < 2 || level > 4 {
		return nil, kit.Errorf("free cells plays with 2, 3 or 4 cells")
	}
	k := kind{cells: level, f0: level, t0: level + 4}
	k.defs = append(solo.Names("c", level, solo.Cell), solo.Names("f", 4, solo.Found)...)
	k.defs = append(k.defs, solo.Names("t", 8, solo.Column)...)
	return k, nil
}

// Pile order: the cells, four foundations (f0 spades, f1 hearts, f2 diamonds, f3 clubs), eight columns.
type kind struct {
	cells, f0, t0 int
	defs          []solo.PileDef
}

func (k kind) Piles() []solo.PileDef { return k.defs }
func (kind) Cards() int              { return 52 }
func (kind) Face(c int) int          { return c }

func (k kind) Deal(rnd *rand.Rand) solo.Table {
	t := solo.NewTable(len(k.defs))
	for i, c := range rnd.Perm(52) {
		col := k.t0 + i%8
		t.P[col].C = append(t.P[col].C, c)
	}
	k.auto(&t)
	return t
}

// fits: card a may lie on card b in a column: one rank lower, the other colour.
func fits(a, b int) bool { return solo.Rank(b) == solo.Rank(a)+1 && solo.Red(a) != solo.Red(b) }

// run is the number of cards on top of column i in order: each one rank lower and of the other colour.
func run(t *solo.Table, i int) int {
	p := t.P[i].C
	if len(p) == 0 {
		return 0
	}
	n := 1
	for j := len(p) - 1; j > 0 && fits(p[j], p[j-1]); j-- {
		n++
	}
	return n
}

func (k kind) free(t *solo.Table) (cells, cols int) {
	for i := 0; i < k.cells; i++ {
		if len(t.P[i].C) == 0 {
			cells++
		}
	}
	for i := k.t0; i < k.t0+8; i++ {
		if len(t.P[i].C) == 0 {
			cols++
		}
	}
	return
}

// fitsHome: card c is the next card of its suit's foundation.
func (k kind) fitsHome(t *solo.Table, c int) bool {
	return len(t.P[k.f0+solo.Suit(c)].C) == solo.Rank(c)-1
}

func (k kind) Moves(t *solo.Table, out []solo.Move) []solo.Move {
	cells, cols := k.free(t)
	// Home first, then column to column, then into a cell.
	for a := 0; a < len(k.defs); a++ {
		if a >= k.f0 && a < k.t0 {
			continue
		}
		if c := t.Top(a); c >= 0 && k.fitsHome(t, c) {
			out = append(out, solo.Move{F: a, N: 1, T: k.f0 + solo.Suit(c)})
		}
	}
	for a := 0; a < len(k.defs); a++ {
		if a >= k.f0 && a < k.t0 || len(t.P[a].C) == 0 {
			continue
		}
		r := 1
		if a >= k.t0 {
			r = run(t, a)
		}
		p := t.P[a].C
		for b := k.t0; b < k.t0+8; b++ {
			if b == a {
				continue
			}
			top := t.Top(b)
			limit := (cells + 1) << cols
			if top < 0 {
				limit = (cells + 1) << (cols - 1)
			}
			for n := min(r, limit); n >= 1; n-- {
				if top < 0 || fits(p[len(p)-n], top) {
					out = append(out, solo.Move{F: a, N: n, T: b})
				}
			}
		}
	}
	for a := k.t0; a < k.t0+8; a++ {
		if len(t.P[a].C) == 0 {
			continue
		}
		for c := 0; c < k.cells; c++ {
			if len(t.P[c].C) == 0 {
				out = append(out, solo.Move{F: a, N: 1, T: c})
			}
		}
	}
	return out
}

func (k kind) Apply(t *solo.Table, m solo.Move) {
	t.Shift(m.F, m.N, m.T)
	k.auto(t)
}

// auto sends home every card that no card left in play can need: an ace or a two, or a card whose two
// lower cards of the other colour are home already.
func (k kind) auto(t *solo.Table) {
	for moved := true; moved; {
		moved = false
		for a := 0; a < len(k.defs); a++ {
			if a >= k.f0 && a < k.t0 {
				continue
			}
			c := t.Top(a)
			if c < 0 || !k.fitsHome(t, c) {
				continue
			}
			r := solo.Rank(c)
			safe := r <= 2
			if !safe {
				safe = true
				for s := 0; s < 4; s++ {
					if solo.Red(s*13) != solo.Red(c) && len(t.P[k.f0+s].C) < r-1 {
						safe = false
					}
				}
			}
			if safe {
				t.Shift(a, 1, k.f0+solo.Suit(c))
				moved = true
			}
		}
	}
}

func (k kind) home(t *solo.Table) int { return solo.Count(t, k.f0, k.t0) }

func (k kind) Won(t *solo.Table) bool { return k.home(t) == 52 }

func (k kind) Check(t *solo.Table) error {
	if t.X != 0 {
		return errors.New("bad counter")
	}
	for i := range t.P {
		if t.P[i].D != 0 {
			return errors.New("a card face down")
		}
		if i < k.cells && len(t.P[i].C) > 1 {
			return errors.New("a cell holds more than one card")
		}
	}
	for s := 0; s < 4; s++ {
		if err := solo.CheckFound(k, t.P[k.f0+s], s); err != nil {
			return err
		}
	}
	return nil
}

// Eval: cards home, free cells and columns, and how deep the next card of each suit lies.
func (k kind) Eval(t *solo.Table) int {
	cells, cols := k.free(t)
	v := 40*k.home(t) + 6*cells + 12*cols
	for s := 0; s < 4; s++ {
		next := s*13 + len(t.P[k.f0+s].C)
		if len(t.P[k.f0+s].C) == 13 {
			continue
		}
		for i := k.t0; i < k.t0+8; i++ {
			p := t.P[i].C
			for j, c := range p {
				if c == next {
					v -= 3 * (len(p) - 1 - j)
				}
			}
		}
	}
	for i := k.t0; i < k.t0+8; i++ {
		p := t.P[i].C
		for j := 1; j < len(p); j++ {
			if fits(p[j], p[j-1]) {
				v += 2
			}
		}
	}
	return v
}

func (k kind) Progress(t *solo.Table) int { return k.home(t) }
func (k kind) Home(t *solo.Table) int     { return k.home(t) }

func (k kind) Status(t *solo.Table, _ int) string {
	cells, _ := k.free(t)
	return "Home: " + strconv.Itoa(k.home(t)) + " of 52. Free cells: " + strconv.Itoa(cells) + " of " + strconv.Itoa(k.cells) + "."
}

// Key: tables that differ only in the order of the cells or of the columns play the same.
func (k kind) Key(t *solo.Table) string {
	var cells []int
	for i := 0; i < k.cells; i++ {
		if c := t.Top(i); c >= 0 {
			cells = append(cells, c)
		}
	}
	slices.Sort(cells)
	cs := make([]string, 0, 8)
	for i := k.t0; i < k.t0+8; i++ {
		var b strings.Builder
		for _, c := range t.P[i].C {
			b.WriteByte(byte(c + 40))
		}
		cs = append(cs, b.String())
	}
	slices.Sort(cs)
	var b strings.Builder
	for _, c := range cells {
		b.WriteByte(byte(c + 40))
	}
	b.WriteByte('|')
	for s := 0; s < 4; s++ {
		b.WriteByte(byte(len(t.P[k.f0+s].C) + 40))
	}
	for _, c := range cs {
		b.WriteByte('|')
		b.WriteString(c)
	}
	return b.String()
}
