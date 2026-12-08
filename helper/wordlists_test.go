//go:build !race

// Every word a word game can choose is a word the game then accepts: the player can type or pick it and win,
// and the save of that game loads.
// The race run of build.sh skips this file, as it skips play_test.go: it uses js from there.
package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"gamespaper/games/wordlists"
	"gamespaper/kit"
)

func defByID(t *testing.T, id string) kit.Def {
	for _, d := range registry() {
		if d.ID == id {
			return d
		}
	}
	t.Fatalf("no game %s", id)
	return kit.Def{}
}

func TestEveryListWordCanBeWon(t *testing.T) {
	words, letters := defByID(t, "words"), defByID(t, "letters")
	for _, lang := range []string{"de", "en"} {
		n := 0
		for _, w := range wordlists.Words(lang, wordlists.MinCheck, wordlists.MaxCheck) {
			n++
			l := strconv.Itoa(utf8.RuneCountInString(w))
			g, err := words.Load([]byte(`{"lang":"` + lang + `","len":` + l + `,"level":1,"answer":"` + w + `","guesses":[]}`))
			if err != nil {
				t.Errorf("words %s %q: the game refuses its own answer: %v", lang, w, err)
				continue
			}
			if err := g.Act(json.RawMessage(`{"guess":"` + w + `"}`)); err != nil {
				t.Errorf("words %s %q: the right guess is refused: %v", lang, w, err)
				continue
			}
			if !strings.Contains(js(g.View()), `"won":true`) {
				t.Errorf("words %s %q: the right guess does not win: %s", lang, w, js(g.View()))
			}
			b, _ := g.Save()
			if _, err := words.Load(b); err != nil {
				t.Errorf("words %s %q: the save does not load: %v", lang, w, err)
			}
		}
		for _, w := range wordlists.Words(lang, 6, 12) {
			n++
			g, err := letters.Load([]byte(`{"lang":"` + lang + `","word":"` + w + `","picked":""}`))
			if err != nil {
				t.Errorf("letters %s %q: the game refuses its own word: %v", lang, w, err)
				continue
			}
			seen := map[rune]bool{}
			for _, r := range w {
				if seen[r] {
					continue
				}
				seen[r] = true
				if err := g.Act(json.RawMessage(`{"pick":"` + string(r) + `"}`)); err != nil {
					t.Errorf("letters %s %q: the letter %q is refused: %v", lang, w, r, err)
				}
			}
			if !strings.Contains(js(g.View()), `"won":true`) {
				t.Errorf("letters %s %q: all its letters do not win", lang, w)
			}
			b, _ := g.Save()
			if _, err := letters.Load(b); err != nil {
				t.Errorf("letters %s %q: the save does not load: %v", lang, w, err)
			}
		}
		// No line of the list holds a letter the keyboards lack.
		for _, w := range wordlists.Words(lang, 1, 100) {
			if !wordlists.Valid(lang, w) || utf8.RuneCountInString(w) != len([]rune(strings.TrimSpace(w))) {
				t.Errorf("%s list: %q holds a letter no game offers", lang, w)
			}
		}
		t.Logf("%s: %d words checked", lang, n)
	}
}
