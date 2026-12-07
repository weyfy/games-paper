package mill

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"testing"

	"gamespaper/kit/duo/duotest"
)

func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	if t := duotest.Ints(v, "takes"); len(t) > 0 {
		return `{"take":` + strconv.Itoa(t[rnd.IntN(len(t))]) + `}`
	}
	var steps [][2]int
	_ = json.Unmarshal(v["steps"], &steps)
	s := steps[rnd.IntN(len(steps))]
	if s[0] < 0 {
		return `{"place":` + strconv.Itoa(s[1]) + `}`
	}
	return `{"move":[` + strconv.Itoa(s[0]) + `,` + strconv.Itoa(s[1]) + `]}`
}

// TestLinked plays linked games of Mill to the end with random legal moves (placing, moving, taking), as the
// room does; the tablet checks each view of each seat. The rule "flying" passes through.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","flying":false}`)
	m.Play(`{"place":0}`)
	m.Hostile()
	n := m.Auto(pick, 1, 600)
	_, p := m.View(0)
	t.Logf("first game: %d more actions, seat 0 %s", n, p.Result)
	m.Again()
	m.Auto(pick, 3, 600)
	if _, err := Def().New([]byte(`{"mode":"linked","level":1}`), nil); err == nil {
		t.Error("new takes a level for a linked game")
	}
}
