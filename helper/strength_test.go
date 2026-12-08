//go:build !race

// Strength and fairness of the tablet player in the two-player board games.
//   - TestTopLevelTakesWin: at its top level, the tablet takes a win in one turn when it has one.
//   - TestTopLevelBlocks: at its top level, the tablet does not leave the player a win in one turn
//     when another move would have prevented it.
//   - TestChildCanWin: at level 1, a child who takes a win when it sees one and else plays at random wins some games.
//
// A turn is one action or more of the same side: a mill and its take, a sowing that ends in the store, a box in dots.
// The positions come from random play. The tests play the tablet at full time: they run with GAMES_PLAY=long.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"gamespaper/kit"
)

type duel struct {
	top   int
	legal func(v view) []string
	// won tells whether side won in v (v is over).
	won   func(v view, side int) bool
	block bool // the block test makes sense (dots: giving boxes away is part of the game)
	// decided: the game's result is fixed already (mancala: a store holds more than half the seeds); no block test.
	decided func(v view) bool
	// hint turns the view's hint into the action it suggests ("" for none); nil: the game has no hint.
	hint func(v view) string
}

func winnerField(v view, side int) bool { return num(v["winner"]) == side }

func duels() map[string]duel {
	cellsEmpty := func(key string) func(v view) []string {
		return func(v view) []string {
			var out []string
			for i, c := range arr(v, "cells") {
				if num(c) == 0 {
					out = append(out, fmt.Sprintf(`{"%s":%d}`, key, i))
				}
			}
			return out
		}
	}
	list := func(field, key string) func(v view) []string {
		return func(v view) []string {
			var out []string
			for _, x := range arr(v, field) {
				out = append(out, fmt.Sprintf(`{"%s":%s}`, key, js(x)))
			}
			return out
		}
	}
	return map[string]duel{
		"fourrow": {top: 5, won: winnerField, block: true, legal: func(v view) []string {
			var out []string
			for c := 0; c < 7; c++ {
				out = append(out, fmt.Sprintf(`{"drop":%d}`, c)) // a full column is refused
			}
			return out
		}},
		// Five in a row: a win or a block lies next to a stone, so only those cells count (the search is quadratic).
		"fiverow": {top: 4, won: winnerField, block: true, legal: func(v view) []string {
			n, cells := num(v["size"]), arr(v, "cells")
			var out []string
			for i, c := range cells {
				if num(c) != 0 {
					continue
				}
				near := false
				for dy := -1; dy <= 1 && !near; dy++ {
					for dx := -1; dx <= 1; dx++ {
						x, y := i%n+dx, i/n+dy
						if x >= 0 && y >= 0 && x < n && y < n && num(cells[y*n+x]) != 0 {
							near = true
							break
						}
					}
				}
				if near {
					out = append(out, fmt.Sprintf(`{"play":%d}`, i))
				}
			}
			if len(out) == 0 {
				return cellsEmpty("play")(v)
			}
			return out
		}, hint: hintAt("play")},
		"reversi": {top: 4, won: winnerField, block: true, legal: list("legal", "play"), hint: hintAt("play")},
		"mancala": {top: 4, won: winnerField, block: true, legal: list("legal", "sow"), decided: func(v view) bool {
			p, total := arr(v, "pits"), 0
			for _, x := range p {
				total += num(x)
			}
			return 2*num(p[6]) > total || 2*num(p[13]) > total
		}, hint: hintAt("sow")},
		"draughts": {top: 4, won: winnerField, block: true, legal: list("moves", "move"), hint: func(v view) string {
			if h := arr(v, "hint"); len(h) > 0 {
				return fmt.Sprintf(`{"move":%s}`, js(h))
			}
			return ""
		}},
		"mill": {top: 4, won: winnerField, block: true, legal: func(v view) []string {
			if v["phase"] == "take" {
				return list("takes", "take")(v)
			}
			var out []string
			for _, s := range arr(v, "steps") {
				p := s.([]any)
				if num(p[0]) < 0 {
					out = append(out, fmt.Sprintf(`{"place":%d}`, num(p[1])))
				} else {
					out = append(out, fmt.Sprintf(`{"move":[%d,%d]}`, num(p[0]), num(p[1])))
				}
			}
			return out
		}, hint: func(v view) string {
			h := arr(v, "hint")
			switch {
			case len(h) != 3:
				return ""
			case v["phase"] == "take":
				if num(h[2]) >= 0 {
					return fmt.Sprintf(`{"take":%d}`, num(h[2]))
				}
				return ""
			case num(h[1]) < 0:
				return ""
			case num(h[0]) < 0:
				return fmt.Sprintf(`{"place":%d}`, num(h[1]))
			}
			return fmt.Sprintf(`{"move":[%d,%d]}`, num(h[0]), num(h[1]))
		}},
		"konane": {top: 4, won: winnerField, block: true, legal: func(v view) []string {
			if v["phase"] == "remove" {
				return list("removes", "remove")(v)
			}
			return list("jumps", "jump")(v)
		}, hint: func(v view) string {
			if h := arr(v, "hint"); len(h) == 2 && num(h[0]) >= 0 {
				return fmt.Sprintf(`{"jump":[%d,%d]}`, num(h[0]), num(h[1]))
			}
			return ""
		}},
		"foxgeese": {top: 4, won: winnerField, block: true, legal: func(v view) []string {
			out := list("moves", "move")(v)
			if v["chain"] == true {
				out = append(out, `{"stop":true}`)
			}
			return out
		}, hint: func(v view) string {
			h := arr(v, "hint")
			switch {
			case len(h) == 1 && num(h[0]) == -1:
				return `{"stop":true}`
			case len(h) >= 2:
				return fmt.Sprintf(`{"move":[%d,%d]}`, num(h[0]), num(h[1]))
			}
			return ""
		}},
		"honeycomb": {top: 4, won: winnerField, block: true, legal: func(v view) []string {
			out := cellsEmpty("play")(v)
			if v["canSwap"] == true {
				out = append(out, `{"swap":true}`)
			}
			return out
		}, hint: func(v view) string {
			if h, ok := v["hint"].(float64); ok && h == -1 {
				return `{"swap":true}`
			}
			return hintAt("play")(v)
		}},
		"dots": {top: 3, won: func(v view, side int) bool {
			s := arr(v, "score")
			return num(s[side]) > num(s[3-side])
		}, legal: func(v view) []string {
			var out []string
			for i, x := range arr(v, "drawn") {
				if num(x) == 0 {
					out = append(out, fmt.Sprintf(`{"line":%d}`, i))
				}
			}
			return out
		}},
	}
}

// withMode returns a copy of g's save as a game of mode ("two", or "tablet" with the tablet's level and the human's side).
func withMode(t *testing.T, def kit.Def, g kit.Game, mode string, level, human int) kit.Game {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m["mode"] = mode
	if mode == "tablet" {
		m["level"], m["human"] = level, human
	}
	g2, err := def.Load([]byte(js(m)))
	if err != nil {
		t.Fatalf("load %s: %v", js(m), err)
	}
	return g2
}

// winTurn: can the side to move in g (mode two) win within its turn (at most depth actions)?
// It returns the first winning sequence, nil when none, and whether every branch was searched to the turn's end.
func winTurn(t *testing.T, def kit.Def, du duel, g kit.Game, depth int) ([]string, bool) {
	v := getView(g)
	side := num(v["turn"])
	full := true
	for _, a := range du.legal(v) {
		c := withMode(t, def, g, "two", 0, 0)
		if c.Act(json.RawMessage(a)) != nil {
			continue
		}
		cv := getView(c)
		if cv["over"] == true {
			if du.won(cv, side) {
				return []string{a}, true
			}
			continue
		}
		if num(cv["turn"]) == side {
			if depth <= 1 {
				full = false
				continue
			}
			if seq, f := winTurn(t, def, du, c, depth-1); seq != nil {
				return append([]string{a}, seq...), true
			} else if !f {
				full = false
			}
		}
	}
	return nil, full
}

// turnEnds lists the positions at the end of each turn of the side to move (depth actions at most);
// false when a turn did not end within depth.
func turnEnds(t *testing.T, def kit.Def, du duel, g kit.Game, depth int) ([]kit.Game, bool) {
	v := getView(g)
	side := num(v["turn"])
	var out []kit.Game
	full := true
	for _, a := range du.legal(v) {
		c := withMode(t, def, g, "two", 0, 0)
		if c.Act(json.RawMessage(a)) != nil {
			continue
		}
		cv := getView(c)
		if cv["over"] == true || num(cv["turn"]) != side {
			out = append(out, c)
			continue
		}
		if depth <= 1 {
			full = false
			continue
		}
		more, f := turnEnds(t, def, du, c, depth-1)
		out = append(out, more...)
		full = full && f
	}
	return out, full
}

// tabletTurn lets the tablet play its whole turn in g (mode tablet) and returns the game afterwards.
func tabletTurn(t *testing.T, g kit.Game) {
	t.Helper()
	side := num(getView(g)["turn"])
	for i := 0; i < 60; i++ {
		v := getView(g)
		if v["over"] == true || num(v["turn"]) != side {
			return
		}
		job := g.(kit.Thinker).Think()
		if job == nil {
			t.Fatalf("the tablet's turn, but it does not think: %s", js(v))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		apply := job(ctx)
		cancel()
		if apply == nil {
			t.Fatal("the tablet's job returned nothing")
		}
		apply()
	}
	t.Fatal("the tablet's turn did not end after 60 actions")
}

// positions plays random two-player games of def and calls keep at each position; keep returns true to stop.
func positions(t *testing.T, def kit.Def, du duel, opts string, seed uint64, keep func(g kit.Game) bool) {
	r := rand.New(rand.NewPCG(seed, 17))
	for game := 0; game < 400; game++ {
		g, err := def.New(json.RawMessage(opts), kit.Rand(seed, uint64(game)))
		if err != nil {
			t.Fatal(err)
		}
		for step := 0; step < 400; step++ {
			v := getView(g)
			if v["over"] == true {
				break
			}
			if keep(g) {
				return
			}
			legal := du.legal(v)
			if len(legal) == 0 {
				t.Fatalf("not over, no legal action: %s", js(v))
			}
			for _, k := range r.Perm(len(legal)) {
				if g.Act(json.RawMessage(legal[k])) == nil {
					break
				}
			}
		}
	}
}

func strengthGames(t *testing.T) []kit.Def {
	if !long() {
		t.Skip("plays the tablet at full time: GAMES_PLAY=long")
	}
	var out []kit.Def
	du := duels()
	for _, d := range registry() {
		if _, ok := du[d.ID]; ok {
			out = append(out, d)
		}
	}
	return out
}

const strengthCases = 10

func hintAt(key string) func(v view) string {
	return func(v view) string {
		if h, ok := v["hint"].(float64); ok && h >= 0 {
			return fmt.Sprintf(`{"%s":%d}`, key, int(h))
		}
		return ""
	}
}

func TestTopLevelTakesWin(t *testing.T) {
	du := duels()
	for _, def := range strengthGames(t) {
		d := du[def.ID]
		t.Run(def.ID, func(t *testing.T) {
			t.Parallel()
			found := 0
			positions(t, def, d, `{"mode":"two"}`, 1, func(g kit.Game) bool {
				// Not the very first turns: the openings repeat.
				if seq, _ := winTurn(t, def, d, g, 3); seq == nil {
					return false
				}
				side := num(getView(g)["turn"])
				tg := withMode(t, def, g, "tablet", d.top, 3-side)
				tabletTurn(t, tg)
				v := getView(tg)
				if v["over"] != true || !d.won(v, side) {
					seq, _ := winTurn(t, def, d, g, 3)
					t.Errorf("missed a win in one turn (%v); before %s\nafter %s", seq, viewJSON(g, nil), js(v))
				}
				found++
				return found >= strengthCases
			})
			t.Logf("%d positions with a win in one turn", found)
		})
	}
}

func TestTopLevelBlocks(t *testing.T) {
	du := duels()
	for _, def := range strengthGames(t) {
		d := du[def.ID]
		if !d.block {
			continue
		}
		t.Run(def.ID, func(t *testing.T) {
			t.Parallel()
			found, missed := 0, 0
			positions(t, def, d, `{"mode":"two"}`, 2, func(g kit.Game) bool {
				if seq, _ := winTurn(t, def, d, g, 3); seq != nil {
					return false // a win comes first
				}
				if d.decided != nil && d.decided(getView(g)) {
					return false
				}
				ends, full := turnEnds(t, def, d, g, 3)
				if !full {
					return false
				}
				safe, unsafe := 0, 0
				for _, e := range ends {
					if getView(e)["over"] == true {
						continue
					}
					seq, f := winTurn(t, def, d, e, 3)
					switch {
					case seq != nil:
						unsafe++
					case f:
						safe++
					}
				}
				if safe == 0 || unsafe == 0 {
					return false // nothing to choose: no test
				}
				side := num(getView(g)["turn"])
				tg := withMode(t, def, g, "tablet", d.top, 3-side)
				tabletTurn(t, tg)
				if getView(tg)["over"] != true {
					if seq, _ := winTurn(t, def, d, withMode(t, def, tg, "two", 0, 0), 3); seq != nil {
						missed++
						t.Errorf("left the player a win in one turn (%v), %d of %d turns were safe; before %s\nafter %s",
							seq, safe, safe+unsafe, viewJSON(g, nil), viewJSON(tg, nil))
					}
				}
				found++
				return found >= strengthCases
			})
			t.Logf("%d positions with a threat to block, %d missed", found, missed)
		})
	}
}

// childAction is one action of a child who plays simply but not blindly: a win in one turn first; else a move that
// leaves the tablet no win in one turn; among those, half the time the app's hint (where the game has one), else any.
func childAction(t *testing.T, def kit.Def, d duel, g kit.Game, r *rand.Rand) string {
	two := withMode(t, def, g, "two", 0, 0)
	if seq, _ := winTurn(t, def, d, two, 2); seq != nil {
		return seq[0]
	}
	v := getView(two)
	side := num(v["turn"])
	var safe, all []string
	for _, a := range d.legal(v) {
		c := withMode(t, def, g, "two", 0, 0)
		if c.Act(json.RawMessage(a)) != nil {
			continue
		}
		all = append(all, a)
		cv := getView(c)
		if cv["over"] == true || num(cv["turn"]) == side {
			safe = append(safe, a) // the turn goes on: no look ahead
			continue
		}
		if seq, _ := winTurn(t, def, d, c, 2); seq == nil {
			safe = append(safe, a)
		}
	}
	if d.hint != nil && r.IntN(2) == 0 && two.Act(json.RawMessage(`{"hint":true}`)) == nil {
		if h := d.hint(getView(two)); h != "" && (len(safe) == 0 || slices.Contains(safe, h)) {
			return h
		}
	}
	if len(safe) > 0 {
		return safe[r.IntN(len(safe))]
	}
	return all[r.IntN(len(all))]
}

// A child (childAction) must win some games against level 1: the rules call level 1 the level for children.
func TestChildCanWin(t *testing.T) {
	du := duels()
	for _, def := range strengthGames(t) {
		d := du[def.ID]
		t.Run(def.ID, func(t *testing.T) {
			t.Parallel()
			const games = 12 // the tablet waits about 0.6 s a move at level 1
			wins, draws := 0, 0
			for i := 0; i < games; i++ {
				human := 1 + i%2
				g, err := def.New(json.RawMessage(fmt.Sprintf(`{"mode":"tablet","level":1,"human":%d}`, human)), kit.Rand(uint64(i), 3))
				if err != nil {
					t.Fatal(err)
				}
				r := rand.New(rand.NewPCG(uint64(i), 4))
				for step := 0; step < 600; step++ {
					v := getView(g)
					if v["over"] == true {
						break
					}
					if num(v["turn"]) != human {
						tabletTurn(t, g)
						continue
					}
					a := childAction(t, def, d, g, r)
					if err := g.Act(json.RawMessage(a)); err != nil {
						t.Fatalf("child's action %s: %v", a, err)
					}
				}
				v := getView(g)
				switch {
				case v["over"] != true:
					t.Fatalf("game %d did not end", i)
				case d.won(v, human):
					wins++
				case !d.won(v, 3-human):
					draws++
				}
			}
			t.Logf("level 1: the child won %d of %d games, %d draws", wins, games, draws)
			if wins == 0 {
				t.Errorf("level 1: the child won no game of %d", games)
			}
		})
	}
}
