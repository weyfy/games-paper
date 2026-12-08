package points

import (
	"encoding/json"
	"testing"
)

func TestCross(t *testing.T) {
	b := Cross()
	if b.N() != 33 {
		t.Fatalf("cross has %d points, want 33", b.N())
	}
	mid := b.Index(3, 3)
	if len(b.Near(mid)) != 8 {
		t.Errorf("the middle point has %d neighbours, want 8", len(b.Near(mid)))
	}
	// (3,2) has odd parity: no diagonal lines.
	if q := b.Index(3, 2); len(b.Near(q)) != 4 {
		t.Errorf("an odd point has %d neighbours, want 4", len(b.Near(q)))
	}
	if b.Index(0, 0) != -1 || b.Index(1, 1) != -1 || b.Index(5, 6) != -1 {
		t.Error("a corner place holds a point")
	}
	// A corner of an arm: (2,0) is even: it goes down, right and diagonally down-right only.
	if q := b.Index(2, 0); len(b.Near(q)) != 3 {
		t.Errorf("the arm's corner has %d neighbours, want 3", len(b.Near(q)))
	}
	if b.Name(b.Index(0, 4)) != "a3" || b.Name(b.Index(2, 6)) != "c1" || b.Name(b.Index(2, 0)) != "c7" {
		t.Errorf("names: %s %s", b.Name(b.Index(0, 4)), b.Name(b.Index(2, 0)))
	}
	// Lines are symmetric: q near p means p near q.
	for p := 0; p < b.N(); p++ {
		for _, q := range b.Near(p) {
			back := false
			for _, r := range b.Near(q) {
				back = back || r == p
			}
			if !back {
				t.Errorf("%s joins %s but not back", b.Name(p), b.Name(q))
			}
		}
	}
	// Across and down: 4 lines of 2 steps and 3 of 6 steps each way, 2 * (8 + 18); diagonals: 2 * 10.
	if n := len(b.Segments()); n != 52+20 {
		t.Errorf("segments %d, want 72", n)
	}
}

func TestSquareAndRay(t *testing.T) {
	b := Square(6, 6)
	if b.N() != 36 || len(b.Near(0)) != 2 || len(b.Near(b.Index(2, 2))) != 4 {
		t.Fatal("square board")
	}
	r := b.Ray(b.Index(0, 0), 0)
	if len(r) != 5 || r[4] != b.Index(5, 0) {
		t.Errorf("ray %v", r)
	}
	if d, n := b.DirOf(b.Index(0, 0), b.Index(0, 4)); d != 2 || n != 4 {
		t.Errorf("dir of: %d %d", d, n)
	}
	if d, _ := b.DirOf(b.Index(0, 0), b.Index(1, 1)); d != -1 {
		t.Error("a diagonal on a square board")
	}
	if len(b.Segments()) != 2*6*5 {
		t.Errorf("segments %d", len(b.Segments()))
	}
}

func TestHex(t *testing.T) {
	b := Hex(7)
	if b.N() != 49 {
		t.Fatal("hex size")
	}
	if len(b.Near(b.Index(3, 3))) != 6 {
		t.Error("a middle cell has not six neighbours")
	}
	// The two sharp corners have two neighbours, the two blunt ones three.
	if len(b.Near(b.Index(0, 0))) != 2 || len(b.Near(b.Index(6, 6))) != 2 || len(b.Near(b.Index(6, 0))) != 3 {
		t.Error("hex corners")
	}
}

func TestMove(t *testing.T) {
	var ms []Move
	if err := json.Unmarshal([]byte(`[[1,2],[-1,3]]`), &ms); err != nil || len(ms) != 2 || ms[1] != (Move{-1, 3}) {
		t.Fatalf("%v %v", ms, err)
	}
	for _, b := range []string{`[[1]]`, `[[1,2,3]]`, `[[]]`, `[["a","b"]]`, `[1]`, `[null]`} {
		if err := json.Unmarshal([]byte(b), &ms); err == nil {
			t.Errorf("%s read as %v", b, ms)
		}
	}
}
