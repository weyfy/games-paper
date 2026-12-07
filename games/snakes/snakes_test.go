package snakes

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

func init() { table.Pause = 0 }

// A fixed board for the tests: ladder 3 -> 22, snake 27 -> 5, snake 99 -> 41, ladder 80 -> 100 is not allowed
// (100 is the goal), so ladder 71 -> 92.
const board = `[{"from":3,"to":22},{"from":27,"to":5},{"from":71,"to":92},{"from":99,"to":41}]`

func newG(t *testing.T, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(3, 4))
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

func two(extra string) string {
	return `{"players":[{"side":"near","colour":0,"tablet":false,"level":0},{"side":"far","colour":1,"tablet":false,"level":0}],"board":` + board + extra + `}`
}

func TestBoards(t *testing.T) {
	for seed := uint64(0); seed < 500; seed++ {
		b := NewBoard(kit.Rand(seed, 1))
		g := &state{Players: table.Defaults(2), Dice: table.DiceReal, Finish: Exact, Board: b}
		if err := g.checkSetup(); err != nil {
			t.Fatalf("seed %d: %v %v", seed, err, b)
		}
		up, down := 0, 0
		for _, l := range b {
			if l.To > l.From {
				up++
			} else {
				down++
			}
		}
		if up != Ladders || down != Snakes {
			t.Fatalf("seed %d: %d ladders, %d snakes", seed, up, down)
		}
	}
	a, b := NewBoard(kit.Rand(1, 1)), NewBoard(kit.Rand(2, 1))
	if a[0] == b[0] && a[1] == b[1] && a[2] == b[2] {
		t.Error("two seeds, one board")
	}
}

func TestMoves(t *testing.T) {
	g := newG(t, two(""))
	refuse(t, g, `{"roll":7}`)
	refuse(t, g, `{"roll":0}`) // real dice: a number
	refuse(t, g, `{"move":1}`)
	act(t, g, `{"roll":3}`) // 0 -> 3, up to 22
	if g.Now.Pos[0] != 22 || g.Now.Turn != 1 || !strings.Contains(g.Now.Text, "ladder") {
		t.Fatalf("ladder: %+v", g.Now)
	}
	act(t, g, `{"roll":2}`)
	act(t, g, `{"roll":5}`) // 22 -> 27, down to 5
	if g.Now.Pos[0] != 5 || !strings.Contains(g.Now.Text, "snake") {
		t.Fatalf("snake: %+v", g.Now)
	}
	if l := g.Now.Last; len(l) != 4 || l[1] != 22 || l[2] != 27 || l[3] != 5 {
		t.Fatalf("last %v", l)
	}
	act(t, g, `{"undo":true}`)
	if g.Now.Pos[0] != 22 || g.Now.Turn != 0 {
		t.Fatalf("undo: %+v", g.Now)
	}
	v := g.View().(view)
	if !v.Roll || !v.CanUndo || v.Players[0].At != 22 {
		t.Fatalf("view %+v", v)
	}
}

func TestFinish(t *testing.T) {
	for _, c := range []struct {
		finish   string
		from, d  int
		want     int
		wantOver bool
	}{
		{Exact, 97, 3, 100, true}, {Exact, 97, 5, 97, false},
		{Bounce, 97, 5, 98, false}, {Bounce, 96, 5, 41, false}, // 101 bounces to 99, a snake down to 41
		{Any, 97, 6, 100, true},
	} {
		g := newG(t, two(`,"finish":"`+c.finish+`"`))
		g.Now.Pos[0] = c.from
		act(t, g, `{"roll":`+string(rune('0'+c.d))+`}`)
		if g.Now.Pos[0] != c.want || (g.Now.Won == 0) != c.wantOver {
			t.Errorf("%s from %d with %d: at %d, won %d", c.finish, c.from, c.d, g.Now.Pos[0], g.Now.Won)
		}
		if c.wantOver {
			refuse(t, g, `{"roll":1}`)
			if v := g.View().(view); !v.Over || v.Rank[0] != 0 {
				t.Errorf("end view %+v", v)
			}
		}
	}
}

func TestTabletSeat(t *testing.T) {
	// The tablet rolls: it rolls for itself; a person may not roll for it.
	g := newG(t, `{"players":[{"side":"near","colour":0,"tablet":false,"level":0},{"side":"far","colour":1,"tablet":true,"level":1}],"dice":"tablet"}`)
	refuse(t, g, `{"roll":3}`)
	act(t, g, `{"roll":0}`)
	if g.Now.Turn != 1 && g.Now.Die != 6 {
		t.Fatal("turn")
	}
	if g.Now.Turn == 1 {
		refuse(t, g, `{"roll":0}`)
		if !think(g) {
			t.Fatal("the tablet does not roll")
		}
		act(t, g, `{"undo":true}`)
		if g.Now.Turn != 0 || g.Now.Pos[1] != 0 {
			t.Fatalf("undo goes back over the tablet's roll: %+v", g.Now)
		}
	}
	// Real dice: a person rolls for the tablet seat; the tablet does not think.
	g = newG(t, `{"players":[{"side":"near","colour":0,"tablet":false,"level":0},{"side":"far","colour":1,"tablet":true,"level":1}],"board":`+board+`}`)
	act(t, g, `{"roll":1}`)
	if think(g) {
		t.Fatal("the tablet waits for the number")
	}
	act(t, g, `{"roll":2}`)
	if g.Now.Pos[1] != 2 {
		t.Fatal("the entered die moves the tablet seat")
	}
}

func TestWholeGames(t *testing.T) {
	for n := 2; n <= 6; n++ {
		for _, dice := range []string{"real", "tablet"} {
			for _, fin := range []string{Exact, Bounce, Any} {
				ps := table.Defaults(n)
				for i := range ps {
					if i > 0 {
						ps[i].Tablet, ps[i].Level = true, 1
					}
				}
				b, _ := json.Marshal(map[string]any{"players": ps, "dice": dice, "finish": fin})
				gg, err := newGame(json.RawMessage(b), kit.Rand(uint64(n), 7))
				if err != nil {
					t.Fatal(err)
				}
				g := gg.(*state)
				for steps := 0; g.Now.Won < 0; steps++ {
					if steps > 20000 {
						t.Fatalf("no end: %d players, %s, %s", n, dice, fin)
					}
					if !think(g) {
						r := 0
						if dice == "real" {
							r = table.Roll(g.rnd)
						}
						b, _ := json.Marshal(map[string]int{"roll": r})
						act(t, g, string(b))
					}
					if steps%9 == 0 {
						data, _ := g.Save()
						h, err := load(data)
						if err != nil {
							t.Fatalf("load: %v", err)
						}
						g.Now, g.Undo = h.(*state).Now, h.(*state).Undo
					}
				}
				v := g.View().(view)
				if !v.Over || v.Rank[0] != v.Won || v.Players[v.Won].At != Last {
					t.Fatalf("end %+v", v)
				}
			}
		}
	}
	// All tablets with the tablet's dice: the game plays itself to the end.
	b, _ := json.Marshal(map[string]any{"players": []table.Player{{Side: "near", Colour: 0, Tablet: true, Level: 1},
		{Side: "left", Colour: 1, Tablet: true, Level: 1}, {Side: "far", Colour: 2, Tablet: true, Level: 1}}, "dice": "tablet"})
	gg, _ := newGame(json.RawMessage(b), kit.Rand(9, 9))
	g := gg.(*state)
	for steps := 0; think(g); steps++ {
		if steps > 20000 {
			t.Fatal("no end")
		}
	}
	if g.Now.Won < 0 {
		t.Fatal("the tablets stopped before the end")
	}
}

func TestHostileSaves(t *testing.T) {
	g := newG(t, two(""))
	act(t, g, `{"roll":4}`)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("good save: %v", err)
	}
	bad := map[string][2]string{
		"off the board":   {`"pos":[4,0]`, `"pos":[101,0]`},
		"on a ladder":     {`"pos":[4,0]`, `"pos":[3,0]`},
		"won, not at 100": {`"won":-1`, `"won":0`},
		"at 100, no win":  {`"pos":[4,0]`, `"pos":[4,100]`},
		"ladder to 100":   {`{"from":71,"to":92}`, `{"from":71,"to":100}`},
		"shared square":   {`{"from":71,"to":92}`, `{"from":71,"to":22}`},
		"flat snake":      {`{"from":27,"to":5}`, `{"from":27,"to":25}`},
		"finish rule":     {`"finish":"exact"`, `"finish":"never"`},
		"turn":            {`"turn":1`, `"turn":2`},
		"die":             {`"die":4`, `"die":9`},
		"unknown field":   {`"finish":"exact"`, `"finish":"exact","x":1`},
	}
	for name, r := range bad {
		s := strings.Replace(string(good), r[0], r[1], 1)
		if s == string(good) {
			t.Errorf("%s: pattern not found", name)
			continue
		}
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
	many := strings.Repeat(`{"from":3,"to":22},`, 30)
	if _, err := load([]byte(strings.Replace(string(good), `"board":[`, `"board":[`+many, 1))); err == nil {
		t.Error("a board of 34 links loaded")
	}
}

func TestBoardsApart(t *testing.T) {
	for seed := uint64(0); seed < 200; seed++ {
		b := NewBoard(kit.Rand(seed, 1))
		for i := range b {
			if crowded(append(append([]Link{}, b[:i]...), b[i+1:]...), b[i]) {
				t.Fatalf("seed %d: %v comes near another link", seed, b[i])
			}
		}
	}
}
