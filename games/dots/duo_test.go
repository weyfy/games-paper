package dots

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"testing"

	"gamespaper/kit/duo/duotest"
)

func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var free []int
	for i, d := range duotest.Ints(v, "drawn") {
		if d == 0 {
			free = append(free, i)
		}
	}
	return `{"line":` + strconv.Itoa(free[rnd.IntN(len(free))]) + `}`
}

// TestLinked plays linked games of Dots and boxes on each size to the end with random lines; closing a box
// gives the same seat another line. The tablet checks each view of each seat.
func TestLinked(t *testing.T) {
	for size := 3; size <= 6; size++ {
		m := duotest.New(t, Def(), `{"mode":"linked","size":`+strconv.Itoa(size)+`}`)
		m.Hostile()
		n := m.Auto(pick, uint64(size), 200)
		_, p := m.View(0)
		t.Logf("size %d: %d lines, seat 0 %s", size, n, p.Result)
		m.Reload()
		m.Again()
		m.Auto(pick, uint64(size+10), 200)
	}
	m := duotest.New(t, Def(), `{"mode":"linked","size":3}`)
	m.Refuse(`{"mode":"linked","size":9}`, `{"mode":"linked","level":1}`)
}
