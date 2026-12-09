package crosstiles

import (
	"context"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"gamespaper/games/wordlists"
)

// cloneState: a copy of a game that shares no slice the play changes.
func cloneState(g *state) *state {
	h := *g
	h.Racks = [2][]int{slices.Clone(g.Racks[0]), slices.Clone(g.Racks[1])}
	h.Bag = slices.Clone(g.Bag)
	h.Pend = [2][]pend{slices.Clone(g.Pend[0]), slices.Clone(g.Pend[1])}
	h.Lines = slices.Clone(g.Lines)
	return &h
}

var (
	posMu   sync.Mutex
	posMemo = map[string][]*state{}
)

// positionsFor: n positions of lang, each turn of seeded games of a tablet game where both seats play the middle
// level; the same positions on every run. Shared by the tests of this file (do not change them).
func positionsFor(t testing.TB, lang string, n int) []*state {
	t.Helper()
	posMu.Lock()
	defer posMu.Unlock()
	if ps := posMemo[lang]; len(ps) >= n {
		return ps[:n]
	}
	want := max(n, 300)
	var out []*state
	for game := uint64(0); len(out) < want; game++ {
		g := mk(t, `{"mode":"tablet","level":3,"lang":"`+lang+`"}`, 7000+game)
		rnd := rand.New(rand.NewPCG(7000+game, 1))
		for !g.Over && len(out) < want {
			out = append(out, cloneState(g))
			g.apply(g.Turn, choose(g.knowFor(g.Turn), 2, rnd))
		}
	}
	posMemo[lang] = out
	return out[:n]
}

// eachParallel runs f for 0..n-1 on all cores.
func eachParallel(n int, f func(i int)) {
	var wg sync.WaitGroup
	next := make(chan int)
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				f(i)
			}
		}()
	}
	for i := 0; i < n; i++ {
		next <- i
	}
	close(next)
	wg.Wait()
}

func twoBlanks(rack []int) []int {
	r := slices.Clone(rack)
	if len(r) >= 2 {
		r[0], r[1] = blankTile, blankTile
	}
	return r
}

// No move the search keeps holds a word the rude list bars: 300 positions per level and language, the search at
// the level's cap keeping every move it finds. The number of moves left out for a barred word is logged and must
// not be zero over all (the positions do meet barred words).
func TestSearchKeepsNoBarredWord(t *testing.T) {
	n := envN("CROSSTILES_SEARCHPOS", 300)
	dropped := 0
	for _, lang := range []string{"de", "en"} {
		ps := positionsFor(t, lang, n)
		for lv := 1; lv <= levels; lv++ {
			p := levelsTable[lv]
			d := dictOf(lang, p.words)
			var mu sync.Mutex
			var bad []string
			found, kept := 0, 0
			eachParallel(len(ps), func(i int) {
				g := ps[i]
				k := g.knowFor(g.Turn)
				cs, f, _ := best(lang, d, &k.Board, k.Rack, p.cap, 1<<30, nil)
				var b []string
				for _, c := range cs {
					for _, w := range wordsOf(lang, &k.Board, c.ps) {
						if wordlists.Barred(lang, w) { // the list's own answer, not the search's helper
							b = append(b, fmt.Sprintf("position %d: %s", i, w))
						}
					}
				}
				mu.Lock()
				found += f
				kept += len(cs)
				bad = append(bad, b...)
				mu.Unlock()
			})
			t.Logf("%s level %d: %d positions, %d moves found, %d kept, %d left out for a barred word", lang, lv, len(ps), found, kept, found-kept)
			dropped += found - kept
			for _, b := range bad[:min(len(bad), 5)] {
				t.Errorf("%s level %d: barred word kept: %s", lang, lv, b)
			}
		}
	}
	if dropped == 0 {
		t.Error("no barred word met: the test proves nothing")
	}
}

// The heap keeps the same moves as a search that keeps them all: every legal move without a barred word, each
// once, and the best of them in the right order.
func TestSearchKeepsTheBest(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		vals := tables[lang].Values
		for i, g := range positionsFor(t, lang, 40) {
			k := g.knowFor(g.Turn)
			d := dictFor(lang)
			// All moves, by a plain walk: a set of keys, no barred word.
			all := map[string]int{}
			newSearch(d, &k.Board, vals, k.Rack, 300_000).run(func(ps []put) {
				r, err := words(&k.Board, ps, vals)
				if err != nil {
					return
				}
				for _, w := range r.Words {
					if rudeWord(lang, decode(lang, w.Letters)) {
						return
					}
				}
				all[key(ps)] = r.Total
			})
			cs, _, _ := best(lang, d, &k.Board, k.Rack, 300_000, 1<<30, nil)
			seen := map[string]bool{}
			for _, c := range cs {
				if seen[key(c.ps)] {
					t.Fatalf("%s position %d: a move kept twice", lang, i)
				}
				seen[key(c.ps)] = true
				if pts, ok := all[key(c.ps)]; !ok || pts != c.score {
					t.Fatalf("%s position %d: a kept move the walk does not know, or other points", lang, i)
				}
			}
			if len(cs) != len(all) {
				t.Fatalf("%s position %d: %d kept, %d moves", lang, i, len(cs), len(all))
			}
			for j := 1; j < len(cs); j++ {
				if cs[j].worth > cs[j-1].worth {
					t.Fatalf("%s position %d: not best first", lang, i)
				}
			}
			top, _, _ := best(lang, d, &k.Board, k.Rack, 300_000, 5, nil)
			for j := range top {
				if key(top[j].ps) != key(cs[j].ps) {
					t.Fatalf("%s position %d: the five best differ from the head of all", lang, i)
				}
			}
		}
	}
}

// One strong search with two blanks allocates under 10 MB, German and English: the positions of real games with
// two blanks on the rack, the worst one counts. At least one of them stops at the cap.
func TestSearchMemory(t *testing.T) {
	p := levelsTable[levels]
	for _, lang := range []string{"de", "en"} {
		dictFor(lang)
		rudeWord(lang, "a")
		var worst uint64
		capped, measured := 0, 0
		// 60 positions at least, and on until one search stops at the cap.
		for _, g := range positionsFor(t, lang, 300) {
			if measured >= 60 && capped > 0 {
				break
			}
			measured++
			k := g.knowFor(g.Turn)
			k.Rack = twoBlanks(k.Rack)
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			chooseWith(k, p, rand.New(rand.NewPCG(1, 2)))
			runtime.ReadMemStats(&m1)
			worst = max(worst, m1.TotalAlloc-m0.TotalAlloc)
			if _, _, full := best(lang, dictFor(lang), &k.Board, k.Rack, p.cap, 1, nil); !full {
				capped++
			}
		}
		t.Logf("search memory %s: %d positions with two blanks, %d stop at the cap; most allocated in one strong move %.2f MB",
			lang, measured, capped, float64(worst)/(1<<20))
		if worst >= 10<<20 {
			t.Errorf("%s: a strong move allocates %.1f MB", lang, float64(worst)/(1<<20))
		}
		if capped == 0 {
			t.Errorf("%s: no position stops at the cap", lang)
		}
	}
}

// A strong search with two blanks stops at its cap: it takes few steps past it, says it did not end, and the
// same search without a cap goes far beyond it.
func TestSearchStopsAtCap(t *testing.T) {
	p := levelsTable[levels]
	checked := 0
	for _, lang := range []string{"de", "en"} {
		vals := tables[lang].Values
		for _, g := range positionsFor(t, lang, 200) {
			k := g.knowFor(g.Turn)
			rack := twoBlanks(k.Rack)
			free := newSearch(dictFor(lang), &k.Board, vals, rack, 1<<40)
			free.run(func([]put) {})
			if free.steps < p.cap+p.cap/5 {
				continue
			}
			s := newSearch(dictFor(lang), &k.Board, vals, rack, p.cap)
			start := time.Now()
			full := s.run(func([]put) {})
			if full || s.steps > p.cap+p.cap/100 {
				t.Fatalf("%s: a search of %d steps without the cap ran %d steps with it (cap %d), full %v, %v",
					lang, free.steps, s.steps, p.cap, full, time.Since(start))
			}
			if _, _, full := best(lang, dictFor(lang), &k.Board, rack, p.cap, 1, nil); full {
				t.Fatalf("%s: best says full past the cap", lang)
			}
			checked++
		}
	}
	t.Logf("cap: %d positions with two blanks need more than 1.2 times the strong cap; each stopped at it", checked)
	if checked < 5 {
		t.Fatalf("only %d positions reach the cap", checked)
	}
}

// The tablet's Think with a fixed seed lays the same for two different hidden racks and bags: 300 positions per
// level (German and English in turn), the person's rack and the bag dealt anew from the same tiles.
func TestThinkIsBlind(t *testing.T) {
	saved := Pause
	Pause = 0
	defer func() { Pause = saved }()
	n := envN("CROSSTILES_SEARCHPOS", 300)
	var ps []*state
	for i := 0; len(ps) < n; i++ {
		ps = append(ps, positionsFor(t, "de", n/2+1)[i], positionsFor(t, "en", n/2+1)[i])
	}
	ps = ps[:n]
	for lv := 1; lv <= levels; lv++ {
		var mu sync.Mutex
		var fails []string
		differ, ended := 0, 0
		eachParallel(len(ps), func(i int) {
			g := cloneState(ps[i])
			g.Level, g.Turn = lv, 1
			h := cloneState(g)
			hidden := append(slices.Clone(h.Racks[0]), h.Bag...)
			rand.New(rand.NewPCG(uint64(i), 9)).Shuffle(len(hidden), func(a, b int) { hidden[a], hidden[b] = hidden[b], hidden[a] })
			n0 := len(h.Racks[0])
			h.Racks[0], h.Bag = hidden[:n0], hidden[n0:]
			if !slices.Equal(h.Racks[0], g.Racks[0]) {
				mu.Lock()
				differ++
				mu.Unlock()
			}
			g.rnd = rand.New(rand.NewPCG(uint64(i), 5))
			h.rnd = rand.New(rand.NewPCG(uint64(i), 5))
			for _, x := range []*state{g, h} {
				if f := x.Think(); f != nil {
					if done := f(context.Background()); done != nil {
						done()
					}
				}
			}
			// When the move ends the game the tally counts the person's rack, which differs by design.
			if g.Over {
				mu.Lock()
				ended++
				mu.Unlock()
			}
			if g.Board != h.Board || g.Over != h.Over || !g.Over && g.Scores != h.Scores || len(g.Lines) != len(h.Lines) ||
				len(g.Lines) > 0 && js(g.Lines[len(g.Lines)-1]) != js(h.Lines[len(h.Lines)-1]) {
				mu.Lock()
				fails = append(fails, fmt.Sprintf("position %d (%s): scores %v and %v, lines %d and %d, last %s and %s",
					i, g.Lang, g.Scores, h.Scores, len(g.Lines), len(h.Lines), lastLine(g), lastLine(h)))
				mu.Unlock()
			}
		})
		t.Logf("level %d: %d positions, the hidden rack differs in %d, the move differs in %d, the move ends the game in %d",
			lv, len(ps), differ, len(fails), ended)
		if differ < len(ps)/2 {
			t.Errorf("level %d: the hidden rack was not changed often enough (%d)", lv, differ)
		}
		for _, f := range fails[:min(len(fails), 5)] {
			t.Errorf("level %d: the tablet's move changes with what it cannot see: %s", lv, f)
		}
	}
}

func lastLine(g *state) string {
	if len(g.Lines) == 0 {
		return "none"
	}
	return js(g.Lines[len(g.Lines)-1])
}
