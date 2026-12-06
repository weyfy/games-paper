// Package letters is a guess-the-word game in German or English: pick letters one by one; eight wrong
// letters lose. The misses show as eight boxes, not as a gallows.
package letters

import (
	"encoding/json"
	"math/rand/v2"
	"strings"

	"gamespaper/games/wordlists"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "letters", Title: "Letters", Blurb: "Find a long word letter by letter. German or English.",
		New: newGame, Load: load}
}

const (
	minLen    = 6
	maxLen    = 12
	maxMisses = 8
)

type state struct {
	Lang   string `json:"lang"`
	Word   string `json:"word"`
	Picked string `json:"picked"` // the letters tried so far, in order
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
	ws := wordlists.Words(o.Lang, minLen, maxLen)
	return &state{Lang: o.Lang, Word: ws[rnd.IntN(len(ws))]}, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if (g.Lang != "de" && g.Lang != "en") || !wordlists.Has(g.Lang, g.Word) {
		return nil, kit.Errorf("bad file")
	}
	seen := map[rune]bool{}
	for _, r := range g.Picked {
		if seen[r] || !strings.ContainsRune(wordlists.Alphabet(g.Lang), r) {
			return nil, kit.Errorf("bad letters")
		}
		seen[r] = true
	}
	// No letter may follow the end of the game.
	p := g.Picked
	g.Picked = ""
	for _, r := range p {
		if g.over() {
			return nil, kit.Errorf("letters after the end")
		}
		g.Picked += string(r)
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) misses() int {
	n := 0
	for _, r := range g.Picked {
		if !strings.ContainsRune(g.Word, r) {
			n++
		}
	}
	return n
}

func (g *state) found() bool {
	for _, r := range g.Word {
		if !strings.ContainsRune(g.Picked, r) {
			return false
		}
	}
	return true
}

func (g *state) over() bool { return g.found() || g.misses() >= maxMisses }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Pick *string `json:"pick"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	if a.Pick == nil {
		return kit.Errorf("unknown action")
	}
	if g.over() {
		return kit.Errorf("the game is over: tap New")
	}
	r := []rune(strings.ToLower(*a.Pick))
	if len(r) != 1 || !strings.ContainsRune(wordlists.Alphabet(g.Lang), r[0]) {
		return kit.Errorf("pick one letter")
	}
	if strings.ContainsRune(g.Picked, r[0]) {
		return kit.Errorf("that letter is tried already")
	}
	g.Picked += string(r[0])
	return nil
}

type view struct {
	Lang   string   `json:"lang"`
	Slots  []string `json:"slots"` // a found letter, or "" for a hidden one; all letters once over
	Hidden []bool   `json:"hidden"`
	Picked []string `json:"picked"`
	Hits   []string `json:"hits"`
	Misses int      `json:"misses"`
	Max    int      `json:"max"`
	Over   bool     `json:"over"`
	Won    bool     `json:"won"`
	Alpha  string   `json:"alpha"`
	Status string   `json:"status"`
}

func (g *state) View() any {
	v := view{Lang: g.Lang, Picked: []string{}, Hits: []string{}, Misses: g.misses(), Max: maxMisses, Over: g.over(),
		Won: g.found(), Alpha: wordlists.Alphabet(g.Lang)}
	for _, r := range g.Picked {
		v.Picked = append(v.Picked, string(r))
		if strings.ContainsRune(g.Word, r) {
			v.Hits = append(v.Hits, string(r))
		}
	}
	for _, r := range g.Word {
		known := strings.ContainsRune(g.Picked, r)
		if known || v.Over {
			v.Slots = append(v.Slots, string(r))
		} else {
			v.Slots = append(v.Slots, "")
		}
		v.Hidden = append(v.Hidden, !known)
	}
	left := maxMisses - v.Misses
	switch {
	case v.Won:
		v.Status = "Found."
	case v.Over:
		v.Status = "Eight misses. The word is shown in grey where it was hidden."
	case left == 1:
		v.Status = "One miss left."
	default:
		v.Status = "Tap a letter. " + [9]string{"", "", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight"}[left] + " misses left."
	}
	return v
}
