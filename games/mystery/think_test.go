package mystery

import (
	"slices"
	"testing"
	"time"

	"gamespaper/kit"
)

// TestThinkTime: a tablet seat's choice takes well under the pause of a move at every level, on the states of
// real games. The times are logged per level: middle and the slowest of all.
func TestThinkTime(t *testing.T) {
	games := 12
	if testing.Short() {
		games = 3
	}
	for level := 1; level <= levels; level++ {
		var ds []time.Duration
		for _, places := range []int{3, 4} {
			for i := range games {
				tb := newTable(t, places, []int{level, level, level, level}, uint64(300+i))
				for j := 0; !tb.g.over(); j++ {
					p := tb.g.d.turn
					k := tb.g.knowFor(p)
					start := time.Now()
					decide(k, level, kit.Rand(uint64(j), 3), nil)
					ds = append(ds, time.Since(start))
					tb.turn(t, uint64(i*1000+j))
				}
			}
		}
		slices.Sort(ds)
		worst := ds[len(ds)-1]
		t.Logf("level %d: %d choices, middle %v, 95 of 100 under %v, slowest %v", level, len(ds),
			ds[len(ds)/2].Round(time.Microsecond), ds[len(ds)*95/100].Round(time.Microsecond), worst.Round(time.Microsecond))
		if worst > 5*time.Second {
			t.Fatalf("level %d: a choice took %v", level, worst)
		}
	}
}
