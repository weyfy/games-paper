package tents

import (
	"encoding/json"
	"fmt"
	"testing"

	"gamespaper/kit"
)

// The hint and the mistake counter stop at the bound Load accepts: a save at the bound, one more hint or
// mistake, and the game's own save still loads.
func TestCountersStopAtTheBound(t *testing.T) {
	g0, err := newGame(json.RawMessage(`{}`), kit.Rand(3, 1))
	if err != nil {
		t.Fatal(err)
	}
	base, _ := g0.Save()
	at := func(field string) kit.Game {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(base, &m); err != nil {
			t.Fatal(err)
		}
		m[field] = maxCount
		b, _ := json.Marshal(m)
		g, err := load(b)
		if err != nil {
			t.Fatalf("a save with %s at the bound: %v", field, err)
		}
		return g
	}
	reload := func(what string, g kit.Game) *state {
		t.Helper()
		b, err := g.Save()
		if err == nil {
			g, err = load(b)
		}
		if err != nil {
			t.Fatalf("%s at the bound: the own save does not load: %v", what, err)
		}
		return g.(*state)
	}

	g := at("hints")
	if err := g.Act(json.RawMessage(`{"hint":true}`)); err != nil {
		t.Fatal(err)
	}
	if s := reload("a hint", g); s.Hints != maxCount {
		t.Errorf("hints %d, want %d", s.Hints, maxCount)
	}

	// A mistake: the first action that counts one on the new game.
	s := g0.(*state)
	var acts []string
	for i := range s.Size * s.Size {
		acts = append(acts, fmt.Sprintf(`{"tent":%d}`, i))
		acts = append(acts, fmt.Sprintf(`{"grass":%d}`, i))
	}
	mistake := ""
	for _, a := range acts {
		f, _ := load(base)
		if f.Act(json.RawMessage(a)) == nil && f.(*state).Mistakes == 1 {
			mistake = a
			break
		}
	}
	if mistake == "" {
		t.Fatal("no action counts a mistake")
	}
	g = at("mistakes")
	if err := g.Act(json.RawMessage(mistake)); err != nil {
		t.Fatal(err)
	}
	if s := reload("a mistake", g); s.Mistakes != maxCount {
		t.Errorf("mistakes %d, want %d", s.Mistakes, maxCount)
	}
}
