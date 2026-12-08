//go:build !race

package main

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Word steps ends in the solo plan: random words seldom reach the goal, so after its move budget the actor
// gives the ladder up, and the game is over. By default seed 1; GAMES_ACTOR_ENDS_SEEDS=n plays seeds 1..n:
//
//	tools/go.sh env GAMES_ACTOR_ENDS_SEEDS=300 go test -count=1 -timeout 60m -run TestActorWordStepsEnds -v ./helper/
func TestActorWordStepsEnds(t *testing.T) {
	fastTables(t)
	n := 1
	if s := os.Getenv("GAMES_ACTOR_ENDS_SEEDS"); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v < 1 {
			t.Fatalf("GAMES_ACTOR_ENDS_SEEDS=%q: a number from 1", s)
		}
		n = v
	}
	reached, gaveUp := 0, 0
	for seed := 1; seed <= n; seed++ {
		r := newActorRun(t, "solo", t.TempDir(), "wordsteps")
		r.o.seed, r.o.realPace, r.o.maxDur = uint64(seed), false, 2*time.Minute
		r.run()
		steps, _ := r.lines(t)
		games := 0
		for _, s := range steps {
			if s.Step != "game" {
				continue
			}
			games++
			if !s.OK || !strings.Contains(s.Detail, "over after") {
				t.Errorf("seed %d: the game did not end: %v %s", seed, s.OK, s.Detail)
				continue
			}
			if strings.Contains(s.Detail, "resigned") {
				gaveUp++
			} else {
				reached++
			}
		}
		if games == 0 {
			t.Errorf("seed %d: the solo plan played no game", seed)
		}
	}
	t.Logf("wordsteps seeds 1..%d: games over %d (goal reached %d, given up after the budget %d)", n, reached+gaveUp, reached, gaveUp)
}
