package mystery

import (
	"math/bits"
	"slices"
	"testing"

	"gamespaper/kit"
)

// brute counts the possible deals for what a place knows in the plainest way, without the solver: every
// answer, then every way to deal the other cards to the other seats, each checked against the whole log.
// u: for each card the places it has in some deal. Only for three seats: about 35 000 deals at most.
func brute(k *know) (u poss, n int) {
	var free []int
	for c := range nCards {
		if !slices.Contains(k.Hand, c) && !slices.Contains(k.Open, c) {
			free = append(free, c)
		}
	}
	var loc world
	for c := range loc {
		loc[c] = -1
	}
	for _, c := range k.Hand {
		loc[c] = int8(k.Me)
	}
	var room [maxPlaces]int
	for p := range k.P {
		if p != k.Me {
			room[p] = k.H
		}
	}
	check := func() bool {
		for _, e := range k.Log {
			if !e.question() {
				if loc[e.Guess[0]] == maxPlaces && loc[e.Guess[1]] == maxPlaces && loc[e.Guess[2]] == maxPlaces {
					return false
				}
				continue
			}
			n := 0
			for _, c := range e.Ask {
				if int(loc[c]) == e.To {
					n++
				}
			}
			if n != e.Count || (e.Shown >= 0 && int(loc[e.Shown]) != e.To) {
				return false
			}
		}
		return true
	}
	var deal func(i int, rest []int)
	deal = func(i int, rest []int) {
		if i == len(rest) {
			if check() {
				n++
				for c, at := range loc {
					if at >= 0 {
						u[c] |= 1 << at
					}
				}
			}
			return
		}
		for p := range k.P {
			if room[p] > 0 {
				room[p]--
				loc[rest[i]] = int8(p)
				deal(i+1, rest)
				loc[rest[i]] = -1
				room[p]++
			}
		}
	}
	for _, a := range free {
		for _, b := range free {
			for _, c := range free {
				if kindOf(a) != 0 || kindOf(b) != 1 || kindOf(c) != 2 {
					continue
				}
				loc[a], loc[b], loc[c] = maxPlaces, maxPlaces, maxPlaces
				rest := []int{}
				for _, x := range free {
					if x != a && x != b && x != c {
						rest = append(rest, x)
					}
				}
				deal(0, rest)
				loc[a], loc[b], loc[c] = -1, -1, -1
			}
		}
	}
	return u, n
}

// truthOf: where every card really is.
func truthOf(g *state) world {
	var w world
	for c := range nCards {
		w[c] = -1
		if p := g.holder(c); p >= 0 {
			w[c] = int8(p)
		}
	}
	for _, c := range g.Key {
		w[c] = maxPlaces
	}
	return w
}

// eachState plays games of tablet seats at mixed levels and calls f before every turn.
func eachState(t *testing.T, places, games int, f func(g *state)) {
	t.Helper()
	for i := range games {
		lv := []int{1 + i%3, 1 + (i+1)%3, 1 + (i+2)%3, 1 + i%2}[:places]
		tb := newTable(t, places, lv, uint64(1000+i))
		tb.g.Start = i % places
		tb.g.reset()
		for j := 0; !tb.g.over(); j++ {
			f(tb.g)
			tb.turn(t, uint64(i*1000+j))
		}
		f(tb.g)
	}
}

// TestSheetNeverWrong: what the sheet fills in is true, and never more than the place can know: every fact is
// also true in every deal that fits what it knows (the solver's full walk and, with three seats, the plain
// count above). The solver and the plain count agree on the deals.
func TestSheetNeverWrong(t *testing.T) {
	games := 60
	if testing.Short() {
		games = 10
	}
	states, exact4 := 0, 0
	for _, places := range []int{3, 4} {
		eachState(t, places, games, func(g *state) {
			truth := truthOf(g)
			for p := range places {
				k := g.knowFor(p)
				m, ok := k.deduce(k.start(), true)
				if !ok {
					t.Fatalf("place %d: the facts clash", p)
				}
				for c := range nCards {
					if truth[c] >= 0 && m[c]&(1<<truth[c]) == 0 {
						t.Fatalf("place %d: card %s is at %d, the sheet says not (%05b)", p, names[c], truth[c], m[c])
					}
				}
				u, n, done := k.exact(k.start(), 2_000_000)
				if !done {
					continue
				}
				if places == 4 {
					exact4++
				}
				for c := range nCards {
					if u[c]&^m[c] != 0 {
						t.Fatalf("place %d: card %s may be at %05b, the sheet rules out some (%05b)", p, names[c], u[c], m[c])
					}
				}
				u2, n2, _ := k.exact(m, 2_000_000)
				if n2 != n || u2 != u {
					t.Fatalf("place %d: the deduced masks lose deals: %d to %d", p, n, n2)
				}
				if places == 3 {
					ub, nb := brute(&k)
					if nb != n || ub != u {
						t.Fatalf("place %d: solver %d deals, plain count %d", p, n, nb)
					}
				}
				states++
			}
		})
	}
	t.Logf("%d states checked against every possible deal (%d with four seats)", states, exact4)
}

// TestSheetView: the filled-in cells of the view are the deduced facts, counted from the seat.
func TestSheetView(t *testing.T) {
	eachState(t, 4, 8, func(g *state) {
		truth := truthOf(g)
		v := viewOf(t, g, 0)
		for c, row := range v.Sheet {
			for rel, x := range row {
				p := rel % g.Places
				switch x {
				case 4:
					if int(truth[c]) != p {
						t.Fatalf("%s: holds at %d, is at %d", names[c], p, truth[c])
					}
				case 5:
					if int(truth[c]) == p {
						t.Fatalf("%s: not at %d, is there", names[c], p)
					}
				}
			}
		}
	})
}

// TestHardSureMeansRight: before the last two rounds the hard level names an answer only when one is left in
// every deal, so it is right.
func TestHardSureMeansRight(t *testing.T) {
	for i := range 40 {
		tb := newTable(t, 4, []int{3, 3, 3, 3}, uint64(500+i))
		for !tb.g.over() {
			p := tb.g.d.turn
			k := tb.g.knowFor(p)
			if k.Turns+2*k.P < tide*k.P {
				m := decide(k, 3, kit.Rand(uint64(i), 1), nil)
				if m.guess != nil && !tb.g.right(m.guess) {
					t.Fatalf("sure and wrong: %v", m.guess)
				}
			}
			tb.turn(t, uint64(i*100+tb.g.d.turns))
		}
	}
}

// TestDeduceFixesSingles: a card with one place left on a sheet is that place's, also for the answer.
func TestDeduceFixesSingles(t *testing.T) {
	eachState(t, 3, 5, func(g *state) {
		k := g.knowFor(0)
		m, _ := k.deduce(k.start(), true)
		for kd := range kinds {
			n := 0
			for c := firsts[kd]; c < firsts[kd+1]; c++ {
				if m[c]&ansBit != 0 {
					n++
				}
			}
			if n == 1 {
				for c := firsts[kd]; c < firsts[kd+1]; c++ {
					if m[c]&ansBit != 0 && bits.OnesCount8(m[c]) != 1 {
						t.Fatalf("%s: the last answer card of its kind is not fixed", names[c])
					}
				}
			}
		}
	})
}
