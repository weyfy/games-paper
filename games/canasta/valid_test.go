package canasta

import "testing"

// rows: n rows of the stock running out, each giving side 0 the total x (side 1 nothing).
func rows(n, x int) []row {
	out := []row{}
	for range n {
		r := row{Out: -1, End: endStock}
		if x >= 0 {
			r.T[0].Melded = x
		} else {
			r.T[0].Left = -x
		}
		r.T[0].Total = x
		out = append(out, r)
	}
	return out
}

// A save whose game score leaves the view's bound after any hand is refused at load, both ways; one just
// inside loads and gives a view that passes its check.
func TestScoreBound(t *testing.T) {
	try := func(list []row) error {
		t.Helper()
		g := build(t, setup{hands: [2]string{"5S 6S", "5H 6H"}, pile: "4D"})
		g.List = list
		g.Dealer = 1 - len(g.List)%2
		b, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		_, err = load(b)
		return err
	}
	if err := try(rows(2000, -1900)); err == nil {
		t.Error("2000 hands of -1900 (a score of -3,800,000) load")
	}
	if err := try(append(rows(700, 1500), rows(700, -1500)...)); err == nil {
		t.Error("a score that passed +1,050,000 on the way back to 0 loads")
	}
	if err := try(append(rows(700, -1500), rows(700, 1500)...)); err == nil {
		t.Error("a score that passed -1,050,000 on the way back to 0 loads")
	}
	inside := append(rows(500, -2000), rows(1, 2000)...) // -998,000 at the end, -1,000,000 at the lowest
	if err := try(inside); err != nil {
		t.Fatalf("a score of -998,000 is refused: %v", err)
	}
	g := build(t, setup{hands: [2]string{"5S 6S", "5H 6H"}, pile: "4D"})
	g.List, g.Dealer = inside, 1-len(inside)%2
	if v := viewOf(t, g, 0); v.Points[0] != -998_000 {
		t.Errorf("the view's score: %d", v.Points[0])
	}
}
