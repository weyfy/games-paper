package letters

import (
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/kit"
)

func pick(t *testing.T, g *state, c string) error {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"pick": c})
	return g.Act(b)
}

func TestWinAndLose(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		g0, err := newGame(json.RawMessage(`{"lang":"`+lang+`"}`), kit.Rand(5, 6))
		if err != nil {
			t.Fatal(err)
		}
		g := g0.(*state)
		if n := len([]rune(g.Word)); n < minLen || n > maxLen {
			t.Fatalf("word length %d", n)
		}
		if pick(t, g, "ab") == nil || pick(t, g, "1") == nil {
			t.Fatal("a bad pick passed")
		}
		for _, r := range g.Word {
			if !strings.ContainsRune(g.Picked, r) {
				if err := pick(t, g, string(r)); err != nil {
					t.Fatal(err)
				}
			}
		}
		if v := g.View().(view); !v.Won || !v.Over || v.Misses != 0 {
			t.Fatalf("%s: not won: %+v", lang, v)
		}
		if pick(t, g, "q") == nil {
			t.Fatal("a pick after the end passed")
		}
	}
	g := &state{Lang: "en", Word: "elephant"}
	misses := 0
	for _, c := range "zyxwvuqrsk" {
		if err := pick(t, g, string(c)); err != nil {
			if misses == maxMisses {
				break
			}
			t.Fatal(err)
		}
		misses++
	}
	v := g.View().(view)
	if !v.Over || v.Won || v.Misses != maxMisses || strings.Join(v.Slots, "") != "elephant" {
		t.Fatalf("no loss: %+v", v)
	}
	if !v.Hidden[0] {
		t.Fatal("hidden letters are not marked")
	}
}

func TestRepeatAndUmlaut(t *testing.T) {
	g := &state{Lang: "de", Word: "kühlschrank"}
	if err := pick(t, g, "Ü"); err != nil {
		t.Fatal(err)
	}
	if pick(t, g, "ü") == nil {
		t.Fatal("a repeated letter passed")
	}
	if v := g.View().(view); v.Slots[1] != "ü" || v.Slots[0] != "" {
		t.Fatalf("slots %q", v.Slots)
	}
	e := &state{Lang: "en", Word: "elephant"}
	if pick(t, e, "ü") == nil {
		t.Fatal("an umlaut passed in English")
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	g := &state{Lang: "en", Word: "elephant"}
	pick(t, g, "e")
	pick(t, g, "z")
	data, _ := g.Save()
	h, err := load(data)
	if err != nil || h.(*state).Picked != "ez" {
		t.Fatal(err)
	}
	for k, b := range []string{
		`{"lang":"en","word":"zzzzzzzz","picked":""}`,
		`{"lang":"xx","word":"elephant","picked":""}`,
		`{"lang":"en","word":"elephant","picked":"ee"}`,
		`{"lang":"en","word":"elephant","picked":"1"}`,
		`{"lang":"en","word":"elephant","picked":"elphantq"}`,
		`{"lang":"en","word":"elephant","picked":"bcdfgijkm"}`,
		`{"lang":"en","word":"elephant","picked":"","extra":1}`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}
