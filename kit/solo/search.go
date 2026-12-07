package solo

import (
	"slices"
	"strconv"
	"strings"
)

// Result is what a search found.
type Result int

const (
	Unknown Result = iota // the budget ran out, or the search reached a step it was told to stop at
	Win                   // a way to win: the path
	Dead                  // every table that can be reached was looked at, and none is won
)

// Key is a text that is the same for equal tables: the search looks at each table once.
func Key(t *Table) string {
	var b strings.Builder
	b.Grow(200)
	for _, p := range t.P {
		b.WriteString(strconv.Itoa(p.D))
		for _, c := range p.C {
			b.WriteByte(':')
			b.WriteString(strconv.Itoa(c))
		}
		b.WriteByte('|')
	}
	b.WriteString(strconv.Itoa(t.X))
	return b.String()
}

const maxDepth = 400

type searcher struct {
	k      Kind
	keyer  Keyer
	budget int
	stopAt int // > 0: stop (Unknown) at a table whose Progress is at least this
	seen   map[string]bool
	cut    bool // a branch was cut by the depth limit: the search is not complete
	path   []Move
}

func (s *searcher) key(t *Table) string {
	if s.keyer != nil {
		return s.keyer.Key(t)
	}
	return Key(t)
}

type child struct {
	m Move
	t Table
	v int
}

// dfs looks at t (already counted). It returns Win with s.path filled (in reverse), Unknown to stop the whole
// search, or Dead when no table below t is won.
func (s *searcher) dfs(t *Table, depth int) Result {
	if depth >= maxDepth {
		s.cut = true
		return Dead
	}
	ms := s.k.Moves(t, nil)
	kids := make([]child, 0, len(ms))
	for _, m := range ms {
		c := t.Clone()
		s.k.Apply(&c, m)
		key := s.key(&c)
		if s.seen[key] {
			continue
		}
		s.seen[key] = true
		if s.k.Won(&c) {
			s.path = append(s.path, m)
			return Win
		}
		if s.stopAt > 0 && s.k.Progress(&c) >= s.stopAt {
			return Unknown
		}
		kids = append(kids, child{m, c, s.k.Eval(&c)})
	}
	if len(s.seen) > s.budget {
		return Unknown
	}
	slices.SortStableFunc(kids, func(a, b child) int { return b.v - a.v })
	for i := range kids {
		switch s.dfs(&kids[i].t, depth+1) {
		case Win:
			s.path = append(s.path, kids[i].m)
			return Win
		case Unknown:
			return Unknown
		}
		if len(s.seen) > s.budget {
			return Unknown
		}
	}
	return Dead
}

// Search looks for a way to win from t, at most budget tables deep (a depth-first search, the most promising
// move first, each table once). stopAt > 0 makes it stop with Unknown at a table whose Progress reaches stopAt:
// the dead-end check asks only whether the player can still get on.
func Search(k Kind, t Table, budget, stopAt int) ([]Move, Result) {
	path, r, _ := SearchN(k, t, budget, stopAt)
	return path, r
}

// SearchN is Search, and it also tells how many tables it looked at.
func SearchN(k Kind, t Table, budget, stopAt int) ([]Move, Result, int) {
	if k.Won(&t) {
		return nil, Win, 1
	}
	s := &searcher{k: k, budget: budget, stopAt: stopAt, seen: map[string]bool{}}
	s.keyer, _ = k.(Keyer)
	s.seen[s.key(&t)] = true
	r := s.dfs(&t, 0)
	if r == Win {
		slices.Reverse(s.path)
		return s.path, Win, len(s.seen)
	}
	if r == Dead && s.cut {
		r = Unknown
	}
	return nil, r, len(s.seen)
}
