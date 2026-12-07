package fiverow

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"testing"

	"gamespaper/kit/duo/duotest"
)

func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var free []int
	for i, c := range duotest.Ints(v, "cells") {
		if c == 0 {
			free = append(free, i)
		}
	}
	return `{"play":` + strconv.Itoa(free[rnd.IntN(len(free))]) + `}`
}

// TestLinked plays linked games on both boards to the end with random stones; the tablet checks each view of
// each seat.
func TestLinked(t *testing.T) {
	for i, size := range []string{"15", "3"} {
		m := duotest.New(t, Def(), `{"mode":"linked","size":`+size+`}`)
		m.Play(`{"play":4}`)
		m.Hostile()
		n := m.Auto(pick, uint64(i+1), 300)
		_, p := m.View(0)
		t.Logf("size %s: %d more stones, seat 0 %s", size, n, p.Result)
		m.Reload()
		m.Again()
		m.Auto(pick, uint64(i+5), 300)
	}
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Refuse(`{"mode":"linked","size":4}`, `{"mode":"linked","level":1}`)
}
