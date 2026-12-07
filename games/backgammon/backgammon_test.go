package backgammon

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"sort"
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

func seats(t0, t1 bool, l0, l1 int, dice string, begins int) string {
	b, _ := json.Marshal(map[string]any{"players": []table.Player{
		{Side: "near", Colour: 0, Tablet: t0, Level: l0}, {Side: "far", Colour: 1, Tablet: t1, Level: l1}},
		"dice": dice, "begins": begins})
	return string(b)
}

var people = seats(false, false, 0, 0, table.DiceReal, 0)

// at builds a position: mine and theirs map points (my numbering for both) to counts; the rest is off.
func at(mine, theirs map[int]int) Pos {
	var p Pos
	n, m := 0, 0
	for i, k := range mine {
		p.Me[i] = int8(k)
		n += k
	}
	for i, k := range theirs {
		if i == 25 {
			p.OpBar = int8(k)
		} else {
			p.Op[i] = int8(k)
		}
		m += k
	}
	p.Me[0] += int8(Checkers - n)
	p.OpOff = int8(Checkers - m)
	return p
}

func stepSet(ss []Step) string {
	var out []string
	for _, s := range ss {
		out = append(out, fmt.Sprintf("%d/%d:%d", s.From, s.To, s.Die))
	}
	sort.Strings(out)
	return strings.Join(out, " ")
}

func TestStart(t *testing.T) {
	p := Start()
	if p.Pips() != 167 || p.OpPips() != 167 {
		t.Fatalf("pips %d %d", p.Pips(), p.OpPips())
	}
	if p.Flip() != p || p.Flip().Flip() != p {
		t.Fatal("the start is not the same from both sides")
	}
	g := newG(t, people)
	for pl := 0; pl < 2; pl++ {
		n := 0
		for _, x := range g.Now.Board[pl] {
			n += x
		}
		if n != Checkers {
			t.Fatalf("player %d has %d checkers", pl, n)
		}
	}
	if g.Now.Turn != 0 || !strings.Contains(g.Now.Text, "begins") {
		t.Fatalf("begins: %+v", g.Now)
	}
	if g := newG(t, seats(false, false, 0, 0, table.DiceReal, 1)); g.Now.Turn != 1 {
		t.Fatal("the chosen player does not begin")
	}
	// Chance picks both players over some games.
	seen := map[int]bool{}
	for s := uint64(0); s < 20; s++ {
		g, _ := newGame(json.RawMessage(seats(false, false, 0, 0, table.DiceReal, -1)), kit.Rand(s, 1))
		seen[g.(*state).Now.Turn] = true
	}
	if len(seen) != 2 {
		t.Fatal("chance always picks the same player")
	}
}

func TestSteps(t *testing.T) {
	cases := []struct {
		name         string
		mine, theirs map[int]int
		left         []int8
		want         string
	}{
		{"the bar enters first", map[int]int{25: 1, 13: 14}, map[int]int{}, []int8{3, 5},
			"25/20:5 25/22:3"},
		{"a closed point blocks the entry", map[int]int{25: 1, 13: 14}, map[int]int{22: 2, 20: 2}, []int8{3, 5}, ""},
		{"two on the bar: one enters, the other die is lost", map[int]int{25: 2, 13: 13}, map[int]int{22: 2}, []int8{3, 5},
			"25/20:5"},
		{"a blot is hit, a point is closed", map[int]int{10: 1, 1: 14}, map[int]int{7: 1, 6: 2}, []int8{3, 4},
			"10/7:3"}, // 10/6 is closed; after 10/7 the 4 goes 7/3
		{"both dice when possible: the 6 first is the only way", map[int]int{8: 1, 1: 14}, map[int]int{6: 2, 5: 2, 7: 2}, []int8{1, 6},
			"8/2:6"}, // the 1 first lands on 7 (closed); the 6 first, then 2/1
		{"only one die fits: the higher one", map[int]int{13: 1, 1: 14}, map[int]int{4: 2}, []int8{3, 6},
			"13/7:6"},
		{"bear off exactly", map[int]int{6: 2, 3: 1}, map[int]int{20: 2}, []int8{6, 3},
			"3/0:3 6/0:6 6/3:3"},
		{"no bearing off with a checker outside", map[int]int{8: 1, 3: 1}, map[int]int{20: 2}, []int8{6, 5},
			"8/2:6 8/3:5"},
		{"a higher die bears off from the highest point", map[int]int{4: 1, 2: 1}, map[int]int{20: 2}, []int8{6, 5},
			"4/0:5 4/0:6"},
		{"a double plays four times", map[int]int{24: 2}, map[int]int{}, []int8{2, 2, 2, 2},
			"24/22:2"},
	}
	for _, c := range cases {
		p := at(c.mine, c.theirs)
		got := stepSet(p.Steps(c.left))
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
		if ref := stepSet(refSteps(p, c.left)); ref != got {
			t.Errorf("%s: the reference says %q", c.name, ref)
		}
	}
	// The higher die when the two cannot both be played, whichever comes first.
	p := at(map[int]int{13: 1, 1: 14}, map[int]int{4: 2})
	if s := p.Steps([]int8{6, 3}); len(s) != 1 || s[0].Die != 6 {
		t.Fatalf("higher die: %v", s)
	}
}

// refSteps is a plain reference: all sequences of single legal moves in every dice order; keep the longest;
// with one die of two different, the higher one if any sequence uses it. The legal steps are the first steps.
func refSteps(p Pos, left []int8) []Step {
	var orders [][]int8
	if len(left) == 2 && left[0] != left[1] {
		orders = [][]int8{{left[0], left[1]}, {left[1], left[0]}}
	} else {
		orders = [][]int8{left}
	}
	type seq []Step
	var all []seq
	var walk func(q Pos, rest []int8, s seq)
	walk = func(q Pos, rest []int8, s seq) {
		all = append(all, s)
		if len(rest) == 0 {
			return
		}
		for from := int8(1); from <= 25; from++ {
			if to, ok := q.Can(from, rest[0]); ok {
				r := q
				r.Apply(Step{from, to, rest[0]})
				walk(r, rest[1:], append(append(seq(nil), s...), Step{from, to, rest[0]}))
			}
		}
	}
	for _, o := range orders {
		walk(p, o, nil)
	}
	long := 0
	for _, s := range all {
		long = max(long, len(s))
	}
	if long == 0 {
		return nil
	}
	var keep []seq
	for _, s := range all {
		if len(s) == long {
			keep = append(keep, s)
		}
	}
	if long == 1 && len(orders) == 2 {
		hi := max(left[0], left[1])
		var h []seq
		for _, s := range keep {
			if s[0].Die == hi {
				h = append(h, s)
			}
		}
		if len(h) > 0 {
			keep = h
		}
	}
	set := map[Step]bool{}
	var out []Step
	for _, s := range keep {
		if !set[s[0]] {
			set[s[0]] = true
			out = append(out, s[0])
		}
	}
	return out
}

// randomPositions plays random games and gives the positions met with their dice.
func randomPositions(n int) []struct {
	p    Pos
	left []int8
} {
	rnd := kit.Rand(9, 9)
	var out []struct {
		p    Pos
		left []int8
	}
	for len(out) < n {
		p := Start()
		for turn := 0; turn < 300 && !p.Won() && len(out) < n; turn++ {
			left := Turn(int8(rnd.IntN(6)+1), int8(rnd.IntN(6)+1))
			for {
				out = append(out, struct {
					p    Pos
					left []int8
				}{p, left})
				ss := p.Steps(left)
				if len(ss) == 0 {
					break
				}
				s := ss[rnd.IntN(len(ss))]
				p.Apply(s)
				left = without(left, s.Die)
			}
			if !p.Won() {
				p = p.Flip()
			}
		}
	}
	return out
}

func TestStepsAgainstReference(t *testing.T) {
	for i, c := range randomPositions(3000) {
		got, ref := stepSet(c.p.Steps(c.left)), stepSet(refSteps(c.p, c.left))
		if got != ref {
			t.Fatalf("position %d, dice %v: got %q, the reference %q", i, c.left, got, ref)
		}
		// Each full play uses the same number of dice, and starts with a legal step.
		plays := c.p.Plays(c.left)
		legal := map[Step]bool{}
		for _, s := range c.p.Steps(c.left) {
			legal[s] = true
		}
		for _, pl := range plays {
			if len(pl.Steps) != len(plays[0].Steps) || len(pl.Steps) > 0 && !legal[pl.Steps[0]] {
				t.Fatalf("position %d: a bad play %v", i, pl.Steps)
			}
		}
	}
}

func TestActs(t *testing.T) {
	g := newG(t, people)
	refuse(t, g, `{"move":[24,18]}`) // roll first
	refuse(t, g, `{"dice":[7,1]}`)   // a die shows 1 to 6
	refuse(t, g, `{"dice":[3]}`)     // two dice
	refuse(t, g, `{"roll":true}`)    // real dice: enter them
	act(t, g, `{"dice":[6,5]}`)      // the classic run
	refuse(t, g, `{"dice":[1,2]}`)   // already rolled
	refuse(t, g, `{"move":[24,17]}`) // no die of 7
	refuse(t, g, `{"move":[6,1]}`)   // the other player's 1 point (2 checkers there)
	v := g.View().(view)
	if len(v.Moves) == 0 || !v.CanUndo || v.Faces[0] != 6 || v.Used[0] {
		t.Fatalf("view after the roll: %+v", v)
	}
	act(t, g, `{"move":[24,18]}`)
	v = g.View().(view)
	if !v.Used[0] || v.Used[1] || len(v.Last) != 1 || v.Last[0] != [2]int{24, 18} {
		t.Fatalf("view after one step: %+v", v)
	}
	act(t, g, `{"move":[18,13]}`)
	if g.Now.Turn != 1 || len(g.Now.Dice) != 0 || g.Now.Board[0][13] != 6 || g.Now.Board[0][24] != 1 {
		t.Fatalf("after the run: %+v", g.Now)
	}
	// Player 1 sees the board from the other end: their 24 point is board point 1.
	act(t, g, `{"dice":[1,3]}`)
	refuse(t, g, `{"move":[24,23]}`) // player 0's checker sits there
	act(t, g, `{"move":[1,2]}`)      // player 1's 24 to 23
	v = g.View().(view)
	if v.Points[1].Who != 1 || v.Points[1].N != 1 {
		t.Fatalf("player 1's checker: %+v", v.Points[:3])
	}
	// Undo goes one step back, then to the roll, then into the other player's turn.
	act(t, g, `{"undo":true}`)
	if len(g.Now.Left) != 2 {
		t.Fatalf("undo one step: %+v", g.Now)
	}
	act(t, g, `{"undo":true}`)
	if len(g.Now.Dice) != 0 || g.Now.Turn != 1 {
		t.Fatalf("undo the roll: %+v", g.Now)
	}
	act(t, g, `{"undo":true}`)
	if g.Now.Turn != 0 || len(g.Now.Left) != 1 {
		t.Fatalf("undo into the last turn: %+v", g.Now)
	}
	// The tablet rolls: a person taps Roll; entered dice are refused.
	g = newG(t, seats(false, true, 0, 2, table.DiceTablet, 0))
	refuse(t, g, `{"dice":[3,1]}`)
	act(t, g, `{"roll":true}`)
	if g.Now.Moves != 1 || len(g.Now.Left) == 0 {
		t.Fatalf("the roll: %+v", g.Now)
	}
}

func TestNoMove(t *testing.T) {
	g := newG(t, people)
	// Player 0 on the bar; player 1 holds its points 2 to 6 (board points 23 to 19): only a 1 enters.
	c := &g.Now
	c.Board = [2][26]int{}
	c.Board[0][25], c.Board[0][6] = 1, 14
	for i := 2; i <= 6; i++ {
		c.Board[1][i] = 2
	}
	c.Board[1][0] = 5
	act(t, g, `{"dice":[6,6]}`)
	if c.Turn != 1 || !strings.Contains(c.Text, "no move") || c.LastBy != 0 || len(c.Last) != 0 {
		t.Fatalf("no move: %+v", *c)
	}
	act(t, g, `{"undo":true}`)
	if c.Turn != 0 {
		t.Fatal("undo after no move")
	}
	act(t, g, `{"dice":[6,5]}`)
	if c.Turn != 1 {
		t.Fatalf("6 and 5 cannot enter either: %+v", *c)
	}
	act(t, g, `{"undo":true}`)
	act(t, g, `{"dice":[1,6]}`)
	v := g.View().(view)
	if len(v.Moves) != 1 || v.Moves[0] != [2]int{25, 24} {
		t.Fatalf("only the entry: %+v", v.Moves)
	}
	refuse(t, g, `{"move":[6,0]}`)
	act(t, g, `{"move":[25,24]}`)
	act(t, g, `{"move":[24,18]}`)
	if c.Board[0][18] != 1 || c.Turn != 1 {
		t.Fatalf("entered: %+v", *c)
	}
}

func TestEnd(t *testing.T) {
	for _, c := range []struct {
		loser  map[int]int // the loser's own numbering
		result int
	}{
		{map[int]int{0: 1, 6: 14}, Single},
		{map[int]int{6: 15}, Gammon},
		{map[int]int{20: 1, 6: 14}, Backgame}, // in the winner's home board
		{map[int]int{25: 1, 6: 14}, Backgame}, // on the bar
	} {
		g := newG(t, people)
		n := &g.Now
		n.Board = [2][26]int{}
		n.Board[0][0], n.Board[0][2], n.Board[0][1] = 13, 1, 1
		for i, k := range c.loser {
			n.Board[1][i] = k
		}
		act(t, g, `{"dice":[2,1]}`)
		act(t, g, `{"move":[2,0]}`)
		if n.Won != -1 {
			t.Fatal("won too early")
		}
		act(t, g, `{"move":[1,0]}`)
		v := g.View().(view)
		if n.Won != 0 || n.Result != c.result || !v.Over || !strings.Contains(v.Text, "wins") {
			t.Fatalf("result %d, want %d: %+v", n.Result, c.result, *n)
		}
		refuse(t, g, `{"dice":[1,1]}`)
		refuse(t, g, `{"move":[3,1]}`)
		act(t, g, `{"undo":true}`)
		if n.Won != -1 || n.Result != 0 {
			t.Fatal("undo after the win")
		}
	}
}

func TestTablet(t *testing.T) {
	// Real dice: the person enters the tablet's dice; the tablet moves after that.
	g := newG(t, seats(false, true, 0, 3, table.DiceReal, 1))
	if think(g) {
		t.Fatal("the tablet acts before its dice")
	}
	v := g.View().(view)
	if !v.Roll || !strings.Contains(v.Prompt, "Roll for") {
		t.Fatalf("prompt: %+v", v)
	}
	act(t, g, `{"dice":[3,1]}`)
	refuse(t, g, `{"move":[1,4]}`) // a person cannot move for the tablet
	if !think(g) || g.Now.Turn != 0 || len(g.Now.Last) != 2 || g.Now.LastBy != 1 {
		t.Fatalf("the tablet's move: %+v", g.Now)
	}
	// 3 and 1 makes the tablet's 5 point: board point 20 holds two of its checkers.
	if g.Now.Board[1][5] != 2 {
		t.Fatalf("level 3 does not make the 5 point with 3 and 1: %+v", g.Now.Board[1])
	}
	// Undo takes back the tablet's move and its dice.
	act(t, g, `{"undo":true}`)
	if g.Now.Turn != 1 || len(g.Now.Dice) != 0 {
		t.Fatalf("undo: %+v", g.Now)
	}
	// A cancelled think changes nothing.
	act(t, g, `{"dice":[6,6]}`)
	job := g.Think()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if apply := job(ctx); apply != nil {
		t.Fatal("a cancelled think gives a move")
	}
	// A stale think is dropped.
	job = g.Think()
	apply := job(context.Background())
	act(t, g, `{"undo":true}`)
	before := g.Now.Moves
	apply()
	if g.Now.Moves != before {
		t.Fatal("a stale think was applied")
	}
}

// playOut plays a game to its end: people take random legal steps with random real dice, the tablet thinks.
func playOut(t *testing.T, g *state, rnd *rand.Rand) {
	t.Helper()
	for k := 0; k < 20000; k++ {
		v := g.View().(view)
		if v.Over {
			return
		}
		switch {
		case think(g):
		case v.Roll && g.Dice == table.DiceReal:
			act(t, g, fmt.Sprintf(`{"dice":[%d,%d]}`, rnd.IntN(6)+1, rnd.IntN(6)+1))
		case v.Roll:
			act(t, g, `{"roll":true}`)
		case len(v.Moves) > 0:
			m := v.Moves[rnd.IntN(len(v.Moves))]
			act(t, g, fmt.Sprintf(`{"move":[%d,%d]}`, m[0], m[1]))
		default:
			t.Fatalf("stuck: %+v", v)
		}
		if k%37 == 0 {
			if _, err := load(must(g.Save())); err != nil {
				t.Fatalf("the save does not load: %v", err)
			}
		}
	}
	t.Fatal("the game does not end")
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

func TestWholeGames(t *testing.T) {
	rnd := kit.Rand(1, 2)
	for i := 0; i < 20; i++ {
		g := newG(t, seats(false, false, 0, 0, []string{table.DiceReal, table.DiceTablet}[i%2], -1))
		playOut(t, g, rnd)
	}
	// One person against the tablet, and the tablet against itself at each level.
	for lv := 1; lv <= 3; lv++ {
		for _, dice := range []string{table.DiceReal, table.DiceTablet} {
			playOut(t, newG(t, seats(false, true, 0, lv, dice, -1)), rnd)
		}
		g := newG(t, seats(true, true, lv, lv, table.DiceTablet, -1))
		playOut(t, g, rnd)
		if !g.View().(view).Over {
			t.Fatal("all-tablet game did not end")
		}
	}
}

// match plays n games of level a against level b, seats and the first player alternating; it gives a's wins.
func match(t *testing.T, a, b, n int) int {
	wins := 0
	for i := 0; i < n; i++ {
		la, lb := a, b
		if i%2 == 1 {
			la, lb = b, a
		}
		g0, err := newGame(json.RawMessage(seats(true, true, la, lb, table.DiceTablet, i/2%2)), kit.Rand(uint64(i), 77))
		if err != nil {
			t.Fatal(err)
		}
		g := g0.(*state)
		for k := 0; k < 800 && g.Now.Won < 0; k++ { // about 400 turns: no endless hitting
			if !think(g) {
				t.Fatal("the tablet does not act")
			}
		}
		if g.Now.Won < 0 {
			t.Fatal("no end")
		}
		if g.Now.Won == i%2 {
			wins++
		}
	}
	return wins
}

func TestLevels(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	const n = 300
	for _, c := range [][2]int{{2, 1}, {3, 2}, {3, 1}} {
		w := match(t, c[0], c[1], n)
		t.Logf("level %d beats level %d in %d of %d games", c[0], c[1], w, n)
		if w*100 < n*55 {
			t.Errorf("level %d wins only %d of %d against level %d", c[0], w, n, c[1])
		}
	}
}

func TestHostileSaves(t *testing.T) {
	g := newG(t, people)
	act(t, g, `{"dice":[6,5]}`)
	act(t, g, `{"move":[24,18]}`)
	good := string(must(g.Save()))
	if _, err := load([]byte(good)); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	bad := []struct{ from, to string }{
		{`"turn":0`, `"turn":2`},
		{`"dice":[6,5]`, `"dice":[7,5]`},
		{`"dice":[6,5]`, `"dice":[6]`},
		{`"left":[5]`, `"left":[4]`},
		{`"left":[5]`, `"left":[5,5]`},
		{`"won":-1`, `"won":0`},
		{`"result":0`, `"result":2`},
		{`"begins":0`, `"begins":9`},
		{`"dice":"real"`, `"dice":"loaded"`},
		{`"level":0`, `"level":4`},
		{`"side":"far"`, `"side":"near"`},
		{`"done":[[24,18,6]]`, `"done":[[24,30,6]]`},
		{`"done":[[24,18,6]]`, `"done":[[18,24,6]]`},
		{`"hits":0`, `"hits":9`},
		{`"text":"`, `"text":"` + strings.Repeat("x", 300)},
		{`"now":{`, `"now":{"cheat":1,`},
	}
	for _, b := range bad {
		if !strings.Contains(good, b.from) {
			t.Fatalf("the save has no %s: %s", b.from, good)
		}
		if _, err := load([]byte(strings.Replace(good, b.from, b.to, 1))); err == nil {
			t.Errorf("accepted %s", b.to)
		}
	}
	// Board edits: a sixteenth checker, two players on one point, a win without the end.
	for _, edit := range []func(c *core){
		func(c *core) { c.Board[0][3]++ },
		func(c *core) { c.Board[0][3]++; c.Board[0][6]--; c.Board[1][22] = 1; c.Board[1][19]-- },
		func(c *core) { c.Board[0] = [26]int{}; c.Board[0][0] = 15 },
		func(c *core) { c.Board[0][1] = -1; c.Board[0][6]++ },
	} {
		h := newG(t, people)
		edit(&h.Now)
		if _, err := load(must(h.Save())); err == nil {
			t.Errorf("accepted the board %v", h.Now.Board)
		}
	}
	// A turn that cannot move but was not passed.
	h := newG(t, people)
	h.Now.Board = [2][26]int{}
	h.Now.Board[0][25], h.Now.Board[0][6] = 1, 14
	for i := 1; i <= 6; i++ {
		h.Now.Board[1][i] = 2
	}
	h.Now.Board[1][0] = 3
	h.Now.Dice, h.Now.Left = []int{3, 4}, []int{3, 4}
	if _, err := load(must(h.Save())); err == nil {
		t.Error("accepted a turn without a move")
	}
	if _, err := load([]byte(`{"players":[],"dice":"real","begins":-1,"now":{},"undo":[]}`)); err == nil {
		t.Error("accepted no players")
	}
}
