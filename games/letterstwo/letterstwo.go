// Package letterstwo is the word-guessing game of Letters for two players. One player sets a word, the
// other finds it letter by letter before too many misses; then the roles swap. A match counts the rounds
// won. Against the tablet, the tablet sets words from the built-in list and the player finds them.
// Linked through the game room (room/), each seat sees only its own view: the guesser's view never holds
// the word, only the letters found.
package letterstwo

import (
	_ "embed"
	"encoding/json"
	"math/rand/v2"
	"strings"
	"time"
	"unicode/utf8"

	"gamespaper/games/wordlists"
	"gamespaper/kit"
)

//go:embed rules.md
var Rules string

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "letterstwo", Title: "Letters for two",
		Blurb: "Set a word, find theirs. On two tablets, or against the tablet.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	minSet    = 3  // the shortest word a player may set
	maxLen    = 12 // the longest word
	minList   = 6  // the tablet's words: six to twelve letters
	maxPicked = 30 // the longest alphabet (German)
)

// misses allowed per level against the tablet; a linked game allows eight.
var levelMisses = [4]int{0, 10, 8, 6}

const linkedMisses = 8

type round struct {
	Setter int    `json:"setter"` // the seat that set the word; 1 is the tablet against the tablet
	Word   string `json:"word"`   // "" while the setter types it
	Picked string `json:"picked"` // the letters tried, in order
}

type state struct {
	Mode   string  `json:"mode"` // "tablet" or "linked"
	Lang   string  `json:"lang"`
	Level  int     `json:"level"`
	Rounds int     `json:"rounds"`
	First  int     `json:"first"` // the setter of the first round
	Done   []round `json:"done"`
	Now    *round  `json:"now"` // nil between two rounds and after the last
	Again  [2]bool `json:"again"`
	rnd    *rand.Rand
}

type options struct {
	Mode   string `json:"mode"`
	Lang   string `json:"lang"`
	Level  int    `json:"level"`
	Rounds int    `json:"rounds"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Mode: "tablet", Lang: "de", Level: 2, Rounds: 4}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Mode != "tablet" && o.Mode != "linked" {
		return nil, kit.Errorf("the mode is tablet or two tablets")
	}
	if o.Lang != "de" && o.Lang != "en" {
		return nil, kit.Errorf("the language is de or en")
	}
	if o.Level < 1 || o.Level > 3 {
		return nil, kit.Errorf("the level is 1, 2 or 3")
	}
	if o.Rounds != 2 && o.Rounds != 4 && o.Rounds != 6 {
		return nil, kit.Errorf("a match has 2, 4 or 6 rounds")
	}
	g := &state{Mode: o.Mode, Lang: o.Lang, Level: o.Level, Rounds: o.Rounds, Done: []round{}, rnd: rnd}
	if o.Mode == "tablet" {
		g.First = 1
	}
	g.begin()
	return g, nil
}

// begin starts the next round: the tablet sets its word at once; a player types one.
func (g *state) begin() {
	setter := (g.First + len(g.Done)) % 2
	if g.Mode == "tablet" {
		setter = 1
	}
	g.Now = &round{Setter: setter}
	if g.Mode == "tablet" {
		ws := wordlists.Words(g.Lang, minList, maxLen)
		g.Now.Word = ws[g.rnd.IntN(len(ws))]
	}
}

func (g *state) maxMisses() int {
	if g.Mode == "linked" {
		return linkedMisses
	}
	return levelMisses[g.Level]
}

func misses(r round) int {
	n := 0
	for _, c := range r.Picked {
		if !strings.ContainsRune(r.Word, c) {
			n++
		}
	}
	return n
}

func found(r round) bool {
	if r.Word == "" {
		return false
	}
	for _, c := range r.Word {
		if !strings.ContainsRune(r.Picked, c) {
			return false
		}
	}
	return true
}

func (g *state) finished(r round) bool { return found(r) || misses(r) >= g.maxMisses() }

// over: the match has ended.
func (g *state) over() bool { return len(g.Done) >= g.Rounds }

// score is the rounds won per seat: the guesser wins a round by finding the word, else the setter.
func (g *state) score() [2]int {
	var s [2]int
	for _, r := range g.Done {
		if found(r) {
			s[1-r.Setter]++
		} else {
			s[r.Setter]++
		}
	}
	return s
}

// setWord checks a word a player sets: three to twelve letters of the language; no list.
func setWord(lang, w string) (string, error) {
	w = strings.ToLower(strings.TrimSpace(w))
	n := utf8.RuneCountInString(w)
	if n < minSet || n > maxLen {
		return "", kit.Errorf("a word has 3 to 12 letters")
	}
	if !wordlists.Valid(lang, w) {
		return "", kit.Errorf("use only the letters on the keys")
	}
	return w, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.valid(); err != nil {
		return nil, err
	}
	g.rnd = kit.Rand(uint64(len(g.Done)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) valid() error {
	bad := kit.Errorf("bad file")
	if (g.Mode != "tablet" && g.Mode != "linked") || (g.Lang != "de" && g.Lang != "en") ||
		g.Level < 1 || g.Level > 3 || (g.Rounds != 2 && g.Rounds != 4 && g.Rounds != 6) ||
		g.First < 0 || g.First > 1 || g.Done == nil || len(g.Done) > g.Rounds {
		return bad
	}
	if g.Mode == "tablet" && (g.First != 1 || g.Again[1]) {
		return bad
	}
	check := func(r round, i int, done bool) error {
		want := (g.First + i) % 2
		if g.Mode == "tablet" {
			want = 1
		}
		if r.Setter != want {
			return bad
		}
		if r.Word == "" {
			if done || r.Picked != "" || g.Mode == "tablet" {
				return bad
			}
		} else if w, err := setWord(g.Lang, r.Word); err != nil || w != r.Word ||
			(g.Mode == "tablet" && !wordlists.Has(g.Lang, r.Word)) {
			return bad
		}
		if utf8.RuneCountInString(r.Picked) > maxPicked {
			return bad
		}
		seen := map[rune]bool{}
		part := round{Setter: r.Setter, Word: r.Word}
		for _, c := range r.Picked {
			if seen[c] || !strings.ContainsRune(wordlists.Alphabet(g.Lang), c) || g.finished(part) {
				return bad // a letter twice, a strange letter, or a letter after the end of the round
			}
			seen[c] = true
			part.Picked += string(c)
		}
		if g.finished(r) != done {
			return bad
		}
		return nil
	}
	for i, r := range g.Done {
		if err := check(r, i, true); err != nil {
			return err
		}
	}
	if g.Now != nil {
		if g.over() {
			return bad
		}
		if err := check(*g.Now, len(g.Done), false); err != nil {
			return err
		}
	} else if len(g.Done) == 0 {
		return bad
	}
	if !g.over() && (g.Again[0] || g.Again[1]) {
		return bad
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// FirstSeat is the seat that sets the first word (kit.Starter).
func (g *state) FirstSeat() int { return g.First }

// Outcome tells the room whether the match is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) {
	s := g.score()
	return g.over(), kit.Lead(s[0], s[1])
}

// Seats: two players on two devices in a linked game; one against the tablet.
func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

type action struct {
	Set   *string `json:"set"`
	Pick  *string `json:"pick"`
	Next  bool    `json:"next"`
	Again bool    `json:"again"`
}

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	n := 0
	for _, b := range []bool{a.Set != nil, a.Pick != nil, a.Next, a.Again} {
		if b {
			n++
		}
	}
	if n != 1 {
		return kit.Errorf("unknown action")
	}
	switch {
	case a.Again:
		if !g.over() {
			return kit.Errorf("the match is still on")
		}
		g.Again[seat] = true
		if g.Mode == "linked" && !(g.Again[0] && g.Again[1]) {
			return nil
		}
		g.Done, g.Again = []round{}, [2]bool{}
		if g.Mode == "linked" {
			g.First = 1 - g.First // the other player sets first in the next match
		}
		g.begin()
	case a.Next:
		if g.over() {
			return kit.Errorf("the match is over")
		}
		if g.Now != nil {
			return kit.Errorf("the round is still on")
		}
		g.begin()
	case a.Set != nil:
		if g.Now == nil || g.Now.Word != "" {
			return kit.Errorf("no word to set now")
		}
		if seat != g.Now.Setter {
			return kit.Errorf("the other player sets the word")
		}
		w, err := setWord(g.Lang, *a.Set)
		if err != nil {
			return err
		}
		g.Now.Word = w
	case a.Pick != nil:
		if g.Now == nil || g.Now.Word == "" {
			return kit.Errorf("no word to find now")
		}
		if seat == g.Now.Setter || g.Mode == "tablet" && seat != 0 {
			return kit.Errorf("the other player finds the word")
		}
		r := []rune(strings.ToLower(*a.Pick))
		if len(r) != 1 || !strings.ContainsRune(wordlists.Alphabet(g.Lang), r[0]) {
			return kit.Errorf("pick one letter")
		}
		if strings.ContainsRune(g.Now.Picked, r[0]) {
			return kit.Errorf("that letter is tried already")
		}
		g.Now.Picked += string(r[0])
		if g.finished(*g.Now) {
			g.Done = append(g.Done, *g.Now)
			g.Now = nil
		}
	}
	return nil
}
