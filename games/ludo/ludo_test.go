package ludo

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

func init() { table.Pause = 0 }

func start(t *testing.T, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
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
	before, _ := g.Save()
	if g.Act(json.RawMessage(a)) == nil {
		t.Fatalf("%s passed", a)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s changed the game", a)
	}
}

// think runs the tablet's turns until a person must act; it returns the number of steps.
func think(g *state) int {
	n := 0
	for {
		job := g.Think()
		if job == nil {
			return n
		}
		if apply := job(context.Background()); apply != nil {
			apply()
		}
		n++
		if n > 100000 {
			panic("endless")
		}
	}
}

func TestBoard(t *testing.T) {
	seen := map[int]bool{}
	for s := 0; s < 4; s++ {
		for _, c := range nearRing {
			seen[turnCell(c, s)] = true
		}
		if turnCell(nearRing[0], s) != nearRing[10*s] {
			t.Errorf("side %d: start %d, ring %d", s, turnCell(nearRing[0], s), nearRing[10*s])
		}
		for _, c := range append(nearHome, nearYard...) {
			if seen[turnCell(c, s)] {
				t.Errorf("side %d: a home or yard cell lies on the ring", s)
			}
		}
	}
	if len(seen) != Ring {
		t.Fatalf("ring of %d cells", len(seen))
	}
	for i := 1; i < Ring; i++ { // neighbours
		a, b := nearRing[i-1], nearRing[i]
		if d := abs(a%N-b%N) + abs(a/N-b/N); d != 1 {
			t.Fatalf("ring step %d is %d cells", i, d)
		}
	}
	// The near home row starts next to the last ring field.
	if l, h := nearRing[Ring-1], nearHome[0]; abs(l%N-h%N)+abs(l/N-h/N) != 1 {
		t.Fatal("the home row is not beside the last field")
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func TestYardAndTries(t *testing.T) {
	g := start(t, `{}`)
	refuse(t, g, `{"move":0}`)
	refuse(t, g, `{"roll":7}`)
	refuse(t, g, `{"roll":0}`) // real dice: a person taps a number
	act(t, g, `{"roll":3}`)
	if g.Now.Turn != 0 || g.Now.Tries != 1 {
		t.Fatalf("after a 3: turn %d, tries %d", g.Now.Turn, g.Now.Tries)
	}
	act(t, g, `{"roll":2}`)
	act(t, g, `{"roll":1}`)
	if g.Now.Turn != 1 || g.Now.Tries != 0 {
		t.Fatalf("after three tries: turn %d", g.Now.Turn)
	}
	act(t, g, `{"roll":6}`)
	v := g.View().(view)
	if v.Die != 6 || !v.Players[1].Pieces[0].Can || v.Players[1].Pieces[0].To != nearRing[10] {
		t.Fatalf("a six: %+v", v.Players[1].Pieces[0])
	}
	act(t, g, `{"move":2}`)
	if g.Now.Pos[1][2] != 0 || g.Now.Turn != 1 || g.Now.Die != 0 {
		t.Fatal("a six: the piece came not out, or no second roll")
	}
	// The start field must be cleared: with a 6 the next piece cannot come out on top of the own piece.
	act(t, g, `{"roll":6}`)
	if l := g.legal(g.Now); len(l) != 1 || l[0] != 2 {
		t.Fatalf("clear the start: legal %v", l)
	}
	act(t, g, `{"move":2}`)
	act(t, g, `{"roll":6}`)
	if l := g.legal(g.Now); len(l) != 3 {
		t.Fatalf("a six must bring a piece out: legal %v", l)
	}
	refuse(t, g, `{"move":2}`) // the piece on the ring may not move while a piece can leave the yard
	act(t, g, `{"move":0}`)
	act(t, g, `{"roll":4}`)
	if l := g.legal(g.Now); len(l) != 1 || l[0] != 0 {
		t.Fatalf("clear the start with a 4: legal %v", l)
	}
	act(t, g, `{"move":0}`)
	if g.Now.Turn != 2 {
		t.Fatal("no next player after a 4")
	}
}

func TestCaptureAndHome(t *testing.T) {
	g := start(t, `{"players":[{"side":"near","colour":0},{"side":"far","colour":1}]}`)
	g.Now.Pos[0] = [4]int{10, Yard, Yard, Yard}
	g.Now.Pos[1] = [4]int{Ring - 16, Yard, Yard, Yard} // field 4 for the far player is field 24 from near
	g.Now.Pos[1][0] = 33                               // far progress 33 = near field 13
	act(t, g, `{"roll":3}`)
	act(t, g, `{"move":0}`)
	if g.Now.Pos[1][0] != Yard || g.Now.Pos[0][0] != 13 {
		t.Fatalf("no capture: %v", g.Now.Pos)
	}
	// Exact count into the home row.
	g.Now.Turn = 0
	g.Now.Pos[0] = [4]int{Goal - 1, 38, Yard, Yard}
	g.Now.Pos[1] = [4]int{Yard, Yard, Yard, Yard}
	act(t, g, `{"roll":5}`)
	if l := g.legal(g.Now); len(l) != 1 || l[0] != 1 {
		t.Fatalf("legal with a 5: %v", l)
	}
	act(t, g, `{"move":1}`) // 38+5 = 43, the last field
	if g.Now.Pos[0][1] != Goal {
		t.Fatal("not at the goal")
	}
	g.Now.Turn = 0
	act(t, g, `{"roll":2}`) // 42 cannot move 2; the player is stuck: tries
	if g.Now.Tries != 1 {
		t.Fatalf("tries %d", g.Now.Tries)
	}
}

func TestOptions(t *testing.T) {
	g := start(t, `{"players":[{"side":"near","colour":0},{"side":"far","colour":1}],"noJump":true,"capture":true}`)
	g.Now.Pos[0] = [4]int{Ring, 41, Yard, Yard}
	g.Now.Pos[0] = [4]int{Ring, 42, 5, Yard}
	act(t, g, `{"roll":3}`)
	if l := g.legal(g.Now); contains(l, 0) || !contains(l, 2) {
		t.Fatalf("no jump in the home row: %v", l)
	}
	g.Now.Die = 0
	g.Now.Pos[1] = [4]int{Ring/2 + 9, Yard, Yard, Yard} // near field 9 + ... far progress 29 = near field 9
	g.Now.Pos[0] = [4]int{6, 1, Yard, Yard}
	act(t, g, `{"roll":3}`)
	if l := g.legal(g.Now); len(l) != 1 || l[0] != 0 {
		t.Fatalf("a capture is compulsory: legal %v", l)
	}
	g2 := start(t, `{"players":[{"side":"near","colour":0},{"side":"far","colour":1}]}`)
	g2.Now.Pos[0] = [4]int{Ring, 42, 5, Yard}
	act(t, g2, `{"roll":3}`)
	if l := g2.legal(g2.Now); !contains(l, 0) {
		t.Fatalf("jump in the home row: %v", l)
	}
}

func TestUndoAndTablet(t *testing.T) {
	g := start(t, `{"players":[{"side":"near","colour":0},{"side":"far","colour":1,"tablet":true,"level":3}]}`)
	refuse(t, g, `{"undo":true}`)
	act(t, g, `{"roll":6}`)
	act(t, g, `{"move":0}`)
	act(t, g, `{"roll":2}`)
	act(t, g, `{"move":0}`)
	if g.Now.Turn != 1 {
		t.Fatal("not the tablet's turn")
	}
	refuse(t, g, `{"move":0}`)
	act(t, g, `{"roll":6}`) // a person rolls for the tablet
	if think(g) != 1 || !containsArr(g.Now.Pos[1], 0) {
		t.Fatalf("the tablet did not bring its piece out: %v", g.Now.Pos)
	}
	if v := g.View().(view); len(v.Last) != 3 || v.Last[0] != 1 {
		t.Fatalf("last move %v", v.Last)
	}
	act(t, g, `{"undo":true}`) // takes back the tablet's move and the die entered for it
	if g.Now.Turn != 1 || g.Now.Die != 0 || g.Now.Pos[1][0] != Yard {
		t.Fatalf("undo: %+v", g.Now)
	}
	act(t, g, `{"undo":true}`)
	if g.Now.Turn != 0 || g.Now.Die != 2 {
		t.Fatalf("undo 2: %+v", g.Now)
	}
}

// play runs a whole game: tablets think, people roll real dice and take the first marked piece.
func play(t *testing.T, g *state, seed uint64) int {
	rnd := kit.Rand(seed, 5)
	for steps := 0; g.Now.Won < 0; steps++ {
		if steps > 20000 {
			t.Fatal("the game does not end")
		}
		if think(g) > 0 {
			continue
		}
		if g.Now.Die == 0 {
			if g.Dice == table.DiceTablet {
				act(t, g, `{"roll":0}`)
			} else {
				act(t, g, fmt.Sprintf(`{"roll":%d}`, table.Roll(rnd)))
			}
			continue
		}
		act(t, g, fmt.Sprintf(`{"move":%d}`, g.legal(g.Now)[0]))
	}
	v := g.View().(view)
	if !v.Over || len(v.Rank) != len(g.Players) || v.Rank[0] != g.Now.Won {
		t.Fatalf("end: %+v", v)
	}
	refuse(t, g, `{"roll":3}`)
	if _, err := load(must(g.Save())); err != nil {
		t.Fatal(err)
	}
	return g.Now.Won
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

func TestWholeGames(t *testing.T) {
	for n := 2; n <= 4; n++ {
		for _, dice := range []string{"real", "tablet"} {
			ps := table.Defaults(n)
			for i := range ps {
				ps[i].Tablet, ps[i].Level = true, i%3+1
			}
			ps[0].Tablet, ps[0].Level = n == 4 && dice == "real", 0
			if ps[0].Tablet {
				ps[0].Level = 2
			}
			opts, _ := json.Marshal(options{Players: ps, Dice: dice, Capture: n == 3, NoJump: n == 2})
			play(t, start(t, string(opts)), uint64(n))
		}
	}
}

func TestLevels(t *testing.T) {
	wins, games := 0, 200
	for i := 0; i < games; i++ {
		strong := i % 2
		ps := table.Defaults(2)
		for k := range ps {
			ps[k].Tablet, ps[k].Level = true, 1
		}
		ps[strong].Level = 3
		opts, _ := json.Marshal(options{Players: ps, Dice: "tablet"})
		g, _ := newGame(opts, kit.Rand(uint64(i), 9))
		if play(t, g.(*state), uint64(i)) == strong {
			wins++
		}
	}
	t.Logf("level 3 won %d of %d games against level 1", wins, games)
	if wins*100 < games*58 {
		t.Fatalf("level 3 won only %d of %d", wins, games)
	}
}

func TestHostileSaves(t *testing.T) {
	g := start(t, `{}`)
	act(t, g, `{"roll":6}`)
	good := string(must(g.Save()))
	if _, err := load([]byte(good)); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		``, `{`, `[]`, `{"players":[]}`, `{"x":1}`,
		replace(good, `"dice":"real"`, `"dice":"loaded"`),
		replace(good, `"turn":0`, `"turn":9`),
		replace(good, `"die":6`, `"die":7`),
		replace(good, `"die":6`, `"die":3`), // a die without a move
		replace(good, `"pos":[[-1,-1,-1,-1]`, `[[44,-1,-1,-1]`),
		replace(good, `"won":-1`, `"won":0`),
		replace(good, `"side":"left"`, `"side":"near"`),
		replace(good, `"colour":1`, `"colour":0`),
		replace(good, `"tablet":false,"level":0`, `"tablet":false,"level":2`),
		replace(good, `"last":[]`, `"last":[1,2]`),
	} {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("loaded: %s", s)
		}
	}
	// Two pieces on one field.
	g.Now.Pos[0] = [4]int{1, 1, Yard, Yard}
	if _, err := load(must(g.Save())); err == nil {
		t.Fatal("two pieces on one field loaded")
	}
}

func replace(s, a, b string) string {
	out := ""
	for i := 0; i+len(a) <= len(s); i++ {
		if s[i:i+len(a)] == a {
			return s[:i] + b + s[i+len(a):]
		}
	}
	return out + "changed nothing: " + a
}

func containsArr(a [4]int, x int) bool { return contains(a[:], x) }
