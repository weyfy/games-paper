package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"gamespaper/games/wordlists"
	"gamespaper/kit"
)

// A records file written before Hidden word (pack R1) holds the games of "Five letters": five letters, six tries,
// played alone (won, lost) and a best of guesses per language. Six tries at five letters is Hidden word at Strong
// (level 3 of 3), so the Records page shows them there: "3 · Strong: won 12, lost 3", not as games alone. The best
// of guesses is no longer shown. Nothing of it leaves the file, also after a new game.
func TestHiddenWordOldFiveLetters(t *testing.T) {
	dir := t.TempDir()
	old := `{"v":1,"games":{"words":{"won":12,"lost":3,"best":{"en":3,"de":4},"bestKey":{"en":"0123456789abcdef0123456789abcdef","de":"fedcba9876543210fedcba9876543210"},` +
		`"kind":"en","last":"0123456789abcdef0123456789abcdef"}},"days":["2026-12-03"]}`
	if err := os.WriteFile(filepath.Join(dir, recordsFile), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	r := newRecRigOf(t, dir, evening8, "words")
	defer r.s.stop()
	page := func(v recView) recGame {
		t.Helper()
		if len(v.Games) != 1 || v.Games[0].ID != "words" {
			t.Fatalf("the records page: %+v", v.Games)
		}
		return v.Games[0]
	}
	v := r.last()
	g := page(v)
	if g.Won != 0 || g.Lost != 0 || g.Best != "" || g.Top != 3 || len(g.Vs) != 1 || g.Vs[0].Level != 3 ||
		g.Vs[0].W != 12 || g.Vs[0].L != 3 || v.Lines["words"] != "Won 12" {
		t.Errorf("the old games of Five letters: %+v, list line %q", g, v.Lines["words"])
	}
	// A new game at Strong adds to them; one at Gentle stands apart.
	js := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	var words kit.Def
	for _, d := range registry() {
		if d.ID == "words" {
			words = d
		}
	}
	w := wordlists.Words("en", 5, 5)[0]
	for _, lv := range []string{"3", "1"} {
		gm, err := words.Load([]byte(`{"lang":"en","len":5,"level":` + lv + `,"answer":"` + w + `","guesses":["` + w + `"]}`))
		if err != nil {
			t.Fatal(err)
		}
		v = r.end("words", js(gm.View()), `{"game":"words","result":"win","top":3}`)
	}
	g = page(v)
	if g.Won != 0 || g.Lost != 0 || len(g.Vs) != 2 || g.Vs[0].Level != 1 || g.Vs[0].W != 1 || g.Vs[1].Level != 3 ||
		g.Vs[1].W != 13 || g.Vs[1].L != 3 || v.Lines["words"] != "Won 14" {
		t.Errorf("after two new games: %+v, list line %q", g, v.Lines["words"])
	}
	// The file keeps every entry of the old game.
	var f recFile
	b, err := os.ReadFile(filepath.Join(dir, recordsFile))
	if err != nil || json.Unmarshal(b, &f) != nil || f.Games["words"] == nil {
		t.Fatalf("the records file: %v %s", err, b)
	}
	if o := f.Games["words"]; o.Won != 12 || o.Lost != 3 || o.Best["en"] != 3 || o.Best["de"] != 4 || o.BestKey["de"] != "fedcba9876543210fedcba9876543210" {
		t.Errorf("an old entry left the file: %s", b)
	}
}
