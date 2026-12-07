// Package golf is Golf patience: seven columns of five cards face up; play their top cards onto the waste,
// one rank higher or lower in any suit. Rules: https://en.wikipedia.org/wiki/Golf_(patience) (checked 2026-12-07).
// Level 1 is the traditional game: no card goes on a king, and an ace does not meet a king.
// Level 2 is easier: the ranks go round, so a king and an ace follow each other.
package golf

import (
	"errors"
	"math/rand/v2"
	"strconv"

	"gamespaper/kit"
	"gamespaper/kit/solo"
)

const (
	stock = 0
	waste = 1
	t0    = 2
	piles = 9
)

var defs = append([]solo.PileDef{{Name: "s", Role: solo.Stock}, {Name: "w", Role: solo.Waste}},
	solo.Names("t", 7, solo.Column)...)

// Spec is the game's entry. At level 2, "winnable deals only" is on by default.
var Spec = solo.Spec{ID: "golf", Title: "Golf",
	Blurb:  "Clear seven columns onto one pile: each card one rank up or down.",
	Levels: []int{1, 2}, Make: make_, SureLevels: []int{2},
	HintBudget: 20000, SureBudget: 20000, SureTotal: 60000}

func Def() kit.Def { return Spec.Def() }

func make_(level int) (solo.Kind, error) {
	if level != 1 && level != 2 {
		return nil, kit.Errorf("golf has levels 1 and 2")
	}
	return kind{round: level == 2}, nil
}

type kind struct{ round bool }

func (kind) Piles() []solo.PileDef { return defs }
func (kind) Cards() int            { return 52 }
func (kind) Face(c int) int        { return c }

func (k kind) Deal(rnd *rand.Rand) solo.Table {
	t := solo.NewTable(piles)
	deck := rnd.Perm(52)
	for i := 0; i < 35; i++ {
		t.P[t0+i%7].C = append(t.P[t0+i%7].C, deck[i])
	}
	t.P[waste].C = append(t.P[waste].C, deck[35])
	t.P[stock].C = append(t.P[stock].C, deck[36:]...)
	t.P[stock].D = 16
	return t
}

// fits: card c may go on the waste's top card w.
func (k kind) fits(c, w int) bool {
	a, b := solo.Rank(c), solo.Rank(w)
	if k.round {
		d := (a - b + 13) % 13
		return d == 1 || d == 12
	}
	return b != 13 && (a == b+1 || a == b-1)
}

func (k kind) Moves(t *solo.Table, out []solo.Move) []solo.Move {
	w := t.Top(waste)
	for i := t0; i < t0+7; i++ {
		if c := t.Top(i); c >= 0 && w >= 0 && k.fits(c, w) {
			out = append(out, solo.Move{F: i, N: 1, T: waste})
		}
	}
	if len(t.P[stock].C) > 0 {
		out = append(out, solo.Deal)
	}
	return out
}

func (k kind) Apply(t *solo.Table, m solo.Move) {
	if m == solo.Deal {
		t.Shift(stock, 1, waste)
		t.P[stock].D = len(t.P[stock].C)
		return
	}
	t.Shift(m.F, 1, waste)
}

func (k kind) left(t *solo.Table) int { return solo.Count(t, t0, t0+7) }

func (k kind) Won(t *solo.Table) bool { return k.left(t) == 0 }

func (k kind) Check(t *solo.Table) error {
	if t.P[stock].D != len(t.P[stock].C) || t.X != 0 || len(t.P[waste].C) == 0 {
		return errors.New("bad stock")
	}
	for i := waste; i < piles; i++ {
		if t.P[i].D != 0 || len(t.P[i].C) > 5 && i >= t0 {
			return errors.New("bad pile")
		}
	}
	return nil
}

// Eval: fewer cards on the table, more cards in the stock, and the deep columns cleared first.
func (k kind) Eval(t *solo.Table) int {
	v := -20*k.left(t) + 6*len(t.P[stock].C)
	for i := t0; i < t0+7; i++ {
		n := len(t.P[i].C)
		v -= n * n
	}
	return v
}

func (k kind) Progress(t *solo.Table) int { return 0 }
func (k kind) Home(t *solo.Table) int     { return 35 - k.left(t) }

func (k kind) Status(t *solo.Table, _ int) string {
	return "On the table: " + strconv.Itoa(k.left(t)) + " cards. Stock: " + strconv.Itoa(len(t.P[stock].C)) + "."
}

// Key: only the column heights, the stock and the waste's top card count; the cards under it are out of play.
func (k kind) Key(t *solo.Table) string {
	b := make([]byte, 0, 10)
	for i := t0; i < t0+7; i++ {
		b = append(b, byte('0'+len(t.P[i].C)))
	}
	return string(append(b, byte(len(t.P[stock].C)+40), byte(t.Top(waste)+40)))
}
