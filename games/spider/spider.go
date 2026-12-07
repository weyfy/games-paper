// Package spider is Spider patience with two packs: build down in the ten columns, and clear each run of one
// suit from king to ace. Rules: https://en.wikipedia.org/wiki/Spider_(solitaire) (checked 2026-12-07).
// The level is the number of suits: 1 (all spades), 2 (spades and hearts) or 4.
package spider

import (
	"errors"
	"math/rand/v2"
	"strconv"

	"gamespaper/kit"
	"gamespaper/kit/solo"
)

// Pile order: the stock, eight foundations for cleared runs, ten columns.
const (
	stock = 0
	f0    = 1
	t0    = 9
	cols  = 10
	piles = 19
)

var defs = func() []solo.PileDef {
	d := []solo.PileDef{{Name: "s", Role: solo.Stock}}
	d = append(d, solo.Names("f", 8, solo.Found)...)
	return append(d, solo.Names("t", cols, solo.Column)...)
}()

// Spec is the game's entry.
var Spec = solo.Spec{ID: "spider", Title: "Spider",
	Blurb:  "Two packs in ten columns. Build runs from king to ace in one suit.",
	Levels: []int{1, 2, 4}, Make: make_,
	HintBudget: 3000, DeadBudget: 2000}

func Def() kit.Def { return Spec.Def() }

func make_(level int) (solo.Kind, error) {
	if level != 1 && level != 2 && level != 4 {
		return nil, kit.Errorf("spider plays with 1, 2 or 4 suits")
	}
	return kind{suits: level}, nil
}

type kind struct{ suits int }

func (kind) Piles() []solo.PileDef { return defs }
func (kind) Cards() int            { return 104 }

// Face: card c is rank c%13+1 of suit (c/13) mod the number of suits; with two suits, spades and hearts.
func (k kind) Face(c int) int { return (c/13%k.suits)*13 + c%13 }

func (k kind) Deal(rnd *rand.Rand) solo.Table {
	t := solo.NewTable(piles)
	deck := rnd.Perm(104)
	for i := 0; i < 54; i++ {
		col := t0 + i%cols
		t.P[col].C = append(t.P[col].C, deck[i])
	}
	for i := t0; i < t0+cols; i++ {
		t.P[i].D = len(t.P[i].C) - 1
	}
	t.P[stock].C = append(t.P[stock].C, deck[54:]...)
	t.P[stock].D = 50
	return t
}

// run is the number of cards on top of column i that move together: one suit, each one rank lower.
func (k kind) run(t *solo.Table, i int) int {
	p := t.P[i]
	if len(p.C) == 0 {
		return 0
	}
	n := 1
	for j := len(p.C) - 1; j > p.D; j-- {
		a, b := k.Face(p.C[j-1]), k.Face(p.C[j])
		if solo.Suit(a) != solo.Suit(b) || solo.Rank(a) != solo.Rank(b)+1 {
			break
		}
		n++
	}
	return n
}

// canDeal: the stock has cards and no column is empty, unless the columns hold fewer than ten cards in all.
func (k kind) canDeal(t *solo.Table) bool {
	if len(t.P[stock].C) == 0 {
		return false
	}
	if solo.Count(t, t0, t0+cols) < cols {
		return true
	}
	for i := t0; i < t0+cols; i++ {
		if len(t.P[i].C) == 0 {
			return false
		}
	}
	return true
}

func (k kind) Moves(t *solo.Table, out []solo.Move) []solo.Move {
	for a := t0; a < t0+cols; a++ {
		r := k.run(t, a)
		p := t.P[a].C
		for n := r; n >= 1; n-- {
			low := solo.Rank(k.Face(p[len(p)-n]))
			for b := t0; b < t0+cols; b++ {
				if b == a {
					continue
				}
				top := t.Top(b)
				if top < 0 || solo.Rank(k.Face(top)) == low+1 {
					out = append(out, solo.Move{F: a, N: n, T: b})
				}
			}
		}
	}
	if k.canDeal(t) {
		out = append(out, solo.Deal)
	}
	return out
}

func (k kind) Apply(t *solo.Table, m solo.Move) {
	if m == solo.Deal {
		n := min(cols, len(t.P[stock].C))
		for i := 0; i < n; i++ {
			t.Shift(stock, 1, t0+i)
		}
		t.P[stock].D = len(t.P[stock].C)
		for i := t0; i < t0+cols; i++ {
			k.clear(t, i)
		}
		return
	}
	t.Shift(m.F, m.N, m.T)
	t.TurnUp(m.F)
	k.clear(t, m.T)
}

// clear sends a full run, king to ace of one suit, to the first empty foundation and turns up the card under it.
func (k kind) clear(t *solo.Table, i int) {
	if k.run(t, i) < 13 || solo.Rank(k.Face(t.P[i].C[len(t.P[i].C)-13])) != 13 {
		return
	}
	for f := f0; f < f0+8; f++ {
		if len(t.P[f].C) == 0 {
			t.Shift(i, 13, f)
			t.TurnUp(i)
			return
		}
	}
}

func (k kind) home(t *solo.Table) int {
	n := 0
	for f := f0; f < f0+8; f++ {
		if len(t.P[f].C) > 0 {
			n++
		}
	}
	return n
}

func (k kind) Won(t *solo.Table) bool { return k.home(t) == 8 }

func (k kind) Check(t *solo.Table) error {
	if t.P[stock].D != len(t.P[stock].C) || len(t.P[stock].C)%cols != 0 || t.X != 0 {
		return errors.New("bad stock")
	}
	for f := f0; f < f0+8; f++ {
		p := t.P[f]
		if p.D != 0 || (len(p.C) != 0 && len(p.C) != 13) {
			return errors.New("bad foundation")
		}
		for j, c := range p.C {
			a := k.Face(c)
			if solo.Rank(a) != 13-j || solo.Suit(a) != solo.Suit(k.Face(p.C[0])) {
				return errors.New("bad foundation")
			}
		}
	}
	for i := t0; i < t0+cols; i++ {
		if p := t.P[i]; len(p.C) > 0 && p.D >= len(p.C) {
			return errors.New("a column without a card face up")
		}
	}
	return nil
}

// Eval: runs home, cards turned up, empty columns, cards in order on their neighbour.
func (k kind) Eval(t *solo.Table) int {
	v := 400*k.home(t) - 20*solo.Down(t, t0, t0+cols)
	for i := t0; i < t0+cols; i++ {
		p := t.P[i]
		if len(p.C) == 0 {
			v += 15
			continue
		}
		for j := p.D + 1; j < len(p.C); j++ {
			a, b := k.Face(p.C[j-1]), k.Face(p.C[j])
			if solo.Rank(a) == solo.Rank(b)+1 {
				v += 2
				if solo.Suit(a) == solo.Suit(b) {
					v += 4
				}
			}
		}
	}
	return v
}

func (k kind) Progress(t *solo.Table) int {
	return 13*k.home(t) + (50 - len(t.P[stock].C)) + (44 - solo.Down(t, t0, t0+cols))
}

func (k kind) Home(t *solo.Table) int { return 13 * k.home(t) }

func (k kind) Status(t *solo.Table, _ int) string {
	return "Runs home: " + strconv.Itoa(k.home(t)) + " of 8. Deals left: " + strconv.Itoa(len(t.P[stock].C)/cols) + "."
}
