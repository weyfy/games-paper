// Package clock is Clock patience: thirteen piles of four cards face down, twelve round a clock and one in its
// middle. Each card turned goes under the hour of its rank, and the top card there is turned next.
// Rules: https://en.wikipedia.org/wiki/Clock_(card_game) (checked 2026-12-07). The deal decides the game:
// one deal in thirteen comes out.
package clock

import (
	"errors"
	"math/rand/v2"
	"strconv"

	"gamespaper/kit"
	"gamespaper/kit/solo"
)

// Pile order: c0..c12 the face-down piles (c0 at one o'clock for aces ... c11 at twelve for queens, c12 the
// middle for kings), u0..u12 the cards turned and placed at each hour, h the card in hand.
const (
	c0    = 0
	u0    = 13
	hand  = 26
	piles = 27
)

var defs = append(append(solo.Names("c", 13, solo.Stock), solo.Names("u", 13, solo.Found)...),
	solo.PileDef{Name: "h", Role: solo.Hand})

// Spec is the game's entry. The engine never looks ahead for a dead end: the end comes as the cards fall.
var Spec = solo.Spec{ID: "clock", Title: "Clock patience",
	Blurb:  "Turn each card to its hour on the clock. Win before the fourth king.",
	Levels: []int{1}, Make: make_, HintBudget: 1}

func Def() kit.Def { return Spec.Def() }

func make_(level int) (solo.Kind, error) {
	if level != 1 {
		return nil, kit.Errorf("clock patience has one level")
	}
	return kind{}, nil
}

type kind struct{}

func (kind) Piles() []solo.PileDef { return defs }
func (kind) Cards() int            { return 52 }
func (kind) Face(c int) int        { return c }

func (kind) Deal(rnd *rand.Rand) solo.Table {
	t := solo.NewTable(piles)
	for i, c := range rnd.Perm(52) {
		t.P[c0+i%13].C = append(t.P[c0+i%13].C, c)
	}
	for i := 0; i < 13; i++ {
		t.P[c0+i].D = 4
	}
	return t
}

func started(t *solo.Table) bool { return len(t.P[hand].C) > 0 || solo.Count(t, u0, hand) > 0 }

func (kind) Moves(t *solo.Table, out []solo.Move) []solo.Move {
	if !started(t) {
		return append(out, solo.Deal)
	}
	if c := t.Top(hand); c >= 0 {
		out = append(out, solo.Move{F: hand, N: 1, T: u0 + solo.Rank(c) - 1})
	}
	return out
}

// Apply: the first move turns the middle pile's top card; every other move puts the card in hand at its
// hour and takes the top face-down card of that hour's pile into the hand.
func (kind) Apply(t *solo.Table, m solo.Move) {
	if m == solo.Deal {
		t.Shift(c0+12, 1, hand)
		t.P[hand].D = 0
		return
	}
	t.Shift(hand, 1, m.T)
	from := c0 + m.T - u0
	if len(t.P[from].C) > 0 {
		t.Shift(from, 1, hand)
		t.P[hand].D = 0
	}
}

func (kind) Won(t *solo.Table) bool { return solo.Count(t, u0, hand) == 52 }

func (k kind) Check(t *solo.Table) error {
	if t.X != 0 || len(t.P[hand].C) > 1 || t.P[hand].D != 0 {
		return errors.New("bad hand")
	}
	for i := 0; i < 13; i++ {
		if p := t.P[c0+i]; p.D != len(p.C) || len(p.C) > 4 {
			return errors.New("bad pile")
		}
		for _, c := range t.P[u0+i].C {
			if solo.Rank(c) != i+1 || t.P[u0+i].D != 0 {
				return errors.New("a card at the wrong hour")
			}
		}
	}
	return nil
}

func (kind) Eval(t *solo.Table) int     { return solo.Count(t, u0, hand) }
func (kind) Progress(t *solo.Table) int { return solo.Count(t, u0, hand) }
func (kind) Home(t *solo.Table) int     { return solo.Count(t, u0, hand) }

func (kind) Status(t *solo.Table, _ int) string {
	return "Turned: " + strconv.Itoa(solo.Count(t, u0, hand)) + " of 52. Kings out: " + strconv.Itoa(len(t.P[u0+12].C)) + " of 4."
}

// FinishMove: "Play all" plays every move to the end, whatever it brings.
func (kind) FinishMove(t *solo.Table, moves []solo.Move) (solo.Move, bool) {
	if len(moves) == 0 {
		return solo.Move{}, false
	}
	return moves[0], true
}
