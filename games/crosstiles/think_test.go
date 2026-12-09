package crosstiles

import (
	"math/rand/v2"
	"testing"
	"time"
)

// The slowest move per level: positions from real games, the rack of the seat on turn given two blanks (the
// widest search), and the empty board; seeded deals (a game against the tablet), so each run plays the same
// positions. CROSSTILES_THINK=n plays n positions per language (default 12); the
// limit on the tablet is 5 s, here the test asks for under 2 s and logs the times for the design file.
func TestThinkTime(t *testing.T) {
	n := envN("CROSSTILES_THINK", 12)
	for lv := 1; lv <= levels; lv++ {
		var slowest time.Duration
		var where string
		var sum time.Duration
		count := 0
		for _, lang := range []string{"de", "en"} {
			dictFor(lang)
			for i := 0; i < n; i++ {
				g := playSome(t, `{"mode":"tablet","level":1,"lang":"`+lang+`"}`, uint64(500+i), 2*i, false)
				if g.Over {
					continue
				}
				k := g.knowFor(g.Turn)
				if len(k.Rack) >= 2 {
					k.Rack[0], k.Rack[1] = blankTile, blankTile
				}
				start := time.Now()
				choose(k, lv, rand.New(rand.NewPCG(uint64(i), 3)))
				d := time.Since(start)
				sum += d
				count++
				if d > slowest {
					slowest, where = d, lang
				}
			}
		}
		t.Logf("think: level %d: slowest %v (%s), mean %v over %d positions with two blanks", lv,
			slowest.Round(time.Millisecond), where, (sum / time.Duration(count)).Round(time.Millisecond), count)
		if slowest > 2*time.Second {
			t.Errorf("level %d: %v", lv, slowest)
		}
	}
}

// How often each level's cap stops the search: positions from real games (the rack as dealt), then the same
// positions with two blanks on the rack (the widest search). CROSSTILES_THINK=n plays n positions per language.
// Logged for the design file; the test fails only when level 3 stops at its cap on a rack without blanks in
// more than one position in ten.
func TestCapHits(t *testing.T) {
	n := envN("CROSSTILES_THINK", 12)
	for lv := 1; lv <= levels; lv++ {
		p := levelsTable[lv]
		hits, blankHits, count := 0, 0, 0
		for _, lang := range []string{"de", "en"} {
			d := dictOf(lang, p.words)
			for i := 0; i < n; i++ {
				g := playSome(t, `{"mode":"tablet","level":1,"lang":"`+lang+`"}`, uint64(500+i), 2*i, false)
				if g.Over {
					continue
				}
				k := g.knowFor(g.Turn)
				count++
				if _, _, full := best(lang, d, &k.Board, k.Rack, p.cap, 1, nil); !full {
					hits++
				}
				if len(k.Rack) >= 2 {
					k.Rack[0], k.Rack[1] = blankTile, blankTile
				}
				if _, _, full := best(lang, d, &k.Board, k.Rack, p.cap, 1, nil); !full {
					blankHits++
				}
			}
		}
		t.Logf("cap: level %d (%d steps): stopped at the cap in %d of %d positions as dealt, %d of %d with two blanks",
			lv, p.cap, hits, count, blankHits, count)
		if lv == levels && hits*10 > count {
			t.Errorf("level %d stops at its cap too often: %d of %d", lv, hits, count)
		}
	}
}
