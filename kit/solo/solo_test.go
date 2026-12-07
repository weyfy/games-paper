package solo

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"testing"

	"gamespaper/kit"
)

// toy is a small kind for the engine's tests: three cards on three columns; a top card moves onto a higher
// card or into an empty column; all three in order on column 2 wins. A card may not lie on a lower one.
type toy struct{}

func (toy) Piles() []PileDef { return Names("t", 3, Column) }
func (toy) Cards() int       { return 3 }
func (toy) Face(c int) int   { return c }
func (toy) Deal(r *rand.Rand) Table {
	t := NewTable(3)
	t.P[0].C = append(t.P[0].C, r.Perm(3)...)
	if t.P[0].C[0] != 2 { // keep it legal: the bottom card highest
		t.P[0].C = []int{2, 1, 0}
	}
	if t.P[0].C[1] < t.P[0].C[2] {
		t.P[0].C[1], t.P[0].C[2] = t.P[0].C[2], t.P[0].C[1]
	}
	return t
}
func (toy) Moves(t *Table, out []Move) []Move {
	for a := 0; a < 3; a++ {
		c := t.Top(a)
		for b := 0; b < 3; b++ {
			if c >= 0 && a != b && (t.Top(b) < 0 || t.Top(b) > c) {
				out = append(out, Move{a, 1, b})
			}
		}
	}
	return out
}
func (toy) Apply(t *Table, m Move) { t.Shift(m.F, m.N, m.T) }
func (toy) Won(t *Table) bool      { return len(t.P[2].C) == 3 }
func (toy) Check(t *Table) error {
	for _, p := range t.P {
		for i := 1; i < len(p.C); i++ {
			if p.C[i] > p.C[i-1] {
				return errors.New("a card on a lower one")
			}
		}
	}
	return nil
}
func (toy) Eval(t *Table) int                 { return len(t.P[2].C) }
func (toy) Progress(t *Table) int             { return 0 }
func (toy) Status(t *Table, cards int) string { return "" }
func (toy) Home(t *Table) int                 { return len(t.P[2].C) }

var toySpec = Spec{ID: "toy", Title: "Toy", Levels: []int{1}, HintBudget: 100, DeadBudget: 100,
	Make: func(level int) (Kind, error) {
		if level != 1 {
			return nil, errors.New("one level")
		}
		return toy{}, nil
	}}

func TestSearch(t *testing.T) {
	tb := NewTable(3)
	tb.P[0].C = []int{2, 1, 0}
	path, r := Search(toy{}, tb, 1000, 0)
	if r != Win || len(path) != 7 && len(path) < 7 {
		t.Fatalf("search %v %v", r, path)
	}
	// Replaying the path wins.
	for _, m := range path {
		if !legal(toy{}, &tb, m) {
			t.Fatal("the path has an illegal move")
		}
		toy{}.Apply(&tb, m)
	}
	if !(toy{}).Won(&tb) {
		t.Fatal("the path does not win")
	}
	// A budget too small says Unknown, not Dead.
	tb = NewTable(3)
	tb.P[0].C = []int{2, 1, 0}
	if _, r := Search(toy{}, tb, 2, 0); r != Unknown {
		t.Fatalf("small budget: %v", r)
	}
}

func TestMoveJSON(t *testing.T) {
	b, _ := json.Marshal(Move{3, 2, -1})
	if string(b) != "[3,2,-1]" {
		t.Fatal(string(b))
	}
	var m Move
	for _, bad := range []string{`[1,2]`, `[1,2,3,4]`, `{}`, `[1,2,999]`, `[-2,0,0]`, `"x"`} {
		if json.Unmarshal([]byte(bad), &m) == nil {
			t.Errorf("%s decoded", bad)
		}
	}
}

// A long game folds its oldest moves into the base table; save, load and undo still work.
func TestFold(t *testing.T) {
	g, err := toySpec.newGame(json.RawMessage(`{"deal":5}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	// Move the top card back and forth between column 0 and column 1.
	for i := 0; i < 2*maxLog+40; i++ {
		var a string
		if i%2 == 0 {
			a = `{"from":"t0","to":"t1"}`
		} else {
			a = `{"from":"t1","to":"t0"}`
		}
		if err := g.Act(json.RawMessage(a)); err != nil {
			t.Fatalf("move %d: %v", i, err)
		}
	}
	if !g.Folded || len(g.Log) > maxLog {
		t.Fatalf("not folded: %d moves kept", len(g.Log))
	}
	b, _ := g.Save()
	g2, err := toySpec.load(b)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := g2.Save()
	if string(b) != string(b2) {
		t.Fatal("save after load differs")
	}
	for range len(g2.Log) {
		if err := g2.Act(json.RawMessage(`{"undo":true}`)); err != nil {
			t.Fatal(err)
		}
	}
	if g2.Act(json.RawMessage(`{"undo":true}`)) == nil {
		t.Fatal("undo past the folded moves")
	}
	// A hostile folded base must still hold every card once and keep the kind's rules.
	var m map[string]any
	json.Unmarshal(b, &m)
	m["base"] = map[string]any{"p": []any{map[string]any{"c": []int{0, 1, 2}, "d": 0}, map[string]any{"c": []int{}, "d": 0},
		map[string]any{"c": []int{}, "d": 0}}, "x": 0}
	m["log"] = []any{}
	bad, _ := json.Marshal(m)
	if _, err := toySpec.load(bad); err == nil {
		t.Fatal("a base against the kind's rules loaded")
	}
}

// A refused action changes nothing, also not the hint.
func TestRefused(t *testing.T) {
	g, _ := toySpec.newGame(json.RawMessage(`{"deal":5}`), kit.Rand(1, 1))
	if err := g.Act(json.RawMessage(`{"hint":true}`)); err != nil {
		t.Fatal(err)
	}
	h := g.hint
	for _, a := range []string{`{"from":"t9"}`, `{"from":"t0","to":"t0"}`, `{"undo":true}`, `{"deal":true}`, `{"from":"t0","n":0,"to":"zz"}`, `{}`} {
		if g.Act(json.RawMessage(a)) == nil {
			t.Fatalf("%s taken", a)
		}
		if g.hint != h {
			t.Fatalf("%s dropped the hint", a)
		}
	}
}

func TestOptions(t *testing.T) {
	for _, o := range []string{`{"level":2}`, `{"deal":-1}`, `{"deal":1000000}`, `{"nosuch":1}`, `{"deal":"x"}`} {
		if _, err := toySpec.newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("%s started", o)
		}
	}
}
