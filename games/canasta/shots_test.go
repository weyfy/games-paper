package canasta

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gamespaper/kit/cards"
)

// TestShotSeeds writes the saves the screenshots of docs/screenshots/canasta-*.png start from (tools/emulate.sh
// with GAMESPAPER_SEED): CANASTA_SEEDS=DIR writes DIR/<name>/canasta.json. Without it the test does nothing. Each
// save is checked by load first, so a seed is always a save the helper takes.
func TestShotSeeds(t *testing.T) {
	dir := os.Getenv("CANASTA_SEEDS")
	if dir == "" {
		t.Skip("CANASTA_SEEDS names the folder for the seeds")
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
		env, _ := json.Marshal(map[string]any{"v": 1, "game": "canasta", "state": json.RawMessage(b)})
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "canasta.json"), env, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tablet := func(s setup) *state {
		t.Helper()
		s.mode = cards.Tablet
		return build(t, s)
	}

	// The start of a game: eleven cards, my turn first.
	for seed := uint64(1); ; seed++ {
		if seed > 40 {
			t.Fatal("no start with my turn first")
		}
		g := mk(t, `{"mode":"tablet","level":2}`, seed)
		if g.Turn == 0 && g.Step == stepDraw {
			write("start", g)
			break
		}
	}

	// About 25 cards after a pile: some melds on both sides, the pile frozen by a wild card in it.
	g := tablet(setup{
		hands: [2]string{"4S 4H 5C 5D 5S 6H 7C 7D 8S 8H 9C 9D TC TS JH JD QS QC KH KS AC AD 2C JK 3S",
			"4C 6D 6S 9H TH JC QD KD AS 2D 7S 8C 5H"},
		melds: [2]string{"Q:QH QD QH 2S|7:7H 7S 7H 7D 7C 2H", "K:KC KS KD|9:9S 9H 9D 9C 9S 2C JK"},
		red:   [2]string{"3H", "3D"},
		pile:  "6C 2D 4D 8D", score: [2]int{1520, 1340}, stock: 40,
	})
	g.Note[1] = "drew 2 cards and melded a seven to the sevens"
	write("hand25", g)

	// About 45 cards: four of each rank and a joker; the tablet has two melds.
	var b strings.Builder
	for _, k := range "456789TJQKA" {
		for _, s := range "SHDC" {
			b.WriteString(string(k) + string(s) + " ")
		}
	}
	b.WriteString("JK")
	g = tablet(setup{
		hands: [2]string{b.String(), "5S 6S 7D 8D TC"},
		melds: [2]string{"", "Q:QS QH QD|9:9C 9D 9H 2D"},
		pile:  "3C 4C", score: [2]int{620, 880}, stock: 20,
	})
	g.Note[1] = "discarded a black three"
	write("hand45", g)

	// A first meld: I drew and have not melded; the minimum is 50 at a score of 0.
	g = tablet(setup{
		hands: [2]string{"5S 5H 5D KS KH 2C 7S 8D TC JD QC 3S", "4C 6D 6S 9H TH JC QD KD AS 2D 7H"},
		pile:  "8C 9C", step: stepMeld, stock: 50,
	})
	g.Note[1] = "drew 2 cards and discarded a nine"
	write("first", g)

	// A natural and a mixed canasta on my side; the tablet has one mixed.
	g = tablet(setup{
		hands: [2]string{"4S 5H 6D 8C 9S TC JD 3C", "4C 6S 7H 9H TH JC QD AS 5D"},
		melds: [2]string{"K:KS KH KD KC KS KH KD|A:AH AD AC 2C JK AH AD|7:7S 7C 7D", "Q:QS QH QD QC 2H 2D QS|8:8S 8H 8D"},
		red:   [2]string{"3H 3D", ""},
		pile:  "5C 9D", score: [2]int{2210, 1980}, stock: 30,
	})
	g.Note[1] = "took the pile of 6 cards and melded three eights"
	write("canastas", g)

	// Going out: two canastas, three nines and a five; meld the nines, discard the five.
	out := setup{
		hands: [2]string{"9S 9H 9D 5C", "4C 6S 7H TH JC QD AS 5D 8C"},
		melds: [2]string{"K:KS KH KD KC KS KH KD|A:AH AD AC 2C JK AH AD|7:7S 7C 7D 7H", "Q:QS QH QD QC 2H 2D QS|8:8S 8H 8D"},
		red:   [2]string{"3H", "3D"},
		pile:  "6C 4D", step: stepMeld, score: [2]int{2210, 1980}, stock: 25,
	}
	g = tablet(out)
	g.Note[1] = "drew 2 cards and discarded a four"
	write("out", g)
	// The count of that hand.
	act(t, g, 0, `{"meld":[{"k":"9","n":3}]}`)
	act(t, g, 0, `{"discard":"5"}`)
	if g.Step != stepCount {
		t.Fatalf("no count: %s", g.Step)
	}
	write("count", g)
	// The end of a game: the same going out from a score near the goal.
	out.score = [2]int{3900, 3650}
	g = tablet(out)
	act(t, g, 0, `{"meld":[{"k":"9","n":3}]}`)
	act(t, g, 0, `{"discard":"5"}`)
	if !g.Over {
		t.Fatal("the game is not over")
	}
	write("over", g)
}
