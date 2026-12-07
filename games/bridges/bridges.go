// Package bridges is a bridge puzzle (also known as Hashiwokakero): join the islands with straight bridges so
// that each island has as many bridges as its number, bridges do not cross, at most two join the same pair,
// and every island connects to every other. The generator builds a solution first, so every puzzle solves.
// A puzzle can have more than one solution; any that meets the rules counts.
package bridges

import (
	"encoding/json"
	"math/rand/v2"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "bridges", Title: "Bridges", Blurb: "Connect the islands: each number tells its bridges.", New: newGame, Load: load}
}

type size struct{ W, H, Islands int }

var sizes = map[string]size{"small": {7, 7, 10}, "medium": {9, 11, 20}, "large": {11, 14, 32}}

const maxUndo = 1000

// Island is one numbered circle.
type Island struct {
	X int `json:"x"`
	Y int `json:"y"`
	N int `json:"n"`
}

// Link is a bridge (one or two lanes) between islands A < B.
type Link struct {
	A int `json:"a"`
	B int `json:"b"`
	C int `json:"c"`
}

type state struct {
	Size    string   `json:"size"`
	W       int      `json:"w"`
	H       int      `json:"h"`
	Islands []Island `json:"islands"`
	Sol     []Link   `json:"sol"`
	Links   []Link   `json:"links"`
	Undo    [][]Link `json:"undo"`
	Hints   int      `json:"hints,omitempty"`
	at      map[[2]int]int
	hint    []int // the two islands of the last hint, until the next move
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Size string `json:"size"`
	}{Size: "small"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	sz, ok := sizes[o.Size]
	if !ok {
		return nil, kit.Errorf("unknown size")
	}
	g := Generate(rnd, sz)
	g.Size = o.Size
	g.Links = []Link{}
	return g, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	sz, ok := sizes[g.Size]
	if !ok || g.W != sz.W || g.H != sz.H || len(g.Islands) < 2 || len(g.Islands) > sz.W*sz.H/2 || len(g.Undo) > maxUndo {
		return nil, kit.Errorf("bad size")
	}
	g.at = map[[2]int]int{}
	for i, is := range g.Islands {
		if is.X < 0 || is.X >= g.W || is.Y < 0 || is.Y >= g.H || is.N < 1 || is.N > 8 {
			return nil, kit.Errorf("bad island")
		}
		if _, dup := g.at[[2]int{is.X, is.Y}]; dup {
			return nil, kit.Errorf("two islands in one place")
		}
		g.at[[2]int{is.X, is.Y}] = i
	}
	if err := g.validLinks(g.Sol); err != nil {
		return nil, err
	}
	if !g.solvedBy(g.Sol) {
		return nil, kit.Errorf("the stored solution does not solve the puzzle")
	}
	if err := g.validLinks(g.Links); err != nil {
		return nil, err
	}
	for _, u := range g.Undo {
		if err := g.validLinks(u); err != nil {
			return nil, err
		}
	}
	if g.Links == nil {
		g.Links = []Link{}
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// neighbour is the first island from island i in direction (dx, dy), or -1.
func (g *state) neighbour(i, dx, dy int) int {
	x, y := g.Islands[i].X+dx, g.Islands[i].Y+dy
	for x >= 0 && x < g.W && y >= 0 && y < g.H {
		if j, ok := g.at[[2]int{x, y}]; ok {
			return j
		}
		x, y = x+dx, y+dy
	}
	return -1
}

func (g *state) neighbours(a, b int) bool {
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if g.neighbour(a, d[0], d[1]) == b {
			return true
		}
	}
	return false
}

// crosses: a horizontal and a vertical bridge meet strictly between their ends.
func (g *state) crosses(l, m Link) bool {
	a1, b1, a2, b2 := g.Islands[l.A], g.Islands[l.B], g.Islands[m.A], g.Islands[m.B]
	h1, h2 := a1.Y == b1.Y, a2.Y == b2.Y
	if h1 == h2 {
		return false
	}
	if !h1 {
		a1, b1, a2, b2 = a2, b2, a1, b1
	}
	// a1-b1 horizontal at y = a1.Y; a2-b2 vertical at x = a2.X.
	return min(a1.X, b1.X) < a2.X && a2.X < max(a1.X, b1.X) && min(a2.Y, b2.Y) < a1.Y && a1.Y < max(a2.Y, b2.Y)
}

func (g *state) validLinks(ls []Link) error {
	if len(ls) > 4*len(g.Islands) {
		return kit.Errorf("too many bridges")
	}
	seen := map[[2]int]bool{}
	for k, l := range ls {
		if l.A < 0 || l.B >= len(g.Islands) || l.A >= l.B || l.C < 1 || l.C > 2 || !g.neighbours(l.A, l.B) || seen[[2]int{l.A, l.B}] {
			return kit.Errorf("bad bridge")
		}
		seen[[2]int{l.A, l.B}] = true
		for _, m := range ls[:k] {
			if g.crosses(l, m) {
				return kit.Errorf("bridges cross")
			}
		}
	}
	return nil
}

func (g *state) counts(ls []Link) []int {
	c := make([]int, len(g.Islands))
	for _, l := range ls {
		c[l.A] += l.C
		c[l.B] += l.C
	}
	return c
}

func (g *state) solvedBy(ls []Link) bool {
	c := g.counts(ls)
	for i, is := range g.Islands {
		if c[i] != is.N {
			return false
		}
	}
	// All islands joined.
	parent := make([]int, len(g.Islands))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for parent[i] != i {
			i = parent[i]
		}
		return i
	}
	groups := len(g.Islands)
	for _, l := range ls {
		if a, b := find(l.A), find(l.B); a != b {
			parent[a] = b
			groups--
		}
	}
	return groups == 1
}

// Act applies one action. A refused action changes nothing: the mark of the last hint stays.
func (g *state) Act(raw json.RawMessage) error {
	hint := g.hint
	err := g.act(raw)
	if err != nil {
		g.hint = hint
	}
	return err
}

func (g *state) act(raw json.RawMessage) error {
	var a struct {
		Link  *struct{ A, B int } `json:"link"`
		Undo  bool                `json:"undo"`
		Reset bool                `json:"reset"`
		Hint  bool                `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	g.hint = nil
	switch {
	case a.Hint:
		if g.solvedBy(g.Links) {
			return kit.Errorf("the puzzle is solved")
		}
		l, ok := g.nextHint()
		if !ok {
			return kit.Errorf("no hint fits these bridges: take back a bridge first")
		}
		return g.addLane(l.A, l.B, true)
	case a.Undo:
		if len(g.Undo) == 0 {
			return kit.Errorf("nothing to undo")
		}
		g.Links = g.Undo[len(g.Undo)-1]
		g.Undo = g.Undo[:len(g.Undo)-1]
	case a.Reset:
		g.push()
		g.Links = []Link{}
	case a.Link != nil:
		if g.solvedBy(g.Links) {
			return kit.Errorf("the puzzle is solved")
		}
		return g.addLane(a.Link.A, a.Link.B, false)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// addLane: one lane more between islands x and y; a third lane removes the bridge. A hint counts.
func (g *state) addLane(x, y int, hint bool) error {
	if x > y {
		x, y = y, x
	}
	if x < 0 || y >= len(g.Islands) || x == y || !g.neighbours(x, y) {
		return kit.Errorf("a bridge goes straight to the next island")
	}
	next := make([]Link, 0, len(g.Links)+1)
	found := false
	for _, l := range g.Links {
		if l.A == x && l.B == y {
			found = true
			if l.C == 1 {
				next = append(next, Link{x, y, 2})
			}
			continue
		}
		next = append(next, l)
	}
	if !found {
		n := Link{x, y, 1}
		for _, l := range g.Links {
			if g.crosses(n, l) {
				return kit.Errorf("bridges may not cross")
			}
		}
		next = append(next, n)
	}
	g.push()
	g.Links = next
	if hint {
		g.Hints++
		g.hint = []int{x, y}
	}
	return nil
}

// lanes between islands a and b in ls.
func lanes(ls []Link, a, b int) int {
	if a > b {
		a, b = b, a
	}
	for _, l := range ls {
		if l.A == a && l.B == b {
			return l.C
		}
	}
	return 0
}

// canAdd: one more lane between a and b keeps the rules (no third lane, no crossing).
func (g *state) canAdd(a, b int) bool {
	c := lanes(g.Links, a, b)
	if c == 2 || !g.neighbours(a, b) {
		return false
	}
	if c == 1 {
		return true
	}
	n := Link{min(a, b), max(a, b), 1}
	for _, l := range g.Links {
		if g.crosses(n, l) {
			return false
		}
	}
	return true
}

// nextHint: a lane of the stored solution that is still missing and can be drawn now. Islands that are short of
// bridges come first.
func (g *state) nextHint() (Link, bool) {
	for _, l := range g.Sol {
		if lanes(g.Links, l.A, l.B) < l.C && g.canAdd(l.A, l.B) {
			return l, true
		}
	}
	return Link{}, false
}

// targets: the neighbours of island i that can take one more lane from it now.
func (g *state) targets(i int) []int {
	out := []int{}
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if j := g.neighbour(i, d[0], d[1]); j >= 0 && g.canAdd(i, j) {
			out = append(out, j)
		}
	}
	return out
}

// stuck: islands that break a rule or can no longer reach their number: too many bridges, or too few
// with every free lane to a neighbour that still needs bridges counted in.
func (g *state) stuck() []int {
	c := g.counts(g.Links)
	out := []int{}
	for i, is := range g.Islands {
		if c[i] > is.N {
			out = append(out, i)
			continue
		}
		room := 0
		for _, j := range g.targets(i) {
			free := 2 - lanes(g.Links, i, j)
			room += min(free, max(0, g.Islands[j].N-c[j]))
		}
		if c[i]+room < is.N {
			out = append(out, i)
		}
	}
	return out
}

func (g *state) push() {
	g.Undo = append(g.Undo, g.Links)
	if len(g.Undo) > maxUndo {
		g.Undo = g.Undo[1:]
	}
}

type islandView struct {
	X    int   `json:"x"`
	Y    int   `json:"y"`
	N    int   `json:"n"`
	Have int   `json:"have"`
	To   []int `json:"to"` // islands that can take one more lane from this one now
}

type view struct {
	Size    string       `json:"size"`
	W       int          `json:"w"`
	H       int          `json:"h"`
	Islands []islandView `json:"islands"`
	Links   []Link       `json:"links"`
	Solved  bool         `json:"solved"`
	CanUndo bool         `json:"canUndo"`
	Status  string       `json:"status"`
	Stuck   []int        `json:"stuck"` // islands that cannot meet their number any more
	Hint    []int        `json:"hint"`  // the two islands of the last hint, or empty
	Hints   int          `json:"hints"`
}

func (g *state) View() any {
	c := g.counts(g.Links)
	v := view{Size: g.Size, W: g.W, H: g.H, Links: g.Links, Solved: g.solvedBy(g.Links), CanUndo: len(g.Undo) > 0,
		Stuck: g.stuck(), Hint: []int{}, Hints: g.Hints}
	if g.hint != nil {
		v.Hint = g.hint
	}
	full := 0
	for i, is := range g.Islands {
		v.Islands = append(v.Islands, islandView{is.X, is.Y, is.N, c[i], g.targets(i)})
		if c[i] == is.N {
			full++
		}
	}
	switch {
	case v.Solved:
		v.Status = "Solved."
	case len(v.Stuck) > 0:
		v.Status = itoa(len(v.Stuck)) + " island(s) cannot reach their number. Undo or change a bridge."
	case full == len(g.Islands):
		v.Status = "Every number is met, but not every island is connected."
	default:
		v.Status = itoa(full) + " of " + itoa(len(g.Islands)) + " islands full. Again: two lanes. Third time: none."
	}
	return v
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// Generate grows a solution: from a random island, a straight bridge to a new island, again and again.
// Sometimes a bridge joins two islands that exist already, which makes loops.
func Generate(rnd *rand.Rand, sz size) *state {
	for {
		g := &state{W: sz.W, H: sz.H, at: map[[2]int]int{}}
		used := map[[2]int]bool{} // cells under a bridge
		add := func(x, y int) {
			g.at[[2]int{x, y}] = len(g.Islands)
			g.Islands = append(g.Islands, Island{X: x, Y: y})
		}
		free := func(x, y int) bool {
			if x < 0 || x >= g.W || y < 0 || y >= g.H || used[[2]int{x, y}] {
				return false
			}
			_, is := g.at[[2]int{x, y}]
			return !is
		}
		lonely := func(x, y int) bool { // no island next to this cell
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if _, ok := g.at[[2]int{x + d[0], y + d[1]}]; ok {
					return false
				}
			}
			return true
		}
		bridge := func(a, b int) {
			lanes := 1
			if rnd.IntN(10) < 4 {
				lanes = 2
			}
			ia, ib := g.Islands[a], g.Islands[b]
			dx, dy := sign(ib.X-ia.X), sign(ib.Y-ia.Y)
			for x, y := ia.X+dx, ia.Y+dy; x != ib.X || y != ib.Y; x, y = x+dx, y+dy {
				used[[2]int{x, y}] = true
			}
			if a > b {
				a, b = b, a
			}
			g.Sol = append(g.Sol, Link{a, b, lanes})
			g.Islands[a].N += lanes
			g.Islands[b].N += lanes
		}
		add(rnd.IntN(g.W), rnd.IntN(g.H))
		for tries := 0; tries < 5000 && len(g.Islands) < sz.Islands; tries++ {
			i := rnd.IntN(len(g.Islands))
			d := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}[rnd.IntN(4)]
			if g.Islands[i].N > 6 {
				continue
			}
			if rnd.IntN(8) == 0 { // join an existing neighbour
				j := g.neighbour(i, d[0], d[1])
				if j < 0 || g.Islands[j].N > 6 || g.linked(i, j) || !g.clear(i, j, used) {
					continue
				}
				bridge(i, j)
				continue
			}
			l := 2 + rnd.IntN(max(1, min(g.W, g.H)/2))
			ok := true
			x, y := g.Islands[i].X, g.Islands[i].Y
			for s := 1; s < l; s++ {
				if !free(x+d[0]*s, y+d[1]*s) {
					ok = false
					break
				}
			}
			tx, ty := x+d[0]*l, y+d[1]*l
			if !ok || !free(tx, ty) || !lonely(tx, ty) {
				continue
			}
			add(tx, ty)
			bridge(i, len(g.Islands)-1)
		}
		if len(g.Islands) >= sz.Islands*3/4 && g.validLinks(g.Sol) == nil && g.solvedBy(g.Sol) {
			return g
		}
	}
}

func (g *state) linked(a, b int) bool {
	for _, l := range g.Sol {
		if (l.A == a && l.B == b) || (l.A == b && l.B == a) {
			return true
		}
	}
	return false
}

func (g *state) clear(a, b int, used map[[2]int]bool) bool {
	ia, ib := g.Islands[a], g.Islands[b]
	dx, dy := sign(ib.X-ia.X), sign(ib.Y-ia.Y)
	for x, y := ia.X+dx, ia.Y+dy; x != ib.X || y != ib.Y; x, y = x+dx, y+dy {
		if used[[2]int{x, y}] {
			return false
		}
	}
	return true
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}
