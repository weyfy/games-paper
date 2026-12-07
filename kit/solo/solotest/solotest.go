// Package solotest holds the checks that every game of the patience pack runs in its tests: random full play
// that keeps every card once, save and load in the middle of a game, refused actions that change nothing.
package solotest

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/solo"
)

// View decodes the view of a game.
func View(t *testing.T, g kit.Game) solo.View {
	t.Helper()
	b, err := json.Marshal(g.View())
	if err != nil {
		t.Fatal(err)
	}
	var v solo.View
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func noHint(t *testing.T, g kit.Game) string {
	v := View(t, g)
	v.Hint = nil
	b, _ := json.Marshal(v)
	return string(b)
}

func save(t *testing.T, g kit.Game) string {
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Act sends one action.
func Act(g kit.Game, a string) error { return g.Act(json.RawMessage(a)) }

// Must sends one action that must be taken.
func Must(t *testing.T, g kit.Game, a string) {
	t.Helper()
	if err := Act(g, a); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

// Refused sends one action that must be refused and change nothing.
func Refused(t *testing.T, g kit.Game, a string) {
	t.Helper()
	before := save(t, g)
	if err := Act(g, a); err == nil {
		t.Fatalf("%s was taken", a)
	}
	if save(t, g) != before {
		t.Fatalf("%s was refused but changed the game", a)
	}
}

// Invariant: every card of the kind once, the kind's own rules.
func Invariant(t *testing.T, g *solo.Game) {
	t.Helper()
	tb := g.Table()
	if err := solo.CheckTable(g.Kind(), &tb); err != nil {
		t.Fatalf("invariant broken: %v\n%v", err, tb)
	}
}

// Play plays games of one option at random to their end: every move legal by the view's targets, some undos,
// hints, deals and finishes. After every step: every card once, and save then load gives the same game.
// It returns the number of games won and moves made.
func Play(t *testing.T, s solo.Spec, opts string, seeds, steps int) (won, moves int) {
	t.Helper()
	for seed := 1; seed <= seeds; seed++ {
		r := rand.New(rand.NewPCG(uint64(seed), 5))
		g0, err := s.Def().New(json.RawMessage(opts), kit.Rand(uint64(seed), 3))
		if err != nil {
			t.Fatal(err)
		}
		g := g0.(*solo.Game)
		for step := 0; step < steps; step++ {
			Invariant(t, g)
			sv := save(t, g)
			g2, err := s.Def().Load([]byte(sv))
			if err != nil {
				t.Fatalf("%s seed %d step %d: load: %v", opts, seed, step, err)
			}
			if save(t, g2) != sv || noHint(t, g2) != noHint(t, g) {
				t.Fatalf("%s seed %d step %d: save and load differ", opts, seed, step)
			}
			v := View(t, g)
			if v.Won || v.Over {
				if v.Won {
					won++
				}
				break
			}
			var acts []string
			for k, tos := range v.Targets {
				from, n, _ := strings.Cut(k, ":")
				for _, to := range tos {
					acts = append(acts, fmt.Sprintf(`{"from":%q,"n":%s,"to":%q}`, from, n, to))
				}
				acts = append(acts, fmt.Sprintf(`{"from":%q,"n":%s}`, from, n))
			}
			sort.Strings(acts) // the targets come from a map: sorted, a seed plays the same game every time
			if v.CanDeal {
				acts = append(acts, `{"deal":true}`)
			}
			switch x := r.IntN(30); {
			case x == 0 && v.CanUndo:
				acts = []string{`{"undo":true}`}
			case x == 1:
				acts = []string{`{"hint":true}`}
			case x == 2 && v.CanEnd:
				acts = []string{`{"finish":true}`}
			}
			if len(acts) == 0 {
				t.Fatalf("%s seed %d step %d: not over, but no move: %+v", opts, seed, step, v)
			}
			a := acts[r.IntN(len(acts))]
			if err := Act(g, a); err != nil {
				// A tap without a target may find no place (all its places pointless): then nothing changed.
				if !strings.Contains(a, `"to"`) && strings.Contains(a, `"from"`) {
					continue
				}
				if a == `{"hint":true}` {
					continue
				}
				t.Fatalf("%s seed %d step %d: %s: %v", opts, seed, step, a, err)
			}
			moves++
		}
		Invariant(t, g)
	}
	return won, moves
}

// Hostile loads: each must fail.
func Hostile(t *testing.T, s solo.Spec, good string) {
	t.Helper()
	bad := []string{``, `{}`, `null`, `{"level":99,"deal":1,"base":{"p":[],"x":0},"log":[]}`}
	var m map[string]any
	if err := json.Unmarshal([]byte(good), &m); err != nil {
		t.Fatal(err)
	}
	mut := func(f func(m map[string]any)) string {
		var c map[string]any
		json.Unmarshal([]byte(good), &c)
		f(c)
		b, _ := json.Marshal(c)
		return string(b)
	}
	bad = append(bad,
		mut(func(m map[string]any) { m["deal"] = 0 }),
		mut(func(m map[string]any) { m["deal"] = solo.MaxDeal + 1 }),
		mut(func(m map[string]any) { m["log"] = []any{[]int{0, 1, 99}} }),
		mut(func(m map[string]any) {
			deals := []any{}
			for range 100 {
				deals = append(deals, []int{-1, 0, -1})
			}
			m["log"] = deals
		}),
		mut(func(m map[string]any) { m["nosuch"] = 1 }),
		// Another deal's cards under this deal's number.
		mut(func(m map[string]any) { m["deal"] = m["deal"].(float64) + 1 }),
		// A card twice.
		mut(func(m map[string]any) {
			ps := m["base"].(map[string]any)["p"].([]any)
			for _, p := range ps {
				cs := p.(map[string]any)["c"].([]any)
				if len(cs) > 1 {
					cs[0] = cs[1]
					break
				}
			}
			m["folded"] = true
		}),
	)
	for _, b := range bad {
		if _, err := s.Def().Load([]byte(b)); err == nil {
			t.Errorf("hostile save loaded: %.200s", b)
		}
	}
}
