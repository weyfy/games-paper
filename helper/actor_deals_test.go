//go:build !race

package main

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// GAMES_ACTOR_SEEDS=n plays runs 1..n of every level of the patience pack (default: run 4 only; the check of
// 2026-12-07 used 20).
// Each run deals from its own fixed deal numbers and moves from its own actor seed, so a run is the same each time.

// TestActorSoloDeadDeals: every level of the six games, from fixed deals and actor seeds. Every step passes, every
// level is played, and each game has at least one deal that ended with no move left (a loss, not "stuck").
func TestActorSoloDeadDeals(t *testing.T) {
	// Run 4 alone has a lost deal in each of the six games (Spider loses seldom at random; runs 1-12: only 4 and 10).
	runs := []int{4}
	if n, err := strconv.Atoi(os.Getenv("GAMES_ACTOR_SEEDS")); err == nil && n > 0 {
		runs = nil
		for k := 1; k <= n; k++ {
			runs = append(runs, k)
		}
	}
	dr := drivers()
	lost, won, open := map[string]int{}, map[string]int{}, map[string]int{}
	for _, k := range runs {
		r := newActorRun(t, "solo", t.TempDir(), patiencePack...)
		r.o.defs = dealDefs(patiencePack, 1000*k, nil)
		r.o.seed, r.o.realPace = uint64(k), false
		r.run()
		var want []string
		for _, id := range patiencePack {
			want = append(want, id+":game")
		}
		steps := r.passed(t, want...)
		played := map[string]int{}
		for _, s := range steps {
			if s.Step != "game" {
				continue
			}
			played[s.Game]++
			switch {
			case strings.Contains(s.Detail, "won true"):
				won[s.Game]++
			case strings.Contains(s.Detail, "over after") && strings.Contains(s.Detail, "won false"):
				lost[s.Game]++
			case strings.Contains(s.Detail, "no end after"):
				open[s.Game]++
			default:
				t.Errorf("seed %d: %s: %s", k, s.Game, s.Detail)
			}
			t.Logf("seed %d %s %s", k, s.Game, s.Detail)
		}
		for _, id := range patiencePack {
			if played[id] != len(dr[id].opts) {
				t.Errorf("seed %d: %s: %d levels played, want %d", k, id, played[id], len(dr[id].opts))
			}
		}
		if t.Failed() {
			t.Fatalf("seed %d:\n%s", k, r.out.String())
		}
	}
	for _, id := range patiencePack {
		t.Logf("%s: %d lost with no move left, %d won, %d without end after the budget", id, lost[id], won[id], open[id])
		if lost[id] == 0 {
			t.Errorf("%s: no deal ended with no move left: the dead end is not tested", id)
		}
	}
}

// GAMES_ACTOR_ALL=1: the plan solo on every game of the registry, as on a tablet but without the pace. Every step
// passes; no report line says "stuck". Off by default: it plays every level of every game (several minutes).
func TestActorSoloAllGames(t *testing.T) {
	if os.Getenv("GAMES_ACTOR_ALL") == "" {
		t.Skip("set GAMES_ACTOR_ALL=1")
	}
	fastTables(t)
	r := newActorRun(t, "solo", t.TempDir())
	r.o.realPace, r.o.maxDur = false, 60*time.Minute
	r.run()
	steps := r.passed(t)
	games := map[string]bool{}
	for _, s := range steps {
		games[s.Game] = true
		if strings.Contains(s.Detail, "stuck") {
			t.Errorf("%s %s: %s", s.Game, s.Step, s.Detail)
		}
	}
	for _, d := range registry() {
		if !games[d.ID] {
			t.Errorf("%s: no step in the report", d.ID)
		}
	}
	t.Logf("%d games, %d steps", len(games), len(steps))
}
