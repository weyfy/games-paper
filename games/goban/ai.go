package goban

import (
	"context"
	"math/rand/v2"
)

// The tablet's player, on the 9x9 board only: a tree search over random games played to the end (Monte Carlo
// tree search with all-moves-as-first values, own code). Its work is counted in playouts, not in time: at level L it
// plays budget[L] random games for one move, then stops. The playouts use a fast board with simple ko only; the
// moves at the root are checked with the real rules (positional superko), so the move it picks is always legal.
//
// It passes when it has no move but filling its own eyes; when the board is settled (settledBoard); or when the
// player passed and the count already gives the tablet the game, or no move can still win it. The same playouts guess the
// dead stones for the count; the player can change the marks before Done.

const (
	bs   = 9      // the only board the tablet plays
	bw   = bs + 2 // with a border
	bn   = bw * bw
	rim  = 3 // a border point on the fast board
	none = 0 // no point (a pass) on the fast board
)

// budget: the playouts per move at each level. Measured here and assumed ten times slower on the tablet: see
// TestBudgetTime.
var budget = [...]int{0, 100, 1600, 5000}

// slip: the share of moves level 1 picks at random among its legal moves instead of its best, so a child can win
// (TestChildCanWin).
var slip = [...]float64{0, 0.5, 0, 0}

const (
	agree    = 0.65 // settledBoard: the playouts' share that must agree with the board
	hopeless = 0.1  // after the player's pass, a best move that wins fewer playouts than this: the tablet passes
	raveBias = 0.02 // how soon the tree trusts a move's own result over its all-moves-as-first value
	countRun = 600  // playouts that guess the dead stones when the player's pass ends the game
)

var dirs = [4]int{-bw, bw, -1, 1}
var diags = [4]int{-bw - 1, -bw + 1, bw - 1, bw + 1}

// fboard is the fast board: chains as rings of stones with pseudo-liberties (each stone-to-empty contact counts
// once), and the list of empty points.
type fboard struct {
	c    [bn]int8 // 0 empty, 1 black, 2 white, rim
	head [bn]int16
	next [bn]int16
	libs [bn]int16 // at the chain's head
	size [bn]int16 // at the chain's head
	emp  [bn]int16 // the empty points
	at   [bn]int16 // the place of an empty point in emp
	ne   int
	ko   int // the point simple ko forbids, or none
}

func fp(p int) int { return (p/bs+1)*bw + p%bs + 1 } // a point of the game to the fast board
func gp(q int) int { return (q/bw-1)*bs + q%bw - 1 } // and back

func newBoard(cells []int8) *fboard {
	b := &fboard{}
	for q := range b.c {
		b.c[q] = rim
	}
	for p := range cells {
		b.c[fp(p)] = 0
		b.addEmpty(fp(p))
	}
	for p, v := range cells {
		if v != 0 {
			b.put(fp(p), v) // a real position has no chain without liberties: no capture here
		}
	}
	return b
}

func (b *fboard) addEmpty(q int) {
	b.at[q] = int16(b.ne)
	b.emp[b.ne] = int16(q)
	b.ne++
}

func (b *fboard) delEmpty(q int) {
	i := b.at[q]
	b.ne--
	last := b.emp[b.ne]
	b.emp[i] = last
	b.at[last] = i
}

// put places a stone and joins it to its chains; no capture.
func (b *fboard) put(q int, col int8) {
	b.delEmpty(q)
	b.c[q] = col
	b.head[q], b.next[q], b.size[q], b.libs[q] = int16(q), int16(q), 1, 0
	for _, d := range dirs {
		switch r := q + d; b.c[r] {
		case 0:
			b.libs[q]++
		case 1, 2:
			b.libs[b.head[r]]--
		}
	}
	for _, d := range dirs {
		if r := q + d; b.c[r] == col && b.head[r] != b.head[q] {
			b.merge(int(b.head[q]), int(b.head[r]))
		}
	}
}

func (b *fboard) merge(a, h int) {
	if b.size[a] > b.size[h] {
		a, h = h, a
	}
	for s := a; ; {
		b.head[s] = int16(h)
		if s = int(b.next[s]); s == a {
			break
		}
	}
	b.next[a], b.next[h] = b.next[h], b.next[a]
	b.size[h] += b.size[a]
	b.libs[h] += b.libs[a]
}

// play places a legal stone, captures and sets the ko point.
func (b *fboard) play(q int, col int8) {
	b.put(q, col)
	took, one := 0, none
	for _, d := range dirs {
		if r := q + d; b.c[r] == 3-col && b.libs[b.head[r]] == 0 {
			h := int(b.head[r])
			took += int(b.size[h])
			one = r
			b.remove(h)
		}
	}
	b.ko = none
	if h := b.head[q]; took == 1 && b.size[h] == 1 && b.libs[h] == 1 {
		b.ko = one
	}
}

func (b *fboard) remove(h int) {
	for s := h; ; {
		b.c[s] = 0
		b.addEmpty(s)
		if s = int(b.next[s]); s == h {
			break
		}
	}
	for s := h; ; {
		for _, d := range dirs {
			if r := s + d; b.c[r] == 1 || b.c[r] == 2 {
				b.libs[b.head[r]]++
			}
		}
		if s = int(b.next[s]); s == h {
			break
		}
	}
}

// touch counts the contacts of point q with the chain of head h.
func (b *fboard) touch(q int, h int16) int16 {
	n := int16(0)
	for _, d := range dirs {
		if r := q + d; (b.c[r] == 1 || b.c[r] == 2) && b.head[r] == h {
			n++
		}
	}
	return n
}

// legal: q is empty, not the ko point, and the stone has a liberty or captures (simple ko only).
func (b *fboard) legal(q int, col int8) bool {
	if b.c[q] != 0 || q == b.ko {
		return false
	}
	for _, d := range dirs {
		if b.c[q+d] == 0 {
			return true
		}
	}
	for _, d := range dirs {
		r := q + d
		c := b.c[r]
		if c != 1 && c != 2 {
			continue
		}
		h := b.head[r]
		n := b.touch(q, h)
		if c == col && b.libs[h] > n || c != col && b.libs[h] == n {
			return true
		}
	}
	return false
}

// eye: q is surrounded by col and holds at most one enemy corner, none at the edge. Playouts do not fill these.
func (b *fboard) eye(q int, col int8) bool {
	for _, d := range dirs {
		if c := b.c[q+d]; c != col && c != rim {
			return false
		}
	}
	enemy, edge := 0, false
	for _, d := range diags {
		switch b.c[q+d] {
		case 3 - col:
			enemy++
		case rim:
			edge = true
		}
	}
	if edge {
		return enemy == 0
	}
	return enemy < 2
}

func (b *fboard) atEdge(q int) bool {
	for _, d := range dirs {
		if b.c[q+d] == rim {
			return true
		}
	}
	return false
}

// room counts the empty points next to q.
func (b *fboard) room(q int) int {
	n := 0
	for _, d := range dirs {
		if b.c[q+d] == 0 {
			n++
		}
	}
	return n
}

// realLibs counts the distinct liberties of the chain at q, up to two.
func (b *fboard) realLibs(q int) (int, int) {
	h := int(b.head[q])
	first := none
	for s := h; ; {
		for _, d := range dirs {
			if r := s + d; b.c[r] == 0 && r != first {
				if first != none {
					return 2, first
				}
				first = r
			}
		}
		if s = int(b.next[s]); s == h {
			break
		}
	}
	if first == none {
		return 0, none
	}
	return 1, first
}

// pick chooses a playout move for col: a capture of the chain just played when it has one liberty; else an
// escape of a chain of col next to it that has one liberty, when the escape point has room; else a random legal
// point that is not col's own eye; none for a pass.
func (b *fboard) pick(col int8, last int, rnd *rand.Rand) int {
	if last != none && b.c[last] == 3-col {
		if n, lib := b.realLibs(last); n == 1 && b.legal(lib, col) {
			return lib
		}
		for _, d := range dirs {
			if r := last + d; b.c[r] == col {
				if n, lib := b.realLibs(r); n == 1 && b.room(lib) >= 2 && b.legal(lib, col) {
					return lib
				}
			}
		}
	}
	if b.ne == 0 {
		return none
	}
	i := rnd.IntN(b.ne)
	for k := 0; k < b.ne; k++ {
		q := int(b.emp[(i+k)%b.ne])
		if !b.eye(q, col) && b.legal(q, col) {
			return q
		}
	}
	return none
}

// playout plays random moves to the end and returns black's score minus white's, komi included. first records the
// colour that played each point first.
func (b *fboard) playout(col int8, last int, rnd *rand.Rand, first *[bn]int8) float64 {
	passes := 0
	for moves := 0; moves < 3*bs*bs && passes < 2; moves++ {
		q := b.pick(col, last, rnd)
		if q == none {
			passes++
		} else {
			passes = 0
			b.play(q, col)
			if first[q] == 0 {
				first[q] = col
			}
		}
		last = q
		col = 3 - col
	}
	return b.score()
}

// owner: the colour of a stone, or of an empty point all of whose neighbours are one colour; else 0.
func (b *fboard) owner(q int) int8 {
	if c := b.c[q]; c != 0 {
		return c
	}
	var seen int8
	for _, d := range dirs {
		switch c := b.c[q+d]; c {
		case 1, 2:
			if seen != 0 && seen != c {
				return 0
			}
			seen = c
		}
	}
	return seen
}

func (b *fboard) score() float64 {
	s := 0
	for p := range bs * bs {
		switch b.owner(fp(p)) {
		case 1:
			s++
		case 2:
			s--
		}
	}
	return float64(s) - komi
}

// ---- the tree ----

type node struct {
	move   int // a point of the fast board
	kids   []node
	n, w   float64 // visits; wins of the colour that played move
	rn, rw float64 // the same, counted whenever that colour played move at any later time of the playout
	open   bool
}

// prior: a start value for a move, as if it had been played ten times: first-line moves are poor while the board
// is open.
func prior(b *fboard, q int, rnd *rand.Rand) (float64, float64) {
	w := 5.0
	if b.atEdge(q) && b.ne > bs*bs-20 {
		w = 3
	}
	return 10, w + rnd.Float64()*0.1
}

func (nd *node) expand(b *fboard, col int8, rnd *rand.Rand) {
	nd.open = true
	for i := 0; i < b.ne; i++ {
		q := int(b.emp[i])
		if !b.eye(q, col) && b.legal(q, col) {
			rn, rw := prior(b, q, rnd)
			nd.kids = append(nd.kids, node{move: q, rn: rn, rw: rw})
		}
	}
}

func (nd *node) choose() *node {
	var best *node
	bv := -1.0
	for i := range nd.kids {
		ch := &nd.kids[i]
		beta := ch.rn / (ch.n + ch.rn + raveBias*ch.n*ch.rn)
		q := 0.0
		if ch.n > 0 {
			q = ch.w / ch.n
		}
		if v := (1-beta)*q + beta*ch.rw/ch.rn; v > bv {
			best, bv = ch, v
		}
	}
	return best
}

// found: what one search returns.
type found struct {
	moves    []int      // points of the game, the most visited first
	rate     float64    // the best move's share of won playouts
	own      [3][bn]int // per colour: the playouts that ended with this point theirs
	playouts int
}

// search runs n playouts from the position of g with g's side to move. The root holds the moves that are legal
// by the real rules and do not fill the mover's own eye.
func search(ctx context.Context, g *state, n int, rnd *rand.Rand) found {
	root := newBoard(g.b)
	col := g.turn
	last := none
	if k := len(g.Moves); k > 0 && g.Moves[k-1] != pass {
		last = fp(g.Moves[k-1])
	}
	top := &node{open: true}
	for p := range g.b {
		q := fp(p)
		if g.b[p] == 0 && !root.eye(q, col) && g.legalAt(p) {
			rn, rw := prior(root, q, rnd)
			top.kids = append(top.kids, node{move: q, rn: rn, rw: rw})
		}
	}
	var f found
	path := make([]*node, 0, 32)
	for i := 0; i < n; i++ {
		if i&63 == 0 && ctx.Err() != nil {
			break
		}
		b := *root
		var first [bn]int8
		path = append(path[:0], top)
		nd, c, l := top, col, last
		for nd.open && len(nd.kids) > 0 {
			ch := nd.choose()
			if !b.legal(ch.move, c) { // cannot happen: the tree's moves come from the same positions
				break
			}
			b.play(ch.move, c)
			if first[ch.move] == 0 {
				first[ch.move] = c
			}
			path = append(path, ch)
			nd, c, l = ch, 3-c, ch.move
			if !nd.open && nd.n >= 2 {
				nd.expand(&b, c, rnd)
			}
		}
		blackWins := b.playout(c, l, rnd, &first) > 0
		for p := range bs * bs {
			f.own[b.owner(fp(p))][fp(p)]++
		}
		won := func(c int8) float64 {
			if (c == 1) == blackWins {
				return 1
			}
			return 0
		}
		mover := col // the colour to move at path[j]
		for j, nd := range path {
			nd.n++
			if j > 0 {
				nd.w += won(3 - mover)
			}
			for k := range nd.kids {
				if ch := &nd.kids[k]; first[ch.move] == mover {
					ch.rn++
					ch.rw += won(mover)
				}
			}
			mover = 3 - mover
		}
		f.playouts++
	}
	order := make([]*node, len(top.kids))
	for i := range top.kids {
		order[i] = &top.kids[i]
	}
	for i := 1; i < len(order); i++ { // by visits, then by value; few kids, an insertion sort
		for j := i; j > 0 && better(order[j], order[j-1]); j-- {
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
	for _, nd := range order {
		f.moves = append(f.moves, gp(nd.move))
	}
	if len(order) > 0 && order[0].n > 0 {
		f.rate = order[0].w / order[0].n
	}
	return f
}

func better(a, b *node) bool {
	if a.n != b.n {
		return a.n > b.n
	}
	return a.rw/a.rn > b.rw/b.rn
}

// dead: the stones whose groups the other colour holds in most playouts.
func (f *found) dead(g *state) []int {
	out := []int{}
	done := make([]bool, len(g.b))
	for p, c := range g.b {
		if c == 0 || done[p] {
			continue
		}
		stones, _ := group(g, g.b, p)
		theirs := 0
		for _, s := range stones {
			done[s] = true
			theirs += f.own[3-c][fp(s)]
		}
		if 2*theirs > len(stones)*f.playouts {
			out = append(out, stones...)
		}
	}
	sortInts(out)
	return out
}

func sortInts(a []int) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

// decide: the tablet's move from a search, or pass, and the dead stones to mark when its pass ends the game.
func decide(g *state, f found, rnd *rand.Rand, lv int) (int, []int) {
	dead := f.dead(g)
	if len(f.moves) == 0 {
		return pass, dead
	}
	if k := len(g.Moves); k > 0 && g.Moves[k-1] == pass {
		t := &state{Size: g.Size, b: g.b, Dead: dead}
		area, _ := t.count()
		if me := int(g.turn); float64(area[me])+komiFor(me) > float64(area[3-me])+komiFor(3-me) || f.rate < hopeless {
			return pass, dead // the player passed, and the count is the tablet's or no move can win
		}
	}
	if settledBoard(g, dead, f) {
		return pass, dead
	}
	if len(f.moves) > 1 && rnd.Float64() < slip[lv] {
		return f.moves[rnd.IntN(len(f.moves))], dead
	}
	return f.moves[0], dead
}

// settledBoard: without the stones the tablet thinks dead, every empty region is surrounded by one colour, no
// group is left with a single liberty, and the playouts agree: each region and each group stays its owner's in
// at least the agree share of them on average. Nothing is left to play for.
func settledBoard(g *state, dead []int, f found) bool {
	if f.playouts == 0 {
		return false
	}
	t := &state{Size: g.Size, b: append([]int8(nil), g.b...)}
	for _, d := range dead {
		t.b[d] = 0
	}
	_, owner := t.count()
	done := make([]bool, len(t.b))
	for p := range t.b {
		if done[p] {
			continue
		}
		var part []int
		if c := t.b[p]; c != 0 {
			stones, libs := group(t, t.b, p)
			if libs < 2 {
				return false
			}
			part = stones
		} else {
			if owner[p] == 0 {
				return false
			}
			part = region(t, p)
		}
		held := 0
		for _, q := range part {
			done[q] = true
			held += f.own[owner[p]][fp(q)]
		}
		if float64(held) < agree*float64(len(part)*f.playouts) {
			return false
		}
	}
	return true
}

// region: the empty points connected to the empty point p.
func region(g *state, p int) []int {
	out, seen := []int{p}, map[int]bool{p: true}
	for i := 0; i < len(out); i++ {
		for _, q := range g.neighbours(out[i]) {
			if g.b[q] == 0 && !seen[q] {
				seen[q] = true
				out = append(out, q)
			}
		}
	}
	return out
}

func komiFor(c int) float64 {
	if c == 2 {
		return komi
	}
	return 0
}

// Think: the tablet's turn on a 9x9 board. It runs only after a move made it the tablet's turn.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != tablet || g.Phase != "play" || int(g.turn) == g.Human {
		return nil
	}
	s, lv, seed, n := g.snap(), g.Level, g.rnd.Uint64(), len(g.Moves)
	return func(ctx context.Context) func() {
		rnd := rand.New(rand.NewPCG(seed, 3))
		f := search(ctx, s, budget[lv], rnd)
		if ctx.Err() != nil {
			return nil
		}
		m, dead := decide(s, f, rnd, lv)
		return func() {
			if len(g.Moves) != n || g.Phase != "play" {
				return
			}
			if m == pass {
				g.passTurn(dead)
				return
			}
			g.play(m)
		}
	}
}

// guessDead: when the player's pass ends a game against the tablet, the tablet marks the stones it thinks dead.
func (g *state) guessDead() []int {
	f := search(context.Background(), g, countRun, rand.New(rand.NewPCG(uint64(len(g.Moves)), 5)))
	return f.dead(g)
}
