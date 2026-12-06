package goban

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func start(t *testing.T, size int) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(fmt.Sprintf(`{"size":%d}`, size)), nil)
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func pt(s *state, r, c int) int { return r*s.Size + c }

func act(s *state, a string) error { return s.Act(json.RawMessage(a)) }

func put(t *testing.T, s *state, moves ...[2]int) {
	t.Helper()
	for _, m := range moves {
		var err error
		if m[0] < 0 {
			err = act(s, `{"pass":true}`)
		} else {
			err = act(s, fmt.Sprintf(`{"play":%d}`, pt(s, m[0], m[1])))
		}
		if err != nil {
			t.Fatalf("move %v: %v", m, err)
		}
	}
}

func TestCaptureAndSuicide(t *testing.T) {
	s := start(t, 9)
	// White stone at (0,0) in the corner; black takes both liberties.
	put(t, s, [2]int{0, 1}, [2]int{0, 0}, [2]int{1, 0})
	if s.b[0] != 0 || s.caps[1] != 1 {
		t.Fatalf("no capture: %d, caps %v", s.b[0], s.caps)
	}
	// White may not play back into (0,0): no liberties and nothing to take.
	if err := act(s, `{"play":0}`); err == nil || !strings.Contains(err.Error(), "suicide") {
		t.Fatalf("suicide passed: %v", err)
	}
	if act(s, fmt.Sprintf(`{"play":%d}`, pt(s, 0, 1))) == nil {
		t.Fatal("a taken point passed")
	}
	if act(s, `{"play":81}`) == nil || act(s, `{"play":-2}`) == nil {
		t.Fatal("a point off the board passed")
	}
}

func TestKo(t *testing.T) {
	s := start(t, 9)
	// The classic ko shape around (1,1) and (1,2).
	put(t, s,
		[2]int{0, 1}, [2]int{0, 2},
		[2]int{1, 0}, [2]int{1, 3},
		[2]int{2, 1}, [2]int{2, 2},
		[2]int{5, 5}, [2]int{1, 1}, // white plays into (1,1): black's (1,2) is not yet there
	)
	// Black takes at (1,2): white (1,1) has no liberty left.
	put(t, s, [2]int{1, 2})
	if s.b[pt(s, 1, 1)] != 0 {
		t.Fatal("black did not take the ko")
	}
	// White may not take back at once.
	if err := act(s, fmt.Sprintf(`{"play":%d}`, pt(s, 1, 1))); err == nil || !strings.Contains(err.Error(), "ko") {
		t.Fatalf("ko retake passed: %v", err)
	}
	// After a move elsewhere and a reply, the retake is legal.
	put(t, s, [2]int{7, 7}, [2]int{7, 6}, [2]int{1, 1})
	if s.b[pt(s, 1, 2)] != 0 {
		t.Fatal("the retake did not capture")
	}
}

func TestCountAndScore(t *testing.T) {
	s := start(t, 9)
	// Black wall on column 3, white wall on column 5, a white stone inside black's area; both pass.
	var moves [][2]int
	for r := 0; r < 9; r++ {
		moves = append(moves, [2]int{r, 3}, [2]int{r, 5})
	}
	moves = append(moves, [2]int{-1, 0}, [2]int{1, 1}, [2]int{-1, 0}, [2]int{-1, 0})
	put(t, s, moves...)
	if s.Phase != "count" {
		t.Fatalf("phase %s", s.Phase)
	}
	if act(s, `{"play":0}`) == nil {
		t.Fatal("a stone in the count passed")
	}
	// Mark the white stone at (1,1) dead.
	if err := act(s, fmt.Sprintf(`{"mark":%d}`, pt(s, 1, 1))); err != nil {
		t.Fatal(err)
	}
	v := s.View().(view)
	// Black: columns 0-3 = 36 points. White: columns 5-8 = 36 points + 6.5. Column 4 is shared: nobody's.
	if v.Black != 36 || v.White != 42.5 {
		t.Fatalf("score %g %g", v.Black, v.White)
	}
	act(s, `{"done":true}`)
	if v := s.View().(view); s.Phase != "over" || !strings.HasPrefix(v.Status, "White wins by 6.5") {
		t.Fatalf("end: %s %q", s.Phase, v.Status)
	}
	data, _ := s.Save()
	h, err := load(data)
	if err != nil || h.(*state).View().(view).Status != s.View().(view).Status {
		t.Fatalf("load: %v", err)
	}
}

func TestUndoResumeResign(t *testing.T) {
	s := start(t, 9)
	put(t, s, [2]int{4, 4}, [2]int{-1, 0}, [2]int{-1, 0})
	if s.Phase != "count" {
		t.Fatal("no count after two passes")
	}
	act(s, `{"resume":true}`)
	if s.Phase != "play" || s.turn != 1 || len(s.Moves) != 2 {
		t.Fatalf("resume: %s %d %v", s.Phase, s.turn, s.Moves)
	}
	act(s, `{"undo":true}`)
	act(s, `{"undo":true}`)
	if len(s.Moves) != 0 || s.b[pt(s, 4, 4)] != 0 {
		t.Fatal("undo")
	}
	act(s, `{"resign":true}`)
	if s.Phase != "over" || s.Resigned != 1 || act(s, `{"play":0}`) == nil {
		t.Fatal("resign")
	}
}

func TestHostileFiles(t *testing.T) {
	for k, b := range []string{
		`{"size":19,"moves":[],"dead":[],"phase":"play","resigned":0}`,
		`{"size":9,"moves":[0,0],"dead":[],"phase":"play","resigned":0}`,
		`{"size":9,"moves":[81],"dead":[],"phase":"play","resigned":0}`,
		`{"size":9,"moves":[-1,-1],"dead":[],"phase":"play","resigned":0}`,
		`{"size":9,"moves":[1],"dead":[],"phase":"count","resigned":0}`,
		`{"size":9,"moves":[1,-1,-1],"dead":[5],"phase":"count","resigned":0}`,
		`{"size":9,"moves":[],"dead":[],"phase":"play","resigned":1}`,
		`{"size":9,"moves":[1,5,9,0],"dead":[],"phase":"play","resigned":0}`,
		`{"size":9,"moves":[],"dead":[],"phase":"x","resigned":0}`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}
