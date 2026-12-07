// Package duotest plays a linked game (kit/duo) in tests the way the room does: each step is one seat's action
// by the seat that moves; after each step the tablet's check (CheckView) must take each seat's view, and the
// other seat, undo and hint must be refused.
package duotest

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// Match is a linked game under test.
type Match struct {
	T   testing.TB
	Def kit.Def
	G   kit.Seated
}

// New starts a match of def with the options opts (they hold "mode": "linked").
func New(t testing.TB, def kit.Def, opts string) *Match {
	t.Helper()
	g, err := def.New(json.RawMessage(opts), kit.Rand(1, 2))
	if err != nil {
		t.Fatalf("new match: %v", err)
	}
	sg, ok := g.(kit.Seated)
	if !ok || sg.Seats() != 2 {
		t.Fatalf("a match has two seats")
	}
	m := &Match{T: t, Def: def, G: sg}
	m.Check()
	return m
}

// View is the view of seat as the room sends it, and its duo part.
func (m *Match) View(seat int) (json.RawMessage, duo.Part) {
	m.T.Helper()
	b, err := json.Marshal(m.G.ViewFor(seat))
	if err != nil {
		m.T.Fatalf("view: %v", err)
	}
	var v struct {
		Duo duo.Part `json:"duo"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		m.T.Fatalf("view: %v", err)
	}
	return b, v.Duo
}

// Check: the tablet takes both views, and they agree on whose move it is.
func (m *Match) Check() {
	m.T.Helper()
	b0, p0 := m.View(0)
	b1, p1 := m.View(1)
	for s, b := range [][]byte{b0, b1} {
		if err := m.Def.CheckView(b); err != nil {
			m.T.Fatalf("seat %d: the tablet refuses the room's view: %v\n%s", s, err, b)
		}
	}
	if p0.Side == p1.Side || p0.Over != p1.Over || !p0.Over && p0.Mine == p1.Mine || p0.Me != p1.They {
		m.T.Fatalf("the two views do not agree: %+v %+v", p0, p1)
	}
}

// Mover is the seat that moves now, or -1.
func (m *Match) Mover() int {
	for s := 0; s < 2; s++ {
		if _, p := m.View(s); p.Mine {
			return s
		}
	}
	return -1
}

// Play makes each action with the seat that moves; first the other seat must be refused, and undo and hint.
func (m *Match) Play(acts ...string) {
	m.T.Helper()
	for i, a := range acts {
		s := m.Mover()
		if s < 0 {
			m.T.Fatalf("step %d (%s): nobody moves", i, a)
		}
		before, _ := m.G.(kit.Game).Save()
		for _, bad := range []struct {
			seat int
			act  string
		}{{1 - s, a}, {s, `{"undo":true}`}, {s, `{"hint":true}`}, {s, `{"again":true}`}} {
			if err := m.G.ActFor(bad.seat, json.RawMessage(bad.act)); err == nil {
				m.T.Fatalf("step %d: seat %d may %s", i, bad.seat, bad.act)
			}
		}
		if after, _ := m.G.(kit.Game).Save(); !bytes.Equal(before, after) {
			m.T.Fatalf("step %d: a refused action changed the game", i)
		}
		if err := m.G.ActFor(s, json.RawMessage(a)); err != nil {
			m.T.Fatalf("step %d: seat %d %s: %v", i, s, a, err)
		}
		m.Check()
	}
}

// Again: both seats ask for another game; the sides swap.
func (m *Match) Again() {
	m.T.Helper()
	_, p := m.View(0)
	if err := m.G.ActFor(0, json.RawMessage(`{"again":true}`)); err != nil {
		m.T.Fatalf("again: %v", err)
	}
	m.Check()
	if err := m.G.ActFor(1, json.RawMessage(`{"again":true}`)); err != nil {
		m.T.Fatalf("again: %v", err)
	}
	m.Check()
	if _, q := m.View(0); q.Side == p.Side || q.Over || q.Again {
		m.T.Fatalf("another game: %+v after %+v", q, p)
	}
}

// Hostile: views of the room with one change each must be refused by the tablet.
func (m *Match) Hostile() {
	m.T.Helper()
	b, _ := m.View(0)
	var v map[string]json.RawMessage
	if err := json.Unmarshal(b, &v); err != nil {
		m.T.Fatal(err)
	}
	tries := 0
	for k := range v {
		for _, x := range []string{`null`, `0`, `""`, `[]`, `{}`, `true`} {
			if string(v[k]) == x {
				continue
			}
			w := map[string]json.RawMessage{}
			for kk, vv := range v {
				w[kk] = vv
			}
			w[k] = json.RawMessage(x)
			c, _ := json.Marshal(w)
			if m.Def.CheckView(c) == nil {
				m.T.Errorf("the tablet takes a view with %s = %s", k, x)
			}
			tries++
		}
		w := map[string]json.RawMessage{}
		for kk, vv := range v {
			if kk != k {
				w[kk] = vv
			}
		}
		c, _ := json.Marshal(w)
		if m.Def.CheckView(c) == nil {
			m.T.Errorf("the tablet takes a view without %s", k)
		}
	}
	extra := map[string]json.RawMessage{"more": json.RawMessage(`1`)}
	for kk, vv := range v {
		extra[kk] = vv
	}
	c, _ := json.Marshal(extra)
	if m.Def.CheckView(c) == nil {
		m.T.Errorf("the tablet takes a view with one more key")
	}
	if tries == 0 {
		m.T.Fatal("no hostile views tried")
	}
}

// Auto plays until the game ends: pick chooses an action from the view of the seat that moves (rnd may vary
// it). It returns the number of actions; the test fails when the game runs longer than max.
func (m *Match) Auto(pick func(v map[string]json.RawMessage, rnd *rand.Rand) string, seed uint64, max int) int {
	m.T.Helper()
	rnd := rand.New(rand.NewPCG(seed, 7))
	for n := 0; n < max; n++ {
		s := m.Mover()
		if s < 0 {
			return n
		}
		b, _ := m.View(s)
		var v map[string]json.RawMessage
		if err := json.Unmarshal(b, &v); err != nil {
			m.T.Fatal(err)
		}
		m.Play(pick(v, rnd))
	}
	m.T.Fatalf("the game did not end in %d actions", max)
	return max
}

// Ints reads one key of a view as a list of numbers.
func Ints(v map[string]json.RawMessage, key string) []int {
	var out []int
	_ = json.Unmarshal(v[key], &out)
	return out
}

// Reload saves the match, loads it with the game's Load, and plays on with the loaded match; the two saves
// must be equal.
func (m *Match) Reload() {
	m.T.Helper()
	b, err := m.G.(kit.Game).Save()
	if err != nil {
		m.T.Fatalf("save: %v", err)
	}
	g, err := m.Def.Load(b)
	if err != nil {
		m.T.Fatalf("load: %v", err)
	}
	c, err := g.Save()
	if err != nil || !bytes.Equal(b, c) {
		m.T.Fatalf("save, load, save differ:\n%s\n%s", b, c)
	}
	sg, ok := g.(kit.Seated)
	if !ok {
		m.T.Fatal("a loaded match has no seats")
	}
	m.G = sg
	m.Check()
}

// Refuse: New must refuse each of these options.
func (m *Match) Refuse(opts ...string) {
	m.T.Helper()
	for _, o := range opts {
		if _, err := m.Def.New(json.RawMessage(o), kit.Rand(1, 2)); err == nil {
			m.T.Errorf("new takes %s", o)
		}
	}
}
