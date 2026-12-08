package wordsteps

import (
	"testing"

	"gamespaper/games/wordlists"
)

// No ladder the game gives starts, ends or shows its way through a rude word (wordlists.IsRude): for each
// language and length, every start word against 40 goals. A rude word typed by the player stays a step.
func TestNoRudeWordOnAWay(t *testing.T) {
	clearFound()
	for _, lang := range []string{"de", "en"} {
		for _, n := range []int{4, 5} {
			m := uint64(len(endWords(lang, n)))
			picks, bad := 0, map[string]int{}
			for i := range m {
				for j := range uint64(40) {
					l, ok := Pick(lang, n, i+j*m)
					if !ok {
						t.Fatalf("%s%d: no ladder for %d", lang, n, i+j*m)
					}
					picks++
					for _, w := range l.Way {
						if wordlists.IsRude(lang, w) {
							bad[w]++
						}
					}
					if wordlists.IsRude(lang, l.Start) || wordlists.IsRude(lang, l.Goal) {
						bad["start or goal"]++
					}
				}
			}
			if len(bad) > 0 {
				t.Errorf("%s%d: %d ladders, rude words on them: %d kinds", lang, n, picks, len(bad))
			}
		}
	}
	// The step lists keep their rude words: a player may still type one (isStep).
	kept := 0
	for _, lang := range []string{"de", "en"} {
		for _, n := range []int{4, 5} {
			for _, w := range wordlists.CheckWords(lang, n) {
				inList := (n == wordlists.CheckLen && wordlists.IsWord(lang, w)) || (n == 4 && fours(lang)[w])
				if wordlists.IsRude(lang, w) && inList {
					kept++
					if !isStep(lang, n, w) {
						t.Fatalf("%s%d: a rude word of the step list is no longer a step a player may type", lang, n)
					}
				}
			}
		}
	}
	if kept == 0 {
		t.Fatal("no rude word in a step list: the test sees nothing")
	}
}
