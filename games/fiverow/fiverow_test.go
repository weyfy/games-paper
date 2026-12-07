package fiverow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func sq(r, c int) int { return r*15 + c }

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

func playAll(t *testing.T, g *state, squares ...int) {
	t.Helper()
	for _, s := range squares {
		if err := g.play(s); err != nil {
			t.Fatalf("square %d: %v", s, err)
		}
	}
}

func TestGeometry(t *testing.T) {
	// 15 by 15: 11 places along each of 15 rows and 15 columns, 11 by 11 on each diagonal
	if len(big.lines) != 2*15*11+2*11*11 || len(small.lines) != 8 {
		t.Fatalf("lines: %d and %d", len(big.lines), len(small.lines))
	}
	if len(big.through[sq(7, 7)]) != 20 || len(big.through[0]) != 3 || len(small.through[4]) != 4 {
		t.Fatal("lines through a square")
	}
}

func TestStartAndIllegal(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	v := g.View().(view)
	if v.Size != 15 || v.Need != 5 || len(v.Cells) != 225 || v.Turn != 1 || v.Status != "{1} to move." || v.Last != -1 {
		t.Fatalf("start: %+v", v)
	}
	act(t, g, `{"play":112}`)
	for _, a := range []string{`{"play":112}`, `{"play":-1}`, `{"play":225}`, `{}`, `{"play":1,"x":1}`, `{"play":"a"}`} {
		if err := g.Act(json.RawMessage(a)); err == nil {
			t.Fatalf("%s was allowed", a)
		}
	}
	if len(g.Plies) != 1 || g.p.turn != 2 {
		t.Fatal("an illegal move was kept")
	}
}

func TestFiveWinsAcrossDownAndDiagonal(t *testing.T) {
	for _, line := range [][]int{
		{sq(7, 3), sq(7, 4), sq(7, 5), sq(7, 6), sq(7, 7)},
		{sq(0, 14), sq(1, 14), sq(2, 14), sq(3, 14), sq(4, 14)},
		{sq(10, 10), sq(11, 11), sq(12, 12), sq(13, 13), sq(14, 14)},
		{sq(4, 4), sq(3, 5), sq(2, 6), sq(1, 7), sq(0, 8)},
	} {
		g := newState(t, `{"mode":"two"}`)
		other := []int{sq(14, 0), sq(14, 2), sq(12, 0), sq(12, 2)}
		for i := 0; i < 4; i++ {
			playAll(t, g, line[i], other[i])
		}
		if g.end {
			t.Fatal("four is not a win")
		}
		playAll(t, g, line[4])
		v := g.View().(view)
		if !v.Over || v.Winner != 1 || len(v.Line) != 5 || v.Status != "{1} wins: five in a row." {
			t.Fatalf("five: %+v", v)
		}
		if err := g.play(sq(9, 9)); err == nil {
			t.Fatal("a stone after the end")
		}
	}
}

func TestSixAlsoWins(t *testing.T) {
	g := newState(t, `{"mode":"tablet","human":1,"level":1}`)
	// x x . x x x on row 7: the gap makes six in a row
	playAll(t, g, sq(7, 0), sq(0, 0), sq(7, 1), sq(0, 2), sq(7, 3), sq(0, 4), sq(7, 4), sq(0, 6), sq(7, 5), sq(0, 8))
	if g.end {
		t.Fatal("too early")
	}
	playAll(t, g, sq(7, 2))
	if v := g.View().(view); !v.Over || v.Winner != 1 || len(v.Line) != 6 || v.Status != "You win: five in a row." {
		t.Fatalf("six: %+v", v)
	}
}

func TestThreeInARow(t *testing.T) {
	g := newState(t, `{"mode":"tablet","human":2,"level":1,"size":3}`)
	if v := g.View().(view); v.Size != 3 || v.Need != 3 || len(v.Cells) != 9 || v.Status != "The tablet thinks." {
		t.Fatalf("start: %+v", v)
	}
	playAll(t, g, 0, 4, 1, 8, 2)
	if v := g.View().(view); !v.Over || v.Winner != 1 || v.Status != "The tablet wins: three in a row." || fmt.Sprint(v.Line) != "[0 1 2]" {
		t.Fatalf("three: %+v", v)
	}
	// a full board without a line is a draw
	g = newState(t, `{"mode":"two","size":3}`)
	playAll(t, g, 0, 1, 2, 4, 3, 5, 7, 6, 8)
	if v := g.View().(view); !v.Over || v.Winner != 0 || v.Status != "Draw: the board is full." {
		t.Fatalf("draw: %+v", v)
	}
	if err := g.play(9); err == nil {
		t.Fatal("square 9 on a 3 by 3 board")
	}
}

func TestFullBigBoardIsADraw(t *testing.T) {
	// rows in pairs of columns: x x o o x x o o ... shifted every row by two, so no line reaches five
	g := newState(t, `{"mode":"two"}`)
	var xs, os []int
	for r := 0; r < 15; r++ {
		for c := 0; c < 15; c++ {
			if ((c+2*(r%2)+(r/2)%2)/2)%2 == 0 {
				xs = append(xs, sq(r, c))
			} else {
				os = append(os, sq(r, c))
			}
		}
	}
	if len(xs) < len(os) {
		xs, os = os, xs
	}
	if len(xs) != 113 {
		t.Skipf("pattern gives %d and %d", len(xs), len(os))
	}
	for i := range os {
		playAll(t, g, xs[i], os[i])
		if g.end {
			t.Fatalf("the pattern has a line at %d", i)
		}
	}
	playAll(t, g, xs[112])
	if v := g.View().(view); !v.Over || v.Winner != 0 || v.Status != "Draw: the board is full." {
		t.Fatalf("full board: %+v", v)
	}
}

func TestTabletTakesAndBlocks(t *testing.T) {
	for lv := 1; lv <= levels; lv++ {
		// the tablet (2) has four and wins at once
		g := newState(t, `{"mode":"two"}`)
		playAll(t, g, sq(0, 0), sq(7, 3), sq(0, 2), sq(7, 4), sq(0, 4), sq(7, 5), sq(0, 6), sq(7, 6), sq(14, 14))
		if s := bestMove(context.Background(), g.p, lv, 100*time.Millisecond, kit.Rand(1, uint64(lv))); s != sq(7, 2) && s != sq(7, 7) {
			t.Fatalf("level %d missed the win: %d", lv, s)
		}
	}
	for lv := 2; lv <= levels; lv++ {
		// the player has four, closed at one end: o x x x x . ; the tablet must block the other end
		g := newState(t, `{"mode":"two"}`)
		playAll(t, g, sq(5, 5), sq(5, 4), sq(5, 6), sq(14, 14), sq(5, 7), sq(0, 14), sq(5, 8))
		s := bestMove(context.Background(), g.p, lv, 200*time.Millisecond, kit.Rand(2, uint64(lv)))
		if s != sq(5, 9) {
			t.Fatalf("level %d did not block: %d", lv, s)
		}
	}
	// on 3 by 3, level 4 blocks
	g := newState(t, `{"mode":"two","size":3}`)
	playAll(t, g, 0, 4, 1)
	if s := bestMove(context.Background(), g.p, 4, time.Second, kit.Rand(1, 1)); s != 2 {
		t.Fatalf("3 by 3: no block, %d", s)
	}
}

func TestUndoAndTablet(t *testing.T) {
	budget = [levels + 1]time.Duration{0, 50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond}
	g := newState(t, `{"mode":"tablet","human":1,"level":3}`)
	if g.Think() != nil {
		t.Fatal("the tablet thinks on the player's turn")
	}
	act(t, g, `{"play":112}`)
	if err := g.Act(json.RawMessage(`{"play":0}`)); err == nil {
		t.Fatal("the player moved on the tablet's turn")
	}
	job := g.Think()
	job(context.Background())()
	if len(g.Plies) != 2 || g.p.turn != 1 {
		t.Fatal("the tablet did not answer")
	}
	act(t, g, `{"undo":true}`)
	if len(g.Plies) != 0 || g.Think() != nil {
		t.Fatalf("undo went back to %d stones", len(g.Plies))
	}
	if err := g.Act(json.RawMessage(`{"undo":true}`)); err == nil {
		t.Fatal("undo with nothing to undo")
	}
	act(t, g, `{"play":112}`)
	apply := g.Think()(context.Background())
	act(t, g, `{"undo":true}`)
	apply()
	if len(g.Plies) != 0 {
		t.Fatal("a stale tablet move was applied")
	}
	act(t, g, `{"play":112}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if g.Think()(ctx) != nil {
		t.Fatal("a cancelled search gave a move")
	}
	h := newState(t, `{"mode":"tablet","human":2,"level":1}`)
	if h.Think() == nil {
		t.Fatal("the tablet does not open")
	}
	if s := bestMove(context.Background(), h.p, 1, budget[1], kit.Rand(1, 1)); s != 112 {
		t.Fatalf("the tablet opens off the middle: %d", s)
	}
}

func TestHint(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	playAll(t, g, sq(5, 5), sq(5, 4), sq(5, 6), sq(14, 14), sq(5, 7), sq(0, 14), sq(5, 8))
	act(t, g, `{"hint":true}`) // the second player must block
	if g.hint != sq(5, 9) {
		t.Fatalf("hint %d", g.hint)
	}
	act(t, g, fmt.Sprintf(`{"play":%d}`, g.hint))
	if g.hint != -1 {
		t.Fatal("the hint stays after a move")
	}
	g.end = true
	if err := g.Act(json.RawMessage(`{"hint":true}`)); err == nil {
		t.Fatal("a hint after the end")
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	g := newState(t, `{"mode":"tablet","human":1,"level":4,"size":15}`)
	act(t, g, `{"play":112}`)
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
	long := make([]string, 10)
	for i := range long {
		long[i] = fmt.Sprint(i % 9)
	}
	for _, bad := range []string{
		`{`, `[]`, `{"mode":"x","level":1,"human":1,"size":15,"plies":[]}`,
		`{"mode":"tablet","level":9,"human":1,"size":15,"plies":[]}`,
		`{"mode":"tablet","level":1,"human":3,"size":15,"plies":[]}`,
		`{"mode":"two","level":1,"human":1,"size":7,"plies":[]}`,
		`{"mode":"two","level":1,"human":1,"size":15,"plies":[5,5]}`,
		`{"mode":"two","level":1,"human":1,"size":15,"plies":[-5]}`,
		`{"mode":"two","level":1,"human":1,"size":15,"plies":[225]}`,
		`{"mode":"two","level":1,"human":1,"size":3,"plies":[9]}`,
		`{"mode":"two","level":1,"human":1,"size":15,"plies":[1.5]}`,
		`{"mode":"two","level":1,"human":1,"size":3,"plies":[` + strings.Join(long, ",") + `]}`,
		`{"mode":"two","level":1,"human":1,"size":3,"plies":[0,3,1,4,2,5]}`,
		`{"mode":"two","level":1,"human":1,"size":15,"plies":[],"extra":1}`,
	} {
		if _, err := load([]byte(bad)); err == nil {
			t.Fatalf("loaded %s", bad)
		}
	}
	for _, bad := range []string{`{"mode":"x"}`, `{"level":0}`, `{"human":0}`, `{"size":19}`, `{"rules":"x"}`} {
		if _, err := newGame(json.RawMessage(bad), kit.Rand(1, 1)); err == nil {
			t.Fatalf("new game with %s", bad)
		}
	}
}

// playOut lets two levels play a whole game; it returns the winner (0 for a draw) and the stones.
func playOut(t *testing.T, size, first, second int, seed uint64) (int8, int) {
	t.Helper()
	g := newState(t, fmt.Sprintf(`{"mode":"two","size":%d}`, size))
	rnd := kit.Rand(seed, 7)
	for !g.end {
		lv := first
		if g.p.turn == 2 {
			lv = second
		}
		s := bestMove(context.Background(), g.p, lv, budget[lv], rnd)
		if err := g.play(s); err != nil {
			t.Fatalf("level %d played %d: %v", lv, s, err)
		}
	}
	data, _ := g.Save()
	if _, err := load(data); err != nil {
		t.Fatalf("a full game does not load: %v", err)
	}
	return g.win, len(g.Plies)
}

func TestFullGame(t *testing.T) {
	budget = [levels + 1]time.Duration{0, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond}
	w, n := playOut(t, 15, 2, 2, 3)
	t.Logf("level 2 against itself: winner %d after %d stones", w, n)
	w, n = playOut(t, 3, 4, 4, 3)
	if w != 0 {
		t.Fatalf("perfect play on 3 by 3 is a draw, got winner %d after %d", w, n)
	}
}

func TestTopBeatsLowest(t *testing.T) {
	budget = [levels + 1]time.Duration{0, 100 * time.Millisecond, 100 * time.Millisecond, 100 * time.Millisecond, 150 * time.Millisecond}
	wins := 0
	for i := 0; i < 6; i++ {
		top := int8(1 + i%2)
		var w int8
		if top == 1 {
			w, _ = playOut(t, 15, 4, 1, uint64(i))
		} else {
			w, _ = playOut(t, 15, 1, 4, uint64(i))
		}
		if w == top {
			wins++
		}
	}
	t.Logf("15 by 15: level 4 beat level 1 in %d of 6 games", wins)
	if wins < 5 {
		t.Fatalf("level 4 won only %d of 6", wins)
	}
	// on 3 by 3 the top level never loses, and wins some games against level 1
	won := 0
	for i := 0; i < 10; i++ {
		var w int8
		top := int8(1 + i%2)
		if top == 1 {
			w, _ = playOut(t, 3, 4, 1, uint64(i))
		} else {
			w, _ = playOut(t, 3, 1, 4, uint64(i))
		}
		if w == 3-top {
			t.Fatalf("3 by 3: level 4 lost game %d", i)
		}
		if w == top {
			won++
		}
	}
	t.Logf("3 by 3: level 4 beat level 1 in %d of 10 games, the rest drawn", won)
}

// TestSpeed logs the time of one tablet move per level in the middle of a game, with the real limits.
func TestSpeed(t *testing.T) {
	budget = [levels + 1]time.Duration{0, time.Second / 2, time.Second / 2, time.Second, 2 * time.Second}
	g := newState(t, `{"mode":"two"}`)
	playAll(t, g, sq(7, 7), sq(7, 8), sq(8, 8), sq(6, 6), sq(8, 6), sq(9, 9), sq(8, 7), sq(8, 9))
	start := time.Now()
	h := bestMove(context.Background(), g.p, 0, 0, kit.Rand(1, 1))
	t.Logf("hint: %v (square %d)", time.Since(start), h)
	for lv := 1; lv <= levels; lv++ {
		start := time.Now()
		s := bestMove(context.Background(), g.p, lv, budget[lv], kit.Rand(1, uint64(lv)))
		el := time.Since(start)
		t.Logf("level %d: %v (square %d)", lv, el, s)
		if el > budget[lv]+200*time.Millisecond {
			t.Fatalf("level %d took %v", lv, el)
		}
	}
	s := newState(t, `{"mode":"two","size":3}`)
	start = time.Now()
	bestMove(context.Background(), s.p, 4, budget[4], kit.Rand(1, 1))
	t.Logf("3 by 3, level 4, first stone: %v", time.Since(start))
}
