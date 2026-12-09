// Move makers for every game: the random players of the property tests (play_test.go, secrecy_test.go) and of the actor
// (actor.go, entry --actor). Each driver gives candidate actions for a view; some are illegal on purpose, the game refuses them.
package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"gamespaper/games/wordlists"
	"gamespaper/kit/cards"
	"gamespaper/kit/table"
)

type view = map[string]any

// driver plays one game at random. cands gives actions to try; they may be illegal (each failure is checked).
type driver struct {
	opts   []string // New with each of these: every option value at least once, people only
	tablet []string // New with each of these: a tablet player at the lowest and the highest level
	keys   []string // the action fields, for hostile values
	cands  func(v view, r *rand.Rand, step int) []string
	over   func(v view) bool
	noEnd  bool // random play may never end this game (patience, fifteen): stop after max steps
	// alone: the game needs a second tablet and refuses every action on one (Draw and guess, Folded drawing).
	// Only then may random play find no action while the game is not over; anywhere else that is a fault.
	alone func(v view) bool
	max   int // steps before "no end"
	think time.Duration
	norm  func(v view) // drop fields that follow the wall clock
	// transient fields are not saved on purpose (the mark of the last hint): a loaded game shows them empty.
	transient []string
	serial    bool // its tablet subtests run one at a time (one shared engine)
}

func num(x any) int {
	f, _ := x.(float64)
	return int(f)
}

func arr(v view, k string) []any {
	a, _ := v[k].([]any)
	return a
}

func js(x any) string {
	b, err := json.Marshal(x)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func rare(r *rand.Rand, n int, s string) []string {
	if r.IntN(n) == 0 {
		return []string{s}
	}
	return nil
}

func obj(x any) view { o, _ := x.(map[string]any); return o }

func overField(v view) bool { o, _ := v["over"].(bool); return o }

// seats gives n players for a table game: seat 0 a person, the others the tablet at level lv (0: people).
func seats(n, lv int) string {
	ps := table.Defaults(n)
	for i := 1; i < n && lv > 0; i++ {
		ps[i].Tablet, ps[i].Level = true, lv
	}
	return js(ps)
}

// allTablet gives n tablet players at level lv: the game plays itself.
func allTablet(n, lv int) string {
	ps := table.Defaults(n)
	for i := range ps {
		ps[i].Tablet, ps[i].Level = true, lv
	}
	return js(ps)
}

func boardOpts(levels int, extra ...string) (people, tablet []string) {
	people = []string{`{"mode":"two"}`}
	for _, h := range []int{1, 2} {
		for _, lv := range []int{1, levels} {
			tablet = append(tablet, fmt.Sprintf(`{"mode":"tablet","level":%d,"human":%d}`, lv, h))
		}
	}
	if os.Getenv("GAMES_PLAY_LEVELS") == "all" {
		for lv := 2; lv < levels; lv++ {
			tablet = append(tablet, fmt.Sprintf(`{"mode":"tablet","level":%d,"human":1}`, lv))
		}
	}
	for _, e := range extra {
		people = append(people, `{"mode":"two",`+e+`}`)
		tablet = append(tablet, fmt.Sprintf(`{"mode":"tablet","level":%d,"human":1,%s}`, levels, e))
	}
	return
}

func drivers() map[string]driver {
	d := map[string]driver{}

	co, ct := []string{`{"mode":"two"}`, `{"mode":"two","clock":5}`}, []string{
		`{"mode":"tablet","side":"w","level":1}`, `{"mode":"tablet","side":"b","level":1}`,
		`{"mode":"tablet","side":"w","level":8}`, `{"mode":"tablet","side":"random","level":8,"clock":10}`}
	d["chess"] = driver{opts: co, tablet: ct, keys: []string{"move", "undo", "resign", "draw", "flag"}, max: 700,
		// Level 8 searches 5 s by design (chess.go, levels); one engine serves all chess games, so they run one at a time.
		think: 6 * time.Second, serial: true,
		cands: func(v view, r *rand.Rand, step int) []string {
			var out []string
			promo := map[string]bool{}
			for _, p := range arr(v, "promo") {
				promo[p.(string)] = true
			}
			legal, _ := v["legal"].(map[string]any)
			for from, tos := range legal {
				for _, to := range tos.([]any) {
					m := from + to.(string)
					if promo[m] {
						m += string("qrbn"[r.IntN(4)])
					}
					out = append(out, js(map[string]string{"move": m}))
				}
			}
			out = append(out, `{"move":"a1a1"}`, `{"move":"e2e5"}`, `{"move":"e7e8x"}`, `{"flag":true}`)
			out = append(out, rare(r, 40, `{"undo":true}`)...)
			out = append(out, rare(r, 400, `{"resign":true}`)...)
			return append(out, rare(r, 300, `{"draw":true}`)...)
		},
		over: func(v view) bool { return v["result"] != "" },
		norm: func(v view) { delete(v, "whiteMs"); delete(v, "blackMs"); delete(v, "running") }}

	d["sudoku"] = driver{transient: []string{"hint"}, opts: []string{`{"level":"easy"}`, `{"level":"medium"}`, `{"level":"hard"}`},
		keys: []string{"set", "note", "undo", "check", "hint"}, max: 400,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{`{"hint":-1}`, `{"hint":-1}`, `{"hint":` + strconv.Itoa(r.IntN(81)) + `}`}
			for k := 0; k < 3; k++ {
				out = append(out, fmt.Sprintf(`{"set":{"I":%d,"N":%d}}`, r.IntN(81), r.IntN(10)),
					fmt.Sprintf(`{"note":{"I":%d,"N":%d}}`, r.IntN(81), 1+r.IntN(9)))
			}
			out = append(out, rare(r, 10, `{"check":true}`)...)
			return append(out, rare(r, 15, `{"undo":true}`)...)
		},
		over: func(v view) bool { return v["solved"] == true }}

	d["nonogram"] = driver{transient: []string{"hint"}, opts: []string{`{"size":5}`, `{"size":10}`, `{"size":15}`, `{"size":5,"kind":"random"}`, `{"size":15,"kind":"random"}`},
		keys: []string{"set", "undo", "reset", "hint"}, max: 900,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["size"])
			out := []string{`{"hint":true}`, `{"hint":true}`}
			cells := []int{r.IntN(n * n)}
			if r.IntN(2) == 0 {
				cells = append(cells, r.IntN(n*n))
			}
			out = append(out, js(map[string]any{"set": map[string]any{"cells": cells, "v": r.IntN(3)}}))
			out = append(out, rare(r, 15, `{"undo":true}`)...)
			return append(out, rare(r, 200, `{"reset":true}`)...)
		},
		over: func(v view) bool { return v["solved"] == true }}

	d["bridges"] = driver{transient: []string{"hint"}, opts: []string{`{"size":"small"}`, `{"size":"medium"}`, `{"size":"large"}`},
		keys: []string{"link", "undo", "reset", "hint"}, max: 600,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := len(arr(v, "islands"))
			out := []string{`{"hint":true}`, `{"hint":true}`}
			for k := 0; k < 3; k++ {
				out = append(out, fmt.Sprintf(`{"link":{"A":%d,"B":%d}}`, r.IntN(n+1), r.IntN(n+1)))
			}
			// An overfull island refuses the hint: then undo must be there.
			if len(arr(v, "stuck")) > 0 {
				out = append(out, `{"undo":true}`)
			} else {
				out = append(out, rare(r, 6, `{"undo":true}`)...)
			}
			return append(out, rare(r, 20, `{"reset":true}`)...)
		},
		over: func(v view) bool { return v["solved"] == true }}

	fo, ft := boardOpts(5)
	d["fourrow"] = driver{opts: fo, tablet: ft, keys: []string{"drop", "undo"}, max: 300, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{fmt.Sprintf(`{"drop":%d}`, r.IntN(9)-1)}
			for c := 0; c < 7; c++ {
				out = append(out, fmt.Sprintf(`{"drop":%d}`, c))
			}
			return append(out, rare(r, 25, `{"undo":true}`)...)
		}}

	do, dt := boardOpts(3)
	for _, s := range []int{3, 5, 6} {
		do = append(do, fmt.Sprintf(`{"mode":"two","size":%d}`, s))
	}
	dt = append(dt, `{"mode":"tablet","size":6,"level":3,"human":2}`)
	d["dots"] = driver{opts: do, tablet: dt, keys: []string{"line", "undo"}, max: 600, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := len(arr(v, "drawn"))
			out := []string{fmt.Sprintf(`{"line":%d}`, r.IntN(n+2)-1)}
			for i, x := range arr(v, "drawn") {
				if num(x) == 0 {
					out = append(out, fmt.Sprintf(`{"line":%d}`, i))
				}
			}
			return append(out, rare(r, 25, `{"undo":true}`)...)
		}}

	d["goban"] = driver{opts: []string{`{"size":9}`, `{"size":13}`, `{"mode":"tablet","level":1,"human":1}`, `{"mode":"tablet","level":1,"human":2}`},
		tablet: []string{`{"mode":"tablet","level":2,"human":1}`, `{"mode":"tablet","level":3,"human":2}`},
		keys:   []string{"play", "pass", "undo", "resign", "mark", "done", "resume"}, max: 1200,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["size"])
			var out []string
			switch v["phase"] {
			case "count":
				out = append(out, fmt.Sprintf(`{"mark":%d}`, r.IntN(n*n)), `{"done":true}`)
				out = append(out, rare(r, 8, `{"resume":true}`)...)
			default:
				for k := 0; k < 6; k++ {
					out = append(out, fmt.Sprintf(`{"play":%d}`, r.IntN(n*n)))
				}
				for i, c := range arr(v, "cells") {
					if num(c) == 0 {
						out = append(out, fmt.Sprintf(`{"play":%d}`, i))
					}
				}
				// Pass is always legal: a board with only suicide points left needs it.
				out = append(out, `{"pass":true}`)
				out = append(out, rare(r, 2000, `{"resign":true}`)...)
			}
			return append(out, rare(r, 30, `{"undo":true}`)...)
		},
		over: func(v view) bool { return v["phase"] == "over" }}

	// Hidden word: every length and level; the candidates are words of the view's length, a non-word, a short
	// guess and an upper-case word.
	wordsOf := map[string][]string{}
	for _, lang := range []string{"de", "en"} {
		for n := wordlists.MinCheck; n <= wordlists.MaxCheck; n++ {
			wordsOf[lang+strconv.Itoa(n)] = wordlists.Words(lang, n, n)
		}
	}
	d["words"] = driver{opts: []string{`{"lang":"de","len":4,"level":1}`, `{"lang":"en","len":5,"level":2}`,
		`{"lang":"de","len":6,"level":3}`, `{"lang":"en","len":4,"level":3,"today":true}`, `{}`},
		keys: []string{"guess"}, max: 40, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			n, _ := v["len"].(float64)
			ws := wordsOf[fmt.Sprint(v["lang"])+strconv.Itoa(int(n))]
			if len(ws) == 0 {
				return []string{`{"guess":"zzzz"}`}
			}
			return []string{js(map[string]string{"guess": ws[r.IntN(len(ws))]}), js(map[string]string{"guess": strings.Repeat("z", int(n))}),
				`{"guess":"ab"}`, js(map[string]string{"guess": strings.ToUpper(ws[r.IntN(len(ws))])})}
		}}

	d["letters"] = driver{opts: []string{`{"lang":"de"}`, `{"lang":"en"}`}, keys: []string{"pick"}, max: 80, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			alpha := []rune(v["alpha"].(string))
			out := []string{`{"pick":"ab"}`, `{"pick":""}`, `{"pick":"1"}`}
			for _, a := range alpha {
				out = append(out, js(map[string]string{"pick": string(a)}))
			}
			return out
		}}

	d["patience"] = driver{transient: []string{"hint"}, opts: []string{`{"draw":1}`, `{"draw":3}`, `{"draw":1,"sure":false}`, `{"draw":3,"sure":false}`}, keys: []string{"draw", "undo", "finish", "from", "n", "to", "hint"},
		max: 500, noEnd: true, over: func(v view) bool { return v["won"] == true },
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{`{"draw":true}`, `{"finish":true}`, `{"hint":true}`, `{"from":"s"}`, `{"from":"t9"}`}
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

	d["fifteen"] = driver{opts: []string{`{"size":3}`, `{"size":4}`, `{"size":5}`}, keys: []string{"tap", "undo"}, max: 300,
		noEnd: true, over: func(v view) bool { return v["solved"] == true },
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["size"])
			out := []string{}
			for k := 0; k < 4; k++ {
				out = append(out, fmt.Sprintf(`{"tap":%d}`, r.IntN(n*n+2)-1))
			}
			// The tiles in line with the gap: a random tap alone may miss them all.
			gap := -1
			for i, x := range arr(v, "tiles") {
				if num(x) == 0 {
					gap = i
				}
			}
			for i := 0; gap >= 0 && n > 0 && i < n*n; i++ {
				if i != gap && (i/n == gap/n || i%n == gap%n) {
					out = append(out, fmt.Sprintf(`{"tap":%d}`, i))
				}
			}
			return append(out, rare(r, 20, `{"undo":true}`)...)
		}}

	d["mines"] = driver{transient: []string{"hint"}, opts: []string{`{"size":"small"}`, `{"size":"medium"}`, `{"size":"large"}`},
		keys: []string{"open", "flag", "undo", "hint"}, max: 900,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["w"]) * num(v["h"])
			out := []string{`{"hint":true}`, `{"hint":true}`}
			// The first tap makes the field: before it, Hint has nothing to go by.
			if v["started"] != true {
				out = append(out, fmt.Sprintf(`{"open":%d}`, r.IntN(n)))
			}
			out = append(out, rare(r, 3, fmt.Sprintf(`{"open":%d}`, r.IntN(n+2)-1))...)
			out = append(out, rare(r, 4, fmt.Sprintf(`{"flag":%d}`, r.IntN(n)))...)
			return append(out, rare(r, 10, `{"undo":true}`)...)
		},
		over: func(v view) bool { return v["won"] == true || v["lost"] == true }}

	d["pegs"] = driver{transient: []string{"hintFrom", "hintTo"}, opts: []string{`{"board":"cross"}`},
		keys: []string{"jump", "undo", "hint"}, max: 600,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{fmt.Sprintf(`{"jump":{"from":%d,"to":%d}}`, r.IntN(51)-1, r.IntN(51)-1)}
			for _, j := range arr(v, "jumps") {
				if j, ok := j.([]any); ok && len(j) == 3 {
					out = append(out, fmt.Sprintf(`{"jump":{"from":%d,"to":%d}}`, num(j[0]), num(j[2])))
				}
			}
			out = append(out, rare(r, 6, `{"hint":true}`)...)
			return append(out, rare(r, 10, `{"undo":true}`)...)
		},
		over: func(v view) bool { return v["over"] == true }}

	d["knight"] = driver{transient: []string{"hint"}, opts: []string{`{"size":5}`, `{"size":6}`, `{"size":8}`},
		keys: []string{"go", "undo", "hint"}, max: 900,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["size"])
			out := []string{`{"hint":true}`, fmt.Sprintf(`{"go":%d}`, r.IntN(n*n+2)-1)}
			for _, s := range arr(v, "next") {
				out = append(out, fmt.Sprintf(`{"go":%d}`, num(s)))
			}
			return append(out, rare(r, 8, `{"undo":true}`)...)
		},
		over: func(v view) bool { return v["won"] == true || v["stuck"] == true }}

	d["queens"] = driver{transient: []string{"hint"},
		opts: []string{`{"size":6}`, `{"size":7}`, `{"size":8}`, `{"size":9}`, `{"size":10}`},
		keys: []string{"tap", "undo", "hint"}, max: 900,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["size"])
			out := []string{`{"hint":true}`, `{"hint":true}`, `{"hint":true}`}
			out = append(out, rare(r, 2, fmt.Sprintf(`{"tap":%d}`, r.IntN(n*n+2)-1))...)
			return append(out, rare(r, 8, `{"undo":true}`)...)
		},
		over: func(v view) bool { return v["won"] == true }}

	mo, mt := boardOpts(4, `"flying":false`)
	d["mill"] = driver{transient: []string{"hint"}, opts: mo, tablet: mt, keys: []string{"place", "move", "take", "undo", "hint"}, max: 600, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{fmt.Sprintf(`{"place":%d}`, r.IntN(26)-1), fmt.Sprintf(`{"move":[%d,%d]}`, r.IntN(24), r.IntN(24)),
				fmt.Sprintf(`{"take":%d}`, r.IntN(24))}
			for _, s := range arr(v, "steps") {
				p := s.([]any)
				if num(p[0]) < 0 {
					out = append(out, fmt.Sprintf(`{"place":%d}`, num(p[1])))
				} else {
					out = append(out, fmt.Sprintf(`{"move":[%d,%d]}`, num(p[0]), num(p[1])))
				}
			}
			for _, t := range arr(v, "takes") {
				out = append(out, fmt.Sprintf(`{"take":%d}`, num(t)))
			}
			out = append(out, rare(r, 20, `{"hint":true}`)...)
			return append(out, rare(r, 30, `{"undo":true}`)...)
		}}

	dro, drt := boardOpts(4, `"rules":"english"`)
	d["draughts"] = driver{transient: []string{"hint"}, opts: dro, tablet: drt, keys: []string{"move", "undo", "hint"}, max: 600, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{fmt.Sprintf(`{"move":[%d,%d]}`, r.IntN(50), r.IntN(50))}
			for _, p := range arr(v, "moves") {
				out = append(out, js(map[string]any{"move": p}))
			}
			out = append(out, rare(r, 20, `{"hint":true}`)...)
			return append(out, rare(r, 30, `{"undo":true}`)...)
		}}

	ro, rt := boardOpts(4)
	d["reversi"] = driver{transient: []string{"hint"}, opts: ro, tablet: rt, keys: []string{"play", "undo", "hint"}, max: 300, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{fmt.Sprintf(`{"play":%d}`, r.IntN(66)-1), fmt.Sprintf(`{"play":%d}`, r.IntN(64))}
			for _, p := range arr(v, "legal") {
				out = append(out, fmt.Sprintf(`{"play":%d}`, num(p)))
			}
			out = append(out, rare(r, 20, `{"hint":true}`)...)
			return append(out, rare(r, 30, `{"undo":true}`)...)
		}}

	mao, mat := boardOpts(4)
	d["mancala"] = driver{transient: []string{"hint"}, opts: mao, tablet: mat, keys: []string{"sow", "undo", "hint"}, max: 400, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{fmt.Sprintf(`{"sow":%d}`, r.IntN(16)-1)}
			for _, p := range arr(v, "legal") {
				out = append(out, fmt.Sprintf(`{"sow":%d}`, num(p)))
			}
			out = append(out, rare(r, 20, `{"hint":true}`)...)
			return append(out, rare(r, 30, `{"undo":true}`)...)
		}}

	fvo, fvt := boardOpts(4, `"size":3`)
	d["fiverow"] = driver{transient: []string{"hint"}, opts: fvo, tablet: fvt, keys: []string{"play", "undo", "hint"}, max: 700, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["size"])
			out := []string{fmt.Sprintf(`{"play":%d}`, r.IntN(n*n+2)-1)}
			cells := arr(v, "cells")
			for k := 0; k < 8; k++ {
				if i := r.IntN(n * n); num(cells[i]) == 0 {
					out = append(out, fmt.Sprintf(`{"play":%d}`, i))
				}
			}
			for i, c := range cells {
				if num(c) == 0 && len(out) < 4 {
					out = append(out, fmt.Sprintf(`{"play":%d}`, i))
				}
			}
			out = append(out, rare(r, 30, `{"hint":true}`)...)
			return append(out, rare(r, 40, `{"undo":true}`)...)
		}}

	bo := []string{js(map[string]any{"players": table.Defaults(2), "dice": "real"}),
		js(map[string]any{"players": table.Defaults(2), "dice": "tablet", "begins": 1})}
	bt := []string{fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(2, 1)), fmt.Sprintf(`{"players":%s,"dice":"real"}`, seats(2, 3)),
		fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, allTablet(2, 3))}
	d["backgammon"] = driver{opts: bo, tablet: bt, keys: []string{"dice", "roll", "move", "undo"}, max: 2500, over: overField,
		think: 6 * time.Second,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{fmt.Sprintf(`{"dice":[%d,%d]}`, 1+r.IntN(6), 1+r.IntN(6)), `{"roll":true}`, `{"dice":[0,7]}`,
				fmt.Sprintf(`{"move":[%d,%d]}`, r.IntN(27)-1, r.IntN(27)-1)}
			for _, m := range arr(v, "moves") {
				out = append(out, js(map[string]any{"move": m}))
			}
			return append(out, rare(r, 30, `{"undo":true}`)...)
		}}

	lo := []string{fmt.Sprintf(`{"players":%s,"dice":"real"}`, seats(4, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"tablet","capture":true,"noJump":true}`, seats(2, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"real","capture":true}`, seats(3, 0))}
	lt := []string{fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(4, 1)), fmt.Sprintf(`{"players":%s,"dice":"real","noJump":true}`, seats(4, 3)),
		fmt.Sprintf(`{"players":%s,"dice":"tablet","capture":true}`, allTablet(4, 3))}
	d["ludo"] = driver{opts: lo, tablet: lt, keys: []string{"roll", "move", "undo"}, max: 4000, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{fmt.Sprintf(`{"roll":%d}`, r.IntN(9)-1), fmt.Sprintf(`{"roll":%d}`, 1+r.IntN(6)), `{"roll":0}`}
			for k := 0; k < 4; k++ {
				out = append(out, fmt.Sprintf(`{"move":%d}`, k))
			}
			out = append(out, fmt.Sprintf(`{"move":%d}`, r.IntN(7)-1))
			return append(out, rare(r, 40, `{"undo":true}`)...)
		}}

	yo := []string{fmt.Sprintf(`{"players":%s,"dice":"real"}`, seats(1, 0)), fmt.Sprintf(`{"players":%s,"dice":"tablet","bonus":false}`, seats(6, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"real","bonus":true}`, seats(3, 0))}
	yt := []string{fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(2, 1)), fmt.Sprintf(`{"players":%s,"dice":"real"}`, seats(2, 3)),
		fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, allTablet(3, 3))}
	d["yacht"] = driver{opts: yo, tablet: yt, keys: []string{"enter", "roll", "hold", "write", "undo"}, max: 2500, over: overField,
		think: 6 * time.Second,
		cands: func(v view, r *rand.Rand, step int) []string {
			dice := []int{}
			for _, f := range arr(v, "fixed") {
				dice = append(dice, num(f))
			}
			for len(dice) < 5 {
				dice = append(dice, 1+r.IntN(6))
			}
			out := []string{js(map[string]any{"enter": dice}), `{"enter":[1,2,3]}`, `{"roll":true}`}
			for k := 0; k < 3; k++ {
				out = append(out, fmt.Sprintf(`{"hold":%d}`, r.IntN(7)-1), fmt.Sprintf(`{"write":%d}`, r.IntN(14)-1))
			}
			for row := 0; row < 12; row++ {
				out = append(out, fmt.Sprintf(`{"write":%d}`, row))
			}
			return append(out, rare(r, 40, `{"undo":true}`)...)
		}}

	so := []string{fmt.Sprintf(`{"players":%s,"dice":"real","finish":"exact"}`, seats(2, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"tablet","finish":"bounce"}`, seats(6, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"real","finish":"any"}`, seats(4, 0))}
	st := []string{fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(3, 1)), fmt.Sprintf(`{"players":%s,"dice":"real"}`, seats(2, 3)),
		fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, allTablet(5, 2))}
	d["snakes"] = driver{opts: so, tablet: st, keys: []string{"roll", "undo"}, max: 5000, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{fmt.Sprintf(`{"roll":%d}`, r.IntN(9)-1), fmt.Sprintf(`{"roll":%d}`, 1+r.IntN(6)), `{"roll":0}`}
			return append(out, rare(r, 40, `{"undo":true}`)...)
		}}

	po := []string{fmt.Sprintf(`{"players":%s,"size":8}`, seats(2, 0)), fmt.Sprintf(`{"players":%s,"size":12}`, seats(3, 0)),
		fmt.Sprintf(`{"players":%s,"size":18}`, seats(4, 0))}
	pt := []string{fmt.Sprintf(`{"players":%s,"size":12}`, seats(2, 1)), fmt.Sprintf(`{"players":%s,"size":18}`, seats(4, 3)),
		fmt.Sprintf(`{"players":%s,"size":18}`, allTablet(3, 2))}
	d["pairs"] = driver{opts: po, tablet: pt, keys: []string{"flip", "undo"}, max: 2000, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := len(arr(v, "cards"))
			out := []string{fmt.Sprintf(`{"flip":%d}`, r.IntN(n+2)-1)}
			for i := 0; i < n; i++ {
				out = append(out, fmt.Sprintf(`{"flip":%d}`, i))
			}
			return append(out, rare(r, 40, `{"undo":true}`)...)
		}}

	d["seabattle"] = driver{opts: nil, tablet: []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":3}`},
		keys: []string{"place", "lift", "turn", "random", "clear", "ready", "shot", "again"}, max: 600,
		over: func(v view) bool { return v["phase"] == "over" },
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{fmt.Sprintf(`{"shot":%d}`, r.IntN(102)-1), `{"again":true}`}
			switch v["phase"] {
			case "place":
				out = append(out, `{"random":true}`, `{"ready":true}`, `{"ready":true}`,
					fmt.Sprintf(`{"place":{"ship":%d,"at":%d,"dir":%d}}`, r.IntN(6), r.IntN(100), r.IntN(2)),
					fmt.Sprintf(`{"lift":%d}`, r.IntN(6)), fmt.Sprintf(`{"turn":%d}`, r.IntN(6)))
				out = append(out, rare(r, 10, `{"clear":true}`)...)
			case "play":
				for i, x := range arr(v, "theirs") {
					if num(x) == 0 && r.IntN(4) == 0 {
						out = append(out, fmt.Sprintf(`{"shot":%d}`, i))
					}
				}
			}
			return out
		}}

	// The pen games. Draw and guess needs two tablets: on one tablet every action is refused (seated_test.go plays
	// both seats). Categories plays against the tablet here.
	d["drawguess"] = driver{opts: []string{`{}`, `{"rounds":2}`, `{"own":true}`},
		keys: []string{"pick", "word", "stroke", "undo", "guess", "giveUp", "next", "again"}, max: 6, noEnd: true,
		over: func(v view) bool { return false }, alone: func(v view) bool { return v["mode"] == "none" },
		cands: func(v view, r *rand.Rand, step int) []string { return drawguessCands(v, r, step, true, true) }}
	co3 := []string{}
	for lv := 1; lv <= 3; lv++ {
		co3 = append(co3, fmt.Sprintf(`{"mode":"tablet","level":%d,"rounds":%d}`, lv, 1+2*(lv-1)))
	}
	d["categories"] = driver{opts: co3, keys: []string{"box", "stroke", "undo", "clear", "stop", "mark", "right", "done", "next", "again"},
		max: 3000, over: func(v view) bool { return v["phase"] == "end" },
		cands: func(v view, r *rand.Rand, step int) []string { return categoriesCands(v, r, step) }}

	d["pentest"] = driver{opts: []string{`{}`}, keys: []string{"clear"}, max: 5, noEnd: true, over: func(v view) bool { return false },
		cands: func(v view, r *rand.Rand, step int) []string { return []string{`{"clear":true}`} }}
	// Letters for two and Code breaker have no "two here" mode: the tablet, or a second tablet. One seat plays here.
	phaseOver := func(v view) bool { return v["phase"] == "over" }
	d["letterstwo"] = driver{opts: []string{`{"mode":"tablet","lang":"de","level":1,"rounds":2}`, `{"mode":"tablet","lang":"en","level":3,"rounds":4}`},
		keys: []string{"set", "pick", "next", "again"}, max: 400, over: phaseOver,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{`{"pick":"ab"}`, `{"pick":""}`, `{"set":"house"}`, `{"next":true}`}
			for _, a := range []rune(fmt.Sprint(v["alpha"])) {
				out = append(out, js(map[string]string{"pick": string(a)}))
			}
			return append(out, rare(r, 30, `{"again":true}`)...)
		}}
	d["codebreaker"] = driver{opts: []string{`{"mode":"tablet","level":1,"role":"break"}`, `{"mode":"tablet","level":3,"role":"break"}`,
		`{"mode":"tablet","level":2,"role":"make"}`},
		keys: []string{"set", "try", "next", "again"}, max: 400, over: phaseOver,
		cands: func(v view, r *rand.Rand, step int) []string {
			code := func() string {
				b := make([]byte, 4)
				for i := range b {
					b[i] = byte('A' + r.IntN(6))
				}
				return string(b)
			}
			return append([]string{js(map[string]string{"try": code()}), js(map[string]string{"set": code()}), `{"next":true}`,
				`{"try":"AAAAA"}`, `{"try":"GGGG"}`, `{"set":"AB"}`}, rare(r, 30, `{"again":true}`)...)
		}}

	cardGames(d, phaseOver)
	// The old boards of pack G3: random legal moves from the view, random points that must fail, a hint and an
	// undo now and then.
	fgo, fgt := boardOpts(4)
	d["foxgeese"] = driver{transient: []string{"hint"}, opts: fgo, tablet: fgt, keys: []string{"move", "stop", "undo", "hint"}, max: 700, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{fmt.Sprintf(`{"move":[%d,%d]}`, r.IntN(35)-1, r.IntN(35)-1)}
			for _, m := range arr(v, "moves") {
				out = append(out, fmt.Sprintf(`{"move":%s}`, js(m)))
			}
			if v["chain"] == true {
				out = append(out, `{"stop":true}`)
			} else {
				out = append(out, rare(r, 10, `{"stop":true}`)...)
			}
			out = append(out, rare(r, 20, `{"hint":true}`)...)
			return append(out, rare(r, 30, `{"undo":true}`)...)
		}}

	kno, knt := boardOpts(4, `"size":6`)
	d["konane"] = driver{transient: []string{"hint"}, opts: kno, tablet: knt, keys: []string{"remove", "jump", "undo", "hint"}, max: 400, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["size"])
			out := []string{fmt.Sprintf(`{"remove":%d}`, r.IntN(n*n+2)-1), fmt.Sprintf(`{"jump":[%d,%d]}`, r.IntN(n*n), r.IntN(n*n))}
			for _, x := range arr(v, "removes") {
				out = append(out, fmt.Sprintf(`{"remove":%d}`, num(x)))
			}
			for _, j := range arr(v, "jumps") {
				out = append(out, fmt.Sprintf(`{"jump":%s}`, js(j)))
			}
			out = append(out, rare(r, 20, `{"hint":true}`)...)
			return append(out, rare(r, 30, `{"undo":true}`)...)
		}}

	hco, hct := boardOpts(4, `"size":7`)
	d["honeycomb"] = driver{transient: []string{"hint"}, opts: append(hco, `{"mode":"two","size":9}`), tablet: hct, keys: []string{"play", "swap", "undo", "hint"}, max: 300, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			n := num(v["size"])
			out := []string{fmt.Sprintf(`{"play":%d}`, r.IntN(n*n+2)-1)}
			cells := arr(v, "cells")
			var free []int
			for i := range cells {
				if num(cells[i]) == 0 {
					free = append(free, i)
				}
			}
			// Some free cells, drawn from the free ones: late in the game random cells are mostly taken.
			for k := 0; k < 3 && len(free) > 0; k++ {
				out = append(out, fmt.Sprintf(`{"play":%d}`, free[r.IntN(len(free))]))
			}
			if v["canSwap"] == true {
				out = append(out, `{"swap":true}`)
			} else {
				out = append(out, rare(r, 10, `{"swap":true}`)...)
			}
			out = append(out, rare(r, 20, `{"hint":true}`)...)
			return append(out, rare(r, 30, `{"undo":true}`)...)
		}}

	cardDuels(d, phaseOver)
	mysteryCards(d, phaseOver)
	soloGames(d)
	penDiceGames(d)
	islesAndCup(d)
	riverDelta(d)
	raidDriver(d)
	crossTiles(d)
	puzzleShelf(d)
	return d
}

// hand gives the cards of the view's own hand as numbers 0..51 (kit/cards: suit*13 + rank-1).
func hand(v view) []int {
	var out []int
	for _, c := range arr(v, "hand") {
		if x, err := cards.Parse(fmt.Sprint(c)); err == nil {
			out = append(out, int(x))
		}
	}
	return out
}

// card is the wire form of card number c: "QH".
func card(c int) string { return `"` + cards.Card(c).String() + `"` }

func cardList(cs []int) string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = card(c)
	}
	return "[" + strings.Join(out, ",") + "]"
}

// cardGames: drivers for the card games of kit/cards. Against the tablet at the lowest and highest level; War also two here.
func cardGames(d map[string]driver, over func(view) bool) {
	tab := []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":3}`}
	bad := []string{`{"play":"ZZ"}`, `{"play":7}`, `{"again":true}`}
	d["eights"] = driver{opts: tab, keys: []string{"play", "suit", "draw", "pass", "again"}, max: 600, over: over,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := append([]string{`{"draw":true}`, `{"pass":true}`}, bad...)
			for _, c := range hand(v) {
				out = append(out, `{"play":`+card(c)+`}`)
				if c%13 == 7 {
					out = append(out, fmt.Sprintf(`{"play":%s,"suit":%d}`, card(c), r.IntN(4)))
				}
			}
			return out
		}}
	d["sixtysix"] = driver{opts: tab, keys: []string{"play", "marry", "exchange", "close", "again"}, max: 600, over: over,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := append([]string{`{"exchange":true}`, `{"close":true}`}, bad...)
			for _, c := range hand(v) {
				out = append(out, `{"play":`+card(c)+`}`, `{"play":`+card(c)+`,"marry":true}`)
			}
			return out
		}}
	d["rummy"] = driver{opts: tab, keys: []string{"draw", "take", "meld", "lay", "to", "discard", "again"}, max: 1500, over: over,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := append([]string{`{"draw":true}`, `{"take":true}`, `{"meld":["AS","2S"]}`}, bad...)
			h := hand(v)
			sort.Ints(h)
			byRank := map[int][]int{}
			for _, c := range h {
				byRank[c%13] = append(byRank[c%13], c)
				out = append(out, `{"discard":`+card(c)+`}`)
				for to := 0; to < 6; to++ {
					out = append(out, fmt.Sprintf(`{"lay":%s,"to":%d}`, card(c), to))
				}
			}
			for _, cs := range byRank {
				if len(cs) >= 3 {
					out = append(out, `{"meld":`+cardList(cs[:3])+`}`, `{"meld":`+cardList(cs)+`}`)
				}
			}
			for i := range h { // runs of three or more in one suit (cards sorted: suit*13 + rank)
				j := i
				for j+1 < len(h) && h[j+1] == h[j]+1 && h[j+1]/13 == h[i]/13 {
					j++
				}
				if j-i >= 2 {
					out = append(out, `{"meld":`+cardList(h[i:j+1])+`}`, `{"meld":`+cardList(h[i:i+3])+`}`)
				}
			}
			return out
		}}
	d["gofish"] = driver{opts: tab, keys: []string{"ask", "again"}, max: 600, over: over,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{`{"ask":0}`, `{"ask":14}`, `{"again":true}`}
			for _, c := range hand(v) {
				out = append(out, fmt.Sprintf(`{"ask":%d}`, c%13+1))
			}
			return out
		}}
	d["war"] = driver{opts: []string{`{"mode":"tablet","level":1}`, `{"mode":"same","level":1}`},
		tablet: []string{`{"mode":"tablet","level":2}`, `{"mode":"tablet","level":3}`},
		keys:   []string{"turn", "card", "side", "again"}, max: 1200, over: over,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{`{"turn":true}`, `{"side":2}`, `{"again":true}`, `{"turn":true,"card":3}`, `{"turn":true,"card":-1}`}
			for c := 0; c < 3; c++ {
				out = append(out, fmt.Sprintf(`{"turn":true,"card":%d}`, c),
					fmt.Sprintf(`{"turn":true,"card":%d,"side":0}`, c), fmt.Sprintf(`{"turn":true,"card":%d,"side":1}`, c))
			}
			return out
		}}

	// Harbour market: 2 to 4 seats at one tablet, short games (the long ones are the market's own balance test).
	mko := []string{fmt.Sprintf(`{"players":%s,"dice":"tablet","length":"short"}`, seats(2, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"real","length":"short"}`, seats(3, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"tablet","length":"short"}`, seats(4, 0))}
	mkt := []string{fmt.Sprintf(`{"players":%s,"dice":"tablet","length":"short"}`, seats(3, 1)),
		fmt.Sprintf(`{"players":%s,"dice":"tablet","length":"short"}`, allTablet(4, 3))}
	d["market"] = driver{opts: mko, tablet: mkt, keys: []string{"roll", "buy", "bid", "build", "sell", "loan", "repay", "offer", "answer", "counter", "withdraw", "end"},
		max: 6000, over: overField,
		cands: func(v view, r *rand.Rand, step int) []string {
			can, _ := v["can"].(map[string]any)
			out := []string{`{"roll":[]}`, fmt.Sprintf(`{"roll":[%d,%d]}`, 1+r.IntN(6), 1+r.IntN(6)), `{"buy":true}`, `{"buy":false}`,
				`{"bid":0}`, `{"end":true}`, `{"end":true}`, `{"answer":"no"}`, `{"withdraw":true}`}
			for _, k := range []string{"bid", "build", "sell", "loan", "repay"} {
				l, _ := can[k].([]any)
				for _, x := range l {
					out = append(out, fmt.Sprintf(`{"%s":%d}`, k, int(x.(float64))))
				}
			}
			if r.IntN(10) == 0 {
				out = append(out, `{"answer":"yes"}`, fmt.Sprintf(`{"offer":{"to":%d,"give":[],"get":[%d],"coins":%d}}`, r.IntN(4), r.IntN(28), r.IntN(300)))
			}
			return out
		}}

	// Poker against the tablet: one person and 1 to 5 computer players; a game ends when one seat holds all chips.
	d["poker"] = driver{opts: []string{`{"mode":"tablet","level":1,"bots":1}`, `{"mode":"tablet","level":3,"bots":5,"rise":true}`},
		keys: []string{"sit", "deal", "fold", "check", "call", "raise", "next", "end", "again"}, max: 3000, noEnd: true,
		over: func(v view) bool { return v["phase"] == "over" },
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{`{"check":true}`, `{"call":true}`, `{"call":true}`, `{"next":true}`, `{"raise":"min"}`, `{"raise":"half"}`,
				`{"raise":"pot"}`, `{"raise":"nosuch"}`}
			// Sit once: the lobby takes a sit again at any time, also while the opener has not dealt yet,
			// so an actor waiting for a slow opener would count the sits as moves.
			if seats := arr(v, "seats"); v["phase"] == "lobby" && num(v["seat"]) < len(seats) && obj(seats[num(v["seat"])])["kind"] != "person" {
				out = append(out, `{"sit":"Seat one"}`)
			}
			out = append(out, rare(r, 4, `{"raise":"all"}`)...)
			out = append(out, rare(r, 6, `{"fold":true}`)...)
			return append(out, rare(r, 300, `{"end":true}`)...)
		}}

	// The five dice games of games/dicecore: real dice typed in or the tablet rolls; roll, stop, and the game's
	// own choice (Ten thousand keeps dice by index, Shut the box shuts tiles that add up to the throw).
	diceCands := func(v view, r *rand.Rand, step int) []string {
		n := max(1, num(v["need"]))
		dice := make([]int, n)
		for i := range dice {
			dice[i] = 1 + r.IntN(6)
		}
		out := []string{js(map[string]any{"enter": dice}), `{"enter":[7]}`, `{"roll":true}`, `{"bank":true}`, `{"one":true}`,
			js(map[string]any{"enter": []int{1 + r.IntN(6)}})}
		// Ten thousand: some sets of dice that score, and one at random.
		var scoring []int
		for m, x := range arr(v, "takes") {
			if num(x) > 0 {
				scoring = append(scoring, m)
			}
		}
		for k := 0; k < 4 && len(scoring) > 0; k++ {
			m := scoring[r.IntN(len(scoring))]
			var idx []int
			for i := 0; i < 6; i++ {
				if m&(1<<i) != 0 {
					idx = append(idx, i)
				}
			}
			out = append(out, js(map[string]any{"keep": idx}))
		}
		out = append(out, fmt.Sprintf(`{"keep":[%d]}`, r.IntN(8)-1))
		// Shut the box: open tiles that add up to the throw, and a set at random.
		var open []int
		for _, x := range arr(v, "open") {
			open = append(open, num(x))
		}
		sum := num(v["sum"])
		for m := 1; m < 1<<len(open) && len(open) > 0; m++ {
			var set []int
			t := 0
			for i, x := range open {
				if m&(1<<i) != 0 {
					set, t = append(set, x), t+x
				}
			}
			if t == sum {
				out = append(out, js(map[string]any{"shut": set}))
			}
		}
		out = append(out, fmt.Sprintf(`{"shut":[%d,%d]}`, r.IntN(11), r.IntN(11)))
		return append(out, rare(r, 40, `{"undo":true}`)...)
	}
	diceKeys := []string{"enter", "roll", "bank", "keep", "one", "shut", "undo"}
	d["tenthousand"] = driver{opts: []string{fmt.Sprintf(`{"players":%s,"dice":"tablet","goal":5000}`, seats(2, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"real","goal":10000}`, seats(3, 0))},
		tablet: []string{fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(2, 1)), fmt.Sprintf(`{"players":%s,"dice":"real","goal":5000}`, seats(2, 3)),
			fmt.Sprintf(`{"players":%s,"dice":"tablet","goal":5000}`, allTablet(4, 3))},
		keys: diceKeys, max: 8000, over: overField, cands: diceCands}
	for _, id := range []string{"pig", "hundred"} {
		d[id] = driver{opts: []string{fmt.Sprintf(`{"players":%s,"dice":"tablet","goal":100}`, seats(2, 0)),
			fmt.Sprintf(`{"players":%s,"dice":"real","goal":50}`, seats(4, 0))},
			tablet: []string{fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(2, 1)), fmt.Sprintf(`{"players":%s,"dice":"real"}`, seats(3, 3)),
				fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, allTablet(4, 3))},
			keys: diceKeys, max: 6000, over: overField, cands: diceCands}
	}
	d["ship"] = driver{opts: []string{fmt.Sprintf(`{"players":%s,"dice":"tablet","goal":3}`, seats(2, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"real","goal":5}`, seats(4, 0)), fmt.Sprintf(`{"players":%s,"dice":"tablet","goal":9}`, seats(2, 0))},
		tablet: []string{fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(2, 1)), fmt.Sprintf(`{"players":%s,"dice":"real","goal":3}`, seats(3, 3)),
			fmt.Sprintf(`{"players":%s,"dice":"tablet","goal":9}`, allTablet(4, 3))},
		keys: diceKeys, max: 4000, over: overField, cands: diceCands}
	d["shutbox"] = driver{opts: []string{fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(1, 0)),
		fmt.Sprintf(`{"players":%s,"dice":"real"}`, seats(4, 0))},
		tablet: []string{fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(2, 1)), fmt.Sprintf(`{"players":%s,"dice":"real"}`, seats(3, 3)),
			fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, allTablet(4, 3))},
		keys: diceKeys, max: 3000, over: overField, cands: diceCands}

	// The dungeons: one player, a run ends by a win or a loss; random play may wander, so a step limit stops it.
	runOver := func(v view) bool { return v["over"] != "" && v["over"] != nil }
	d["torchdeck"] = driver{opts: []string{`{"seed":1}`, `{"seed":777}`, `{}`}, keys: []string{"card", "way", "slip", "flask", "again"},
		max: 400, noEnd: true, over: runOver,
		cands: func(v view, r *rand.Rand, step int) []string {
			out := []string{`{"slip":true}`, `{"flask":true}`, fmt.Sprintf(`{"card":%d,"way":"blade"}`, r.IntN(5)-1)}
			for i, p := range arr(v, "room") {
				pm, _ := p.(map[string]any)
				ways, _ := pm["ways"].([]any)
				for _, w := range ways {
					wm, _ := w.(map[string]any)
					out = append(out, js(map[string]any{"card": i, "way": wm["way"]}))
				}
			}
			return out
		}}
	d["deephalls"] = driver{opts: []string{`{"hero":"soldier","diff":0,"seed":3}`, `{"hero":"scout","diff":1}`, `{"hero":"healer","diff":2}`},
		keys: []string{"go", "down", "rest", "use", "again"}, max: 600, noEnd: true, over: runOver,
		cands: func(v view, r *rand.Rand, step int) []string {
			x, y, w, h := num(v["x"]), num(v["y"]), num(v["w"]), num(v["h"])
			out := []string{`{"down":true}`, `{"rest":true}`, `{"use":"nosuch"}`,
				fmt.Sprintf(`{"go":[%d,%d]}`, r.IntN(w+2)-1, r.IntN(h+2)-1)}
			for dx := -1; dx <= 1; dx++ {
				for dy := -1; dy <= 1; dy++ {
					out = append(out, fmt.Sprintf(`{"go":[%d,%d]}`, x+dx, y+dy))
				}
			}
			// Far walks to tiles seen before (the map's second letter is r or v there), floors first.
			var seen []int
			for i, c := range arr(v, "cells") {
				cs, _ := c.(string)
				if len(cs) > 1 && (cs[1] == 'r' || cs[1] == 'v') && cs[0] != '#' {
					seen = append(seen, i)
				}
			}
			for k := 0; k < 3 && len(seen) > 0 && w > 0; k++ {
				i := seen[r.IntN(len(seen))]
				out = append(out, fmt.Sprintf(`{"go":[%d,%d]}`, i%w, i/w))
			}
			for _, it := range arr(v, "pack") {
				im, _ := it.(map[string]any)
				out = append(out, js(map[string]any{"use": im["kind"]}))
			}
			return out
		}}
}

// stroke is a random pen piece on a w by h grid; now and then one with a point off the grid.
func stroke(r *rand.Rand, w, h int, join bool) map[string]any {
	n := 1 + r.IntN(48)
	if r.IntN(30) == 0 {
		n = 49 + r.IntN(3) // one point too many
	}
	p := make([]int, 0, 2*n)
	for range n {
		p = append(p, r.IntN(w), r.IntN(h))
	}
	if r.IntN(40) == 0 {
		p[r.IntN(len(p))] = []int{-1, w, h, 1 << 20}[r.IntN(4)]
	}
	m := map[string]any{"c": r.IntN(4), "w": r.IntN(2), "p": p}
	if r.IntN(25) == 0 {
		m["c"] = 4
	}
	if join {
		m["j"] = true
	}
	return m
}

func categoriesCands(v view, r *rand.Rand, step int) []string {
	var out []string
	switch v["phase"] {
	case "write":
		for k := 0; k < 3; k++ {
			out = append(out, js(map[string]any{"box": r.IntN(5), "stroke": stroke(r, 1000, 200, r.IntN(3) == 0)}))
		}
		out = append(out, js(map[string]any{"box": r.IntN(7) - 1, "stroke": stroke(r, 1000, 200, false)}))
		out = append(out, fmt.Sprintf(`{"box":%d,"undo":true}`, r.IntN(5)))
		out = append(out, rare(r, 10, fmt.Sprintf(`{"box":%d,"clear":true}`, r.IntN(5)))...)
		if r.IntN(1+max(0, 200-step)/4) == 0 {
			out = append(out, `{"stop":true}`)
		}
		if v["stopped"] != "" {
			out = append(out, `{"stop":true}`)
		}
	case "mark":
		out = append(out, fmt.Sprintf(`{"mark":%d,"right":%v}`, r.IntN(6), r.IntN(2) == 0), `{"done":true}`)
	case "done":
		out = append(out, `{"next":true}`)
	case "end":
		out = append(out, `{"again":true}`)
	}
	return append(out, `{"next":true}`, `{"done":true}`, `{"mark":0}`)
}

func drawguessCands(v view, r *rand.Rand, step int, drawer, guesser bool) []string {
	out := []string{`{"next":true}`}
	switch v["phase"] {
	case "pick":
		out = append(out, fmt.Sprintf(`{"pick":%d}`, r.IntN(4)), fmt.Sprintf(`{"word":"%s"}`, []string{"tree", "a", "Haus", "x1", "boat"}[r.IntN(5)]))
		out = append(out, rare(r, 8, `{"giveUp":true}`)...)
	case "draw":
		if drawer {
			out = append(out, js(map[string]any{"stroke": stroke(r, 1000, 1000, r.IntN(3) == 0)}))
			out = append(out, rare(r, 6, `{"undo":true}`)...)
		}
		if guesser {
			w, _ := v["word"].(string)
			guess := []string{"cat", "house", "sun", "", "TREE", "ab1", w}[r.IntN(7)]
			out = append(out, js(map[string]any{"guess": guess}))
		}
		out = append(out, rare(r, 40, `{"giveUp":true}`)...)
	case "end":
		out = append(out, `{"again":true}`)
	default:
		out = append(out, `{"pick":0}`, `{"guess":"cat"}`, `{"again":true}`, `{"giveUp":true}`)
	}
	return out
}

// seatCands: move makers for one seat of a game for two devices, from that seat's own view (secrecy_test.go, the actor).
// The other two-device games use their drivers' cands (drivers above).
func seatCands() map[string]func(v view, r *rand.Rand, step int) []string {
	sc := map[string]func(v view, r *rand.Rand, step int) []string{}
	sc["dominoes"] = func(v view, r *rand.Rand, step int) []string {
		out := []string{`{"draw":true}`, `{"pass":true}`, `{"next":true}`}
		for _, t := range arr(v, "hand") {
			for end := range 2 {
				out = append(out, fmt.Sprintf(`{"play":{"t":%d,"end":%d}}`, num(obj(t)["id"]), end))
			}
		}
		return out
	}
	sc["liarsdice"] = func(v view, r *rand.Rand, step int) []string {
		out := []string{`{"call":true}`, `{"next":true}`}
		for f, q := range arr(v, "minQ") {
			out = append(out, fmt.Sprintf(`{"bid":{"q":%d,"f":%d}}`, num(q)+r.IntN(2), f+1))
		}
		return out
	}
	sc["sudokurace"] = func(v view, r *rand.Rand, step int) []string {
		i := r.IntN(81)
		return []string{fmt.Sprintf(`{"set":{"i":%d,"n":%d}}`, i, 1+r.IntN(9)), fmt.Sprintf(`{"note":{"i":%d,"n":%d}}`, i, 1+r.IntN(9)),
			fmt.Sprintf(`{"set":{"i":%d,"n":0}}`, i), `{"next":true}`}
	}
	sc["letterstwo"] = func(v view, r *rand.Rand, step int) []string {
		out := []string{`{"set":"house"}`, `{"set":"garden"}`, `{"next":true}`, `{"again":true}`}
		for _, a := range []rune(fmt.Sprint(v["alpha"])) {
			out = append(out, js(map[string]string{"pick": string(a)}))
		}
		return out
	}
	sc["codebreaker"] = func(v view, r *rand.Rand, step int) []string {
		b := make([]byte, 4)
		for i := range b {
			b[i] = byte('A' + r.IntN(6))
		}
		return []string{js(map[string]string{"try": string(b)}), js(map[string]string{"set": string(b)}), `{"next":true}`, `{"again":true}`}
	}
	sc["drawguess"] = func(v view, r *rand.Rand, step int) []string {
		dr := v["draw"] == true
		return drawguessCands(v, r, step, dr, !dr)
	}
	sc["wordsteps"] = wordstepsCands
	sc["dicesheets"] = dicesheetsCands
	sc["racetrack"] = racetrackCands
	sc["folded"] = foldedCands
	return sc
}
