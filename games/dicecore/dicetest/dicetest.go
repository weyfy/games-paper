// Package dicetest plays the dice games of dicecore in tests through the kit interfaces only: the tablet's
// steps run as the helper runs them, and after every step the save must load with the game's own strict Load
// and save again to the same bytes (so every position on the way keeps the game's invariants).
package dicetest

import (
	"bytes"
	"context"
	"encoding/json"
	"math/rand/v2"
	"testing"

	"gamespaper/games/dicecore"
	"gamespaper/kit"
	"gamespaper/kit/table"
)

func init() { table.Pause = 0 }

// V is a game's view: the common part and every key raw.
type V struct {
	dicecore.View
	Raw map[string]json.RawMessage
}

// Int reads one key of the view as a number.
func (v V) Int(key string) int {
	var x int
	_ = json.Unmarshal(v.Raw[key], &x)
	return x
}

// Ints reads one key of the view as a list of numbers.
func (v V) Ints(key string) []int {
	var x []int
	_ = json.Unmarshal(v.Raw[key], &x)
	return x
}

// View reads the view of g.
func View(t testing.TB, g kit.Game) V {
	t.Helper()
	b, err := json.Marshal(g.View())
	if err != nil {
		t.Fatal(err)
	}
	var v V
	if err := json.Unmarshal(b, &v.View); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &v.Raw); err != nil {
		t.Fatal(err)
	}
	return v
}

// Person chooses a person's action from the view.
type Person func(v V, r *rand.Rand) string

// New starts a game or fails the test.
func New(t testing.TB, def kit.Def, opts string, seed uint64) kit.Game {
	t.Helper()
	g, err := def.New(json.RawMessage(opts), kit.Rand(seed, 3))
	if err != nil {
		t.Fatalf("new %s: %v", opts, err)
	}
	return g
}

// Reload saves g, loads the save and checks that it saves to the same bytes.
func Reload(t testing.TB, def kit.Def, g kit.Game) kit.Game {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := def.Load(b)
	if err != nil {
		t.Fatalf("load: %v\n%s", err, b)
	}
	c, err := h.Save()
	if err != nil || !bytes.Equal(b, c) {
		t.Fatalf("save, load, save differ:\n%s\n%s", b, c)
	}
	return h
}

// Act makes one action or fails the test.
func Act(t testing.TB, g kit.Game, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

// Refuse: the action must be refused and leave the game as it was.
func Refuse(t testing.TB, g kit.Game, a string) {
	t.Helper()
	before, _ := g.Save()
	if err := g.Act(json.RawMessage(a)); err == nil {
		t.Fatalf("%s was taken", a)
	}
	if after, _ := g.Save(); !bytes.Equal(before, after) {
		t.Fatalf("a refused %s changed the game", a)
	}
}

// Step runs the tablet's step if it has one now; it tells whether it did.
func Step(g kit.Game) bool {
	th, ok := g.(kit.Thinker)
	if !ok {
		return false
	}
	job := th.Think()
	if job == nil {
		return false
	}
	if apply := job(context.Background()); apply != nil {
		apply()
	}
	return true
}

// Play plays a game to its end: the tablet's steps and the person's choices. Every step is followed by a
// reload (the game loads its own save); check, if not nil, tests the view after each step.
func Play(t testing.TB, def kit.Def, opts string, seed uint64, person Person, check func(V)) kit.Game {
	t.Helper()
	return play(t, def, opts, seed, person, check, true)
}

// play plays on with the loaded game every 7th step when swap is set; a loaded game seeds its dice anew, so
// only a game without the swap is the same game for the same seed.
func play(t testing.TB, def kit.Def, opts string, seed uint64, person Person, check func(V), swap bool) kit.Game {
	t.Helper()
	g := New(t, def, opts, seed)
	r := rand.New(rand.NewPCG(seed, 5))
	for steps := 0; ; steps++ {
		if steps > 50000 {
			t.Fatal("the game does not end")
		}
		v := View(t, g)
		if v.Over {
			return g
		}
		if !Step(g) {
			Act(t, g, person(v, r))
		}
		h := Reload(t, def, g)
		if swap && steps%7 == 0 {
			g = h // play on with the loaded game (its dice are seeded anew)
		}
		if check != nil {
			check(View(t, g))
		}
	}
}

// Won is the winner of a game that is over, -1 for a draw.
func Won(t testing.TB, g kit.Game) int { return View(t, g).Won }

// WinRate plays games of player a against player b (JSON seats), each first in turn, with the tablet's dice;
// it gives a's share of the wins (a draw counts half). Each game still saves and loads at every step, but plays
// on with its own seeded dice, so the same seeds give the same rate on every run.
func WinRate(t testing.TB, def kit.Def, extra, a, b string, games int, person Person) float64 {
	wins := 0.0
	for seed := uint64(1); seed <= uint64(games); seed++ {
		first, second := a, b
		if seed%2 == 0 {
			first, second = b, a
		}
		g := play(t, def, `{"players":[`+first+`,`+second+`],"dice":"tablet"`+extra+`}`, seed, person, nil, false)
		w := Won(t, g)
		if w >= 0 && seed%2 == 0 {
			w = 1 - w
		}
		switch w {
		case -1:
			wins += 0.5
		case 0:
			wins++
		}
	}
	return wins / float64(games)
}

// Enter is the action that taps in n real dice from r.
func Enter(r *rand.Rand, n int) string {
	b, _ := json.Marshal(dicecore.RollN(r, n))
	return `{"enter":` + string(b) + `}`
}
