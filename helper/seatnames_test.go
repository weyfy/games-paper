package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A seat of the tablet says its level's name, as the Level rows do (shell/Levels.qml): "Tablet, Fair",
// "Green · tablet, Strong". A bare number ("Tablet, level 3", "Green · tablet 2") and a level note that says
// "Level 1 … Level 3" are faults. Chess keeps its 8 numbered levels on purpose.
var seatNumberKept = map[string]string{
	"games/chess/": "8 levels: no ladder of names that long",
}

var (
	seatBare  = regexp.MustCompile(`"[^"\n]*[Tt]ablet,?\s*(?:level\s*)?"\s*\+\s*(?:Math\.max\(1,\s*)?[\w.]*\blevel\b`)
	noteLevel = regexp.MustCompile(`levelNote\s*:\s*"[^"\n]*\bLevel \d`)
)

func seatProblems(name, src string) []string {
	var out []string
	for _, line := range strings.Split(src, "\n") {
		if seatBare.MatchString(line) || noteLevel.MatchString(line) {
			out = append(out, name+": a bare level number, not its name (Levels.seat): "+strings.TrimSpace(line))
		}
	}
	return out
}

func TestSeatsSayTheLevelName(t *testing.T) {
	n := 0
	for _, root := range []string{"../shell", "../games"} {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".qml") {
				return err
			}
			name := filepath.ToSlash(strings.TrimPrefix(p, "../"))
			for k := range seatNumberKept {
				if strings.HasPrefix(name, k) {
					return nil
				}
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if strings.Contains(string(b), "Levels.seat(") {
				n++
			}
			for _, e := range seatProblems(name, string(b)) {
				t.Error(e)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if n < 10 {
		t.Fatalf("only %d QML files name a seat's level: the walk missed the screen", n)
	}
}

func TestSeatCheckSeesABareNumber(t *testing.T) {
	src := `Item {
    function a() { return "Tablet, level " + v.level }
    property string b: Theme.seatName(c) + (p.tablet ? " · tablet " + p.level : "")
    function c(p) { return p.tablet ? "The tablet, level " + Math.max(1, p.level) : "A person" }
    levelNote: "Level 1 plays at random. Level 3 counts."
    function ok() { return "Tablet, " + Levels.seat(v.level, 4) }
    levelNote: "Gentle plays at random. Strong counts."
}`
	got := seatProblems("x.qml", src)
	if len(got) != 4 {
		t.Fatalf("want 4 faults, got %d:\n%s", len(got), strings.Join(got, "\n"))
	}
}
