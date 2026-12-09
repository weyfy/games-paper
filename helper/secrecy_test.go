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
	"os"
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

// The old boards of pack G3 show their whole board too.
func init() {
	for _, id := range []string{"foxgeese", "konane", "honeycomb"} {
		openGames[id] = true
	}
	openGames["conquest"] = true // Isles (pack G5): both tablets see the whole map
}

type hiddenCase struct {
	opts   []string
	places int      // views to read: the seats, and for Poker the empty places (watchers)
	setup  [][2]any // actions before play: {seat, action}
	cands  func(v view, r *rand.Rand, step int) []string
	steps  int      // random steps per game
	saves  []string // saved games (testdata/) it also plays from, for a deal random play seldom reaches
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
	// Pack G2. Cribbage: the other hand, the crib and the stock until the show.
	cs["cribbage"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`}, cands: d["cribbage"].cands, steps: 900,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true || save["step"] == "show" {
				return nil, nil
			}
			return quoted(list(list(save["hands"])[1-seat]), list(save["crib"]), list(save["stock"])), nil
		}}
	// Old maid: the other fan until the end (a card I drew is mine; a card they drew from me shows only in a pair).
	cs["oldmaid"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`}, cands: d["oldmaid"].cands, steps: 900,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			return quoted(list(list(save["hands"])[1-seat])), nil
		}}
	// Spite and malice: the other hand, the draw pile, the spent builds and the stocks under their tops. Two packs:
	// a face that also lies open (my hand, a side pile, a build's top, a stock's top) can not leak.
	cs["spite"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`}, cands: d["spite"].cands, steps: 1500,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			open := map[string]bool{}
			for _, c := range quoted(list(list(save["hands"])[seat])) {
				open[c] = true
			}
			for _, sides := range list(save["sides"]) {
				for _, p := range list(sides) {
					for _, c := range quoted(list(p)) {
						open[c] = true
					}
				}
			}
			tops := func(piles []any) {
				for _, p := range piles {
					if l := list(p); len(l) > 0 {
						open[js(l[len(l)-1])] = true
					}
				}
			}
			tops(list(save["builds"]))
			tops(list(save["stocks"]))
			var never []string
			hid := quoted(list(list(save["hands"])[1-seat]), list(save["draw"]), list(save["spent"]))
			for _, st := range list(save["stocks"]) {
				if l := list(st); len(l) > 0 {
					hid = append(hid, quoted(l[:len(l)-1])...)
				}
			}
			for _, c := range hid {
				if !open[c] {
					never = append(never, c)
				}
			}
			return never, nil
		}}
	// Hearts: the hands of the other three places and the cards they laid aside to pass, until the end.
	cs["hearts"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`, `{"mode":"linked","level":3}`}, cands: d["hearts"].cands, steps: 900,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			var never []string
			for q := 0; q < 4; q++ {
				if q != 2*seat {
					never = append(never, quoted(list(list(save["hands"])[q]), list(list(save["passed"])[q]))...)
				}
			}
			return never, nil
		}}
	// Skat: the hands of the other two places (the declarer's once it lies open in an ouvert game), and the Skat
	// to everyone but the declarer who took it up.
	cs["skat"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`, `{"mode":"linked","level":3,"kontra":true,"ramsch":true}`},
		cands: d["skat"].cands, steps: 1200,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			decl, game := num(save["declarer"]), obj(save["game"])
			open := save["declared"] == true && game["ouvert"] == true
			var never []string
			for q := 0; q < 3; q++ {
				if q != seat && !(open && q == decl) {
					never = append(never, quoted(list(list(save["hands"])[q]))...)
				}
			}
			// The Skat stays hidden until the deal is over (the count turns it up), except from a declarer who took it.
			if !(seat == decl && save["picked"] == true) && save["step"] != "count" {
				never = append(never, quoted(list(save["skat"]))...)
			}
			return never, nil
		}}
	// Doppelkopf: the hands of the three other places, but not a face the seat may see in its own place: the
	// other copy in its hand, the open trick, the last trick, or, for the poor player and the taker, the poverty's
	// cards given back (read from the save). The hidden parties are the package's own test (games/doppelkopf
	// TestSecrecy: a view does not change with the hidden cards).
	cs["doppelkopf"] = hiddenCase{opts: []string{`{"mode":"linked","level":1,"poverty":true}`, `{"mode":"linked","level":3,"deals":16,"noNines":true,"second":true}`},
		cands: d["doppelkopf"].cands, steps: 1500,
		// poverty in play, the poor player and the taker at tablet places: both seats are neither
		saves: []string{"testdata/doppelkopf-poverty.json"},
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			seen := map[string]bool{}
			for _, s := range quoted(list(list(save["hands"])[2*seat]), list(save["trick"]), list(v["last"])) {
				seen[s] = true
			}
			// the cards given back count as seen from the save, and only for the poor player and the taker:
			// a view that shows them to anyone else must fail here, not pass by its own field
			if me := float64(2 * seat); save["poor"] == me || save["taker"] == me {
				for _, s := range quoted(list(save["back"])) {
					seen[s] = true
				}
			}
			var never []string
			for q := 0; q < 4; q++ {
				if q != 2*seat {
					for _, s := range quoted(list(list(save["hands"])[q])) {
						if !seen[s] {
							never = append(never, s)
						}
					}
				}
			}
			return never, nil
		}}
	// Canasta: the other hand, the stock and the pile under its top card, but not a face the seat may see in its
	// own place: a copy in its own hand, the top card, the drawn cards, a meld's face. Which copy lies where is the
	// package's own test (games/canasta TestSecrecy: a view does not change when the hidden cards trade places).
	cs["canasta"] = hiddenCase{opts: []string{`{"mode":"linked","level":1,"goal":1500}`, `{"mode":"linked","level":3}`},
		cands: d["canasta"].cands, steps: 1500,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			seen := map[string]bool{}
			for _, s := range quoted(list(v["hand"]), list(v["top"]), list(v["got"])) {
				seen[s] = true
			}
			for _, side := range list(v["melds"]) {
				for _, m := range list(side) {
					if mm, ok := m.(map[string]any); ok {
						seen[js(mm["face"])] = true
					}
				}
			}
			pile := list(save["pile"])
			if len(pile) > 0 {
				pile = pile[:len(pile)-1]
			}
			var never []string
			for _, s := range quoted(list(list(save["hands"])[1-seat]), list(save["stock"]), pile) {
				if !seen[s] {
					never = append(never, s)
				}
			}
			return never, nil
		}}
	// Mystery cards: the key and the hands of the other places. A hand is a list of four or five cards; one that
	// holds a card above 5 cannot be a sheet row by chance. That a view does not change when the hidden cards
	// trade places is the package's own test (games/mystery TestSecrecy).
	cs["mystery"] = hiddenCase{opts: []string{`{"mode":"linked","level":1,"places":4}`, `{"mode":"linked","level":3,"places":3,"fill":false}`},
		cands: d["mystery"].cands, steps: 1500,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if v["phase"] == "over" {
				return nil, nil
			}
			never := []string{`"key":` + js(save["key"])}
			for _, h := range list(save["hands"]) {
				high := false
				for _, c := range list(h) {
					high = high || num(c) > 5
				}
				if high && js(h) != js(v["mine"]) {
					never = append(never, js(h))
				}
			}
			return never, []string{`"key":[]`}
		}}
	// River delta (pack G8): the faces of the face-down tiles, and the other player's goods (a count only).
	cs["delta"] = hiddenCase{opts: []string{`{"mode":"linked","level":1,"short":true}`, `{"mode":"linked","level":1}`},
		cands: d["delta"].cands, steps: 1500,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			var never []string
			for _, x := range list(save["tiles"]) {
				if t := obj(x); t["open"] != true {
					never = append(never, fmt.Sprintf(`"good":%d,"seasons":%d,"open":false`, num(t["good"]), num(t["seasons"])))
				}
			}
			return never, []string{`"goods":null`}
		}}
	// Crossword tiles (pack G6c): field by field. A seat's view holds its own rack, its own tiles put and their
	// Check line, the counts of the other rack and of the bag, and what both see (the board, the scores, the last
	// moves, the rule tables). Every field is compared with the save; a field the list does not know fails too.
	cs["crosstiles"] = hiddenCase{opts: []string{`{"mode":"linked","level":1,"lang":"en","short":true}`, `{"mode":"linked","level":1,"lang":"de"}`},
		cands: d["crosstiles"].cands, steps: 1500,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			return crossTilesFields(save, v, seat), nil
		}}
	cs["war"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`}, cands: d["war"].cands, steps: 900,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			p, w, up := list(save["piles"]), list(save["won"]), list(save["up"])
			h, pot := list(save["hands"]), list(save["pot"])
			open := map[string]bool{} // the cards face up on the table show, also when they were just taken
			for _, c := range quoted(list(up[0]), list(up[1])) {
				open[c] = true
			}
			never := []string{} // the piles, the taken cards, the other hand and the face-down cards of a war
			for _, c := range quoted(list(p[0]), list(p[1]), list(w[0]), list(w[1]), list(h[1-seat]), list(pot[0]), list(pot[1])) {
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
	// Night raid (pack G6a): the other side's ranks until a meeting in the open or a light shows one; the other
	// set-up until the end (raid_secrecy_test.go replays the moves from the save).
	cs["raid"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`}, cands: d["raid"].cands, steps: 1200, hidden: raidHidden}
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
	cs["dicesheets"] = hiddenCase{opts: []string{`{"mode":"linked"}`}, steps: 200, cands: sc["dicesheets"],
		hidden: func(save, v view, seat int) ([]string, []string) {
			if v["over"] == true {
				return nil, nil
			}
			return nil, []string{`"theirs":{"cells":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]`}
		}}
	cs["racetrack"] = hiddenCase{opts: []string{`{"mode":"linked","track":"t1"}`, `{"mode":"linked","track":"t5"}`}, steps: 300,
		cands: sc["racetrack"],
		hidden: func(save, v view, seat int) ([]string, []string) {
			if v["over"] == true {
				return nil, nil
			}
			// Only the own pick shows while the other car still picks; the other's pick is in no field.
			in, pick := arr(save, "in"), arr(save, "pick")
			never := []string{`"pick":`, `"theirPick"`}
			if in[seat] != true {
				return never, []string{`"picked":-1`}
			}
			return never, []string{fmt.Sprintf(`"picked":%d`, num(pick[seat]))}
		}}
	cs["wordsteps"] = hiddenCase{opts: []string{`{"mode":"linked","lang":"en","len":4}`, `{"mode":"linked","lang":"de","len":5}`},
		steps: 400, cands: sc["wordsteps"],
		hidden: func(save, v view, seat int) ([]string, []string) {
			runs := list(save["run"])
			if save["mode"] != "linked" || len(runs) != 2 || v["over"] == true {
				return nil, nil
			}
			mine := map[string]bool{}
			for _, w := range list(obj(runs[seat])["steps"]) {
				mine[js(w)] = true
			}
			never := []string{}
			for _, w := range list(obj(runs[1-seat])["steps"]) {
				_, key := v[fmt.Sprint(w)] // a word that is also a field name of the view ("date")
				if !mine[js(w)] && js(w) != js(save["goal"]) && !key {
					never = append(never, js(w))
				}
			}
			return never, nil
		}}
	// Folded drawing: while the figures are drawn, no stroke of a part other than the seat's own part of now is
	// in its view (the strip holds its join marks cut and moved, never a stroke as saved), and no figure shows.
	cs["folded"] = hiddenCase{opts: []string{`{"mode":"linked"}`}, steps: 600, cands: sc["folded"],
		hidden: func(save, v view, seat int) ([]string, []string) {
			part := num(save["part"])
			if save["mode"] != "linked" || part >= 3 {
				return nil, nil
			}
			own := map[string]bool{}
			for _, s := range list(obj(v["mine"])["strokes"]) {
				own[js(obj(s)["p"])] = true
			}
			never := []string{}
			for si, sh := range list(save["sheets"]) {
				for p, d := range list(sh) {
					if si == (seat+part)%2 && p == part {
						continue
					}
					for _, s := range list(obj(d)["strokes"]) {
						if ps := js(obj(s)["p"]); len(list(obj(s)["p"])) >= 6 && !own[ps] {
							never = append(never, ps)
						}
					}
				}
			}
			return never, []string{`"figures":[]`}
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
			for _, o := range append(append([]string{}, c.opts...), c.saves...) {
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
	var gg kit.Game
	var err error
	if strings.HasPrefix(opts, "testdata/") {
		var b []byte
		if b, err = os.ReadFile(opts); err == nil {
			gg, err = def.Load(b)
		}
	} else {
		gg, err = def.New(json.RawMessage(opts), kit.Rand(seed, 5))
	}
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

// crossTilesFields: the fields of a Crossword tiles view that differ from what the seat may know, as marks; an
// empty list when every field is right.
func crossTilesFields(save, v view, seat int) []string {
	racks, pend := list(save["racks"]), list(save["pend"])
	again := list(save["again"])
	turn := num(save["turn"])
	want := map[string]any{
		"mode": save["mode"], "level": save["level"], "seat": seat, "you": seat, "lang": save["lang"], "short": save["short"],
		"board": save["board"], "rack": racks[seat], "pend": pend[seat], "racks": []int{len(list(racks[0])), len(list(racks[1]))},
		"bag": len(list(save["bag"])), "turn": turn, "first": save["first"], "myTurn": turn == seat, "cover": false,
		"scores": save["scores"], "turns": save["turns"], "final": save["final"], "idle": save["idle"], "lines": save["lines"],
		"over": false, "won": save["winner"], "result": "", "ended": "", "left": save["left"], "wins": save["wins"],
		"again": again[seat], "theyAgain": again[1-seat],
	}
	marks := []string{}
	for k, x := range v {
		switch k {
		case "letters", "values", "squares", "rules", "swapWhy":
			continue // the rule tables, the same for both seats; the swap line reads the bag count only
		case "check":
			if (x == nil) != (len(list(pend[seat])) == 0) {
				marks = append(marks, "a mark: the Check line does not follow the own tiles put")
			}
			continue
		}
		w, ok := want[k]
		if !ok {
			marks = append(marks, "a mark: a field the secrecy test does not know: "+k)
			continue
		}
		if js(x) != js(w) {
			marks = append(marks, fmt.Sprintf("a mark: field %s is %.200s, the seat may know %.200s", k, js(x), js(w)))
		}
	}
	for _, k := range []string{"letters", "values", "squares", "rules", "swapWhy", "check"} {
		if _, ok := v[k]; !ok {
			marks = append(marks, "a mark: the view lacks "+k)
		}
	}
	return marks
}
