// Package wordlists holds the German and English word lists of the word games (from Scribble.rs, BSD 3-Clause;
// see README.md). It is not a game and has no line in games.list.
package wordlists

import (
	_ "embed"
	"strings"
	"unicode/utf8"
)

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
