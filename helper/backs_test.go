package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The sheet of all game pictures (docs/pictures.md) is read on the project page; it stays under 1,000,000 bytes.
func TestPicturesSheetStaysSmall(t *testing.T) {
	const most = 1000000
	st, err := os.Stat("../docs/screenshots/pictures.png")
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() >= most {
		t.Fatalf("docs/screenshots/pictures.png is %d bytes; it must stay under %d (tools/make-pictures.sh)", st.Size(), most)
	}
}

var (
	// A card of the shell (Card, Cards.Card) or of patience (PCard, Patience.Card and the like).
	cardElement = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.])(?:\w+\.)?Card\s*\{`)
	backLine    = regexp.MustCompile(`(?m)(?:^|;)\s*(?:property\s+string\s+)?back\s*:\s*([^;\n]+?)\s*(?://[^\n]*)?(?:;|$)`)
	backValue   = regexp.MustCompile(`^(?:"lattice"|"stripes"|"checks"|Prefs\.cardBack)$`)
)

// backProblems lists each card in src whose `back` is none of the three backs and not the Settings choice; root
// also checks the file's own root element (the two card files).
func backProblems(name, src string, root bool) []string {
	var out []string
	check := func(own string) {
		for _, m := range backLine.FindAllStringSubmatch(own, -1) {
			if !backValue.MatchString(m[1]) {
				out = append(out, name+": back: "+m[1]+" is none of \"lattice\", \"stripes\", \"checks\", Prefs.cardBack")
			}
		}
	}
	if i := strings.Index(src, "{"); root && i >= 0 {
		check(ownText(block(src[i:])))
	}
	for _, at := range cardElement.FindAllStringIndex(src, -1) {
		check(ownText(block(src[at[1]-1:])))
	}
	return out
}

func TestCardBacksAreTheThree(t *testing.T) {
	n := 0
	for _, root := range []string{"../shell", "../games"} {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".qml") {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			name := filepath.ToSlash(strings.TrimPrefix(p, "../"))
			src := string(b)
			// The two card files themselves: their own `back` starts as the Settings choice.
			root := name == "shell/cards/Card.qml" || name == "games/patience/Card.qml"
			if root {
				n++
				if !strings.Contains(src, "property string back: Prefs.cardBack") {
					t.Errorf("%s: the card's back is not the Settings choice (property string back: Prefs.cardBack)", name)
				}
			}
			for _, e := range backProblems(name, src, root) {
				t.Error(e)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if n != 2 {
		t.Fatalf("found %d of the two card files", n)
	}
}

func TestCardBackCheckSeesAWrongBack(t *testing.T) {
	src := "Item {\n    Cards.Card { back: \"stripes\" }\n    Card {\n        back: \"purple\"\n    }\n    Card { up: false; back: \"checks\"; x: 4 }\n    Card { back: Prefs.cardBack }\n    Flow { property int back: 0 }\n}\n"
	got := strings.Join(backProblems("x.qml", src, false), "\n")
	want := `x.qml: back: "purple" is none of "lattice", "stripes", "checks", Prefs.cardBack`
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}
