package patience

import (
	"encoding/json"
	"testing"
	"time"

	"gamespaper/kit"
)

// replay plays the solver's way through Act on a copy of the deal; it reports whether the game ends won.
func replay(t *testing.T, d deal, draw int, way []json.RawMessage) bool {
	t.Helper()
	g := &state{Draw: draw, Deal: clone(d), History: []deal{}}
	for i, a := range way {
		if err := g.Act(a); err != nil {
			t.Logf("step %d %s: %v", i, a, err)
			return false
		}
	}
	return g.won()
}

// "Winnable deals only": over 100 seeds and both draws, every new deal is one the solver has won, and its way
// wins when played through the game's own rules.
func TestSureDealsAreWon(t *testing.T) {
	var worst time.Duration
	var total time.Duration
	n := 0
	for _, draw := range []int{1, 3} {
		for seed := uint64(1); seed <= 100; seed++ {
			start := time.Now()
			g0, err := newGame(json.RawMessage(`{"draw":`+string(rune('0'+draw))+`}`), kit.Rand(seed, 5))
			took := time.Since(start)
			if err != nil {
				t.Fatal(err)
			}
			total += took
			n++
			worst = max(worst, took)
			g := g0.(*state)
			if !g.Sure || !g.Proven {
				t.Fatalf("draw %d seed %d: the deal is not proven", draw, seed)
			}
			way, ok, _ := solve(g.Deal, draw, sureBudget)
			if !ok || !replay(t, g.Deal, draw, way) {
				t.Fatalf("draw %d seed %d: the way does not win", draw, seed)
			}
			v := g.View().(view)
			if !v.Sure || !v.Proven {
				t.Fatal("the view does not say sure and proven")
			}
		}
	}
	t.Logf("new sure deal: mean %v, worst %v over %d deals", total/time.Duration(n), worst, n)
}

// One try of the solver on one deal, at the full budget: the time it takes here (the report's number).
func TestSolverTime(t *testing.T) {
	var worst time.Duration
	won, all := 0, 0
	for _, draw := range []int{1, 3} {
		rnd := kit.Rand(77, uint64(draw))
		for range 100 {
			d := dealOf(rnd)
			start := time.Now()
			_, ok, _ := solve(d, draw, sureBudget)
			worst = max(worst, time.Since(start))
			all++
			if ok {
				won++
			}
		}
	}
	t.Logf("solver: worst %v for one deal at %d positions; %d of %d random deals won", worst, sureBudget, won, all)
	if worst > 2*time.Second {
		t.Errorf("one deal took %v, over 2 s", worst)
	}
}

// "Any deal" keeps deals that cannot be won. A shuffle can deal this one: the last pile holds the eight of spades
// face up over both red nines and the seven of spades. The eight can never leave: no red nine to lie on, no
// seven at home, and only a king goes to an empty pile. The solver says no to it; a sure game never deals it.
func TestAnyDealCanBeLost(t *testing.T) {
	g0, err := newGame(json.RawMessage(`{"sure":false}`), kit.Rand(3, 3))
	if err != nil || g0.(*state).Sure || g0.(*state).Proven {
		t.Fatal("an any deal says sure or proven", err)
	}
	const s8, s7, h9, d9 = 7, 6, 13 + 8, 26 + 8
	used := map[int]bool{s8: true, s7: true, h9: true, d9: true}
	var rest []int
	for c := range 52 {
		if !used[c] {
			rest = append(rest, c)
		}
	}
	d := deal{Waste: []int{}}
	k := 0
	for i := range 6 {
		d.Tab[i] = append([]int{}, rest[k:k+i+1]...)
		d.Down[i] = i
		k += i + 1
	}
	d.Tab[6] = append([]int{h9, d9, s7}, rest[k:k+3]...)
	d.Tab[6] = append(d.Tab[6], s8)
	d.Down[6] = 6
	d.Stock = append([]int{}, rest[k+3:]...)
	for i := range d.Found {
		d.Found[i] = []int{}
	}
	if !valid(d) {
		t.Fatal("the lost deal is not a deal")
	}
	for _, draw := range []int{1, 3} {
		if _, ok, _ := solve(d, draw, sureBudget); ok {
			t.Fatalf("draw %d: the solver won a lost deal", draw)
		}
	}
}

// The solver's ways keep the rules on hand-made positions: a talon card deep in the stock, draw three.
func TestSolverDrawsToTheCard(t *testing.T) {
	g := fixed()
	for _, draw := range []int{1, 3} {
		way, ok, _ := solve(g.Deal, draw, sureBudget)
		if ok && !replay(t, g.Deal, draw, way) {
			t.Fatalf("draw %d: the way of the fixed deal does not win", draw)
		}
	}
	// A saved sure game keeps its marks; a proven game that is not sure does not load.
	h0, _ := newGame(json.RawMessage(`{"draw":1}`), kit.Rand(2, 2))
	data, _ := h0.Save()
	h, err := load(data)
	if err != nil || !h.(*state).Proven {
		t.Fatal("the marks did not survive a save", err)
	}
	h.(*state).Sure = false
	bad, _ := h.Save()
	if _, err := load(bad); err == nil {
		t.Fatal("proven without sure loaded")
	}
}
