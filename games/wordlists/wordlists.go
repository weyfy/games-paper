// Package wordlists holds the word lists of the word games (README.md): the answers in German and English
// (de.txt, en.txt, from Scribble.rs, BSD 3-Clause), and the words of four, five and six letters a guess may be
// (check-de*.txt, CC0; check-en*.txt, SCOWL licence). It is not a game and has no line in games.list.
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

//go:embed rude.txt
var rude string

var (
	rudeOnce sync.Once
	rudeSet  map[string]bool // "de:word"
)

// IsRude reports whether word is on the language's list of rude words (rude.txt): slurs, sexual and crude words,
// insults. Word steps never shows one by itself; a player may still type one.
func IsRude(lang, word string) bool {
	rudeOnce.Do(func() {
		rudeSet = map[string]bool{}
		for _, line := range strings.Split(rude, "\n") {
			if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
				rudeSet[line] = true
			}
		}
	})
	return rudeSet[lang+":"+word]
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
