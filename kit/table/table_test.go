package table

import "testing"

func TestCheck(t *testing.T) {
	r := Rules{Min: 2, Max: 4, OneSide: true}
	if err := r.Check(Defaults(4)); err != nil {
		t.Fatal(err)
	}
	if ps := Defaults(4); ps[0].Side != "near" || ps[1].Side != "left" || ps[2].Side != "far" || ps[3].Side != "right" {
		t.Fatalf("order %v", ps)
	}
	bad := [][]Player{
		Defaults(1), Defaults(5),
		{{Side: "near"}, {Side: "near", Colour: 1}},
		{{Side: "near"}, {Side: "far"}},
		{{Side: "near"}, {Side: "up", Colour: 1}},
		{{Side: "near", Colour: 6}, {Side: "far"}},
		{{Side: "near", Tablet: true}, {Side: "far", Colour: 1}},
		{{Side: "near", Level: 2}, {Side: "far", Colour: 1}},
		{{Side: "near", Tablet: true, Level: 4}, {Side: "far", Colour: 1}},
	}
	for i, ps := range bad {
		if r.Check(ps) == nil {
			t.Errorf("case %d passed: %v", i, ps)
		}
	}
	six := Rules{Min: 2, Max: 6}
	if err := six.Check(Defaults(6)); err != nil {
		t.Fatal(err)
	}
	three := append(Defaults(6)[:4:4], Player{Side: "near", Colour: 4}, Player{Side: "near", Colour: 5})
	if six.Check(three) == nil {
		t.Fatal("three players at one side passed")
	}
	if CheckDice("real") != nil || CheckDice("tablet") != nil || CheckDice("") == nil {
		t.Fatal("dice setting")
	}
	if Name(3) != "{3}" {
		t.Fatal(Name(3))
	}
}
