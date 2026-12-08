//go:build !race

// TestPlaySeated plays the pen games for two tablets (kit.Seated) at random with both seats, without a room:
// each seat acts on its own view. At every step: a refused action changes nothing, save then load gives the
// same views, each view passes the game's CheckView, and no view shows what the other seat hides.
package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/kit/table"
)

type seatedCase struct {
	opts  []string
	cands func(v view, r *rand.Rand, step int) []string
	// secret checks one seat's view: it returns what the view shows that it must not, or "".
	secret func(v view) string
}

func seatedCases() map[string]seatedCase {
	return map[string]seatedCase{
		"drawguess": {
			opts: []string{`{"mode":"linked","rounds":2}`, `{"mode":"linked","rounds":4,"own":true}`},
			cands: func(v view, r *rand.Rand, step int) []string {
				d := v["draw"] == true
				return drawguessCands(v, r, step, d, !d)
			},
			secret: func(v view) string {
				if v["draw"] == true {
					return ""
				}
				switch v["phase"] {
				case "pick", "draw":
					if v["word"] != "" || len(arr(v, "offer")) > 0 {
						return "the guesser sees the word or the offer"
					}
				}
				return ""
			},
		},
		"folded": {
			opts:  []string{`{"mode":"linked"}`},
			cands: foldedCands,
			secret: func(v view) string {
				if num(v["part"]) >= 3 {
					return ""
				}
				if len(arr(v, "figures")) > 0 {
					return "a figure shows before both are done"
				}
				for _, s := range list(obj(v["strip"])["strokes"]) {
					for i, n := range list(obj(s)["p"]) {
						if i%2 == 1 && num(n) >= 60 {
							return "the strip holds a point below its 60 rows"
						}
					}
				}
				return ""
			},
		},
		"categories": {
			opts:  []string{`{"mode":"linked","rounds":1}`, `{"mode":"linked","rounds":3,"level":3}`},
			cands: categoriesCands,
			secret: func(v view) string {
				if v["phase"] != "write" {
					return ""
				}
				for _, b := range arr(v, "theirs") {
					if len(arr(b.(map[string]any), "strokes")) > 0 {
						return "a seat sees the other's strokes while both write"
					}
				}
				return ""
			},
		},
	}
}

type seatedSnap struct{ save, v0, v1 string }

func seatedSnapshot(t *testing.T, g kit.Seated) seatedSnap {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	return seatedSnap{string(b), js(g.ViewFor(0)), js(g.ViewFor(1))}
}

func seatView(g kit.Seated, seat int) view {
	var v view
	json.Unmarshal([]byte(js(g.ViewFor(seat))), &v)
	return v
}

func TestPlaySeated(t *testing.T) {
	table.Pause, cards.Pause = 0, 0
	cases := seatedCases()
	for _, def := range registry() {
		c, ok := cases[def.ID]
		if !ok {
			continue
		}
		t.Run(def.ID, func(t *testing.T) {
			t.Parallel()
			for _, o := range c.opts {
				for seed := uint64(1); seed <= uint64(seedsFromEnv()*3); seed++ {
					steps, refused := playSeated(t, def, c, o, seed)
					t.Logf("%s seed %d: %d steps, %d refused actions", o, seed, steps, refused)
				}
			}
		})
	}
}

func playSeated(t *testing.T, def kit.Def, c seatedCase, opts string, seed uint64) (int, int) {
	gg, err := def.New(json.RawMessage(opts), kit.Rand(seed, 9))
	if err != nil {
		t.Fatalf("new %s: %v", opts, err)
	}
	g, ok := gg.(kit.Seated)
	if !ok || g.Seats() != 2 {
		t.Fatalf("%s: not a game for two seats", opts)
	}
	r := rand.New(rand.NewPCG(seed, 21))
	refused := 0
	fail := func(step int, format string, args ...any) {
		t.Helper()
		t.Fatalf("%s seed %d step %d: %s\nview 0: %.600s\nview 1: %.600s", opts, seed, step, fmt.Sprintf(format, args...),
			js(g.ViewFor(0)), js(g.ViewFor(1)))
	}
	for step := 0; step < 4000; step++ {
		before := seatedSnapshot(t, g)
		for seat := range 2 {
			raw := js(g.ViewFor(seat))
			if err := def.CheckView(json.RawMessage(raw)); err != nil {
				fail(step, "view of seat %d fails CheckView: %v", seat, err)
			}
			if s := c.secret(seatView(g, seat)); s != "" {
				fail(step, "seat %d: %s", seat, s)
			}
		}
		g2, err := def.Load([]byte(before.save))
		if err != nil {
			fail(step, "load of its own save: %v", err)
		}
		if got := seatedSnapshot(t, g2.(kit.Seated)); got != before {
			fail(step, "views after save and load differ:\n%.600s\n%.600s", got.v0+got.v1, before.v0+before.v1)
		}
		if step%7 == 3 {
			// Not guess: any word of letters is a fair guess.
			for _, h := range hostile([]string{"pick", "stroke", "box", "mark", "right", "stop"}) {
				for _, seat := range []int{-1, 0, 1, 2} {
					if g.ActFor(seat, json.RawMessage(h)) == nil {
						fail(step, "hostile action %.80s of seat %d was taken", h, seat)
					}
					if seatedSnapshot(t, g) != before {
						fail(step, "hostile action %.80s changed the game", h)
					}
				}
			}
		}
		v0 := seatView(g, 0)
		if v0["phase"] == "end" {
			return step, refused
		}
		seat := r.IntN(2)
		cands := c.cands(seatView(g, seat), r, step)
		r.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		for _, a := range cands {
			if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
				refused++
				if seatedSnapshot(t, g) != before {
					fail(step, "seat %d: action %.200s failed (%v) but changed the game", seat, a, err)
				}
				continue
			}
			break
		}
	}
	t.Fatalf("%s seed %d: no end after 4000 steps: %.600s", opts, seed, js(g.ViewFor(0)))
	return 0, 0
}
