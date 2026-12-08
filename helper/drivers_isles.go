package main

import (
	"fmt"
	"math/rand/v2"
)

// islesAndCup: the drivers of Isles (games/conquest) and the Dice cup (games/dicecup), pack G5.
//
// Isles: 2 to 4 people at one tablet, short and normal games, tablet and real dice. The candidates hold the
// steps the view offers (place on an own region, a battle from each own region with two armies or more, a move,
// the end of the turn, the typed throw) and some the game must refuse. The cup has no end: it throws, holds and
// changes its count until the step limit.
func islesAndCup(d map[string]driver) {
	d["conquest"] = driver{opts: []string{fmt.Sprintf(`{"players":%s,"dice":"tablet","length":"short"}`, seats(2, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"real","length":"normal"}`, seats(3, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"tablet","length":"short"}`, seats(4, 0))},
		tablet: []string{fmt.Sprintf(`{"players":%s,"dice":"tablet","length":"short"}`, seats(2, 1)),
			fmt.Sprintf(`{"players":%s,"dice":"real","length":"short"}`, seats(3, 3)),
			fmt.Sprintf(`{"players":%s,"dice":"tablet","length":"normal"}`, allTablet(4, 3))},
		keys: []string{"place", "attack", "throw", "move", "end"}, max: 4000, over: overField, cands: islesCands}

	d["dicecup"] = driver{opts: []string{`{}`, `{"dice":1}`, `{"dice":6}`}, keys: []string{"throw", "hold", "count"},
		max: 300, noEnd: true, over: func(v view) bool { return false },
		cands: func(v view, r *rand.Rand, step int) []string {
			return []string{`{"throw":true}`, `{"throw":true}`, fmt.Sprintf(`{"hold":%d}`, r.IntN(7)-1),
				fmt.Sprintf(`{"count":%d}`, r.IntN(8)), `{"throw":false}`}
		}}
}

func islesCands(v view, r *rand.Rand, step int) []string {
	can := obj(v["can"])
	seat := num(can["seat"])
	regions := arr(v, "regions")
	out := []string{`{"end":true}`, `{"place":{"at":-1,"n":1}}`, `{"attack":{"from":0,"to":0,"dice":1}}`, `{"throw":[7]}`}
	if n := num(can["throw"]); n > 0 {
		dice := make([]int, n)
		for i := range dice {
			dice[i] = 1 + r.IntN(6)
		}
		out = append(out, js(map[string]any{"throw": dice}), js(map[string]any{"throw": dice}), js(map[string]any{"throw": dice[:n-1]}))
	}
	var own []int
	for i, x := range regions {
		if num(obj(x)["owner"]) == seat {
			own = append(own, i)
		}
	}
	if len(own) == 0 {
		return out
	}
	if can["place"] == true {
		at := own[r.IntN(len(own))]
		out = append(out, fmt.Sprintf(`{"place":{"at":%d,"n":%d}}`, at, num(v["left"])), fmt.Sprintf(`{"place":{"at":%d,"n":1}}`, at),
			fmt.Sprintf(`{"place":{"at":%d,"n":%d}}`, at, num(v["left"])+1))
	}
	if can["attack"] == true {
		for _, i := range own {
			rg := obj(regions[i])
			a := num(rg["armies"])
			if a < 2 {
				continue
			}
			for _, x := range rg["nb"].([]any) {
				t := num(x)
				if num(obj(regions[t])["owner"]) != seat {
					out = append(out, fmt.Sprintf(`{"attack":{"from":%d,"to":%d,"dice":%d}}`, i, t, min(3, a-1)))
				}
			}
		}
		if r.IntN(4) == 0 {
			a, b := own[r.IntN(len(own))], own[r.IntN(len(own))]
			out = append(out, fmt.Sprintf(`{"move":{"from":%d,"to":%d,"n":1}}`, a, b))
		}
	}
	return out
}
