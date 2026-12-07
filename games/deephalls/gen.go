package deephalls

import (
	"math/rand/v2"

	"gamespaper/kit"
)

// The map of one level: W by H tiles, one byte each, row by row.
const (
	W = 18
	H = 20
)

// Tiles.
const (
	tWall      = '#'
	tFloor     = '.'
	tDoor      = '+'  // a closed door: blocks sight, opens when walked into
	tOpen      = '\'' // an open door
	tStairs    = '>'
	tWater     = '~' // deep water: blocks the way, not the sight
	tTrap      = 'T' // a trap nobody found yet: drawn as floor
	tFoundTrap = '^'
)

type pos struct{ X, Y int }

func (p pos) in() bool   { return p.X >= 0 && p.X < W && p.Y >= 0 && p.Y < H }
func (p pos) i() int     { return p.Y*W + p.X }
func at(i int) pos       { return pos{i % W, i / W} }
func abs(a int) int      { return max(a, -a) }
func dist(a, b pos) int  { return max(abs(a.X-b.X), abs(a.Y-b.Y)) } // king steps
func near(a, b pos) bool { return dist(a, b) == 1 }

type rect struct{ X, Y, W, H int } // the floor inside a room

func (r rect) has(p pos) bool { return p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H }
func (r rect) centre() pos    { return pos{r.X + r.W/2, r.Y + r.H/2} }

// walkable: the hero and the foes can stand here.
func walkable(t byte) bool {
	return t == tFloor || t == tOpen || t == tStairs || t == tTrap || t == tFoundTrap || t == tDoor
}

// clear: sight passes.
func clear(t byte) bool { return t != tWall && t != tDoor }

// level is a new level, made only from the dungeon number and the depth.
type level struct {
	tiles  []byte
	rooms  []rect
	start  pos
	stairs pos // the stairs down; on the last depth the place of the heart stone
	items  []Item
	foes   []Foe
}

func levelRand(seed, depth int) *rand.Rand {
	return kit.Rand(uint64(seed), uint64(depth)*7919+0x6465)
}

// makeLevel draws rooms, joins them with corridors to one tree and one loop, sets doors, pools, traps, the
// stairs, the things and the foes. Every walkable tile is reachable from the start (gen_test.go checks it).
func makeLevel(seed, depth, diff int) level {
	rnd := levelRand(seed, depth)
	t := make([]byte, W*H)
	for i := range t {
		t[i] = tWall
	}
	var rooms []rect
	want := 5 + rnd.IntN(3)
	for try := 0; try < 400 && len(rooms) < want; try++ {
		r := rect{W: 3 + rnd.IntN(4), H: 3 + rnd.IntN(3)}
		r.X = 1 + rnd.IntN(W-1-r.W)
		r.Y = 1 + rnd.IntN(H-1-r.H)
		ok := true
		for _, o := range rooms {
			if r.X <= o.X+o.W && o.X <= r.X+r.W && r.Y <= o.Y+o.H && o.Y <= r.Y+r.H {
				ok = false // too close: rooms keep one wall between them
				break
			}
		}
		if ok {
			rooms = append(rooms, r)
		}
	}
	for _, r := range rooms {
		for y := r.Y; y < r.Y+r.H; y++ {
			for x := r.X; x < r.X+r.W; x++ {
				t[pos{x, y}.i()] = tFloor
			}
		}
	}
	dig := func(a, b pos) {
		p := a
		hFirst := rnd.IntN(2) == 0
		step := func(horizontal bool) {
			for {
				if horizontal && p.X == b.X || !horizontal && p.Y == b.Y {
					return
				}
				if horizontal {
					p.X += sign(b.X - p.X)
				} else {
					p.Y += sign(b.Y - p.Y)
				}
				if t[p.i()] == tWall {
					t[p.i()] = tFloor
				}
			}
		}
		step(hFirst)
		step(!hFirst)
	}
	// Each room joins the nearest room before it: a tree. One more corridor makes a loop.
	for i := 1; i < len(rooms); i++ {
		best := 0
		for j := 1; j < i; j++ {
			if dist(rooms[i].centre(), rooms[j].centre()) < dist(rooms[i].centre(), rooms[best].centre()) {
				best = j
			}
		}
		dig(rooms[i].centre(), rooms[best].centre())
	}
	if len(rooms) > 3 {
		a, b := rnd.IntN(len(rooms)), rnd.IntN(len(rooms))
		if a != b {
			dig(rooms[a].centre(), rooms[b].centre())
		}
	}
	inRoom := func(p pos) bool {
		for _, r := range rooms {
			if r.has(p) {
				return true
			}
		}
		return false
	}
	get := func(x, y int) byte {
		p := pos{x, y}
		if !p.in() {
			return tWall
		}
		return t[p.i()]
	}
	// Doors: a corridor tile in a gap of a room's wall, with wall on two opposite sides.
	for i := range t {
		p := at(i)
		if t[i] != tFloor || inRoom(p) {
			continue
		}
		touches := inRoom(pos{p.X + 1, p.Y}) || inRoom(pos{p.X - 1, p.Y}) || inRoom(pos{p.X, p.Y + 1}) || inRoom(pos{p.X, p.Y - 1})
		gapH := get(p.X-1, p.Y) == tWall && get(p.X+1, p.Y) == tWall && get(p.X, p.Y-1) != tWall && get(p.X, p.Y+1) != tWall
		gapV := get(p.X, p.Y-1) == tWall && get(p.X, p.Y+1) == tWall && get(p.X-1, p.Y) != tWall && get(p.X+1, p.Y) != tWall
		if touches && (gapH || gapV) && rnd.IntN(2) == 0 {
			t[i] = tDoor
		}
	}
	// Pools in some larger rooms, one tile off every wall, so the room's edge stays a way round.
	for _, r := range rooms {
		if r.W >= 4 && r.H >= 4 && rnd.IntN(10) < 3 {
			px, py := r.X+1+rnd.IntN(r.W-3), r.Y+1+rnd.IntN(r.H-3)
			for _, q := range []pos{{px, py}, {px + 1, py}, {px, py + 1}, {px + 1, py + 1}} {
				if q.X < r.X+r.W-1 && q.Y < r.Y+r.H-1 {
					t[q.i()] = tWater
				}
			}
		}
	}
	lv := level{tiles: t, rooms: rooms}
	lv.start = freeIn(rnd, t, rooms[0], nil)
	// The stairs (or the heart stone) go in the room farthest from the start.
	d := steps(t, lv.start, true)
	far, farD := 0, -1
	for k, r := range rooms {
		near := -1 // the steps to the room's nearest floor tile
		for y := r.Y; y < r.Y+r.H; y++ {
			for x := r.X; x < r.X+r.W; x++ {
				if v := d[pos{x, y}.i()]; v >= 0 && (near < 0 || v < near) {
					near = v
				}
			}
		}
		if near > farD {
			far, farD = k, near
		}
	}
	lv.stairs = freeIn(rnd, t, rooms[far], []pos{lv.start})
	if depth < Depths {
		t[lv.stairs.i()] = tStairs
	}
	taken := []pos{lv.start, lv.stairs}
	isTaken := func(p pos) bool {
		for _, q := range taken {
			if q == p {
				return true
			}
		}
		return false
	}
	if depth == Depths {
		lv.items = append(lv.items, Item{Kind: "stone", X: lv.stairs.X, Y: lv.stairs.Y})
		// The keeper sleeps on the floor tile nearest the stone.
		ds := steps(t, lv.stairs, true)
		best := -1
		for i := range t {
			if t[i] == tFloor && ds[i] > 0 && !isTaken(at(i)) && (best < 0 || ds[i] < ds[best]) {
				best = i
			}
		}
		if best >= 0 {
			lv.foes = append(lv.foes, newFoe(keeper, at(best), diff, false))
			taken = append(taken, at(best))
		}
	}
	// Traps: hidden, on corridor tiles.
	var corridor []pos
	for i := range t {
		if t[i] == tFloor && !inRoom(at(i)) && dist(at(i), lv.start) > 2 {
			corridor = append(corridor, at(i))
		}
	}
	for k := 0; k < 1+depth/3 && len(corridor) > 0; k++ {
		p := corridor[rnd.IntN(len(corridor))]
		if t[p.i()] == tFloor {
			t[p.i()] = tTrap
		}
	}
	place := func(avoidStart int) (pos, bool) {
		for try := 0; try < 200; try++ {
			r := rooms[rnd.IntN(len(rooms))]
			p := pos{r.X + rnd.IntN(r.W), r.Y + rnd.IntN(r.H)}
			if t[p.i()] == tFloor && !isTaken(p) && dist(p, lv.start) >= avoidStart {
				taken = append(taken, p)
				return p, true
			}
		}
		return pos{}, false
	}
	// Things: the sure ones of this depth, then a few by chance.
	kinds := []string{}
	switch depth {
	case 2, 5:
		kinds = append(kinds, "shield")
	case 3, 6:
		kinds = append(kinds, "blade")
	}
	for k := 0; k < potionsPer[diff]; k++ {
		kinds = append(kinds, "potion")
	}
	for k := 0; k < 2; k++ {
		kinds = append(kinds, "gold")
	}
	extra := []string{"potion", "spark", "spark", "light", "gold"}
	for k := 0; k < 1+rnd.IntN(2); k++ {
		kinds = append(kinds, extra[rnd.IntN(len(extra))])
	}
	for _, k := range kinds {
		if p, ok := place(1); ok {
			lv.items = append(lv.items, Item{Kind: k, X: p.X, Y: p.Y})
		}
	}
	// Foes, asleep, away from the start.
	n := foesPer(depth, diff)
	for k := 0; k < n; k++ {
		if p, ok := place(5); ok {
			lv.foes = append(lv.foes, newFoe(pickFoe(rnd, depth), p, diff, false))
		}
	}
	return lv
}

func sign(a int) int {
	switch {
	case a > 0:
		return 1
	case a < 0:
		return -1
	}
	return 0
}

// around lists the eight tiles round p.
func around(p pos) []pos {
	return []pos{{p.X - 1, p.Y}, {p.X + 1, p.Y}, {p.X, p.Y - 1}, {p.X, p.Y + 1},
		{p.X - 1, p.Y - 1}, {p.X + 1, p.Y - 1}, {p.X - 1, p.Y + 1}, {p.X + 1, p.Y + 1}}
}

// freeIn picks a floor tile of a room that is not one of the given ones.
func freeIn(rnd *rand.Rand, t []byte, r rect, not []pos) pos {
	var free []pos
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			p := pos{x, y}
			ok := t[p.i()] == tFloor
			for _, q := range not {
				ok = ok && q != p
			}
			if ok {
				free = append(free, p)
			}
		}
	}
	if len(free) == 0 {
		return r.centre()
	}
	return free[rnd.IntN(len(free))]
}

// canStep: a step from a to the neighbour b. A diagonal step may not cut the corner of a wall or a door,
// and never leads into or out of a doorway, open or closed.
func canStep(t []byte, a, b pos) bool {
	if !b.in() || !near(a, b) || !walkable(t[b.i()]) {
		return false
	}
	if a.X != b.X && a.Y != b.Y {
		door := func(k byte) bool { return k == tDoor || k == tOpen }
		if door(t[a.i()]) || door(t[b.i()]) {
			return false
		}
		for _, c := range []pos{{a.X, b.Y}, {b.X, a.Y}} {
			if k := t[c.i()]; k == tWall || door(k) {
				return false
			}
		}
	}
	return true
}

// steps counts the steps from p to every tile (-1: no way). With doors true, closed doors count as a way.
func steps(t []byte, p pos, doors bool) []int {
	d := make([]int, W*H)
	for i := range d {
		d[i] = -1
	}
	d[p.i()] = 0
	q := []pos{p}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, n := range around(c) {
			if !n.in() || d[n.i()] >= 0 || !canStep(t, c, n) || !doors && t[n.i()] == tDoor {
				continue
			}
			d[n.i()] = d[c.i()] + 1
			q = append(q, n)
		}
	}
	return d
}
