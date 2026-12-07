// Package pyramid is Pyramid patience: take out pairs that make 13 (a king alone) from a pyramid of 28 cards
// and from the stock. Rules: https://en.wikipedia.org/wiki/Pyramid_(solitaire) (checked 2026-12-07).
// Level 1 is the traditional game: one pass through the stock, and all 52 cards must go out.
// Level 2 is easier: three passes, and clearing the pyramid wins.
package pyramid

import (
	"errors"
	"math/rand/v2"
	"strconv"

	"gamespaper/kit"
	"gamespaper/kit/solo"
)

// Pile order: the stock, the card just drawn, the waste, the out pile, the 28 places of the pyramid
// (row by row from the top; place r*(r+1)/2+j is card j of row r).
const (
	stock = 0
	hand  = 1
	waste = 2
	out   = 3
	p0    = 4
	piles = 32
)

var defs = append([]solo.PileDef{{Name: "s", Role: solo.Stock}, {Name: "h", Role: solo.Hand},
	{Name: "w", Role: solo.Waste}, {Name: "o", Role: solo.Out}}, solo.Names("p", 28, solo.Pyr)...)

// Spec is the game's entry. At level 2, "winnable deals only" is on by default.
var Spec = solo.Spec{ID: "pyramid", Title: "Pyramid",
	Blurb:  "Take out pairs that make 13. A king goes out alone. Clear the pyramid.",
	Levels: []int{1, 2}, Make: make_, SureLevels: []int{2},
	HintBudget: 20000, SureBudget: 20000, SureTotal: 40000}

func Def() kit.Def { return Spec.Def() }

func make_(level int) (solo.Kind, error) {
	if level != 1 && level != 2 {
		return nil, kit.Errorf("pyramid has levels 1 and 2")
	}
	k := kind{passes: 1}
	if level == 2 {
		k = kind{passes: 3, easy: true}
	}
	return k, nil
}

type kind struct {
	passes int
	easy   bool
}

func (kind) Piles() []solo.PileDef { return defs }
func (kind) Cards() int            { return 52 }
func (kind) Face(c int) int        { return c }

func (k kind) Deal(rnd *rand.Rand) solo.Table {
	t := solo.NewTable(piles)
	deck := rnd.Perm(52)
	for i := 0; i < 28; i++ {
		t.P[p0+i].C = append(t.P[p0+i].C, deck[i])
	}
	t.P[stock].C = append(t.P[stock].C, deck[28:]...)
	t.P[stock].D = 24
	return t
}

// row of place i (0..27).
func row(i int) int {
	r := 0
	for (r+1)*(r+2)/2 <= i {
		r++
	}
	return r
}

// free: pyramid place i (0..27) has a card and no card lies on it.
func free(t *solo.Table, i int) bool {
	if len(t.P[p0+i].C) == 0 {
		return false
	}
	r := row(i)
	if r == 6 {
		return true
	}
	j := i - r*(r+1)/2
	a := (r+1)*(r+2)/2 + j
	return len(t.P[p0+a].C) == 0 && len(t.P[p0+a+1].C) == 0
}

// open lists the piles whose top card can be used: free pyramid places, the drawn card, the waste.
func open(t *solo.Table) []int {
	var o []int
	for i := 0; i < 28; i++ {
		if free(t, i) {
			o = append(o, p0+i)
		}
	}
	for _, p := range []int{hand, waste} {
		if len(t.P[p].C) > 0 {
			o = append(o, p)
		}
	}
	return o
}

func (k kind) canDeal(t *solo.Table) bool {
	if len(t.P[stock].C) > 0 {
		return true
	}
	return t.X < k.passes-1 && len(t.P[hand].C)+len(t.P[waste].C) > 0
}

func (k kind) Moves(t *solo.Table, ms []solo.Move) []solo.Move {
	o := open(t)
	for _, a := range o {
		if solo.Rank(t.Top(a)) == 13 {
			ms = append(ms, solo.Move{F: a, N: 1, T: out})
		}
	}
	for _, a := range o {
		for _, b := range o {
			if a != b && solo.Rank(t.Top(a))+solo.Rank(t.Top(b)) == 13 {
				ms = append(ms, solo.Move{F: a, N: 1, T: b})
			}
		}
	}
	if k.canDeal(t) {
		ms = append(ms, solo.Deal)
	}
	return ms
}

func (k kind) Apply(t *solo.Table, m solo.Move) {
	switch {
	case m == solo.Deal && len(t.P[stock].C) == 0:
		// A new pass: the waste and the drawn card turn over into the stock, the first drawn card on top.
		cs := append(append([]int{}, t.P[waste].C...), t.P[hand].C...)
		for i := len(cs) - 1; i >= 0; i-- {
			t.P[stock].C = append(t.P[stock].C, cs[i])
		}
		t.P[waste].C, t.P[hand].C = t.P[waste].C[:0], t.P[hand].C[:0]
		t.P[stock].D = len(t.P[stock].C)
		t.X++
	case m == solo.Deal:
		if len(t.P[hand].C) > 0 {
			t.Shift(hand, 1, waste)
		}
		t.Shift(stock, 1, hand)
		t.P[stock].D = len(t.P[stock].C)
	case m.T == out:
		t.Shift(m.F, 1, out)
	default:
		t.Shift(m.F, 1, out)
		t.Shift(m.T, 1, out)
	}
}

func (k kind) left(t *solo.Table) int { return solo.Count(t, p0, piles) }

func (k kind) Won(t *solo.Table) bool {
	if k.easy {
		return k.left(t) == 0
	}
	return len(t.P[out].C) == 52
}

func (k kind) Check(t *solo.Table) error {
	if t.P[stock].D != len(t.P[stock].C) || t.X < 0 || t.X >= k.passes {
		return errors.New("bad stock")
	}
	for i := hand; i < piles; i++ {
		if t.P[i].D != 0 {
			return errors.New("a card face down")
		}
	}
	if len(t.P[hand].C) > 1 {
		return errors.New("two cards drawn")
	}
	for i := 0; i < 28; i++ {
		if len(t.P[p0+i].C) > 1 {
			return errors.New("bad pyramid")
		}
		// A card can not lie on an empty place: cards go out from the bottom up.
		if r := row(i); r < 6 && len(t.P[p0+i].C) == 0 {
			j := i - r*(r+1)/2
			a := (r+1)*(r+2)/2 + j
			if len(t.P[p0+a].C)+len(t.P[p0+a+1].C) > 0 {
				return errors.New("bad pyramid")
			}
		}
	}
	return nil
}

// Eval: cards out, the pyramid's top rows cleared, stock and passes kept.
func (k kind) Eval(t *solo.Table) int {
	v := 10*len(t.P[out].C) - 4*t.X
	for i := 0; i < 28; i++ {
		if len(t.P[p0+i].C) > 0 {
			v -= 7 - row(i)
		}
	}
	if k.easy {
		v -= 10 * k.left(t)
	}
	return v
}

func (k kind) Progress(t *solo.Table) int { return 0 }
func (k kind) Home(t *solo.Table) int     { return len(t.P[out].C) }

func (k kind) Status(t *solo.Table, _ int) string {
	s := "Pyramid: " + strconv.Itoa(k.left(t)) + " cards. Stock: " + strconv.Itoa(len(t.P[stock].C)) + "."
	if k.passes > 1 {
		s += " Pass " + strconv.Itoa(t.X+1) + " of " + strconv.Itoa(k.passes) + "."
	}
	return s
}

// Key: the piles in play and the pass; the out pile is all the other cards, in any order.
func (k kind) Key(t *solo.Table) string {
	b := make([]byte, 0, 90)
	for i := p0; i < piles; i++ {
		if len(t.P[i].C) > 0 {
			b = append(b, '1')
		} else {
			b = append(b, '0')
		}
	}
	for _, p := range []int{stock, hand, waste} {
		b = append(b, '|')
		for _, c := range t.P[p].C {
			b = append(b, byte(c+40))
		}
	}
	return string(append(b, byte('0'+t.X)))
}
