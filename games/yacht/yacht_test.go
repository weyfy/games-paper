package yacht

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

func init() { table.Pause = 0 }

func newG(t *testing.T, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 2))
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

// think runs the tablet's step at once; false if the tablet has nothing to do.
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

func TestScore(t *testing.T) {
	cases := []struct {
		d    [Dice]int
		r, p int
	}{
		{[Dice]int{1, 1, 3, 4, 1}, 0, 3}, {[Dice]int{6, 6, 6, 2, 6}, 5, 24},
		{[Dice]int{2, 2, 3, 3, 3}, FullHouse, 13}, {[Dice]int{3, 3, 3, 3, 3}, FullHouse, 0},
		{[Dice]int{2, 2, 2, 2, 5}, FourKind, 8}, {[Dice]int{4, 4, 4, 4, 4}, FourKind, 16},
		{[Dice]int{2, 2, 2, 5, 5}, FourKind, 0},
		{[Dice]int{5, 3, 1, 2, 4}, Little, 30}, {[Dice]int{5, 3, 6, 2, 4}, Little, 0},
		{[Dice]int{5, 3, 6, 2, 4}, Big, 30}, {[Dice]int{1, 2, 3, 4, 6}, Big, 0},
		{[Dice]int{1, 2, 3, 4, 6}, Choice, 16}, {[Dice]int{5, 5, 5, 5, 5}, YachtRow, 50},
		{[Dice]int{5, 5, 5, 5, 4}, YachtRow, 0},
	}
	for _, c := range cases {
		if got := Score(c.d, c.r); got != c.p {
			t.Errorf("%v in %s: %d, want %d", c.d, RowNames[c.r], got, c.p)
		}
		if Score(c.d, c.r) > maxPoints(c.r) {
			t.Errorf("max of %s", RowNames[c.r])
		}
	}
}

func TestRealDicePerson(t *testing.T) {
	g := newG(t, `{"players":[{"side":"near","colour":0,"tablet":false,"level":0},{"side":"far","colour":1,"tablet":false,"level":0}]}`)
	refuse(t, g, `{"write":0}`)
	refuse(t, g, `{"roll":true}`)
	refuse(t, g, `{"enter":[1,2,3]}`)
	refuse(t, g, `{"enter":[1,2,3,4,7]}`)
	act(t, g, `{"enter":[6,6,6,2,6]}`)
	refuse(t, g, `{"enter":[6,6,6,2,6]}`)
	refuse(t, g, `{"hold":0}`)
	v := g.View().(view)
	if v.Preview[5] != 24 || v.Preview[FourKind] != 24 || v.Preview[YachtRow] != 0 || !v.CanPick {
		t.Fatalf("preview %v", v.Preview)
	}
	act(t, g, `{"write":5}`)
	if g.Now.Turn != 1 || g.Now.Sheet[0][5] != 24 || g.Now.Rolls != 0 {
		t.Fatalf("after write: %+v", g.Now)
	}
	act(t, g, `{"enter":[1,1,1,1,1]}`)
	act(t, g, `{"undo":true}`)
	if g.Now.Turn != 1 || g.Now.Rolls != 0 {
		t.Fatal("undo of an entry")
	}
	act(t, g, `{"undo":true}`)
	// Back to the entered dice of player 0, the row open again.
	if g.Now.Turn != 0 || g.Now.Sheet[0][5] != Open || g.Now.Rolls != maxRolls {
		t.Fatalf("undo of a write: %+v", g.Now)
	}
	act(t, g, `{"write":11}`)
	refuse(t, g, `{"write":11}`) // no dice yet for player 1
	act(t, g, `{"enter":[3,3,3,3,3]}`)
	act(t, g, `{"write":11}`)
	if g.Now.Sheet[1][YachtRow] != 50 {
		t.Fatal("yacht")
	}
}

func TestTabletRollsPerson(t *testing.T) {
	g := newG(t, `{"players":[{"side":"near","colour":0,"tablet":false,"level":0}],"dice":"tablet"}`)
	refuse(t, g, `{"enter":[1,2,3,4,5]}`)
	refuse(t, g, `{"hold":0}`)
	act(t, g, `{"roll":true}`)
	first := g.Now.Roll
	act(t, g, `{"hold":0}`)
	act(t, g, `{"hold":2}`)
	act(t, g, `{"roll":true}`)
	if g.Now.Roll[0] != first[0] || g.Now.Roll[2] != first[2] || g.Now.Rolls != 2 {
		t.Fatal("kept dice changed")
	}
	act(t, g, `{"roll":true}`)
	refuse(t, g, `{"roll":true}`)
	refuse(t, g, `{"hold":1}`)
	act(t, g, `{"write":10}`)
	if g.Now.Turn != 0 || g.Now.Rolls != 0 || g.Now.Sheet[0][Choice] < 5 {
		t.Fatalf("solo turn: %+v", g.Now)
	}
}

func TestBonus(t *testing.T) {
	for _, on := range []bool{true, false} {
		opts := `{"players":[{"side":"near","colour":0,"tablet":false,"level":0}],"bonus":false}`
		if on {
			opts = strings.Replace(opts, "false}", "true}", 1)
		}
		g := newG(t, opts)
		for v := 1; v <= 6; v++ {
			d := []int{v, v, v, 1, 2}
			if v <= 2 {
				d = []int{v, v, v, 3, 4}
			}
			b, _ := json.Marshal(map[string]any{"enter": d})
			act(t, g, string(b))
			b, _ = json.Marshal(map[string]any{"write": v - 1})
			act(t, g, string(b))
		}
		up, bonus, total := g.totals(g.Now, 0)
		if up != 63 || (on && (bonus != 35 || total != 98)) || (!on && (bonus != 0 || total != 63)) {
			t.Fatalf("bonus %v: %d %d %d", on, up, bonus, total)
		}
	}
}

// The tablet seat with real dice: a person enters the dice, the tablet keeps and writes.
func TestTabletRealDice(t *testing.T) {
	g := newG(t, `{"players":[{"side":"near","colour":0,"tablet":false,"level":0},{"side":"far","colour":1,"tablet":true,"level":3}]}`)
	act(t, g, `{"enter":[1,2,3,4,6]}`)
	act(t, g, `{"write":10}`)
	if think(g) {
		t.Fatal("the tablet must wait for the dice")
	}
	v := g.View().(view)
	if !v.Enter || len(v.Fixed) != 0 {
		t.Fatalf("view %+v", v)
	}
	refuse(t, g, `{"write":0}`)
	act(t, g, `{"enter":[6,6,6,2,3]}`)
	if !think(g) {
		t.Fatal("no step")
	}
	if !g.Now.Ask || len(kept(g.Now)) == 0 {
		t.Fatalf("the tablet should keep dice: %+v", g.Now)
	}
	if !strings.Contains(g.Now.Text, "keeps 6 6 6") {
		t.Fatalf("text %q", g.Now.Text)
	}
	v = g.View().(view)
	if !v.Enter || len(v.Fixed) != 3 || !strings.Contains(v.Prompt, "Roll 2 dice") {
		t.Fatalf("view %+v", v)
	}
	refuse(t, g, `{"enter":[5,6,6,6,6]}`) // the kept dice first
	act(t, g, `{"enter":[6,6,6,6,6]}`)
	think(g)
	if g.Now.Turn != 0 || g.Now.Sheet[1][YachtRow] != 50 {
		t.Fatalf("five sixes belong in Yacht: %+v", g.Now.Sheet[1])
	}
	act(t, g, `{"undo":true}`)
	if g.Now.Turn != 1 || !g.Now.Ask || len(kept(g.Now)) != 3 {
		t.Fatalf("undo goes back to the entry for the tablet: %+v", g.Now)
	}
}

func TestDecide(t *testing.T) {
	g := newG(t, `{"players":[{"side":"near","colour":0,"tablet":true,"level":3}],"dice":"tablet"}`)
	c := g.Now
	c.Rolls = 1
	c.Roll = [Dice]int{2, 3, 4, 5, 1}
	if _, row := decide(context.Background(), c, 3, true, kit.Rand(1, 1)); row != Little {
		t.Fatalf("a little straight at the start is written, got %d", row)
	}
	c.Roll = [Dice]int{6, 6, 6, 6, 2}
	keep, row := decide(context.Background(), c, 3, true, kit.Rand(1, 1))
	if row >= 0 || keep != [Dice]bool{true, true, true, true, false} {
		t.Fatalf("four sixes: keep them and roll for the yacht, got %v %d", keep, row)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, row := decide(ctx, c, 3, true, kit.Rand(1, 1)); row < -1 {
		t.Fatal("a stopped thought still gives a move")
	}
}

// play runs a game to its end; people (if any) are played by level 1 choices through actions.
func play(t *testing.T, g *state) {
	t.Helper()
	for steps := 0; !g.over(g.Now); steps++ {
		if steps > 5000 {
			t.Fatal("no end")
		}
		c := g.Now
		if g.Players[c.Turn].Tablet {
			if g.Dice == table.DiceReal && c.Ask {
				d := kept(c)
				for len(d) < Dice {
					d = append(d, table.Roll(g.rnd))
				}
				b, _ := json.Marshal(map[string]any{"enter": d})
				act(t, g, string(b))
				continue
			}
			if !think(g) {
				t.Fatal("the tablet does nothing")
			}
			continue
		}
		if c.Rolls == 0 {
			if g.Dice == table.DiceReal {
				d := []int{table.Roll(g.rnd), table.Roll(g.rnd), table.Roll(g.rnd), table.Roll(g.rnd), table.Roll(g.rnd)}
				b, _ := json.Marshal(map[string]any{"enter": d})
				act(t, g, string(b))
			} else {
				act(t, g, `{"roll":true}`)
			}
			continue
		}
		for r := 0; r < Rows; r++ {
			if c.Sheet[c.Turn][r] == Open {
				b, _ := json.Marshal(map[string]any{"write": r})
				act(t, g, string(b))
				break
			}
		}
		if steps%7 == 0 {
			// Save and load on the way.
			data, _ := g.Save()
			h, err := load(data)
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			g.Now, g.Undo = h.(*state).Now, h.(*state).Undo
		}
	}
	v := g.View().(view)
	if !v.Over || len(v.Rank) != len(g.Players) || v.Players[v.Rank[0]].Place != 1 {
		t.Fatalf("end view %+v", v)
	}
	// The end line names the winner's whole total, bonus included, as the sheet shows it.
	if want := fmt.Sprintf(" wins with %d.", v.Players[v.Rank[0]].Total); !strings.HasSuffix(v.Text, want) {
		t.Fatalf("end text %q, want suffix %q", v.Text, want)
	}
	refuse(t, g, `{"roll":true}`)
}

func TestWholeGames(t *testing.T) {
	for _, dice := range []string{"real", "tablet"} {
		for n := 1; n <= 6; n++ {
			ps := table.Defaults(n)
			for i := range ps {
				if i > 0 || n == 1 {
					ps[i].Tablet, ps[i].Level = true, 1+i%3
				}
			}
			b, _ := json.Marshal(map[string]any{"players": ps, "dice": dice})
			g := newG(t, string(b))
			play(t, g)
		}
	}
	// Six people.
	b, _ := json.Marshal(map[string]any{"players": table.Defaults(6)})
	play(t, newG(t, string(b)))
}

// TestLevels: alone, with the same dice luck per game, level 3 scores more than level 2, and level 2 more
// than level 1, on average.
func TestLevels(t *testing.T) {
	const games = 60
	mean := map[int]float64{}
	for lv := 1; lv <= 3; lv++ {
		sum := 0
		for k := 0; k < games; k++ {
			b, _ := json.Marshal(map[string]any{"players": []table.Player{{Side: "near", Colour: 0, Tablet: true, Level: lv}}, "dice": "tablet"})
			gg, err := newGame(json.RawMessage(b), kit.Rand(uint64(k), 9))
			if err != nil {
				t.Fatal(err)
			}
			g := gg.(*state)
			for !g.over(g.Now) {
				think(g)
			}
			_, _, tot := g.totals(g.Now, 0)
			sum += tot
		}
		mean[lv] = float64(sum) / games
	}
	t.Logf("mean totals over %d games: level 1 %.1f, level 2 %.1f, level 3 %.1f", games, mean[1], mean[2], mean[3])
	if !(mean[3] > mean[2] && mean[2] > mean[1]) {
		t.Fatalf("levels out of order: %v", mean)
	}
	// Head to head: level 3 against level 1.
	wins := 0
	for k := 0; k < games; k++ {
		ps := []table.Player{{Side: "near", Colour: 0, Tablet: true, Level: 3}, {Side: "far", Colour: 1, Tablet: true, Level: 1}}
		if k%2 == 1 {
			ps[0].Level, ps[1].Level = 1, 3
		}
		b, _ := json.Marshal(map[string]any{"players": ps, "dice": "tablet"})
		gg, _ := newGame(json.RawMessage(b), kit.Rand(uint64(k), 11))
		g := gg.(*state)
		for !g.over(g.Now) {
			think(g)
		}
		_, _, a := g.totals(g.Now, 0)
		_, _, c := g.totals(g.Now, 1)
		if (k%2 == 0 && a > c) || (k%2 == 1 && c > a) {
			wins++
		}
	}
	t.Logf("level 3 beat level 1 in %d of %d games", wins, games)
	if wins < games*7/10 {
		t.Fatalf("level 3 won only %d of %d", wins, games)
	}
}

func TestHostileSaves(t *testing.T) {
	g := newG(t, `{"players":[{"side":"near","colour":0,"tablet":false,"level":0},{"side":"far","colour":1,"tablet":true,"level":2}]}`)
	act(t, g, `{"enter":[1,2,3,4,5]}`)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("good save: %v", err)
	}
	bad := map[string][2]string{
		"score too high":  {`"sheet":[[-1,`, `"sheet":[[99,`},
		"die of 7":        {`"roll":[1,2,3,4,5]`, `"roll":[1,2,3,4,7]`},
		"too many rolls":  {`"rolls":3`, `"rolls":4`},
		"turn out":        {`"turn":0`, `"turn":5`},
		"unknown field":   {`"bonus":true`, `"bonus":true,"x":1`},
		"bad dice mode":   {`"dice":"real"`, `"dice":"magic"`},
		"person waits":    {`"ask":false`, `"ask":true`},
		"bad level":       {`"level":2`, `"level":7`},
		"one side, three": {`"side":"far"`, `"side":"near"`},
	}
	for name, r := range bad {
		s := strings.Replace(string(good), r[0], r[1], 1)
		if s == string(good) {
			t.Errorf("%s: pattern not found", name)
			continue
		}
		if _, err := load([]byte(s)); err == nil && name != "one side, three" {
			t.Errorf("%s: loaded", name)
		}
	}
	if _, err := load([]byte(`{"players":[],"dice":"real","bonus":true,"now":{},"undo":[]}`)); err == nil {
		t.Error("no players loaded")
	}
}
