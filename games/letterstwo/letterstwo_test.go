package letterstwo

import (
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/kit"
)

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

func refuse(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	before, _ := g.Save()
	if err := g.ActFor(seat, json.RawMessage(a)); err == nil {
		t.Fatalf("seat %d %s: taken", seat, a)
	}
	after, _ := g.Save()
	if string(before) != string(after) {
		t.Fatalf("seat %d %s: a refused action changed the game", seat, a)
	}
}

func viewOf(t *testing.T, g *state, seat int) view {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	v, err := check(b) // every view the game makes passes the tablet's check
	if err != nil {
		t.Fatalf("seat %d: the check refused a real view: %v\n%s", seat, err, b)
	}
	return v
}

func newLinked(t *testing.T, rounds int) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(`{"mode":"linked","lang":"en","rounds":`+string(rune('0'+rounds))+`}`), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

// secret checks that seat's encoded view never holds word, and that each letter not yet found is a blank.
func secret(t *testing.T, g *state, seat int, word, stage string) {
	t.Helper()
	b, _ := json.Marshal(g.ViewFor(seat))
	if strings.Contains(string(b), word) {
		t.Fatalf("%s: the view of seat %d holds the word %q:\n%s", stage, seat, word, b)
	}
	v := viewOf(t, g, seat)
	if v.Word != "" {
		t.Fatalf("%s: the view of seat %d has a word: %q", stage, seat, v.Word)
	}
	picked := strings.Join(v.Picked, "")
	for i, c := range []rune(word) {
		if i < len(v.Slots) && !strings.ContainsRune(picked, c) && v.Slots[i] != "" {
			t.Fatalf("%s: seat %d sees the hidden letter %q at %d", stage, seat, c, i)
		}
	}
}

// The guesser's view never holds the setter's word at any stage of a match; the setter's does.
func TestGuesserNeverSeesTheWord(t *testing.T) {
	g := newLinked(t, 2)
	words := []string{"qzxwvj", "jvwxzq"}
	for r, word := range words {
		setter := r % 2
		guesser := 1 - setter
		if v := viewOf(t, g, setter); v.Phase != "set" {
			t.Fatalf("round %d: the setter's phase is %q", r+1, v.Phase)
		}
		if v := viewOf(t, g, guesser); v.Phase != "wait" {
			t.Fatalf("round %d: the guesser's phase is %q", r+1, v.Phase)
		}
		refuse(t, g, guesser, `{"set":"abcdef"}`)
		refuse(t, g, guesser, `{"pick":"a"}`)
		act(t, g, setter, `{"set":"`+strings.ToUpper(word)+`"}`)
		secret(t, g, guesser, word, "after the word was set")
		if v := viewOf(t, g, setter); v.Word != word || v.Phase != "watch" {
			t.Fatalf("round %d: the setter does not see the word: %+v", r+1, v)
		}
		refuse(t, g, setter, `{"pick":"q"}`)
		// Two letters of the word, then eight misses: the eighth ends the round.
		for i, c := range []string{"q", "z", "a", "b", "c", "d", "e", "f", "g", "h"} {
			act(t, g, guesser, `{"pick":"`+c+`"}`)
			if g.Now != nil { // the round is on: the word stays hidden
				secret(t, g, guesser, word, "pick "+c)
			}
			if i == 1 {
				v := viewOf(t, g, guesser)
				q, x := strings.IndexRune(word, 'q'), strings.IndexRune(word, 'x')
				if v.Slots[q] != "q" || v.Slots[x] != "" {
					t.Fatalf("found letters: %v", v.Slots)
				}
			}
		}
		refuse(t, g, guesser, `{"pick":"i"}`)
		// The round ended: now both see the word.
		for s := 0; s < 2; s++ {
			v := viewOf(t, g, s)
			if v.Word != word || (v.Phase != "shown" && v.Phase != "over") {
				t.Fatalf("round %d over, seat %d: %+v", r+1, s, v)
			}
		}
		if r == 0 {
			act(t, g, guesser, `{"next":true}`)
			refuse(t, g, guesser, `{"next":true}`)
		}
	}
	v0, v1 := viewOf(t, g, 0), viewOf(t, g, 1)
	if v0.Result != "draw" || v1.Result != "draw" || v0.Me != 1 || v0.They != 1 {
		t.Fatalf("result: %+v / %+v", v0, v1)
	}
	act(t, g, 0, `{"again":true}`)
	if !viewOf(t, g, 1).TheyAgain || !g.over() {
		t.Fatal("again needs both seats")
	}
	act(t, g, 1, `{"again":true}`)
	if g.over() || g.Now == nil || g.Now.Setter != 1 {
		t.Fatalf("a new match: the other player sets first: %+v", g.Now)
	}
	t.Logf("checked the guesser's view at %d stages of 2 rounds", 2*(1+10))
}

// Against the tablet: the tablet sets a list word; the player finds it or misses; the score counts.
func TestAgainstTheTablet(t *testing.T) {
	g0, err := newGame(json.RawMessage(`{"lang":"de","level":3,"rounds":2}`), kit.Rand(3, 4))
	if err != nil {
		t.Fatal(err)
	}
	g := g0.(*state)
	if g.Seats() != 1 || g.Now == nil || g.Now.Word == "" {
		t.Fatalf("the tablet sets at once: %+v", g.Now)
	}
	word := g.Now.Word
	secret(t, g, 0, word, "start")
	refuse(t, g, 0, `{"set":"haus"}`)
	refuse(t, g, 1, `{"pick":"a"}`)
	// Round 1: find it.
	for _, c := range word {
		if !strings.ContainsRune(g.Now.Picked, c) {
			act(t, g, 0, `{"pick":"`+string(c)+`"}`)
		}
		if g.Now == nil {
			break
		}
	}
	if v := viewOf(t, g, 0); v.Phase != "shown" || v.Me != 1 || !v.Found {
		t.Fatalf("round 1: %+v", v)
	}
	act(t, g, 0, `{"next":true}`)
	// Round 2: miss six times (level 3).
	n := 0
	for _, c := range "abcdefghijklmnopqrstuvwxyzäöüß" {
		if g.Now == nil {
			break
		}
		if !strings.ContainsRune(g.Now.Word, c) {
			act(t, g, 0, `{"pick":"`+string(c)+`"}`)
			n++
		}
	}
	v := viewOf(t, g, 0)
	if n != 6 || v.Phase != "over" || v.Result != "draw" || v.They != 1 {
		t.Fatalf("round 2 after %d misses: %+v", n, v)
	}
	act(t, g, 0, `{"again":true}`)
	if g.over() || g.Now.Word == "" {
		t.Fatal("again against the tablet starts at once")
	}
}

func TestSaveLoad(t *testing.T) {
	g := newLinked(t, 4)
	act(t, g, 0, `{"set":"fenster"}`)
	act(t, g, 1, `{"pick":"e"}`)
	b, _ := g.Save()
	h, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := h.Save()
	if string(b) != string(c) {
		t.Fatalf("load changed the game:\n%s\n%s", b, c)
	}
	for name, s := range map[string]string{
		"twice":        strings.Replace(string(b), `"picked":"e"`, `"picked":"ee"`, 1),
		"odd letter":   strings.Replace(string(b), `"picked":"e"`, `"picked":"1"`, 1),
		"wrong setter": strings.Replace(string(b), `"setter":0`, `"setter":1`, 1),
		"long word":    strings.Replace(string(b), `"fenster"`, `"fensterfensterfenster"`, 1),
		"no list word": strings.Replace(strings.Replace(string(b), `"linked"`, `"tablet"`, 1), `"first":0`, `"first":1`, 1),
		"rounds":       strings.Replace(string(b), `"rounds":4`, `"rounds":5`, 1),
		"unknown":      strings.Replace(string(b), `{"mode"`, `{"x":1,"mode"`, 1),
		"again early":  strings.Replace(string(b), `"again":[false,false]`, `"again":[true,false]`, 1),
		"after end":    strings.Replace(string(b), `"picked":"e"`, `"picked":"abcdghijk"`, 1),
	} {
		if s == string(b) {
			t.Fatalf("%s: the case did not change the file", name)
		}
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
}

// The tablet's check of the room's views: a hostile room can not pass a strange view on.
func TestCheckRefusesHostileViews(t *testing.T) {
	g := newLinked(t, 2)
	act(t, g, 0, `{"set":"fenster"}`)
	good, _ := json.Marshal(g.ViewFor(1))
	if err := CheckView(good); err != nil {
		t.Fatal(err)
	}
	s := string(good)
	for name, bad := range map[string]string{
		"unknown":  strings.Replace(s, `{"mode"`, `{"evil":1,"mode"`, 1),
		"trailing": s + `{}`,
		"phase":    strings.Replace(s, `"phase":"guess"`, `"phase":"boom"`, 1),
		"slots":    strings.Replace(s, `"slots":[`, `"slots":["a","a","a","a","a","a","a","a","a","a","a","a","a",`, 1),
		"slot":     strings.Replace(s, `"slots":["",`, `"slots":["ab",`, 1),
		"rounds":   strings.Replace(s, `"rounds":2`, `"rounds":200000`, 1),
		"misses":   strings.Replace(s, `"misses":0`, `"misses":-1`, 1),
		"word":     strings.Replace(s, `"word":""`, `"word":"<b>x</b>"`, 1),
		"status":   strings.Replace(s, `"status":"`, `"status":"`+strings.Repeat("x", 300), 1),
		"picked":   strings.Replace(s, `"picked":[]`, `"picked":["a","a"]`, 1),
		"hits":     strings.Replace(s, `"hits":[]`, `"hits":["e"]`, 1),
		"not json": `[1,2,3]`,
		"too big":  `{"status":"` + strings.Repeat("x", kit.MaxSave+1) + `"}`,
		"lang":     strings.Replace(s, `"lang":"en"`, `"lang":"xx"`, 1),
		"alpha":    strings.Replace(s, `"alpha":"`, `"alpha":"<`, 1),
	} {
		if bad == s {
			t.Fatalf("%s: the case did not change the view", name)
		}
		if err := CheckView(json.RawMessage(bad)); err == nil {
			t.Errorf("%s: passed the check", name)
		}
	}
}

func TestActRefuses(t *testing.T) {
	g := newLinked(t, 2)
	for _, a := range []string{`{}`, `{"pick":"a","next":true}`, `{"set":"ab"}`, `{"set":"abc1"}`,
		`{"set":"` + strings.Repeat("a", 13) + `"}`, `{"again":true}`, `{"next":true}`, `{"x":1}`, `[]`} {
		refuse(t, g, 0, a)
	}
	refuse(t, g, 2, `{"set":"haus"}`)
	refuse(t, g, -1, `{"set":"haus"}`)
}
