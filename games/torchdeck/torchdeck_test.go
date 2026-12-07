package torchdeck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"gamespaper/kit"
)

func viewJSON(t testing.TB, g kit.Game) []byte {
	b, err := json.Marshal(g.View())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func saveLoad(t testing.TB, g *state) *state {
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := load(data)
	if err != nil {
		t.Fatalf("dungeon %d: a save of real play did not load: %v\n%s", g.Seed, err, data)
	}
	if !bytes.Equal(viewJSON(t, g), viewJSON(t, h)) {
		t.Fatalf("dungeon %d: the view changed by save and load", g.Seed)
	}
	if len(data) > kit.MaxSave {
		t.Fatal("save too large")
	}
	return h.(*state)
}

var hostile = []string{
	`{}`, `{"card":3,"way":"blade"}`, `{"card":-1,"way":"take"}`, `{"card":0,"way":"fly"}`, `{"card":0}`,
	`{"card":0,"way":"blade","slip":true}`, `{"slip":true,"flask":true}`, `{"again":{"seed":0}}`,
	`{"again":{"seed":1000000}}`, `{"again":{"x":1}}`, `{"again":{"seed":5},"slip":true}`, `{"bogus":1}`,
	`{"card":99999999999999999999}`, `[1,2]`, `"slip"`, `{"card":0,"way":"take"}{}`, `{"card":1.5,"way":"leave"}`,
}

// Random legal play from many dungeons never panics and always ends. At every step a save loads to the same view,
// and every hostile action is refused and changes nothing.
func TestRandomPlayProperties(t *testing.T) {
	n := 400
	if testing.Short() {
		n = 60
	}
	for seed := 1; seed <= n; seed++ {
		g := fresh(seed, nil)
		rnd := kit.Rand(uint64(seed), 77)
		for steps := 0; g.Over == ""; steps++ {
			if steps > maxTurns {
				t.Fatalf("dungeon %d does not end", seed)
			}
			before, _ := g.Save()
			for _, h := range hostile {
				if err := g.Act(json.RawMessage(h)); err == nil {
					t.Fatalf("dungeon %d: hostile action %s passed", seed, h)
				}
				if after, _ := g.Save(); !bytes.Equal(before, after) {
					t.Fatalf("dungeon %d: hostile action %s changed the game", seed, h)
				}
			}
			// A way the card does not have, and a card place already taken.
			for i := range g.Room {
				for _, w := range []string{"blade", "fists", "spring", "disarm", "take", "leave", "drink", "flask"} {
					legal := false
					for _, x := range g.Ways(i) {
						legal = legal || x == w
					}
					if legal {
						continue
					}
					if g.Act(json.RawMessage(fmt.Sprintf(`{"card":%d,"way":%q}`, i, w))) == nil {
						t.Fatalf("dungeon %d: way %s at place %d passed", seed, w, i)
					}
				}
			}
			if !g.CanSlip() && g.Act(json.RawMessage(`{"slip":true}`)) == nil {
				t.Fatalf("dungeon %d: a slip that is not allowed passed", seed)
			}
			ms := g.moves()
			if err := g.Act(ms[rnd.IntN(len(ms))].json()); err != nil {
				t.Fatal(err)
			}
			g = saveLoad(t, g)
		}
		if g.Act(json.RawMessage(`{"card":0,"way":"leave"}`)) == nil || g.Act(json.RawMessage(`{"slip":true}`)) == nil {
			t.Fatal("an action after the end passed")
		}
		if len(g.Hall) != 1 || g.Hall[0].Seed != seed || g.Hall[0].Won != (g.Over == "win") {
			t.Fatalf("the hall did not record the run: %+v", g.Hall)
		}
	}
}

func TestSameSeedSameDungeon(t *testing.T) {
	a, _ := newGame(json.RawMessage(`{"seed":4242}`), kit.Rand(1, 1))
	b, _ := newGame(json.RawMessage(`{"seed":4242}`), kit.Rand(2, 2))
	if !bytes.Equal(viewJSON(t, a), viewJSON(t, b)) {
		t.Fatal("the same dungeon number dealt two dungeons")
	}
	c, _ := newGame(json.RawMessage(`{}`), kit.Rand(3, 3))
	if s := c.(*state).Seed; s < 1 || s > maxSeed {
		t.Fatalf("a random dungeon number %d", s)
	}
	for _, o := range []string{`{"seed":0}`, `{"seed":-4}`, `{"seed":1000000}`, `{"size":3}`, `{"seed":"7"}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("options %s passed", o)
		}
	}
	// Every card once in each deal.
	for seed := 1; seed < 200; seed++ {
		seen := map[int]bool{}
		for _, c := range Deal(seed) {
			seen[c] = true
		}
		if len(seen) != deckCards {
			t.Fatal("a deal lost a card")
		}
	}
}

// Again starts a new run and keeps the hall of the last ten runs, newest first.
func TestAgainKeepsTheHall(t *testing.T) {
	g := fresh(10, nil)
	for k := 0; k < 14; k++ {
		playOut(t, g, careful)
		if err := g.Act(json.RawMessage(fmt.Sprintf(`{"again":{"seed":%d}}`, 11+k))); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.Hall) != maxHall || g.Hall[0].Seed != 23 || g.Hall[maxHall-1].Seed != 14 {
		t.Fatalf("hall %+v", g.Hall)
	}
	if g.Seed != 24 || g.Over != "" || g.Torch != MaxTorch {
		t.Fatal("again did not start dungeon 24")
	}
	// Again in the middle of a run gives it up without a hall line.
	if err := g.Act(json.RawMessage(`{"again":{}}`)); err != nil || len(g.Hall) != maxHall {
		t.Fatal("again mid-run", err)
	}
	g = saveLoad(t, g)
}

// The rules by hand: a blade kills and dulls, a weak blade breaks, a trap burns or takes the blade, oil fills
// up to the most, a slip costs and can not repeat.
func TestRulesByHand(t *testing.T) {
	card := func(s, v int) int {
		if v == 14 {
			return s * 13
		}
		return s*13 + v - 1
	}
	rest := func(skip ...int) []int {
		var d []int
		for c := 0; c < deckCards; c++ {
			keep := true
			for _, x := range skip {
				keep = keep && x != c
			}
			if keep {
				d = append(d, c)
			}
		}
		return d
	}
	b9, m7, m12, t9, o14 := card(Diamonds, 9), card(Spades, 7), card(Spades, 12), card(Clubs, 9), card(Hearts, 14)
	g := &state{Seed: 1, Torch: 15, Blade: noCard, Flask: noCard, Prev: noCard, Hall: []Run{}, Gone: []int{},
		Room: []int{b9, m7, m12}, Deck: rest(b9, m7, m12)}
	do := func(a string) {
		t.Helper()
		if err := g.Act(json.RawMessage(a)); err != nil {
			t.Fatalf("%s: %v", a, err)
		}
	}
	if g.Act(json.RawMessage(`{"card":1,"way":"blade"}`)) == nil {
		t.Fatal("a blade fight without a blade passed")
	}
	do(`{"card":0,"way":"take"}`)
	if g.CanSlip() || g.Edge != 9 {
		t.Fatal("slip after a taken card, or the edge is wrong")
	}
	do(`{"card":1,"way":"blade"}`)
	if g.Torch != 15 || g.Edge != 8 || g.Blade != b9 {
		t.Fatalf("kill: torch %d edge %d", g.Torch, g.Edge)
	}
	do(`{"card":2,"way":"blade"}`) // 12 against edge 8: the blade breaks, 4 marks; then the room burns 1
	if g.Torch != 10 || g.Blade != noCard || g.Rooms != 1 {
		t.Fatalf("break: torch %d blade %d rooms %d", g.Torch, g.Blade, g.Rooms)
	}
	g.Room = []int{t9, o14, card(Spades, 2)}
	g.Deck = rest(b9, m7, m12, t9, o14, card(Spades, 2))
	g.Gone = []int{b9, m7, m12}
	do(`{"card":0,"way":"spring"}`)
	if g.Torch != 7 {
		t.Fatalf("trap 9 burns 3: torch %d", g.Torch)
	}
	do(`{"card":1,"way":"flask"}`)
	do(`{"flask":true}`)
	if g.Torch != 14 || g.Flask != noCard {
		t.Fatalf("flask: torch %d", g.Torch)
	}
	do(`{"card":2,"way":"fists"}`)
	if g.Torch != 11 || g.Rooms != 2 {
		t.Fatalf("fists and burn: torch %d", g.Torch)
	}
	do(`{"slip":true}`)
	if g.Torch != 11-SlipCost || g.Act(json.RawMessage(`{"slip":true}`)) == nil {
		t.Fatal("slip cost, or two slips in a row")
	}
	if _, err := load(mustSave(t, g)); err != nil {
		t.Fatal(err)
	}
}

func mustSave(t testing.TB, g *state) []byte {
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestHostileSaves(t *testing.T) {
	g := fresh(7, nil)
	good := mustSave(t, g)
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	edit := func(f func(m map[string]any)) []byte {
		var m map[string]any
		json.Unmarshal(good, &m)
		f(m)
		b, _ := json.Marshal(m)
		return b
	}
	cases := map[string][]byte{
		"torch high":   edit(func(m map[string]any) { m["torch"] = 99 }),
		"torch zero":   edit(func(m map[string]any) { m["torch"] = 0 }),
		"seed":         edit(func(m map[string]any) { m["seed"] = 0 }),
		"double card":  edit(func(m map[string]any) { d := m["deck"].([]any); d[1] = d[0] }),
		"lost card":    edit(func(m map[string]any) { d := m["deck"].([]any); m["deck"] = d[1:] }),
		"card range":   edit(func(m map[string]any) { d := m["deck"].([]any); d[0] = 52.0 }),
		"blade suit":   edit(func(m map[string]any) { d := m["deck"].([]any); m["blade"] = d[0]; m["deck"] = d[1:]; m["edge"] = 1 }),
		"edge alone":   edit(func(m map[string]any) { m["edge"] = 3 }),
		"over word":    edit(func(m map[string]any) { m["over"] = "maybe" }),
		"big room":     edit(func(m map[string]any) { m["room"] = []int{-1, -1, -1, -1} }),
		"empty room":   edit(func(m map[string]any) { r := m["room"].([]any); m["gone"] = r; m["room"] = []int{-1, -1, -1} }),
		"unknown":      edit(func(m map[string]any) { m["x"] = 1 }),
		"prev":         edit(func(m map[string]any) { m["prev"] = 5 }),
		"long text":    edit(func(m map[string]any) { m["last"] = strings.Repeat("a", 400) }),
		"huge hall":    edit(func(m map[string]any) { m["hall"] = make([]Run, 11) }),
		"trailing":     append(append([]byte{}, good...), '{', '}'),
		"not json":     []byte("torch"),
		"null deck":    edit(func(m map[string]any) { m["deck"] = nil }),
		"hall bad run": edit(func(m map[string]any) { m["hall"] = []Run{{Seed: 1, Torch: 50}} }),
	}
	for name, b := range cases {
		if _, err := load(b); err == nil {
			t.Errorf("hostile save %q loaded", name)
		}
	}
}

// The cards are drawn by the app's card drawing of Solitaire; the page imports it from there.
func TestCardDrawingIsThere(t *testing.T) {
	for _, f := range []string{"../patience/Card.qml", "../patience/Suit.qml"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatalf("Torch and deck draws its cards with %s: %v", f, err)
		}
	}
	list, err := os.ReadFile("../../games.list")
	if err != nil || !bytes.Contains(list, []byte("\npatience\n")) {
		t.Fatal("Torch and deck needs patience in games.list: its card drawing comes from there")
	}
}
