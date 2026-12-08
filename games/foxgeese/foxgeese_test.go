package foxgeese

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/points"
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

// pt is the point at column c and row r (row 0 at the top).
func pt(c, r int) int { return bd.Index(c, r) }

func move(f, t int) string { return `{"move":[` + strconv.Itoa(f) + `,` + strconv.Itoa(t) + `]}` }

// custom: a game of two with only the given geese and the fox, the given side to move.
func custom(t *testing.T, fx [2]int, gs [][2]int, turn int8) *state {
	g := newState(t, `{"mode":"two"}`)
	g.p.b = [33]int8{}
	for _, cr := range gs {
		g.p.b[pt(cr[0], cr[1])] = goose
	}
	g.p.fox = pt(fx[0], fx[1])
	g.p.b[g.p.fox] = fox
	g.p.geese, g.p.turn = len(gs), turn
	g.seen = map[pos]int{g.p: 1}
	return g
}

func TestStart(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	v := g.View().(view)
	if len(v.Cells) != 33 || v.Geese != geese || v.Turn != goose || v.Cells[pt(3, 3)] != fox || v.Need != minGeese {
		t.Fatalf("start: %+v", v)
	}
	n := 0
	for q, c := range v.Cells {
		if c == goose {
			if _, r := bd.At(q); r < 4 {
				t.Errorf("a goose at row %d", r)
			}
			n++
		}
	}
	// The six geese of the front row whose point ahead is free step forward; nothing else moves.
	if n != 13 || len(v.Moves) != 6 {
		t.Fatalf("%d geese, moves %v", n, v.Moves)
	}
	for _, o := range []string{`{"mode":"x"}`, `{"level":0}`, `{"level":5}`, `{"human":3}`, `{"extra":1}`,
		`{"size":6}`, `{"human":"1"}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new took %s", o)
		}
	}
}

func TestIllegal(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	refuse(t, g, move(pt(3, 3), pt(3, 2))) // the fox, on the geese's turn
	refuse(t, g, move(pt(3, 2), pt(3, 1))) // an empty point
	refuse(t, g, move(pt(2, 4), pt(1, 3))) // a slant: geese step forward or sideways only
	refuse(t, g, move(pt(2, 4), pt(2, 5))) // onto a goose (and back)
	refuse(t, g, move(pt(2, 4), pt(2, 2))) // two points
	refuse(t, g, move(pt(3, 4), pt(3, 3))) // onto the fox
	refuse(t, g, move(0, 99))
	refuse(t, g, move(-1, 0))
	refuse(t, g, `{"move":[1]}`)
	refuse(t, g, `{"move":[1,2,3]}`)
	refuse(t, g, `{"stop":true}`) // no jump to stop
	refuse(t, g, `{"fly":1}`)
	refuse(t, g, `{}`)
	act(t, g, move(pt(2, 4), pt(2, 3)))
	refuse(t, g, move(pt(1, 4), pt(1, 3))) // the fox's turn now
	refuse(t, g, move(pt(3, 3), pt(3, 1))) // two points, no goose between
	refuse(t, g, move(pt(3, 3), pt(3, 5))) // over a goose onto a goose
	// A goose in the open may not step back.
	h := custom(t, [2]int{3, 0}, [][2]int{{3, 3}, {2, 2}, {3, 2}, {4, 2}, {2, 3}, {4, 3}}, goose)
	refuse(t, h, move(pt(3, 3), pt(3, 4)))
	act(t, h, move(pt(2, 3), pt(1, 3))) // sideways
}

func TestJumpsAndStop(t *testing.T) {
	// The fox at (3,4) below two geese in the middle line, (3,3) and (3,1): two jumps up to (3,0).
	g := custom(t, [2]int{3, 4}, [][2]int{{3, 3}, {3, 1}, {2, 0}, {4, 6}, {2, 6}, {0, 2}, {6, 2}, {0, 4}, {6, 4}}, fox)
	act(t, g, move(pt(3, 4), pt(3, 2)))
	v := g.View().(view)
	if !v.Chain || v.Turn != fox || v.Geese != 8 || v.Cells[pt(3, 3)] != 0 || len(v.Moves) != 1 ||
		v.Moves[0] != [2]int{pt(3, 2), pt(3, 0)} || !strings.Contains(v.Status, "jump again") {
		t.Fatalf("after one jump: %+v", v)
	}
	refuse(t, g, move(pt(3, 2), pt(2, 2))) // no step in the middle of a row of jumps
	act(t, g, move(pt(3, 2), pt(3, 0)))
	v = g.View().(view)
	// No goose to jump from (3,0): the turn passes by itself.
	if v.Chain || v.Turn != goose || v.Geese != 7 || len(v.Took) != 2 || len(v.Last) != 3 || v.Last[2] != pt(3, 0) {
		t.Fatalf("after two jumps: %+v", v)
	}
	// Stop: the fox may end its row early.
	g = custom(t, [2]int{3, 4}, [][2]int{{3, 3}, {3, 1}, {2, 0}, {4, 6}, {2, 6}, {0, 2}, {6, 2}, {0, 4}, {6, 4}}, fox)
	act(t, g, move(pt(3, 4), pt(3, 2)))
	act(t, g, `{"stop":true}`)
	if v = g.View().(view); v.Chain || v.Turn != goose || v.Geese != 8 {
		t.Fatalf("after stop: %+v", v)
	}
	refuse(t, g, `{"stop":true}`)
}

func TestGeeseWin(t *testing.T) {
	// The fox at the top (3,0), an odd point without slants: geese beside it, and (3,2) behind (3,1) so the fox
	// cannot jump. A goose steps sideways into (3,1) and shuts it in.
	g := custom(t, [2]int{3, 0}, [][2]int{{2, 0}, {4, 0}, {2, 1}, {3, 2}, {2, 2}, {4, 2}, {0, 4}}, goose)
	act(t, g, move(pt(2, 1), pt(3, 1)))
	v := g.View().(view)
	if !v.Over || v.Winner != goose || v.Status != "The geese win. The fox is shut in." || len(v.Moves) != 0 {
		t.Fatalf("end: %+v", v)
	}
	refuse(t, g, move(pt(0, 4), pt(0, 3)))
}

func TestFoxWins(t *testing.T) {
	// Too few geese: the sixth from the end is taken.
	g := custom(t, [2]int{3, 4}, [][2]int{{3, 3}, {3, 1}, {0, 2}, {6, 2}, {0, 4}, {6, 4}}, fox)
	act(t, g, move(pt(3, 4), pt(3, 2)))
	v := g.View().(view)
	if !v.Over || v.Winner != fox || v.Chain || v.Status != "The fox wins. Too few geese are left." {
		t.Fatalf("too few: %+v", v)
	}
	// The geese cannot move: all are at the top and blocked.
	g = custom(t, [2]int{3, 6}, [][2]int{{2, 0}, {3, 0}, {4, 0}, {2, 1}, {3, 1}, {4, 1}, {3, 2}}, fox)
	act(t, g, move(pt(3, 6), pt(3, 5)))
	g2 := custom(t, [2]int{3, 6}, [][2]int{{2, 0}, {3, 0}, {4, 0}, {2, 1}, {3, 1}, {4, 1}}, fox)
	act(t, g2, move(pt(3, 6), pt(3, 5)))
	if v = g2.View().(view); !v.Over || v.Winner != fox || v.Status != "The fox wins. The geese cannot move." {
		t.Fatalf("stuck: %+v", v)
	}
	if v = g.View().(view); v.Over {
		t.Fatal("geese with a move left lost")
	}
}

func TestRepeatDraws(t *testing.T) {
	g := custom(t, [2]int{3, 0}, [][2]int{{0, 4}, {1, 4}, {2, 4}, {3, 4}, {4, 4}, {5, 4}, {2, 6}}, goose)
	for i := 0; i < 2; i++ {
		act(t, g, move(pt(2, 6), pt(3, 6)))
		act(t, g, move(pt(3, 0), pt(3, 1)))
		act(t, g, move(pt(3, 6), pt(2, 6)))
		act(t, g, move(pt(3, 1), pt(3, 0)))
	}
	v := g.View().(view)
	if !v.Over || !v.Draw || v.Winner != 0 || !strings.Contains(v.Status, "third time") {
		t.Fatalf("repeat: %+v", v)
	}
}

func runThink(g *state) {
	if job := g.Think(); job != nil {
		if apply := job(context.Background()); apply != nil {
			apply()
		}
	}
}

func TestUndoAndTablet(t *testing.T) {
	defer func(p time.Duration) { pause = p }(pause)
	pause = 0
	g := newState(t, `{"mode":"tablet","level":2,"human":2}`)
	refuse(t, g, move(pt(3, 3), pt(3, 2))) // the tablet's turn
	runThink(g)
	if len(g.Plies) != 1 || !g.humanToMove() {
		t.Fatalf("plies %v", g.Plies)
	}
	act(t, g, move(pt(3, 3), pt(3, 2)))
	runThink(g)
	act(t, g, `{"undo":true}`)
	if len(g.Plies) != 1 || !g.humanToMove() {
		t.Fatalf("after undo: %v", g.Plies)
	}
	act(t, g, `{"undo":true}`)
	if len(g.Plies) != 0 || g.Think() == nil {
		t.Fatalf("undo to the start: %v", g.Plies)
	}
	refuse(t, g, `{"undo":true}`)
	// Undo in the middle of a row of jumps goes back to the start of the turn.
	h := custom(t, [2]int{3, 4}, [][2]int{{3, 3}, {3, 1}, {2, 0}, {4, 6}, {2, 6}, {0, 2}, {6, 2}, {0, 4}, {6, 4}}, goose)
	act(t, h, move(pt(0, 4), pt(0, 3)))
	act(t, h, move(pt(3, 4), pt(3, 2)))
	act(t, h, `{"undo":true}`)
	if len(h.Plies) != 1 || h.p.chain >= 0 {
		t.Fatalf("undo in a row of jumps: %v", h.Plies)
	}
	// The tablet as fox plays its whole row of jumps.
	f := newState(t, `{"mode":"tablet","level":4,"human":1}`)
	f.p = custom(t, [2]int{3, 4}, [][2]int{{3, 3}, {3, 1}, {2, 0}, {4, 6}, {2, 6}, {0, 2}, {6, 2}, {0, 4}, {6, 4}}, fox).p
	runThink(f)
	if f.p.geese != 7 || f.p.turn != goose {
		t.Fatalf("the tablet took %d geese", 9-f.p.geese)
	}
}

func TestHint(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	act(t, g, `{"hint":true}`)
	v := g.View().(view)
	if len(v.Hint) != 2 {
		t.Fatalf("hint %v", v.Hint)
	}
	act(t, g, move(v.Hint[0], v.Hint[1]))
	if v = g.View().(view); len(v.Hint) != 0 {
		t.Fatal("the hint stays after a move")
	}
	// The hint for the geese shuts the fox in.
	g = custom(t, [2]int{3, 0}, [][2]int{{2, 0}, {4, 0}, {2, 1}, {3, 2}, {2, 2}, {4, 2}, {0, 4}}, goose)
	act(t, g, `{"hint":true}`)
	if v = g.View().(view); len(v.Hint) != 2 || v.Hint[1] != pt(3, 1) {
		t.Fatalf("hint %v", v.Hint)
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	defer func(p time.Duration) { pause = p }(pause)
	pause = 0
	g := newState(t, `{"mode":"tablet","level":3,"human":1}`)
	act(t, g, move(pt(2, 4), pt(2, 3)))
	runThink(g)
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	if hs := h.(*state); hs.p != g.p || len(hs.Plies) != 2 {
		t.Fatalf("load: %+v", hs)
	}
	long := `[` + strings.Repeat(`[21,14],[16,9],[14,21],[9,16],`, maxPlies/4+1) + `[21,14]]`
	for k, b := range []string{
		`{"mode":"two","level":2,"human":1,"plies":[[16,9]]}`,         // the fox first
		`{"mode":"two","level":2,"human":1,"plies":[[20,13],[16,6]]}`, // the fox two steps, no goose between
		`{"mode":"two","level":2,"human":1,"plies":[[27,20]]}`,        // back
		`{"mode":"two","level":2,"human":1,"plies":[[-1,-1]]}`,        // stop without a jump
		`{"mode":"two","level":2,"human":1,"plies":[[-1,5]]}`,
		`{"mode":"two","level":2,"human":1,"plies":[[20,99]]}`,
		`{"mode":"two","level":2,"human":1,"plies":[[20]]}`,
		`{"mode":"two","level":2,"human":1,"plies":[[20,13,6]]}`,
		`{"mode":"two","level":2,"human":1,"plies":` + long + `}`,
		`{"mode":"two","level":2,"human":1,"plies":null}`,
		`{"mode":"two","level":2,"human":1}`,
		`{"mode":"x","level":2,"human":1,"plies":[]}`,
		`{"mode":"tablet","level":5,"human":1,"plies":[]}`,
		`{"mode":"tablet","level":2,"human":0,"plies":[]}`,
		`{"mode":"two","level":2,"human":1,"plies":[],"extra":1}`,
		`{"mode":"two","level":2,"human":1,"plies":[]} x`,
		`{"mode":"two","level":2,"human":1,"plies":[]`,
		`"` + strings.Repeat("x", 1<<16) + `"`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
	// A move after the end.
	e := custom(t, [2]int{3, 0}, [][2]int{{2, 0}, {4, 0}, {2, 1}, {3, 2}, {2, 2}, {4, 2}, {0, 4}}, goose)
	e.play(points.Move{pt(2, 1), pt(3, 1)})
	if !e.over() || e.play(points.Move{pt(0, 4), pt(0, 3)}) == nil {
		t.Fatal("a move after the end")
	}
}

// randomPos plays n random turns from the start; when odd, the last fox jump stays open (a row of jumps).
func randomPos(n int, seed uint64) pos {
	p := newPos()
	rnd := kit.Rand(seed, 5)
	for i := 0; i < n && p.done() == 0; i++ {
		ms := p.moves()
		p.do(ms[rnd.IntN(len(ms))])
	}
	return p
}

// The tablet never makes an illegal move, at any level, in many random positions (also in the middle of a row of
// jumps); and it stays under its count.
func TestTabletLegalAndCapped(t *testing.T) {
	tried := 0
	for k := 0; k < 300; k++ {
		p := randomPos(k%60, uint64(k))
		if p.done() != 0 {
			continue
		}
		if k%3 == 0 && p.turn == fox { // open a row of jumps when there is one
			for _, s := range p.steps() {
				if _, n := bd.DirOf(s[0], s[1]); n == 2 {
					p.step(s[0], s[1])
					break
				}
			}
		}
		if p.done() != 0 {
			continue
		}
		lv := k % (levels + 1)
		m, nodes := search(context.Background(), p, lv, nil, kit.Rand(uint64(k), 1))
		legal := false
		for _, x := range p.moves() {
			legal = legal || x.eq(m)
		}
		if !legal {
			t.Fatalf("position %d level %d: illegal %+v", k, lv, m)
		}
		// Played ply by ply through the game's own checks.
		g := &state{Mode: "two", Level: 1, Human: 1}
		g.reset()
		g.p = p
		g.seen = map[pos]int{}
		g.turnN = []int{0}
		g.playTurn(m)
		if g.p.chain >= 0 && !g.over() {
			t.Fatalf("position %d: the turn %+v did not end", k, m)
		}
		if nodes > Nodes[lv] {
			t.Fatalf("position %d level %d: %d positions, cap %d", k, lv, nodes, Nodes[lv])
		}
		tried++
	}
	if tried < 200 {
		t.Fatalf("only %d positions", tried)
	}
}

// The top level against the lowest: as the fox it wins, as the geese it never loses.
func TestTopBeatsLowest(t *testing.T) {
	res := map[string]int{}
	for k := 0; k < 4; k++ {
		top := int8(k%2 + 1)
		g := &state{Mode: "two", Level: 1, Human: 1}
		g.reset()
		rnd := kit.Rand(uint64(k), 3)
		for !g.over() {
			lv := 1
			if g.p.turn == top {
				lv = levels
			}
			g.playTurn(bestMove(context.Background(), g.p, lv, g.seen, rnd))
		}
		key := "draw"
		switch {
		case g.win == top:
			key = "top"
		case g.win != 0:
			key = "lowest"
		}
		res[key]++
		if top == fox && key != "top" {
			t.Errorf("game %d: the top fox did not win (%s)", k, key)
		}
	}
	t.Logf("level %d against level 1: %v", levels, res)
	if res["lowest"] > 0 {
		t.Fatalf("level 1 beat level %d", levels)
	}
}

// TestSpeed shows the time of each level's turn on this machine.
func TestSpeed(t *testing.T) {
	for lv := 0; lv <= levels; lv++ {
		var worst time.Duration
		most := 0
		for k := 0; k < 12; k++ {
			p := randomPos(2+3*k, uint64(k))
			if p.done() != 0 {
				continue
			}
			start := time.Now()
			_, nodes := search(context.Background(), p, lv, nil, kit.Rand(1, 1))
			worst = max(worst, time.Since(start))
			most = max(most, nodes)
		}
		t.Logf("level %d (0 is the hint): at most %d positions (cap %d), slowest turn %v", lv, most, Nodes[lv],
			worst.Round(time.Millisecond))
	}
}
