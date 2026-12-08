//go:build !race

// FuzzGame feeds random actions and random save files to every game. The helper has no recover:
// a panic in a game ends the app. Properties:
//   - Act never panics; a refused action changes nothing; a taken one survives save and load.
//   - Load never panics; a loaded game draws, saves, loads its own save to the same view,
//     thinks without a panic and takes or refuses each candidate action without a panic.
//
// Without -fuzz it runs the seed corpus and testdata/fuzz/FuzzGame (found inputs) as a normal test.
// GAMES_FUZZ=<id> fuzzes one game, about 30 s each (from games-paper/):
//
//	tools/go.sh env GAMES_FUZZ=chess go test -timeout 5m -run '^$' -fuzz FuzzGame -fuzztime 30s ./helper/
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/kit/table"
)

// fuzzSetup makes a game of def from one of its option sets and plays a few random people's moves.
// The tablet's jobs are not run: the game stops at the tablet's turn.
func fuzzSetup(def kit.Def, dr driver, setup uint16) kit.Game {
	opts := append(slices.Clone(dr.opts), dr.tablet...)
	if len(opts) == 0 {
		opts = []string{"{}"}
	}
	g, err := def.New(json.RawMessage(opts[int(setup)%len(opts)]), kit.Rand(uint64(setup), 7))
	if err != nil {
		return nil
	}
	r := rand.New(rand.NewPCG(uint64(setup), 5))
	for range int(setup>>8) % 40 {
		if th, ok := g.(kit.Thinker); ok && th.Think() != nil {
			break
		}
		v := getView(g)
		if dr.over(v) {
			break
		}
		for _, c := range dr.cands(v, r, 0) {
			if g.Act(json.RawMessage(c)) == nil {
				break
			}
		}
	}
	return g
}

func fuzzGame(t *testing.T, defs []kit.Def, drs map[string]driver, game, mode uint8, setup uint16, data []byte) {
	def := defs[int(game)%len(defs)]
	if id := os.Getenv("GAMES_FUZZ"); id != "" {
		for _, d := range defs {
			if d.ID == id {
				def = d
			}
		}
	}
	dr := drs[def.ID]
	drop := func(v view) {
		if dr.norm != nil {
			dr.norm(v)
		}
		for _, k := range dr.transient {
			delete(v, k)
		}
	}
	roundTrip := func(g kit.Game, what string) {
		b, err := g.Save()
		if err != nil {
			t.Fatalf("%s: %s: save: %v", def.ID, what, err)
		}
		g2, err := def.Load(b)
		if err != nil {
			t.Fatalf("%s: %s: load of its own save: %v\nsave: %.400s", def.ID, what, err, b)
		}
		if a, b := viewJSON(g, drop), viewJSON(g2, drop); a != b {
			t.Fatalf("%s: %s: view after save and load differs:\nbefore %.600s\nafter  %.600s", def.ID, what, a, b)
		}
	}
	if mode%2 == 0 {
		g := fuzzSetup(def, dr, setup)
		if g == nil {
			return
		}
		for i, a := range bytes.SplitN(data, []byte("\n"), 16) {
			before := snapshot(t, g, dr.norm)
			if err := g.Act(json.RawMessage(a)); err != nil {
				if got := snapshot(t, g, dr.norm); got != before {
					t.Fatalf("%s: action %d %q failed (%v) but changed the game:\nbefore %s\nafter  %s", def.ID, i, a, err, before.view, got.view)
				}
				continue
			}
			roundTrip(g, "after action "+string(a))
		}
		return
	}
	g, err := def.Load(data)
	if err != nil {
		return
	}
	viewJSON(g, nil)
	roundTrip(g, "hostile save")
	if c, ok := g.(kit.Clocked); ok {
		c.Resume()
		c.Pause()
	}
	if th, ok := g.(kit.Thinker); ok {
		if job := th.Think(); job != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			apply := job(ctx)
			cancel()
			if apply != nil {
				apply()
				viewJSON(g, nil)
			}
		}
	}
	r := rand.New(rand.NewPCG(uint64(setup), 3))
	for _, c := range dr.cands(getView(g), r, int(setup)) {
		before := snapshot(t, g, dr.norm)
		if err := g.Act(json.RawMessage(c)); err != nil {
			if got := snapshot(t, g, dr.norm); got != before {
				t.Fatalf("%s: loaded game: action %s failed (%v) but changed the game", def.ID, c, err)
			}
			continue
		}
		viewJSON(g, nil)
		break
	}
}

func FuzzGame(f *testing.F) {
	table.Pause, cards.Pause = 0, 0
	defs, drs := driven(), drivers()
	only := os.Getenv("GAMES_FUZZ")
	for gi, def := range defs {
		if only != "" && def.ID != only {
			continue
		}
		dr := drs[def.ID]
		n := len(dr.opts) + len(dr.tablet)
		for k := range max(n, 1) {
			for _, steps := range []uint16{0, 7, 30} {
				setup := uint16(k) | steps<<8
				g := fuzzSetup(def, dr, setup)
				if g == nil {
					continue
				}
				// The actions a player would try here, and a save of this position.
				r := rand.New(rand.NewPCG(uint64(setup), 1))
				acts := dr.cands(getView(g), r, 0)
				f.Add(uint8(gi), uint8(0), setup, []byte(join(acts)))
				if b, err := g.Save(); err == nil {
					f.Add(uint8(gi), uint8(1), setup, b)
				}
			}
		}
		for _, h := range hostile(dr.keys) {
			f.Add(uint8(gi), uint8(0), uint16(0), []byte(h))
		}
	}
	f.Fuzz(func(t *testing.T, game, mode uint8, setup uint16, data []byte) {
		fuzzGame(t, defs, drs, game, mode, setup, data)
	})
}

func join(s []string) string {
	var b bytes.Buffer
	for i, x := range s {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(x)
	}
	return b.String()
}
