package seabattle

import (
	"encoding/json"
	"strings"
	"testing"
)

func viewJSON(g *state, seat int) json.RawMessage {
	b, _ := json.Marshal(g.ViewFor(seat))
	return b
}

// Every view a real game makes passes the check, for both seats and in every phase.
func TestRealViewsPassTheCheck(t *testing.T) {
	for seed := uint64(1); seed <= 10; seed++ {
		g := mk(t, `{"mode":"linked"}`, seed)
		check := func() {
			t.Helper()
			for s := 0; s < 2; s++ {
				if err := CheckView(viewJSON(g, s)); err != nil {
					t.Fatalf("seed %d seat %d: %v\n%s", seed, s, err, viewJSON(g, s))
				}
			}
		}
		check()
		placeFixed(t, g, 0)
		check()
		act(t, g, 1, `{"random":true}`)
		act(t, g, 0, `{"ready":true}`)
		check()
		act(t, g, 1, `{"ready":true}`)
		next := [2]int{}
		for k := 0; k < 400 && g.winner < 0; k++ {
			s := g.turn
			cell := next[s]
			next[s]++
			if s == 1 {
				cell = fixedCells[min(cell, len(fixedCells)-1)]
			}
			g.ActFor(s, json.RawMessage(`{"shot":`+itoa(cell)+`}`))
			check()
		}
		if g.winner < 0 {
			t.Fatalf("seed %d: no end", seed)
		}
		check()
	}
	tab := mk(t, `{"mode":"tablet","level":3}`, 7)
	if err := CheckView(viewJSON(tab, 0)); err != nil {
		t.Fatal(err)
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// Views of the wrong shape are refused (review S2).
func TestBadViewsFailTheCheck(t *testing.T) {
	good := viewJSON(mk(t, `{"mode":"linked"}`, 1), 0)
	with := func(key, val string) json.RawMessage {
		var m map[string]json.RawMessage
		json.Unmarshal(good, &m)
		if val == "" {
			delete(m, key)
		} else {
			m[key] = json.RawMessage(val)
		}
		b, _ := json.Marshal(m)
		return b
	}
	ships := `[` + strings.TrimSuffix(strings.Repeat(`{"len":1,"at":-1,"dir":0,"sunk":false},`, 11), ",") + `]`
	for name, v := range map[string]json.RawMessage{
		"long ship":      with("ships", `[{"len":1000000000,"at":0,"dir":0,"sunk":false}]`),
		"ship of 0":      with("ships", `[{"len":0,"at":0,"dir":0,"sunk":false}]`),
		"11 ships":       with("ships", ships),
		"ship at 100":    with("ships", `[{"len":2,"at":100,"dir":0,"sunk":false}]`),
		"ship at -2":     with("ships", `[{"len":2,"at":-2,"dir":0,"sunk":false}]`),
		"dir 2":          with("ships", `[{"len":2,"at":0,"dir":2,"sunk":false}]`),
		"no ships":       with("ships", ""),
		"null ships":     with("ships", `null`),
		"99 cells":       with("mine", "["+strings.Repeat("0,", 98)+"0]"),
		"own code 5":     with("mine", "["+strings.Repeat("0,", 99)+"5]"),
		"their code 6":   with("theirs", "["+strings.Repeat("0,", 99)+"6]"),
		"their code -1":  with("theirs", "["+strings.Repeat("0,", 99)+"-1]"),
		"left 6":         with("left", `[6]`),
		"11 left":        with("myLeft", `[1,1,1,1,1,1,1,1,1,1,1]`),
		"last in 100":    with("lastIn", `[100]`),
		"last out 100":   with("lastOut", `100`),
		"phase":          with("phase", `"boom"`),
		"mode":           with("mode", `"x"`),
		"seat 2":         with("seat", `2`),
		"level 9":        with("level", `9`),
		"result":         with("result", `"draw"`),
		"long status":    with("status", `"`+strings.Repeat("x", 201)+`"`),
		"score":          with("score", `[-1,0]`),
		"shots":          with("shots", `101`),
		"unknown field":  with("extra", `1`),
		"string cells":   with("mine", `"x"`),
		"not an object":  json.RawMessage(`[]`),
		"trailing bytes": append(append(json.RawMessage{}, good...), []byte(" {}")...),
	} {
		if err := CheckView(v); err == nil {
			t.Errorf("%s: taken", name)
		}
	}
}
