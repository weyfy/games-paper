package delta

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// mkMode: a new game in mode ("tablet", "linked", "same") from a fixed seed, so the test repeats. A linked game
// deals from the secure source in play; here it deals from seed.
func mkMode(t testing.TB, mode string, level int, seed uint64, short bool) *state {
	t.Helper()
	gg, err := newGame([]byte(fmt.Sprintf(`{"mode":"same","level":%d,"short":%v}`, level, short)), kit.Rand(seed, 91))
	if err != nil {
		t.Fatal(err)
	}
	g := gg.(*state)
	g.Mode = mode
	return g
}

func asJSON(a action) string {
	b, _ := json.Marshal(a)
	return string(b)
}

// actor: the seat whose step comes now: the one an open offer waits on, else the one on turn.
func (g *state) actorNow() int {
	if g.Offer != nil {
		return 1 - g.Offer.From
	}
	return g.Turn
}

// randomStep: a step of whoever acts, by chance: often a step of moves, sometimes an offer, an answer or the end.
func randomStep(t testing.TB, g *state, r *rand.Rand) {
	t.Helper()
	s := g.actorNow()
	var a action
	switch {
	case g.Offer != nil && g.Offer.From != s:
		a = action{Refuse: true}
		if r.IntN(2) == 0 && g.whyAccept(s) == "" {
			a = action{Accept: true}
		}
	case r.IntN(8) == 0:
		a = action{End: true}
	case r.IntN(10) == 0 && g.Made < R.Offers:
		var give, want [4]int
		k, w := r.IntN(4), r.IntN(4)
		if k == w || g.Goods[s][k] < 1 {
			a = action{End: true}
			break
		}
		give[k], want[w] = 1+r.IntN(min(g.Goods[s][k], R.OfferMax)), 1+r.IntN(R.OfferMax)
		a = action{Give: &give, Want: &want}
		if g.whyOffer(s, give, want) != "" { // a hand at the cap of 99
			a = action{End: true}
		}
	default:
		ms := g.moves(s)
		if len(ms) == 0 {
			a = action{End: true}
		} else {
			a = ms[r.IntN(len(ms))]
		}
	}
	if err := g.step(s, a); err != nil {
		t.Fatalf("random step %s of seat %d refused: %v", asJSON(a), s, err)
	}
	g.Moves++
}

// tabletStep: a step of whoever acts, as the tablet seat at level lv[seat] would take it.
func tabletStep(t testing.TB, g *state, lv [2]int) {
	t.Helper()
	s := g.actorNow()
	p := levelPlayer(lv[s])
	var a action
	if g.Offer != nil {
		a = action{Refuse: true}
		if g.answerOffer(s, p) {
			a = action{Accept: true}
		}
	} else {
		a = g.choose(s, p)
	}
	if err := g.step(s, a); err != nil {
		t.Fatalf("the tablet's step %s as seat %d is refused: %v", asJSON(a), s, err)
	}
	g.Moves++
}

// refused: seat's action is refused with want and changes nothing.
func refused(t *testing.T, g *state, seat int, a, want string) {
	t.Helper()
	before, _ := g.Save()
	err := g.ActFor(seat, json.RawMessage(a))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("seat %d %.80s: got %v, want an error with %q", seat, a, err, want)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%.80s changed the game although it was refused", a)
	}
}

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

// Two tablets: a seat that sends what it should not is refused, and nothing changes.
func TestHostileSeats(t *testing.T) {
	g := mkMode(t, cards.Linked, 2, 7, false)
	s, o := g.Turn, 1-g.Turn
	huge := `{"x":"` + strings.Repeat("a", 1<<20) + `"}`
	g.Tiles[0].Wet = true                                           // a covered tile in the open row (only here: the test needs one at the start)
	g.Goods[o], g.Goods[s] = plus(g.Goods[o], g.Goods[s]), [4]int{} // the seat on turn holds nothing
	for _, c := range []struct {
		name, a, want string
		seat          int
	}{
		{"out of turn", `{"end":true}`, "Wait for your turn", o},
		{"build out of turn", `{"hut":12}`, "Wait for your turn", o},
		{"offer out of turn", `{"give":[1,0,0,0],"want":[0,1,0,0]}`, "Wait for your turn", o},
		{"a text for a tile", `{"hut":"a"}`, "unknown action", s},
		{"a fraction", `{"hut":1.5}`, "unknown action", s},
		{"a list", `[1,2]`, "unknown action", s},
		{"a bare text", `"end"`, "unknown action", s},
		{"a number for a yes", `{"end":1}`, "unknown action", s},
		{"no step", `{}`, "unknown action", s},
		{"two steps at once", `{"hut":10,"end":true}`, "unknown action", s},
		{"an unknown field", `{"steal":1}`, "unknown action", s},
		{"huge text", huge, "unknown action", s},
		{"a number past int", `{"sell":1e40}`, "unknown action", s},
		{"no such seat", `{"end":true}`, "no such seat", 2},
		{"a negative seat", `{"end":true}`, "no such seat", -1},
		{"build without the goods", fmt.Sprintf(`{"hall":%d}`, starts[s][0]), "You need", s},
		{"build on covered land", `{"hut":0}`, "water covers", s},
		{"build on a face-down tile", `{"hut":16}`, "face down", s},
		{"a boat where no tile is open", fmt.Sprintf(`{"boat":%d}`, edge(15, 16)), "", s},
		{"sale of a good not held", `{"sell":2}`, "no fish", s},
		{"offer of goods not held", `{"give":[2,0,0,0],"want":[0,1,0,0]}`, "do not have", s},
		{"answer to no offer", `{"accept":true}`, "No offer waits", o},
		{"refusal of no offer", `{"refuse":true}`, "No offer waits", o},
		{"a negative tile", `{"hut":-3}`, "No such tile", s},
		{"a huge tile", `{"hut":4611686018427387904}`, "No such tile", s},
		{"a negative channel", `{"boat":-1}`, "No such channel", s},
		{"a huge sale", `{"sell":4611686018427387904}`, "No such good", s},
		{"a negative sale", `{"sell":-1}`, "No such good", s},
		{"a negative buy", `{"buy":-2}`, "No such good", s},
		{"a negative offer", `{"give":[-1,2,0,0],"want":[0,0,1,0]}`, "Offer 1 to", s},
		{"a huge offer", `{"give":[1,0,0,0],"want":[0,4611686018427387904,0,0]}`, "Offer 1 to", s},
		{"no such order", `{"deliver":99}`, "not open", s},
		{"a negative order", `{"deliver":-1}`, "not open", s},
		{"a new game before the end", `{"again":true}`, "not over", s},
		{"take back no offer", `{"back":true}`, "no open offer", s},
	} {
		t.Run(strings.ReplaceAll(c.name, " ", "_"), func(t *testing.T) {
			want := c.want
			if want == "" {
				want = "boat"
			}
			refused(t, g, c.seat, c.a, want)
		})
	}

	g.Goods[s], g.Goods[o] = [4]int{9, 9, 9, 9}, [4]int{0, 0, 0, 0} // the save is not checked here

	// An offer: the other may answer once; the seat on turn may not answer its own; nobody else may act.
	act(t, g, s, `{"give":[0,0,0,1],"want":[1,0,0,0]}`)
	refused(t, g, s, `{"accept":true}`, "No offer waits")
	refused(t, g, o, `{"hut":12}`, "Answer the offer")
	refused(t, g, s, `{"sell":0}`, "Wait for the answer")
	act(t, g, o, `{"refuse":true}`)
	refused(t, g, o, `{"refuse":true}`, "No offer waits")
	refused(t, g, o, `{"accept":true}`, "No offer waits")

	// An order delivered twice.
	id := g.Open[0]
	act(t, g, s, fmt.Sprintf(`{"deliver":%d}`, id))
	refused(t, g, s, fmt.Sprintf(`{"deliver":%d}`, id), "not open")
	refused(t, g, o, fmt.Sprintf(`{"deliver":%d}`, id), "Wait for your turn")
}

// copyTile: tile to with the face of tile from.
func copyTile(from, to any) any {
	x := map[string]any{}
	for k, v := range to.(map[string]any) {
		x[k] = v
	}
	x["good"], x["seasons"] = from.(map[string]any)["good"], from.(map[string]any)["seasons"]
	return x
}

// field reads a number of a tile in a save decoded into maps.
func field(tile any, k string) float64 { return tile.(map[string]any)[k].(float64) }

// Saves: every save of whole games loads back to the same game; a save changed by hand is refused.
func TestHostileSave(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	var mid []byte
	for seed := range uint64(20) {
		g := mkMode(t, []string{cards.Linked, cards.Tablet, cards.Same}[seed%3], 1+int(seed%3), seed, seed%2 == 0)
		for n := 0; !g.Over; n++ {
			if seed%2 == 0 {
				randomStep(t, g, r)
			} else {
				tabletStep(t, g, [2]int{2, 2})
			}
			b, err := g.Save()
			if err != nil {
				t.Fatal(err)
			}
			h, err := load(b)
			if err != nil {
				t.Fatalf("seed %d step %d: a save of play does not load: %v\n%s", seed, n, err, b)
			}
			if b2, _ := h.Save(); string(b2) != string(b) {
				t.Fatalf("seed %d step %d: the loaded game saves differently", seed, n)
			}
			if seed == 1 && g.Round == 5 && g.Offer == nil && mid == nil {
				mid = b
			}
		}
	}
	if mid == nil {
		t.Fatal("no save from the middle of a game")
	}
	if _, err := load(mid); err != nil {
		t.Fatal(err)
	}
	set := func(path string, v any) func(m map[string]any) {
		return func(m map[string]any) {
			keys := strings.Split(path, ".")
			var cur any = m
			for i, k := range keys {
				last := i == len(keys)-1
				switch x := cur.(type) {
				case map[string]any:
					if last {
						x[k] = v
					} else {
						cur = x[k]
					}
				case []any:
					var n int
					fmt.Sscan(k, &n)
					if last {
						x[n] = v
					} else {
						cur = x[n]
					}
				}
			}
		}
	}
	var g0 map[string]any
	_ = json.Unmarshal(mid, &g0)
	down, bare, downEdge := -1, -1, -1
	for i, x := range g0["tiles"].([]any) {
		m := x.(map[string]any)
		if !m["open"].(bool) {
			down = i
		}
		if m["owner"].(float64) < 0 && m["open"].(bool) && !m["wet"].(bool) {
			bare = i
		}
	}
	for _, e := range edgeOf[down] {
		downEdge = e
	}
	hutTile := starts[0][0]
	for _, c := range []struct {
		name string
		f    func(m map[string]any)
	}{
		{"not JSON", nil},
		{"an unknown field", set("steal", 1)},
		{"an unknown mode", set("mode", "hidden")},
		{"a level too high", set("level", 4)},
		{"a level too low", set("level", 0)},
		{"wins below zero", set("wins.0", -1)},
		{"moves below zero", set("moves", -1)},
		{"round zero", set("round", 0)},
		{"round past the end", set("round", R.Rounds+1)},
		{"no such seat on turn", set("turn", 2)},
		{"the wrong seat on turn", set("turn", 1-int(g0["turn"].(float64)))},
		{"turns that do not fit the round", set("turns", 1)},
		{"a starter that does not fit", set("starter", 1-int(g0["starter"].(float64)))},
		{"a first seat of 3", set("first", 3)},
		{"a tile with no good", set("tiles.20.good", 7)},
		{"a tile paying three seasons", set("tiles.20.seasons", 7)},
		{"a face twice", func(m map[string]any) {
			ts := m["tiles"].([]any)
			ts[20] = ts[21]
		}},
		{"200 tiles, the first one again and again", func(m map[string]any) {
			ts := m["tiles"].([]any)
			for len(ts) < 200 {
				ts = append(ts, ts[0])
			}
			m["tiles"] = ts
		}},
		{"25 tiles", func(m map[string]any) {
			ts := m["tiles"].([]any)
			m["tiles"] = append(ts, ts[len(ts)-1])
		}},
		{"23 tiles", func(m map[string]any) { m["tiles"] = m["tiles"].([]any)[:N-1] }},
		{"no tiles", set("tiles", nil)},
		{"a tile with a field it does not know", set("tiles.3.gold", 1)},
		{"a deal from before the mirror: each face once", func(m map[string]any) {
			ts := m["tiles"].([]any)
			for i, f := range faces() {
				x := ts[i].(map[string]any)
				x["good"], x["seasons"] = f.Good, f.Seasons
			}
		}},
		{"a mirror pair with two faces", func(m map[string]any) {
			x := m["tiles"].([]any)[mirror(down)].(map[string]any)
			x["seasons"] = pairs[(slices.Index(pairs, int(x["seasons"].(float64)))+1)%len(pairs)]
		}},
		{"one face on two mirror pairs, six tiles a good", func(m map[string]any) {
			// b takes the face of a, a tile of the same good with another season pair: the counts stay right.
			ts := m["tiles"].([]any)
			for _, a := range left {
				for _, b := range left {
					if b != a && field(ts[a], "good") == field(ts[b], "good") && field(ts[a], "seasons") != field(ts[b], "seasons") {
						ts[b], ts[mirror(b)] = copyTile(ts[a], ts[b]), copyTile(ts[a], ts[mirror(b)])
						return
					}
				}
			}
			panic("no two left tiles of one good")
		}},
		{"a middle tile with the face of a pair, six tiles a good", func(m map[string]any) {
			// A middle tile takes the face of a left tile of its own good: the counts stay right.
			ts := m["tiles"].([]any)
			c := middle[0]
			for _, a := range left {
				if field(ts[a], "good") == field(ts[c], "good") && field(ts[a], "seasons") != field(ts[c], "seasons") {
					ts[c] = copyTile(ts[a], ts[c])
					return
				}
			}
			panic("no left tile of the middle good")
		}},
		{"an open row face down", set("tiles.3.open", false)},
		{"a hut on covered land", set(fmt.Sprintf("tiles.%d.wet", hutTile), true)},
		{"a hut on a face-down tile", set(fmt.Sprintf("tiles.%d.owner", down), 0)},
		{"a hall without a hut", set(fmt.Sprintf("tiles.%d.hall", bare), true)},
		{"a start hut gone", set(fmt.Sprintf("tiles.%d.owner", starts[0][0]), -1)},
		{"an owner 5", set(fmt.Sprintf("tiles.%d.owner", hutTile), 5)},
		{"too few channels", func(m map[string]any) { m["boats"] = m["boats"].([]any)[:3] }},
		{"a boat of seat 2", set("boats.0", 2)},
		{"a boat beside face-down tiles", set(fmt.Sprintf("boats.%d", downEdge), 0)},
		{"goods from nowhere", set("goods.0.0", int(g0["goods"].([]any)[0].([]any)[0].(float64))+1)},
		{"goods below zero", set("goods.1.2", -1)},
		{"goods past the cap of 99, with the sums kept", func(m map[string]any) {
			goods := m["goods"].([]any)[0].([]any)
			in := m["in"].([]any)
			in[0] = in[0].(float64) + float64(maxGoods+1) - goods[0].(float64)
			goods[0] = maxGoods + 1
		}},
		{"shells from nowhere", set("shells.0", int(g0["shells"].([]any)[0].(float64))+5)},
		{"shells below zero", set("shells.1", -1)},
		{"a price of zero", set("prices.0", 0)},
		{"a price too high", set("prices.1", R.PriceMax+1)},
		{"a price move of two", set("moved.2", 2)},
		{"market steps past the cap", set("steps", R.Steps+1)},
		{"offers past the cap", set("made", R.Offers+1)},
		{"feasts past the cap", set("feasts", R.MaxFeasts+1)},
		{"an order twice", func(m map[string]any) {
			op := m["open"].([]any)
			op[1] = op[0]
		}},
		{"an order lost", func(m map[string]any) { m["stack"] = m["stack"].([]any)[1:] }},
		{"an order of no number", set("open.0", 99)},
		{"an offer of the seat not on turn", set("offer", map[string]any{"from": 1 - int(g0["turn"].(float64)), "give": []int{1, 0, 0, 0}, "want": []int{0, 1, 0, 0}})},
		{"an offer of goods not held", func(m map[string]any) {
			m["offer"] = map[string]any{"from": m["turn"], "give": []int{90, 0, 0, 0}, "want": []int{0, 1, 0, 0}}
			m["made"] = 1
		}},
		{"an offer of nothing", func(m map[string]any) {
			m["offer"] = map[string]any{"from": m["turn"], "give": []int{0, 0, 0, 0}, "want": []int{0, 1, 0, 0}}
			m["made"] = 1
		}},
		{"an event of an unknown kind", func(m map[string]any) {
			m["events"] = []any{map[string]any{"seat": 0, "kind": "steal", "tile": -1, "good": -1, "n": 0, "goods": []int{0, 0, 0, 0}, "back": []int{0, 0, 0, 0}, "at": m["turns"]}}
		}},
		{"an event on no tile", func(m map[string]any) {
			m["events"] = []any{map[string]any{"seat": 0, "kind": "hut", "tile": 99, "good": -1, "n": 0, "goods": []int{0, 0, 0, 0}, "back": []int{0, 0, 0, 0}, "at": m["turns"]}}
		}},
		{"too many events", func(m map[string]any) {
			es := []any{}
			for range maxEvents + 1 {
				es = append(es, map[string]any{"seat": 0, "kind": "end", "tile": -1, "good": -1, "n": 0, "goods": []int{0, 0, 0, 0}, "back": []int{0, 0, 0, 0}, "at": m["turns"]})
			}
			m["events"] = es
		}},
		{"over in the middle", set("over", true)},
		{"a winner before the end", set("winner", 0)},
		{"a feast count past the seasons", set("feasted.0", R.Rounds+1)},
		{"a huge count of goods in", set("in.0", 1<<40)},
	} {
		t.Run(strings.ReplaceAll(c.name, " ", "_"), func(t *testing.T) {
			b := []byte(`{"mode":`)
			if c.f != nil {
				var m map[string]any
				if err := json.Unmarshal(mid, &m); err != nil {
					t.Fatal(err)
				}
				c.f(m)
				b, _ = json.Marshal(m)
			}
			if _, err := load(b); err == nil {
				t.Fatalf("a save with %s loads", c.name)
			}
		})
	}
	// A finished game with a wrong winner.
	g := mkMode(t, cards.Linked, 2, 3, true)
	for !g.Over {
		tabletStep(t, g, [2]int{2, 2})
	}
	b, _ := g.Save()
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	m["winner"] = 1 - g.Winner
	if g.Winner < 0 {
		m["winner"] = 0
	}
	b, _ = json.Marshal(m)
	if _, err := load(b); err == nil {
		t.Fatal("a finished game with the wrong winner loads")
	}
}

// Conservation: through whole games, no good and no shell comes from nowhere or goes nowhere, nothing ever
// goes below zero, and each tile keeps its face.
func TestConservation(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	for seed := range uint64(60) {
		g := mkMode(t, cards.Same, 1, seed, seed%3 == 0)
		faces := g.Tiles
		for !g.Over {
			if seed%2 == 0 {
				randomStep(t, g, r)
			} else {
				tabletStep(t, g, [2]int{1 + int(seed%3), 1 + int(seed/3%3)})
			}
			if err := g.valid(); err != nil {
				t.Fatalf("seed %d round %d: %v", seed, g.Round, err)
			}
			for i := range g.Tiles {
				if g.Tiles[i].land != faces[i].land {
					t.Fatalf("seed %d: tile %d changed its face", seed, i)
				}
			}
		}
	}
}

// One tablet for two: the steps go to the seat on turn (or the one an offer waits on) and both goods show.
func TestOneTablet(t *testing.T) {
	g := mkMode(t, cards.Same, 1, 11, false)
	if g.Seats() != 1 {
		t.Fatal("seats")
	}
	first := g.Turn
	act(t, g, 0, `{"give":[0,0,0,1],"want":[0,1,0,0]}`)
	v := g.ViewFor(0).(view)
	if v.You != 1-first || v.Offer == nil || v.Players[0].Goods == nil || v.Players[1].Goods == nil {
		t.Fatalf("the answer's view: you %d", v.You)
	}
	act(t, g, 0, `{"refuse":true}`)
	act(t, g, 0, `{"end":true}`)
	if g.Turn != 1-first {
		t.Fatal("the turn did not pass")
	}
	if v := g.ViewFor(0).(view); v.You != g.Turn {
		t.Fatal("the view is not the turn's")
	}
	for !g.Over {
		act(t, g, 0, `{"end":true}`)
	}
	act(t, g, 0, `{"again":true}`)
	if g.Over || g.Round != 1 {
		t.Fatal("no new game on one tablet")
	}
}

// Two tablets: a new game needs both; the wins carry.
func TestAgain(t *testing.T) {
	g := mkMode(t, cards.Linked, 2, 12, true)
	for !g.Over {
		act(t, g, g.Turn, `{"end":true}`)
	}
	won := g.Wins
	act(t, g, 0, `{"again":true}`)
	if !g.Over {
		t.Fatal("a new game on one ask")
	}
	refused(t, g, 0, `{"end":true}`, "over")
	act(t, g, 1, `{"again":true}`)
	if g.Over || g.Round != 1 || g.Wins != won {
		t.Fatal("no new game after both asked")
	}
	b, _ := g.Save()
	if _, err := load(b); err != nil {
		t.Fatalf("the new game does not load: %v", err)
	}
}
