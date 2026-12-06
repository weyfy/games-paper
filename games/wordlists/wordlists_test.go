package wordlists

import "testing"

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
