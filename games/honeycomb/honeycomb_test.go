package honeycomb

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func newState(t *testing.T, opts string) *state {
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
	if err := g.Act(json.RawMessage(a)); err == nil {
		t.Fatalf("%s was taken", a)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s changed the game", a)
	}
}

func play(i int) string { return `{"play":` + strconv.Itoa(i) + `}` }

// cell at column c and row r.
func cell(g *state, c, r int) int { return r*g.Size + c }

func TestStartAndIllegal(t *testing.T) {
	for _, n := range []int{7, 9, 11} {
		g := newState(t, `{"mode":"two","size":`+strconv.Itoa(n)+`}`)
		v := g.View().(view)
		if len(v.Cells) != n*n || v.Turn != 1 || v.CanSwap || v.Last != -1 || v.Hint != noHint || v.Over {
			t.Fatalf("size %d: %+v", n, v)
		}
	}
	for _, o := range []string{`{"size":8}`, `{"size":13}`, `{"mode":"x"}`, `{"level":0}`, `{"level":5}`,
		`{"human":0}`, `{"extra":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new took %s", o)
		}
	}
	g := newState(t, `{"mode":"two","size":7}`)
	refuse(t, g, `{"swap":true}`) // nothing to swap yet
	refuse(t, g, play(-1))
	refuse(t, g, play(49))
	refuse(t, g, `{"play":"3"}`)
	refuse(t, g, `{"play":3,"swap":true}`)
	refuse(t, g, `{"place":3}`)
	refuse(t, g, `{}`)
	act(t, g, play(24))
	refuse(t, g, play(24)) // taken
	act(t, g, play(25))
	refuse(t, g, `{"swap":true}`) // only right after the first stone
	if v := g.View().(view); v.Cells[24] != 1 || v.Cells[25] != 2 || v.Turn != 1 || v.Last != 25 {
		t.Fatalf("%+v", v)
	}
}

func TestSwap(t *testing.T) {
	g := newState(t, `{"mode":"two","size":7}`)
	act(t, g, play(cell(g, 1, 4)))
	if v := g.View().(view); !v.CanSwap || !strings.Contains(v.Status, "swap") {
		t.Fatalf("%+v", v)
	}
	act(t, g, `{"swap":true}`)
	v := g.View().(view)
	// The stone at column 1, row 4 is now the second player's, at column 4, row 1; the first player moves.
	if v.Cells[cell(g, 1, 4)] != 0 || v.Cells[cell(g, 4, 1)] != 2 || v.Turn != 1 || !v.Swapped || v.CanSwap ||
		v.Last != cell(g, 4, 1) {
		t.Fatalf("after the swap: %+v", v)
	}
	refuse(t, g, `{"swap":true}`)
	act(t, g, `{"undo":true}`)
	if v = g.View().(view); v.Cells[cell(g, 1, 4)] != 1 || !v.CanSwap {
		t.Fatalf("undo of the swap: %+v", v)
	}
}

// The winning chain: the first player joins top and bottom down one column, the second left and right along a
// row; the six-sided neighbours (also up and to the right) count, the other slant does not.
func TestWinAndPath(t *testing.T) {
	g := newState(t, `{"mode":"two","size":7}`)
	// Side 1 goes down and to the left: (3,1) and (2,2) touch, a step of (-1, +1).
	ones := []int{cell(g, 3, 0), cell(g, 3, 1), cell(g, 2, 2), cell(g, 2, 3), cell(g, 1, 4), cell(g, 1, 5), cell(g, 0, 6)}
	twos := []int{cell(g, 6, 0), cell(g, 6, 1), cell(g, 6, 2), cell(g, 6, 3), cell(g, 6, 4), cell(g, 6, 5)}
	for k := 0; k < 6; k++ {
		act(t, g, play(ones[k]))
		act(t, g, play(twos[k]))
	}
	if g.View().(view).Over {
		t.Fatal("over too soon")
	}
	act(t, g, play(ones[6]))
	v := g.View().(view)
	if !v.Over || v.Winner != 1 || len(v.Path) != 7 || v.Status != "{1} wins: the chain connects top and bottom." {
		t.Fatalf("end: %+v", v)
	}
	for _, i := range ones {
		if !slices.Contains(v.Path, i) {
			t.Fatalf("path %v lacks %d", v.Path, i)
		}
	}
	refuse(t, g, play(cell(g, 0, 0)))
	refuse(t, g, `{"hint":true}`)
	// The other slant does not join: (0,0) and (1,1) are not neighbours.
	h := newState(t, `{"mode":"two","size":7}`)
	for k := 0; k < 7; k++ {
		h.p.b[cell(h, k, k)] = 2
	}
	if h.p.joined(2, nil) {
		t.Fatal("a chain along the wrong slant joins")
	}
	// A staircase (0,0), (1,0), (1,1), (2,1), ... joins.
	for k := 0; k < 6; k++ {
		h.p.b[cell(h, k+1, k)] = 2
	}
	if !h.p.joined(2, nil) {
		t.Fatal("a staircase does not join left and right")
	}
}

// A full board always has exactly one winner.
func TestFullBoardOneWinner(t *testing.T) {
	rnd := kit.Rand(4, 4)
	for k := 0; k < 200; k++ {
		p := newPos(7)
		for i := range p.b {
			p.b[i] = int8(1 + rnd.IntN(2))
		}
		if p.joined(1, nil) == p.joined(2, nil) {
			t.Fatalf("board %d: both or neither join", k)
		}
	}
}

func runThink(g *state) {
	if job := g.Think(); job != nil {
		if apply := job(context.Background()); apply != nil {
			apply()
		}
	}
}

func TestTabletUndoHint(t *testing.T) {
	defer func(p time.Duration) { pause = p }(pause)
	pause = 0
	g := newState(t, `{"mode":"tablet","level":2,"human":2,"size":7}`)
	refuse(t, g, play(0))
	runThink(g)
	if len(g.Plies) != 1 || !g.humanToMove() {
		t.Fatalf("plies %v", g.Plies)
	}
	act(t, g, `{"swap":true}`)
	runThink(g)
	if len(g.Plies) != 3 || !g.humanToMove() {
		t.Fatalf("plies %v", g.Plies)
	}
	act(t, g, `{"undo":true}`)
	if len(g.Plies) != 1 {
		t.Fatalf("after undo %v", g.Plies)
	}
	// The tablet swaps a first stone in the middle.
	h := newState(t, `{"mode":"tablet","level":1,"human":1,"size":9}`)
	act(t, h, play(cell(h, 4, 4)))
	runThink(h)
	if h.Plies[1] != swap {
		t.Fatalf("no swap of the middle stone: %v", h.Plies)
	}
	// The hint takes a win in one.
	k := newState(t, `{"mode":"two","size":7}`)
	for r := 0; r < 6; r++ {
		act(t, k, play(cell(k, 2, r)))
		act(t, k, play(cell(k, 5, r)))
	}
	act(t, k, `{"hint":true}`)
	if v := k.View().(view); v.Hint != cell(k, 2, 6) && v.Hint != cell(k, 1, 6) {
		t.Fatalf("hint %d", v.Hint)
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	g := newState(t, `{"mode":"two","size":9}`)
	act(t, g, play(40))
	act(t, g, `{"swap":true}`)
	act(t, g, play(3))
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	if hs := h.(*state); !slices.Equal(hs.p.b, g.p.b) || hs.p.turn != g.p.turn || len(hs.Plies) != 3 {
		t.Fatalf("load: %+v", hs)
	}
	long := `[` + strings.Repeat(`0,`, 50) + `0]`
	for k, b := range []string{
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[-1]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[0,1,-1]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[0,0]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[49]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[-2]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[1.5]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":` + long + `}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":null}`,
		`{"mode":"two","level":2,"human":1,"size":8,"plies":[]}`,
		`{"mode":"two","level":2,"human":1,"size":-7,"plies":[]}`,
		`{"mode":"x","level":2,"human":1,"size":7,"plies":[]}`,
		`{"mode":"tablet","level":5,"human":1,"size":7,"plies":[]}`,
		`{"mode":"tablet","level":2,"human":3,"size":7,"plies":[]}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[],"extra":1}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[]} x`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[]`,
		`"` + strings.Repeat("x", 1<<16) + `"`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
	// A stone after the end.
	plies := []string{}
	for r := 0; r < 7; r++ {
		plies = append(plies, strconv.Itoa(r*7), strconv.Itoa(r*7+6))
	}
	end := `{"mode":"two","level":2,"human":1,"size":7,"plies":[` + strings.Join(plies[:13], ",") + `]}`
	if e, err := load([]byte(end)); err != nil || !e.(*state).over() {
		t.Fatalf("a won game: %v", err)
	}
	if _, err := load([]byte(`{"mode":"two","level":2,"human":1,"size":7,"plies":[` + strings.Join(plies, ",") + `]}`)); err == nil {
		t.Fatal("a stone after the end loaded")
	}
}

// randomPos places n random stones (the first may be swapped).
func randomPos(size, n int, seed uint64) pos {
	p := newPos(size)
	rnd := kit.Rand(seed, 5)
	for k := 0; k < n; k++ {
		if p.canSwap() && rnd.IntN(2) == 0 {
			p.doSwap()
			continue
		}
		for {
			i := rnd.IntN(len(p.b))
			if p.b[i] == 0 {
				p.place(i)
				break
			}
		}
		if p.joined(1, nil) || p.joined(2, nil) {
			break
		}
	}
	return p
}

// The tablet never makes an illegal move at any level, and stays under its count of playouts.
func TestTabletLegalAndCapped(t *testing.T) {
	for k := 0; k < 300; k++ {
		size := []int{7, 9, 11}[k%3]
		p := randomPos(size, k%(size*size/2), uint64(k))
		if p.joined(1, nil) || p.joined(2, nil) {
			continue
		}
		lv := k % (levels + 1)
		m, n := bestMove(context.Background(), p.clone(), lv, kit.Rand(uint64(k), 1))
		ok := (m == swap && p.canSwap()) || (m >= 0 && m < len(p.b) && p.b[m] == 0)
		if !ok {
			t.Fatalf("position %d level %d: illegal %d", k, lv, m)
		}
		if n > Playouts[lv] {
			t.Fatalf("position %d level %d: %d playouts, cap %d", k, lv, n, Playouts[lv])
		}
	}
}

// randomPlayer: a random free cell; it never swaps.
func randomPlayer(p *pos, rnd interface{ IntN(int) int }) int {
	for {
		if i := rnd.IntN(len(p.b)); p.b[i] == 0 {
			return i
		}
	}
}

// The strength test of the brief: the top level beats a random player in at least 95 of 100 games on the small
// board, half of them as the first player.
func TestTopBeatsRandom(t *testing.T) {
	wins := 0
	for k := 0; k < 100; k++ {
		top := int8(k%2 + 1)
		g := newState(t, `{"mode":"two","size":7}`)
		rnd := kit.Rand(uint64(k), 11)
		for !g.over() {
			var m int
			if g.p.turn == top {
				m, _ = bestMove(context.Background(), g.p, levels, rnd)
			} else {
				m = randomPlayer(&g.p, rnd)
			}
			if err := g.play(m); err != nil {
				t.Fatal(err)
			}
		}
		if g.win == top {
			wins++
		}
	}
	t.Logf("level %d beat a random player in %d of 100 games on 7 x 7", levels, wins)
	if wins < 95 {
		t.Fatalf("level %d won only %d of 100", levels, wins)
	}
}

// The top level beats level 1 in most games on 9 x 9.
func TestTopBeatsLowest(t *testing.T) {
	wins, games := 0, 10
	for k := 0; k < games; k++ {
		top := int8(k%2 + 1)
		g := newState(t, `{"mode":"two","size":9}`)
		rnd := kit.Rand(uint64(k), 12)
		for !g.over() {
			lv := 1
			if g.p.turn == top {
				lv = levels
			}
			m, _ := bestMove(context.Background(), g.p, lv, rnd)
			g.play(m)
		}
		if g.win == top {
			wins++
		}
	}
	t.Logf("level %d beat level 1 in %d of %d games on 9 x 9", levels, wins, games)
	if wins < games*8/10 {
		t.Fatalf("level %d won only %d of %d", levels, wins, games)
	}
}

// TestSpeed shows the time of each level's move on this machine, on 11 x 11 with few stones (the most work).
func TestSpeed(t *testing.T) {
	for lv := 0; lv <= levels; lv++ {
		var worst time.Duration
		for k := 0; k < 4; k++ {
			p := randomPos(11, 2+2*k, uint64(k))
			start := time.Now()
			bestMove(context.Background(), p, lv, kit.Rand(1, 1))
			worst = max(worst, time.Since(start))
		}
		t.Logf("11x11, level %d (0 is the hint): %d playouts, slowest move %v", lv, Playouts[lv], worst.Round(time.Millisecond))
	}
}
