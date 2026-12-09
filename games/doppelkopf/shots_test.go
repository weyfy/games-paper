package doppelkopf

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

// TestShotSeeds writes the saves the screenshots of docs/screenshots/doppelkopf-*.png start from (tools/emulate.sh
// with GAMESPAPER_SEED): DOKO_SEEDS=DIR writes DIR/<name>/doppelkopf.json. Without it the test does nothing. Each
// save is checked by load first, so a seed is always a save the helper takes.
func TestShotSeeds(t *testing.T) {
	dir := os.Getenv("DOKO_SEEDS")
	if dir == "" {
		t.Skip("DOKO_SEEDS names the folder for the seeds")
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
		env, _ := json.Marshal(map[string]any{"v": 1, "game": "doppelkopf", "state": json.RawMessage(b)})
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "doppelkopf.json"), env, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lv := [places]int{2, 2, 2, 2}
	// Five games first, so the list has rows; more is options beside the mode and the level.
	preludeWith := func(seed uint64, more string) (*state, *rand.Rand) {
		g := mk(t, `{"mode":"tablet","level":2`+more+`}`, seed)
		r := rand.New(rand.NewPCG(seed, 7))
		for len(g.List) < 5 {
			playDeal(t, g, r, lv)
			step(t, g, r, lv)
		}
		return g, r
	}
	prelude := func(seed uint64) (*state, *rand.Rand) { return preludeWith(seed, "") }
	// reach steps the game until ok holds; false when the game ends first. My seat says nothing: where it would
	// announce, it plays its card.
	reach := func(g *state, r *rand.Rand, ok func() bool) bool {
		t.Helper()
		for !ok() {
			if g.Step == stepCount {
				return false
			}
			if g.Step == stepPlay && g.turn() == 0 {
				if a := decide(g.knowFor(0), 2, r, nil); a.Say != 0 {
					c := decidePlay(g.knowFor(0), 2, r, new(int))
					act(t, g, 0, `{"play":"`+c.String()+`"}`)
					continue
				}
			}
			step(t, g, r, lv)
		}
		return true
	}
	until := func(g *state, r *rand.Rand, what string, ok func() bool) {
		t.Helper()
		if !reach(g, r, ok) {
			t.Fatalf("no %s position", what)
		}
	}
	mine := func(g *state) bool { return g.Step == stepPlay && g.turn() == 0 && len(g.Trick) > 0 }
	queensOut := func(g *state) int {
		n := 0
		for _, tr := range g.Tricks {
			for _, c := range tr.Cards {
				if c == queenClubs {
					n++
				}
			}
		}
		for _, c := range g.Trick {
			if c == queenClubs {
				n++
			}
		}
		return n
	}
	me := "QC TH JC QS JD AD TD 9D AS TS AH KC"

	// The reservations: my turn to say healthy or reservation, in an evening with two home rules (their line in
	// the corner); then my solo to name.
	g, _ := preludeWith(11, `,"poverty":true,"second":true`)
	dealWith(t, g, map[int]string{0: me})
	for g.turn() != 0 {
		do(t, g, g.turn(), `{"healthy":true}`)
	}
	write("health", g)
	g, _ = prelude(11)
	dealWith(t, g, map[int]string{0: me})
	reserve(t, g, 0)
	write("name", g)

	// The play, the parties unknown: one queen of clubs is mine, the other with the tablet across. The first seed
	// whose play reaches my turn in the second trick or later with no queen of clubs out and nothing said.
	var r *rand.Rand
	for seed := uint64(11); ; seed++ {
		if seed > 60 {
			t.Fatal("no unknown position")
		}
		g, r = prelude(seed)
		dealWith(t, g, map[int]string{0: me, 2: "QC"})
		healthy(t, g)
		if reach(g, r, func() bool { return mine(g) && len(g.Tricks) >= 1 && queensOut(g) == 0 && g.Ann == [2]int{} }) {
			break
		}
	}
	write("play", g)
	// The parties known: both queens of clubs are out.
	until(g, r, "known", func() bool { return mine(g) && queensOut(g) == 2 && len(g.Trick) > 0 })
	write("known", g)

	// An announcement: the tablets left and right hold the queens of clubs; the left one says Re, I may say Kontra.
	g, r = prelude(12)
	dealWith(t, g, map[int]string{0: "TH JS QH QD AD KD AC TC 9C AS KS 9H", 1: "QC", 3: "QC"})
	healthy(t, g)
	until(g, r, "first trick", func() bool { return mine(g) })
	if g.Ann[0] == 0 {
		do(t, g, 1, `{"say":1}`)
	}
	write("say", g)
	// The count of that game.
	playDeal(t, g, r, lv)
	write("count", g)

	// A wedding: the tablet left holds both queens of clubs and looks for a partner.
	g, r = prelude(13)
	dealWith(t, g, map[int]string{0: "TH JC JS QD AD TD KD AC TC AS 9S AH", 1: "QC QC"})
	reserve(t, g, 1)
	do(t, g, 1, `{"wedding":true}`)
	until(g, r, "wedding", func() bool { return mine(g) })
	if g.Partner >= 0 {
		t.Fatal("the wedding is decided before my first card")
	}
	write("wedding", g)

	// A solo: the tablet right plays a queens solo.
	g, r = prelude(14)
	dealWith(t, g, map[int]string{0: me, 3: "QC QH QH QD QD AC AS TS KS AH TH KH"})
	reserve(t, g, 3)
	do(t, g, 3, `{"solo":"queens"}`)
	until(g, r, "solo", func() bool { return mine(g) && len(g.Tricks) >= 2 })
	if g.Type != typeSolo || g.Solo != 3 {
		t.Fatal("no solo")
	}
	write("solo", g)

	// A forced compulsory solo: the list of 24 ends and my solo is still missing, so the deal starts at the naming,
	// with the home rules in the corner. The first seed whose evening forces my solo.
	for seed := uint64(20); ; seed++ {
		if seed > 80 {
			t.Fatal("no evening forces my solo")
		}
		g = mk(t, `{"mode":"tablet","level":2,"deals":24,"duty":true,"poverty":true}`, seed)
		r = rand.New(rand.NewPCG(seed, 7))
		for !g.Forced {
			if playDeal(t, g, r, lv); len(g.List) == 24 {
				break
			}
			step(t, g, r, lv)
		}
		if g.Forced && g.Step == stepName && g.Qs[0].P == 0 {
			break
		}
	}
	write("forced", g)
}
