// Package seabattle is the old pen-and-paper game of hidden fleets. Each side hides ten ships on a grid of
// 10 x 10 and shoots at the other side's grid; a hit lets the shooter shoot again; the side that sinks the
// whole other fleet wins. Ships are straight, and no two ships touch, not even at a corner.
//
// Two ways to play: against the tablet (three levels), or linked, where a game room (room/) gives each of two
// devices its own seat. The same rules run in the tablet helper and in the room (kit.Seated).
package seabattle

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "seabattle", Title: "Sea battle",
		Blurb: "Find the hidden fleet. Against the tablet, two tablets or a browser.",
		New:   newGame, Load: load, CheckView: CheckView, Ways: []string{kit.WayTablet, kit.WayTablets}}
}

// N is the side of a grid; Cells the number of cells.
const (
	N      = 10
	Cells  = N * N
	levels = 3
)

// fleet: the length of each ship, largest first. A ship's number is its place in this list.
var fleet = [...]int{4, 3, 3, 2, 2, 2, 1, 1, 1, 1}

const ships = len(fleet)

// Codes of the other side's grid, as one seat sees it.
const (
	unknown  = 0
	miss     = 1
	hit      = 2
	sunk     = 3
	water    = 4 // next to a sunk ship: no ship can be there
	revealed = 5 // a ship that was never found, shown at the end
)

// Codes of a seat's own grid.
const (
	ownWater = 0
	ownShip  = 1
	ownMiss  = 2
	ownHit   = 3
	ownSunk  = 4
)

type ship struct {
	At  int `json:"at"`  // the first cell (top or left end), -1 when not placed
	Dir int `json:"dir"` // 0 across, 1 down
}

type shot struct {
	S int `json:"s"` // the seat that shot
	N int `json:"n"` // the cell of the other seat's grid
}

type state struct {
	Mode   string    `json:"mode"`  // "tablet" or "linked"
	Level  int       `json:"level"` // 1..3, the tablet's level
	First  int       `json:"first"` // the seat that shoots first
	Fleets [2][]ship `json:"fleets"`
	Ready  [2]bool   `json:"ready"`
	Shots  []shot    `json:"shots"`
	Again  [2]bool   `json:"again"`
	Wins   [2]int    `json:"wins"` // finished rounds before this one
	occ    [2][Cells]int8
	shotAt [2][Cells]bool // shotAt[s][n]: seat s shot at cell n of the other grid
	hits   [2][ships]int  // hits[s][i]: hits on ship i of seat s
	turn   int
	winner int // -1 while the game runs
	rnd    *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
	}{Mode: "tablet", Level: 2}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, rnd: rnd}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	g.round()
	return g, nil
}

// round starts the fleets of a new round. Own fleets keep their places but are not ready.
func (g *state) round() {
	for s := range 2 {
		if len(g.Fleets[s]) != ships {
			g.Fleets[s] = unplaced()
		}
	}
	g.Ready, g.Again, g.Shots = [2]bool{}, [2]bool{}, []shot{}
	if g.Mode == "tablet" {
		g.First = 0
		g.Fleets[1] = randomFleet(g.rnd)
		g.Ready[1] = true
	} else {
		g.First = g.rnd.IntN(2)
	}
	g.rebuild()
}

func unplaced() []ship {
	f := make([]ship, ships)
	for i := range f {
		f[i].At = -1
	}
	return f
}

func (g *state) checkSettings() error {
	if (g.Mode != "tablet" && g.Mode != "linked") || g.Level < 1 || g.Level > levels {
		return kit.Errorf("bad settings")
	}
	return nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	if g.First < 0 || g.First > 1 || len(g.Shots) > 2*Cells || g.Wins[0] < 0 || g.Wins[1] < 0 ||
		g.Wins[0] > 1e6 || g.Wins[1] > 1e6 {
		return nil, kit.Errorf("bad save")
	}
	for s := range 2 {
		if len(g.Fleets[s]) != ships {
			return nil, kit.Errorf("bad fleet")
		}
		for i, sh := range g.Fleets[s] {
			if sh.Dir < 0 || sh.Dir > 1 || sh.At < -1 || sh.At >= Cells {
				return nil, kit.Errorf("bad ship")
			}
			if sh.At >= 0 && !fits(g.Fleets[s], i, sh.At, sh.Dir) {
				return nil, kit.Errorf("ships overlap or touch")
			}
			if sh.At < 0 && g.Ready[s] {
				return nil, kit.Errorf("a ready fleet has a ship missing")
			}
		}
	}
	if g.Mode == "tablet" && (!g.Ready[1] || g.First != 0) {
		return nil, kit.Errorf("bad save")
	}
	shots := g.Shots
	g.Shots = []shot{}
	g.rebuild()
	for _, sh := range shots {
		if err := g.fire(sh.S, sh.N); err != nil {
			return nil, kit.Errorf("bad shot in save: %v", err)
		}
	}
	if (g.Again[0] || g.Again[1]) && g.winner < 0 {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = kit.Rand(uint64(len(shots)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// cellsOf returns the cells of a ship of length l at at in direction dir, or nil if it leaves the grid.
func cellsOf(at, dir, l int) []int {
	if at < 0 || at >= Cells {
		return nil
	}
	r, c := at/N, at%N
	if (dir == 0 && c+l > N) || (dir == 1 && r+l > N) {
		return nil
	}
	out := make([]int, l)
	for k := range l {
		if dir == 0 {
			out[k] = at + k
		} else {
			out[k] = at + k*N
		}
	}
	return out
}

// around calls f for each cell next to n, corners included.
func around(n int, f func(m int)) {
	r, c := n/N, n%N
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			rr, cc := r+dr, c+dc
			if (dr != 0 || dc != 0) && rr >= 0 && rr < N && cc >= 0 && cc < N {
				f(rr*N + cc)
			}
		}
	}
}

// fits tells whether ship i of fl may lie at at, dir: on the grid, and touching no other placed ship.
func fits(fl []ship, i, at, dir int) bool {
	cells := cellsOf(at, dir, fleet[i])
	if cells == nil {
		return false
	}
	var taken [Cells]bool
	for j, sh := range fl {
		if j == i || sh.At < 0 {
			continue
		}
		for _, n := range cellsOf(sh.At, sh.Dir, fleet[j]) {
			taken[n] = true
		}
	}
	for _, n := range cells {
		if taken[n] {
			return false
		}
		bad := false
		around(n, func(m int) { bad = bad || taken[m] })
		if bad {
			return false
		}
	}
	return true
}

// randomFleet places every ship at random. With ten ships on 100 cells a few tries always find room.
func randomFleet(rnd *rand.Rand) []ship {
	for {
		f := unplaced()
		ok := true
		for i := range f {
			placed := false
			for try := 0; try < 200 && !placed; try++ {
				at, dir := rnd.IntN(Cells), rnd.IntN(2)
				if fits(f, i, at, dir) {
					f[i] = ship{at, dir}
					placed = true
				}
			}
			if !placed {
				ok = false
				break
			}
		}
		if ok {
			return f
		}
	}
}

// rebuild makes the derived fields from the fleets and the shots.
func (g *state) rebuild() {
	g.occ = [2][Cells]int8{}
	g.shotAt = [2][Cells]bool{}
	g.hits = [2][ships]int{}
	for s := range 2 {
		for i, sh := range g.Fleets[s] {
			for _, n := range cellsOf(sh.At, sh.Dir, fleet[i]) {
				g.occ[s][n] = int8(i + 1)
			}
		}
	}
	g.turn, g.winner = g.First, -1
	shots := g.Shots
	g.Shots = []shot{}
	for _, sh := range shots {
		g.fire(sh.S, sh.N)
	}
}

func (g *state) playing() bool { return g.Ready[0] && g.Ready[1] && g.winner < 0 }

func (g *state) sunkShip(s, i int) bool { return g.hits[s][i] >= fleet[i] }

// knownWater: a cell of seat s's grid next to one of its sunk ships, which the other side can not hit.
func (g *state) knownWater(s, n int) bool {
	w := false
	around(n, func(m int) {
		if i := g.occ[s][m]; i > 0 && g.sunkShip(s, int(i-1)) {
			w = true
		}
	})
	return w && g.occ[s][n] == 0
}

// fire is one shot of seat s at cell n of the other grid; it checks every rule.
func (g *state) fire(s, n int) error {
	if s < 0 || s > 1 || n < 0 || n >= Cells {
		return kit.Errorf("no such cell")
	}
	if !g.playing() {
		if g.winner >= 0 {
			return kit.Errorf("the game is over")
		}
		return kit.Errorf("the fleets are not ready")
	}
	if g.turn != s {
		return kit.Errorf("wait for your turn")
	}
	o := 1 - s
	if g.shotAt[s][n] {
		return kit.Errorf("you shot there already")
	}
	if g.knownWater(o, n) {
		return kit.Errorf("that cell is next to a sunk ship: no ship can be there")
	}
	g.shotAt[s][n] = true
	g.Shots = append(g.Shots, shot{s, n})
	if i := g.occ[o][n]; i > 0 {
		g.hits[o][i-1]++
		left := false
		for k := range ships {
			left = left || !g.sunkShip(o, k)
		}
		if !left {
			g.winner = s
		}
		return nil // a hit: shoot again
	}
	g.turn = o
	return nil
}

// FirstSeat is the seat that shoots first this round (kit.Starter): the room seats the starting device there.
func (g *state) FirstSeat() int { return g.First }

// Outcome tells the room whether the round is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return g.winner >= 0, g.winner }

func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	type placeAct struct {
		Ship int `json:"ship"`
		At   int `json:"at"`
		Dir  int `json:"dir"`
	}
	var a struct {
		Place  *placeAct `json:"place"`
		Lift   *int      `json:"lift"`
		Turn   *int      `json:"turn"`
		Random bool      `json:"random"`
		Clear  bool      `json:"clear"`
		Ready  bool      `json:"ready"`
		Shot   *int      `json:"shot"`
		Again  bool      `json:"again"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	count := 0
	for _, set := range []bool{a.Place != nil, a.Lift != nil, a.Turn != nil, a.Random, a.Clear, a.Ready, a.Shot != nil, a.Again} {
		if set {
			count++
		}
	}
	if count != 1 {
		return kit.Errorf("unknown action")
	}
	if a.Shot != nil {
		return g.fire(seat, *a.Shot)
	}
	if a.Again {
		if g.winner < 0 {
			return kit.Errorf("the game is not over")
		}
		g.Again[seat] = true
		if g.Mode == "tablet" || g.Again[1-seat] {
			g.Wins[g.winner]++
			first := g.First
			g.round()
			if g.Mode == "linked" {
				g.First = 1 - first // the other side starts the next round
				g.rebuild()
			}
		}
		return nil
	}
	// The rest places the fleet.
	if g.Ready[seat] {
		if g.winner >= 0 || g.playing() {
			return kit.Errorf("the fleets are set")
		}
		return kit.Errorf("your fleet is ready: wait for the other player")
	}
	fl := g.Fleets[seat]
	known := func(i int) error {
		if i < 0 || i >= ships {
			return kit.Errorf("no such ship")
		}
		return nil
	}
	switch {
	case a.Place != nil:
		p := *a.Place
		if err := known(p.Ship); err != nil {
			return err
		}
		if p.Dir < 0 || p.Dir > 1 || p.At < 0 || p.At >= Cells {
			return kit.Errorf("no such cell")
		}
		if !fits(fl, p.Ship, p.At, p.Dir) {
			return kit.Errorf("no room: ships may not touch, not even at a corner")
		}
		fl[p.Ship] = ship{p.At, p.Dir}
	case a.Lift != nil:
		if err := known(*a.Lift); err != nil {
			return err
		}
		fl[*a.Lift] = ship{-1, 0}
	case a.Turn != nil:
		i := *a.Turn
		if err := known(i); err != nil {
			return err
		}
		if fl[i].At < 0 {
			return kit.Errorf("place the ship first")
		}
		if !fits(fl, i, fl[i].At, 1-fl[i].Dir) {
			return kit.Errorf("no room to turn this ship here")
		}
		fl[i].Dir = 1 - fl[i].Dir
	case a.Random:
		g.Fleets[seat] = randomFleet(g.rnd)
	case a.Clear:
		g.Fleets[seat] = unplaced()
	case a.Ready:
		for _, sh := range fl {
			if sh.At < 0 {
				return kit.Errorf("place every ship first")
			}
		}
		g.Ready[seat] = true
	}
	g.rebuild()
	return nil
}

// shotPause is the shortest time the tablet takes for a shot, so a player sees each shot arrive.
var shotPause = 700 * time.Millisecond

// Think: the tablet's shot, in a game against the tablet.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || !g.playing() || g.turn != 1 {
		return nil
	}
	know, left := g.knowledge(1)
	lv, seed, n := g.Level, g.rnd.Uint64(), len(g.Shots)
	return func(ctx context.Context) func() {
		start := time.Now()
		c := Aim(ctx, know, left, lv, kit.Rand(seed, 3))
		if c < 0 || ctx.Err() != nil {
			return nil
		}
		if d := shotPause - time.Since(start); d > 0 {
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-t.C:
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if len(g.Shots) == n {
				g.fire(1, c)
			}
		}
	}
}

// knowledge is what seat s knows of the other grid (codes unknown..water) and the lengths of the ships it
// has not sunk yet.
func (g *state) knowledge(s int) (know [Cells]int8, left []int) {
	o := 1 - s
	for n := range Cells {
		i := g.occ[o][n]
		switch {
		case g.shotAt[s][n] && i > 0 && g.sunkShip(o, int(i-1)):
			know[n] = sunk
		case g.shotAt[s][n] && i > 0:
			know[n] = hit
		case g.shotAt[s][n]:
			know[n] = miss
		case g.knownWater(o, n):
			know[n] = water
		}
	}
	for i := range ships {
		if !g.sunkShip(o, i) {
			left = append(left, fleet[i])
		}
	}
	return know, left
}
