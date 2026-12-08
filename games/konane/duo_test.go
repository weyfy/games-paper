package konane

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit/duo/duotest"
)

func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	if r := duotest.Ints(v, "removes"); len(r) > 0 {
		return `{"remove":` + strconv.Itoa(r[rnd.IntN(len(r))]) + `}`
	}
	var js [][2]int
	_ = json.Unmarshal(v["jumps"], &js)
	j := js[rnd.IntN(len(js))]
	return `{"jump":[` + strconv.Itoa(j[0]) + `,` + strconv.Itoa(j[1]) + `]}`
}

// TestLinked plays linked games of Konane to the end with random legal moves, as the room does; the tablet checks
// each view of each seat. The board size passes through; a level does not.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","size":8}`)
	m.Play(`{"remove":0}`)
	m.Hostile()
	m.Reload()
	n := m.Auto(pick, 1, 200)
	_, p := m.View(0)
	t.Logf("first game: %d more actions, seat 0 %s", n, p.Result)
	m.Again()
	m.Auto(pick, 3, 200)
	m.Refuse(`{"mode":"linked","level":1}`, `{"mode":"linked","size":7}`, `{"mode":"linked","human":2}`)
}

// Hostile seats: the wrong turn, a wrong type, a huge text, a move for the other seat, and actions only the
// tablet game has (undo, hint) are refused and change nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	mover := m.Mover()
	other := 1 - mover
	before, _ := m.G.(interface{ Save() ([]byte, error) }).Save()
	for _, c := range []struct {
		seat int
		act  string
	}{
		{other, `{"remove":0}`},                                  // not this seat's turn
		{mover, `{"remove":"0"}`},                                // wrong type
		{mover, `{"remove":true}`},                               // wrong type
		{mover, `{"jump":"a"}`},                                  // wrong type
		{mover, `{"remove":` + strings.Repeat("9", 5000) + `}`},  // huge number
		{mover, `{"say":"` + strings.Repeat("x", 100000) + `"}`}, // huge text
		{mover, `{"remove":1}`},                                  // a stone of the other side
		{mover, `{"undo":true}`},
		{mover, `{"hint":true}`},
		{mover, `{"again":true}`}, // the game is still on
		{2, `{"remove":0}`},
		{-1, `{"remove":0}`},
	} {
		if err := m.G.ActFor(c.seat, json.RawMessage(c.act)); err == nil {
			t.Errorf("seat %d: %.60s was taken", c.seat, c.act)
		}
		m.Check()
	}
	after, _ := m.G.(interface{ Save() ([]byte, error) }).Save()
	if string(before) != string(after) {
		t.Fatal("a refused action changed the match")
	}
}

// Secrecy: Konane hides nothing, so both seats see the same board; neither view holds more than the board, the
// moves and the match.
func TestSecrecy(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Auto(pick, 5, 200)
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
