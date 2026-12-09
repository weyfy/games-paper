// Package wordlists holds the word lists of the word games (README.md): the answers in German and English
// (de.txt, en.txt, from Scribble.rs, BSD 3-Clause), and the words of four, five and six letters a guess may be
// (check-de*.txt, CC0; check-en*.txt, SCOWL licence), and the lists of Crossword tiles of 2 to 13 letters
// (tiles-de.txt, CC0; tiles-en.txt, SCOWL licence). It is not a game and has no line in games.list.
package wordlists

import (
	_ "embed"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"
)

//go:embed check-de.txt
var checkDe string

//go:embed check-en.txt
var checkEn string

//go:embed check-de-four.txt
var checkDe4 string

//go:embed check-en-four.txt
var checkEn4 string

//go:embed check-de-six.txt
var checkDe6 string

//go:embed check-en-six.txt
var checkEn6 string

// CheckLen is the length of the first check lists (five letters). Wordsteps builds its step graph of five letters
// from them, and of four letters from the answers, as before the lists of four and six letters came.
const CheckLen = 5

// MinCheck and MaxCheck are the shortest and the longest words of a check list.
const (
	MinCheck = 4
	MaxCheck = 6
)

var (
	checkOnce sync.Once
	checks    map[string][]string // per language and length ("de5"), sorted in byte order, as the files are
)

func checkList(lang string, n int) []string {
	checkOnce.Do(func() {
		checks = map[string][]string{}
		for k, src := range map[string]string{"de4": checkDe4, "de5": checkDe, "de6": checkDe6,
			"en4": checkEn4, "en5": checkEn, "en6": checkEn6} {
			ws := strings.Fields(src)
			sort.Strings(ws)
			checks[k] = ws
		}
	})
	if lang != "de" {
		lang = "en"
	}
	if n < MinCheck || n > MaxCheck {
		return nil
	}
	return checks[lang+string(rune('0'+n))]
}

// IsWord reports whether word is a word of four, five or six letters in the language's check list: a real word,
// not only letters of the alphabet. The answers of Words(lang, n, n) are all in it (wordlists_test.go).
func IsWord(lang, word string) bool {
	ws := checkList(lang, utf8.RuneCountInString(word))
	i := sort.SearchStrings(ws, word)
	return i < len(ws) && ws[i] == word
}

// CheckWords is a copy of the language's check list of words with n letters, in byte order (none for another n).
func CheckWords(lang string, n int) []string {
	return slices.Clone(checkList(lang, n))
}

// CheckSize is the number of words in the language's check list of n letters.
func CheckSize(lang string, n int) int { return len(checkList(lang, n)) }

//go:embed tiles-de.txt
var tilesDe string

//go:embed tiles-en.txt
var tilesEn string

// TileList is the whole word list of Crossword tiles for a language ("de" or "en"): one word per line, 2 to 13
// letters, byte order. German writes ß as ss and has no capitals; English two- and three-letter words are those of
// short-en.txt (README.md). The file's header (where the list comes from, what was cut) is left out. The text
// lies in the program file; a game builds its search tree from it only when a game in that language starts.
func TileList(lang string) string {
	src := tilesEn
	if lang == "de" {
		src = tilesDe
	}
	return withoutHead(src)
}

// withoutHead: a list without its header, the "#" lines at its top (where the list comes from and what was cut).
func withoutHead(s string) string {
	for strings.HasPrefix(s, "#") {
		_, s, _ = strings.Cut(s, "\n")
	}
	return s
}

//go:embed short-de.txt
var shortDe string

//go:embed short-en.txt
var shortEn string

// Short is the hand list of two- and three-letter words of a language, without its header: German, the words
// every grown reader knows (short-de.txt, the easy levels of Crossword tiles); English, the short words the
// English tiles list takes (short-en.txt).
func Short(lang string) []string {
	src := shortEn
	if lang == "de" {
		src = shortDe
	}
	return strings.Fields(withoutHead(src))
}

//go:embed rude.txt
var rude string

//go:embed rude-allow.txt
var rudeAllow string

// Stem kinds of rude.txt.
const (
	Whole    = iota // the word itself ("stem")
	Begins          // every word that begins with it ("stem*")
	Anywhere        // every word that holds it ("*stem*")
	Only            // the word itself and no question about longer words ("=stem")
)

// A Stem is one line of rude.txt.
type Stem struct {
	Lang, Text string
	Kind       int
	Added      bool // the line begins with "+": a stem of Crossword tiles only, not of Word steps
}

// parseStem reads a line of rude.txt; ok is false for a comment or an empty line.
func parseStem(line string) (s Stem, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return s, false
	}
	line, s.Added = strings.CutPrefix(line, "+")
	s.Lang, s.Text, _ = strings.Cut(line, ":")
	if t, ok := strings.CutSuffix(s.Text, "*"); ok {
		s.Text, s.Kind = t, Begins
		if t, ok := strings.CutPrefix(t, "*"); ok {
			s.Text, s.Kind = t, Anywhere
		}
	} else if t, ok := strings.CutPrefix(s.Text, "="); ok {
		s.Text, s.Kind = t, Only
	}
	return s, true
}

// Stems returns the lines of rude.txt for a language, in file order.
func Stems(lang string) []Stem {
	var out []Stem
	for _, line := range strings.Split(rude, "\n") {
		if s, ok := parseStem(line); ok && s.Lang == lang {
			out = append(out, s)
		}
	}
	return out
}

var (
	rudeOnce sync.Once
	rudeSet  map[string]bool // "de:word": the stems of Word steps
	barred   map[string]*barList
)

// barList: the stems of one language for Barred, by kind, ß written as ss, and the allowed words.
type barList struct {
	whole, begins, anywhere, allow map[string]bool
	longest                        int // bytes of the longest anywhere stem
}

func loadRude() {
	rudeOnce.Do(func() {
		rudeSet = map[string]bool{}
		barred = map[string]*barList{}
		for _, lang := range []string{"de", "en"} {
			barred[lang] = &barList{whole: map[string]bool{}, begins: map[string]bool{}, anywhere: map[string]bool{},
				allow: map[string]bool{}}
		}
		for _, line := range strings.Split(rude, "\n") {
			s, ok := parseStem(line)
			if !ok || barred[s.Lang] == nil {
				continue
			}
			if !s.Added {
				rudeSet[s.Lang+":"+s.Text] = true
			}
			b, t := barred[s.Lang], strings.ReplaceAll(s.Text, "ß", "ss")
			switch s.Kind {
			case Whole, Only:
				b.whole[t] = true
			case Begins:
				b.begins[t] = true
			default:
				b.anywhere[t] = true
				b.longest = max(b.longest, len(t))
			}
		}
		for _, line := range strings.Split(rudeAllow, "\n") {
			line = strings.TrimSpace(line)
			if lang, w, ok := strings.Cut(line, ":"); ok && !strings.HasPrefix(line, "#") && barred[lang] != nil {
				barred[lang].allow[w] = true
			}
		}
	})
}

// IsRude reports whether word is a stem of rude.txt itself (lines without "+"): slurs, sexual and crude words,
// insults. Word steps never shows one by itself; a player may still type one.
func IsRude(lang, word string) bool {
	loadRude()
	return rudeSet[lang+":"+word]
}

// Barred reports whether a stem of rude.txt catches word (ß counts as ss) and rude-allow.txt does not hold it.
// Crossword tiles never lays a barred word on its own; a player may still lay one.
func Barred(lang, word string) bool {
	loadRude()
	b := barred[lang]
	word = strings.ReplaceAll(word, "ß", "ss")
	if b == nil || word == "" || b.allow[word] {
		return false
	}
	if b.whole[word] {
		return true
	}
	for i := 1; i <= len(word); i++ {
		if b.begins[word[:i]] {
			return true
		}
	}
	for i := range len(word) {
		for j := i + 1; j <= len(word) && j-i <= b.longest; j++ {
			if b.anywhere[word[i:j]] {
				return true
			}
		}
	}
	return false
}

// Allowed reports whether rude-allow.txt holds word: a harmless word a stem would catch.
func Allowed(lang, word string) bool {
	loadRude()
	b := barred[lang]
	return b != nil && b.allow[strings.ReplaceAll(word, "ß", "ss")]
}

// Rude returns the stem texts of rude.txt for a language, in file order, without their kinds.
func Rude(lang string) []string {
	var out []string
	for _, s := range Stems(lang) {
		out = append(out, s.Text)
	}
	return out
}

//go:embed de.txt
var de string

//go:embed en.txt
var en string

// Alphabet returns the letters a word of the language may hold.
func Alphabet(lang string) string {
	if lang == "de" {
		return "abcdefghijklmnopqrstuvwxyzäöüß"
	}
	return "abcdefghijklmnopqrstuvwxyz"
}

// Words returns the words of a language ("de" or "en") with min to max letters.
func Words(lang string, min, max int) []string {
	src := en
	if lang == "de" {
		src = de
	}
	var out []string
	for _, w := range strings.Split(src, "\n") {
		if n := utf8.RuneCountInString(w); n >= min && n <= max {
			out = append(out, w)
		}
	}
	return out
}

// Has reports whether word is in the language's list.
func Has(lang, word string) bool {
	n := utf8.RuneCountInString(word)
	for _, w := range Words(lang, n, n) {
		if w == word {
			return true
		}
	}
	return false
}

// Valid reports whether word holds only letters of the language.
func Valid(lang, word string) bool {
	if word == "" {
		return false
	}
	a := Alphabet(lang)
	for _, r := range word {
		if !strings.ContainsRune(a, r) {
			return false
		}
	}
	return true
}
