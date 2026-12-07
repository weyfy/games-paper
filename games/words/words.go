// Package words is a five-letter word game in German or English: guess the hidden word in six tries.
// After each guess every letter shows: right place, in the word elsewhere, or not in the word.
// Any five letters count as a guess (the lists are too small to check guesses against them).
package words

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"unicode/utf8"

	"gamespaper/games/wordlists"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "words", Title: "Five letters", Blurb: "Find the hidden word in six tries. German or English.",
		New: newGame, Load: load}
}

const (
	length = 5
	tries  = 6
)

type state struct {
	Lang    string   `json:"lang"`
	Answer  string   `json:"answer"`
	Guesses []string `json:"guesses"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Lang string `json:"lang"`
	}{Lang: "de"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Lang != "de" && o.Lang != "en" {
		return nil, kit.Errorf("the language is de or en")
	}
	ws := wordlists.Words(o.Lang, length, length)
	return &state{Lang: o.Lang, Answer: ws[rnd.IntN(len(ws))], Guesses: []string{}}, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if (g.Lang != "de" && g.Lang != "en") || !wordlists.Has(g.Lang, g.Answer) || utf8.RuneCountInString(g.Answer) != length ||
		len(g.Guesses) > tries {
		return nil, kit.Errorf("bad file")
	}
	for k, w := range g.Guesses {
		if !g.ok(w) || (w == g.Answer && k != len(g.Guesses)-1) {
			return nil, kit.Errorf("bad guess")
		}
	}
	if g.Guesses == nil {
		g.Guesses = []string{}
	}
	return g, nil
}

func (g *state) ok(w string) bool {
	return utf8.RuneCountInString(w) == length && wordlists.Valid(g.Lang, w)
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) won() bool { n := len(g.Guesses); return n > 0 && g.Guesses[n-1] == g.Answer }

func (g *state) over() bool { return g.won() || len(g.Guesses) == tries }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Guess *string `json:"guess"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	if a.Guess == nil {
		return kit.Errorf("unknown action")
	}
	if g.over() {
		return kit.Errorf("the game is over: tap New")
	}
	w := strings.ToLower(*a.Guess)
	if !g.ok(w) {
		return kit.Errorf("a guess has five letters")
	}
	g.Guesses = append(g.Guesses, w)
	return nil
}

// Marks: 2 right place, 1 in the word elsewhere, 0 not in the word. A letter that the answer holds once
// gets a mark only once, the right place first.
func Marks(answer, guess string) []int {
	a, gs := []rune(answer), []rune(guess)
	m := make([]int, len(gs))
	left := map[rune]int{}
	for i, r := range a {
		if gs[i] == r {
			m[i] = 2
		} else {
			left[r]++
		}
	}
	for i, r := range gs {
		if m[i] == 0 && left[r] > 0 {
			m[i] = 1
			left[r]--
		}
	}
	return m
}

type row struct {
	Letters []string `json:"letters"`
	Marks   []int    `json:"marks"`
}

type view struct {
	Lang   string         `json:"lang"`
	Rows   []row          `json:"rows"`
	Keys   map[string]int `json:"keys"` // the best mark of each tried letter
	Over   bool           `json:"over"`
	Won    bool           `json:"won"`
	Answer string         `json:"answer"` // only when the game is over
	Alpha  string         `json:"alpha"`
	Status string         `json:"status"`
}

func (g *state) View() any {
	v := view{Lang: g.Lang, Rows: []row{}, Keys: map[string]int{}, Over: g.over(), Won: g.won(), Alpha: wordlists.Alphabet(g.Lang)}
	for _, w := range g.Guesses {
		m := Marks(g.Answer, w)
		r := row{Marks: m}
		for i, c := range []rune(w) {
			r.Letters = append(r.Letters, string(c))
			if k, seen := v.Keys[string(c)]; !seen || m[i] > k {
				v.Keys[string(c)] = m[i]
			}
		}
		v.Rows = append(v.Rows, r)
	}
	switch {
	case v.Won:
		v.Status = "Found in " + [7]string{"", "one try", "two tries", "three tries", "four tries", "five tries", "six tries"}[len(g.Guesses)] + "."
	case v.Over:
		v.Answer = g.Answer
		v.Status = "The word was " + strings.ToUpper(g.Answer) + "."
	default:
		v.Status = "Type five letters, then Enter." // the screen adds what the marks mean
	}
	if v.Won {
		v.Answer = g.Answer
	}
	return v
}
