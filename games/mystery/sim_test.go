package mystery

import (
	"fmt"
	"os"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

func init() { cards.Pause = 0 }

// table is a game where every place is a tablet seat, each at its own level.
type table struct {
	g      *state
	levels []int
}

func newTable(t testing.TB, places int, levels []int, seed uint64) *table {
	t.Helper()
	raw := fmt.Sprintf(`{"mode":"tablet","level":2,"places":%d}`, places)
	gg, err := newGame([]byte(raw), kit.Rand(seed, 7))
	if err != nil {
		t.Fatal(err)
	}
	return &table{g: gg.(*state), levels: levels}
}

// turn plays one turn of the place on turn with its level, and the show step if one comes.
func (tb *table) turn(t testing.TB, seed uint64) {
	t.Helper()
	g := tb.g
	p := g.d.turn
	m := decide(g.knowFor(p), tb.levels[p], kit.Rand(seed, uint64(p)), nil)
	var err error
	if m.guess != nil {
		err = g.guess(p, m.guess)
	} else {
		err = g.ask(p, m.ask, m.to, m.lantern)
	}
	if err != nil {
		t.Fatalf("place %d level %d: %v (%+v)", p, tb.levels[p], err, m)
	}
	if g.d.step == stepShow {
		e := g.Log[len(g.Log)-1]
		if err := g.show(e.To, g.tabletShow(e)); err != nil {
			t.Fatal(err)
		}
	}
}

// playOut plays to the end and gives the winner's place (-1 none), how it ended, and the turns.
func (tb *table) playOut(t testing.TB, seed uint64) (int, string, int) {
	t.Helper()
	for i := 0; !tb.g.over(); i++ {
		if i > 200 {
			t.Fatal("no end")
		}
		tb.turn(t, seed*1000+uint64(i))
	}
	return tb.g.d.winner, tb.g.d.end, tb.g.d.turns + 1
}

type tally struct {
	games, tide, out, turns int
	byOrder                 [maxPlaces]int
	byLevel                 map[int]int
}

func runMany(t testing.TB, n, places int, levels func(i int) []int, start func(i int) int) tally {
	tl := tally{byLevel: map[int]int{}}
	for i := range n {
		tb := newTable(t, places, levels(i), uint64(i)+1)
		tb.g.Start = start(i)
		tb.g.reset()
		w, end, turns := tb.playOut(t, uint64(i)+1)
		tl.games++
		tl.turns += turns
		switch end {
		case endTide:
			tl.tide++
		case endOut:
			tl.out++
		}
		if w >= 0 {
			tl.byOrder[tb.g.order(w)]++
			tl.byLevel[tb.levels[w]]++
		}
	}
	return tl
}

func same(level, places int) func(int) []int {
	return func(int) []int {
		l := make([]int, places)
		for i := range l {
			l[i] = level
		}
		return l
	}
}

// TestBalance: in 600 games of four tablet seats at Fair, each place in the order wins 15 to 35 of 100, and
// under 5 of 100 games end by the tide or with every seat out. GAMES_BALANCE=1 plays 1,000 games at each level,
// at four and three seats, prints the figures and holds the same bounds at four seats.
func TestBalance(t *testing.T) {
	type run struct{ places, level, n int }
	runs := []run{{4, 2, 600}}
	if testing.Short() {
		runs = []run{{4, 2, 60}}
	}
	long := os.Getenv("GAMES_BALANCE") != ""
	if long {
		runs = nil
		for _, places := range []int{4, 3} {
			for level := 1; level <= levels; level++ {
				runs = append(runs, run{places, level, 1000})
			}
		}
	}
	for _, r := range runs {
		tl := runMany(t, r.n, r.places, same(r.level, r.places), func(i int) int { return i % r.places })
		t.Logf("places %d level %s: by order %v of %d; tide %d, all out %d; turns %.1f", r.places,
			levelNames[r.level-1], tl.byOrder[:r.places], tl.games, tl.tide, tl.out, float64(tl.turns)/float64(tl.games))
		if r.places != 4 || testing.Short() {
			continue
		}
		for o := range r.places {
			if s := tl.byOrder[o] * 100 / r.n; s < 15 || s > 35 {
				t.Errorf("%s: order %d wins %d of 100", levelNames[r.level-1], o, s)
			}
		}
		if s := (tl.tide + tl.out) * 100 / r.n; s >= 5 {
			t.Errorf("%s: %d of 100 end without a right answer", levelNames[r.level-1], s)
		}
	}
}

// TestHardBeatsEasy: two seats of a stronger level and two of a gentler one, the places and the order mixed:
// the stronger level wins clearly more.
func TestHardBeatsEasy(t *testing.T) {
	n := 200
	if testing.Short() {
		n = 40
	}
	for _, pair := range [][2]int{{3, 1}, {3, 2}, {2, 1}} {
		hi, lo := pair[0], pair[1]
		tl := runMany(t, n, 4, func(i int) []int {
			if i%2 == 0 {
				return []int{hi, lo, hi, lo}
			}
			return []int{lo, hi, lo, hi}
		}, func(i int) int { return (i / 2) % 4 })
		if os.Getenv("GAMES_BALANCE") != "" {
			t.Logf("%s against %s: %d to %d of %d; tide %d", levelNames[hi-1], levelNames[lo-1], tl.byLevel[hi], tl.byLevel[lo], n, tl.tide)
		}
		if !testing.Short() && tl.byLevel[hi] < tl.byLevel[lo]*3/2 {
			t.Errorf("level %d against %d: %d to %d", hi, lo, tl.byLevel[hi], tl.byLevel[lo])
		}
	}
}
