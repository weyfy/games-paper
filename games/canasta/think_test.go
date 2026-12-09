package canasta

import (
	"context"
	"math/rand/v2"
	"testing"

	"gamespaper/kit/cards"
)

// wrong: a chooser for the tablet whose every action the rules refuse (the test hook of J-8): a discard before
// the draw, a draw after it.
func wrong(k know, _ int, _ *rand.Rand, _ *int) action {
	if k.Step == stepDraw {
		return action{Discard: "K"}
	}
	return action{Draw: true}
}

// thinkOnce runs one job of the tablet's seat with the wrong chooser and tells whether the game moved on.
func thinkOnce(t *testing.T, g *state) bool {
	t.Helper()
	f := g.think(wrong)
	if f == nil {
		t.Fatal("the tablet has nothing to do")
	}
	m := g.Moves
	if apply := f(context.Background()); apply != nil {
		apply()
	}
	return g.Moves == m+1
}

// A refused action of the tablet's own falls back to a legal one: the draw, the take the rules ask for, or the
// cheapest discard.
func TestThinkFallsBack(t *testing.T) {
	tab := func(s setup) *state {
		s.mode, s.turn = cards.Tablet, 1
		return build(t, s)
	}
	g := tab(setup{hands: [2]string{"5S 6S", "KS 4C AH"}, melds: [2]string{"", aMeld}, pile: "6C"})
	if !thinkOnce(t, g) || g.Step != stepMeld || g.Note[1] != "drew 2 cards" {
		t.Fatalf("at the draw: step %s, line %q", g.Step, g.Note[1])
	}
	g = tab(setup{hands: [2]string{"5S 6S", "KS 4C AH"}, melds: [2]string{"", aMeld}, pile: "6C", step: stepMeld})
	if !thinkOnce(t, g) || g.Turn != 0 || g.Note[1] != "discarded a four" {
		t.Fatalf("after the draw: turn %d, line %q", g.Turn, g.Note[1])
	}
	g = tab(setup{hands: [2]string{"5S 6S", "4C 6D"}, melds: [2]string{"", "K:KS KH KD"}, pile: "5C KC", stock: -1})
	if !g.mustTake(1) {
		t.Fatal("the setup asks for no take")
	}
	if !thinkOnce(t, g) || len(g.Pile) != 0 || len(g.Melds[1][0].Cards) != 4 {
		t.Fatalf("with the stock empty: pile %v melds %v", g.Pile, g.Melds[1])
	}
}

// A whole game with a tablet whose own choice is always refused ends: every job moves the game on.
func TestThinkRefusedEnds(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1,"goal":1500}`, 7)
	r := rand.New(rand.NewPCG(7, 1))
	for steps := 0; !g.Over; steps++ {
		if steps > 100_000 {
			t.Fatal("no end")
		}
		switch {
		case g.Step == stepCount:
			act(t, g, 0, `{"next":true}`)
		case g.Turn == 1:
			if !thinkOnce(t, g) {
				t.Fatalf("the tablet's job left the game as it was: step %s", g.Step)
			}
		default:
			act(t, g, 0, actionJSON(decide(g.knowFor(0), 1, r, nil)))
		}
	}
	t.Logf("the game ended after %d hands and %d moves", len(g.List), g.Moves)
}
