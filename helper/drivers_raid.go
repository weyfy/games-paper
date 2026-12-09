package main

import (
	"fmt"
	"math/rand/v2"
)

// raidDriver: the move maker of Night raid (games/raid), pack G6a. Set-up: Quick set-up, swaps of two own cells
// (some outside the own rows), a whole set-up the game must refuse, Ready. Play: the moves the view offers and
// some it does not (off the board, two cells back). One tablet plays against the tablet at the lowest and the
// highest level; people play only on two tablets (the seat tests play both seats of the linked mode).
func raidDriver(d map[string]driver) {
	d["raid"] = driver{opts: nil,
		tablet: []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":3}`},
		keys:   []string{"quick", "swap", "setup", "ready", "move", "again"}, max: 1200,
		over:  func(v view) bool { return v["phase"] == "over" },
		cands: raidCands}
}

func raidCands(v view, r *rand.Rand, step int) []string {
	out := []string{`{"again":true}`, fmt.Sprintf(`{"move":{"f":%d,"t":%d}}`, r.IntN(66)-1, r.IntN(66)-1)}
	switch v["phase"] {
	case "place":
		out = append(out, `{"quick":true}`, `{"ready":true}`, `{"ready":true}`,
			fmt.Sprintf(`{"swap":[%d,%d]}`, 48+r.IntN(16), 48+r.IntN(16)),
			fmt.Sprintf(`{"swap":[%d,%d]}`, r.IntN(64), r.IntN(64)),
			`{"setup":[{"at":48,"rank":7}]}`)
	case "play":
		ts := arr(v, "targets")
		for i, x := range ts {
			if len(ts) < 12 || r.IntN(len(ts)/6+1) == 0 || i == 0 {
				t := obj(x)
				out = append(out, fmt.Sprintf(`{"move":{"f":%d,"t":%d}}`, num(t["f"]), num(t["t"])))
			}
		}
		if len(ts) > 0 {
			t := obj(ts[r.IntN(len(ts))])
			out = append(out, fmt.Sprintf(`{"move":{"f":%d,"t":%d}}`, num(t["f"]), num(t["f"])-16))
		}
	}
	return out
}
