package main

import (
	"fmt"
	"math/rand/v2"
)

// cardDuels: the drivers of the card games of pack G2 (Cribbage, Old maid, Spite and malice, Hearts). Each plays
// against the tablet at its lowest and its highest level; the candidates hold every move of the view's own hand
// and some that the game must refuse.
func cardDuels(d map[string]driver, over func(view) bool) {
	tab := []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":3}`}
	bad := []string{`{"play":"ZZ"}`, `{"play":7}`, `{"again":true}`}
	pick := func(r *rand.Rand, h []int, n int) string {
		if len(h) < n {
			return cardList(h)
		}
		p := r.Perm(len(h))[:n]
		out := make([]int, n)
		for i, j := range p {
			out[i] = h[j]
		}
		return cardList(out)
	}
	d["cribbage"] = driver{opts: tab, tablet: tab, keys: []string{"crib", "play", "next", "again"}, max: 2000, over: over,
		cands: func(v view, r *rand.Rand, step int) []string {
			h := hand(v)
			out := append([]string{`{"next":true}`, `{"next":true}`, `{"crib":` + pick(r, h, 2) + `}`, `{"crib":` + pick(r, h, 3) + `}`}, bad...)
			for _, c := range h {
				out = append(out, `{"play":`+card(c)+`}`)
			}
			return out
		}}
	one := []string{`{"mode":"tablet","level":1}`} // Old maid is luck only: the tablet has one level
	d["oldmaid"] = driver{opts: one, tablet: one, keys: []string{"draw", "at", "mix", "again"}, max: 1500, over: over,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["theirCount"])
			out := []string{fmt.Sprintf(`{"draw":true,"at":%d}`, r.IntN(max(1, n))), fmt.Sprintf(`{"draw":true,"at":%d}`, n), `{"draw":true,"at":-1}`}
			// A mix of the own fan goes at any time, also while the other seat draws, and is no draw: rare, and only
			// on the own turn, so an actor waiting for a slow other seat does not count mixes as moves.
			if v["myTurn"] == true {
				out = append(out, rare(r, 20, `{"mix":true}`)...)
			}
			return append(out, rare(r, 40, `{"again":true}`)...)
		}}
	d["spite"] = driver{opts: tab, tablet: tab, keys: []string{"hand", "stock", "side", "to", "discard", "again"}, max: 4000, over: over,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := append([]string{`{"hand":"AS","discard":4}`, `{"stock":true,"to":4}`}, bad...)
			for b := 0; b < 4; b++ {
				out = append(out, fmt.Sprintf(`{"stock":true,"to":%d}`, b))
				for to := 0; to < 4; to++ {
					out = append(out, fmt.Sprintf(`{"side":%d,"to":%d}`, b, to))
				}
			}
			for _, x := range arr(v, "mine") {
				c := `"` + fmt.Sprint(x) + `"`
				out = append(out, fmt.Sprintf(`{"hand":%s,"to":%d}`, c, r.IntN(4)), fmt.Sprintf(`{"hand":%s,"to":%d}`, c, r.IntN(4)))
				out = append(out, fmt.Sprintf(`{"hand":%s,"discard":%d}`, c, r.IntN(4)))
			}
			return out
		}}
	d["hearts"] = driver{opts: tab, tablet: tab, keys: []string{"pass", "play", "next", "again"}, max: 3000, over: over,
		cands: func(v view, r *rand.Rand, step int) []string {
			h := hand(v)
			out := append([]string{`{"next":true}`, `{"pass":` + pick(r, h, 3) + `}`, `{"pass":` + pick(r, h, 2) + `}`}, bad...)
			for _, c := range h {
				out = append(out, `{"play":`+card(c)+`}`)
			}
			return out
		}}
}
