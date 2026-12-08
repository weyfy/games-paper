//go:build !race

// Property tests over every game of the build (registry): random play to the end from many seeds.
// At every step: save then load gives the same view and the same save; an action that fails changes nothing;
// hostile actions fail and change nothing; the tablet player returns a move within its time limit.
// The race run of build.sh skips this file: it plays thousands of moves and the race detector makes it slow.
// ./build.sh test plays one seed per option of every game, people only (about 30 s).
// The long run also plays the tablet at its lowest and highest level and three seeds (about 5 min):
// tools/go.sh env GAMES_PLAY=long go test -count=1 -timeout 30m -run TestPlay ./helper/ (from games-paper/).
// GAMES_PLAY_SEEDS=n plays n seeds per option; GAMES_PLAY_LEVELS=all plays the tablet at every level.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/kit/table"
)

// hostile are actions that no game may take. Each must fail and change nothing.
func hostile(keys []string) []string {
	out := []string{`null`, `1`, `"undo"`, `[]`, `{}`, `{"nosuch":1}`, `{"undo":true,"nosuch":1}`, `{"undo":true} {}`,
		`{"undo":`, ``, `{"undo":1e999}`, strings.Repeat(`[`, 5000) + strings.Repeat(`]`, 5000)}
	bad := []string{`"zz"`, `9999999999`, `-9999999999`, `1e30`, `2.5`, `{"q":1}`, `[[[]]]`, `[9999999,-9999999]`,
		`"` + strings.Repeat("x", 100000) + `"`}
	for _, k := range keys {
		for _, b := range bad {
			out = append(out, `{"`+k+`":`+b+`}`)
		}
	}
	return out
}

type snap struct{ save, view string }

func snapshot(t *testing.T, g kit.Game, norm func(view)) snap {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if norm != nil {
		var m view
		if json.Unmarshal(b, &m) == nil {
			norm(m)
			b = []byte(js(m))
		}
	}
	return snap{string(b), viewJSON(g, norm)}
}

func viewJSON(g kit.Game, norm func(view)) string {
	var v view
	if err := json.Unmarshal([]byte(js(g.View())), &v); err != nil {
		panic(err)
	}
	if norm != nil {
		norm(v)
	}
	return js(v)
}

func getView(g kit.Game) view {
	var v view
	json.Unmarshal([]byte(js(g.View())), &v)
	return v
}

type playResult struct {
	steps, acts, fails, thinks int
	ended                      bool
	slowest                    time.Duration
}

// play runs one game from opts at random to its end. Every 7th step it also sends the hostile actions.
func play(t *testing.T, def kit.Def, dr driver, opts string, seed uint64) playResult {
	t.Helper()
	r := rand.New(rand.NewPCG(seed, 99))
	g, err := def.New(json.RawMessage(opts), kit.Rand(seed, 7))
	if err != nil {
		t.Fatalf("new %s: %v", opts, err)
	}
	limit := dr.think
	if limit == 0 {
		limit = 4 * time.Second
	}
	host := hostile(dr.keys)
	var res playResult
	trace := []string{}
	fail := func(format string, args ...any) {
		t.Helper()
		if len(trace) > 12 {
			trace = trace[len(trace)-12:]
		}
		t.Fatalf("%s %s seed %d step %d: %s\nlast actions: %s\nview: %s", def.ID, opts, seed, res.steps, fmt.Sprintf(format, args...),
			strings.Join(trace, " "), viewJSON(g, nil))
	}
	for ; res.steps < dr.max; res.steps++ {
		// Save, then load: the same view and the same save.
		before := snapshot(t, g, dr.norm)
		g2, err := def.Load([]byte(before.save))
		if err != nil {
			fail("load of its own save: %v\nsave: %.300s", err, before.save)
		}
		dropT := func(v view) {
			if dr.norm != nil {
				dr.norm(v)
			}
			for _, k := range dr.transient {
				delete(v, k)
			}
		}
		if got, want := snapshot(t, g2, dropT), snapshot(t, g, dropT); got != want {
			if got.view != want.view {
				fail("view after save and load differs:\nbefore %s\nafter  %s", want.view, got.view)
			}
			fail("save after load differs:\nbefore %.400s\nafter  %.400s", want.save, got.save)
		}
		if res.steps%7 == 3 {
			for _, h := range host {
				if err := g.Act(json.RawMessage(h)); err == nil {
					fail("hostile action %.80s was taken", h)
				}
				if got := snapshot(t, g, dr.norm); got != before {
					fail("hostile action %.80s changed the game:\nbefore %s\nafter  %s", h, before.view, got.view)
				}
			}
		}
		if th, ok := g.(kit.Thinker); ok {
			if job := th.Think(); job != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				t0 := time.Now()
				apply := job(ctx)
				d := time.Since(t0)
				cancel()
				if d > res.slowest {
					res.slowest = d
				}
				if d > limit {
					fail("the tablet thought %v (limit %v)", d, limit)
				}
				if apply == nil {
					fail("the tablet's job returned nothing: the helper would start it again at once")
				}
				apply()
				res.thinks++
				trace = append(trace, "think")
				if snapshot(t, g, dr.norm) == before {
					fail("the tablet's move changed nothing")
				}
				continue
			}
		}
		v := getView(g)
		if dr.over(v) {
			res.ended = true
			break
		}
		cands := dr.cands(v, r, res.steps)
		sort.Strings(cands)
		r.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		acted := false
		for _, c := range cands {
			if err := g.Act(json.RawMessage(c)); err != nil {
				res.fails++
				if err.Error() == "" {
					fail("action %s: empty error", c)
				}
				if got := snapshot(t, g, dr.norm); got != before {
					fail("action %s failed (%v) but changed the game:\nbefore %s\nafter  %s", c, err, before.view, got.view)
				}
				continue
			}
			trace = append(trace, c)
			res.acts++
			acted = true
			break
		}
		if !acted {
			if dr.alone != nil && dr.alone(v) {
				break // it waits for a second tablet: seated_test.go plays both seats
			}
			// Also for a game that may never end: a game that offers no action while it is not over is stuck.
			fail("not over, but no action is taken and the tablet does not move; tried %v", cands)
		}
	}
	if !res.ended && !dr.noEnd {
		fail("no end after %d steps", res.steps)
	}
	if res.ended {
		// At the end: no move is taken, nothing changes.
		end := snapshot(t, g, dr.norm)
		if th, ok := g.(kit.Thinker); ok && th.Think() != nil {
			fail("the tablet thinks after the end")
		}
		for _, c := range dr.cands(getView(g), r, res.steps) {
			// Undo, a new round, the chess clock's flag and the sudoku check (both only read) may still be taken.
			if strings.Contains(c, "undo") || strings.Contains(c, "again") || strings.Contains(c, "resume") || strings.Contains(c, "flag") ||
				c == `{"check":true}` {
				continue
			}
			if err := g.Act(json.RawMessage(c)); err == nil {
				fail("after the end, action %s was taken", c)
			}
			if snapshot(t, g, dr.norm) != end {
				fail("after the end, action %s changed the game", c)
			}
		}
	}
	return res
}

func seedsFromEnv() int {
	if n, err := strconv.Atoi(os.Getenv("GAMES_PLAY_SEEDS")); err == nil && n > 0 {
		return n
	}
	if long() {
		return 3
	}
	return 1
}

func long() bool { return os.Getenv("GAMES_PLAY") == "long" }

// notDriven: games that came from another branch with their own tests (linked_tiles_test.go and their
// packages), and no driver here yet. Any other game without a driver fails TestPlayEveryGame.
var notDriven = map[string]bool{"dominoes": true, "liarsdice": true, "sudokurace": true}

// driven returns the games of the build that have a driver.
func driven() []kit.Def {
	drs := drivers()
	var out []kit.Def
	for _, def := range registry() {
		if _, ok := drs[def.ID]; ok {
			out = append(out, def)
		}
	}
	return out
}

// TestPlayEveryGame: people only, every option, several seeds.
func TestPlayEveryGame(t *testing.T) {
	table.Pause, cards.Pause = 0, 0
	drs := drivers()
	for _, def := range registry() {
		dr, ok := drs[def.ID]
		if !ok && notDriven[def.ID] {
			t.Logf("%s: no driver yet, played only by its own tests", def.ID)
			continue
		}
		if !ok {
			t.Errorf("%s: no driver in play_test.go", def.ID)
			continue
		}
		t.Run(def.ID, func(t *testing.T) {
			t.Parallel()
			for _, o := range dr.opts {
				total := playResult{}
				for s := 0; s < seedsFromEnv(); s++ {
					res := play(t, def, dr, o, uint64(s+1))
					total.steps += res.steps
					total.fails += res.fails
					if res.ended {
						total.ended = true
					}
				}
				t.Logf("%s: %d steps, %d refused actions", o, total.steps, total.fails)
			}
		})
	}
}

// TestPlayAgainstTablet: the tablet at its lowest and highest level (GAMES_PLAY_LEVELS=all: every level).
func TestPlayAgainstTablet(t *testing.T) {
	if !long() {
		t.Skip("plays the tablet at full time: GAMES_PLAY=long")
	}
	table.Pause, cards.Pause = 0, 0
	drs := drivers()
	for _, def := range driven() {
		dr := drs[def.ID]
		for i, o := range dr.tablet {
			t.Run(fmt.Sprintf("%s/%d", def.ID, i), func(t *testing.T) {
				if !dr.serial {
					t.Parallel()
				}
				res := play(t, def, dr, o, uint64(i+11))
				t.Logf("%s: %d steps, %d tablet moves, slowest %v", o, res.steps, res.thinks, res.slowest.Round(time.Millisecond))
			})
		}
	}
}

// A view and a save are plain JSON objects: the screen reads them.
func TestViewsAreObjects(t *testing.T) {
	for _, def := range registry() {
		g, err := def.New(json.RawMessage(`{}`), kit.Rand(1, 2))
		if err != nil {
			t.Fatalf("%s: %v", def.ID, err)
		}
		b := []byte(js(g.View()))
		if !bytes.HasPrefix(b, []byte("{")) {
			t.Errorf("%s: view is not an object: %.40s", def.ID, b)
		}
	}
}
