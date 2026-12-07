package deephalls

import "testing"

// Every level of 10,000 dungeons: the walls close the edge, every walkable tile is reachable from the start
// with plain steps (no diagonal needed), the stairs or the heart stone, every thing and every foe stand on
// reachable floor, and the start is free.
func TestLevelsAreConnected(t *testing.T) {
	n := 10000
	if testing.Short() {
		n = 800
	}
	for seed := 1; seed <= n; seed++ {
		for depth := 1; depth <= Depths; depth++ {
			lv := makeLevel(seed, depth, seed%3)
			checkLevel(t, seed, depth, lv)
		}
	}
}

func checkLevel(t *testing.T, seed, depth int, lv level) {
	t.Helper()
	tl := lv.tiles
	fail := func(what string) {
		t.Helper()
		t.Fatalf("dungeon %d depth %d: %s\n%s", seed, depth, what, picture(tl))
	}
	for i, c := range tl {
		p := at(i)
		if (p.X == 0 || p.Y == 0 || p.X == W-1 || p.Y == H-1) && c != tWall {
			fail("an open edge")
		}
	}
	if len(lv.rooms) < 3 {
		fail("fewer than three rooms")
	}
	// Plain steps only: up, down, left, right.
	reach := make([]bool, W*H)
	reach[lv.start.i()] = true
	q := []pos{lv.start}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, nb := range around(c)[:4] {
			if nb.in() && !reach[nb.i()] && walkable(tl[nb.i()]) {
				reach[nb.i()] = true
				q = append(q, nb)
			}
		}
	}
	for i, c := range tl {
		if walkable(c) && !reach[i] {
			fail("a walkable tile out of reach")
		}
	}
	if tl[lv.start.i()] != tFloor {
		fail("the start is not plain floor")
	}
	if depth < Depths && tl[lv.stairs.i()] != tStairs {
		fail("no stairs")
	}
	if lv.stairs == lv.start {
		fail("the stairs are at the start")
	}
	stones := 0
	seen := map[pos]bool{lv.start: true}
	for _, it := range lv.items {
		p := pos{it.X, it.Y}
		if !reach[p.i()] || tl[p.i()] == tDoor || seen[p] && it.Kind != "stone" {
			fail("a thing out of reach or on another")
		}
		seen[p] = true
		if it.Kind == "stone" {
			stones++
		}
	}
	if depth == Depths && stones != 1 || depth < Depths && stones != 0 {
		fail("the heart stone is missing or on the wrong depth")
	}
	foes := map[pos]bool{}
	keepers := 0
	for _, f := range lv.foes {
		p := pos{f.X, f.Y}
		if !reach[p.i()] || tl[p.i()] == tDoor || foes[p] || p == lv.start {
			fail("a foe out of reach or on another")
		}
		foes[p] = true
		if f.Kind == keeper {
			keepers++
		}
	}
	if depth == Depths && keepers != 1 {
		fail("no keeper by the heart stone")
	}
}

func picture(t []byte) string {
	s := ""
	for y := 0; y < H; y++ {
		s += string(t[y*W:(y+1)*W]) + "\n"
	}
	return s
}

// The same number makes the same level; another number another one.
func TestLevelsComeFromTheNumber(t *testing.T) {
	a, b, c := makeLevel(77, 3, 1), makeLevel(77, 3, 1), makeLevel(78, 3, 1)
	if string(a.tiles) != string(b.tiles) || a.start != b.start || len(a.foes) != len(b.foes) {
		t.Fatal("the same dungeon number made two levels")
	}
	if string(a.tiles) == string(c.tiles) {
		t.Fatal("two dungeon numbers made the same level")
	}
}
