package words

import (
	"encoding/json"
	"fmt"
	"testing"

	"gamespaper/kit"
)

func TestMarks(t *testing.T) {
	for _, c := range []struct {
		a, g string
		m    string
	}{
		{"apfel", "apfel", "[2 2 2 2 2]"},
		{"apfel", "lampe", "[1 1 0 1 1]"},
		{"abbey", "babes", "[1 1 2 2 0]"},
		{"allee", "lllll", "[0 2 2 0 0]"},
		{"eagle", "eeeee", "[2 0 0 0 2]"},
		{"bäume", "räume", "[0 2 2 2 2]"},
	} {
		if got := fmt.Sprint(Marks(c.a, c.g)); got != c.m {
			t.Errorf("%s/%s: %s, want %s", c.a, c.g, got, c.m)
		}
	}
}

func TestPlay(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		g, err := newGame(json.RawMessage(`{"lang":"`+lang+`"}`), kit.Rand(1, 2))
		if err != nil {
			t.Fatal(err)
		}
		s := g.(*state)
		if s.Act(json.RawMessage(`{"guess":"abc"}`)) == nil || s.Act(json.RawMessage(`{"guess":"ab1de"}`)) == nil {
			t.Fatal("a bad guess passed")
		}
		if lang == "en" && s.Act(json.RawMessage(`{"guess":"äpfel"}`)) == nil {
			t.Fatal("an umlaut passed in English")
		}
		for i := 0; i < 5; i++ {
			if err := s.Act(json.RawMessage(`{"guess":"zzzzz"}`)); err != nil && s.Answer != "zzzzz" {
				t.Fatal(err)
			}
		}
		if v := s.View().(view); v.Over || v.Answer != "" {
			t.Fatal("the answer shows early")
		}
		s.Act(json.RawMessage(fmt.Sprintf(`{"guess":%q}`, s.Answer)))
		if v := s.View().(view); !v.Won || !v.Over {
			t.Fatalf("not won: %+v", v)
		}
		if s.Act(json.RawMessage(`{"guess":"abcde"}`)) == nil {
			t.Fatal("a guess after the end passed")
		}
		data, _ := s.Save()
		if _, err := load(data); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoseAndHostileFiles(t *testing.T) {
	g, _ := newGame(json.RawMessage(`{"lang":"en"}`), kit.Rand(3, 3))
	s := g.(*state)
	for i := 0; i < 6; i++ {
		s.Act(json.RawMessage(`{"guess":"qqqqq"}`))
	}
	if v := s.View().(view); !v.Over || v.Won || v.Answer != s.Answer {
		t.Fatal("no loss")
	}
	for k, b := range []string{
		`{"lang":"en","answer":"qqqqq","guesses":[]}`,
		`{"lang":"fr","answer":"apple","guesses":[]}`,
		`{"lang":"en","answer":"apple","guesses":["a"]}`,
		`{"lang":"en","answer":"apple","guesses":["apple","bbbbb"]}`,
		`{"lang":"en","answer":"apple","guesses":["aaaaa","aaaaa","aaaaa","aaaaa","aaaaa","aaaaa","aaaaa"]}`,
		`{"lang":"en","answer":"apple","guesses":["äpfel"]}`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}
