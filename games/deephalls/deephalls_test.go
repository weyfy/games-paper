package deephalls

import (
	"bytes"
	"encoding/json"
	"fmt"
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

func mustSave(t testing.TB, g *state) []byte {
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// saveLoad saves and loads the game and checks that the view stays the same. Play goes on with the loaded game.
func saveLoad(t testing.TB, g *state) *state {
	data := mustSave(t, g)
	if len(data) > kit.MaxSave {
		t.Fatal("save too large")
	}
	h, err := load(data)
	if err != nil {
		t.Fatalf("dungeon %d: a save of real play did not load: %v\n%s", g.Seed, err, data)
	}
	if !bytes.Equal(viewJSON(t, g), viewJSON(t, h)) {
		t.Fatalf("dungeon %d: the view changed by save and load", g.Seed)
	}
	return h.(*state)
}

// Actions the rules refuse in every state.
var hostile = []string{
	`{}`, `{"go":[-1,0]}`, `{"go":[18,3]}`, `{"go":[3,20]}`, `{"go":[0,0]}`, `{"go":[1]}`, `{"go":[1,2,3]}`,
	`{"go":[1.5,2]}`, `{"go":"here"}`, `{"down":true,"rest":true}`, `{"go":[1,1],"use":"potion"}`,
	`{"down":false}`, `{"rest":false}`, `{"use":"stone"}`, `{"use":"blade"}`, `{"use":"gold"}`, `{"use":""}`,
	`{"again":{"seed":0}}`, `{"again":{"seed":1000000}}`, `{"again":{"hero":"king"}}`, `{"again":{"diff":3}}`,
	`{"again":{"diff":-1}}`, `{"again":{"x":1}}`, `{"again":{"seed":5},"rest":true}`, `{"bogus":1}`, `[1,2]`,
	`"rest"`, `{"rest":true}{}`, `{"go":[99999999999999999999,1]}`, `null`,
}

// randomAction is a random tap or button: a neighbour, a far tile, rest, a thing from the pack, the stairs.
func randomAction(g *state, rnd interface{ IntN(int) int }) string {
	me := g.me()
	switch r := rnd.IntN(20); {
	case r < 12:
		return goAct(pos{me.X + rnd.IntN(3) - 1, me.Y + rnd.IntN(3) - 1})
	case r < 16:
		return goAct(pos{rnd.IntN(W), rnd.IntN(H)})
	case r < 17:
		return `{"rest":true}`
	case r < 18:
		return `{"down":true}`
	default:
		return fmt.Sprintf(`{"use":%q}`, []string{"potion", "spark", "light"}[rnd.IntN(3)])
	}
}

// Random play from many dungeons never panics and always ends. At every step a save loads to the same view,
// every hostile action is refused and changes nothing, and a refused random action changes nothing either.
func TestRandomPlayProperties(t *testing.T) {
	n := 40
	if testing.Short() {
		n = 8
	}
	for seed := 1; seed <= n; seed++ {
		g := fresh(seed, seed%3, heroes[seed%len(heroes)].ID, []Run{})
		rnd := kit.Rand(uint64(seed), 77)
		for acts := 0; g.Over == ""; acts++ {
			if acts > 20*maxTurns {
				t.Fatalf("dungeon %d does not end", seed)
			}
			before := mustSave(t, g)
			if acts%10 == 0 {
				for _, h := range hostile {
					if err := g.Act(json.RawMessage(h)); err == nil {
						t.Fatalf("dungeon %d: hostile action %s passed", seed, h)
					}
					if !bytes.Equal(before, mustSave(t, g)) {
						t.Fatalf("dungeon %d: hostile action %s changed the game", seed, h)
					}
				}
				if g.Map[g.me().i()] != tStairs && g.Act(json.RawMessage(`{"down":true}`)) == nil {
					t.Fatalf("dungeon %d: down off the stairs passed", seed)
				}
				for _, k := range []string{"potion", "spark", "light"} {
					if !has(g, k) && g.Act(json.RawMessage(fmt.Sprintf(`{"use":%q}`, k))) == nil {
						t.Fatalf("dungeon %d: a %s not in the pack was used", seed, k)
					}
				}
			}
			a := randomAction(g, rnd)
			if err := g.Act(json.RawMessage(a)); err != nil && !bytes.Equal(before, mustSave(t, g)) {
				t.Fatalf("dungeon %d: the refused action %s changed the game", seed, a)
			}
			g = saveLoad(t, g)
		}
		for _, a := range []string{goAct(g.me()), `{"rest":true}`, `{"down":true}`, `{"use":"potion"}`} {
			if g.Act(json.RawMessage(a)) == nil {
				t.Fatalf("dungeon %d: %s after the end passed", seed, a)
			}
		}
		if len(g.Hall) != 1 || g.Hall[0].Seed != seed || g.Hall[0].Won != (g.Over == "win") {
			t.Fatalf("the hall did not record the run: %+v", g.Hall)
		}
		if g.View().(view).Story == "" {
			t.Fatal("no story at the end")
		}
	}
}

// The test player's runs also load to the same view at every step, to the end.
func TestCarefulPlaySavesEveryStep(t *testing.T) {
	for seed := 1; seed <= 6; seed++ {
		g := fresh(seed, 0, heroes[seed%len(heroes)].ID, []Run{})
		b := &beginner{}
		for n := 0; g.Over == ""; n++ {
			if n > 3*maxTurns {
				t.Fatalf("dungeon %d does not end", seed)
			}
			if err := act(g, b.next(g)); err != nil {
				act(g, goAct(g.me()))
			}
			g = saveLoad(t, g)
		}
	}
}

func TestSameSeedSameDungeon(t *testing.T) {
	a, _ := newGame(json.RawMessage(`{"seed":4242,"hero":"scout","diff":1}`), kit.Rand(1, 1))
	b, _ := newGame(json.RawMessage(`{"seed":4242,"hero":"scout","diff":1}`), kit.Rand(2, 2))
	if !bytes.Equal(viewJSON(t, a), viewJSON(t, b)) {
		t.Fatal("the same dungeon number made two dungeons")
	}
	// The same taps give the same game.
	for k := 0; k < 300; k++ {
		x, y := a.(*state), b.(*state)
		if x.Over != "" {
			break
		}
		m := firstTimer(x)
		ex, ey := act(x, m), act(y, m)
		if (ex == nil) != (ey == nil) || !bytes.Equal(mustSave(t, x), mustSave(t, y)) {
			t.Fatal("the same taps in the same dungeon went two ways")
		}
	}
	c, _ := newGame(json.RawMessage(`{}`), kit.Rand(3, 3))
	if s := c.(*state).Seed; s < 1 || s > maxSeed || c.(*state).Hero != "soldier" || c.(*state).Diff != 0 {
		t.Fatalf("defaults: seed %d", s)
	}
	for _, o := range []string{`{"seed":0}`, `{"seed":-4}`, `{"seed":1000000}`, `{"size":3}`, `{"seed":"7"}`,
		`{"hero":"king"}`, `{"diff":3}`, `{"diff":-1}`, `{"hero":"scout"}{}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("options %s passed", o)
		}
	}
	// The heroes start apart.
	s, sc, h := fresh(9, 0, "soldier", []Run{}), fresh(9, 0, "scout", []Run{}), fresh(9, 0, "healer", []Run{})
	if s.MaxHP <= sc.MaxHP || !has(sc, "light") || len(h.Pack) < 2 || h.hero().Mend >= s.hero().Mend ||
		sc.sight() <= s.sight() {
		t.Fatal("the three heroes do not start apart")
	}
}

// Again starts a new run and keeps the hall of the last ten runs, newest first.
func TestAgainKeepsTheHall(t *testing.T) {
	g := fresh(10, 0, "soldier", []Run{})
	for k := 0; k < 12; k++ {
		playOut(t, g, firstTimer)
		if err := act(g, fmt.Sprintf(`{"again":{"seed":%d,"hero":"healer","diff":0}}`, 11+k)); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.Hall) != maxHall || g.Hall[0].Seed != 21 || g.Hall[maxHall-1].Seed != 12 {
		t.Fatalf("hall %+v", g.Hall)
	}
	if g.Seed != 22 || g.Over != "" || g.Hero != "healer" || g.Depth != 1 || g.Turn != 0 {
		t.Fatal("again did not start dungeon 22")
	}
	// Again in the middle of a run gives it up without a hall line.
	if err := act(g, `{"again":{}}`); err != nil || len(g.Hall) != maxHall {
		t.Fatal("again mid-run", err)
	}
	saveLoad(t, g)
}

// level0 is a small hand-made level: one room, the hero in its corner.
func level0(t *testing.T, rows ...string) *state {
	t.Helper()
	g := fresh(1, 0, "soldier", []Run{})
	m := []byte(strings.Repeat("#", W*H))
	for y, r := range rows {
		for x := range r {
			c := r[x]
			switch c {
			case '@':
				g.X, g.Y = x, y
				c = '.'
			}
			m[pos{x, y}.i()] = c
		}
	}
	g.Map = string(m)
	g.Seen = strings.Repeat("0", W*H)
	g.Items, g.Foes = []Item{}, []Foe{}
	g.look()
	return g
}

// The rules by hand: doors open by a step, a trap hurts once found, a draught heals, a blade adds harm,
// a corner can not be cut but a tap across it walks round, the stairs lead down and heal.
func TestRulesByHand(t *testing.T) {
	g := level0(t,
		"##########",
		"#@.+..T.>#",
		"#.#......#",
		"##########")
	do := func(a string) {
		t.Helper()
		if err := act(g, a); err != nil {
			t.Fatalf("%s: %v", a, err)
		}
	}
	if act(g, goAct(pos{2, 2})) == nil {
		t.Fatal("a step onto a wall passed")
	}
	do(goAct(pos{2, 1}))
	do(goAct(pos{3, 1})) // the door opens, the hero stays
	if g.Map[pos{3, 1}.i()] != tOpen || g.me() != (pos{2, 1}) || g.Turn != 2 {
		t.Fatalf("door: %c at %v turn %d", g.Map[pos{3, 1}.i()], g.me(), g.Turn)
	}
	do(goAct(pos{3, 1}))
	// No diagonal out of a doorway: the tap walks round. The first step shows the stairs, so the walk stops.
	turn := g.Turn
	if act(g, goAct(pos{4, 2})) != nil || g.me() != (pos{4, 1}) || g.Seen[pos{8, 1}.i()] != '1' {
		t.Fatal("a diagonal out of a door must walk round and stop at the new stairs; the hero is at", g.me())
	}
	if act(g, goAct(pos{4, 2})) != nil || g.me() != (pos{4, 2}) || g.Turn != turn+2 {
		t.Fatal("the second tap ends the walk round; the hero is at", g.me())
	}
	g.X, g.Y = 5, 1
	hp := g.HP
	do(goAct(pos{6, 1}))
	if g.Map[pos{6, 1}.i()] != tFoundTrap || g.HP != hp-2 {
		t.Fatalf("a trap on depth 1 hurts 2: %d to %d", hp, g.HP)
	}
	do(`{"use":"potion"}`)
	if g.HP != g.MaxHP || has(g, "potion") {
		t.Fatal("the draught did not heal or stayed in the pack")
	}
	if act(g, `{"down":true}`) == nil {
		t.Fatal("down off the stairs passed")
	}
	g.Items = []Item{{Kind: "blade", X: 7, Y: 1}}
	harm := g.Harm
	do(goAct(pos{7, 1}))
	if g.Harm != harm+1 || len(g.Items) != 0 {
		t.Fatal("the blade did not add harm")
	}
	g.HP = 3
	do(goAct(pos{8, 1}))
	do(`{"down":true}`)
	if g.Depth != 2 || g.HP != g.MaxHP || g.MaxHP != 22+downHP {
		t.Fatalf("down: depth %d hp %d/%d", g.Depth, g.HP, g.MaxHP)
	}
}

// A strike on a foe next to the hero; a foe across a door corner can not be struck; the heart stone wins.
func TestFightAndWin(t *testing.T) {
	g := level0(t,
		"#######",
		"#@....#",
		"#.....#",
		"#######")
	g.Depth = Depths
	g.Foes = []Foe{{Kind: 0, X: 2, Y: 1, HP: foeMax(0, 0), Awake: true, FX: -1, FY: -1}}
	g.Items = []Item{{Kind: "stone", X: 5, Y: 1}}
	for k := 0; k < 200 && len(g.Foes) > 0 && g.Over == ""; k++ {
		if err := act(g, goAct(pos{2, 1})); err != nil {
			t.Fatal(err)
		}
		// The status holds the hero's blow, and the mite's answer while it stands.
		st := g.View().(view).Status
		if !strings.HasPrefix(st, "You ") || (len(g.Foes) > 0 && !strings.Contains(st, "The cellar mite ")) {
			t.Fatalf("status %q", st)
		}
	}
	if len(g.Foes) != 0 || g.Kills != 1 {
		t.Fatal("the mite did not fall to strikes")
	}
	if err := act(g, goAct(pos{5, 1})); err != nil {
		t.Fatal(err)
	}
	for k := 0; k < 10 && g.Over == ""; k++ {
		act(g, goAct(pos{5, 1}))
	}
	v := g.View().(view)
	if g.Over != "win" || !strings.Contains(v.Story, "heart stone") || len(g.Hall) != 1 || !g.Hall[0].Won {
		t.Fatalf("no win: %q", v.Story)
	}
	saveLoad(t, g)
}

// A foe that moved is marked where it stood, like the last move in chess.
func TestFoeMoveIsMarked(t *testing.T) {
	g := level0(t,
		"#########",
		"#@......#",
		"#########")
	g.Foes = []Foe{{Kind: 1, X: 5, Y: 1, HP: 3, Awake: true, FX: -1, FY: -1}}
	g.Foes[0].Kind = 0 // a steady mite, not the erratic moth
	if err := act(g, goAct(g.me())); err != nil {
		t.Fatal(err)
	}
	v := g.View().(view)
	if len(v.Foes) != 1 || v.Foes[0].FromX != 5 || v.Cells[pos{5, 1}.i()][3] != 'x' || v.Foes[0].X != 4 {
		t.Fatalf("no mark: %+v", v.Foes)
	}
}

func TestHostileSaves(t *testing.T) {
	g := fresh(7, 1, "scout", []Run{})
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
		"hp high":     edit(func(m map[string]any) { m["hp"] = 999 }),
		"hp zero":     edit(func(m map[string]any) { m["hp"] = 0 }),
		"depth":       edit(func(m map[string]any) { m["depth"] = 9 }),
		"seed":        edit(func(m map[string]any) { m["seed"] = 0 }),
		"diff":        edit(func(m map[string]any) { m["diff"] = 3 }),
		"hero":        edit(func(m map[string]any) { m["hero"] = "king" }),
		"turns":       edit(func(m map[string]any) { m["turn"] = maxTurns + 1 }),
		"map short":   edit(func(m map[string]any) { m["map"] = "#" }),
		"map edge":    edit(func(m map[string]any) { m["map"] = "." + m["map"].(string)[1:] }),
		"map tile":    edit(func(m map[string]any) { mp := []byte(m["map"].(string)); mp[W+1] = 'Z'; m["map"] = string(mp) }),
		"fresh":       edit(func(m map[string]any) { m["fresh"] = 99 }),
		"fresh minus": edit(func(m map[string]any) { m["fresh"] = -1 }),
		"seen":        edit(func(m map[string]any) { m["seen"] = strings.Repeat("2", W*H) }),
		"in a wall":   edit(func(m map[string]any) { m["x"], m["y"] = 0, 0 }),
		"foe hp":      edit(func(m map[string]any) { m["foes"].([]any)[0].(map[string]any)["hp"] = 999 }),
		"foe kind":    edit(func(m map[string]any) { m["foes"].([]any)[0].(map[string]any)["kind"] = 99 }),
		"foe place":   edit(func(m map[string]any) { m["foes"].([]any)[0].(map[string]any)["x"] = 0 }),
		"foe on hero": edit(func(m map[string]any) { f := m["foes"].([]any)[0].(map[string]any); f["x"], f["y"] = m["x"], m["y"] }),
		"item kind":   edit(func(m map[string]any) { m["items"].([]any)[0].(map[string]any)["kind"] = "crown" }),
		"pack kind":   edit(func(m map[string]any) { m["pack"] = []string{"stone"} }),
		"pack full":   edit(func(m map[string]any) { m["pack"] = strings.Split(strings.Repeat("potion ", packMax+1)[1:], " ") }),
		"long log":    edit(func(m map[string]any) { m["log"] = []string{strings.Repeat("a", 400)} }),
		"many logs":   edit(func(m map[string]any) { m["log"] = make([]string, maxLog+1) }),
		"huge hall":   edit(func(m map[string]any) { m["hall"] = make([]Run, maxHall+1) }),
		"bad run":     edit(func(m map[string]any) { m["hall"] = []Run{{Seed: 1, Hero: "soldier", Depth: 99}} }),
		"over word":   edit(func(m map[string]any) { m["over"] = "maybe" }),
		"cause alive": edit(func(m map[string]any) { m["cause"] = "a cold" }),
		"unknown":     edit(func(m map[string]any) { m["x2"] = 1 }),
		"null foes":   edit(func(m map[string]any) { m["foes"] = nil }),
		"trailing":    append(append([]byte{}, good...), '{', '}'),
		"not json":    []byte("dungeon"),
	}
	for name, b := range cases {
		if _, err := load(b); err == nil {
			t.Errorf("hostile save %q loaded", name)
		}
	}
}

// The level fits one screen: the map is the size the page draws.
func TestViewSize(t *testing.T) {
	v := fresh(3, 0, "scout", []Run{}).View().(view)
	if len(v.Cells) != W*H || v.W != W || v.H != H || len(v.Heroes) != 3 {
		t.Fatal("view size")
	}
	for _, c := range v.Cells {
		if len(c) != 4 {
			t.Fatalf("cell %q", c)
		}
	}
}

// A name that starts with a vowel takes "an".
func TestArticles(t *testing.T) {
	for in, want := range map[string]string{"ash moth": "an ash moth", "rib hound": "a rib hound"} {
		if got := aName(in); got != want {
			t.Errorf("aName(%q) = %q, want %q", in, got, want)
		}
	}
	if upper(aName("ash moth")) != "An ash moth" {
		t.Error("upper")
	}
}
