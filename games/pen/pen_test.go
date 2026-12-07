package pen

import (
	"encoding/json"
	"testing"

	"gamespaper/link"
)

var lim = Limits{W: 1000, H: 1000, MaxPieces: 10, MaxTotal: 100}

// The biggest piece, as the biggest action of any pen game, fits in one action of the room.
func TestWorstPieceFitsOneAction(t *testing.T) {
	p := make([]int, 2*MaxPoints)
	for i := range p {
		p[i] = MaxGrid - 1
	}
	s := Stroke{C: Colours - 1, W: Widths - 1, J: true, P: p}
	b, _ := json.Marshal(map[string]any{"box": 5, "stroke": s})
	if len(b) > link.MaxOpts-32 {
		t.Fatalf("the worst action has %d bytes; the room takes %d", len(b), link.MaxOpts)
	}
	t.Logf("worst action: %d bytes of %d", len(b), link.MaxOpts)
}

func TestCheckStroke(t *testing.T) {
	ok := []Stroke{{P: []int{0, 0}}, {C: 3, W: 1, P: []int{999, 999, 0, 0}}}
	bad := []Stroke{{P: nil}, {P: []int{1}}, {P: []int{1, 2, 3}}, {C: 4, P: []int{1, 1}}, {C: -1, P: []int{1, 1}},
		{W: 2, P: []int{1, 1}}, {P: []int{1000, 1}}, {P: []int{1, -1}}, {P: make([]int, 2*MaxPoints+2)}}
	for _, s := range ok {
		if CheckStroke(s, lim) != nil {
			t.Fatalf("good stroke refused: %+v", s)
		}
	}
	for _, s := range bad {
		if CheckStroke(s, lim) == nil {
			t.Fatalf("bad stroke taken: %+v", s)
		}
	}
	short := Limits{W: 1000, H: 200, MaxPieces: 2, MaxTotal: 4}
	if CheckStroke(Stroke{P: []int{999, 200}}, short) == nil {
		t.Fatal("y past the height taken")
	}
}

func TestAddUndoAndLimits(t *testing.T) {
	var d Drawing
	if d.Add(Stroke{J: true, P: []int{1, 1}}, lim) == nil {
		t.Fatal("a join without a line before it")
	}
	for _, s := range []Stroke{{P: []int{1, 1}}, {J: true, P: []int{2, 2}}, {P: []int{3, 3}}, {J: true, P: []int{4, 4}}, {J: true, P: []int{5, 5}}} {
		if err := d.Add(s, lim); err != nil {
			t.Fatal(err)
		}
	}
	if d.Lines() != 2 || d.Points() != 5 {
		t.Fatalf("lines %d points %d", d.Lines(), d.Points())
	}
	if !d.Undo() || len(d.Strokes) != 2 || d.Rev != 1 {
		t.Fatalf("undo took the wrong pieces: %+v", d)
	}
	if !d.Undo() || len(d.Strokes) != 0 || d.Undo() {
		t.Fatalf("second undo: %+v", d)
	}
	full := 0
	for range 50 {
		if d.Add(Stroke{P: make([]int, 20)}, lim) != nil {
			full++
		}
	}
	if len(d.Strokes) != 10 || d.Points() != 100 || full != 40 {
		t.Fatalf("limits: %d pieces, %d points", len(d.Strokes), d.Points())
	}
	if Check(d, lim) != nil {
		t.Fatal("own drawing fails the check")
	}
	c := d.Copy()
	c.Strokes[0].P[0] = 7
	if d.Strokes[0].P[0] == 7 {
		t.Fatal("the copy shares points")
	}
	d.Clear()
	if len(d.Strokes) != 0 || d.Rev != 3 {
		t.Fatalf("clear: %+v", d)
	}
}

func TestCheckDrawing(t *testing.T) {
	for _, d := range []Drawing{
		{Rev: -1}, {Rev: MaxRev + 1}, {Strokes: []Stroke{{J: true, P: []int{1, 1}}}},
		{Strokes: make([]Stroke, 11)}, {Strokes: []Stroke{{P: make([]int, 96)}, {P: make([]int, 96)}, {P: make([]int, 20)}}},
	} {
		if Check(d, lim) == nil {
			t.Fatalf("bad drawing taken: %d pieces", len(d.Strokes))
		}
	}
	if !lim.Valid() || (Limits{W: 2000, H: 1, MaxPieces: 1, MaxTotal: 1}).Valid() {
		t.Fatal("Valid")
	}
}
