package chess

import (
	"encoding/json"
	"math/rand/v2"
	"sort"
	"testing"

	"gamespaper/kit/duo/duotest"
)

// pick is a random legal move from the view: queen promotions only, as the page offers by default.
func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var legal map[string][]string
	_ = json.Unmarshal(v["legal"], &legal)
	var from []string
	for f := range legal {
		from = append(from, f)
	}
	sort.Strings(from)
	f := from[rnd.IntN(len(from))]
	t := legal[f][rnd.IntN(len(legal[f]))]
	var promo []string
	_ = json.Unmarshal(v["promo"], &promo)
	u := f + t
	for _, p := range promo {
		if p == u {
			u += "q"
		}
	}
	return `{"move":"` + u + `"}`
}

// TestLinked: a quick mate, then random games to their end by the rules; the tablet checks each view of each
// seat. Clock, draw offers, undo and hints are refused on two devices.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Play(`{"move":"f2f3"}`, `{"move":"e7e5"}`, `{"move":"g2g4"}`)
	m.Hostile()
	for s := 0; s < 2; s++ {
		for _, a := range []string{`{"draw":true}`, `{"flag":true}`} {
			if err := m.G.ActFor(s, json.RawMessage(a)); err == nil {
				t.Fatalf("seat %d may %s", s, a)
			}
		}
	}
	m.Play(`{"move":"d8h4"}`)
	if _, p := m.View(1); p.Result != "win" || p.Status != "You win." {
		t.Fatalf("black mates: %+v", p)
	}
	m.Reload()
	m.Again()
	if m.Mover() != 1 {
		t.Fatal("seat 1 plays white in the second game")
	}
	m.Play(`{"move":"e2e4"}`, `{"resign":true}`)
	if _, p := m.View(1); p.Result != "win" || p.Me != 2 {
		t.Fatalf("black resigned, seat 1 wins: %+v", p)
	}
	for i := 0; i < 3; i++ {
		m.Again()
		n := m.Auto(pick, uint64(i+1), 1300)
		_, p := m.View(0)
		t.Logf("random game %d: %d moves, seat 0 %q", i, n, p.Result)
	}
	m.Refuse(`{"mode":"linked","clock":5}`, `{"mode":"linked","side":"w"}`, `{"mode":"linked","level":2}`)
}
