package crosstiles

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// denyTerms: words that point at a commercial word game or are its own terms. The design page, the rules page
// and the game's texts (the page and the Go code a player's screen shows) use none of them. This list is the one
// place they stand.
var denyTerms = regexp.MustCompile(`(?i)\b(bingo|premium|triple|challenge|commercial|trademark|well-known)[a-z]*\b`)

// gameTexts: the files the words test reads, from this folder.
func gameTexts(t *testing.T) map[string]string {
	t.Helper()
	files := []string{"../../docs/crosstiles-design.md", "rules.md", "Page.qml"}
	gos, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range gos {
		if !strings.HasSuffix(f, "_test.go") {
			files = append(files, f)
		}
	}
	out := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out[f] = string(b)
	}
	return out
}

// TestWords: no text of the game names a commercial game or uses one of its terms.
func TestWords(t *testing.T) {
	texts := gameTexts(t)
	if len(texts) < 10 {
		t.Fatalf("%d files read", len(texts))
	}
	for f, s := range texts {
		for n, line := range strings.Split(s, "\n") {
			if m := denyTerms.FindString(line); m != "" {
				t.Errorf("%s:%d: %q", f, n+1, m)
			}
		}
	}
}

// TestGermanRecount: the design page's German count, step by step, adds up, and its end is the size of
// tiles-de.txt; the page's list sizes are those of the two lists.
func TestGermanRecount(t *testing.T) {
	page := strings.Join(strings.Fields(gameTexts(t)["../../docs/crosstiles-design.md"]), " ")
	re := regexp.MustCompile(`([\d,]+) lines in .german-wordlist.; ([\d,]+) of more than 13 letters and ([\d,]+) with ` +
		`other signs go, ([\d,]+) stay; lowered, ([\d,]+) are doubles, and ß written ss makes ([\d,]+) more \(([\d,]+) ` +
		`doubles\), ([\d,]+) stay; (\d+) words of .deny.txt. go: ([\d,]+)\.`)
	m := re.FindStringSubmatch(page)
	if m == nil {
		t.Fatal("the design page has no German count step by step")
	}
	n := make([]int, len(m))
	for i := 1; i < len(m); i++ {
		v, err := strconv.Atoi(strings.ReplaceAll(m[i], ",", ""))
		if err != nil {
			t.Fatal(err)
		}
		n[i] = v
	}
	lines, long, signs, stay1, dbl, ss, dblAll, stay2, deny, end := n[1], n[2], n[3], n[4], n[5], n[6], n[7], n[8], n[9], n[10]
	switch {
	case lines-long-signs != stay1:
		t.Errorf("%d - %d - %d is %d, the page says %d", lines, long, signs, lines-long-signs, stay1)
	case dbl+ss != dblAll:
		t.Errorf("%d + %d is %d, the page says %d", dbl, ss, dbl+ss, dblAll)
	case stay1-dblAll != stay2:
		t.Errorf("%d - %d is %d, the page says %d", stay1, dblAll, stay1-dblAll, stay2)
	case stay2-deny != end:
		t.Errorf("%d - %d is %d, the page says %d", stay2, deny, stay2-deny, end)
	}
	size := map[string]int{}
	for _, lang := range []string{"de", "en"} {
		b, err := os.ReadFile("../wordlists/tiles-" + lang + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range strings.Split(string(b), "\n") {
			if w != "" && !strings.HasPrefix(w, "#") {
				size[lang]++
			}
		}
	}
	if end != size["de"] {
		t.Errorf("the count ends at %d, tiles-de.txt holds %d words", end, size["de"])
	}
	want := "Word lists: German " + fmtThousands(size["de"]) + " words, English " + fmtThousands(size["en"]) + " (2 to 13 letters)."
	if !strings.Contains(page, want) {
		t.Errorf("the design page does not say %q", want)
	}
}

// fmtThousands writes n with a comma between thousands: 505752 as "505,752".
func fmtThousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
