package crosstiles

import (
	"os"
	"slices"
	"strconv"
	"testing"

	"gamespaper/games/wordlists"
)

// The tile tables in tables.go are the rule's output for the word lists (tablerule.go), and its bonus pattern the
// draw of patternSeed (pattern.go). With CROSSTILES_TABLES=write
// (tools/crosstiles-tables.sh) the test writes tables.go instead of comparing; CROSSTILES_PATTERN_SEED gives
// another seed for the pattern.
func TestTables(t *testing.T) {
	ts := map[string]table{}
	for _, lang := range []string{"de", "en"} {
		ts[lang] = tableRule(lang, wordlists.TileList(lang), R.Letters)
	}
	seed := uint64(patternSeed)
	if x, err := strconv.ParseUint(os.Getenv("CROSSTILES_PATTERN_SEED"), 10, 64); err == nil && x > 0 {
		seed = x
	}
	text := goTables(ts, seed)
	if os.Getenv("CROSSTILES_TABLES") == "write" {
		if err := os.WriteFile("tables.go", []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Log("tables.go written")
		return
	}
	src, err := os.ReadFile("tables.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(src) != text {
		t.Fatal("tables.go is not the rule's output: run tools/crosstiles-tables.sh")
	}
	for lang, want := range ts {
		got := tables[lang]
		if !slices.Equal(got.Counts, want.Counts) || !slices.Equal(got.Values, want.Values) {
			t.Fatalf("%s: the tables in use differ from the rule", lang)
		}
		n := 0
		for l, c := range got.Counts {
			if c < 1 || got.Values[l] < 1 || got.Values[l] > 10 {
				t.Fatalf("%s: letter %d: %d tiles, %d points", lang, l, c, got.Values[l])
			}
			n += c
		}
		if n != R.Letters || len(got.Counts) != len(alphabets[lang]) {
			t.Fatalf("%s: %d letter tiles", lang, n)
		}
	}
}
