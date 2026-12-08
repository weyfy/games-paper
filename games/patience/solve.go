package patience

import (
	"encoding/json"
	"hash/fnv"
	"math/rand/v2"
	"sort"
	"strconv"
)

// The solver of "Winnable deals only": a depth-first search over the moves of a deal, with a table of the
// positions it has seen and a cap on the positions it looks at. It plays by the game's rules; a found way is
// turned into the game's own actions (draws and moves), and a test plays them through Act to the end.
//
// Stock and waste are one list, the talon: the waste from bottom to top, then the stock from top to bottom.
// Drawing only moves the place between waste and stock, and turning the waste over sets it to zero, so the order
// of the talon never changes. A talon move names the place of its card; the draws to reach it follow from the
// place now.

// Budgets, in positions looked at: one try of a deal, and all tries of one new game.
const (
	sureBudget = 60_000
	sureTotal  = 400_000
	sureTries  = 40
)

type kState struct {
	tab   [7][]int8
	down  [7]int8
	found [4]int8 // cards home per suit
	talon []int8
	pos   int // the length of the waste: the top of the waste is talon[pos-1]
}

// A kMove: from a pile (0..6) or the talon (7, its card at place q, counted from 1), n cards, to a pile (0..6)
// or a foundation (8 + suit).
type kMove struct {
	from, n, to int8
	q           int
}

const (
	fromTalon = 7
	toFound   = 8
)

func stateOf(d deal) kState {
	var s kState
	for i, t := range d.Tab {
		s.tab[i] = make([]int8, len(t))
		for j, c := range t {
			s.tab[i][j] = int8(c)
		}
		s.down[i] = int8(d.Down[i])
	}
	for i, f := range d.Found {
		s.found[i] = int8(len(f))
	}
	for _, c := range d.Waste {
		s.talon = append(s.talon, int8(c))
	}
	for i := len(d.Stock) - 1; i >= 0; i-- {
		s.talon = append(s.talon, int8(d.Stock[i]))
	}
	s.pos = len(d.Waste)
	return s
}

func (s *kState) clone() kState {
	c := kState{down: s.down, found: s.found, pos: s.pos, talon: append([]int8(nil), s.talon...)}
	for i := range s.tab {
		c.tab[i] = append([]int8(nil), s.tab[i]...)
	}
	return c
}

func (s *kState) home() int {
	n := 0
	for _, f := range s.found {
		n += int(f)
	}
	return n
}

// open: no card faces down and the talon is empty. Then every card can go home: the lowest card of the
// tableau always lies on top of its pile.
func (s *kState) open() bool {
	if len(s.talon) > 0 {
		return false
	}
	for _, d := range s.down {
		if d > 0 {
			return false
		}
	}
	return true
}

func fits8(c, on int8) bool { return fits(int(c), int(on)) }

func (s *kState) homeOK(c int8) bool { return int(s.found[suit(int(c))]) == rank(int(c))-1 }

// safe: a card that no other card needs as a base any more: both suits of the other colour have its rank less one
// at home.
func (s *kState) safe(c int8) bool {
	r := rank(int(c))
	if r <= 2 {
		return true
	}
	if red(int(c)) {
		return int(s.found[0]) >= r-1 && int(s.found[3]) >= r-1
	}
	return int(s.found[1]) >= r-1 && int(s.found[2]) >= r-1
}

// reach lists the talon places whose card can come to the top of the waste, with the draws it takes.
func (s *kState) reach(draw int) (places, draws []int) {
	n := len(s.talon)
	seen := make([]bool, n+1)
	q, steps := s.pos, 0
	for !seen[q] {
		seen[q] = true
		if q > 0 {
			places, draws = append(places, q), append(draws, steps)
		}
		if q == n {
			q = 0
		} else {
			q = min(q+draw, n)
		}
		steps++
	}
	return places, draws
}

func (s *kState) take(from int8, n int) {
	t := s.tab[from][:len(s.tab[from])-n]
	s.tab[from] = t
	if s.down[from] > 0 && int(s.down[from]) >= len(t) {
		s.down[from] = int8(len(t) - 1)
	}
}

// apply plays m on a copy.
func (s *kState) apply(m kMove) kState {
	c := s.clone()
	var cs []int8
	if m.from == fromTalon {
		cs = []int8{c.talon[m.q-1]}
		c.talon = append(c.talon[:m.q-1], c.talon[m.q:]...)
		c.pos = m.q - 1
	} else {
		t := c.tab[m.from]
		cs = append([]int8(nil), t[len(t)-int(m.n):]...)
		c.take(m.from, int(m.n))
	}
	if m.to >= toFound {
		c.found[m.to-toFound]++
	} else {
		c.tab[m.to] = append(c.tab[m.to], cs...)
	}
	return c
}

// auto sends the cards home that no other card needs: from the piles and from the top of the waste.
func (s *kState) auto(path *[]kMove) {
	for again := true; again; {
		again = false
		for i := range s.tab {
			t := s.tab[i]
			if len(t) > 0 && s.homeOK(t[len(t)-1]) && s.safe(t[len(t)-1]) {
				m := kMove{from: int8(i), n: 1, to: toFound + int8(suit(int(t[len(t)-1])))}
				*s = s.apply(m)
				*path = append(*path, m)
				again = true
			}
		}
		if s.pos > 0 {
			c := s.talon[s.pos-1]
			if s.homeOK(c) && s.safe(c) {
				m := kMove{from: fromTalon, n: 1, q: s.pos, to: toFound + int8(suit(int(c)))}
				*s = s.apply(m)
				*path = append(*path, m)
				again = true
			}
		}
	}
}

// moves lists the moves worth trying, the most useful first.
func (s *kState) moves(draw int) []kMove {
	var out []kMove
	// Cards home.
	for i := range s.tab {
		if t := s.tab[i]; len(t) > 0 && s.homeOK(t[len(t)-1]) {
			out = append(out, kMove{from: int8(i), n: 1, to: toFound + int8(suit(int(t[len(t)-1])))})
		}
	}
	// Runs that turn a face-down card up: the piles with the most face-down cards first.
	order := []int{0, 1, 2, 3, 4, 5, 6}
	sort.SliceStable(order, func(a, b int) bool { return s.down[order[a]] > s.down[order[b]] })
	emptyTo := int8(-1)
	for j := range s.tab {
		if len(s.tab[j]) == 0 {
			emptyTo = int8(j)
			break
		}
	}
	for _, i := range order {
		t := s.tab[i]
		if len(t) == 0 || s.down[i] == 0 {
			continue
		}
		run := t[s.down[i]:]
		for j := range s.tab {
			if j != i && len(s.tab[j]) > 0 && fits8(run[0], s.tab[j][len(s.tab[j])-1]) {
				out = append(out, kMove{from: int8(i), n: int8(len(run)), to: int8(j)})
			}
		}
		if emptyTo >= 0 && rank(int(run[0])) == 13 {
			out = append(out, kMove{from: int8(i), n: int8(len(run)), to: emptyTo})
		}
	}
	// Talon cards: home, onto a pile, a king to an empty pile.
	places, _ := s.reach(draw)
	for _, q := range places {
		c := s.talon[q-1]
		if s.homeOK(c) {
			out = append(out, kMove{from: fromTalon, n: 1, q: q, to: toFound + int8(suit(int(c)))})
		}
	}
	for _, q := range places {
		c := s.talon[q-1]
		for j := range s.tab {
			if len(s.tab[j]) > 0 && fits8(c, s.tab[j][len(s.tab[j])-1]) {
				out = append(out, kMove{from: fromTalon, n: 1, q: q, to: int8(j)})
			}
		}
		if emptyTo >= 0 && rank(int(c)) == 13 {
			out = append(out, kMove{from: fromTalon, n: 1, q: q, to: emptyTo})
		}
	}
	// A whole open pile onto another: it frees the place for a king.
	for i := range s.tab {
		t := s.tab[i]
		if len(t) == 0 || s.down[i] > 0 || rank(int(t[0])) == 13 {
			continue
		}
		for j := range s.tab {
			if j != i && len(s.tab[j]) > 0 && fits8(t[0], s.tab[j][len(s.tab[j])-1]) {
				out = append(out, kMove{from: int8(i), n: int8(len(t)), to: int8(j)})
			}
		}
	}
	// Part of a run, when the card it leaves on top can go home.
	for i := range s.tab {
		t := s.tab[i]
		for k := int(s.down[i]) + 1; k < len(t); k++ {
			if !s.homeOK(t[k-1]) {
				continue
			}
			for j := range s.tab {
				if j != i && len(s.tab[j]) > 0 && fits8(t[k], s.tab[j][len(s.tab[j])-1]) {
					out = append(out, kMove{from: int8(i), n: int8(len(t) - k), to: int8(j)})
				}
			}
		}
	}
	return out
}

func (s *kState) key() uint64 {
	h := fnv.New64a()
	b := make([]byte, 0, 80)
	b = append(b, byte(s.found[0]), byte(s.found[1]), byte(s.found[2]), byte(s.found[3]), byte(s.pos), 0xff)
	for _, c := range s.talon {
		b = append(b, byte(c))
	}
	b = append(b, 0xfe)
	// The piles in a fixed order of their first cards: two tables that differ only in the place of a pile are one.
	order := []int{0, 1, 2, 3, 4, 5, 6}
	first := func(i int) int {
		if len(s.tab[i]) == 0 {
			return -1
		}
		return int(s.tab[i][0])
	}
	sort.Slice(order, func(a, b int) bool { return first(order[a]) < first(order[b]) })
	for _, i := range order {
		b = append(b, byte(s.down[i]))
		for _, c := range s.tab[i] {
			b = append(b, byte(c))
		}
		b = append(b, 0xfd)
	}
	h.Write(b)
	return h.Sum64()
}

type solver struct {
	draw   int
	budget int
	nodes  int
	seen   map[uint64]bool
	path   []kMove
}

func (sv *solver) dfs(s kState) bool {
	if s.home() == 52 || s.open() {
		return true
	}
	if sv.nodes >= sv.budget {
		return false
	}
	sv.nodes++
	k := s.key()
	if sv.seen[k] {
		return false
	}
	sv.seen[k] = true
	for _, m := range s.moves(sv.draw) {
		mark := len(sv.path)
		sv.path = append(sv.path, m)
		ns := s.apply(m)
		ns.auto(&sv.path)
		if sv.dfs(ns) {
			return true
		}
		sv.path = sv.path[:mark]
	}
	return false
}

// solve looks for a way to win the deal within budget positions. It returns the way as the game's actions, and
// the positions it looked at.
func solve(d deal, draw, budget int) ([]json.RawMessage, bool, int) {
	sv := &solver{draw: draw, budget: budget, seen: map[uint64]bool{}}
	s := stateOf(d)
	s.auto(&sv.path)
	if !sv.dfs(s) {
		return nil, false, sv.nodes
	}
	return actions(stateOf(d), sv.path, draw), true, sv.nodes
}

// actions turns the moves of a found way into the game's actions; a talon move first draws to its card.
func actions(s kState, path []kMove, draw int) []json.RawMessage {
	var out []json.RawMessage
	place := func(p int8) string {
		if p >= toFound {
			return "f" + strconv.Itoa(int(p-toFound))
		}
		return "t" + strconv.Itoa(int(p))
	}
	for _, m := range path {
		from := "t" + strconv.Itoa(int(m.from))
		if m.from == fromTalon {
			from = "w"
			places, draws := s.reach(draw)
			for k, q := range places {
				if q == m.q {
					for range draws[k] {
						out = append(out, json.RawMessage(`{"draw":true}`))
					}
				}
			}
		}
		b, _ := json.Marshal(map[string]any{"from": from, "n": m.n, "to": place(m.to)})
		out = append(out, b)
		s = s.apply(m)
	}
	if s.home() < 52 {
		out = append(out, json.RawMessage(`{"finish":true}`))
	}
	return out
}

// sureDeal deals at random until the solver wins a deal, within the budgets. proven is false when every try
// ran out: then the last deal stays, and the game says so.
func sureDeal(rnd *rand.Rand, draw int) (d deal, proven bool, spent int) {
	for range sureTries {
		d = dealOf(rnd)
		_, ok, n := solve(d, draw, min(sureBudget, sureTotal-spent))
		spent += n
		if ok {
			return d, true, spent
		}
		if spent >= sureTotal {
			break
		}
	}
	return d, false, spent
}
