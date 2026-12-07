package bridges

import (
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/kit"
)

func TestGeneratedPuzzlesSolve(t *testing.T) {
	for name := range sizes {
		for seed := uint64(1); seed <= 20; seed++ {
			g, err := newGame(json.RawMessage(`{"size":"`+name+`"}`), kit.Rand(seed, 3))
			if err != nil {
				t.Fatal(err)
			}
			s := g.(*state)
			if err := s.validLinks(s.Sol); err != nil || !s.solvedBy(s.Sol) {
				t.Fatalf("%s seed %d: the solution breaks the rules: %v", name, seed, err)
			}
			for i, a := range s.Islands {
				for _, b := range s.Islands[i+1:] {
					if abs(a.X-b.X)+abs(a.Y-b.Y) == 1 {
						t.Fatalf("%s seed %d: islands touch", name, seed)
					}
				}
			}
		}
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func play(t *testing.T, s *state, a, b int) error {
	t.Helper()
	data, _ := json.Marshal(map[string]any{"link": map[string]int{"A": a, "B": b}})
	return s.Act(data)
}

func TestPlaySolution(t *testing.T) {
	g, _ := newGame(json.RawMessage(`{"size":"medium"}`), kit.Rand(4, 4))
	s := g.(*state)
	for _, l := range s.Sol {
		for c := 0; c < l.C; c++ {
			if err := play(t, s, l.B, l.A); err != nil {
				t.Fatal(err)
			}
		}
	}
	if v := s.View().(view); !v.Solved {
		t.Fatalf("not solved: %s", v.Status)
	}
	data, _ := s.Save()
	h, err := load(data)
	if err != nil || !h.(*state).solvedBy(h.(*state).Links) {
		t.Fatalf("load: %v", err)
	}
	if play(t, s, s.Sol[0].A, s.Sol[0].B) == nil {
		t.Fatal("changed a solved puzzle")
	}
}

func TestRules(t *testing.T) {
	// Two crossing pairs: 0 (0,1) - 1 (4,1) across, 2 (2,0) - 3 (2,3) down.
	s := &state{Size: "small", W: 7, H: 7, Islands: []Island{{0, 1, 1}, {4, 1, 1}, {2, 0, 1}, {2, 3, 1}}, Links: []Link{}}
	s.at = map[[2]int]int{}
	for i, is := range s.Islands {
		s.at[[2]int{is.X, is.Y}] = i
	}
	if err := play(t, s, 0, 1); err != nil {
		t.Fatal(err)
	}
	if play(t, s, 2, 3) == nil {
		t.Fatal("a crossing bridge passed")
	}
	if play(t, s, 0, 3) == nil {
		t.Fatal("a bridge that is not straight passed")
	}
	play(t, s, 0, 1)
	play(t, s, 0, 1) // third tap: none
	if len(s.Links) != 0 {
		t.Fatalf("lanes: %v", s.Links)
	}
	s.Act(json.RawMessage(`{"undo":true}`))
	if len(s.Links) != 1 || s.Links[0].C != 2 {
		t.Fatalf("undo: %v", s.Links)
	}
}

func TestHostileFiles(t *testing.T) {
	g, _ := newGame(nil, kit.Rand(8, 8))
	data, _ := g.Save()
	if _, err := load(data); err != nil {
		t.Fatal(err)
	}
	for k, b := range []string{
		strings.Replace(string(data), `"w":7`, `"w":70`, 1),
		strings.Replace(string(data), `"sol":[`, `"sol":[{"a":0,"b":0,"c":1},`, 1),
		strings.Replace(string(data), `"links":[]`, `"links":[{"a":0,"b":1,"c":3}]`, 1),
		strings.Replace(string(data), `"islands":[{"x":`, `"islands":[{"x":99,"y":0,"n":1},{"x":`, 1),
		`{"size":"small","w":7,"h":7,"islands":[{"x":0,"y":0,"n":1},{"x":2,"y":0,"n":1}],"sol":[],"links":[],"undo":[]}`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}

func TestHintsSolve(t *testing.T) {
	for seed := uint64(1); seed <= 10; seed++ {
		g, _ := newGame(json.RawMessage(`{"size":"small"}`), kit.Rand(seed, 5))
		s := g.(*state)
		for k := 0; k < 100 && !s.solvedBy(s.Links); k++ {
			if err := s.Act(json.RawMessage(`{"hint":true}`)); err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
			if v := s.View().(view); len(v.Hint) != 2 || len(v.Stuck) != 0 {
				t.Fatalf("seed %d: hint %v, stuck %v", seed, v.Hint, v.Stuck)
			}
		}
		if !s.solvedBy(s.Links) {
			t.Fatalf("seed %d: hints did not solve", seed)
		}
		if v := s.View().(view); v.Hints == 0 {
			t.Fatal("hints not counted")
		}
		data, _ := s.Save()
		if h, err := load(data); err != nil || h.(*state).Hints != s.Hints {
			t.Fatalf("load: %v", err)
		}
	}
}

func TestStuckAndTargets(t *testing.T) {
	// 0 (0,0) n=1 - 1 (3,0) n=2 - 2 (6,0) n=1.
	s := &state{Size: "small", W: 7, H: 7, Islands: []Island{{0, 0, 1}, {3, 0, 2}, {6, 0, 1}}, Links: []Link{}}
	s.at = map[[2]int]int{}
	for i, is := range s.Islands {
		s.at[[2]int{is.X, is.Y}] = i
	}
	if v := s.View().(view); len(v.Stuck) != 0 || len(v.Islands[1].To) != 2 {
		t.Fatalf("fresh: stuck %v, to %v", v.Stuck, v.Islands[1].To)
	}
	play(t, s, 0, 1)
	play(t, s, 0, 1) // island 0 has 2 of 1; island 1 is full, so island 2 cannot get its bridge
	v := s.View().(view)
	if len(v.Stuck) != 2 || v.Stuck[0] != 0 || v.Stuck[1] != 2 {
		t.Fatalf("over-full island not stuck: %v", v.Stuck)
	}
	if len(v.Islands[0].To) != 0 {
		t.Fatalf("a full pair still offers a lane: %v", v.Islands[0].To)
	}
}
