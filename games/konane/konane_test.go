package konane

import (
	"context"
	"encoding/json"
	"slices"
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
func pt(g *state, c, r int) int { return g.p.bd.Index(c, r) }

func jump(f, t int) string { return `{"jump":[` + strconv.Itoa(f) + `,` + strconv.Itoa(t) + `]}` }
func remove(q int) string  { return `{"remove":` + strconv.Itoa(q) + `}` }

func TestStart(t *testing.T) {
	for _, n := range []int{6, 8} {
		g := newState(t, `{"mode":"two","size":`+strconv.Itoa(n)+`}`)
		v := g.View().(view)
		if len(v.Cells) != n*n || v.Left != [2]int{n * n / 2, n * n / 2} || v.Phase != "remove" || v.Turn != 1 {
			t.Fatalf("size %d: %+v", n, v)
		}
		// Dark (side 1) may take off a corner stone or one of the two middle stones on the long diagonal.
		want := []int{pt(g, 0, 0), pt(g, n/2-1, n/2-1), pt(g, n/2, n/2), pt(g, n-1, n-1)}
		if len(v.Removes) != 4 {
			t.Fatalf("removes %v", v.Removes)
		}
		for i, q := range want {
			if v.Removes[i] != q || v.Cells[q] != 1 {
				t.Fatalf("removes %v, want %v", v.Removes, want)
			}
		}
		// Neighbours differ in colour.
		if v.Cells[pt(g, 0, 0)] == v.Cells[pt(g, 1, 0)] || v.Cells[pt(g, 0, 0)] == v.Cells[pt(g, 0, 1)] {
			t.Fatal("not a chequer pattern")
		}
	}
	for _, o := range []string{`{"size":7}`, `{"size":10}`, `{"mode":"x"}`, `{"level":0}`, `{"level":5}`,
		`{"human":3}`, `{"extra":1}`, `{"size":"6"}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("new took %s", o)
		}
	}
}

func TestOpeningAndIllegal(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	refuse(t, g, jump(pt(g, 0, 2), pt(g, 0, 0))) // no jump before the start is over
	refuse(t, g, remove(pt(g, 1, 0)))            // a light stone
	refuse(t, g, remove(pt(g, 2, 0)))            // dark, but not middle or corner
	refuse(t, g, remove(36))                     // off the board
	refuse(t, g, remove(-1))                     // off the board
	refuse(t, g, `{"remove":1,"jump":[0,2]}`)    // two at once: remove wins, 1 is light
	refuse(t, g, `{"fly":1}`)                    // unknown
	refuse(t, g, `{}`)                           // nothing
	act(t, g, remove(pt(g, 2, 2)))
	v := g.View().(view)
	if v.Turn != 2 || len(v.Removes) != 4 {
		t.Fatalf("after the first: %+v", v)
	}
	refuse(t, g, remove(pt(g, 4, 4))) // not beside the gap
	refuse(t, g, remove(pt(g, 1, 1))) // beside on the diagonal: not a line
	act(t, g, remove(pt(g, 2, 1)))
	v = g.View().(view)
	if v.Phase != "jump" || v.Turn != 1 || len(v.Jumps) == 0 {
		t.Fatalf("after the start: %+v", v)
	}
	refuse(t, g, remove(pt(g, 0, 0)))            // the start is over
	refuse(t, g, jump(pt(g, 3, 3), pt(g, 1, 1))) // diagonal
	refuse(t, g, jump(pt(g, 2, 0), pt(g, 2, 2))) // over the empty point (2,1)
	refuse(t, g, jump(pt(g, 0, 1), pt(g, 2, 1))) // a light stone: not dark's turn
	refuse(t, g, jump(pt(g, 2, 4), pt(g, 2, 1))) // three steps
	refuse(t, g, jump(pt(g, 0, 0), pt(g, 0, 2))) // onto a stone
	refuse(t, g, jump(99, pt(g, 2, 2)))          // off the board
	refuse(t, g, `{"jump":[1]}`)
	refuse(t, g, `{"jump":[0,2,4]}`)
	if v.Jumps[0] == v.Jumps[1] || len(v.Jumps) != 3 {
		t.Fatalf("jumps %v", v.Jumps)
	}
	act(t, g, jump(pt(g, 2, 4), pt(g, 2, 2)))
	v = g.View().(view)
	if v.Cells[pt(g, 2, 3)] != 0 || v.Cells[pt(g, 2, 2)] != 1 || v.Cells[pt(g, 2, 4)] != 0 || v.Turn != 2 ||
		len(v.Taken) != 1 || v.Taken[0] != pt(g, 2, 3) || v.Last[0] != pt(g, 2, 4) || v.Left != [2]int{17, 16} {
		t.Fatalf("after a jump: %+v", v)
	}
}

// A board with only the given stones, dark to move, the start over.
func custom(t *testing.T, stones map[[2]int]int8) *state {
	g := newState(t, `{"mode":"two"}`)
	for q := range g.p.b {
		g.p.b[q] = 0
	}
	for cr, s := range stones {
		g.p.b[pt(g, cr[0], cr[1])] = s
	}
	g.p.taken = 2
	return g
}

func TestSeveralJumpsInOneLineAndTheEnd(t *testing.T) {
	g := custom(t, map[[2]int]int8{{0, 0}: 1, {1, 0}: 2, {3, 0}: 2, {2, 1}: 2, {5, 5}: 2})
	v := g.View().(view)
	want := map[[2]int]bool{{pt(g, 0, 0), pt(g, 2, 0)}: true, {pt(g, 0, 0), pt(g, 4, 0)}: true}
	if len(v.Jumps) != 2 || !want[v.Jumps[0]] || !want[v.Jumps[1]] {
		t.Fatalf("jumps %v: a line may not turn a corner", v.Jumps)
	}
	act(t, g, jump(pt(g, 0, 0), pt(g, 4, 0)))
	v = g.View().(view)
	if v.Cells[pt(g, 1, 0)] != 0 || v.Cells[pt(g, 3, 0)] != 0 || v.Cells[pt(g, 4, 0)] != 1 || len(v.Taken) != 2 {
		t.Fatalf("double jump: %+v", v)
	}
	// Light has (2,1) and (5,5) left and no jump: dark wins.
	if !v.Over || v.Winner != 1 || v.Phase != "" || len(v.Jumps) != 0 || v.Status != "{1} wins: {2} has no jump left." {
		t.Fatalf("end: %+v", v)
	}
	refuse(t, g, jump(pt(g, 2, 1), pt(g, 2, 3)))
	if Def().New == nil {
		t.Fatal("no def")
	}
}

func TestStopAfterOneJump(t *testing.T) {
	g := custom(t, map[[2]int]int8{{0, 0}: 1, {1, 0}: 2, {3, 0}: 2, {2, 2}: 1})
	act(t, g, jump(pt(g, 0, 0), pt(g, 2, 0)))
	v := g.View().(view)
	// Light at (3,0) may now jump the dark stone at (2,0) to (1,0).
	if v.Over || v.Turn != 2 || len(v.Jumps) != 1 || v.Jumps[0] != [2]int{pt(g, 3, 0), pt(g, 1, 0)} {
		t.Fatalf("after one of two jumps: %+v", v)
	}
}

func TestUndoAndTablet(t *testing.T) {
	defer func(p time.Duration) { pause = p }(pause)
	pause = 0
	g := newState(t, `{"mode":"tablet","level":1,"human":2}`)
	if g.Think() == nil {
		t.Fatal("the tablet starts when the player is light")
	}
	refuse(t, g, remove(pt(g, 0, 0))) // the tablet's turn
	runThink(g)
	if len(g.Plies) != 1 || !g.humanToMove() {
		t.Fatalf("plies %v", g.Plies)
	}
	v := g.View().(view)
	act(t, g, remove(v.Removes[0]))
	runThink(g)
	if len(g.Plies) != 3 {
		t.Fatalf("plies %v", g.Plies)
	}
	act(t, g, `{"undo":true}`)
	if len(g.Plies) != 1 || !g.humanToMove() {
		t.Fatalf("after undo: %v", g.Plies)
	}
	act(t, g, `{"undo":true}`) // back to the start; the tablet moves again
	if len(g.Plies) != 0 || g.Think() == nil {
		t.Fatalf("after undo to the start: %v", g.Plies)
	}
	refuse(t, g, `{"undo":true}`)
	// A stale answer is dropped: the game moved on while the tablet thought.
	job := g.Think()
	apply := job(context.Background())
	g.Plies = append(g.Plies, points.Move{-1, 0})
	apply()
	if len(g.Plies) != 1 {
		t.Fatal("a stale answer was applied")
	}
}

func runThink(g *state) {
	if job := g.Think(); job != nil {
		if apply := job(context.Background()); apply != nil {
			apply()
		}
	}
}

func TestHint(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	act(t, g, `{"hint":true}`)
	v := g.View().(view)
	if len(v.Hint) != 2 || v.Hint[0] != -1 {
		t.Fatalf("hint %v", v.Hint)
	}
	act(t, g, remove(v.Hint[1]))
	if v = g.View().(view); len(v.Hint) != 0 {
		t.Fatal("the hint stays after a move")
	}
	// The hint takes the double jump: after a single jump light jumps back and dark has no move left.
	g = custom(t, map[[2]int]int8{{0, 0}: 1, {1, 0}: 2, {3, 0}: 2})
	act(t, g, `{"hint":true}`)
	if v = g.View().(view); len(v.Hint) != 2 {
		t.Fatalf("hint %v", v.Hint)
	}
	g.play(mv{v.Hint[0], v.Hint[1]})
	if !g.over() || g.winner() != 1 {
		t.Fatalf("the hint %v does not win", v.Hint)
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	defer func(p time.Duration) { pause = p }(pause)
	pause = 0
	g := newState(t, `{"mode":"tablet","level":3,"human":1,"size":8}`)
	act(t, g, remove(pt(g, 0, 0)))
	runThink(g)
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	if hs := h.(*state); !slices.Equal(hs.p.b, g.p.b) || hs.p.turn != g.p.turn || len(hs.Plies) != 2 {
		t.Fatalf("load: %+v", hs)
	}
	long := `[[-1,0],[-1,1]` + strings.Repeat(`,[2,0]`, maxPlies) + `]`
	for k, b := range []string{
		`{"mode":"two","level":2,"human":1,"size":6,"plies":[[-1,1]]}`,              // a light stone first
		`{"mode":"two","level":2,"human":1,"size":6,"plies":[[-1,0],[-1,0]]}`,       // the same point twice
		`{"mode":"two","level":2,"human":1,"size":6,"plies":[[-1,0],[-1,1],[0,2]]}`, // from an empty point
		`{"mode":"two","level":2,"human":1,"size":6,"plies":[[-1,0,5]]}`,
		`{"mode":"two","level":2,"human":1,"size":6,"plies":[[-1,99]]}`,
		`{"mode":"two","level":2,"human":1,"size":6,"plies":[[-9,0]]}`,
		`{"mode":"two","level":2,"human":1,"size":6,"plies":[[0,1]]}`,
		`{"mode":"two","level":2,"human":1,"size":6,"plies":[[-1]]}`,
		`{"mode":"two","level":2,"human":1,"size":6,"plies":` + long + `}`,
		`{"mode":"two","level":2,"human":1,"size":6,"plies":null}`,
		`{"mode":"two","level":2,"human":1,"size":7,"plies":[]}`,
		`{"mode":"two","level":2,"human":1,"size":1e9,"plies":[]}`,
		`{"mode":"x","level":2,"human":1,"size":6,"plies":[]}`,
		`{"mode":"tablet","level":5,"human":1,"size":6,"plies":[]}`,
		`{"mode":"tablet","level":2,"human":0,"size":6,"plies":[]}`,
		`{"mode":"two","level":2,"human":1,"size":6,"plies":[],"extra":1}`,
		`{"mode":"two","level":2,"human":1,"size":6,"plies":[]} x`,
		`{"mode":"two","level":2,"human":1,"size":6,"plies":[]`,
		`"` + strings.Repeat("x", 1<<16) + `"`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
	// A move after the end.
	e := custom(t, map[[2]int]int8{{0, 0}: 1, {1, 0}: 2})
	e.play(mv{pt(e, 0, 0), pt(e, 2, 0)})
	if !e.over() || e.play(mv{-1, 0}) == nil {
		t.Fatal("a move after the end")
	}
}

// randomPos plays n random legal moves from the start.
func randomPos(size, n int, seed uint64) pos {
	p := newPos(size)
	rnd := kit.Rand(seed, 5)
	for i := 0; i < n; i++ {
		ms := p.moves()
		if len(ms) == 0 {
			break
		}
		p.do(ms[rnd.IntN(len(ms))])
	}
	return p
}

// The tablet never makes an illegal move, at any level, in many random positions; and it stays under its count.
func TestTabletLegalAndCapped(t *testing.T) {
	for k := 0; k < 300; k++ {
		size := []int{6, 8}[k%2]
		p := randomPos(size, k%40, uint64(k))
		lv := k % (levels + 1)
		m, nodes := search(context.Background(), p.clone(), lv, kit.Rand(uint64(k), 1))
		if len(p.moves()) == 0 {
			if m != none {
				t.Fatalf("position %d: a move %v with none legal", k, m)
			}
			continue
		}
		if !p.legal(m) {
			t.Fatalf("position %d level %d: illegal %v", k, lv, m)
		}
		if nodes > Nodes[lv] {
			t.Fatalf("position %d level %d: %d positions, cap %d", k, lv, nodes, Nodes[lv])
		}
	}
}

// The top level beats the lowest in most games, from both sides.
func TestTopBeatsLowest(t *testing.T) {
	wins, games := 0, 10
	for k := 0; k < games; k++ {
		top := int8(k%2 + 1)
		p := newPos(6)
		rnd := kit.Rand(uint64(k), 3)
		for len(p.moves()) > 0 {
			lv := 1
			if p.turn == top {
				lv = levels
			}
			p.do(bestMove(context.Background(), p, lv, rnd))
		}
		if 3-p.turn == top {
			wins++
		}
	}
	t.Logf("level %d beat level 1 in %d of %d games", levels, wins, games)
	if wins < games*8/10 {
		t.Fatalf("level %d won only %d of %d", levels, wins, games)
	}
}

// TestSpeed shows the time of each level's move on this machine, on the full 8 by 8 board after the start.
func TestSpeed(t *testing.T) {
	for lv := 0; lv <= levels; lv++ {
		var worst time.Duration
		most := 0
		for k := 0; k < 12; k++ {
			p := randomPos(8, 3+2*k, uint64(k))
			start := time.Now()
			_, nodes := search(context.Background(), p, lv, kit.Rand(1, 1))
			worst = max(worst, time.Since(start))
			most = max(most, nodes)
		}
		t.Logf("8x8, level %d (0 is the hint): at most %d positions (cap %d), slowest move %v", lv, most, Nodes[lv],
			worst.Round(time.Millisecond))
	}
}
