package main

import (
	"encoding/json"
	"testing"

	"gamespaper/games/wordlists"
	"gamespaper/kit"
)

// Hidden word ends as a game against the tablet at a level, as the other games do: won and lost per level, the
// rosette, "Try level N?"; no best of guesses and no count of guesses (its own view, not a stand-in).
func TestHiddenWordReadsAsALevel(t *testing.T) {
	js := func(v any) string { b, _ := json.Marshal(v); return string(b) } // play_test.go's js and defByID are not in the race run
	var words kit.Def
	for _, d := range registry() {
		if d.ID == "words" {
			words = d
		}
	}
	w := wordlists.Words("en", 5, 5)[0]
	g, err := words.Load([]byte(`{"lang":"en","len":5,"level":2,"answer":"` + w + `","guesses":["` + w + `"]}`))
	if err != nil {
		t.Fatal(err)
	}
	r := newRecRigOf(t, t.TempDir(), evening8, "words")
	defer r.s.stop()
	v := r.end("words", js(g.View()), `{"game":"words","result":"win","top":3}`)
	e := v.End
	if e == nil || !e.Vs || e.Level != 2 || e.Stars != 2 || e.Next != 3 || e.Unit != "" || e.Best != 0 {
		t.Fatalf("the end: %+v", e)
	}
	if len(v.Games) != 1 || v.Games[0].Best != "" || len(v.Games[0].Vs) != 1 || v.Games[0].Vs[0].Level != 2 || v.Lines["words"] != "Won 1" {
		t.Fatalf("the records page: %+v, lines %v", v.Games, v.Lines)
	}
	// At Strong there is no level above.
	g, _ = words.Load([]byte(`{"lang":"en","len":5,"level":3,"answer":"` + w + `","guesses":["` + w + `"]}`))
	if e := r.end("words", js(g.View()), `{"game":"words","result":"win","top":3}`).End; e == nil || e.Next != 0 || e.Stars != 3 {
		t.Fatalf("at Strong: %+v", e)
	}
}
