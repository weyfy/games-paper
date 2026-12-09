package mystery

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"gamespaper/kit"
)

// TestShotSeeds writes the saves the screenshots of docs/screenshots/mystery-*.png start from (tools/emulate.sh
// with GAMESPAPER_SEED): MYSTERY_SEEDS=DIR writes DIR/<name>/mystery.json. Without it the test does nothing. Each
// save is played with the game's own moves: the tablet seats think as in play, my seat plays as Strong
// would. Each is checked by load first, so a seed is always a save the helper takes.
//
//	hand  four seats at Fair, the sheet filling itself, my turn in the third round or later
//	show  a tablet asked me with a lantern: I pick the card I show
//	three three seats, my turn in the third round or later (one card open)
//	over  the end of a game: the answer and each seat's sheet
func TestShotSeeds(t *testing.T) {
	dir := os.Getenv("MYSTERY_SEEDS")
	if dir == "" {
		t.Skip("MYSTERY_SEEDS names the folder for the seeds")
	}
	write := func(name string, g *state) {
		t.Helper()
		b, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := load(b); err != nil {
			t.Fatalf("%s: the seed does not load: %v", name, err)
		}
		env, _ := json.Marshal(map[string]any{"v": 1, "game": "mystery", "state": json.RawMessage(b)})
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "mystery.json"), env, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: round %d, %d turns in the log, step %s", name, g.d.turns/g.Places+1, len(g.Log), g.d.step)
	}
	// mine plays my seat's turn as Strong would.
	mine := func(g *state, seed uint64) {
		t.Helper()
		m := decide(g.knowFor(0), 3, kit.Rand(seed, 0), nil)
		var err error
		if m.guess != nil {
			err = g.guess(0, m.guess)
		} else {
			err = g.ask(0, m.ask, m.to, m.lantern)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	// step plays one step: a tablet's thought, or mine when it is my turn to ask (my shows: the first I may).
	step := func(g *state, seed uint64) {
		t.Helper()
		if think(g) {
			return
		}
		v := viewOf(t, g, 0)
		switch {
		case v.Step == stepShow && v.MyTurn:
			act(t, g, 0, `{"show":`+itoa(v.CanShow[0])+`}`)
		case v.Step == stepAsk && v.MyTurn:
			mine(g, seed)
		default:
			t.Fatalf("nobody moves: %+v", v)
		}
	}
	found := map[string]bool{}
	for seed := uint64(1); seed < 3000 && len(found) < 4; seed++ { // a wrong answer by a tablet is rare: about 1 game in 300
		for _, opts := range []string{tab4, tab3} {
			g := newRandom(t, opts, seed)
			act(t, g, 0, `{"taught":true}`)
			for i := 0; !g.over() && i < 300; i++ {
				v := viewOf(t, g, 0)
				round := g.d.turns/g.Places + 1
				switch {
				case opts == tab4 && !found["hand"] && v.MyTurn && v.Step == stepAsk && round >= 3 && len(g.Log) >= 9:
					found["hand"] = true
					write("hand", g)
				case opts == tab4 && !found["show"] && v.MyTurn && v.Step == stepShow && round >= 2 && len(v.CanShow) >= 2:
					found["show"] = true
					write("show", g)
				case opts == tab3 && !found["three"] && v.MyTurn && v.Step == stepAsk && round >= 3:
					found["three"] = true
					write("three", g)
				}
				step(g, seed*1000+uint64(i))
			}
			// the end: a tablet seat found the answer after a wrong answer of another seat
			if opts == tab4 && g.over() && !found["over"] && g.d.end == endRight && g.d.winner != 0 && wrongs(g) > 0 {
				found["over"] = true
				write("over", g)
			}
		}
	}
	if len(found) < 4 {
		t.Fatalf("seeds found: %v", found)
	}
}

func wrongs(g *state) int {
	n := 0
	for _, w := range g.d.wrong {
		n += w
	}
	return n
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }
