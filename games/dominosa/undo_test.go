package dominosa

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"gamespaper/kit"
)

// A save whose undo step does not fit its marks (found by a fuzzer; the key is written in mixed case, which the
// decoder reads as "marks"): Load refuses it, or it survives an undo and its own save loads.
const stepAgainstTheMarks = `{"set":4,"level":"easy","nums":[0,0,1,2,4,3,1,2,4,4,0,3,2,2,3,3,0,0,4,1,1,0,2,2,1,3,3,4,4,1],` +
	`"mArks":[0,0,1,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],` +
	`"undo":[[8,7]]}`

func TestUndoStepsFitTheMarks(t *testing.T) {
	g, err := load([]byte(stepAgainstTheMarks))
	if err == nil {
		if err := g.Act(json.RawMessage(`{"undo":true}`)); err == nil {
			b, _ := g.Save()
			if _, err := load(b); err != nil {
				t.Fatalf("the save loads, one undo later its own save does not: %v", err)
			}
		}
	}

	// Undo refuses a step that would make marks share a cell, and the board stays as it was.
	g0, err := newGame(json.RawMessage(`{"set":4,"level":"easy"}`), kit.Rand(5, 5))
	if err != nil {
		t.Fatal(err)
	}
	s := g0.(*state)
	if err := s.Act(json.RawMessage(`{"pair":2}`)); err != nil {
		t.Fatal(err)
	}
	var bad []int
	for q := range s.Marks {
		m := slices.Clone(s.Marks)
		m[q] ^= 1
		if q != 2 && s.p.overlap(m) {
			bad = []int{q}
			break
		}
	}
	if bad == nil {
		t.Fatal("no place overlaps the marked domino")
	}
	s.Undo = append(s.Undo, bad)
	before, _ := s.Save()
	if err := s.Act(json.RawMessage(`{"undo":true}`)); err == nil {
		t.Error("Undo took a step that makes two marks share a cell")
	}
	if after, _ := s.Save(); string(after) != string(before) {
		t.Errorf("a refused undo changed the board:\n%s\n%s", before, after)
	}
	if _, err := load(before); err == nil {
		t.Error("Load took a save whose undo step makes two marks share a cell")
	}
}

// A long game of marks and hints: its save loads, and undo goes back step by step to the empty board.
func TestLongUndoLoadsAndGoesBackToTheStart(t *testing.T) {
	for _, set := range []int{4, 6} {
		g0, err := newGame(json.RawMessage(fmt.Sprintf(`{"set":%d,"level":"easy"}`, set)), kit.Rand(9, uint64(set)))
		if err != nil {
			t.Fatal(err)
		}
		s := g0.(*state)
		r := kit.Rand(1, uint64(set))
		for len(s.Undo) < maxUndo-1 {
			a := fmt.Sprintf(`{"pair":%d}`, r.IntN(len(s.Marks)))
			if r.IntN(10) == 0 {
				a = `{"hint":true}`
			}
			if s.Act(json.RawMessage(a)) != nil {
				s.Act(json.RawMessage(`{"undo":true}`)) // solved: step back and go on
			}
		}
		b, _ := s.Save()
		g, err := load(b)
		if err != nil {
			t.Fatalf("set %d: a save of %d steps does not load: %v", set, len(s.Undo), err)
		}
		for g.Act(json.RawMessage(`{"undo":true}`)) == nil {
		}
		if l := g.(*state); len(l.Undo) != 0 || slices.Contains(l.Marks, int8(1)) {
			t.Fatalf("set %d: after every undo: %d steps left, marks %v", set, len(l.Undo), l.Marks)
		}
	}
}
