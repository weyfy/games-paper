package wordsteps

import (
	"testing"
	"time"

	"gamespaper/games/wordlists"
	"gamespaper/kit"
)

// plainSearch is the search over words as the game made it up to 0.7.0: each next word made and looked up, with
// the rude words left out as the step graph leaves them out. The step graph must find the same reach and the same
// first way to every word.
func plainSearch(lang string, n int, start string) reach {
	r := reach{dist: map[string]int{start: 0}, from: map[string]string{}}
	q := []string{start}
	for len(q) > 0 {
		w := q[0]
		q = q[1:]
		if r.dist[w] >= maxSteps {
			continue
		}
		for _, x := range next(lang, n, w) {
			if _, seen := r.dist[x]; !seen && !wordlists.IsRude(lang, x) {
				r.dist[x] = r.dist[w] + 1
				r.from[x] = w
				q = append(q, x)
			}
		}
	}
	return r
}

// plainPick is Pick as it was, over plainSearch.
func plainPick(lang string, n int, k uint64) (Ladder, bool) {
	ws := endWords(lang, n)
	m := uint64(len(ws))
	for i := uint64(0); i < m; i++ {
		s := ws[(k+i)%m]
		if !isStep(lang, n, s) || wordlists.IsRude(lang, s) {
			continue
		}
		r := plainSearch(lang, n, s)
		gs := r.goals(lang, n)
		if len(gs) == 0 {
			continue
		}
		g := gs[(k/m)%uint64(len(gs))]
		return Ladder{Start: s, Goal: g, Short: r.dist[g], Way: r.way(g)}, true
	}
	return Ladder{}, false
}

func clearFound() {
	foundMu.Lock()
	foundTab, foundAge, noLadder = map[string]*found{}, nil, map[string][]bool{}
	foundMu.Unlock()
}

// The same ladders as the plain search: the step graph and the table change no ladder. (A ladder whose start, goal
// or shown way held a rude word is new since the rude words left the graph.)
func TestPickAsBefore(t *testing.T) {
	r := kit.Rand(3, 4)
	for _, lang := range []string{"de", "en"} {
		for _, n := range []int{4, 5} {
			ks := []uint64{Daily(lang, n, "2026-12-08"), Daily(lang, n, "2026-12-24"), Daily(lang, n, "2027-01-01")}
			for range 60 {
				ks = append(ks, r.Uint64())
			}
			for i, k := range ks {
				if i == 30 {
					clearFound()
				}
				a, oka := Pick(lang, n, k)
				b, okb := plainPick(lang, n, k)
				if oka != okb || a.Start != b.Start || a.Goal != b.Goal || a.Short != b.Short || len(a.Way) != len(b.Way) {
					t.Fatalf("%s %d k %d: %+v, before %+v", lang, n, k, a, b)
				}
				for j := range a.Way {
					if a.Way[j] != b.Way[j] {
						t.Fatalf("%s %d k %d: way %v, before %v", lang, n, k, a.Way, b.Way)
					}
				}
			}
		}
	}
}

// A second ladder from the same start word runs no search: neither the same ladder again (the ladder of the day
// on a second table) nor another goal of the same start.
func TestSecondLadderFromTheSameStartRunsNoSearch(t *testing.T) {
	clearFound()
	k := Daily("de", 5, "2026-12-08")
	a, _ := Pick("de", 5, k)
	before := searches.Load()
	b, _ := Pick("de", 5, k)
	m := uint64(len(endWords("de", 5)))
	c, _ := Pick("de", 5, k+m) // the same start word, the next goal of it
	if n := searches.Load() - before; n != 0 {
		t.Fatalf("%d searches for ladders from a start searched before", n)
	}
	if a.Start != b.Start || a.Goal != b.Goal || c.Start != a.Start {
		t.Fatalf("ladders %+v, %+v, %+v", a, b, c)
	}
}

// The table keeps at most maxFound searches; its largest entry over every start word bounds its bytes.
func TestFoundTableIsBounded(t *testing.T) {
	clearFound()
	t0 := time.Now()
	largest, at := 0, ""
	for _, lang := range []string{"de", "en"} {
		for _, n := range []int{4, 5} {
			for i, s := range endWords(lang, n) {
				if !isStep(lang, n, s) {
					continue
				}
				if _, f := ladders(lang, n, i, s); f != nil && f.size() > largest {
					largest, at = f.size(), lang+" "+s
				}
			}
		}
	}
	foundMu.Lock()
	kept := len(foundTab)
	foundMu.Unlock()
	if kept > maxFound {
		t.Fatalf("%d entries kept", kept)
	}
	if largest > foundLargest {
		t.Fatalf("the largest entry is %d bytes (%s), more than foundLargest %d", largest, at, foundLargest)
	}
	t.Logf("largest entry %d bytes (%s); the table at most %d bytes; every start searched in %v",
		largest, at, maxFound*largest, time.Since(t0))
	clearFound()
}

// A start word whose search found no goal in range is remembered: a second ask for it runs no search, and a Pick
// that passes over it runs none either.
func TestNoLadderIsRemembered(t *testing.T) {
	clearFound()
	lang, n := "de", 4
	i, s := -1, ""
	for j, w := range endWords(lang, n) {
		if isStep(lang, n, w) && len(search(lang, n, w).goals(lang, n)) == 0 {
			i, s = j, w
			break
		}
	}
	if i < 0 {
		t.Skip("every start word has a goal")
	}
	if _, f := ladders(lang, n, i, s); f != nil {
		t.Fatalf("start %d has goals", i)
	}
	before := searches.Load()
	for range 3 {
		if _, f := ladders(lang, n, i, s); f != nil {
			t.Fatalf("start %d has goals", i)
		}
	}
	if d := searches.Load() - before; d != 0 {
		t.Fatalf("%d searches for a start word known to have no ladder", d)
	}
}
