package main

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"gamespaper/games/wordsteps"
)

// soloGames adds the drivers of the patience pack (kit/solo): random play from the view's targets, a deal, a
// finish and a hint now and then, undo rarely, and moves that must fail (a stock card, a pile that is not there).
// A game ends won, or lost with no move left: the view is over and offers neither a target nor a deal (the page
// shows the end card). A deal proven dead while moves are left is no end here: a person may still play on.
func soloGames(d map[string]driver) {
	levels := map[string][]int{"spider": {1, 2, 4}, "freecells": {4, 3, 2}, "golf": {1, 2}, "pyramid": {1, 2},
		"yukon": {1, 2}, "clock": {1}}
	for id, lv := range levels {
		var opts []string
		for _, l := range lv {
			opts = append(opts, `{"level":`+strconv.Itoa(l)+`}`)
		}
		d[id] = driver{transient: []string{"hint"}, opts: opts, keys: []string{"deal", "undo", "hint", "finish", "from", "n", "to"},
			max: 300, noEnd: true, over: soloOver,
			cands: func(v view, r *rand.Rand, step int) []string {
				out := []string{`{"deal":true}`, `{"finish":true}`, `{"hint":true}`, `{"from":"s"}`, `{"from":"t99"}`}
				targets, _ := v["targets"].(map[string]any)
				// In a fixed order: the actor's --seed then gives the same moves on the same deal.
				for _, k := range slices.Sorted(maps.Keys(targets)) {
					tos := targets[k]
					from, n, _ := strings.Cut(k, ":")
					nn, _ := strconv.Atoi(n)
					for _, to := range tos.([]any) {
						out = append(out, js(map[string]any{"from": from, "n": nn, "to": to}))
					}
					out = append(out, js(map[string]any{"from": from, "n": nn}))
				}
				return append(out, rare(r, 20, `{"undo":true}`)...)
			}}
	}
}

// soloOver: the deal is won, or over with no move left (no target, no deal).
func soloOver(v view) bool {
	return v["won"] == true || (v["over"] == true && len(obj(v["targets"])) == 0 && v["canDeal"] != true)
}

// penDiceGames adds the drivers of pack G1: Word steps, Dice sheets, Racetrack (more games of the pack follow below).
func penDiceGames(d map[string]driver) {
	d["racetrack"] = driver{opts: []string{`{}`, `{"track":"today"}`, `{"mode":"tablet","level":0,"track":"t3"}`},
		tablet: []string{`{"mode":"tablet","level":1,"track":"t2"}`, `{"mode":"tablet","level":3,"track":"t5"}`},
		keys:   []string{"pick", "again"}, max: 300, over: overField, cands: racetrackCands}
	d["dicesheets"] = driver{opts: []string{`{}`, `{"mode":"tablet","level":0}`},
		tablet: []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":3}`},
		keys:   []string{"write", "again"}, max: 200, over: overField, cands: dicesheetsCands}
	d["wordsteps"] = driver{opts: []string{`{}`, `{"mode":"alone","lang":"de","len":4}`, `{"mode":"alone","lang":"en","len":4}`,
		`{"mode":"alone","lang":"en","len":5,"today":true}`},
		keys: []string{"word", "back", "giveUp", "again"}, max: 200, over: overField, cands: wordstepsCands}
	// Folded drawing needs two tablets, like Draw and guess: on one tablet every action is refused.
	d["folded"] = driver{opts: []string{`{}`}, keys: []string{"stroke", "undo", "fold", "back", "again"}, max: 6, noEnd: true,
		over: func(v view) bool { return v["phase"] == "end" }, cands: foldedCands,
		alone: func(v view) bool { return v["mode"] == "none" }}
}

// foldedCands draws random lines (now and then a bad one), takes one back, folds once the part has a line,
// opens the fold again now and then, and asks for two new figures at the end.
func foldedCands(v view, r *rand.Rand, step int) []string {
	if num(v["part"]) >= 3 {
		return []string{`{"again":true}`, `{"fold":true}`}
	}
	out := []string{js(map[string]any{"stroke": stroke(r, 1000, 600, false)}), js(map[string]any{"stroke": stroke(r, 1000, 600, r.IntN(3) == 0)})}
	out = append(out, rare(r, 10, `{"undo":true}`)...)
	out = append(out, rare(r, 10, `{"again":true}`)...)
	if v["done"] == true {
		return append(out, rare(r, 20, `{"back":true}`)...)
	}
	if num(v["lines"]) > 0 {
		out = append(out, `{"fold":true}`)
	}
	return out
}

// wordstepsCands climbs toward the goal: the next words that bring a letter of the goal (or any next word), a step
// back now and then, a word that is no step, and later the end by giving up.
func wordstepsCands(v view, r *rand.Rand, step int) []string {
	if v["over"] == true {
		return []string{`{"again":true}`}
	}
	if v["ended"] == true {
		return []string{`{"again":true}`, `{"back":true}`}
	}
	lang, n, goal := fmt.Sprint(v["lang"]), num(v["len"]), []rune(fmt.Sprint(v["goal"]))
	last, used := fmt.Sprint(v["start"]), map[string]bool{fmt.Sprint(v["start"]): true}
	for _, s := range arr(v, "steps") {
		last = fmt.Sprint(s)
		used[last] = true
	}
	near := func(w string) int {
		k := 0
		for i, c := range []rune(w) {
			if i < len(goal) && c == goal[i] {
				k++
			}
		}
		return k
	}
	var better, any []string
	for _, w := range wordsteps.Next(lang, n, last) {
		if used[w] {
			continue
		}
		if near(w) > near(last) {
			better = append(better, w)
		}
		any = append(any, w)
	}
	out := []string{`{"word":"zzzz"}`, `{"word":"` + last + `"}`, `{"again":true}`}
	pick := better
	if len(pick) == 0 || r.IntN(5) == 0 {
		pick = any
	}
	for i := 0; i < 3 && len(pick) > 0; i++ {
		out = append(out, js(map[string]string{"word": pick[r.IntN(len(pick))]}))
	}
	if len(any) == 0 || len(used) > num(v["maxSteps"]) {
		out = append(out, `{"back":true}`)
	}
	out = append(out, rare(r, 12, `{"back":true}`)...)
	if step > 40 || len(any) == 0 {
		out = append(out, rare(r, 4, `{"giveUp":true}`)...)
	}
	return out
}

// dicesheetsCands writes a die's number in a free cell of the own sheet, now and then a number that is not on the
// dice or a cell that holds one; at the end it asks for another game.
func dicesheetsCands(v view, r *rand.Rand, step int) []string {
	if v["over"] == true {
		return []string{`{"again":true}`}
	}
	cells := arr(obj(v["mine"]), "cells")
	dice := arr(v, "dice")
	var free, full []int
	for c, n := range cells {
		if num(n) == 0 {
			free = append(free, c)
		} else {
			full = append(full, c)
		}
	}
	out := []string{`{"again":true}`, `{"write":{"cell":0,"n":7}}`}
	for i := 0; i < 4 && len(free) > 0 && len(dice) == 3; i++ {
		out = append(out, fmt.Sprintf(`{"write":{"cell":%d,"n":%d}}`, free[r.IntN(len(free))], num(dice[r.IntN(3)])))
	}
	if len(full) > 0 && len(dice) == 3 {
		out = append(out, fmt.Sprintf(`{"write":{"cell":%d,"n":%d}}`, full[r.IntN(len(full))], num(dice[0])))
	}
	return out
}

// racetrackCands taps one of the nine rings, mostly one that stays on the track; now and then a change of 2 or a
// pick while the car waits after a crash. At the end it asks for another race.
func racetrackCands(v view, r *rand.Rand, step int) []string {
	if v["over"] == true {
		return []string{`{"again":true}`}
	}
	out := []string{`{"again":true}`, `{"pick":{"dx":2,"dy":0}}`}
	var safe, all []string
	for _, x := range arr(v, "rings") {
		g := obj(x)
		a := fmt.Sprintf(`{"pick":{"dx":%d,"dy":%d}}`, num(g["dx"]), num(g["dy"]))
		all = append(all, a)
		if num(g["kind"]) != 1 {
			safe = append(safe, a)
		}
	}
	if len(all) == 0 {
		return append(out, `{"pick":{"dx":0,"dy":0}}`)
	}
	for range 3 {
		if len(safe) > 0 {
			out = append(out, safe[r.IntN(len(safe))])
		}
	}
	return append(out, all[r.IntN(len(all))])
}

// puzzleShelf adds the drivers of the puzzle shelf (pack G4): Pipes, Galaxies, Dominosa and Tents, alone. Each
// plays hints mostly, so it comes to the end, with random moves between them (wrong ones too, which a later hint
// takes back), places off the board, and undo now and then. Every size, set, level and today's puzzle once.
func puzzleShelf(d map[string]driver) {
	solved := func(v view) bool { return v["solved"] == true }
	d["pipes"] = driver{transient: []string{"hint", "why"},
		opts: []string{`{"size":5,"level":"easy"}`, `{"size":7,"level":"medium"}`, `{"size":9,"level":"hard"}`,
			`{"size":5,"level":"hard","today":true}`},
		keys: []string{"turn", "undo", "hint"}, max: 900, over: solved,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["size"]) * num(v["size"])
			out := []string{`{"hint":true}`, `{"hint":true}`, fmt.Sprintf(`{"turn":%d}`, r.IntN(n))}
			out = append(out, rare(r, 6, fmt.Sprintf(`{"turn":%d}`, r.IntN(n+2)-1))...)
			return append(out, rare(r, 10, `{"undo":true}`)...)
		}}
	d["galaxies"] = driver{transient: []string{"hint", "why"},
		opts: []string{`{"size":7,"level":"easy"}`, `{"size":10,"level":"hard"}`, `{"size":7,"level":"hard","today":true}`},
		keys: []string{"wall", "undo", "hint"}, max: 900, over: solved,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["size"])
			walls := 2 * n * (n - 1)
			out := []string{`{"hint":true}`, `{"hint":true}`, fmt.Sprintf(`{"wall":%d}`, r.IntN(walls))}
			out = append(out, rare(r, 6, fmt.Sprintf(`{"wall":%d}`, r.IntN(walls+2)-1))...)
			return append(out, rare(r, 10, `{"undo":true}`)...)
		}}
	d["dominosa"] = driver{transient: []string{"hint", "why"},
		opts: []string{`{"set":3,"level":"easy"}`, `{"set":4,"level":"hard"}`, `{"set":6,"level":"hard"}`,
			`{"set":6,"level":"easy","today":true}`},
		keys: []string{"pair", "undo", "hint"}, max: 900, over: solved,
		cands: func(v view, r *rand.Rand, step int) []string {
			places := len(arr(v, "marks"))
			out := []string{`{"hint":true}`, `{"hint":true}`, fmt.Sprintf(`{"pair":%d}`, r.IntN(places))}
			out = append(out, rare(r, 6, fmt.Sprintf(`{"pair":%d}`, r.IntN(places+2)-1))...)
			return append(out, rare(r, 10, `{"undo":true}`)...)
		}}
	d["tents"] = driver{transient: []string{"hint", "why"},
		opts: []string{`{"size":6,"level":"easy"}`, `{"size":8,"level":"medium"}`, `{"size":10,"level":"hard"}`,
			`{"size":6,"level":"hard","today":true}`},
		keys: []string{"tent", "grass", "undo", "hint"}, max: 900, over: solved,
		cands: func(v view, r *rand.Rand, step int) []string {
			// One random tap beside three hints: a random Grass on a filled board mostly takes a right mark away,
			// so more random taps would undo the hints on 10 x 10.
			n := num(v["size"]) * num(v["size"])
			tap := fmt.Sprintf(`{"tent":%d}`, r.IntN(n))
			if r.IntN(2) == 0 {
				tap = fmt.Sprintf(`{"grass":%d}`, r.IntN(n))
			}
			out := []string{`{"hint":true}`, `{"hint":true}`, `{"hint":true}`, tap}
			out = append(out, rare(r, 6, fmt.Sprintf(`{"tent":%d}`, r.IntN(n+2)-1))...)
			return append(out, rare(r, 10, `{"undo":true}`)...)
		}}
}
