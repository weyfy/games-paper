package draughts

import (
	"encoding/json"
	"math/rand/v2"
	"testing"

	"gamespaper/kit/duo/duotest"
)

func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var moves [][]int
	_ = json.Unmarshal(v["moves"], &moves)
	b, _ := json.Marshal(map[string][]int{"move": moves[rnd.IntN(len(moves))]})
	return string(b)
}

// TestLinked plays linked games of Draughts to the end with random legal turns under both rule sets; the tablet
// checks each view of each seat.
func TestLinked(t *testing.T) {
	for i, rules := range []string{"german", "english"} {
		m := duotest.New(t, Def(), `{"mode":"linked","rules":"`+rules+`"}`)
		m.Hostile()
		n := m.Auto(pick, uint64(i+1), 2000)
		_, p := m.View(0)
		t.Logf("%s: %d turns, seat 0 %s", rules, n, p.Result)
		m.Reload()
		m.Again()
		if m.Mover() != 1 {
			t.Fatal("the other seat moves first in the second game")
		}
		m.Auto(pick, uint64(i+7), 2000)
	}
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Refuse(`{"mode":"linked","rules":"french"}`, `{"mode":"linked","level":1}`, `{"mode":"linked","human":2}`)
}
