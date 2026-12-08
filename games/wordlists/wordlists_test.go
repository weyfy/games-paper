package wordlists

import (
	_ "embed"
	"strings"
	"testing"
	"unicode/utf8"
)

//go:embed deny.txt
var deny string

func TestLists(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		five := Words(lang, 5, 5)
		long := Words(lang, 6, 12)
		if len(five) < 400 || len(long) < 2000 {
			t.Fatalf("%s: %d five-letter, %d long words", lang, len(five), len(long))
		}
		for _, w := range append(five, long...) {
			if !Valid(lang, w) {
				t.Fatalf("%s: bad word %q", lang, w)
			}
		}
		if !Has(lang, five[0]) || Has(lang, "qqqqq") {
			t.Fatal("Has")
		}
	}
	if Valid("en", "äpfel") || !Valid("de", "äpfel") || Valid("de", "") || Valid("de", "a b") {
		t.Fatal("Valid")
	}
}

// No word of the deny list (deny.txt) is in a list: a word game never gives it as the answer.
func TestDenyList(t *testing.T) {
	n := 0
	for _, line := range strings.Split(deny, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lang, word, ok := strings.Cut(line, ":")
		if !ok || (lang != "de" && lang != "en") || !Valid(lang, word) {
			t.Fatalf("deny.txt: bad line %q", line)
		}
		n++
		if Has(lang, word) {
			t.Errorf("%s: %q is in the list although deny.txt holds it", lang, word)
		}
		if IsWord(lang, word) {
			t.Errorf("%s: %q is in the check list although deny.txt holds it", lang, word)
		}
	}
	if n < 12 {
		t.Fatalf("deny.txt holds only %d words", n)
	}
}

//go:embed check-de-four.txt
var testDe4 string

//go:embed check-en-four.txt
var testEn4 string

//go:embed check-de-six.txt
var testDe6 string

//go:embed check-en-six.txt
var testEn6 string

// The check lists of four, five and six letters: every answer of a length is in its check list, a common word is a
// word, nonsense is not, and no list holds a word of another length.
func TestCheckLists(t *testing.T) {
	for _, c := range []struct {
		lang      string
		n         int
		file      string
		min       int
		yes, no   []string
		otherLang string
	}{
		{"de", 4, testDe4, 3000, []string{"haus", "baum", "hand", "käse"}, []string{"qqqq", "abcd", "Haus", "haus "}, "tree"},
		{"de", 5, checkDe, 8000, []string{"apfel", "bäume", "hände", "katze", "gehst", "weiße", "größe", "äpfel"}, []string{"qqqqq", "zzzzz", "abcde", "äpfal", "kätze", "Apfel"}, "night"},
		{"de", 6, testDe6, 18000, []string{"garten", "straße", "häuser", "blumen"}, []string{"qqqqqq", "abcdef", "Garten"}, "guitar"},
		{"en", 4, testEn4, 3000, []string{"tree", "word", "home", "fish"}, []string{"qqqq", "abcd", "Tree"}, "käse"},
		{"en", 5, checkEn, 6000, []string{"apple", "house", "crane", "night", "water", "tries", "words"}, []string{"qqqqq", "zzzzz", "abcde", "aeiou", "xyzzy", "Apple"}, "äpfel"},
		{"en", 6, testEn6, 10000, []string{"garden", "letter", "orange", "guitar"}, []string{"qqqqqq", "abcdef", "xyzzyx", "Garden"}, "straße"},
	} {
		lines := strings.Split(strings.TrimSuffix(c.file, "\n"), "\n")
		if len(lines) < c.min || CheckSize(c.lang, c.n) != len(lines) {
			t.Fatalf("%s %d: %d lines, %d in the list", c.lang, c.n, len(lines), CheckSize(c.lang, c.n))
		}
		for i, w := range lines {
			if utf8.RuneCountInString(w) != c.n || !Valid(c.lang, w) {
				t.Fatalf("%s %d: bad line %d %q", c.lang, c.n, i+1, w)
			}
			if i > 0 && lines[i-1] >= w {
				t.Fatalf("%s %d: line %d %q is not in byte order after %q", c.lang, c.n, i+1, w, lines[i-1])
			}
		}
		for _, w := range c.yes {
			if !IsWord(c.lang, w) {
				t.Errorf("%s: %q is refused", c.lang, w)
			}
		}
		for _, w := range append(c.no, c.otherLang) {
			if IsWord(c.lang, w) {
				t.Errorf("%s: %q passes as a word", c.lang, w)
			}
		}
		missing := 0
		for _, w := range Words(c.lang, c.n, c.n) {
			if !IsWord(c.lang, w) {
				missing++
				t.Errorf("%s: the answer %q is not in the check list of %d letters", c.lang, w, c.n)
			}
		}
		if missing == 0 && len(Words(c.lang, c.n, c.n)) < 300 {
			t.Fatalf("%s %d: too few answers", c.lang, c.n)
		}
	}
	for _, n := range []int{3, 7} {
		if CheckSize("de", n) != 0 || CheckWords("en", n) != nil || IsWord("en", strings.Repeat("a", n)) {
			t.Fatalf("a check list of %d letters", n)
		}
	}
}

// Every line of rude.txt is a comment or a known language, a colon and a word of that language's alphabet, once.
func TestRudeList(t *testing.T) {
	seen := map[string]bool{}
	n := 0
	for i, line := range strings.Split(rude, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lang, w, ok := strings.Cut(line, ":")
		if !ok || (lang != "de" && lang != "en") || !Valid(lang, w) || seen[line] {
			t.Fatalf("rude.txt line %d: %q", i+1, line)
		}
		seen[line] = true
		if !IsRude(lang, w) {
			t.Fatalf("rude.txt line %d: IsRude says no", i+1)
		}
		n++
	}
	if n < 100 {
		t.Fatalf("rude.txt holds %d words", n)
	}
	if IsRude("en", "apple") || IsRude("de", "") || IsRude("xx", "apple") {
		t.Fatal("IsRude says yes to a plain word")
	}
}
