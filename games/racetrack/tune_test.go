package racetrack

import (
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

// TestTune drives each level alone over the drawn tracks and 30 days, and compares its moves with the fewest
// (RACETRACK_TUNE=1).
func TestTune(t *testing.T) {
	if os.Getenv("RACETRACK_TUNE") == "" {
		t.Skip("tuning runs only when asked")
	}
	day := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	ids := []string{}
	for n := 1; n <= Hand; n++ {
		ids = append(ids, fmt.Sprintf("t%d", n))
	}
	for i := range 30 {
		ids = append(ids, "d"+day.AddDate(0, 0, i*11).Format("20060102"))
	}
	for level := 1; level <= levels; level++ {
		sum, best, crashes, worst := 0, 0, 0, 0.0
		for _, id := range ids {
			g := newOf(t, fmt.Sprintf(`{"track":"%s"}`, id), 1)
			r := rand.New(rand.NewPCG(1, uint64(len(id))))
			for !g.over() {
				p, _ := choose(g.trk, g.cars[0].P, g.cars[0].V, level, r)
				act(t, g, 0, pickOf(p))
			}
			f, _ := shortest(g.trk)
			best += f
			sum += g.moves()
			crashes += g.cars[0].Crash
			worst = max(worst, float64(g.moves())/float64(f))
		}
		t.Logf("level %d: %d moves on %d tracks (fewest %d, %.2f times), %d crashes, worst race %.2f times the fewest",
			level, sum, len(ids), best, float64(sum)/float64(best), crashes, worst)
	}
}
