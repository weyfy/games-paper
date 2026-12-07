//go:build !race

// TestNoViewShowsHiddenState: the one secrecy test of the whole app (the desk's decision for the merge). Every
// game with hidden state is played at random for two devices (Poker: a table of six places with watchers), each
// seat acting on its own view, and at every step every view the room would send is read: to each seat and to
// each place without a player (a watcher). What a seat may not see comes from the game's own save, not from
// the view, so a view cannot hide its leak by its own shape. Before the round's end no view holds the other
// hand, the stock, the other dice, the word, the code, the other fleet or the other strokes; after the end the
// traditional reveal is allowed. The games' own secrecy tests stay; this one reads them all the same way.
//
// A new game that a device can play from its own view (kit.Seated) must be listed here or in openGames.
package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/kit/table"
)

// openGames have no hidden state: the whole board shows on both sides.
var openGames = map[string]bool{"chess": true, "fourrow": true, "dots": true, "goban": true, "mill": true, "draughts": true,
	"reversi": true, "mancala": true, "fiverow": true, "market": true,
	"tenthousand": true, "pig": true, "hundred": true, "ship": true, "shutbox": true}

type hiddenCase struct {
	opts   []string
	places int      // views to read: the seats, and for Poker the empty places (watchers)
	setup  [][2]any // actions before play: {seat, action}
	cands  func(v view, r *rand.Rand, step int) []string
	steps  int // random steps per game
	// hidden reads the save: the strings seat may not see in its view now (never), and the strings its view
	// must hold (must, for a field that must stay empty). nil, nil while nothing is hidden (after the end).
	hidden func(save view, v view, seat int) (never, must []string)
}

func quoted(xs ...[]any) []string {
	var out []string
	for _, l := range xs {
		for _, x := range l {
			out = append(out, js(x))
		}
	}
	return out
}

func list(x any) []any { l, _ := x.([]any); return l }

func hiddenCases() map[string]hiddenCase {
	d, sc := drivers(), seatCands()
	twoCards := func(stock string) func(save, v view, seat int) ([]string, []string) {
		return func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			return quoted(list(list(save["hands"])[1-seat]), list(save[stock])), nil
		}
	}
	cs := map[string]hiddenCase{}
	for _, id := range []string{"eights", "sixtysix", "rummy", "gofish"} {
		cs[id] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`}, cands: d[id].cands, steps: 900, hidden: twoCards("stock")}
	}
	cs["war"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`}, cands: d["war"].cands, steps: 900,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			p, w, up := list(save["piles"]), list(save["won"]), list(save["up"])
			open := map[string]bool{} // the cards face up on the table show, also when they were just taken
			for _, c := range quoted(list(up[0]), list(up[1])) {
				open[c] = true
			}
			never := []string{}
			for _, c := range quoted(list(p[0]), list(p[1]), list(w[0]), list(w[1])) {
				if !open[c] {
					never = append(never, c)
				}
			}
			return never, nil
		}}
	cs["poker"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`, `{"mode":"linked","level":3,"rise":true}`}, places: 6,
		setup: [][2]any{{1, `{"sit":"Anna"}`}, {2, `{"sit":"Ben"}`}, {0, `{"deal":{"bots":1,"level":2,"rise":false}}`}},
		cands: d["poker"].cands, steps: 1500,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["phase"] == "over" {
				return nil, nil
			}
			never := quoted(list(save["deck"]))
			for i, p := range list(save["p"]) {
				if i != seat && obj(p)["shown"] != true {
					never = append(never, quoted(list(obj(p)["cards"]))...)
				}
			}
			return never, nil
		}}
	cs["dominoes"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`}, steps: 900,
		cands: sc["dominoes"],
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["res"] != nil {
				return nil, nil
			}
			var never []string
			for _, id := range append(list(list(save["hands"])[1-seat]), list(save["pile"])...) {
				never = append(never, fmt.Sprintf(`"id":%d,`, num(id)))
			}
			return never, nil
		}}
	cs["liarsdice"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`}, steps: 900,
		cands: sc["liarsdice"],
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["res"] != nil {
				return nil, nil
			}
			return nil, []string{`"theirDice":[]`}
		}}
	cs["sudokurace"] = hiddenCase{opts: []string{`{"mode":"linked","level":"easy"}`}, steps: 400,
		cands: sc["sudokurace"],
		hidden: func(save, v view, seat int) ([]string, []string) {
			if num(save["winner"]) >= 0 {
				return nil, nil
			}
			mine, theirs := js(list(save["cells"])[seat]), js(list(save["cells"])[1-seat])
			nm, nt := js(list(save["notes"])[seat]), js(list(save["notes"])[1-seat])
			never := []string{}
			if theirs != mine && strings.Trim(theirs, "[0,]") != "" {
				never = append(never, theirs)
			}
			if nt != nm && strings.Trim(nt, "[0,]") != "" {
				never = append(never, nt)
			}
			return never, nil
		}}
	cs["seabattle"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`}, cands: d["seabattle"].cands, steps: 900,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if v["phase"] == "over" {
				return nil, nil
			}
			shot := map[int]bool{}
			for _, s := range list(save["shots"]) {
				if num(obj(s)["s"]) == seat {
					shot[num(obj(s)["n"])] = true
				}
			}
			theirs := arr(v, "theirs")
			lengths := []int{4, 3, 3, 2, 2, 2, 1, 1, 1, 1}
			never := []string{}
			for k, sh := range list(list(save["fleets"])[1-seat]) {
				at, dir := num(obj(sh)["at"]), num(obj(sh)["dir"])
				for j := 0; at >= 0 && j < lengths[k]; j++ {
					c := at + j
					if dir == 1 {
						c = at + 10*j
					}
					if !shot[c] && c < len(theirs) && num(theirs[c]) != 0 {
						never = append(never, fmt.Sprintf("a mark on the unshot ship cell %d", c))
					}
				}
			}
			return never, nil
		}}
	cs["letterstwo"] = hiddenCase{opts: []string{`{"mode":"linked","lang":"en","level":1,"rounds":2}`}, steps: 600,
		cands: sc["letterstwo"],
		hidden: func(save, v view, seat int) ([]string, []string) {
			now := obj(save["now"])
			w, _ := now["word"].(string)
			if num(now["setter"]) == seat || w == "" || v["phase"] != "find" && v["phase"] != "play" && v["phase"] != "guess" {
				return nil, nil
			}
			return []string{`"` + w + `"`}, nil
		}}
	cs["codebreaker"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`}, steps: 600,
		cands: sc["codebreaker"],
		hidden: func(save, v view, seat int) ([]string, []string) {
			now := obj(save["now"])
			c, _ := now["code"].(string)
			if num(now["maker"]) == seat || c == "" || v["phase"] != "break" && v["phase"] != "play" && v["phase"] != "guess" {
				return nil, nil
			}
			return []string{`"` + c + `"`}, nil
		}}
	cs["drawguess"] = hiddenCase{opts: []string{`{"mode":"linked","rounds":2}`, `{"mode":"linked","rounds":2,"own":true}`}, steps: 900,
		cands: sc["drawguess"],
		hidden: func(save, v view, seat int) ([]string, []string) {
			if num(save["drawer"]) == seat || (save["phase"] != "pick" && save["phase"] != "draw") {
				return nil, nil
			}
			never := quoted(list(save["offer"]))
			if w, _ := save["word"].(string); w != "" {
				never = append(never, `"`+w+`"`)
			}
			return never, nil
		}}
	cs["categories"] = hiddenCase{opts: []string{`{"mode":"linked","rounds":2}`}, cands: categoriesCands, steps: 3000,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["phase"] != "write" {
				return nil, nil
			}
			var never []string
			for _, b := range list(list(save["box"])[1-seat]) {
				for _, s := range list(obj(b)["strokes"]) {
					never = append(never, js(s))
				}
			}
			return never, nil
		}}
	return cs
}

func TestNoViewShowsHiddenState(t *testing.T) {
	table.Pause, cards.Pause = 0, 0
	cases := hiddenCases()
	for _, def := range registry() {
		g, err := def.New(json.RawMessage(`{}`), kit.Rand(1, 1))
		if err != nil {
			g, err = def.New(json.RawMessage(`{"mode":"linked"}`), kit.Rand(1, 1))
		}
		_, seated := g.(kit.Seated)
		if err != nil || !seated {
			continue
		}
		c, ok := cases[def.ID]
		if !ok {
			if !openGames[def.ID] {
				t.Errorf("%s: a game for devices with no secrecy case and not in openGames", def.ID)
			}
			continue
		}
		t.Run(def.ID, func(t *testing.T) {
			t.Parallel()
			for _, o := range c.opts {
				for seed := uint64(1); seed <= uint64(seedsFromEnv()); seed++ {
					checked, rounds := playHidden(t, def, c, o, seed)
					t.Logf("%s seed %d: %d views read with a secret, %d ends seen", o, seed, checked, rounds)
					if checked == 0 {
						t.Errorf("%s seed %d: no view was read while something was hidden", o, seed)
					}
				}
			}
		})
	}
}

func playHidden(t *testing.T, def kit.Def, c hiddenCase, opts string, seed uint64) (checked, ends int) {
	gg, err := def.New(json.RawMessage(opts), kit.Rand(seed, 5))
	if err != nil {
		t.Fatalf("new %s: %v", opts, err)
	}
	g := gg.(kit.Seated)
	places := c.places
	if places == 0 {
		places = 2
	}
	for _, a := range c.setup {
		if err := g.ActFor(a[0].(int), json.RawMessage(a[1].(string))); err != nil {
			t.Fatalf("%s: setup %v: %v", opts, a, err)
		}
	}
	r := rand.New(rand.NewPCG(seed, 33))
	wasHidden := false
	for step := 0; step < c.steps; step++ {
		var save view
		b, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		json.Unmarshal(b, &save)
		anyHidden := false
		for p := range places {
			raw := js(g.ViewFor(p))
			var v view
			json.Unmarshal([]byte(raw), &v)
			never, must := c.hidden(save, v, p)
			if never == nil && must == nil {
				continue
			}
			anyHidden = true
			checked++
			for _, s := range never {
				if strings.HasPrefix(s, "a mark") {
					t.Fatalf("%s seed %d step %d: place %d: %s\nview: %.800s", opts, seed, step, p, s, raw)
				}
				if strings.Contains(raw, s) {
					t.Fatalf("%s seed %d step %d: place %d sees %s\nview: %.800s\nsave: %.800s", opts, seed, step, p, s, raw, b)
				}
			}
			for _, s := range must {
				if !strings.Contains(raw, s) {
					t.Fatalf("%s seed %d step %d: place %d: the view lacks %s\nview: %.800s", opts, seed, step, p, s, raw)
				}
			}
		}
		if wasHidden && !anyHidden {
			ends++
		}
		wasHidden = anyHidden
		if th, ok := gg.(kit.Thinker); ok {
			if job := th.Think(); job != nil {
				if apply := job(t.Context()); apply != nil {
					apply()
				}
				continue
			}
		}
		seats := []int{0, 1}
		if c.places > 2 {
			seats = []int{0, 1, 2}
		}
		r.Shuffle(len(seats), func(i, j int) { seats[i], seats[j] = seats[j], seats[i] })
		for _, s := range seats {
			cands := c.cands(seatView(g, s), r, step)
			r.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
			if slices.ContainsFunc(cands, func(a string) bool { return g.ActFor(s, json.RawMessage(a)) == nil }) {
				break
			}
		}
	}
	return checked, ends
}
