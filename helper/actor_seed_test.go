//go:build !race

package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// The actor's --seed repeats a run: the same seed gives the same moves and the same report, game by game.
// By default a few quick games; GAMES_ACTOR_REPEAT=1 plays every game the solo plan plays (long: an hour or more):
//   tools/go.sh env GAMES_ACTOR_REPEAT=1 go test -count=1 -timeout 60m -run TestActorSeedRepeats -v ./helper/

// seedNotRepeated: games whose run a seed can not repeat, and why. The test skips them.
var seedNotRepeated = map[string]string{
	"chess":      "levels 5-8 search until a time limit (1 to 5 s a move) and keep the engine's table from move to move",
	"sudokurace": "the tablet fills its grid by the clock (its pace in cells a minute), so where it stands depends on time",
	"poker":      "every deal is shuffled with crypto randomness, against the tablet too, so that no seed shows the cards",
}

// seedRun plays the solo plan on one game and gives each action the actor sent and the report's details.
func seedRun(t *testing.T, id string, seed uint64) (acts []string, details []string) {
	t.Helper()
	var mu sync.Mutex
	r := newActorRun(t, "solo", t.TempDir(), id)
	r.o.seed, r.o.realPace, r.o.maxDur = seed, false, 20*time.Minute
	r.o.sent = func(game, act string) {
		mu.Lock()
		acts = append(acts, game+" "+act)
		mu.Unlock()
	}
	r.run()
	steps, _ := r.lines(t)
	for _, s := range steps {
		details = append(details, fmt.Sprintf("%s %s %v %s", s.Game, s.Step, s.OK, s.Detail))
	}
	return acts, details
}

// firstDiff names the first place two lists differ.
func firstDiff(a, b []string) string {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return fmt.Sprintf("at %d: %q against %q", i, a[i], b[i])
		}
	}
	return fmt.Sprintf("lengths %d and %d", len(a), len(b))
}

func TestActorSeedRepeats(t *testing.T) {
	fastTables(t)
	ids := []string{"fourrow", "eights", "mines", "spider", "yacht", "war"}
	if os.Getenv("GAMES_ACTOR_REPEAT") != "" {
		ids = nil
		for _, d := range registry() {
			ids = append(ids, d.ID)
		}
	}
	a := &actor{}
	defs := map[string]bool{}
	for _, d := range registry() {
		defs[d.ID] = true
	}
	for _, id := range ids {
		if !defs[id] {
			t.Fatalf("%s: not a game of this build", id)
		}
		for _, d := range registry() {
			if d.ID == id && len(a.soloVariants(d)) == 0 {
				id = "" // on two tablets only: the solo plan does not play it
			}
		}
		if id == "" {
			continue
		}
		t.Run(id, func(t *testing.T) {
			if why, kept := seedNotRepeated[id]; kept {
				t.Skipf("%s: not compared: %s", id, why)
			}
			acts1, rep1 := seedRun(t, id, 5)
			acts2, rep2 := seedRun(t, id, 5)
			same := strings.Join(acts1, "\n") == strings.Join(acts2, "\n") && strings.Join(rep1, "\n") == strings.Join(rep2, "\n")
			switch {
			case same:
				t.Logf("%s: repeats: %d actions; %s", id, len(acts1), strings.Join(rep1, " | "))
			default:
				t.Errorf("%s: seed 5 twice gave other moves: actions %s; report %s", id, firstDiff(acts1, acts2), firstDiff(rep1, rep2))
			}
		})
	}
}
