package reversi

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func sq(r, c int) int { return r*8 + c }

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

func playAt(g *state, s int) error { return g.Act(json.RawMessage(fmt.Sprintf(`{"play":%d}`, s))) }

// board builds a position from 8 lines of '.', 'x' (player 1) and 'o' (player 2).
func board(rows ...string) [64]int8 {
	var b [64]int8
	for r, line := range rows {
		for c, ch := range line {
			switch ch {
			case 'x':
				b[r*8+c] = 1
			case 'o':
				b[r*8+c] = 2
			}
		}
	}
	return b
}

// setup puts g on a position, as if it arose in play.
func setup(g *state, b [64]int8, turn int8) {
	g.p = pos{b: b, turn: turn}
	g.legal = g.p.moves(nil)
}

func TestStart(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	v := g.View().(view)
	if fmt.Sprint(v.Legal) != fmt.Sprint([]int{sq(2, 3), sq(3, 2), sq(4, 5), sq(5, 4)}) {
		t.Fatalf("legal at the start: %v", v.Legal)
	}
	if v.Count != [2]int{2, 2} || v.Turn != 1 || v.Last != -1 || v.Status != "{1} to move." {
		t.Fatalf("start view: %+v", v)
	}
}

func TestIllegal(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	for s, want := range map[int]string{sq(3, 3): "taken", sq(0, 0): "enclose", 64: "not a square", -1: "not a square",
		sq(2, 2): "enclose"} {
		if err := playAt(g, s); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("square %d: %v", s, err)
		}
	}
	for _, a := range []string{`{}`, `{"play":"a"}`, `{"jump":1}`} {
		if g.Act(json.RawMessage(a)) == nil {
			t.Fatalf("%s accepted", a)
		}
	}
	if len(g.Plies) != 0 {
		t.Fatal("an illegal move was stored")
	}
}

func TestFlipsInSeveralLines(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	setup(g, board(
		"x.......",
		".o......",
		"..o.....",
		"....oox.",
		"...o....",
		"...x....",
		"........",
		"........"), 1)
	if err := playAt(g, sq(3, 3)); err != nil {
		t.Fatal(err)
	}
	v := g.View().(view)
	got := fmt.Sprint(v.Flipped)
	if got != fmt.Sprint([]int{sq(2, 2), sq(1, 1), sq(3, 4), sq(3, 5), sq(4, 3)}) {
		t.Fatalf("flipped %v", got)
	}
	for _, s := range []int{sq(1, 1), sq(2, 2), sq(3, 3), sq(3, 4), sq(3, 5), sq(4, 3)} {
		if g.p.b[s] != 1 {
			t.Fatalf("square %d not turned", s)
		}
	}
	if v.Last != sq(3, 3) || v.Count != [2]int{9, 0} || !v.Over {
		t.Fatalf("after the move: %+v", v)
	}
}

func TestPass(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	// Player 1 plays (0,2) and turns (0,1). Player 2's one disc then has no line to enclose: it passes, and player 1
	// moves again, to the corner behind it.
	setup(g, board(
		"xo......",
		".x......",
		"..x.....",
		"...x....",
		"....x...",
		".....x..",
		"......o.",
		"........"), 1)
	if err := playAt(g, sq(0, 2)); err != nil {
		t.Fatal(err)
	}
	v := g.View().(view)
	if v.Over || v.Pass != 2 || v.Turn != 1 || v.Status != "{2} has no move and passes. {1} to move." ||
		fmt.Sprint(v.Legal) != fmt.Sprint([]int{sq(7, 7)}) {
		t.Fatalf("pass: %+v", v)
	}
	if err := playAt(g, sq(7, 7)); err != nil {
		t.Fatal(err)
	}
	if v = g.View().(view); !v.Over || v.Winner != 1 || v.Pass != 0 {
		t.Fatalf("after the pass: %+v", v)
	}
}

func TestEnds(t *testing.T) {
	// The board fills: the last disc ends the game, and the count decides.
	g := newState(t, `{"mode":"two"}`)
	b := board(
		"xxxxxxxx",
		"xxxxxxxx",
		"xxxxxxxx",
		"xxxxxxxx",
		"oooooooo",
		"oooooooo",
		"oooooooo",
		"ooooooo.")
	b[sq(6, 7)] = 1
	setup(g, b, 2)
	// Player 2 on (7,7): (6,7) is player 1's, then (5,7) is player 2's: it turns (6,7).
	if err := playAt(g, sq(7, 7)); err != nil {
		t.Fatal(err)
	}
	v := g.View().(view)
	if v.Count != [2]int{32, 32} || v.Winner != 0 || v.Status != "Draw: 32 to 32." || len(v.Legal) != 0 {
		t.Fatalf("full board: %+v", v)
	}
	if playAt(g, 0) == nil {
		t.Fatal("a move after the end")
	}

	// One side loses all discs: neither side can move, the game ends at once.
	g = newState(t, `{"mode":"tablet","human":1,"level":1}`)
	setup(g, board(
		"........",
		"........",
		"........",
		"...xo...",
		"........",
		"........",
		"........",
		"........"), 1)
	if err := playAt(g, sq(3, 5)); err != nil {
		t.Fatal(err)
	}
	v = g.View().(view)
	if !v.Over || v.Winner != 1 || v.Status != "You win, 3 to 0." || g.Think() != nil {
		t.Fatalf("wipe-out: %+v", v)
	}

	// Both sides blocked with empty squares left: the end, and the count decides for the tablet.
	g = newState(t, `{"mode":"tablet","human":1,"level":1}`)
	setup(g, board(
		"xo.ooooo",
		"........",
		"........",
		"........",
		"........",
		"........",
		"........",
		"........"), 1)
	if err := playAt(g, sq(1, 3)); err == nil {
		t.Fatal("(1,3) encloses nothing")
	}
	if err := playAt(g, sq(0, 2)); err != nil {
		t.Fatal(err)
	}
	v = g.View().(view)
	if !v.Over || v.Winner != 2 || v.Status != "The tablet wins, 5 to 3." {
		t.Fatalf("blocked: %+v", v)
	}
}

func TestUndoAndTablet(t *testing.T) {
	budget = [levels + 1]time.Duration{0, 30 * time.Millisecond, 30 * time.Millisecond, 30 * time.Millisecond, 30 * time.Millisecond}
	g := newState(t, `{"mode":"tablet","human":2,"level":3}`)
	if g.humanToMove() || g.Think() == nil {
		t.Fatal("the tablet moves first")
	}
	if playAt(g, sq(2, 3)) == nil {
		t.Fatal("played on the tablet's turn")
	}
	g.Think()(context.Background())()
	if len(g.Plies) != 1 || !g.humanToMove() || g.Think() != nil {
		t.Fatalf("after the tablet: %v", g.Plies)
	}
	act(t, g, fmt.Sprintf(`{"play":%d}`, g.legal[0]))
	g.Think()(context.Background())()
	if len(g.Plies) != 3 {
		t.Fatal("tablet reply missing")
	}
	act(t, g, `{"undo":true}`)
	if len(g.Plies) != 1 || !g.humanToMove() {
		t.Fatalf("undo: %v", g.Plies)
	}
	act(t, g, `{"undo":true}`)
	if len(g.Plies) != 0 {
		t.Fatalf("undo to the start: %v", g.Plies)
	}
	if g.Act(json.RawMessage(`{"undo":true}`)) == nil {
		t.Fatal("undo with nothing to undo")
	}

	// A stale result is dropped; a stopped search gives nothing.
	f := g.Think()
	g.Plies = append(g.Plies, 99)
	f(context.Background())()
	if len(g.Plies) != 1 {
		t.Fatal("a stale result was played")
	}
	g.Plies = g.Plies[:0]
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if g.Think()(ctx) != nil {
		t.Fatal("a stopped search gave a move")
	}
}

func TestHint(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	act(t, g, `{"hint":true}`)
	v := g.View().(view)
	if v.Hint < 0 || !g.p.legal(v.Hint) {
		t.Fatalf("hint %d", v.Hint)
	}
	act(t, g, fmt.Sprintf(`{"play":%d}`, v.Hint))
	if g.View().(view).Hint != -1 {
		t.Fatal("the hint stays after a move")
	}
	// With one legal square, the hint is that square.
	setup(g, board(
		"xxx.....",
		".x......",
		"..x.....",
		"...x....",
		"....x...",
		".....x..",
		"......o.",
		"........"), 1)
	act(t, g, `{"hint":true}`)
	if g.hint != sq(7, 7) {
		t.Fatalf("hint %d, only the corner is legal", g.hint)
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	g := newState(t, `{"mode":"tablet","human":1,"level":4}`)
	act(t, g, fmt.Sprintf(`{"play":%d}`, sq(2, 3)))
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	if h.(*state).p != g.p || fmt.Sprint(h.View()) != fmt.Sprint(g.View()) {
		t.Fatal("the loaded game differs")
	}
	long := make([]string, 61)
	for i := range long {
		long[i] = "19"
	}
	for _, bad := range []string{
		`{`, `[]`, `{"mode":"x","level":1,"human":1,"plies":[]}`,
		`{"mode":"tablet","level":9,"human":1,"plies":[]}`,
		`{"mode":"tablet","level":1,"human":3,"plies":[]}`,
		`{"mode":"two","level":1,"human":1,"plies":[0]}`,
		`{"mode":"two","level":1,"human":1,"plies":[19,19]}`,
		`{"mode":"two","level":1,"human":1,"plies":[-5]}`,
		`{"mode":"two","level":1,"human":1,"plies":[99]}`,
		`{"mode":"two","level":1,"human":1,"plies":[19.5]}`,
		`{"mode":"two","level":1,"human":1,"plies":[` + strings.Join(long, ",") + `]}`,
		`{"mode":"two","level":1,"human":1,"plies":[],"extra":1}`,
	} {
		if _, err := load([]byte(bad)); err == nil {
			t.Fatalf("loaded %s", bad)
		}
	}
	for _, bad := range []string{`{"mode":"x"}`, `{"level":0}`, `{"human":0}`, `{"rules":"x"}`} {
		if _, err := newGame(json.RawMessage(bad), kit.Rand(1, 1)); err == nil {
			t.Fatalf("new game with %s", bad)
		}
	}
}

// playOut lets two levels play a whole game; it returns the winner (0 for a draw) and the plies.
func playOut(t *testing.T, first, second int, seed uint64) (int8, int) {
	t.Helper()
	g := newState(t, `{"mode":"two"}`)
	rnd := kit.Rand(seed, 7)
	for !g.end {
		lv := first
		if g.p.turn == 2 {
			lv = second
		}
		s := bestMove(context.Background(), g.p, lv, budget[lv], rnd)
		if err := g.play(int(s)); err != nil {
			t.Fatalf("level %d played %d: %v", lv, s, err)
		}
	}
	n := g.p.count()
	if n[0]+n[1]+n[2] != 64 || len(g.Plies) > 60 {
		t.Fatalf("bad end: %v %d", n, len(g.Plies))
	}
	data, _ := g.Save()
	if _, err := load(data); err != nil {
		t.Fatalf("a full game does not load: %v", err)
	}
	return g.win, len(g.Plies)
}

func TestFullGame(t *testing.T) {
	budget = [levels + 1]time.Duration{0, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond}
	w, n := playOut(t, 2, 2, 3)
	t.Logf("level 2 against itself: winner %d after %d discs", w, n)
}

func TestTopBeatsLowest(t *testing.T) {
	budget = [levels + 1]time.Duration{0, 100 * time.Millisecond, 100 * time.Millisecond, 100 * time.Millisecond, 150 * time.Millisecond}
	wins := 0
	for i := 0; i < 6; i++ {
		top := int8(1 + i%2)
		var w int8
		if top == 1 {
			w, _ = playOut(t, 4, 1, uint64(i))
		} else {
			w, _ = playOut(t, 1, 4, uint64(i))
		}
		if w == top {
			wins++
		}
	}
	t.Logf("level 4 beat level 1 in %d of 6 games", wins)
	if wins < 5 {
		t.Fatalf("level 4 won only %d of 6", wins)
	}
}

// TestSpeed logs the time of one tablet move per level from the opening, with the real limits.
func TestSpeed(t *testing.T) {
	budget = [levels + 1]time.Duration{0, time.Second / 2, time.Second / 2, time.Second, 2 * time.Second}
	g := newState(t, `{"mode":"two"}`)
	for _, s := range []int{sq(2, 3), sq(2, 2), sq(3, 2), sq(4, 2)} {
		if err := g.play(s); err != nil {
			t.Fatal(err)
		}
	}
	for lv := 1; lv <= levels; lv++ {
		start := time.Now()
		s := bestMove(context.Background(), g.p, lv, budget[lv], kit.Rand(1, uint64(lv)))
		el := time.Since(start)
		t.Logf("level %d: %v (square %d)", lv, el, s)
		if el > budget[lv]+200*time.Millisecond {
			t.Fatalf("level %d took %v", lv, el)
		}
	}
}
