package dots

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"gamespaper/kit"
)

func two(t *testing.T, size int) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(fmt.Sprintf(`{"mode":"two","size":%d}`, size)), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func line(t *testing.T, s *state, l int) error {
	t.Helper()
	return s.Act(json.RawMessage(fmt.Sprintf(`{"line":%d}`, l)))
}

func TestBoxAndExtraTurn(t *testing.T) {
	s := two(t, 3)
	sides := s.sides(0) // top, bottom, left, right of the top-left box
	for _, l := range sides[:3] {
		if err := line(t, s, l); err != nil {
			t.Fatal(err)
		}
	}
	// Three lines by players 1, 2, 1: player 2 to move.
	if s.turn != 2 {
		t.Fatalf("turn %d", s.turn)
	}
	line(t, s, sides[3])
	if s.box[0] != 2 || s.turn != 2 {
		t.Fatalf("box owner %d, turn %d: the closer keeps the turn", s.box[0], s.turn)
	}
	if line(t, s, sides[3]) == nil {
		t.Fatal("a drawn line was drawn again")
	}
	if line(t, s, s.nLines()) == nil || line(t, s, -1) == nil {
		t.Fatal("a line off the board passed")
	}
}

func TestLineNumbering(t *testing.T) {
	for n := 3; n <= 6; n++ {
		s := two(t, n)
		count := make([]int, s.nLines())
		for b := 0; b < n*n; b++ {
			for _, l := range s.sides(b) {
				count[l]++
				found := false
				for _, x := range s.boxesOf(l) {
					found = found || x == b
				}
				if !found {
					t.Fatalf("n=%d: line %d does not know box %d", n, l, b)
				}
			}
		}
		edge := 0
		for _, c := range count {
			if c == 1 {
				edge++
			} else if c != 2 {
				t.Fatalf("n=%d: a line with %d boxes", n, c)
			}
		}
		if edge != 4*n {
			t.Fatalf("n=%d: %d edge lines", n, edge)
		}
	}
}

func TestTabletGamesEnd(t *testing.T) {
	for lv := 1; lv <= levels; lv++ {
		for seed := uint64(1); seed <= 10; seed++ {
			g, _ := newGame(json.RawMessage(fmt.Sprintf(`{"mode":"tablet","level":%d,"size":4}`, lv)), kit.Rand(seed, 2))
			s := g.(*state)
			for !s.over() {
				l := s.choose() // both sides play the tablet's way
				if s.drawn[l] != 0 {
					t.Fatalf("level %d chose a drawn line", lv)
				}
				s.draw(l)
			}
			sc := s.score()
			if sc[1]+sc[2] != 16 || sc[0] != 0 {
				t.Fatalf("score %v", sc)
			}
			if st := s.View().(view).Status; !strings.Contains(st, " win") && st != "A draw." {
				t.Fatalf("status %q", st)
			}
		}
	}
}

func TestTabletTakesAndAvoids(t *testing.T) {
	g, _ := newGame(json.RawMessage(`{"mode":"tablet","level":2,"size":3,"human":2}`), kit.Rand(3, 3))
	s := g.(*state)
	sd := s.sides(4) // the middle box: three sides drawn
	for _, l := range sd[:3] {
		s.drawn[l] = 2
	}
	if l := s.choose(); l != sd[3] {
		t.Fatalf("did not take the box: %d", l)
	}
	s.drawn[sd[3]] = 2
	for i := 0; i < 50; i++ {
		l := s.choose()
		for _, b := range s.boxesOf(l) {
			if countSides(s.drawn, s.sides(b)) == 2 {
				t.Fatalf("gave a box away with line %d", l)
			}
		}
	}
}

func TestLevel3GivesTheShortChain(t *testing.T) {
	// 3x3: row 0 is a chain of 3 boxes; rows 1 and 2 form one snake of 6 boxes (3-4-5, down, 8-7-6).
	// Every free line gives boxes away; the tablet must open the chain of 3.
	s := two(t, 3)
	s.Mode, s.Level, s.Human = "tablet", 3, 2
	free := map[int]bool{12: true, 13: true, 14: true, 15: true, 16: true, 17: true, 18: true, 8: true, 20: true, 21: true, 22: true}
	for l := 0; l < s.nLines(); l++ {
		if !free[l] {
			s.drawn[l] = 1
		}
	}
	for b := 0; b < 9; b++ {
		if countSides(s.drawn, s.sides(b)) != 2 {
			t.Fatalf("set-up: box %d has %d sides", b, countSides(s.drawn, s.sides(b)))
		}
	}
	for i := 0; i < 20; i++ {
		l := s.choose()
		if got := s.giveaway(l); got != 3 {
			t.Fatalf("gave %d boxes with line %d; the short chain gives 3", got, l)
		}
	}
}

func TestUndoAndSave(t *testing.T) {
	g, _ := newGame(json.RawMessage(`{"mode":"tablet","level":2,"size":3}`), kit.Rand(4, 4))
	s := g.(*state)
	line(t, s, 0)
	s.Think()(t.Context())()
	if len(s.Lines) != 2 {
		t.Fatalf("lines %v", s.Lines)
	}
	data, _ := s.Save()
	h, err := load(data)
	if err != nil || fmt.Sprint(h.(*state).drawn) != fmt.Sprint(s.drawn) || h.(*state).turn != s.turn {
		t.Fatalf("load: %v", err)
	}
	s.Act(json.RawMessage(`{"undo":true}`))
	if len(s.Lines) != 0 || s.turn != 1 {
		t.Fatalf("undo: %v turn %d", s.Lines, s.turn)
	}
}

func TestHostileFiles(t *testing.T) {
	for k, b := range []string{
		`{"size":3,"mode":"two","level":1,"human":1,"lines":[0,0]}`,
		`{"size":3,"mode":"two","level":1,"human":1,"lines":[24]}`,
		`{"size":3,"mode":"two","level":1,"human":1,"lines":[-1]}`,
		`{"size":9,"mode":"two","level":1,"human":1,"lines":[]}`,
		`{"size":3,"mode":"two","level":4,"human":1,"lines":[]}`,
		`{"size":3,"mode":"x","level":1,"human":1,"lines":[]}`,
		`{"size":3,"mode":"two","level":1,"human":1,"lines":[],"x":0}`,
		`[]`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}
