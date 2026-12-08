package honeycomb

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var can bool
	_ = json.Unmarshal(v["canSwap"], &can)
	if can && rnd.IntN(2) == 0 {
		return `{"swap":true}`
	}
	cells := duotest.Ints(v, "cells")
	for {
		if i := rnd.IntN(len(cells)); cells[i] == 0 {
			return `{"play":` + strconv.Itoa(i) + `}`
		}
	}
}

// TestLinked plays linked games of Honeycomb to the end with random legal stones and swaps, as the room does; the
// tablet checks each view of each seat. The board size passes through.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","size":7}`)
	m.Play(`{"play":24}`, `{"swap":true}`)
	m.Hostile()
	m.Reload()
	n := m.Auto(pick, 1, 50)
	_, p := m.View(0)
	t.Logf("first game: %d more actions, seat 0 %s", n, p.Result)
	m.Again()
	m.Auto(pick, 3, 50)
	m.Refuse(`{"mode":"linked","level":1}`, `{"mode":"linked","size":8}`, `{"mode":"linked","human":2}`)
}

// Hostile seats: the wrong turn, a wrong type, a huge text, a stone for the other seat, and actions only the
// tablet game has are refused and change nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","size":11}`)
	mover := m.Mover()
	other := 1 - mover
	save := func() string { b, _ := m.G.(interface{ Save() ([]byte, error) }).Save(); return string(b) }
	before := save()
	for _, c := range []struct {
		seat int
		act  string
	}{
		{other, `{"play":5}`},
		{mover, `{"play":"5"}`},
		{mover, `{"play":[5]}`},
		{mover, `{"swap":"yes"}`},
		{mover, `{"swap":true}`}, // nothing to swap
		{mover, `{"play":121}`},
		{mover, `{"play":-1}`},
		{mover, `{"play":` + strings.Repeat("9", 5000) + `}`},
		{mover, `{"say":"` + strings.Repeat("x", 100000) + `"}`},
		{mover, `{"undo":true}`},
		{mover, `{"hint":true}`},
		{mover, `{"again":true}`},
		{-1, `{"play":5}`},
	} {
		if err := m.G.ActFor(c.seat, json.RawMessage(c.act)); err == nil {
			t.Errorf("seat %d: %.60s was taken", c.seat, c.act)
		}
		m.Check()
	}
	if save() != before {
		t.Fatal("a refused action changed the match")
	}
	// The swap belongs to the second seat only.
	m.Play(`{"play":60}`)
	if err := m.G.ActFor(mover, json.RawMessage(`{"swap":true}`)); err == nil {
		t.Error("the first seat swapped its own stone")
	}
}

// Secrecy: Honeycomb hides nothing, so both seats see the same board; a linked view holds no hint.
func TestSecrecy(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","size":9}`)
	m.Auto(pick, 5, 90)
	a, _ := m.View(0)
	b, _ := m.View(1)
	var va, vb map[string]json.RawMessage
	_ = json.Unmarshal(a, &va)
	_ = json.Unmarshal(b, &vb)
	for k := range va {
		if k != "duo" && string(va[k]) != string(vb[k]) {
			t.Errorf("the seats see %s differently", k)
		}
	}
	if string(va["hint"]) != "-2" {
		t.Errorf("a linked view holds a hint: %s", va["hint"])
	}
}
