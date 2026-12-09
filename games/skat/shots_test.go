package skat

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

// TestShotSeeds writes the saves the screenshots of docs/screenshots/skat-*.png start from (tools/emulate.sh with
// GAMESPAPER_SEED): SKAT_SEEDS=DIR writes DIR/<name>/skat.json. Without it the test does nothing. Each save is
// checked by Load first, so a seed is always a save the helper takes.
func TestShotSeeds(t *testing.T) {
	dir := os.Getenv("SKAT_SEEDS")
	if dir == "" {
		t.Skip("SKAT_SEEDS names the folder for the seeds")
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
		env, _ := json.Marshal(map[string]any{"v": 1, "game": "skat", "state": json.RawMessage(b)})
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "skat.json"), env, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lv := [places]int{2, 2, 2}
	// Five deals first, so the list has rows and I sit in middlehand: forehand is the tablet right (place 2).
	prelude := func(seed uint64) (*state, *rand.Rand) {
		g := mk(t, `{"mode":"tablet","level":2}`, seed)
		r := rand.New(rand.NewPCG(seed, 5))
		for len(g.List) < 5 {
			playDeal(t, g, r, lv)
			step(t, g, r, lv)
		}
		if g.middle() != 0 {
			t.Fatalf("place 0 is not middlehand: dealer %d", g.Dealer)
		}
		return g, r
	}

	// The bidding: I ask forehand, with the next values and each kind's top value.
	g, r := prelude(3)
	fixed(t, g, "AH KH 9H 8H AD TD 9D 8S 7S 7H", "JC JS AC TC KC 9C AS TS 7D 8D", "JH JD QC 8C 7C KS QS KD QD QH", "9S TH")
	write("bid", g)
	// The Skat: forehand and rearhand pass; I won at 18.
	do(t, g, 0, `{"bid":18}`)
	do(t, g, 2, `{"pass":true}`)
	do(t, g, 1, `{"pass":true}`)
	write("skat", g)
	do(t, g, 0, `{"take":true}`)
	write("put", g)
	do(t, g, 0, `{"put":["7D","8D"]}`)
	write("declare", g)
	do(t, g, 0, `{"declare":{"kind":"clubs"}}`)
	// The play: until my turn in the fourth trick with a card down.
	for i := 0; !(g.turn() == 0 && len(g.Trick) > 0 && len(g.Tricks) >= 3); i++ {
		if i > 60 || g.Step != stepPlay {
			t.Fatal("no play position found")
		}
		step(t, g, r, lv)
	}
	write("play", g)
	playDeal(t, g, r, lv)
	write("count", g)

	// An ouvert game of the tablet left (rearhand): grand ouvert, the hand lies open for me.
	g, r = prelude(3)
	fixed(t, g, "KH 9H 8H 7H AD TD 9D 8S 7S KC", "QC 9C 8C 7C KS QS 9S KD QD 8D", "JC JS JH JD AC TC AH TH AS TS", "7D QH")
	do(t, g, 0, `{"pass":true}`)
	do(t, g, 1, `{"bid":18}`)
	do(t, g, 2, `{"pass":true}`)
	do(t, g, 1, `{"hand":true}`)
	do(t, g, 1, `{"declare":{"kind":"grand","ouvert":true}}`)
	for i := 0; !(g.turn() == 0 && len(g.Trick) > 0 && len(g.Tricks) >= 2); i++ {
		if i > 60 || g.Step != stepPlay {
			t.Fatalf("no ouvert position found: step %s, tricks %d, turn %d, declared %v %+v", g.Step, len(g.Tricks), g.turn(), g.Declared, g.Game)
		}
		step(t, g, r, lv)
	}
	write("ouvert", g)
}
