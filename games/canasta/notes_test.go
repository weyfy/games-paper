package canasta

import (
	"strings"
	"testing"

	"gamespaper/kit/cards"
)

// noteOf plays the actions of seat 0 and gives the line the other seat reads of it.
func noteOf(t *testing.T, s setup, as ...string) string {
	t.Helper()
	if s.pile == "" {
		s.pile = "4D"
	}
	g := build(t, s)
	for _, a := range as {
		act(t, g, 0, a)
	}
	if v := viewOf(t, g, 1); v.Theirs != g.Note[0] {
		t.Fatalf("seat 1 reads %q, the note is %q", v.Theirs, g.Note[0])
	}
	return g.Note[0]
}

// The line of the last move uses whole words: every kind discarded, and the melds of one card and of several.
func TestNoteWords(t *testing.T) {
	kinds := map[string]string{"2C": "a two", "3S": "a black three", "4C": "a four", "5C": "a five", "6C": "a six",
		"7C": "a seven", "8C": "an eight", "9C": "a nine", "TC": "a ten", "JC": "a jack", "QC": "a queen",
		"KC": "a king", "AC": "an ace", "JK": "a joker"}
	for c, w := range kinds {
		k := "X"
		if c != "JK" {
			k = c[:1]
		}
		got := noteOf(t, setup{hands: [2]string{c + " 5S 6S", "5H 6H 7H"}, melds: [2]string{aMeld}, stockTop: "9S 9D"},
			`{"draw":true}`, `{"discard":"`+k+`"}`)
		if want := "drew 2 cards; discarded " + w; got != want {
			t.Errorf("%s: %q, want %q", c, got, want)
		}
	}
	kings := aMeld + "|K:KS KH KC"
	for _, c := range []struct {
		name string
		s    setup
		as   []string
		want string
	}{
		{"one card added", setup{hands: [2]string{"KD 5S 6S", "5H 6H 7H"}, melds: [2]string{kings}, stockTop: "9S 9D"},
			[]string{`{"draw":true}`, `{"meld":[{"k":"K","n":1}]}`}, "drew 2 cards; added a king to the kings"},
		{"two wild cards added", setup{hands: [2]string{"2C JK 5S 6S", "5H 6H 7H"}, melds: [2]string{kings}, stockTop: "9S 9D"},
			[]string{`{"draw":true}`, `{"meld":[{"k":"K","two":1,"joker":1}]}`}, "drew 2 cards; added a two and a joker to the kings"},
		{"two new melds", setup{hands: [2]string{"8S 8H 8D 7S 7H 2C 5S", "5H 6H 7D"}, melds: [2]string{aMeld}, stockTop: "9S 9D"},
			[]string{`{"draw":true}`, `{"meld":[{"k":"8","n":3},{"k":"7","n":2,"two":1}]}`},
			"drew 2 cards; melded two sevens with a two, three eights"},
		{"new and added, then a discard", setup{hands: [2]string{"8S 8H 8D KD 5S 6S", "5H 6H 7H"}, melds: [2]string{kings}, stockTop: "9S 9D"},
			[]string{`{"draw":true}`, `{"meld":[{"k":"8","n":3},{"k":"K","n":1}]}`, `{"discard":"5"}`},
			"drew 2 cards; melded three eights; added a king to the kings; discarded a five"},
		{"a take", setup{hands: [2]string{"8S 8H 5S", "5H 6H 7H"}, melds: [2]string{aMeld}, pile: "4C 6C 8D"},
			[]string{`{"take":[{"k":"8","n":2}]}`}, "took the pile of 3 cards and melded three eights"},
		{"a red three drawn", setup{hands: [2]string{"5S 6S", "5H 6H 7H"}, melds: [2]string{aMeld}, stockTop: "9C 3H 9D"},
			[]string{`{"draw":true}`}, "drew 2 cards and laid out a red three"},
	} {
		if got := noteOf(t, c.s, c.as...); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// A turn of many melds keeps its line within what a view carries, and the save loads.
func TestNoteLength(t *testing.T) {
	// One action of nine new melds: the words give way to a count.
	got := noteOf(t, setup{hands: [2]string{"4S 4H 4D 5S 5H 5D 6S 6H 6D 7S 7H 7D 8S 8H 8D 9S 9H 9D TS TH TD JS JH JD QS QH QD KC",
		"5C 6C 7C"}, melds: [2]string{aMeld}, stockTop: "9C 4C"},
		`{"draw":true}`, `{"meld":[{"k":"4","n":3},{"k":"5","n":3},{"k":"6","n":3},{"k":"7","n":3},{"k":"8","n":3},{"k":"9","n":3},{"k":"T","n":3},{"k":"J","n":3},{"k":"Q","n":3}]}`)
	if got != "drew 2 cards; melded 27 cards on 9 melds" {
		t.Errorf("one long action: %q", got)
	}
	// Twenty actions of one card each: the middle of the turn gives way.
	melds := aMeld
	hand := ""
	for _, k := range "456789TJQK" {
		melds += "|" + string(k) + ":" + string(k) + "S " + string(k) + "H " + string(k) + "D"
		hand += string(k) + "C " + string(k) + "C "
	}
	g := build(t, setup{hands: [2]string{hand + "5H", "3C 3S"}, melds: [2]string{melds}, pile: "4D", stockTop: "9H TH"})
	act(t, g, 0, `{"draw":true}`)
	for _, k := range "456789TJQK456789TJQK" {
		act(t, g, 0, `{"meld":[{"k":"`+string(k)+`","n":1}]}`)
		if n := len(g.Note[0]); n > maxNote || n > cards.MaxText {
			t.Fatalf("after a %c the line is %d bytes: %q", k, n, g.Note[0])
		}
		viewOf(t, g, 1)
		roundTrip(t, g)
	}
	if !strings.HasPrefix(g.Note[0], "drew 2 cards; melded more cards; ") || !strings.HasSuffix(g.Note[0], "added a king to the kings") {
		t.Errorf("the line of a long turn: %q", g.Note[0])
	}
	// A long take, then melds of 100 bytes each: the first part keeps its head.
	g = &state{}
	g.Note[0] = "took the pile of 37 cards and melded three queens with a two and a joker, three jacks with two twos, three tens with two jokers and laid out a red three"
	if n := len(g.Note[0]); n < 150 || n > 155 {
		t.Fatalf("the first part is %d bytes", n)
	}
	words := strings.Repeat("added a king with a two and a joker to the kings, ", 2)[:maxMeldWords]
	for i := 0; i < 5; i++ {
		g.addNote(0, words)
		if n := len(g.Note[0]); n > maxNote || n > cards.MaxText {
			t.Fatalf("after meld %d the line is %d bytes: %q", i+1, n, g.Note[0])
		}
	}
	g.addNote(0, "discarded a black three")
	if n := len(g.Note[0]); n > maxNote {
		t.Fatalf("after the discard the line is %d bytes: %q", n, g.Note[0])
	}
	if want := "took the pile of 37 cards; melded more cards; discarded a black three"; g.Note[0] != want {
		t.Errorf("the line of a long take: %q", g.Note[0])
	}
}
