package main

import (
	"math/rand/v2"
	"strconv"
	"strings"
)

// soloGames adds the drivers of the patience pack (kit/solo): random play from the view's targets, a deal, a
// finish and a hint now and then, undo rarely, and moves that must fail (a stock card, a pile that is not there).
func soloGames(d map[string]driver) {
	levels := map[string][]int{"spider": {1, 2, 4}, "freecells": {4, 3, 2}, "golf": {1, 2}, "pyramid": {1, 2},
		"yukon": {1, 2}, "clock": {1}}
	for id, lv := range levels {
		var opts []string
		for _, l := range lv {
			opts = append(opts, `{"level":`+strconv.Itoa(l)+`}`)
		}
		d[id] = driver{transient: []string{"hint"}, opts: opts, keys: []string{"deal", "undo", "hint", "finish", "from", "n", "to"},
			max: 300, noEnd: true, over: func(v view) bool { return v["won"] == true },
			cands: func(v view, r *rand.Rand, step int) []string {
				out := []string{`{"deal":true}`, `{"finish":true}`, `{"hint":true}`, `{"from":"s"}`, `{"from":"t99"}`}
				targets, _ := v["targets"].(map[string]any)
				for k, tos := range targets {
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
