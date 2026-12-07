package pairs

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

func init() { table.Pause = 0 }

func newG(t *testing.T, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(5, 6))
	if err != nil {
		t.Fatalf("new %s: %v", opts, err)
	}
	return g.(*state)
}

func act(t *testing.T, g *state, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

func refuse(t *testing.T, g *state, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err == nil {
		t.Fatalf("%s was accepted", a)
	}
}

func flip(t *testing.T, g *state, i int) {
	t.Helper()
	b, _ := json.Marshal(map[string]int{"flip": i})
	act(t, g, string(b))
}

func think(g *state) bool {
	job := g.Think()
	if job == nil {
		return false
	}
	if apply := job(context.Background()); apply != nil {
		apply()
	}
	return true
}

// twin is the other card with the picture of card i; other is a card with another picture.
func twin(g *state, i int) int {
	for j, p := range g.Deck {
		if j != i && p == g.Deck[i] {
			return j
		}
	}
	return -1
}

func other(g *state, i int) int {
	for j, p := range g.Deck {
		if p != g.Deck[i] && g.Now.Taken[j] < 0 {
			return j
		}
	}
	return -1
}

const people = `{"players":[{"side":"near","colour":0,"tablet":false,"level":0},{"side":"far","colour":1,"tablet":false,"level":0}],"size":8}`

func TestDeck(t *testing.T) {
	for size, grid := range Sizes {
		b, _ := json.Marshal(map[string]any{"players": table.Defaults(2), "size": size})
		g := newG(t, string(b))
		if len(g.Deck) != grid[0]*grid[1] || len(g.Deck) != 2*size {
			t.Fatalf("size %d: %d cards", size, len(g.Deck))
		}
		v := g.View().(view)
		for _, c := range v.Cards {
			if c.Pic != -1 || !c.Can {
				t.Fatalf("a card shows its picture at the start: %+v", c)
			}
		}
	}
	refuse := func(o string) {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("%s was accepted", o)
		}
	}
	refuse(`{"size":10}`)
	refuse(`{"players":[{"side":"near","colour":0,"tablet":false,"level":0}]}`)
	refuse(`{"players":[{"side":"near","colour":0,"tablet":false,"level":0},{"side":"near","colour":1,"tablet":false,"level":0}]}`)
	refuse(`{"dice":"real"}`)
}

func TestTurns(t *testing.T) {
	g := newG(t, people)
	refuse(t, g, `{"flip":16}`)
	refuse(t, g, `{"flip":-1}`)
	refuse(t, g, `{"roll":3}`)
	a := 0
	flip(t, g, a)
	refuse(t, g, `{"flip":0}`) // the same card twice
	if v := g.View().(view); v.Cards[a].Pic != g.Deck[a] || v.Cards[1].Pic != -1 {
		t.Fatalf("one card up: %+v", v.Cards[:2])
	}
	// A pair: taken, and the same player goes again.
	flip(t, g, twin(g, a))
	if g.Now.Pairs[0] != 1 || g.Now.Turn != 0 || len(g.Now.Up) != 0 || g.Now.Taken[a] != 0 {
		t.Fatalf("pair: %+v", g.Now)
	}
	refuse(t, g, `{"flip":0}`) // taken
	// A miss: both stay up for all to see, the turn passes.
	b := other(g, a)
	flip(t, g, b)
	c := other(g, b)
	flip(t, g, c)
	if !g.Now.Miss || g.Now.Turn != 1 || len(g.Now.Up) != 2 {
		t.Fatalf("miss: %+v", g.Now)
	}
	if v := g.View().(view); v.Cards[b].Pic < 0 || v.Cards[c].Pic < 0 || !v.Cards[b].Can {
		t.Fatal("the miss is not on show, or its cards cannot be turned again")
	}
	// The next card hides the miss.
	flip(t, g, b)
	if g.Now.Miss || len(g.Now.Up) != 1 {
		t.Fatalf("after the miss: %+v", g.Now)
	}
	// Undo: one card, then back over the miss.
	act(t, g, `{"undo":true}`)
	if !g.Now.Miss || g.Now.Turn != 1 {
		t.Fatalf("undo: %+v", g.Now)
	}
	act(t, g, `{"undo":true}`)
	act(t, g, `{"undo":true}`)
	act(t, g, `{"undo":true}`)
	act(t, g, `{"undo":true}`)
	if g.Now.Moves != 0 || g.View().(view).CanUndo {
		t.Fatalf("undo to the start: %+v", g.Now)
	}
	refuse(t, g, `{"undo":true}`)
}

func TestEnd(t *testing.T) {
	g := newG(t, people)
	for !g.Now.Over() {
		i := 0
		for g.Now.Taken[i] >= 0 {
			i++
		}
		flip(t, g, i)
		flip(t, g, twin(g, i))
	}
	v := g.View().(view)
	if !v.Over || g.Now.Pairs[0] != 8 || len(v.Winners) != 1 || v.Winners[0] != 0 {
		t.Fatalf("end: %+v", v)
	}
	refuse(t, g, `{"flip":0}`)
	// A shared win: four pairs each.
	g = newG(t, people)
	for k := 0; k < 8; k++ {
		i := 0
		for g.Now.Taken[i] >= 0 {
			i++
		}
		flip(t, g, i)
		flip(t, g, twin(g, i))
		if k == 3 {
			j := other(g, i)
			flip(t, g, j)
			flip(t, g, other(g, j)) // a miss: the turn passes
		}
	}
	if v := g.View().(view); len(v.Winners) != 2 {
		t.Fatalf("shared win: %+v %+v", v.Winners, g.Now.Pairs)
	}
}

func TestTablet(t *testing.T) {
	g := newG(t, `{"players":[{"side":"near","colour":0,"tablet":false,"level":0},{"side":"far","colour":1,"tablet":true,"level":3}],"size":8}`)
	if think(g) {
		t.Fatal("the tablet thinks on a person's turn")
	}
	// The person shows two cards and misses; level 3 keeps both in mind.
	a := 0
	b := other(g, a)
	flip(t, g, a)
	flip(t, g, b)
	if g.Now.Mem[1][a] != g.Deck[a] || g.Now.Mem[1][b] != g.Deck[b] || g.Now.Mem[0][a] != -1 {
		t.Fatalf("memory: %v", g.Now.Mem)
	}
	refuse(t, g, `{"flip":3}`) // the tablet's turn
	// The tablet turns a card; if it is the twin of a card in mind, it takes the pair.
	think(g)
	first := g.Now.Up[0]
	if first == a || first == b {
		t.Fatal("the tablet turned a card it knows as a single")
	}
	want := twin(g, first)
	think(g)
	if (want == a || want == b) && g.Now.Taken[first] != 1 {
		t.Fatal("the tablet missed a pair it knew")
	}
	// Undo goes back over the tablet's cards to the person's last card.
	act(t, g, `{"undo":true}`)
	if g.Now.Turn != 0 || len(g.Now.Up) != 1 || g.Now.Up[0] != a {
		t.Fatalf("undo: %+v", g.Now)
	}
}

func TestWholeGames(t *testing.T) {
	for n := 2; n <= 4; n++ {
		for size := range Sizes {
			ps := table.Defaults(n)
			for i := range ps {
				if i > 0 {
					ps[i].Tablet, ps[i].Level = true, 1+i%3
				}
			}
			b, _ := json.Marshal(map[string]any{"players": ps, "size": size})
			gg, err := newGame(json.RawMessage(b), kit.Rand(uint64(n), uint64(size)))
			if err != nil {
				t.Fatal(err)
			}
			g := gg.(*state)
			for steps := 0; !g.Now.Over(); steps++ {
				if steps > 5000 {
					t.Fatalf("no end: %d players, %d pairs", n, size)
				}
				if !think(g) {
					// The person turns a random free card.
					var free []int
					for i := range g.Deck {
						if g.CanFlip(i) {
							free = append(free, i)
						}
					}
					flip(t, g, free[g.rnd.IntN(len(free))])
				}
				if steps%7 == 0 {
					data, _ := g.Save()
					h, err := load(data)
					if err != nil {
						t.Fatalf("load: %v", err)
					}
					g.Now, g.Undo = h.(*state).Now, h.(*state).Undo
				}
			}
			v := g.View().(view)
			sum := 0
			for _, p := range v.Players {
				sum += p.Pairs
			}
			if sum != size || len(v.Winners) == 0 {
				t.Fatalf("end %+v", v)
			}
		}
	}
	// Tablets alone play to the end.
	for lv := 1; lv <= 3; lv++ {
		ps := table.Defaults(3)
		for i := range ps {
			ps[i].Tablet, ps[i].Level = true, lv
		}
		b, _ := json.Marshal(map[string]any{"players": ps, "size": 18})
		gg, _ := newGame(json.RawMessage(b), kit.Rand(9, uint64(lv)))
		g := gg.(*state)
		for steps := 0; think(g); steps++ {
			if steps > 5000 {
				t.Fatal("no end")
			}
		}
		if !g.Now.Over() {
			t.Fatal("the tablets stopped before the end")
		}
	}
}

// TestLevels: a higher level wins most games against a lower one.
func TestLevels(t *testing.T) {
	for _, pair := range [][2]int{{3, 1}, {3, 2}, {2, 1}} {
		hi, lo := 0, 0
		for game := 0; game < 200; game++ {
			ps := table.Defaults(2)
			first := game % 2 // the higher level begins in half the games
			ps[0].Tablet, ps[1].Tablet = true, true
			ps[first].Level, ps[1-first].Level = pair[0], pair[1]
			b, _ := json.Marshal(map[string]any{"players": ps, "size": 12})
			gg, _ := newGame(json.RawMessage(b), kit.Rand(uint64(game), 77))
			g := gg.(*state)
			for think(g) {
			}
			switch {
			case g.Now.Pairs[first] > g.Now.Pairs[1-first]:
				hi++
			case g.Now.Pairs[first] < g.Now.Pairs[1-first]:
				lo++
			}
		}
		t.Logf("level %d against %d: %d wins, %d losses in 200 games", pair[0], pair[1], hi, lo)
		if hi <= lo*3/2 {
			t.Errorf("level %d does not beat level %d: %d to %d", pair[0], pair[1], hi, lo)
		}
	}
}

func TestHostileSaves(t *testing.T) {
	g := newG(t, `{"players":[{"side":"near","colour":0,"tablet":false,"level":0},{"side":"far","colour":1,"tablet":true,"level":3}],"size":8}`)
	a := 0
	flip(t, g, a)
	flip(t, g, twin(g, a))
	b := other(g, a)
	flip(t, g, b)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("good save: %v", err)
	}
	s := string(good)
	var d map[string]any
	_ = json.Unmarshal(good, &d)
	deck := d["deck"].([]any)
	wrongDeck := strings.Replace(s, `"deck":[`, `"deck":[`+itoa(int(deck[0].(float64)))+`,`, 1)
	bad := map[string][2]string{
		"size":          {`"size":8`, `"size":9`},
		"deck":          {`"deck":[`, `"deck":[`},
		"turn":          {`"turn":0`, `"turn":2`},
		"pair count":    {`"pairs":[1,0]`, `"pairs":[2,0]`},
		"miss flag":     {`"miss":false`, `"miss":true`},
		"unknown field": {`"size":8`, `"size":8,"x":1`},
		"level":         {`"level":3`, `"level":4`},
	}
	for name, r := range bad {
		x := strings.Replace(s, r[0], r[1], 1)
		if name == "deck" {
			x = wrongDeck
		}
		if x == s {
			t.Errorf("%s: pattern not found", name)
			continue
		}
		if _, err := load([]byte(x)); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
	// A false memory, half a pair taken, a taken card face up.
	h, _ := load(good)
	for name, f := range map[string]func(c *core){
		"false memory": func(c *core) { c.Mem[1][b] = (g.Deck[b] + 1) % Shapes },
		"half a pair":  func(c *core) { c.Taken[twin(g, b)] = 0 },
		"taken up":     func(c *core) { c.Up = []int{a} },
		"two alike up": func(c *core) { c.Up, c.Miss = []int{b, twin(g, b)}, true },
	} {
		x := h.(*state)
		c := copyCore(x.Now)
		f(&c)
		if err := x.checkCore(c); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
