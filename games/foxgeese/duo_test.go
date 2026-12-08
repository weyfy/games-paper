package foxgeese

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var chain bool
	_ = json.Unmarshal(v["chain"], &chain)
	var ms [][2]int
	_ = json.Unmarshal(v["moves"], &ms)
	if chain && rnd.IntN(3) == 0 {
		return `{"stop":true}`
	}
	m := ms[rnd.IntN(len(ms))]
	return `{"move":[` + strconv.Itoa(m[0]) + `,` + strconv.Itoa(m[1]) + `]}`
}

// TestLinked plays linked games of Fox and geese to the end with random legal moves (steps, jumps, stops), as the
// room does; the tablet checks each view of each seat. Another game swaps the sides.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Play(`{"move":[20,13]}`)
	m.Hostile()
	m.Reload()
	n := m.Auto(pick, 1, maxPlies+1)
	_, p := m.View(0)
	t.Logf("first game: %d more actions, seat 0 %s", n, p.Result)
	m.Again()
	m.Auto(pick, 3, maxPlies+1)
	m.Refuse(`{"mode":"linked","level":1}`, `{"mode":"linked","human":2}`, `{"mode":"linked","size":6}`)
}

// Hostile seats: the wrong turn, a wrong type, a huge text, a move for the other seat, and actions only the
// tablet game has are refused and change nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	mover := m.Mover()
	other := 1 - mover
	save := func() string { b, _ := m.G.(interface{ Save() ([]byte, error) }).Save(); return string(b) }
	before := save()
	for _, c := range []struct {
		seat int
		act  string
	}{
		{other, `{"move":[20,13]}`},                               // a goose, by the fox's seat
		{mover, `{"move":[16,9]}`},                                // the fox, by the geese's seat
		{mover, `{"move":"20,13"}`},                               // wrong type
		{mover, `{"move":[20.5,13]}`},                             // wrong type
		{mover, `{"stop":1}`},                                     // wrong type
		{mover, `{"move":[` + strings.Repeat("9", 5000) + `,1]}`}, // huge number
		{mover, `{"say":"` + strings.Repeat("x", 100000) + `"}`},  // huge text
		{mover, `{"undo":true}`},
		{mover, `{"hint":true}`},
		{mover, `{"again":true}`},
		{2, `{"move":[20,13]}`},
	} {
		if err := m.G.ActFor(c.seat, json.RawMessage(c.act)); err == nil {
			t.Errorf("seat %d: %.60s was taken", c.seat, c.act)
		}
		m.Check()
	}
	if save() != before {
		t.Fatal("a refused action changed the match")
	}
}

// Secrecy: Fox and geese hides nothing, so both seats see the same board; a linked view holds no hint.
func TestSecrecy(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Auto(pick, 5, maxPlies+1)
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
	if string(va["hint"]) != "[]" {
		t.Errorf("a linked view holds a hint: %s", va["hint"])
	}
}
