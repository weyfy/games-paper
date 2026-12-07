package reversi

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"testing"

	"gamespaper/kit/duo/duotest"
)

func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	l := duotest.Ints(v, "legal")
	return `{"play":` + strconv.Itoa(l[rnd.IntN(len(l))]) + `}`
}

// TestLinked plays linked games to the end with random legal moves, as the room does; the tablet checks each
// view of each seat. Then the sides swap.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Play(`{"play":19}`)
	m.Hostile()
	n := m.Auto(pick, 1, 80)
	_, p := m.View(0)
	t.Logf("first game: %d more moves, seat 0 %s", n, p.Result)
	m.Again()
	if m.Mover() != 1 {
		t.Fatal("the other seat moves first in the second game")
	}
	m.Auto(pick, 2, 80)
	if _, err := Def().New([]byte(`{"mode":"linked","level":2}`), nil); err == nil {
		t.Error("new takes a level for a linked game")
	}
}
