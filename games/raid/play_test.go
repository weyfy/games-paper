package raid

import (
	"context"
	"encoding/json"
	"testing"

	"gamespaper/kit"
)

// newLinked makes a linked game with both set-ups of the plans given, ready to play.
func newLinked(t testing.TB, seed uint64, first int, plan0, plan1 int) *state {
	t.Helper()
	g0, err := newGame(json.RawMessage(`{"mode":"linked","level":2}`), kit.Rand(seed, 1))
	if err != nil {
		t.Fatal(err)
	}
	g := g0.(*state)
	r := kit.Rand(seed, 2)
	g.Setups[0] = quickSetup(0, plan0, r)
	g.Setups[1] = quickSetup(1, plan1, r)
	g.Ready = [2]bool{true, true}
	g.First = first
	g.rebuild()
	return g
}

// selfPlay plays a whole game between two tablet seats of levels lv[0], lv[1]; it returns the winner
// (2 a draw) and the number of moves.
func selfPlay(t testing.TB, g *state, lv [2]int, seed uint64) (int, int) {
	t.Helper()
	r := kit.Rand(seed, 3)
	for g.winner < 0 {
		s := g.turn
		st, _ := choose(context.Background(), g.knowledge(s), lv[s], r.Uint64())
		if err := g.move(s, st.F, st.T); err != nil {
			t.Fatalf("move %d of seat %d refused: %v", len(g.Steps), s, err)
		}
	}
	return g.winner, len(g.Steps)
}
