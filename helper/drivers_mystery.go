package main

import (
	"fmt"
	"math/rand/v2"
)

// mysteryCards: the driver of Mystery cards. One person with three or two tablet seats, at the lowest and the
// highest level, the sheet by hand and filling itself. The candidates: questions of two and three cards to each
// other seat, with and without a lantern, each card the view lets me show, now and then a final answer, sheet
// marks, the switches, and some actions the game must refuse.
func mysteryCards(d map[string]driver, over func(view) bool) {
	opts := []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":2,"places":3,"fill":false}`,
		`{"mode":"tablet","level":3,"places":4,"fill":true}`}
	tab := []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":3,"places":3}`}
	d["mystery"] = driver{opts: opts, tablet: tab, max: 2000, over: over,
		keys: []string{"ask", "to", "lantern", "show", "answer", "mark", "fill", "taught", "again"}, cands: mysteryCands}
}

func mysteryCands(v view, r *rand.Rand, step int) []string {
	places := max(3, num(v["places"]))
	out := []string{`{"show":99}`, `{"ask":[0],"to":1}`, `{"answer":[0,1]}`, `{"ask":[0,1],"to":0}`, `{"again":true}`}
	if v["myTurn"] == true && v["step"] == "ask" {
		for range 4 {
			n := 2 + r.IntN(2)
			cs := r.Perm(19)[:n]
			out = append(out, fmt.Sprintf(`{"ask":%s,"to":%d,"lantern":%t}`, js(cs), 1+r.IntN(places-1), r.IntN(2) == 0))
		}
		out = append(out, rare(r, 8, fmt.Sprintf(`{"answer":[%d,%d,%d]}`, r.IntN(5), 5+r.IntN(6), 11+r.IntN(8)))...)
	}
	for _, c := range arr(v, "canShow") {
		out = append(out, fmt.Sprintf(`{"show":%d}`, num(c)), fmt.Sprintf(`{"show":%d}`, num(c)))
	}
	out = append(out, rare(r, 6, fmt.Sprintf(`{"mark":[%d,%d,%d]}`, r.IntN(19), r.IntN(places), r.IntN(4)))...)
	out = append(out, rare(r, 40, fmt.Sprintf(`{"fill":%t}`, r.IntN(2) == 0))...)
	out = append(out, rare(r, 30, `{"taught":true}`)...)
	return out
}
