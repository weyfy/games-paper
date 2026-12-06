package sudoku

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func TestGeneratorGivesSingleSolutions(t *testing.T) {
	for _, lv := range []string{"easy", "medium", "hard"} {
		for seed := uint64(1); seed <= 8; seed++ {
			start := time.Now()
			g, err := newGame(json.RawMessage(`{"level":"`+lv+`"}`), kit.Rand(seed, 7))
			if err != nil {
				t.Fatal(err)
			}
			s := g.(*state)
			sol, n := Solve(s.Givens, 2)
			if n != 1 || sol != s.sol {
				t.Fatalf("%s seed %d: %d solutions", lv, seed, n)
			}
			givens := 0
			for _, x := range s.Givens {
				if x != 0 {
					givens++
				}
			}
			if givens > levelGivens[lv]+6 {
				t.Errorf("%s seed %d: %d givens", lv, seed, givens)
			}
			if d := time.Since(start); d > 2*time.Second {
				t.Errorf("%s seed %d: %v", lv, seed, d)
			}
			if !valid(sol) {
				t.Fatalf("solution breaks the rules")
			}
		}
	}
}

func valid(s [81]int8) bool {
	for i := 0; i < 81; i++ {
		if s[i] < 1 || s[i] > 9 {
			return false
		}
		for j := 0; j < 81; j++ {
			if peers(i, j) && s[i] == s[j] {
				return false
			}
		}
	}
	return true
}

func TestPlayToSolvedAndUndo(t *testing.T) {
	g, _ := newGame(nil, kit.Rand(3, 3))
	s := g.(*state)
	act := func(a string) error { return s.Act(json.RawMessage(a)) }
	first := -1
	for i := 0; i < 81; i++ {
		if s.Givens[i] == 0 {
			first = i
			break
		}
	}
	if err := act(`{"set":{"I":` + itoa(first) + `,"N":0}}`); err != nil {
		t.Fatal(err)
	}
	if err := act(`{"undo":true}`); err != nil {
		t.Fatal(err)
	}
	given := 0
	for s.Givens[given] == 0 {
		given++
	}
	if act(`{"set":{"I":`+itoa(given)+`,"N":1}}`) == nil {
		t.Fatal("a given changed")
	}
	if act(`{"note":{"I":`+itoa(first)+`,"N":4}}`) != nil || s.Notes[first] != 1<<4 {
		t.Fatal("note")
	}
	wrong := s.sol[first]%9 + 1
	act(`{"set":{"I":` + itoa(first) + `,"N":` + itoa(int(wrong)) + `}}`)
	act(`{"check":true}`)
	if v := s.View().(view); len(v.Wrong) != 1 || v.Wrong[0] != first {
		t.Fatalf("check: %v", v.Wrong)
	}
	for i := 0; i < 81; i++ {
		if s.Givens[i] == 0 {
			if err := act(`{"set":{"I":` + itoa(i) + `,"N":` + itoa(int(s.sol[i])) + `}}`); err != nil {
				t.Fatal(err)
			}
		}
	}
	if v := s.View().(view); !v.Solved || v.Left != 0 || len(v.Clash) != 0 {
		t.Fatalf("not solved: %+v", v.Status)
	}
	if act(`{"set":{"I":`+itoa(first)+`,"N":0}}`) == nil {
		t.Fatal("changed a solved puzzle")
	}
}

func TestSaveLoad(t *testing.T) {
	g, _ := newGame(json.RawMessage(`{"level":"medium"}`), kit.Rand(5, 5))
	s := g.(*state)
	i := 0
	for s.Givens[i] != 0 {
		i++
	}
	s.Act(json.RawMessage(`{"set":{"I":` + itoa(i) + `,"N":5}}`))
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	if h.(*state).Cells != s.Cells || h.(*state).sol != s.sol || len(h.(*state).Undo) != 1 {
		t.Fatal("round trip")
	}
	// Hostile files.
	bad := []string{
		strings.Replace(string(data), `"level":"medium"`, `"level":"x"`, 1),
		strings.Replace(string(data), `"givens":[`, `"givens":[12,`, 1),
		`{"level":"easy"}`, // no givens: many solutions
		string(data) + "{}",
		`{"level":"easy","x":1}`,
		strings.Replace(string(data), `"undo":[`, `"undo":[{"i":99,"val":1,"note":0},`, 1),
	}
	for k, b := range bad {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}
