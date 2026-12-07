package wordlists

import (
	_ "embed"
	"strings"
	"testing"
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
	}
	if n < 12 {
		t.Fatalf("deny.txt holds only %d words", n)
	}
}
