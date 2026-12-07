// Package probe measures the patience pack's search: how many deals it proves winnable within the budgets the
// games use, and how long one search takes. It runs only on request (about 40 s):
// tools/go.sh env GAMES_PROBE=1 go test -v -count=1 ./kit/solo/probe/ (from games-paper/).
package probe

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"gamespaper/games/clock"
	"gamespaper/games/freecells"
	"gamespaper/games/golf"
	"gamespaper/games/pyramid"
	"gamespaper/games/spider"
	"gamespaper/games/yukon"
	"gamespaper/kit"
	"gamespaper/kit/solo"
)

var specs = []solo.Spec{spider.Spec, freecells.Spec, golf.Spec, pyramid.Spec, yukon.Spec, clock.Spec}

func skip(t *testing.T) {
	if os.Getenv("GAMES_PROBE") == "" {
		t.Skip("a measurement: GAMES_PROBE=1")
	}
}

// One search per deal at the budget of a sure deal (or the hint), over 40 deals of each level.
func TestSearchRates(t *testing.T) {
	skip(t)
	for _, sp := range specs {
		budget := max(sp.SureBudget, sp.HintBudget)
		for _, lv := range sp.Levels {
			k, _ := sp.Make(lv)
			won, dead := 0, 0
			var slow, total time.Duration
			const n = 40
			for d := 1; d <= n; d++ {
				t0 := time.Now()
				_, r := solo.Search(k, sp.DealOf(k, d), budget, 0)
				dt := time.Since(t0)
				total += dt
				slow = max(slow, dt)
				if r == solo.Win {
					won++
				}
				if r == solo.Dead {
					dead++
				}
			}
			t.Logf("%s level %d, budget %d: won %d, dead %d of %d; slowest %v, mean %v", sp.ID, lv, budget, won, dead, n,
				slow.Round(time.Millisecond), (total / n).Round(time.Millisecond))
		}
	}
}

// The slowest single call a player waits for: a new game (with its search for a sure deal), a hint, a move
// (with the dead-end check), a load. 20 games of each level, the first 60 moves by hint.
func TestWaits(t *testing.T) {
	skip(t)
	for _, sp := range specs {
		for _, lv := range sp.Levels {
			var newT, hintT, moveT, loadT time.Duration
			for s := uint64(1); s <= 20; s++ {
				t0 := time.Now()
				g0, err := sp.Def().New(json.RawMessage(`{"level":`+string(rune('0'+lv))+`}`), kit.Rand(s, 1))
				newT = max(newT, time.Since(t0))
				if err != nil {
					t.Fatal(err)
				}
				g := g0.(*solo.Game)
				for range 60 {
					t0 = time.Now()
					m, ok := g.HintFor()
					hintT = max(hintT, time.Since(t0))
					if !ok {
						break
					}
					ps := g.Kind().Piles()
					var a string
					if m == solo.Deal {
						a = `{"deal":true}`
					} else {
						b, _ := json.Marshal(map[string]any{"from": ps[m.F].Name, "n": m.N, "to": ps[m.T].Name})
						a = string(b)
					}
					t0 = time.Now()
					if g.Act(json.RawMessage(a)) != nil {
						break
					}
					moveT = max(moveT, time.Since(t0))
					b, _ := g.Save()
					t0 = time.Now()
					sp.Def().Load(b)
					loadT = max(loadT, time.Since(t0))
				}
			}
			r := func(d time.Duration) time.Duration { return d.Round(time.Millisecond) }
			t.Logf("%s level %d: slowest new %v, hint %v, move %v, load %v", sp.ID, lv, r(newT), r(hintT), r(moveT), r(loadT))
		}
	}
}
