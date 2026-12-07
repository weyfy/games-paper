// Package yukon is Yukon patience: like Solitaire without a stock, and any face-up card moves with all the
// cards on it. Rules: https://en.wikipedia.org/wiki/Yukon_(solitaire) (checked 2026-12-07).
// Level 1 builds down in the other colour (Yukon); level 2 builds down in suit (Russian patience).
package yukon

import (
	"errors"
	"math/rand/v2"
	"strconv"

	"gamespaper/kit"
	"gamespaper/kit/solo"
)

// Pile order: four foundations (f0 spades, f1 hearts, f2 diamonds, f3 clubs), seven columns.
const (
	f0    = 0
	t0    = 4
	piles = 11
)

var defs = append(solo.Names("f", 4, solo.Found), solo.Names("t", 7, solo.Column)...)

// Spec is the game's entry.
var Spec = solo.Spec{ID: "yukon", Title: "Yukon",
	Blurb:  "Solitaire without a stock: any face-up card moves with the cards on it.",
	Levels: []int{1, 2}, Make: make_,
	HintBudget: 10000, DeadBudget: 2000, SureLevels: []int{1}, SureBudget: 10000, SureTotal: 25000}

func Def() kit.Def { return Spec.Def() }

func make_(level int) (solo.Kind, error) {
	if level != 1 && level != 2 {
		return nil, kit.Errorf("yukon has levels 1 and 2")
	}
	return kind{suit: level == 2}, nil
}

type kind struct{ suit bool }

func (kind) Piles() []solo.PileDef { return defs }
func (kind) Cards() int            { return 52 }
func (kind) Face(c int) int        { return c }

// Deal: column i holds i cards face down and five face up; the first column one card face up.
func (k kind) Deal(rnd *rand.Rand) solo.Table {
	t := solo.NewTable(piles)
	deck := rnd.Perm(52)
	n := 0
	for i := 0; i < 7; i++ {
		size := i + 5
		if i == 0 {
			size = 1
		}
		t.P[t0+i].C = append(t.P[t0+i].C, deck[n:n+size]...)
		t.P[t0+i].D = i
		n += size
	}
	return t
}

// fits: card a may lie on card b: one rank lower, the other colour (Russian: the same suit).
func (k kind) fits(a, b int) bool {
	if solo.Rank(b) != solo.Rank(a)+1 {
		return false
	}
	if k.suit {
		return solo.Suit(a) == solo.Suit(b)
	}
	return solo.Red(a) != solo.Red(b)
}

func fitsHome(t *solo.Table, c int) bool { return len(t.P[f0+solo.Suit(c)].C) == solo.Rank(c)-1 }

func (k kind) Moves(t *solo.Table, out []solo.Move) []solo.Move {
	for a := t0; a < t0+7; a++ {
		if c := t.Top(a); c >= 0 && fitsHome(t, c) {
			out = append(out, solo.Move{F: a, N: 1, T: f0 + solo.Suit(c)})
		}
	}
	for a := t0; a < t0+7; a++ {
		p := t.P[a]
		for n := t.Up(a); n >= 1; n-- {
			c := p.C[len(p.C)-n]
			for b := t0; b < t0+7; b++ {
				if b == a {
					continue
				}
				top := t.Top(b)
				if (top < 0 && solo.Rank(c) == 13) || (top >= 0 && k.fits(c, top)) {
					out = append(out, solo.Move{F: a, N: n, T: b})
				}
			}
		}
	}
	// A card may come back from a foundation onto a column.
	for f := f0; f < f0+4; f++ {
		c := t.Top(f)
		if c < 0 {
			continue
		}
		for b := t0; b < t0+7; b++ {
			top := t.Top(b)
			if (top < 0 && solo.Rank(c) == 13) || (top >= 0 && k.fits(c, top)) {
				out = append(out, solo.Move{F: f, N: 1, T: b})
			}
		}
	}
	return out
}

func (k kind) Apply(t *solo.Table, m solo.Move) {
	t.Shift(m.F, m.N, m.T)
	t.TurnUp(m.F)
}

func (k kind) home(t *solo.Table) int { return solo.Count(t, f0, t0) }

func (k kind) Won(t *solo.Table) bool { return k.home(t) == 52 }

func (k kind) Check(t *solo.Table) error {
	if t.X != 0 {
		return errors.New("bad counter")
	}
	for s := 0; s < 4; s++ {
		if err := solo.CheckFound(k, t.P[f0+s], s); err != nil {
			return err
		}
	}
	for i := t0; i < t0+7; i++ {
		if p := t.P[i]; len(p.C) > 0 && p.D >= len(p.C) {
			return errors.New("a column without a card face up")
		}
	}
	return nil
}

// Eval: cards home, cards turned up, cards in order on their neighbour, the next card of each suit near the top.
func (k kind) Eval(t *solo.Table) int {
	v := 30*k.home(t) - 25*solo.Down(t, t0, t0+7)
	for i := t0; i < t0+7; i++ {
		p := t.P[i]
		for j := p.D + 1; j < len(p.C); j++ {
			if k.fits(p.C[j], p.C[j-1]) {
				v += 3
			}
		}
		for j, c := range p.C {
			if fitsHome(t, c) {
				v -= 2 * (len(p.C) - 1 - j)
			}
		}
	}
	return v
}

func (k kind) Progress(t *solo.Table) int { return 24 - solo.Down(t, t0, t0+7) }
func (k kind) Home(t *solo.Table) int     { return k.home(t) }

func (k kind) Status(t *solo.Table, _ int) string {
	return "Home: " + strconv.Itoa(k.home(t)) + " of 52. Face down: " + strconv.Itoa(solo.Down(t, t0, t0+7)) + "."
}
