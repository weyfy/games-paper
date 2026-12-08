// Package words is Hidden word: the tablet hides a word of four, five or six letters in German or English, and
// the player finds it. After each guess every letter shows: right place, in the word elsewhere, or not in the
// word. The level gives the number of tries (triesFor). A guess must be a real word of the language's check list
// of that length (games/wordlists); a non-word costs no row. The word of the day is the same on every tablet with
// the same date, language, length and version: it comes from the date and the word list, not a network. It can be
// played again; nothing locks.
// The end reads as a game against the tablet at a level (helper/records.go): won and lost per level, the rosette,
// "Try level N?". The id stays "words", so a save of an older version (Five letters) still loads.
package words

import (
	"encoding/json"
	"hash/fnv"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gamespaper/games/wordlists"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "words", Title: "Hidden word", Blurb: "Find the word the tablet hides. Four to six letters.",
		New: newGame, Load: load}
}

const (
	minLen  = wordlists.MinCheck
	maxLen  = wordlists.MaxCheck
	levels  = 3  // Gentle, Fair, Strong (shell/Levels.qml)
	maxDays = 40 // the days an older save kept; such a save holds at most this many
	dateFmt = "2006-01-02"
)

// triesFor gives the tries per length and level (Gentle, Fair, Strong). Fair is the number with which a plain
// solver (TestTriesFromSolver: it guesses the first word of the check list that fits all marks so far) finds about
// nine words of ten, in German and English together; Gentle has two tries more, Strong one less.
var triesFor = map[int][levels]int{
	4: {10, 8, 7},
	5: {9, 7, 6},
	6: {8, 6, 5},
}

func triesAt(n, level int) int { return triesFor[n][level-1] }

// now is the tablet's clock; tests set it.
var now = time.Now

func today() string { return now().Format(dateFmt) }

type state struct {
	Lang    string   `json:"lang"`
	Len     int      `json:"len,omitempty"`   // 4 to 6; 0 in a save of an older version: five letters
	Level   int      `json:"level,omitempty"` // 1 to 3; 0 in a save of an older version: Strong (its six tries)
	Answer  string   `json:"answer"`
	Guesses []string `json:"guesses"`
	Day     string   `json:"day,omitempty"` // the date of the word of the day; "" for a new word
	// An older version kept the days played and a count of guesses per game. Load reads them and lets them go.
	Days   []json.RawMessage `json:"days,omitempty"`
	Counts []int             `json:"counts,omitempty"`
}

// Daily is the word of the day for a language, a length and a date ("2026-12-07"): the same on every tablet with
// the same app version. It hashes the date; no network and no random source.
func Daily(lang string, n int, date string) string {
	ws := wordlists.Words(lang, n, n)
	h := fnv.New64a()
	h.Write([]byte("hidden word " + lang + " " + strconv.Itoa(n) + " " + date))
	return ws[h.Sum64()%uint64(len(ws))]
}

// newGame starts a word. The first start of a new player is four letters, Gentle.
func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Lang  string `json:"lang"`
		Len   int    `json:"len"`
		Level int    `json:"level"`
		Today bool   `json:"today"`
	}{Lang: "de", Len: minLen, Level: 1}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Lang != "de" && o.Lang != "en" {
		return nil, kit.Errorf("the language is de or en")
	}
	if o.Len < minLen || o.Len > maxLen {
		return nil, kit.Errorf("a word has four to six letters")
	}
	if o.Level < 1 || o.Level > levels {
		return nil, kit.Errorf("the level is 1 to 3")
	}
	g := &state{Lang: o.Lang, Len: o.Len, Level: o.Level, Guesses: []string{}}
	if o.Today {
		g.Day = today()
		g.Answer = Daily(o.Lang, o.Len, g.Day)
	} else {
		ws := wordlists.Words(o.Lang, o.Len, o.Len)
		g.Answer = ws[rnd.IntN(len(ws))]
	}
	return g, nil
}

// guessesOK checks the guesses of a saved game: words of the alphabet of the answer's length (a save of 0.6.0 may
// hold a guess that the check list refuses), at most the tries, none after the answer.
func guessesOK(lang, answer string, gs []string, max int) bool {
	if len(gs) > max {
		return false
	}
	n := utf8.RuneCountInString(answer)
	for k, w := range gs {
		if utf8.RuneCountInString(w) != n || !wordlists.Valid(lang, w) || (w == answer && k != len(gs)-1) {
			return false
		}
	}
	return true
}

func dateOK(s string) bool {
	_, err := time.Parse(dateFmt, s)
	return err == nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if g.Lang != "de" && g.Lang != "en" {
		return nil, kit.Errorf("bad file")
	}
	if g.Len == 0 && g.Level == 0 { // a save of 0.6.0 or of the version before: five letters, six tries
		g.Len, g.Level = 5, 3
	}
	if g.Len < minLen || g.Len > maxLen || g.Level < 1 || g.Level > levels || utf8.RuneCountInString(g.Answer) != g.Len {
		return nil, kit.Errorf("bad file")
	}
	// A new word is one of the answers; the word of the day may come from the answers of an older version.
	if g.Day == "" && !wordlists.Has(g.Lang, g.Answer) || g.Day != "" && (!dateOK(g.Day) || !wordlists.IsWord(g.Lang, g.Answer)) {
		return nil, kit.Errorf("bad file")
	}
	if !guessesOK(g.Lang, g.Answer, g.Guesses, triesAt(g.Len, g.Level)) {
		return nil, kit.Errorf("bad guess")
	}
	if len(g.Days) > maxDays || len(g.Counts) > 7 {
		return nil, kit.Errorf("bad file")
	}
	g.Days, g.Counts = nil, nil
	if g.Guesses == nil {
		g.Guesses = []string{}
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) won() bool { n := len(g.Guesses); return n > 0 && g.Guesses[n-1] == g.Answer }

func (g *state) tries() int { return triesAt(g.Len, g.Level) }

func (g *state) over() bool { return g.won() || len(g.Guesses) >= g.tries() }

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
	if utf8.RuneCountInString(w) != g.Len || !wordlists.Valid(g.Lang, w) {
		return kit.Errorf("a guess has %s letters", lenWord[g.Len])
	}
	if !wordlists.IsWord(g.Lang, w) {
		return kit.Errorf("%s is not in the word list. No row is used.", upper(w))
	}
	g.Guesses = append(g.Guesses, w)
	return nil
}

var lenWord = map[int]string{4: "four", 5: "five", 6: "six"}

func upper(w string) string { return strings.ToUpper(w) }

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
	Mode   string         `json:"mode"`  // "tablet": the tablet hid the word; the records read the level
	Level  int            `json:"level"` // 1 Gentle, 2 Fair, 3 Strong
	Lang   string         `json:"lang"`
	Len    int            `json:"len"`
	Tries  int            `json:"tries"`
	Rows   []row          `json:"rows"`
	Keys   map[string]int `json:"keys"` // the best mark of each tried letter
	Over   bool           `json:"over"`
	Won    bool           `json:"won"`
	Answer string         `json:"answer"` // only when the game is over
	Alpha  string         `json:"alpha"`
	Status string         `json:"status"`
	Day    string         `json:"day"`   // the date of the word of the day; "" for a new word
	OnDay  bool           `json:"onDay"` // the screen shows today's word
}

var months = [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September",
	"October", "November", "December"}

// dayName is "7 December" for "2026-12-07".
func dayName(date string) string {
	t, err := time.Parse(dateFmt, date)
	if err != nil {
		return date
	}
	return t.Format("2") + " " + months[t.Month()-1]
}

func plural(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + more
}

func (g *state) View() any {
	v := view{Mode: "tablet", Level: g.Level, Lang: g.Lang, Len: g.Len, Tries: g.tries(), Rows: []row{},
		Keys: map[string]int{}, Over: g.over(), Won: g.won(), Alpha: wordlists.Alphabet(g.Lang), Day: g.Day,
		OnDay: g.Day != "" && g.Day == today()}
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
	left := v.Tries - len(g.Guesses)
	switch {
	case v.Won:
		v.Answer = g.Answer
		v.Status = "Found with " + plural(len(g.Guesses), "guess", "guesses") + "."
	case v.Over:
		v.Answer = g.Answer
		v.Status = "The word was " + upper(g.Answer) + "."
	default:
		v.Status = plural(left, "try", "tries") + " left." // the screen adds what the marks mean
	}
	if g.Day != "" {
		v.Status = "Word of " + dayName(g.Day) + ". " + v.Status
	}
	return v
}
