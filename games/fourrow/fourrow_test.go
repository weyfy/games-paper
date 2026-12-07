package fourrow

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"gamespaper/kit"
)

func two(t *testing.T, cols ...int) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(`{"mode":"two"}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	s := g.(*state)
	for _, c := range cols {
		if err := s.Act(json.RawMessage(fmt.Sprintf(`{"drop":%d}`, c))); err != nil {
			t.Fatalf("drop %d: %v", c, err)
		}
	}
	return s
}

func TestWins(t *testing.T) {
	for name, c := range map[string][]int{
		"across":     {0, 0, 1, 1, 2, 2, 3},
		"down":       {0, 1, 0, 1, 0, 1, 0},
		"slant up":   {0, 1, 1, 2, 2, 3, 2, 3, 3, 6, 3},
		"slant down": {3, 2, 2, 1, 1, 0, 1, 0, 0, 6, 0},
	} {
		s := two(t, c...)
		v := s.View().(view)
		if v.Winner != 1 || len(v.Win) < 4 || !v.Over {
			t.Errorf("%s: winner %d, line %v", name, v.Winner, v.Win)
		}
		if s.Act(json.RawMessage(`{"drop":5}`)) == nil {
			t.Errorf("%s: a move after the end passed", name)
		}
	}
	if v := two(t, 0, 0, 1, 1, 2, 2).View().(view); v.Winner != 0 || v.Over {
		t.Fatal("three in a row won")
	}
}

func TestFullColumnAndDraw(t *testing.T) {
	s := two(t, 0, 0, 0, 0, 0, 0)
	if s.Act(json.RawMessage(`{"drop":0}`)) == nil {
		t.Fatal("a full column took a disc")
	}
	if s.Act(json.RawMessage(`{"drop":7}`)) == nil || s.Act(json.RawMessage(`{"drop":-1}`)) == nil {
		t.Fatal("a column off the board passed")
	}
	// Random games until one fills the board without a winner: it must read as a draw.
	rnd := kit.Rand(9, 9)
	for try := 0; try < 5000; try++ {
		s := two(t)
		for !s.over() {
			c := rnd.IntN(W)
			if s.b.top(c) >= 0 {
				s.play(c)
			}
		}
		if v := s.View().(view); v.Winner == 0 {
			if len(s.Moves) != W*H || v.Status != "The board is full: a draw." {
				t.Fatalf("draw: %d moves, %q", len(s.Moves), v.Status)
			}
			return
		}
	}
	t.Fatal("no drawn game in 5000 tries")
}

func TestTabletTakesAWinAndBlocks(t *testing.T) {
	for lv := 3; lv <= levels; lv++ {
		// Black (the player) has three across at the bottom; the tablet (white) must block column 3.
		g, _ := newGame(json.RawMessage(fmt.Sprintf(`{"mode":"tablet","level":%d,"human":1}`, lv)), kit.Rand(2, 2))
		s := g.(*state)
		s.play(0)
		s.play(6)
		s.play(1)
		s.play(6)
		s.play(2)
		if c := bestMove(context.Background(), s.b, 2, lv, kit.Rand(3, 3)); c != 3 {
			t.Errorf("level %d: no block, played %d", lv, c)
		}
		// White has three down in column 6; with white to move it wins there.
		s.play(5)
		if c := bestMove(context.Background(), s.b, 2, lv, kit.Rand(3, 3)); c != 6 && c != 3 {
			t.Errorf("level %d: played %d", lv, c)
		}
		s.play(6) // white: three in column 6
		s.play(5) // black
		if c := bestMove(context.Background(), s.b, 2, lv, kit.Rand(3, 3)); c != 6 && c != 3 {
			t.Errorf("level %d: missed the win, played %d", lv, c)
		}
	}
}

func TestThinkAndUndo(t *testing.T) {
	g, _ := newGame(json.RawMessage(`{"mode":"tablet","level":2,"human":1}`), kit.Rand(5, 5))
	s := g.(*state)
	if s.Think() != nil {
		t.Fatal("the tablet thinks on the player's turn")
	}
	s.Act(json.RawMessage(`{"drop":3}`))
	if s.Act(json.RawMessage(`{"drop":3}`)) == nil {
		t.Fatal("the player moved on the tablet's turn")
	}
	apply := s.Think()(context.Background())
	apply()
	if len(s.Moves) != 2 {
		t.Fatalf("moves %v", s.Moves)
	}
	s.Act(json.RawMessage(`{"undo":true}`))
	if len(s.Moves) != 0 {
		t.Fatalf("undo left %v", s.Moves)
	}
	// The tablet moves first when the player takes white.
	g, _ = newGame(json.RawMessage(`{"mode":"tablet","level":1,"human":2}`), kit.Rand(5, 5))
	if g.(*state).Think() == nil {
		t.Fatal("the tablet does not open")
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	s := two(t, 3, 3, 2, 4)
	data, _ := s.Save()
	h, err := load(data)
	if err != nil || h.(*state).b != s.b {
		t.Fatalf("load: %v", err)
	}
	for k, b := range []string{
		`{"mode":"two","level":3,"human":1,"moves":[0,0,0,0,0,0,0]}`,
		`{"mode":"two","level":3,"human":1,"moves":[7]}`,
		`{"mode":"two","level":3,"human":1,"moves":[0,1,0,1,0,1,0,1]}`,
		`{"mode":"x","level":3,"human":1,"moves":[]}`,
		`{"mode":"tablet","level":9,"human":1,"moves":[]}`,
		`{"mode":"tablet","level":3,"human":3,"moves":[]}`,
		`{"mode":"two","level":3,"human":1,"moves":[],"extra":1}`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}

// TestSpeed shows the time of the top level's first reply (the slowest position: an empty board).
func TestSpeed(t *testing.T) {
	var b board
	start := time.Now()
	c := bestMove(context.Background(), b, 1, levels, kit.Rand(1, 1))
	t.Logf("level %d, empty board: column %d in %v", levels, c, time.Since(start))
	if c < 0 {
		t.Fatal("no move")
	}
}

// A win now beats a forced win later: the tablet does not let a win in one move pass.
// The position came from random play (helper/strength_test.go); black wins at once in column 2.
func TestTabletTakesTheWinNow(t *testing.T) {
	b := board{0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 2, 0, 0, 1, 0, 0, 0, 1, 0, 0, 2, 0, 2, 1, 2, 1, 2, 2, 1, 2, 1, 1, 2, 1, 2, 1, 1, 2, 2, 1, 1}
	for lv := 3; lv <= levels; lv++ {
		for seed := uint64(0); seed < 5; seed++ {
			c := bestMove(context.Background(), b, 1, lv, kit.Rand(seed, 3))
			r := b.drop(c, 1)
			won := b.line(r, c) != nil
			b.lift(c)
			if !won {
				t.Errorf("level %d seed %d: played %d, not the win in one move", lv, seed, c)
			}
		}
	}
}
