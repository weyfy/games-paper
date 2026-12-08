package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The keys of a keyboard cover (tools/qmltest/tst_keys.qml shows them at work). Backspace never leaves the game:
// no button that goes back has a key, and Backspace is the key of no button but a KeyRow's Delete. A sheet and the
// rules hold the keys while open (shell/Keyboard.qml), and a button's key answers only where Keyboard allows it.
var (
	keysBackspace = regexp.MustCompile(`keys\s*:\s*[^;\n]*"Backspace"`)
	keysOnBack    = regexp.MustCompile(`\bkeys\s*:\s*"[^"]+"[^\n]*\.back\(\)|\.back\(\)[^\n]*\bkeys\s*:\s*"[^"]+"`)
)

// keysProblems lists the lines of one QML file that let a key leave the game.
func keysProblems(name, src string) []string {
	var out []string
	for _, line := range strings.Split(src, "\n") {
		l := strings.TrimSpace(line)
		if keysOnBack.MatchString(l) {
			out = append(out, name+": a key on a button that leaves the game: "+l)
		} else if keysBackspace.MatchString(l) && name != "shell/KeyRow.qml" {
			out = append(out, name+": Backspace is a button's key (only KeyRow's Delete may have it): "+l)
		}
	}
	return out
}

func TestBackspaceNeverLeavesTheGame(t *testing.T) {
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
			n++
			for _, e := range keysProblems(filepath.ToSlash(strings.TrimPrefix(p, "../")), string(b)) {
				t.Error(e)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if n < 50 {
		t.Fatalf("read %d QML files: the walk missed the screen", n)
	}
}

func TestSheetsHoldTheKeys(t *testing.T) {
	need := map[string][]string{
		"../shell/Btn.qml":       {"(b.everywhere || Keyboard.allows(b))"},
		"../shell/Sheet.qml":     {"Keyboard.take(s)", "Keyboard.give(s)", "keyStop.forceActiveFocus()", "Keys.onPressed: (e) => e.accepted = true"},
		"../shell/RulesPage.qml": {"Keyboard.take(reader)", "Keyboard.give(reader)"},
		"../shell/qmldir":        {"singleton Keyboard Keyboard.qml"},
	}
	for f, parts := range need {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range parts {
			if !strings.Contains(string(b), p) {
				t.Errorf("%s: no %q: keys would reach the page behind a sheet", strings.TrimPrefix(f, "../"), p)
			}
		}
	}
}

func TestKeysCheckSeesALeak(t *testing.T) {
	src := `Item {
    Btn { text: "‹ Games"; quiet: true; keys: "Backspace"; onClicked: page.app.back() }
    Btn { text: "‹ Games"; keys: "Escape"; onClicked: bar.app.back() }
    Btn { text: "Undo"; keys: "Backspace"; onClicked: page.undo() }
    Btn { text: "Delete"; keys: kr.cover ? "Backspace" : ""; onClicked: kr.key("del") }
    Btn { text: "‹ Games"; quiet: true; onClicked: bar.app.back() }
    Btn { text: "1"; keys: "1"; onClicked: page.put(1) }
}`
	got := keysProblems("x.qml", src)
	if len(got) != 4 {
		t.Fatalf("want 4 faults, got %d:\n%s", len(got), strings.Join(got, "\n"))
	}
}
