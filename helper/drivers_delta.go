package main

import (
	"fmt"
	"math/rand/v2"
)

// riverDelta: the driver of River delta (games/delta), pack G8.
//
// Two people at one tablet, the short and the long game, the tablet seat at the lowest and the highest level.
// The candidates hold the steps the view offers (a hut, a hall, a boat where its why is empty, a delivery, a
// feast, the market, an offer, the answer to one, the end of the turn) and some the game must refuse. The end
// of the turn comes often enough that random play reaches the end of the last season.
func riverDelta(d map[string]driver) {
	d["delta"] = driver{opts: []string{`{"mode":"same","level":1,"short":true}`, `{"mode":"same","level":1}`},
		tablet: []string{`{"mode":"tablet","level":1,"short":true}`, `{"mode":"tablet","level":3}`},
		keys:   []string{"hut", "hall", "boat", "feast", "sell", "buy", "give", "want", "back", "accept", "refuse", "deliver", "end"},
		max:    4000, over: overField, cands: deltaCands}
}

func deltaCands(v view, r *rand.Rand, step int) []string {
	bad := []string{`{"hut":-1}`, `{"hall":99}`, `{"boat":-1}`, `{"sell":4}`, `{"buy":-1}`, `{"deliver":99}`,
		`{"give":[0,0,0,0],"want":[1,0,0,0]}`, `{"give":[9,0,0,0],"want":[0,1,0,0]}`, `{"give":[1,0,0,0],"want":[1,0,0,0]}`}
	out := []string{bad[r.IntN(len(bad))]}
	if v["over"] == true {
		return out
	}
	you := num(v["you"])
	if of := obj(v["offer"]); of != nil {
		if num(of["from"]) != you {
			if of["why"] == "" {
				out = append(out, `{"accept":true}`)
			}
			return append(out, `{"refuse":true}`, `{"accept":true}`)
		}
		return append(out, `{"back":true}`, `{"end":true}`)
	}
	if v["myTurn"] != true {
		return append(out, `{"end":true}`)
	}
	// The end of the turn: about one step in five.
	out = append(out, `{"end":true}`, `{"end":true}`)
	for i, x := range arr(v, "tiles") {
		t := obj(x)
		if t["hut"] == "" {
			out = append(out, fmt.Sprintf(`{"hut":%d}`, i))
		}
		if t["hallWhy"] == "" {
			out = append(out, fmt.Sprintf(`{"hall":%d}`, i))
		}
	}
	for i, w := range arr(v, "boatWhy") {
		if w == "" {
			out = append(out, fmt.Sprintf(`{"boat":%d}`, i))
		}
	}
	for _, x := range arr(v, "orders") {
		if o := obj(x); o["why"] == "" {
			out = append(out, fmt.Sprintf(`{"deliver":%d}`, num(o["id"])))
		}
	}
	if v["feast"] == "" {
		out = append(out, `{"feast":true}`)
	}
	me := obj(arr(v, "players")[you])
	goods, _ := me["goods"].([]any)
	if num(v["steps"]) > 0 && len(goods) == 4 {
		k := r.IntN(4)
		if num(goods[k]) > 0 {
			out = append(out, fmt.Sprintf(`{"sell":%d}`, k))
		}
		buy, _ := v["buy"].([]any)
		if len(buy) == 4 && num(me["shells"]) >= num(buy[k]) {
			out = append(out, fmt.Sprintf(`{"buy":%d}`, k))
		}
	}
	if num(v["offers"]) > 0 && len(goods) == 4 && r.IntN(3) == 0 {
		g, w := r.IntN(4), r.IntN(4)
		if g != w && num(goods[g]) > 0 {
			give, want := [4]int{}, [4]int{}
			give[g], want[w] = 1, 1+r.IntN(2)
			out = append(out, js(map[string]any{"give": give, "want": want}))
		}
	}
	return out
}
