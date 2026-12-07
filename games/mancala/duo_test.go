package mancala

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"testing"

	"gamespaper/kit/duo/duotest"
)

func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	l := duotest.Ints(v, "legal")
	return `{"sow":` + strconv.Itoa(l[rnd.IntN(len(l))]) + `}`
}

// TestLinked plays linked games of Mancala to the end with random legal sowings; a sowing that ends in the
// store gives the same seat another turn. The tablet checks each view of each seat.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Hostile()
	n := m.Auto(pick, 1, 1000)
	_, p := m.View(0)
	t.Logf("first game: %d sowings, seat 0 %s", n, p.Result)
	m.Reload()
	m.Again()
	m.Auto(pick, 2, 1000)
	m.Refuse(`{"mode":"linked","level":1}`, `{"mode":"linked","size":3}`)
}
