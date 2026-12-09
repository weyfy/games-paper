package wordlists

import (
	_ "embed"
	"os"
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
// denyLine reads a line of deny.txt: "de:word", or "de:rot13:word" with each letter turned by 13 places.
func denyLine(line string) (lang, word string, ok bool) {
	lang, word, ok = strings.Cut(line, ":")
	if r, is := strings.CutPrefix(word, "rot13:"); is {
		word = strings.Map(func(c rune) rune {
			if c >= 'a' && c <= 'z' {
				return 'a' + (c-'a'+13)%26
			}
			return c
		}, r)
	}
	return lang, word, ok && !strings.HasPrefix(line, "#")
}

func TestDenyList(t *testing.T) {
	n, turned := 0, 0
	for _, line := range strings.Split(deny, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lang, word, ok := denyLine(line)
		if strings.Contains(line, ":rot13:") {
			turned++
			if strings.Contains(TileList(lang), "\n"+word+"\n") {
				t.Errorf("%s: a turned word of deny.txt is in the tiles list (line %q)", lang, line)
			}
		}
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
	if n < 12 || turned < 8 {
		t.Fatalf("deny.txt holds only %d words, %d of them turned", n, turned)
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

// Every line of rude.txt is a comment or a known language, a colon and a stem of that language's alphabet with its
// kind, once; the stems without "+" are those of Word steps (IsRude).
func TestRudeList(t *testing.T) {
	seen := map[string]bool{}
	n, steps := 0, 0
	for i, line := range strings.Split(rude, "\n") {
		s, ok := parseStem(line)
		if !ok {
			continue
		}
		if (s.Lang != "de" && s.Lang != "en") || !Valid(s.Lang, s.Text) || seen[s.Lang+":"+s.Text] {
			t.Fatalf("rude.txt line %d: %q", i+1, line)
		}
		seen[s.Lang+":"+s.Text] = true
		if IsRude(s.Lang, s.Text) == s.Added {
			t.Fatalf("rude.txt line %d: IsRude says %v", i+1, !s.Added)
		}
		if !s.Added {
			steps++
		}
		n++
	}
	if n < 100 || steps < 100 {
		t.Fatalf("rude.txt holds %d stems, %d of Word steps", n, steps)
	}
	if IsRude("en", "apple") || IsRude("de", "") || IsRude("xx", "apple") {
		t.Fatal("IsRude says yes to a plain word")
	}
	for line, want := range map[string]Stem{"de:abc": {"de", "abc", Whole, false}, "+en:abc*": {"en", "abc", Begins, true},
		"de:*abc*": {"de", "abc", Anywhere, false}, "+de:=abc": {"de", "abc", Only, true}} {
		if s, _ := parseStem(line); s != want {
			t.Fatalf("%q reads as %+v", line, s)
		}
	}
}

// Every list word that holds a stem is barred or allowed: a word that begins with any stem, and a word that holds
// a stem of the third kind anywhere. So each longer word of a whole-word stem was read and allowed by hand. The
// allowed words are words of the tiles list that a stem catches. The barred words stay under 2 % of each list.
func TestBarred(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		stems := Stems(lang)
		list := strings.Fields(TileList(lang))
		inList := map[string]bool{}
		for _, w := range list {
			inList[w] = true
		}
		caught := func(w string) bool {
			for _, s := range stems {
				x := strings.ReplaceAll(s.Text, "ß", "ss")
				if s.Kind == Only {
					if w == x {
						return true
					}
					continue
				}
				if strings.HasPrefix(w, x) || s.Kind == Anywhere && strings.Contains(w, x) {
					return true
				}
			}
			return false
		}
		bars := 0
		for _, w := range list {
			b := Barred(lang, w)
			if b {
				bars++
			}
			if b && Allowed(lang, w) || caught(w) && !b && !Allowed(lang, w) {
				t.Errorf("%s: %q holds a stem: barred %v, allowed %v", lang, w, b, Allowed(lang, w))
			}
		}
		for _, line := range strings.Split(rudeAllow, "\n") {
			if l, w, ok := strings.Cut(line, ":"); ok && l == lang && !strings.HasPrefix(line, "#") {
				if !inList[w] || !caught(w) || Barred(lang, w) {
					t.Errorf("rude-allow.txt: %q is no word of the list a stem catches", line)
				}
			}
		}
		for _, s := range stems {
			if x := strings.ReplaceAll(s.Text, "ß", "ss"); !Barred(lang, x) {
				t.Errorf("%s: the stem %q itself is not barred", lang, s.Text)
			}
		}
		share := float64(bars) / float64(len(list))
		t.Logf("%s: %d of %d list words barred (%.2f %%)", lang, bars, len(list), 100*share)
		if share >= 0.02 {
			t.Errorf("%s: %.2f %% of the list barred", lang, 100*share)
		}
	}
	// Kinds: a stem of the first kind bars only itself, of the second its beginnings, of the third any place.
	for _, c := range []struct {
		lang, w string
		want    bool
	}{
		{"en", "asses", true}, {"en", "assess", false}, {"en", "classes", false}, {"en", "class", false},
		{"en", "spicy", true}, {"en", "aspic", false}, {"en", "bullshit", true}, {"en", "scrap", false},
		{"en", "grape", false}, {"en", "basement", false}, {"en", "therapist", false}, {"en", "raccoon", false},
		{"de", "klasse", false}, {"de", "wasser", false}, {"de", "marsch", false}, {"de", "gefickt", true},
		{"de", "scheiße", true}, {"de", "tapisserie", false}, {"de", "methoden", false}, {"de", "", false},
		{"xx", "fuck", false},
		// A line with "=" bars the word alone: the tablet lays no "sex", and "sextet" stays free without a line
		// in the allow list.
		{"en", "sex", true}, {"en", "sextet", false}, {"en", "tit", true}, {"en", "title", false},
		{"en", "ass", true}, {"en", "assail", false}, {"de", "sau", true}, {"de", "sauber", false},
		{"de", "sex", true}, {"de", "sextett", false},
		// Review R: words the tablet laid, and slurs and sexual words no stem caught.
		{"en", "clit", true}, {"en", "poof", true}, {"en", "perv", true}, {"en", "pervade", false},
		{"en", "shag", true}, {"en", "shaggy", false}, {"en", "molest", true}, {"en", "tossers", true},
		{"en", "darkie", true}, {"en", "pickaninny", true}, {"en", "masturbate", true}, {"en", "orgasm", true},
		{"de", "sperma", true}, {"de", "kümmeltürke", true}, {"de", "schwulenpest", true},
		{"de", "schwulenbar", false}, {"de", "onanieren", true}, {"de", "möse", true}, {"de", "furz", true},
	} {
		if Barred(c.lang, c.w) != c.want {
			t.Errorf("Barred(%s, %q) = %v", c.lang, c.w, !c.want)
		}
	}
}

// CROSSTILES_BARRED_FILE: a file of words, "lang:word" or "lang:word must" per line, checked by hand: each is
// barred or allowed, and a word marked "must" is barred.
func TestBarredFile(t *testing.T) {
	p := os.Getenv("CROSSTILES_BARRED_FILE")
	if p == "" {
		t.Skip("CROSSTILES_BARRED_FILE not set")
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for i, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		lang, w, _ := strings.Cut(f[0], ":")
		b, a := Barred(lang, w), Allowed(lang, w)
		if !b && !a || len(f) > 1 && !b {
			t.Errorf("line %d: barred %v, allowed %v", i+1, b, a)
		}
		n++
	}
	t.Logf("%d words checked", n)
}

//go:embed short-en.txt
var testShortEn string

// The lists of Crossword tiles: 2 to 13 letters of the language's alphabet (German without ß), byte order, no
// doubles, no word of deny.txt; English words of two and three letters are exactly those of short-en.txt that the
// list holds, and every word of short-en.txt is in it.
func TestTileLists(t *testing.T) {
	for _, c := range []struct {
		lang     string
		min      int
		yes, no  []string
		alphabet string
	}{
		{"de", 400000, []string{"strasse", "äpfel", "öl", "üb", "haus", "katzen", "zu"}, []string{"straße", "Haus", "a", "qq", "xyzxyz"}, "abcdefghijklmnopqrstuvwxyzäöü"},
		{"en", 100000, []string{"ax", "xi", "ox", "cat", "apple", "words", "jinxed"}, []string{"kg", "km", "bd", "a", "Apple", "äpfel"}, "abcdefghijklmnopqrstuvwxyz"},
	} {
		text := TileList(c.lang)
		if !strings.HasSuffix(text, "\n") {
			t.Fatalf("%s: no newline at the end", c.lang)
		}
		lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
		if len(lines) < c.min {
			t.Fatalf("%s: %d words", c.lang, len(lines))
		}
		set := make(map[string]bool, len(lines))
		for i, w := range lines {
			n := utf8.RuneCountInString(w)
			if n < 2 || n > 13 || strings.Trim(w, c.alphabet) != "" {
				t.Fatalf("%s: bad line %d %q", c.lang, i+1, w)
			}
			if i > 0 && lines[i-1] >= w {
				t.Fatalf("%s: line %d %q is not in byte order after %q", c.lang, i+1, w, lines[i-1])
			}
			set[w] = true
		}
		for _, w := range c.yes {
			if !set[w] {
				t.Errorf("%s: %q is not in the list", c.lang, w)
			}
		}
		for _, w := range c.no {
			if set[w] {
				t.Errorf("%s: %q is in the list", c.lang, w)
			}
		}
		for _, line := range strings.Split(deny, "\n") {
			if lang, w, ok := denyLine(line); ok && lang == c.lang && set[strings.ReplaceAll(w, "ß", "ss")] {
				t.Errorf("%s: a word of deny.txt is in the list (line %q)", c.lang, line)
			}
		}
		if c.lang != "en" {
			continue
		}
		hand := map[string]bool{}
		prev := ""
		for i, w := range strings.Split(strings.TrimSuffix(testShortEn, "\n"), "\n") {
			if strings.HasPrefix(w, "#") {
				continue
			}
			if n := len(w); n < 2 || n > 3 || strings.Trim(w, c.alphabet) != "" || w <= prev {
				t.Fatalf("short-en.txt line %d: %q", i+1, w)
			}
			prev = w
			hand[w] = true
			if !set[w] {
				t.Errorf("short-en.txt: %q is not in tiles-en.txt", w)
			}
		}
		short := 0
		for w := range set {
			if len(w) <= 3 {
				short++
				if !hand[w] {
					t.Errorf("tiles-en.txt: %q has %d letters but is not in short-en.txt", w, len(w))
				}
			}
		}
		if short != len(hand) || short < 500 {
			t.Errorf("tiles-en.txt: %d short words, short-en.txt %d", short, len(hand))
		}
	}
	if TileList("de") == TileList("en") {
		t.Fatal("TileList")
	}
}

// Rude gives the stems of rude.txt for one language, each one Barred says yes to.
func TestRudeWords(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		ws := Rude(lang)
		if len(ws) < 40 {
			t.Fatalf("%s: %d words", lang, len(ws))
		}
		for _, w := range ws {
			if !Barred(lang, w) {
				t.Fatalf("%s: Barred says no to a stem of Rude", lang)
			}
		}
	}
	if Rude("xx") != nil {
		t.Fatal("Rude of an unknown language")
	}
}

// The English tiles list holds no roman numeral of four letters or more (a word of i, v, x, l, c, d, m only), but
// the few words tools/filter-words.sh keeps, and no abbreviation of abbrev-en.txt.
func TestTilesEnCut(t *testing.T) {
	keep := map[string]bool{"civic": true, "civil": true, "dill": true, "livid": true, "mild": true, "mill": true,
		"mimic": true, "vivid": true}
	data, err := os.ReadFile("abbrev-en.txt")
	if err != nil {
		t.Fatal(err)
	}
	abbr := map[string]bool{}
	for _, l := range strings.Split(string(data), "\n") {
		if l != "" && !strings.HasPrefix(l, "#") {
			abbr[l] = true
		}
	}
	if len(abbr) < 100 {
		t.Fatalf("abbrev-en.txt holds %d words", len(abbr))
	}
	kept := 0
	for _, w := range strings.Fields(TileList("en")) {
		if len(w) >= 4 && strings.Trim(w, "ivxlcdm") == "" {
			if !keep[w] {
				t.Errorf("a roman numeral: %q", w)
			}
			kept++
		}
		if abbr[w] {
			t.Errorf("an abbreviation: %q", w)
		}
	}
	if kept != len(keep) {
		t.Errorf("%d of the %d kept words of roman letters", kept, len(keep))
	}
}

// Each tiles list starts with a header that says it is a changed cut of its source and names the cuts; TileList
// leaves the header out.
func TestTilesHeader(t *testing.T) {
	for lang, c := range map[string]struct{ src, cuts string }{
		"de": {tilesDe, "german-wordlist|changed cut|lowered|2 to 13|deny.txt"},
		"en": {tilesEn, "SCOWL|LICENSE-scowl|changed cut|2 to 13|short-en.txt|roman numerals|abbrev-en.txt|deny.txt"},
	} {
		head := strings.TrimSuffix(c.src, TileList(lang))
		if head == "" || strings.HasPrefix(TileList(lang), "#") {
			t.Fatalf("%s: no header, or the header in TileList", lang)
		}
		head = strings.ReplaceAll(strings.ReplaceAll(head, "# ", ""), "\n", " ")
		for _, want := range strings.Split(c.cuts, "|") {
			if !strings.Contains(head, want) {
				t.Errorf("%s: the header does not say %q", lang, want)
			}
		}
	}
}

// short-de.txt: at most 200 words of two or three letters of the German alphabet, byte order, each one in the
// German tiles list and none barred; Short gives the files without their headers.
func TestShortLists(t *testing.T) {
	tiles := map[string]bool{}
	for _, w := range strings.Fields(TileList("de")) {
		tiles[w] = true
	}
	de := Short("de")
	if len(de) == 0 || len(de) > 200 {
		t.Fatalf("short-de.txt: %d words", len(de))
	}
	for i, w := range de {
		if n := utf8.RuneCountInString(w); n < 2 || n > 3 || strings.Trim(w, "abcdefghijklmnopqrstuvwxyzäöü") != "" {
			t.Errorf("short-de.txt: %q", w)
		}
		if i > 0 && de[i-1] >= w {
			t.Errorf("short-de.txt: %q not in byte order", w)
		}
		if !tiles[w] {
			t.Errorf("short-de.txt: %q is not in tiles-de.txt", w)
		}
		if Barred("de", w) {
			t.Errorf("short-de.txt: %q is barred", w)
		}
	}
	en := Short("en")
	if len(en) < 600 || strings.HasPrefix(en[0], "#") || strings.HasPrefix(de[0], "#") {
		t.Fatalf("short lists: %d English words, first %q / %q", len(en), en[0], de[0])
	}
	t.Logf("short lists: German %d, English %d", len(de), len(en))
}
