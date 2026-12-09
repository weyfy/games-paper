package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// cardDuels: the drivers of the card games of pack G2 (Cribbage, Old maid, Spite and malice, Hearts) and of Skat and Doppelkopf. Each plays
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
	// Skat: one person and two tablet places; the second form has a 24-deal evening with every home rule.
	skatOpts := []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":2,"deals":24,"kontra":true,"ramsch":true,"bock":true,"tour":true}`}
	d["skat"] = driver{opts: skatOpts, tablet: tab, max: 4000, over: over,
		keys:  []string{"bid", "hold", "pass", "take", "hand", "push", "put", "declare", "say", "play", "next", "again"},
		cands: skatCands(pick, bad)}
	// Doppelkopf: one person and three tablet places; the other forms hold every list length and every switch.
	dkOpts := []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":2,"deals":16,"noNines":true,"poverty":true,"second":true}`,
		`{"mode":"tablet","level":3,"deals":24,"duty":true,"poverty":true}`}
	d["doppelkopf"] = driver{opts: dkOpts, tablet: tab, max: 12000, over: over,
		keys:  []string{"healthy", "reserve", "solo", "wedding", "poverty", "pass", "take", "give", "say", "play", "next", "again"},
		cands: doppelkopfCands(pick, bad)}
	// Canasta: one person against the tablet; the other forms hold each goal.
	caOpts := []string{`{"mode":"tablet","level":1,"goal":1500}`, `{"mode":"tablet","level":2,"goal":3000}`, `{"mode":"tablet","level":3}`}
	d["canasta"] = driver{opts: caOpts, tablet: tab, max: 6000, over: over,
		keys: []string{"draw", "take", "meld", "discard", "next", "again"}, cands: canastaCands}
}

// canastaCands: draw, the pile taken in each way (nothing, two naturals, one and a wild card), every meld of three
// and of two with a wild card, all of them at once, one card onto each own meld, a discard of each kind held,
// Next, and some actions the game must refuse. A card goes by its kind: "K", "T", "3", "2", "X" (the joker).
func canastaCands(v view, r *rand.Rand, step int) []string {
	held := map[string]int{}
	var kinds []string
	for _, c := range arr(v, "hand") {
		f := fmt.Sprint(c)
		k := f[:1]
		if f == "JK" {
			k = "X"
		}
		if held[k] == 0 {
			kinds = append(kinds, k)
		}
		held[k]++
	}
	wild := func(k string) bool { return k == "2" || k == "X" }
	out := []string{`{"draw":true}`, `{"next":true}`, `{"take":[]}`, `{"discard":"Z"}`, `{"meld":[{"k":"K","n":-1}]}`,
		`{"take":[{"k":"Q","n":9}]}`, `{"meld":[]}`}
	if top := arr(v, "top"); len(top) == 1 {
		f := fmt.Sprint(top[0])
		k := f[:1]
		out = append(out, fmt.Sprintf(`{"take":[{"k":"%s","n":2}]}`, k), fmt.Sprintf(`{"take":[{"k":"%s","n":1,"two":1}]}`, k),
			fmt.Sprintf(`{"take":[{"k":"%s","n":1,"joker":1}]}`, k))
	}
	var three, all []string
	for _, k := range kinds {
		out = append(out, fmt.Sprintf(`{"discard":"%s"}`, k))
		if wild(k) || k == "3" {
			continue
		}
		if held[k] >= 3 {
			g := fmt.Sprintf(`{"k":"%s","n":%d}`, k, held[k])
			three = append(three, g)
			out = append(out, `{"meld":[`+g+`]}`)
		}
		if held[k] == 2 && held["2"] > 0 {
			all = append(all, fmt.Sprintf(`{"k":"%s","n":2,"two":1}`, k))
		}
		if held[k] == 2 && held["X"] > 0 {
			out = append(out, fmt.Sprintf(`{"meld":[{"k":"%s","n":2,"joker":1}]}`, k))
		}
	}
	if len(three)+len(all) > 0 {
		out = append(out, `{"meld":[`+strings.Join(append(three, all...), ",")+`]}`)
	}
	if ms, ok := v["melds"].([]any); ok && len(ms) == 2 {
		for _, m := range list2(ms[0]) {
			mm, _ := m.(map[string]any)
			k := fmt.Sprint(mm["k"])
			if held[k] > 0 {
				out = append(out, fmt.Sprintf(`{"meld":[{"k":"%s","n":%d}]}`, k, held[k]))
			}
			if held["2"] > 0 {
				out = append(out, fmt.Sprintf(`{"meld":[{"k":"%s","two":1}]}`, k))
			}
			if held["X"] > 0 {
				out = append(out, fmt.Sprintf(`{"meld":[{"k":"%s","joker":1}]}`, k))
			}
		}
	}
	return append(out, rare(r, 40, `{"again":true}`)...)
}

func list2(x any) []any { l, _ := x.([]any); return l }

// doppelkopfCands: healthy and a reservation, every solo and one that is none, the wedding, poverty, the answers,
// three and two cards to give, every announcement and one past black, and every card of the hand.
func doppelkopfCands(pick func(*rand.Rand, []int, int) string, bad []string) func(v view, r *rand.Rand, step int) []string {
	solos := []string{"diamonds", "hearts", "spades", "clubs", "queens", "jacks", "fleshless", "grand"}
	return func(v view, r *rand.Rand, step int) []string {
		h := hand(v)
		out := append([]string{`{"next":true}`, `{"healthy":true}`, `{"reserve":true}`, `{"wedding":true}`, `{"poverty":true}`,
			`{"pass":true}`, `{"take":true}`, `{"give":` + pick(r, h, 3) + `}`, `{"give":` + pick(r, h, 2) + `}`,
			fmt.Sprintf(`{"say":%d}`, 1+r.IntN(6))}, bad[:2]...)
		for _, k := range solos { // each solo and one no game knows: at "name your reservation" only a solo may be left
			out = append(out, fmt.Sprintf(`{"solo":"%s"}`, k))
		}
		for _, c := range h {
			out = append(out, `{"play":`+card(c)+`}`)
		}
		return append(out, rare(r, 40, `{"again":true}`)...)
	}
}

// skatCands: every bid the view offers and one that is no game value, the answers, the Skat, two cards and one
// card to put away, random declarations (some the game must refuse), the Kontra words and every card of the hand.
func skatCands(pick func(*rand.Rand, []int, int) string, bad []string) func(v view, r *rand.Rand, step int) []string {
	kinds := []string{"clubs", "spades", "hearts", "diamonds", "grand", "null", "trumps"}
	return func(v view, r *rand.Rand, step int) []string {
		h := hand(v)
		out := append([]string{`{"next":true}`, `{"bid":19}`, `{"hold":true}`, `{"pass":true}`, `{"take":true}`,
			`{"hand":true}`, `{"push":true}`, `{"say":"kontra"}`, `{"say":"re"}`, `{"say":"no"}`, `{"say":"double"}`,
			`{"put":` + pick(r, h, 2) + `}`, `{"put":` + pick(r, h, 1) + `}`, `{"declare":{"kind":"grand"}}`,
			fmt.Sprintf(`{"declare":{"kind":"%s"}}`, kinds[r.IntN(4)])}, bad[:2]...)
		for _, b := range arr(v, "bids") {
			out = append(out, fmt.Sprintf(`{"bid":%d}`, num(b)))
		}
		for range 2 {
			out = append(out, fmt.Sprintf(`{"declare":{"kind":"%s","hand":%t,"schneider":%t,"schwarz":%t,"ouvert":%t}}`,
				kinds[r.IntN(len(kinds))], r.IntN(2) == 0, r.IntN(3) == 0, r.IntN(5) == 0, r.IntN(6) == 0))
		}
		for _, c := range h {
			out = append(out, `{"play":`+card(c)+`}`)
		}
		return append(out, rare(r, 40, `{"again":true}`)...)
	}
}
